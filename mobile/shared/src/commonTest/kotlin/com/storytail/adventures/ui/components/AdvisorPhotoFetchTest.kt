package com.storytail.adventures.ui.components

import com.storytail.adventures.api.FakeAnswer
import com.storytail.adventures.api.FakeHttpEngine
import io.ktor.client.HttpClient
import io.ktor.http.HttpHeaders
import kotlinx.coroutines.test.runTest
import kotlin.test.Test
import kotlin.test.assertContentEquals
import kotlin.test.assertNull

class AdvisorPhotoFetchTest {

    private suspend fun fetch(size: Int, declared: Int? = null, status: Int = 200, max: Int = 1_000): ByteArray? =
        HttpClient(
            FakeHttpEngine {
                FakeAnswer(status, ByteArray(size) { 7 }) {
                    if (declared != null) append(HttpHeaders.ContentLength, declared.toString())
                }
            },
        ).use { fetchPhotoBytes(it, "https://abcd.supabase.co/a.jpg", max) }

    @Test
    fun `a photo within the limit comes back whole`() = runTest {
        assertContentEquals(ByteArray(1_000) { 7 }, fetch(1_000))
        assertContentEquals(ByteArray(400) { 7 }, fetch(400, declared = 400))
    }

    @Test
    fun `one that says it is too big is refused`() = runTest {
        assertNull(fetch(size = 5_000, declared = 5_000))
    }

    @Test
    fun `one that is too big without saying so is refused`() = runTest {
        assertNull(fetch(size = 5_000))
    }

    @Test
    fun `a failed answer is no photo`() = runTest {
        assertNull(fetch(size = 10, status = 404))
    }
}
