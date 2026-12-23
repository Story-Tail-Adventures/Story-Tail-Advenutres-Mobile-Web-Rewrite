package com.storytail.adventures.domain.auth

/**
 * The OAuth providers the app offers. The Kotlin twin of `oauthProviders` in the web app's
 * `internal/handlers/client/connected.go`.
 *
 * GOOGLE, and nothing else. Sign in with Apple was ruled out 2026-12-23 (docs/BRD.md §6.1).
 * `auth_provider` still has an unused `apple` value, because Postgres cannot drop one cheaply,
 * so a stored value that is not listed here must still render (see `noPasswordBody`).
 *
 * Screen 2.5.8 derives its rows from [OAUTH_PROVIDERS] rather than typing them out, exactly
 * as the web screen does. The desktop artboard adds a Facebook row marked
 * "Not connected · available" — a provider we do not have, described as one click away.
 * That is departure 3 in `client-account-mobile.jsx`.
 */
enum class OAuthProvider { GOOGLE }

val OAUTH_PROVIDERS: List<OAuthProvider> = listOf(OAuthProvider.GOOGLE)

val PROVIDER_LABEL: Map<OAuthProvider, String> = mapOf(
    OAuthProvider.GOOGLE to "Google",
)

/** The `account.auth_provider` value this provider corresponds to. */
val OAuthProvider.columnValue: String
    get() = when (this) {
        OAuthProvider.GOOGLE -> "google"
    }
