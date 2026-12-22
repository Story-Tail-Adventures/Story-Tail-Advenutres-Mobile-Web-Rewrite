package com.storytail.adventures.ui.components

import com.storytail.adventures.api.FakeAnswer
import com.storytail.adventures.api.FakeHttpEngine
import io.ktor.client.HttpClient
import io.ktor.client.plugins.HttpRequestTimeoutException
import io.ktor.client.plugins.HttpTimeoutCapability
import io.ktor.http.HttpHeaders
import io.ktor.utils.io.ByteReadChannel
import io.ktor.utils.io.InternalAPI
import kotlinx.coroutines.awaitCancellation
import kotlinx.coroutines.test.runTest
import kotlinx.io.Buffer
import kotlinx.io.Source
import kotlin.test.Test
import kotlin.test.assertContentEquals
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertNull
import kotlin.test.assertTrue
import kotlin.time.Duration.Companion.seconds

/**
 * What matters is how much is READ, not only what comes back: a photo that is too big was always
 * no photo, but it used to be held in memory whole before anybody looked at its size.
 */
class AdvisorPhotoFetchTest {

    /** A body of [size] bytes, handed over [step] at a time as they are asked for, and counted. */
    private class CountedBody(private val size: Int, private val step: Int = 1) : ByteReadChannel {
        var handedOver = 0
            private set
        private val buffer = Buffer()
        override var closedCause: Throwable? = null
            private set
        override val isClosedForRead get() = closedCause != null || (handedOver == size && buffer.exhausted())

        @InternalAPI
        override val readBuffer: Source get() = buffer

        override suspend fun awaitContent(min: Int): Boolean {
            while (buffer.size < min && handedOver < size && closedCause == null) {
                val next = minOf(step, size - handedOver)
                buffer.write(ByteArray(next) { 7 })
                handedOver += next
            }
            return buffer.size >= min
        }

        override fun cancel(cause: Throwable?) {
            if (closedCause == null) closedCause = cause ?: IllegalStateException("cancelled")
        }
    }

    private suspend fun fetch(
        body: ByteReadChannel,
        declared: Int? = null,
        status: Int = 200,
        max: Int = 1_000,
        timeoutMillis: Long = 30_000,
    ): ByteArray? =
        HttpClient(
            FakeHttpEngine {
                FakeAnswer(status, body) {
                    if (declared != null) append(HttpHeaders.ContentLength, declared.toString())
                }
            },
        ) { photoTimeout(timeoutMillis) }.use { fetchPhotoBytes(it, URL, max) }

    @Test
    fun `a photo within the limit comes back whole`() = runTest {
        assertContentEquals(ByteArray(1_000) { 7 }, fetch(CountedBody(1_000)))
        assertContentEquals(ByteArray(400) { 7 }, fetch(CountedBody(400), declared = 400))
    }

    @Test
    fun `reading stops one byte past the limit`() = runTest {
        val body = CountedBody(5_000)
        assertNull(body.readAtMost(1_000))
        assertEquals(1_001, body.handedOver)
    }

    @Test
    fun `a huge photo that does not say so is not downloaded whole`() = runTest {
        // Ktor reads ahead of us by up to about 1 MB, so this one is a ceiling and not a count.
        val body = CountedBody(64 * MB, step = 4_096)
        assertNull(fetch(body))
        assertTrue(body.handedOver <= 2 * MB, "read ${body.handedOver} bytes")
    }

    @Test
    fun `a photo that says it is too big is never read`() = runTest {
        val body = CountedBody(5_000)
        assertNull(fetch(body, declared = 5_000))
        assertEquals(0, body.handedOver)
    }

    @Test
    fun `a failed answer is no photo and is never read`() = runTest {
        val body = CountedBody(10)
        assertNull(fetch(body, status = 404))
        assertEquals(0, body.handedOver)
    }

    @Test
    fun `the download is given thirty seconds`() = runTest {
        var limit: Long? = null
        HttpClient(
            FakeHttpEngine { request ->
                limit = request.getCapabilityOrNull(HttpTimeoutCapability)?.requestTimeoutMillis
                FakeAnswer(200, CountedBody(10))
            },
        ) { photoTimeout() }.use { fetchPhotoBytes(it, URL, 1_000) }
        assertEquals(30_000, limit)
    }

    @Test
    fun `a body that stalls part way is given up on`() = runTest(timeout = 10.seconds) {
        val stalled = object : ByteReadChannel by CountedBody(0) {
            override val isClosedForRead = false
            override suspend fun awaitContent(min: Int): Boolean = awaitCancellation()
        }
        assertFailsWith<HttpRequestTimeoutException> { fetch(stalled, timeoutMillis = 50) }
    }

    private companion object {
        const val URL = "https://abcd.supabase.co/a.jpg"
        const val MB = 1024 * 1024
    }
}
