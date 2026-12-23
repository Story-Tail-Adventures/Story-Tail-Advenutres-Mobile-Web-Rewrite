package auth

import (
	"net/http"
	"net/url"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/gate"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/session"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/supa"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/web"
)

// The PKCE flows: an emailed link (sign-up, resend, reset, change of address) or an OAuth
// sign-in starts here with a verifier this browser keeps (session.KeepVerifier), and
// /auth/callback finishes it.
// Ports web/app/auth/callback/route.ts and signInWithProviderAction (web/lib/auth/actions.ts).

// The OAuth providers the app offers: Google only. Sign in with Apple was ruled out 2026-12-23
// (docs/BRD.md §6.1), so its name is refused like any other we do not know.
var providerLabel = map[string]string{"google": "Google"}

func isProvider(v string) bool { _, ok := providerLabel[v]; return ok }

// isIdentityCollision is GoTrue saying "this social identity's address already has an account,
// and I will not link them for you": Screen 2.1.8's way in. Supabase links automatically when
// the existing address is confirmed, so reaching this means the match proved nothing.
func isIdentityCollision(code string) bool {
	switch code {
	case "identity_already_exists", "email_exists", "user_already_exists":
		return true
	}
	return false
}

func (a *area) providerEnabled(p string) bool {
	return p == "google" && a.Config.GoogleAuthEnabled
}

func (a *area) mountCallback(rt *gate.Router) error {
	// Start an OAuth sign-in (Screens 2.1.1, 2.1.2, 2.0.6): the social button posts here with
	// the form's next. A provider that is off, or a server with no Supabase, answers 204 and
	// the browser stays where it was, as Next's action returned without a word: the button
	// is already drawn disabled, and anyone past that is posting by hand.
	rt.Public("POST /auth/oauth", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		form, ok := web.Form(w, r)
		if !ok {
			return
		}
		provider := form.Get("provider")
		if !isProvider(provider) || !a.providerEnabled(provider) || a.off {
			w.Header().Set("Cache-Control", web.NoStore)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		p := supa.NewPKCE()
		a.Sessions.KeepVerifier(w, p)
		// The provider rides on the callback URL so a collision can name it on 2.1.8; GoTrue's
		// error redirect does not carry it. Not personal data, unlike the address.
		target := a.Supa.AuthorizeURL(provider, a.callbackURL(postedNext(form), provider), p)
		w.Header().Set("Cache-Control", web.NoStore)
		http.Redirect(w, r, target, http.StatusSeeOther)
	}))

	// Finish a PKCE flow: an emailed link (via GoTrue's /verify) or a provider sends the
	// browser here with ?code=. A failure goes to /login with nothing appended: GoTrue's
	// error_description is not traveler-facing copy, and echoing it would let a crafted link
	// put any text on the sign-in page.
	rt.Public("GET /auth/callback", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		next := gate.SafeNext(q.Get("next"), "/dashboard")
		provider := q.Get("provider")
		w.Header().Set("Referrer-Policy", "no-referrer") // the URL carries a one-time code

		// The provider refused before there was a code; GoTrue sends its own error parameters.
		if isIdentityCollision(q.Get("error_code")) && isProvider(provider) {
			web.SeeOther(w, r, "/link-account?provider="+url.QueryEscape(provider))
			return
		}

		exchanged, otherBrowser := false, false
		if code := q.Get("code"); code != "" && !a.off {
			verifier := a.Sessions.Verifier(w, r)
			if verifier == "" {
				// Another browser, or the cookie ran out: the link can only be finished where
				// it was asked for ("only in the browser you opened them in").
				a.Log.Warn("auth callback without a verifier")
				otherBrowser = true
			} else {
				tok, err := a.Supa.ExchangeCode(r.Context(), code, verifier, session.Who(r))
				if err != nil {
					a.logErr("auth callback exchange failed", err)
					if isIdentityCollision(supa.AsAuthError(err).Code) && isProvider(provider) {
						web.SeeOther(w, r, "/link-account?provider="+url.QueryEscape(provider))
						return
					}
				} else {
					a.Sessions.ClearVerifier(w) // spent
					a.Sessions.Start(w, tok)
					exchanged = true
					next = a.afterLink(r, tok, next)
				}
			}
		}
		if exchanged {
			web.SeeOther(w, r, next)
			return
		}
		if otherBrowser {
			// The email may just have been confirmed all the same: GoTrue does that before it
			// sends the browser here. Say how to carry on.
			web.SetFlash(w, flashOtherBrowser, a.SecureCookies)
		}
		web.SeeOther(w, r, "/login")
	}))
	return nil
}
