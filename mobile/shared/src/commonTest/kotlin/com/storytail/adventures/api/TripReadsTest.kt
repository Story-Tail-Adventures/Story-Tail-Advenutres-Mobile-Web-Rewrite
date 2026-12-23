package com.storytail.adventures.api

import io.github.jan.supabase.createSupabaseClient
import io.github.jan.supabase.functions.Functions
import io.github.jan.supabase.logging.LogLevel
import io.github.jan.supabase.postgrest.Postgrest
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.withTimeoutOrNull
import kotlinx.datetime.LocalDate
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertIs
import kotlin.test.assertNotNull
import kotlin.test.assertNull
import kotlin.test.assertTrue

/** The two busiest client screens, over the real Postgrest client and [FakeHttpEngine]. */
class TripReadsTest {

    private val today = LocalDate(2026, 12, 22)

    private val tables = mapOf(
        "trip" to """[{"id":"t1","title":"Rest by the sea","trip_type":"cruise","status":"booked","start_date":"2027-03-01"}]""",
        "itinerary" to """[{"id":"i1","intro_note":"Hello","published_at":"2026-12-01T00:00:00Z"}]""",
        "payment_milestone" to """[{"id":"m1","kind":"final","label":"Final","amount_cents":5000,"paid_cents":0,"currency":"USD","due_date":"2027-01-05","status":"due","order_index":1}]""",
        "trip_component" to """[{"id":"c1"},{"id":"c2"}]""",
        "document" to """[{"id":"d1"}]""",
        "conversation" to """[{"id":"v1","trip_id":"t1","last_message_preview":"See you soon","client_unread_count":3}]""",
        "itinerary_day" to """[{"id":"y1"},{"id":"y2"}]""",
        "message" to """[{"sender_role":"agent"}]""",
    )

    private fun repository(answer: suspend (table: String) -> FakeAnswer) = SupabaseTripRepository(
        createSupabaseClient("https://abcd.supabase.co", "anon-key") {
            defaultLogLevel = LogLevel.NONE
            httpEngine = FakeHttpEngine { answer(it.url.encodedPath.substringAfterLast('/')) }
            install(Postgrest)
            install(Functions)
        },
    )

    private fun answerFor(table: String) = FakeAnswer(tables.getValue(table))

    /**
     * Holds every read in [together] until all of them have been asked for. Reads made one after
     * another never fill the group in time: the first gives up waiting, and [met] is false.
     */
    private class Together(private val together: Set<String>) {
        private val lock = Mutex()
        private val asked = mutableSetOf<String>()
        private val everyone = CompletableDeferred<Unit>()
        private var gaveUp = false
        val met get() = everyone.isCompleted && !gaveUp

        suspend fun arrive(table: String) {
            if (table !in together) return
            lock.withLock { if (asked.add(table) && asked == together) everyone.complete(Unit) }
            if (withTimeoutOrNull(3_000) { everyone.await() } == null) gaveUp = true
        }
    }

    @Test
    fun `the trip screen asks for its independent reads together`() = runTest {
        val group = Together(
            setOf("trip", "itinerary", "payment_milestone", "trip_component", "document", "conversation"),
        )
        val detail = repository { group.arrive(it); answerFor(it) }.tripDetail("t1", today)

        assertNotNull(detail)
        assertTrue(group.met, "the reads were made one after another")
    }

    @Test
    fun `the dashboard asks for its independent reads together`() = runTest {
        val first = Together(setOf("trip", "conversation"))
        val second = Together(setOf("payment_milestone", "itinerary"))
        val dashboard = repository { first.arrive(it); second.arrive(it); answerFor(it) }.dashboard(today)

        assertNotNull(dashboard)
        assertTrue(first.met, "the trips and the latest message were read one after another")
        assertTrue(second.met, "the payment and the itinerary were read one after another")
    }

    @Test
    fun `the trip screen still shows everything it read`() = runTest {
        val detail = assertNotNull(repository(::answerFor).tripDetail("t1", today))
        assertEquals("Hello", detail.introNote)
        assertTrue(detail.itineraryReady)
        assertEquals(2, detail.dayCount)
        assertEquals(2, detail.componentCount)
        assertEquals(1, detail.documentCount)
        assertEquals(3, detail.unreadCount)
        assertEquals(listOf(5000L), detail.milestones.map { it.amountCents })
    }

    @Test
    fun `one failed trip read hides only itself`() = runTest {
        for (broken in tables.keys - setOf("trip", "message")) {
            val detail = assertNotNull(
                repository { if (it == broken) FakeAnswer("{}", status = 500) else answerFor(it) }
                    .tripDetail("t1", today),
                broken,
            )
            assertEquals(if (broken == "payment_milestone") 0 else 1, detail.milestones.size, broken)
            assertEquals(if (broken == "trip_component") 0 else 2, detail.componentCount, broken)
            assertEquals(if (broken == "document") 0 else 1, detail.documentCount, broken)
            assertEquals(if (broken == "conversation") 0 else 3, detail.unreadCount, broken)
            assertEquals(broken != "itinerary", detail.itineraryReady, broken)
            assertEquals(if (broken == "itinerary" || broken == "itinerary_day") 0 else 2, detail.dayCount, broken)
        }
    }

    @Test
    fun `one failed dashboard read hides only itself`() = runTest {
        for (broken in listOf("payment_milestone", "itinerary", "conversation", "message")) {
            val dashboard = assertNotNull(
                repository { if (it == broken) FakeAnswer("{}", status = 500) else answerFor(it) }.dashboard(today),
                broken,
            )
            assertNotNull(dashboard.upcoming, broken)
            assertEquals(broken != "payment_milestone", dashboard.nextPayment != null, broken)
            assertEquals(broken != "itinerary", dashboard.itineraryReady, broken)
            assertEquals(broken != "conversation", dashboard.latestMessage != null, broken)
            if (broken != "conversation") {
                assertEquals(broken != "message", dashboard.latestMessage?.fromAgent, broken)
            }
        }
    }

    @Test
    fun `no trip still fails closed`() = runTest {
        val down = repository { if (it == "trip") FakeAnswer("{}", status = 500) else answerFor(it) }
        assertNull(down.tripDetail("t1", today))
        assertNull(down.dashboard(today))
        assertNull(repository { if (it == "trip") FakeAnswer("[]") else answerFor(it) }.tripDetail("t1", today))
    }

    @Test
    fun `a document opens only from storage's signed address`() = runTest {
        suspend fun sign(path: String) = repository {
            FakeAnswer("""{"path":"$path","filename":"a.pdf","mimeType":"application/pdf"}""")
        }.signDocumentUrl("d1")

        assertIs<SignedDocument.Ok>(sign("/storage/v1/object/sign/trip-documents/trips/t1/d1.pdf?token=abc"))
        assertEquals(SignedDocument.Failed, sign("@other.example/x"))
        assertEquals(SignedDocument.Failed, sign("https://other.example/x"))
    }
}
