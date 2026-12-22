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
// Inventory §2.1.5). A session a reset link opened, by /auth/callback or /auth/confirm, holds a
// short-lived proof (recovery.go) and the form works as it always has. Any other session sees
// one more field, "Current password", and nothing changes until that password is right.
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
		[]string{"title", "sub", "expired", "form"},
		formSlots("form"), []string{"current"}, fieldSlots("current-password", false),
		fieldSlots("password", true), fieldSlots("confirm-password", false),
	),
}

const (
	resetExpiredTitle   = "That link has expired"
	resetCurrentMissing = "Type the password you use now. If it's slipped your mind, sign out and ask for a reset link."
	resetCurrentWrong   = "That current password didn't match. Try it once more, or sign out and ask for a reset link."
)

// resetViaChallenge is where a half-assured recovery session goes first.
var resetViaChallenge = shell.MFAChallengePath + "?next=" + url.QueryEscape("/reset-password")

// halfAssured: signed in, a verified factor on the account, not answered on this session.
func halfAssured(st session.State) bool { return gate.AssuranceOf(st) == gate.Required }

func (a *area) mountReset(rt *gate.Router) error {
	tmpl, err := a.Pages.Template(resetSpec.File)
	if err != nil {
		return err
	}
	show := func(w http.ResponseWriter, r *http.Request, status int, signedIn, askCurrent bool, errs validate.Errors, formError *web.AuthMessage) {
		d := tmpl.New()
		if !signedIn {
			// Opened without a recovery session: an expired link, a link opened in another
			// browser, or someone who came here directly.
			d.Text("title", resetExpiredTitle)
			d.Remove("sub")
			d.Keep("expired")
			d.Remove("form")
			a.render(w, r, d, status, noIndex)
			return
		}
		d.Keep("title")
		d.Keep("sub")
		d.Remove("expired")
		d.Keep("form")
		fillFormError(d, "form", formError)
		if askCurrent {
			d.Keep("current")
			fillFields(d, errs, field{slot: "current-password", id: "currentPassword", key: "currentPassword"})
		} else {
			d.Remove("current")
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
		show(w, r, http.StatusOK, a.off || st.SignedIn || st.Unavailable, a.needsCurrent(r, st), nil, nil)
	}))

	rt.Public("POST /reset-password", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		form, ok := web.Form(w, r)
		if !ok {
			return
		}
		password, errs := validate.PasswordPair(form.Get("password"), form.Get("confirmPassword"))
		if a.off {
			if !errs.Empty() {
				show(w, r, http.StatusUnprocessableEntity, true, false, errs, nil)
				return
			}
			show(w, r, http.StatusServiceUnavailable, true, false, nil, notConfigured())
			return
		}

		// Checked again here, not trusted from the render: the session can lapse between the
		// two, and "your password is updated" for a request that updated nothing is the worst
		// possible outcome. The proof can run out too, and then the form asks.
		st := a.loadSession(w, r)
		switch {
		case st.Unavailable:
			show(w, r, http.StatusServiceUnavailable, true, false, nil, msg(web.AuthError(web.Unknown)))
			return
		case !st.SignedIn:
			show(w, r, http.StatusUnprocessableEntity, true, false, nil, msg(web.AuthError(web.SessionExpired)))
			return
		case halfAssured(st):
			web.SeeOther(w, r, resetViaChallenge)
			return
		}

		ask := a.needsCurrent(r, st)
		current := form.Get("currentPassword")
		if ask && current == "" {
			if errs == nil {
				errs = validate.Errors{}
			}
			errs["currentPassword"] = []string{resetCurrentMissing}
		}
		if !errs.Empty() {
			show(w, r, http.StatusUnprocessableEntity, true, ask, errs, nil)
			return
		}
		if ask {
			if err := a.checkCurrent(r, st, current); err != nil {
				a.logErr("auth current password check failed", err)
				m := mapErr(err)
				if m.Kind == web.InvalidCredentials {
					show(w, r, http.StatusUnprocessableEntity, true, true, validate.Errors{"currentPassword": {resetCurrentWrong}}, nil)
					return
				}
				show(w, r, statusFor(m), true, true, nil, &m)
				return
			}
		}

		if err := a.Supa.UpdatePassword(r.Context(), st.AccessToken, password, session.Who(r)); err != nil {
			a.logErr("auth password update failed", err)
			if supa.AsAuthError(err).Code == "insufficient_aal" {
				web.SeeOther(w, r, resetViaChallenge) // a factor this session has not answered
				return
			}
			m := mapErr(err)
			if m.Kind == web.WeakPassword {
				show(w, r, http.StatusUnprocessableEntity, true, ask, validate.Errors{"password": {m.Message}}, nil)
				return
			}
			show(w, r, statusFor(m), true, ask, nil, &m)
			return
		}
		a.recovery.clear(w) // one link, one new password
		// They are signed in already, so there is nothing to sign in to.
		web.SeeOther(w, r, "/dashboard")
	}))
	return nil
}

// endCheckWithin bounds the sign-out that follows a password check.
const endCheckWithin = 5 * time.Second

// needsCurrent: signed in, but not by a reset link this browser can still show proof of.
func (a *area) needsCurrent(r *http.Request, st session.State) bool {
	return st.SignedIn && !a.recovery.holds(r, st.User.ID)
}

// checkCurrent asks GoTrue whether password is the signed-in account's own, by signing in with
// it: GoTrue has no other way to ask, and its limit on wrong passwords comes with it. The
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
