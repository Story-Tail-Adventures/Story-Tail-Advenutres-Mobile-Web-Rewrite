package com.storytail.adventures.domain.trip

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertNull
import kotlin.test.assertTrue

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
    fun `https addresses open`() {
        for (url in listOf(live + path, "https://www.instagram.com/someone", "HTTPS://example.com")) {
            assertTrue(mayOpenInBrowser(url, live), url)
        }
    }

    @Test
    fun `the local stack opens over http and nothing else does`() {
        assertTrue(mayOpenInBrowser(local + path, local))
        assertFalse(mayOpenInBrowser("http://10.0.2.2:543210/x", local))
        assertFalse(mayOpenInBrowser("$local@other.example/x", local))
        assertFalse(mayOpenInBrowser("http://other.example/x", local))
        assertFalse(mayOpenInBrowser(local + path, live))
        assertFalse(mayOpenInBrowser("http://other.example/x", ""))
    }

    @Test
    fun `other schemes are refused`() {
        val refused = listOf(
            "", "example.com", "https://", "https:///x", "https:example.com", "tel:123", "file:///x",
            "content://x/y", "intent://x#Intent;end", "javascript:0", "otpauth://totp/x", " https://example.com",
        )
        for (url in refused) assertFalse(mayOpenInBrowser(url, live), url)
    }
}
