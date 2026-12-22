package com.storytail.adventures.domain.trip

/**
 * Which addresses this app will hand to the phone's browser. Pure, so commonTest covers it.
 * The server is trusted to answer correctly; these hold even on the day it does not.
 */

/** The one place Storage serves a signed read from. Never `public/`, never `upload/`. */
private const val SIGNED_PATH_PREFIX = "/storage/v1/object/sign/"

/** The part before the `?`. Storage keys stop at 1,024 characters, and ours run to about 90. */
private const val MAX_STORAGE_PATH = 1_024

/**
 * A whole address. The server holds a pay link to the same 2,048 (web/internal/domain/paylink),
 * and a signed document is well under it. A far longer one is a mistake, and Android throws when
 * it is handed too much at once.
 */
private const val MAX_ADDRESS = 2_048

/**
 * The full address of a signed document, or null when [path] is not one of Storage's own signed
 * paths. `trip-document-url` answers with a path (see ToStoragePath in
 * web/internal/domain/trip/trip.go), and it is joined onto [supabaseOrigin] here, so it has to
 * be a path and nothing else: anything before the leading `/` would change the host.
 */
fun signedDocumentUrl(path: String, supabaseOrigin: String): String? {
    val url = supabaseOrigin.trimEnd('/') + path
    if (url.length > MAX_ADDRESS || path.substringBefore('?').length > MAX_STORAGE_PATH) return null
    if (!path.startsWith(SIGNED_PATH_PREFIX) || !isPlainUrlText(path)) return null
    // A `..` step would climb out of the prefix once the browser tidies the address, and a
    // browser reads %2e as a dot. Two dots inside a file name are fine.
    val steps = path.substringBefore('?').substringBefore('#').split('/')
    if (steps.any { it.replace("%2e", ".", ignoreCase = true) in setOf(".", "..") }) return null
    return url
}

/**
 * The address `PlatformLinks.openUrl` hands to the phone for [url], or null when it may not open.
 * Two things are allowed:
 *
 *  * any `https://` address with a real host (signed documents, the advisor's own links);
 *  * an address on [supabaseOrigin] itself, which is how a document opens from the local stack
 *    over plain http. A release build cannot have an http origin: checkReleaseSupabaseConfig
 *    in shared/build.gradle.kts fails it.
 *
 * Open the answer, not [url]: `HTTPS://` comes back as `https://`, because Android matches a
 * scheme letter for letter and would find no browser. Nothing after the scheme is touched.
 *
 * Maps, the dialler, mail and the authenticator app do not come through `openUrl`.
 */
fun browserUrlFor(url: String, supabaseOrigin: String): String? {
    if (url.length > MAX_ADDRESS || !isPlainUrlText(url)) return null
    if (url.startsWith("https://", ignoreCase = true)) {
        return if (paySiteName(url) != null) "https://" + url.drop("https://".length) else null
    }
    val origin = supabaseOrigin.trimEnd('/')
    return url.takeIf { origin.startsWith("http://") && it.startsWith("$origin/") }
}

/** No spaces, control characters or backslashes, which browsers and parsers read differently. */
private fun isPlainUrlText(text: String): Boolean =
    text.none { it <= ' ' || it == '\\' || it == '\u007f' }
