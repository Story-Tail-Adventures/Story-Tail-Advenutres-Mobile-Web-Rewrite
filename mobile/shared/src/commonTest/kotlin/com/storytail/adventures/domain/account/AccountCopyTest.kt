package com.storytail.adventures.domain.account

import com.storytail.adventures.content.public.LegalSlug
import com.storytail.adventures.domain.auth.INITIALS_FALLBACK
import com.storytail.adventures.domain.auth.OAUTH_PROVIDERS
import com.storytail.adventures.domain.auth.OAuthProvider
import com.storytail.adventures.domain.auth.PROVIDER_LABEL
import com.storytail.adventures.domain.auth.columnValue
import com.storytail.adventures.domain.auth.initialsFor
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertTrue

/**
 * The §2.5 derivations that are not covered by copy parity.
 *
 * `check_copy_parity.py` compares the plain strings; the functions and lists beside them are
 * skipped on both sides because a function is not comparable across platforms. These are what
 * covers those.
 */
class AccountCopyTest {

    @Test
    fun `initials drop the placeholders handle_new_user writes`() {
        // `New Traveler` is what the trigger stores for a sign-up that carried no name, from
        // a social provider that sends none for instance. "NT" looks like a real person's
        // monogram and is nobody's.
        assertEquals("", initialsFor("New", "Traveler"))
        assertEquals(INITIALS_FALLBACK, "ST")
    }

    @Test
    fun `the placeholders are filtered per field, not as a pair`() {
        // A real first name beside the placeholder surname is a real person, half named.
        assertEquals("J", initialsFor("Jordan", "Traveler"))
        assertEquals("H", initialsFor("New", "Hayes"))
    }

    @Test
    fun `initials are two letters, uppercased, trimmed`() {
        assertEquals("JH", initialsFor("jordan", "hayes"))
        assertEquals("JH", initialsFor("  Jordan ", " Hayes"))
        assertEquals("", initialsFor(null, null))
        assertEquals("", initialsFor("   ", ""))
    }

    @Test
    fun `member-since is UTC and reads the month by number`() {
        // `created_at` is a timestamptz. Rendering it in the device's zone would move
        // somebody who signed up late on the 31st into the previous month on one stack and
        // not the other — the web twin passes timeZone: "UTC" for the same reason.
        assertEquals("March 2024", monthAndYear("2024-03-01T00:00:00+00:00"))
        assertEquals("December 2026", monthAndYear("2026-12-31T23:59:59.999Z"))
        assertEquals("January 2025", monthAndYear("2025-01-15"))
    }

    @Test
    fun `a member-since that cannot be read is absent rather than wrong`() {
        assertEquals(null, monthAndYear(null))
        assertEquals(null, monthAndYear(""))
        assertEquals(null, monthAndYear("not a date"))
        assertEquals(null, monthAndYear("2026-13-01T00:00:00Z"))
        assertEquals(null, monthAndYear("2026-00-01T00:00:00Z"))
    }

    @Test
    fun `the member-since sentence is built from the formatted month`() {
        assertEquals("Traveling with Gyasi since March 2024", memberSince("March 2024"))
    }

    @Test
    fun `the document count is singular at one`() {
        // The hub and 2.5.4 render the same list, so this string and that list must agree.
        assertEquals("1 file", documentsSub(1))
        assertEquals("2 files", documentsSub(2))
        assertEquals("0 files", documentsSub(0))
    }

    @Test
    fun `the no-password sentence names Google and nothing we do not offer`() {
        assertTrue(noPasswordBody("google").startsWith("You sign in with Google,"))
        // `auth_provider` keeps an unused `apple` value. A stored one still reads as a sentence.
        assertTrue(noPasswordBody("apple").startsWith("You sign in with another account,"))
        assertTrue(noPasswordBody("okta").startsWith("You sign in with another account,"))
    }

    @Test
    fun `the connected note points at a row only when there is one`() {
        assertEquals(ConnectedMessages.EMAIL_ACCOUNT_NOTE, connectedAccountNote("email"))
        assertEquals(ConnectedMessages.OAUTH_ACCOUNT_NOTE, connectedAccountNote("google"))
        // A stored provider we do not offer has no row, so "the provider above" would be false.
        assertEquals(noPasswordBody("apple"), connectedAccountNote("apple"))
    }

    @Test
    fun `the closure consequences never promise a deadline`() {
        // Data-Model §18.5 describes a 30-day anonymization window and NOTHING implements
        // it — no migration, no pg_cron entry, no function. A dated retention promise on a
        // legal screen is the class of claim PUBLIC_CLAIMS_MODE=strict exists to stop.
        val claims = CLOSE_WHAT_HAPPENS + listOf(
            PrivacyMessages.CLOSE_BODY,
            CloseMessages.HEADING,
            CloseMessages.RECONSIDER_BODY,
        )
        val deadline = Regex("""\b\d+\s*days?\b""")
        claims.forEach { line -> assertTrue(!deadline.containsMatchIn(line), line) }
        assertEquals(3, CLOSE_WHAT_HAPPENS.size)
        // The app holds no card (retired 2026-10-16), so closing promises nothing about one.
        assertTrue(CLOSE_WHAT_HAPPENS.none { it.contains("card", ignoreCase = true) })
    }

    @Test
    fun `the legal links cover every published document`() {
        assertEquals(LegalSlug.entries.toSet(), HELP_LEGAL.map { it.first }.toSet())
    }

    @Test
    fun `Google is the only provider we offer`() {
        // 2.5.8 derives its rows from this list. Sign in with Apple was ruled out 2026-12-23.
        assertEquals(listOf(OAuthProvider.GOOGLE), OAUTH_PROVIDERS)
        assertEquals("google", OAuthProvider.GOOGLE.columnValue)
        assertEquals(OAUTH_PROVIDERS.toSet(), PROVIDER_LABEL.keys)
    }
}
