package com.storytail.adventures.api

import io.github.jan.supabase.SupabaseClient
import io.github.jan.supabase.annotations.SupabaseInternal
import io.github.jan.supabase.auth.Auth
import io.github.jan.supabase.auth.MemoryCodeVerifierCache
import io.github.jan.supabase.auth.MemorySessionManager
import io.github.jan.supabase.auth.auth
import io.github.jan.supabase.auth.status.SessionStatus
import io.github.jan.supabase.auth.user.UserSession
import io.github.jan.supabase.createSupabaseClient
import io.github.jan.supabase.logging.LogLevel
import io.ktor.client.request.HttpRequestData
import io.ktor.http.HttpHeaders
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.launch
import kotlinx.coroutines.test.runTest
import kotlinx.io.IOException
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertIs
import kotlin.test.assertNull
import kotlin.test.assertTrue

/**
 * Sign out means signed out on this phone, whether or not the server heard about it. Runs the
 * real supabase-kt Auth plugin over [FakeHttpEngine], because the behaviour under test is the
 * library's: its own signOut clears the session only once the server has answered.
 */
class SignOutTest {

    private val stored = MemorySessionManager()

    // autoSetupPlatform is off because a host test has no Android context to set up.
    @OptIn(SupabaseInternal::class)
    private fun client(engine: FakeHttpEngine) = createSupabaseClient("https://abcd.supabase.co", "anon-key") {
        defaultLogLevel = LogLevel.NONE
        httpEngine = engine
        install(Auth) {
            sessionManager = stored
            codeVerifierCache = MemoryCodeVerifierCache()
            autoLoadFromStorage = false
            alwaysAutoRefresh = false
            enableLifecycleCallbacks = false
            autoSetupPlatform = false
        }
    }

    private suspend fun signIn(client: SupabaseClient) {
        client.auth.importSession(
            UserSession(accessToken = "a", refreshToken = "r", expiresIn = 3600, tokenType = "bearer", user = null),
            autoRefresh = false,
        )
        assertIs<SessionStatus.Authenticated>(client.auth.sessionStatus.value)
        assertEquals("r", stored.loadSessionOrNull()?.refreshToken)
    }

    private suspend fun assertSignedOutHere(client: SupabaseClient) {
        assertIs<SessionStatus.NotAuthenticated>(client.auth.sessionStatus.value)
        assertNull(stored.loadSessionOrNull(), "nothing left to restore on the next launch")
    }

    private fun signOutTest(answer: suspend () -> FakeAnswer) = runTest {
        // Noted here and checked below: signOut ignores a failed request, so it would swallow a
        // failed assertion too.
        val asked = mutableListOf<HttpRequestData>()
        var storedWhileAsking: UserSession? = null
        val client = client(
            FakeHttpEngine { request ->
                asked += request
                storedWhileAsking = stored.loadSessionOrNull()
                answer()
            },
        )
        signIn(client)

        val result = SupabaseAuthRepository(client).signOut()

        val request = asked.single()
        assertEquals("/auth/v1/logout", request.url.encodedPath)
        assertEquals("local", request.url.parameters["scope"], "this phone only")
        assertEquals(listOf("Bearer a"), request.headers.getAll(HttpHeaders.Authorization))
        assertNull(storedWhileAsking, "an app killed while it waits has to come back signed out")
        assertTrue(result.isSuccess)
        assertSignedOutHere(client)
    }

    @Test
    fun `leaving the screen while the server is slow still tells it`() = runTest {
        val asked = CompletableDeferred<Unit>()
        val finish = CompletableDeferred<Unit>()
        var answered = false
        val client = client(
            FakeHttpEngine {
                asked.complete(Unit)
                finish.await()
                answered = true
                FakeAnswer("", status = 204)
            },
        )
        signIn(client)

        // Clearing the session takes the signed-in screens, and their scopes, away.
        val screen = launch { SupabaseAuthRepository(client).signOut() }
        asked.await()
        assertSignedOutHere(client)
        screen.cancel()
        finish.complete(Unit)
        screen.join()

        assertTrue(answered)
    }

    @Test
    fun `with no session there is nothing to tell the server`() = runTest {
        var calls = 0
        val client = client(FakeHttpEngine { calls++; FakeAnswer("", status = 204) })
        assertTrue(SupabaseAuthRepository(client).signOut().isSuccess)
        assertEquals(0, calls)
    }

    @Test
    fun `signing out with no network still clears this phone`() =
        signOutTest { throw IOException("no network") }

    @Test
    fun `signing out when the server is failing still clears this phone`() =
        signOutTest { FakeAnswer("""{"msg":"down"}""", status = 503) }

    @Test
    fun `an ordinary sign out clears this phone`() =
        signOutTest { FakeAnswer("", status = 204) }
}
