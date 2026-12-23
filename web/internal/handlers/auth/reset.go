package auth

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/gate"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/page"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/session"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/shell"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/supa"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/validate"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/web"
)

// Screen 2.1.5 Reset Password (web/app/(auth)/reset-password).
//
// The authority for WHOSE password changes is the session, never anything in the form: there
// is no email field and no token field, which would make a password-reset oracle and would not
// be trusted anyway. The route is deliberately neither protected (the person arriving may look
// signed out for a moment) nor auth-only (a recovery session IS a session, and auth-only would
// bounce them to the dashboard).
//
// Being signed in is not enough to change the password (owner ruling 2026-12-22, Screen
// Inventory §2.1.5). For a session a reset link opened, the form works as it always has, for ten
// minutes and one change (recovery.go). Any other session sees one more field, "Current
// password", and nothing changes until that password is right. Somebody who has forgotten it, or
// who only signs in with Google or Apple, has a reset link mailed from the same page.
//
// A login that signs in by email and has no password yet has nothing to be asked for: the page
// is then "Choose your password" (first_password.go), where the link that proved the mailbox
// sends them.
//
// A DELIBERATE DEPARTURE FROM NEXT, because it was a lockout: with a verified factor on the
// account, the recovery session is only aal1, and GoTrue refuses the password change with
// insufficient_aal. Next mapped that to "That email and password don't match", so anyone with
// two-factor who forgot their password (every advisor: agent MFA is required) could never
// reset it. Here such a session answers its factor first: /login/mfa, then back to this form,
// now aal2, where the change goes through. Somebody who has lost the factor too is the
// challenge page's "Lost your authenticator?" case, as before.

var resetSpec = page.Spec{
	File:   "auth/reset-password.html",
	Layout: shell.Auth,
	Slots: slots(
		[]string{"overline", "title", "sub", "expired", "form", "next", "submit", "link"},
		formSlots("form"), []string{"current"}, fieldSlots("current-password", false),
		fieldSlots("password", true), fieldSlots("confirm-password", false),
	),
}

const (
	resetExpiredTitle   = "That link has expired"
	resetCurrentMissing = "Type the password you use now. If it's slipped your mind, ask for a reset link below."
	resetCurrentWrong   = "That current password didn't match. Try it once more, or ask for a reset link below."
)

// resetTooManyWrong is the form's answer once an account has used its tries.
var resetTooManyWrong = web.AuthMessage{
	Kind:    web.RateLimited,
	Message: "Let's try another way. Ask for a reset link below, and you can set a new password from your email.",
}

var flashResetLinkSent = web.NewFlash("auth.reset.link-sent", "Your link is on its way. Open it in this browser and you can set your new password.")

// resetViaChallenge is where a half-assured recovery session goes first.
var resetViaChallenge = shell.MFAChallengePath + "?next=" + url.QueryEscape(resetPath)

// halfAssured: signed in, a verified factor on the account, not answered on this session.
func halfAssured(st session.State) bool { return gate.AssuranceOf(st) == gate.Required }

