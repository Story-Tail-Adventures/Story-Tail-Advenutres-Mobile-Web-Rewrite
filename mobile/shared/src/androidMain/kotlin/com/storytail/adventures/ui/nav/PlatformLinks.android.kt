package com.storytail.adventures.ui.nav

import android.content.Context
import android.content.Intent
import android.net.Uri
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.platform.LocalContext
import com.storytail.adventures.config.SupabaseConfig
import com.storytail.adventures.domain.trip.browserUrlFor

@Composable
actual fun rememberPlatformLinks(): PlatformLinks {
    val context = LocalContext.current
    return remember(context) { AndroidPlatformLinks(context) }
}

private class AndroidPlatformLinks(private val context: Context) : PlatformLinks {

    override fun openMap(query: String) {
        // `geo:0,0?q=` is the documented way to hand a free-text place to whatever map app
        // is installed, rather than hard-coding one vendor's package.
        val uri = Uri.parse("geo:0,0?q=${Uri.encode(query)}")
        start(Intent(Intent.ACTION_VIEW, uri))
    }

    override fun dial(phone: String) {
        // ACTION_DIAL, never ACTION_CALL: DIAL opens the dialler with the number filled in
        // and needs no permission, while CALL places the call and would need CALL_PHONE.
        // Nobody should tap a phone number on an itinerary and have a call already ringing.
        start(Intent(Intent.ACTION_DIAL, Uri.parse("tel:${Uri.encode(phone)}")))
    }

    override fun openUrl(url: String) {
        val address = browserUrlFor(url, SupabaseConfig.URL) ?: return
        // `Uri.parse`, NOT Uri.encode: the signed URL is already encoded and re-encoding it
        // would break the signature in its query string. See the interface note.
        start(Intent(Intent.ACTION_VIEW, Uri.parse(address)))
    }

    private fun start(intent: Intent) = openQuietly { context.startActivity(intent) }
}

/**
 * Runs [open], and does nothing if the phone cannot. Any runtime exception, not only
 * ActivityNotFoundException: startActivity also throws for an app that will not be started from
 * outside and for an intent that is too large, and the traveler can do no more about those.
 */
internal fun openQuietly(open: () -> Unit) {
    try {
        open()
    } catch (_: RuntimeException) {
        // Nothing opened. Nothing useful to say that the traveler cannot see.
    }
}
