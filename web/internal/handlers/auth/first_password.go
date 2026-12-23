package auth

import (
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/session"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/supa"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/web"
)

// Choosing a first password (Data-Model §5.1.1, Screen Inventory §2.1.5).
//
// The database clears a login's password the first time its email is proven, and again when the
// email changes. The link that proves the mailbox signs the person in, and from there they
// choose the password they will use. Both places a link can finish (/auth/confirm and
// /auth/callback) send them to /reset-password for it before anywhere else.
//
// WHETHER A LOGIN HAS A PASSWORD IS THE DATABASE'S ANSWER, asked with the visitor's own token
// and about nobody else. Nothing in the address, the form or a cookie can claim it. With no
// answer, the form asks for the current password as it does for everybody.

const resetPath = "/reset-password"

const (
	firstPasswordOverline = "ONE LAST STEP"
	firstPasswordTitle    = "Choose your password"
	firstPasswordSub      = "Your email is confirmed. Pick the password you'll sign in with from here on: at least 12 characters with a number."
	firstPasswordButton   = "Save my password"
	firstPasswordPending  = "Saving your password…"
)

var flashOtherBrowser = web.NewFlash("auth.callback.other-browser",
	"That link opened in a different browser from the one you started in. If you were confirming your email, tap “Forgot?” to choose your password.")

// needsFirstPassword asks the database whether this session's own login signs in by email and
// has no password yet.
func (a *area) needsFirstPassword(r *http.Request, accessToken string) bool {
	needs, err := supa.RPC[bool](r.Context(), a.Supa, accessToken, "my_login_needs_password", nil)
	if err != nil {
		a.Log.Warn("auth: could not read whether the login has a password", "err", err)
		return false
	}
	return needs
}

// afterLink is where a link that has just opened a session sends the person: to choose a
// password when the login has none, or on to next. Somebody who came in with Google or Apple is
// already signed in the way they chose, so they are not asked.
func (a *area) afterLink(r *http.Request, tok supa.Tokens, next string) string {
	if next == resetPath || strings.HasPrefix(next, resetPath+"?") {
		return next
	}
	claims, err := supa.ReadClaims(tok.AccessToken) // straight from GoTrue, not from the browser
	if err == nil && slices.ContainsFunc(claims.AMR, func(e supa.AMREntry) bool { return e.Method == "oauth" }) {
		return next
	}
	if !a.needsFirstPassword(r, tok.AccessToken) {
		return next
	}
	if next == "/dashboard" {
		return resetPath
	}
	return resetPath + "?next=" + url.QueryEscape(next)
}

// passwordProof is what lets a session set a new password.
type passwordProof int

const (
	proofCurrent passwordProof = iota // the current password, typed again
	proofLink                         // a reset link that still counts
	proofNone                         // the login has no password to ask for
)

func (a *area) proofFor(r *http.Request, st session.State) passwordProof {
	switch {
	case !st.SignedIn:
		return proofCurrent
	case a.recovery.holds(st):
		return proofLink
	case a.needsFirstPassword(r, st.AccessToken):
		return proofNone
	}
	return proofCurrent
}