func (a *area) mountReset(rt *gate.Router) error {
	tmpl, err := a.Pages.Template(resetSpec.File)
	if err != nil {
		return err
	}
	show := func(w http.ResponseWriter, r *http.Request, status int, signedIn bool, proof passwordProof, errs validate.Errors, formError *web.AuthMessage) {
		d := tmpl.New()
		if !signedIn {
			// Opened without a recovery session: an expired link, a link opened in another
			// browser, or someone who came here directly.
			d.Keep("overline")
			d.Text("title", resetExpiredTitle)
			d.Remove("sub")
			d.Keep("expired")
			d.Remove("form")
			d.Remove("link")
			a.render(w, r, d, status, noIndex)
			return
		}
		if proof == proofNone && !a.off {
			d.Text("overline", firstPasswordOverline)
			d.Text("title", firstPasswordTitle)
			d.Text("sub", firstPasswordSub)
			d.Text("submit", firstPasswordButton)
			d.Attr("submit", "data-pending-label", firstPasswordPending)
		} else {
			d.Keep("overline")
			d.Keep("title")
			d.Keep("sub")
			d.Keep("submit")
		}
		d.Remove("expired")
		d.Keep("form")
		d.Attr("next", "value", resetNext(r))
		fillFormError(d, "form", formError)
		if proof == proofCurrent {
			d.Keep("current")
			d.Keep("link")
			fillFields(d, errs, field{slot: "current-password", id: "currentPassword", key: "currentPassword"})
		} else {
			d.Remove("current")
			d.Remove("link")
		}
		fillFields(d, errs, field{slot: "password", hint: true}, field{slot: "confirm-password", id: "confirmPassword", key: "confirmPassword"})
		a.render(w, r, d, status, noIndex)
	}

	rt.Public("GET /reset-password", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Before Supabase exists there is nothing to ask, and the design is still worth seeing.
		st := a.loadSession(w, r)
		if halfAssured(st) {
			web.SeeOther(w, r, resetViaChallenge)
			return
		}
		show(w, r, http.StatusOK, a.off || st.SignedIn || st.Unavailable, a.shownProof(r, st), nil, nil)
	}))

	rt.Public("POST /reset-password", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		form, ok := web.Form(w, r)
		if !ok {
			return
		}
		password, errs := validate.PasswordPair(form.Get("password"), form.Get("confirmPassword"))
		if a.off {
			if !errs.Empty() {
				show(w, r, http.StatusUnprocessableEntity, true, proofLink, errs, nil)
				return
			}
			show(w, r, http.StatusServiceUnavailable, true, proofLink, nil, notConfigured())
			return
		}

		// Checked again here, not trusted from the render: the session can lapse between the
		// two, and "your password is updated" for a request that updated nothing is the worst
		// possible outcome. The proof can run out too, and then the form asks.
		st := a.loadSession(w, r)
		switch {
		case st.Unavailable:
			show(w, r, http.StatusServiceUnavailable, true, proofLink, nil, msg(web.AuthError(web.Unknown)))
			return
		case !st.SignedIn:
			show(w, r, http.StatusUnprocessableEntity, true, proofLink, nil, msg(web.AuthError(web.SessionExpired)))
			return
		case halfAssured(st):
			web.SeeOther(w, r, resetViaChallenge)
			return
		}

		proof := a.proofFor(r, st)
		ask := proof == proofCurrent
		current := form.Get("currentPassword")
		if ask && current == "" {
			if errs == nil {
				errs = validate.Errors{}
			}
			errs["currentPassword"] = []string{resetCurrentMissing}
		}
		if !errs.Empty() {
			show(w, r, http.StatusUnprocessableEntity, true, proof, errs, nil)
			return
		}
		if proof == proofLink && !a.recovery.claim(st) {
			// Another post used the link's one change a moment ago.
			show(w, r, http.StatusUnprocessableEntity, true, proofCurrent, validate.Errors{"currentPassword": {resetCurrentMissing}}, nil)
			return
		}
		if ask {
			if !a.wrong.try(st.User.ID) {
				show(w, r, http.StatusUnprocessableEntity, true, proofCurrent, nil, &resetTooManyWrong)
				return
			}
			err := a.checkCurrent(r, st, current)
			if err == nil || mapErr(err).Kind != web.InvalidCredentials {
				a.wrong.notWrong(st.User.ID)
			}
			if err != nil {
				a.logErr("auth current password check failed", err)
				m := mapErr(err)
				if m.Kind == web.InvalidCredentials {
					show(w, r, http.StatusUnprocessableEntity, true, proofCurrent, validate.Errors{"currentPassword": {resetCurrentWrong}}, nil)
					return
				}
				show(w, r, statusFor(m), true, proofCurrent, nil, &m)
				return
			}
		}

		if err := a.Supa.UpdatePassword(r.Context(), st.AccessToken, password, session.Who(r)); err != nil {
			a.logErr("auth password update failed", err)
			if s := supa.AsAuthError(err).Status; proof == proofLink && s >= 400 && s < 500 {
				// Refused, so nothing changed and the link still has its one change. After
				// anything else (no answer, a 5xx) it may have gone through: spent.
				a.recovery.release(st)
			}
			if supa.AsAuthError(err).Code == "insufficient_aal" {
				web.SeeOther(w, r, resetViaChallenge) // a factor this session has not answered
				return
			}
			m := mapErr(err)
			if m.Kind == web.WeakPassword {
				show(w, r, http.StatusUnprocessableEntity, true, proof, validate.Errors{"password": {m.Message}}, nil)
				return
			}
			show(w, r, statusFor(m), true, a.shownProof(r, st), nil, &m)
			return
		}
		// They are signed in already, so there is nothing to sign in to.
		web.SeeOther(w, r, resetNext(r))
	}))

	// "Email me a reset link", from the form that asked for a current password. It goes to the
	// account's own address, whatever the form says, and the visitor stays signed in.
	rt.Public("POST /reset-password/link", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := web.Form(w, r); !ok {
			return
		}
		st := a.loadSession(w, r)
		switch {
		case a.off:
			show(w, r, http.StatusServiceUnavailable, true, proofLink, nil, notConfigured())
			return
		case st.Unavailable:
			show(w, r, http.StatusServiceUnavailable, true, proofLink, nil, msg(web.AuthError(web.Unknown)))
			return
		case !st.SignedIn:
			web.SeeOther(w, r, "/forgot-password")
			return
		case halfAssured(st):
			web.SeeOther(w, r, resetViaChallenge)
			return
		}
		p := supa.NewPKCE()
		if err := a.Supa.Recover(r.Context(), st.User.Email, a.callbackURL("/reset-password", ""), p, session.Who(r)); err != nil {
			a.logErr("auth password reset request failed", err)
			m := mapErr(err)
			if m.Kind == web.InvalidCredentials {
				m = web.AuthError(web.Unknown) // a refusal of the request, not of a password
			}
			show(w, r, statusFor(m), true, a.shownProof(r, st), nil, &m)
			return
		}
		a.Sessions.KeepVerifier(w, p)
		web.SetFlash(w, flashResetLinkSent, a.SecureCookies)
		web.SeeOther(w, r, "/reset-password")
	}))
	return nil
}

