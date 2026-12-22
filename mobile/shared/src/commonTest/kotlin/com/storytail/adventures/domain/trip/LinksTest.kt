package com.storytail.adventures.domain.trip

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull

class LinksTest {

    private val live = "https://abcd.supabase.co"
    private val local = "http://10.0.2.2:54321"
    private val path = "/storage/v1/object/sign/trip-documents/trips/t1/d1.pdf?token=a.b-c_d"

    @Test
    fun `a signed path is joined to the origin unchanged`() {
        assertEquals(live + path, signedDocumentUrl(path, live))
        assertEquals(live + path, signedDocumentUrl(path, "$live/"))
        assertEquals(local + path, signedDocumentUrl(path, local))
        // Real file names: encoded spaces and letters, and two dots that are not a step.
        for (name in listOf("a%20b%C3%A9.pdf", "scan..final.pdf")) {
            val named = "/storage/v1/object/sign/trip-documents/$name?token=t"
            assertEquals(live + named, signedDocumentUrl(named, live))
        }
    }

    @Test
    fun `anything that is not a signed path is refused`() {
        val refused = listOf(
            "", "/", "@other.example/x", ".other.example/x", ":443/x", "https://other.example/x",
            "//other.example/x", "/storage/v1/object/public/trip-documents/a.pdf",
            "/storage/v1/object/upload/sign/a.pdf", "/functions/v1/agent-message",
            "/storage/v1/object/sign/../../../functions/v1/x",
            "/storage/v1/object/sign/%2e%2E/x", "/storage/v1/object/sign/.%2e/x",
            "/storage/v1/object/sign/..\\x", "/storage/v1/object/sign/a b.pdf",
            "/storage/v1/object/sign/a\n.pdf", " $path",
        )
        for (bad in refused) assertNull(signedDocumentUrl(bad, live), bad)
    }

    @Test
    fun `a storage path stops at 1024 characters and the whole address at 2048`() {
        val prefix = "/storage/v1/object/sign/"
        val longest = prefix + "a".repeat(1_024 - prefix.length)
        assertEquals("$live$longest?token=t", signedDocumentUrl("$longest?token=t", live))
        assertNull(signedDocumentUrl("${longest}a?token=t", live))

        val token = "/storage/v1/object/sign/d/a.pdf?token="
        val filled = token + "t".repeat(2_048 - live.length - token.length)
        assertEquals(2_048, signedDocumentUrl(filled, live)?.length)
        assertNull(signedDocumentUrl(filled + "t", live))

        assertNull(signedDocumentUrl(prefix + "a".repeat(2_000_000), live))
        assertNull(signedDocumentUrl(token + "t".repeat(2_000_000), live))
    }

    @Test
    fun `an address to open stops at 2048 characters`() {
        for (base in listOf("https://example.com/", "$local/")) {
            val longest = base + "a".repeat(2_048 - base.length)
            assertEquals(longest, browserUrlFor(longest, local))
            assertNull(browserUrlFor(longest + "a", local))
            assertNull(browserUrlFor(base + "a".repeat(2_000_000), local))
        }
    }

    @Test
    fun `https addresses open exactly as given`() {
        for (url in listOf(live + path, "https://www.instagram.com/Someone")) {
            assertEquals(url, browserUrlFor(url, live))
        }
    }

    @Test
    fun `a scheme in capitals is lower-cased and nothing else is`() {
        // Android compares schemes letter for letter, so HTTPS:// would open nothing.
        assertEquals("https://Example.com/A?B=HTTPS://", browserUrlFor("HTTPS://Example.com/A?B=HTTPS://", live))
        assertEquals("https://example.com", browserUrlFor("HttpS://example.com", live))
    }

    @Test
    fun `the local stack opens over http and nothing else does`() {
        assertEquals(local + path, browserUrlFor(local + path, local))
        assertNull(browserUrlFor("http://10.0.2.2:543210/x", local))
        assertNull(browserUrlFor("$local@other.example/x", local))
        assertNull(browserUrlFor("http://other.example/x", local))
        assertNull(browserUrlFor(local + path, live))
        assertNull(browserUrlFor("http://other.example/x", ""))
    }

    @Test
    fun `other schemes are refused`() {
        val refused = listOf(
            "", "example.com", "https://", "https:///x", "https:example.com", "tel:123", "file:///x",
            "content://x/y", "intent://x#Intent;end", "javascript:0", "otpauth://totp/x", " https://example.com",
        )
        for (url in refused) assertNull(browserUrlFor(url, live), url)
    }
}
