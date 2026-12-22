package session

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/supa"
)

// The verifier cookie of a PKCE flow: an emailed link (sign-up, resend, reset, change of
// address) or an OAuth sign-in starts with a verifier this browser keeps, and /auth/callback
// finishes it. It lives here because two areas start flows: the auth screens, and the public
// sign-up gate (/join).
//
// HttpOnly, so no script can read it; Lax, so it comes back on the top-level redirect from
// GoTrue or the provider; an hour, as long as an emailed link lives. One slot: a newer flow
// replaces an older one, and GoTrue replaces the older email's token too, so the two agree
// about which link still works.
//
// A password-reset flow is marked as one, in the same value, so the callback knows what kind
// of link it is finishing and a newer flow of another kind always replaces the mark too.
const (
	VerifierCookie       = "sta-pkce"
	SecureVerifierCookie = "__Host-sta-pkce"
	verifierMaxAge       = 3600
	recoveryMark         = "recovery."
)

var verifierShape = regexp.MustCompile(`^(recovery\.)?[0-9a-f]{43,128}$`)

func (m *Manager) verifierName() string {
	if m.secure {
		return SecureVerifierCookie
	}
	return VerifierCookie
}

// KeepVerifier stores a flow's verifier in this browser. Call it only once the email or the
// redirect it belongs to has actually gone out, so a refused request leaves the browser's
// earlier flow alone.
func (m *Manager) KeepVerifier(w http.ResponseWriter, p supa.PKCE) { m.keepVerifier(w, p.Verifier) }

// KeepRecoveryVerifier is KeepVerifier for a password-reset email.
func (m *Manager) KeepRecoveryVerifier(w http.ResponseWriter, p supa.PKCE) {
	m.keepVerifier(w, recoveryMark+p.Verifier)
}

func (m *Manager) keepVerifier(w http.ResponseWriter, value string) {
	http.SetCookie(w, &http.Cookie{
		Name: m.verifierName(), Value: value, Path: "/", MaxAge: verifierMaxAge,
		HttpOnly: true, Secure: m.secure, SameSite: http.SameSiteLaxMode,
	})
}

// Verifier reads this browser's verifier, and whether a password reset started it. It is cleared only after an exchange WORKS: a
// failed one (a crafted /auth/callback?code=... link, a scanner, a stale code) must not burn
// the verifier a genuine email link in flight still needs. Reusing a verifier is harmless:
// each code is tied to its own flow, whose challenge only that flow's verifier answers. A
// malformed cookie is cleared.
func (m *Manager) Verifier(w http.ResponseWriter, r *http.Request) (verifier string, recovery bool) {
	c, err := r.Cookie(m.verifierName())
	if err != nil {
		return "", false
	}
	if !verifierShape.MatchString(c.Value) {
		m.ClearVerifier(w)
		return "", false
	}
	return strings.CutPrefix(c.Value, recoveryMark)
}

// ClearVerifier forgets the flow: it is finished, or the visitor signed out.
func (m *Manager) ClearVerifier(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: m.verifierName(), Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: m.secure, SameSite: http.SameSiteLaxMode,
	})
}
