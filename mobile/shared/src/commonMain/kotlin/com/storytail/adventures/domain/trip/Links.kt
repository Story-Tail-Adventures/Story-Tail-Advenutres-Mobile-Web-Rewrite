package com.storytail.adventures.domain.trip

/**
 * Which addresses this app will hand to the phone's browser. Pure, so commonTest covers it.
 * The server is trusted to answer correctly; these hold even on the day it does not.
 */

/** The one place Storage serves a signed read from. Never `public/`, never `upload/`. */
private const val SIGNED_PATH_PREFIX = "/storage/v1/object/sign/"

/**
 * The full address of a signed document, or null when [path] is not one of Storage's own signed
 * paths. `trip-document-url` answers with a path (see ToStoragePath in
 * web/internal/domain/trip/trip.go), and it is joined onto [supabaseOrigin] here, so it has to
 * be a path and nothing else: anything before the leading `/` would change the host.
 */
fun signedDocumentUrl(path: String, supabaseOrigin: String): String? {
    if (!path.startsWith(SIGNED_PATH_PREFIX) || !isPlainUrlText(path)) return null
    // A `..` step would climb out of the prefix once the browser tidies the address, and a
    // browser reads %2e as a dot. Two dots inside a file name are fine.
    val steps = path.substringBefore('?').substringBefore('#').split('/')
    if (steps.any { it.replace("%2e", ".", ignoreCase = true) in setOf(".", "..") }) return null
    return supabaseOrigin.trimEnd('/') + path
}

/**
 * True when `PlatformLinks.openUrl` may open [url]. Two things are allowed:
 *
 *  * any `https://` address with a real host (signed documents, the advisor's own links);
 *  * an address on [supabaseOrigin] itself, which is how a document opens from the local stack
 *    over plain http. A release build cannot have an http origin: checkReleaseSupabaseConfig
 *    in shared/build.gradle.kts fails it.
 *
 * Maps, the dialler, mail and the authenticator app do not come through `openUrl`.
 */
fun mayOpenInBrowser(url: String, supabaseOrigin: String): Boolean {
    if (!isPlainUrlText(url)) return false
    if (url.startsWith("https://", ignoreCase = true)) return paySiteName(url) != null
    val origin = supabaseOrigin.trimEnd('/')
    return origin.startsWith("http://") && url.startsWith("$origin/")
}

/** No spaces, control characters or backslashes, which browsers and parsers read differently. */
private fun isPlainUrlText(text: String): Boolean =
    text.none { it <= ' ' || it == '\\' || it == '\u007f' }
