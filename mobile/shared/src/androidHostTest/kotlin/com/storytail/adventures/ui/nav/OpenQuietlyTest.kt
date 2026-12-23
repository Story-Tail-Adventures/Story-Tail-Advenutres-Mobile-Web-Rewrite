package com.storytail.adventures.ui.nav

import kotlin.test.Test
import kotlin.test.assertEquals

/** Whatever `startActivity` throws, a tap on a link must not take the screen down with it. */
class OpenQuietlyTest {

    @Test
    fun `a phone that will not open it changes nothing`() {
        var tries = 0
        for (refusal in listOf(SecurityException("no"), IllegalStateException("no"), RuntimeException("too large"))) {
            openQuietly { tries++; throw refusal }
        }
        assertEquals(3, tries)
    }

    @Test
    fun `it opens once when the phone can`() {
        var opened = 0
        openQuietly { opened++ }
        assertEquals(1, opened)
    }
}
