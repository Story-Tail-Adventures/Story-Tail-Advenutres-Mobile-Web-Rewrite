package com.storytail.adventures.api

import io.github.jan.supabase.annotations.SupabaseInternal
import io.github.jan.supabase.auth.Auth
import io.github.jan.supabase.auth.MemoryCodeVerifierCache
import io.github.jan.supabase.auth.MemorySessionManager
import io.github.jan.supabase.auth.auth
import io.github.jan.supabase.auth.status.SessionStatus
import io.github.jan.supabase.auth.user.UserSession
import io.github.jan.supabase.createSupabaseClient
import io.github.jan.supabase.logging.LogLevel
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
 * library's: on its own it clears the session only once the server has answered.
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

    private fun signOutTest(answer: suspend () -> FakeAnswer) = runTest {
        var calls = 0
        val client = client(FakeHttpEngine { calls++; answer() })
        client.auth.importSession(
            UserSession(accessToken = "a", refreshToken = "r", expiresIn = 3600, tokenType = "bearer", user = null),
            autoRefresh = false,
        )
        assertIs<SessionStatus.Authenticated>(client.auth.sessionStatus.value)
        assertEquals("r", stored.loadSessionOrNull()?.refreshToken)

        val result = SupabaseAuthRepository(client).signOut()

        assertEquals(1, calls, "the server is still told")
        assertTrue(result.isSuccess)
        assertIs<SessionStatus.NotAuthenticated>(client.auth.sessionStatus.value)
        assertNull(stored.loadSessionOrNull(), "nothing left to restore on the next launch")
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