// endCheckWithin bounds the sign-out that follows a password check.
const endCheckWithin = 5 * time.Second

// shownProof is proofFor for drawing the page. A session nobody could read (Supabase is down)
// draws the plain form.
func (a *area) shownProof(r *http.Request, st session.State) passwordProof {
	if !st.SignedIn {
		return proofLink
	}
	return a.proofFor(r, st)
}

// resetNext is where the person goes once the password is saved: the form's own next, or the
// address's when the page is first drawn.
func resetNext(r *http.Request) string {
	raw := r.URL.Query().Get("next")
	if r.Method == http.MethodPost {
		raw = r.PostForm.Get("next")
	}
	return gate.SafeNext(raw, "/dashboard")
}

// checkCurrent asks GoTrue whether password is the signed-in account's own, by signing in with
// it: GoTrue has no other way to ask. The
// address is the session's, never the form's. The session that opens is ended at once and never
// written to the browser, which keeps the one it had.
func (a *area) checkCurrent(r *http.Request, st session.State, password string) error {
	tok, err := a.Supa.SignIn(r.Context(), st.User.Email, password, session.Who(r))
	if err != nil {
		return err
	}
	// Ended even if the visitor has gone: this session belongs to nobody.
	ctx, cancel := withTimeout(context.WithoutCancel(r.Context()), endCheckWithin)
	defer cancel()
	if err := a.Supa.SignOut(ctx, tok.AccessToken, session.Who(r)); err != nil {
		a.Log.Warn("auth current password check: its session was not ended")
	}
	return nil
}
