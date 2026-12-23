package com.storytail.adventures.api

import io.ktor.client.engine.HttpClientEngineBase
import io.ktor.client.engine.HttpClientEngineConfig
import io.ktor.client.plugins.HttpTimeoutCapability
import io.ktor.client.request.HttpRequestData
import io.ktor.client.request.HttpResponseData
import io.ktor.http.Headers
import io.ktor.http.HeadersBuilder
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpProtocolVersion
import io.ktor.http.HttpStatusCode
import io.ktor.util.date.GMTDate
import io.ktor.utils.io.ByteReadChannel
import io.ktor.utils.io.InternalAPI
import kotlinx.coroutines.Job
import kotlinx.coroutines.currentCoroutineContext

/** One canned answer. [headers] replaces the JSON default when a test needs its own. */
class FakeAnswer(
    val status: Int = 200,
    val body: ByteReadChannel,
    val headers: HeadersBuilder.() -> Unit = { append(HttpHeaders.ContentType, "application/json") },
) {
    constructor(json: String, status: Int = 200) : this(status, ByteReadChannel(json.encodeToByteArray()))
}

/**
 * A Ktor engine that answers from a function, so a test drives the real supabase-kt client with
 * no network. Written here rather than pulled in: it is one method, and `ktor-client-mock` would
 * be one more dependency. A test simulates "no network" by throwing from [answer].
 */
class FakeHttpEngine(private val answer: suspend (HttpRequestData) -> FakeAnswer) : HttpClientEngineBase("fake") {
    override val config = HttpClientEngineConfig()
    override val supportedCapabilities = setOf(HttpTimeoutCapability)

    @InternalAPI
    override suspend fun execute(data: HttpRequestData): HttpResponseData {
        val reply = answer(data)
        return HttpResponseData(
            statusCode = HttpStatusCode.fromValue(reply.status),
            requestTime = GMTDate(),
            headers = Headers.build(reply.headers),
            version = HttpProtocolVersion.HTTP_1_1,
            body = reply.body,
            callContext = currentCoroutineContext() + Job(data.executionContext),
        )
    }
}
