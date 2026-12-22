package auth_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// Who may set a new password at /reset-password (owner ruling 2026-12-22): somebody a reset
// link signed in, within ten minutes and once, or somebody who types the password it replaces.

const currentField = `name="currentPassword"`

// openResetLink gives the client the session an advisor's reset link opens, for tok. GoTrue
// is taken to list such a session as "otp" (recovery.go), so tok need not say "recovery".
func (c *client) openResetLink(t *testing.T, tok string) {
	t.Helper()
	c.openEmailLink(t, tok, "recovery")
}

func (c *client) openEmailLink(t *testing.T, tok, typ string) {
	t.Helper()
	c.hn.f.on("POST /auth/v1/verify", 200, map[string]any{"access_token": tok, "refresh_token": "rt-link"})
	where(t, c.post("/auth/confirm", url.Values{"token_hash": {strings.Repeat("ab", 28)}, "type": {typ}, "next": {"/reset-password"}}), 303, "/reset-password")
}

// finishCallback finishes a PKCE flow this browser started, giving it tok's session.
func (c *client) finishCallback(t *testing.T, tok, query string) {
	t.Helper()
	c.hn.f.on("POST /auth/v1/token", 200, map[string]any{"access_token": tok, "refresh_token": "rt-code"})
	where(t, c.get("/auth/callback?code=abc&next=/reset-password"+query), 303, "/reset-password")
}

// askForReset is the visitor's own "forgot password".
func (c *client) askForReset() {
	c.hn.f.on("POST /auth/v1/recover", 200, map[string]any{})
	c.post("/forgot-password", url.Values{"email": {jordan}})
}

// newPassword is the reset form as posted; current is left out when it is "-".
func newPassword(current string) url.Values {
	v := url.Values{"password": {"StillWaters22"}, "confirmPassword": {"StillWaters22"}}
	if current != "-" {
		v.Set("currentPassword", current)
	}
	return v
}

func resetHarness(t *testing.T, toks ...string) (*harness, *client) {
	t.Helper()
	hn := newHarness(t, opts{google: true})
	for _, tok := range toks {
		hn.f.user(tok, fakeUser{ID: "u1", Email: jordan})
	}
	hn.f.on("PUT /auth/v1/user", 200, map[string]any{"id": "u1"})
	return hn, hn.client()
}

func changes(hn *harness) int { return len(hn.f.seen("PUT /auth/v1/user")) }

func passwordChecks(hn *harness) (out []call) {
	for _, c := range hn.f.seen("POST /auth/v1/token") {
		if c.Query.Get("grant_type") == "password" {
			out = append(out, c)
		}
	}
	return out
}

// refused: the form asks for the current password, and a post without it changes nothing.
func refused(t *testing.T, c *client) {
	t.Helper()
	before := changes(c.hn)
	has(t, c.get("/reset-password"), "Current password", currentField)
	rec := c.post("/reset-password", newPassword("-"))
	if rec.Code != 422 {
		t.Errorf("a new password with no proof = %d, want 422", rec.Code)
	}
	has(t, rec, "Type the password you use now", currentField)
	if changes(c.hn) != before {
		t.Error("the password was changed")
	}
}

func TestResetPasswordNeedsRecoverySession(t *testing.T) {
	recovery := func(id string, ago time.Duration) string {
		return tokenWith("u1", "aal1", id, amr("recovery", ago))
	}

	t.Run("a reset link, by /auth/callback", func(t *testing.T) {
		tok := recovery("s1", time.Minute)
		_, c := resetHarness(t, tok)
		c.askForReset()
		c.finishCallback(t, tok, "")
		hasNot(t, c.get("/reset-password"), currentField)
		// A typo in the form keeps the proof.
		hasNot(t, c.post("/reset-password", url.Values{"password": {"StillWaters22"}, "confirmPassword": {"other"}}), currentField)
		where(t, c.post("/reset-password", newPassword("-")), 303, "/dashboard")
	})
	t.Run("a reset link from the advisor, by /auth/confirm", func(t *testing.T) {
		tok := tokenWith("u1", "aal1", "s1", amr("otp", 0))
		_, c := resetHarness(t, tok)
		c.openResetLink(t, tok)
		hasNot(t, c.get("/reset-password"), currentField)
		where(t, c.post("/reset-password", newPassword("-")), 303, "/dashboard")
	})

	// Everything else that opens a session. Each finishes the way it really would, and the
	// callback cases also with a reset asked for in the same browser just before.
	t.Run("a password sign-in", func(t *testing.T) {
		tok := tokenWith("u1", "aal1", "s1", amr("password", 0))
		_, c := resetHarness(t, tok)
		c.askForReset()
		c.signIn(t, jordan, jordanPW, tok)
		refused(t, c)
	})
	t.Run("a sign-up confirmation", func(t *testing.T) {
		tok := tokenWith("u1", "aal1", "s1", amr("email/signup", 0))
		_, c := resetHarness(t, tok)
		c.askForReset()
		c.finishCallback(t, tok, "")
		refused(t, c)
	})
	for name, query := range map[string]string{"Google": "&provider=google", "Google, with no provider in the address": ""} {
		t.Run(name, func(t *testing.T) {
			tok := tokenWith("u1", "aal1", "s1", amr("oauth", 0))
			_, c := resetHarness(t, tok)
			c.post("/auth/oauth", url.Values{"provider": {"google"}})
			c.finishCallback(t, tok, query)
			refused(t, c)
		})
	}
	for _, typ := range []string{"magiclink", "invite"} {
		t.Run("an emailed "+typ, func(t *testing.T) {
			tok := tokenWith("u1", "aal1", "s1", amr("otp", 0))
			_, c := resetHarness(t, tok)
			c.openEmailLink(t, tok, typ)
			refused(t, c)
		})
	}
	t.Run("a reset link opened eleven minutes ago", func(t *testing.T) {
		tok := recovery("s1", 11*time.Minute)
		_, c := resetHarness(t, tok)
		c.askForReset()
		c.finishCallback(t, tok, "")
		refused(t, c)
	})
	t.Run("a reset link in another session of the same account", func(t *testing.T) {
		link, ordinary := tokenWith("u1", "aal1", "s1", amr("otp", 0)), tokenWith("u1", "aal1", "s2", amr("password", 0))
		hn, c := resetHarness(t, link, ordinary)
		c.openResetLink(t, link)
		other := hn.client()
		other.signIn(t, jordan, jordanPW, ordinary)
		for name, ck := range c.cookies { // every other cookie the first browser holds
			if name != "sta-session" {
				other.cookies[name] = ck
			}
		}
		refused(t, other)
		// And the link's own session still has its proof.
		hasNot(t, c.get("/reset-password"), currentField)
	})
	t.Run("a session with no id", func(t *testing.T) {
		tok := tokenWith("u1", "aal1", "", amr("recovery", 0))
		_, c := resetHarness(t, tok)
		c.askForReset()
		c.finishCallback(t, tok, "")
		refused(t, c)
	})
}

// One link, one change: the server remembers, whatever the browser sends back.
func TestAResetLinkIsGoodForOneChange(t *testing.T) {
	for name, tok := range map[string]string{
		"callback": tokenWith("u1", "aal1", "s1", amr("recovery", 0)),
		"confirm":  tokenWith("u1", "aal1", "s1", amr("otp", 0)),
	} {
		open := func(t *testing.T) (*harness, *client) {
			hn, c := resetHarness(t, tok)
			if name == "callback" {
				c.askForReset()
				c.finishCallback(t, tok, "")
			} else {
				c.openResetLink(t, tok)
			}
			return hn, c
		}
		t.Run(name+", twice", func(t *testing.T) {
			_, c := open(t)
			where(t, c.post("/reset-password", newPassword("-")), 303, "/dashboard")
			refused(t, c)
		})
		t.Run(name+", many at once", func(t *testing.T) {
			hn, c := open(t)
			var wg sync.WaitGroup
			for range 20 {
				wg.Go(func() {
					req := httptest.NewRequest("POST", "/reset-password", strings.NewReader(newPassword("-").Encode()))
					req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
					req.Header.Set("Sec-Fetch-Site", "same-origin")
					req.AddCookie(c.cookies["sta-session"])
					hn.h.ServeHTTP(httptest.NewRecorder(), req)
				})
			}
			wg.Wait()
			if n := changes(hn); n != 1 {
				t.Errorf("%d changes, want 1", n)
			}
		})
		t.Run(name+", a refused password is not the one change", func(t *testing.T) {
			hn, c := open(t)
			hn.f.on("PUT /auth/v1/user", 422, map[string]any{"code": "weak_password"})
			hasNot(t, c.post("/reset-password", newPassword("-")), currentField)
			hn.f.on("PUT /auth/v1/user", 200, map[string]any{"id": "u1"})
			where(t, c.post("/reset-password", newPassword("-")), 303, "/dashboard")
			refused(t, c)
		})
		t.Run(name+", an unknown outcome spends it", func(t *testing.T) {
			hn, c := open(t)
			hn.f.on("PUT /auth/v1/user", 503, map[string]any{}) // it may have gone through
			c.post("/reset-password", newPassword("-"))
			hn.f.on("PUT /auth/v1/user", 200, map[string]any{"id": "u1"})
			refused(t, c)
		})
	}
}

// The reset link's proof survives the second factor, which advisors always have.
func TestResetLinkProofSurvivesTheChallenge(t *testing.T) {
	const factor = "0195a2c0-1a00-7000-8000-0000000000f1"
	aal1 := tokenWith("u1", "aal1", "s1", amr("recovery", time.Minute))
	aal2 := tokenWith("u1", "aal2", "s1", amr("totp", 0), amr("recovery", time.Minute))
	hn, c := resetHarness(t)
	u := fakeUser{ID: "u1", Email: jordan, Factors: []map[string]any{{"id": factor, "factor_type": "totp", "status": "verified"}}}
	hn.f.user(aal1, u)
	hn.f.user(aal2, u)
	hn.f.on("POST /auth/v1/factors/"+factor+"/challenge", 200, map[string]any{"id": "ch1"})
	hn.f.on("POST /auth/v1/factors/"+factor+"/verify", 200, map[string]any{"access_token": aal2, "refresh_token": "r2"})

	c.askForReset()
	c.finishCallback(t, aal1, "")
	where(t, c.get("/reset-password"), 303, "/login/mfa?next=%2Freset-password")
	where(t, c.post("/login/mfa", url.Values{"code": {"654321"}, "next": {"/reset-password"}}), 303, "/reset-password")
	hasNot(t, c.get("/reset-password"), currentField)
	where(t, c.post("/reset-password", newPassword("-")), 303, "/dashboard")
}

func TestResetWithTheCurrentPassword(t *testing.T) {
	tok, check := token("u1", "aal1"), tokenWith("u1", "aal1", "s-check", amr("password", 0))

	t.Run("wrong: refused, kindly", func(t *testing.T) {
		hn, c := resetHarness(t, tok)
		c.signIn(t, jordan, jordanPW, tok)
		session := c.cookies["sta-session"].Value
		hn.f.on("POST /auth/v1/token", 400, map[string]any{"code": "invalid_credentials"})
		rec := c.post("/reset-password", newPassword("NotTheOne11"))
		if rec.Code != 422 || changes(hn) != 0 {
			t.Errorf("status %d, %d changes", rec.Code, changes(hn))
		}
		has(t, rec, esc("That current password didn't match."), currentField)
		hasNot(t, rec, "NotTheOne11", "StillWaters22")
		if c.cookies["sta-session"].Value != session {
			t.Error("a refusal touched the session")
		}
	})
	t.Run("missing: nothing is asked", func(t *testing.T) {
		hn, c := resetHarness(t, tok)
		c.signIn(t, jordan, jordanPW, tok)
		before := len(passwordChecks(hn))
		refused(t, c)
		if len(passwordChecks(hn)) != before {
			t.Error("a missing password was sent to the auth server")
		}
	})
	t.Run("right: it works, and the check's session is ended", func(t *testing.T) {
		hn, c := resetHarness(t, tok)
		c.signIn(t, jordan, jordanPW, tok)
		session := c.cookies["sta-session"].Value
		hn.f.on("POST /auth/v1/token", 200, map[string]any{"access_token": check, "refresh_token": "rt-check"})
		where(t, c.post("/reset-password", newPassword(jordanPW)), 303, "/dashboard")
		checks := passwordChecks(hn)
		if last := checks[len(checks)-1]; last.Body["email"] != jordan || last.Body["password"] != jordanPW {
			t.Errorf("checked %v, want this account's own address", last.Body["email"])
		}
		put := hn.f.seen("PUT /auth/v1/user")
		if len(put) != 1 || put[0].Header.Get("Authorization") != "Bearer "+tok {
			t.Errorf("update = %+v, want one, on the visitor's own session", put)
		}
		if c.cookies["sta-session"].Value != session {
			t.Error("the check's session replaced the visitor's")
		}
		out := hn.f.seen("POST /auth/v1/logout")
		if len(out) != 1 || out[0].Header.Get("Authorization") != "Bearer "+check || out[0].Query.Get("scope") != "local" {
			t.Errorf("logout = %+v, want the check's session only", out)
		}
	})
}

// Five wrong tries in fifteen minutes, for the account, wherever they come from.
func TestWrongCurrentPasswordsAreCounted(t *testing.T) {
	tok, second := token("u1", "aal1"), tokenWith("u1", "aal1", "s2", amr("password", 0))
	hn, c := resetHarness(t, tok, second)
	c.signIn(t, jordan, jordanPW, tok)
	other := hn.client()
	other.signIn(t, jordan, jordanPW, second)
	before := len(passwordChecks(hn))

	// A busy auth server is not a wrong try.
	hn.f.on("POST /auth/v1/token", 429, map[string]any{"code": "over_request_rate_limit"})
	for range 8 {
		has(t, c.post("/reset-password", newPassword(jordanPW)), esc("That's a few too many tries."))
	}
	before += 8

	hn.f.on("POST /auth/v1/token", 400, map[string]any{"code": "invalid_credentials"})
	for i := range 40 {
		who := c
		if i%2 == 1 {
			who = other
		}
		req := httptest.NewRequest("POST", "/reset-password", strings.NewReader(newPassword(fmt.Sprintf("Guess-number-%d", i)).Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("X-Forwarded-For", fmt.Sprintf("10.0.0.%d", i+1))
		req.AddCookie(who.cookies["sta-session"])
		rec := httptest.NewRecorder()
		hn.h.ServeHTTP(rec, req)
		if i >= 5 {
			has(t, rec, esc("Let's try another way."), "Email me a reset link")
		}
	}
	if n := len(passwordChecks(hn)) - before; n != 5 {
		t.Errorf("%d guesses reached the auth server, want 5", n)
	}
	// Even the right one waits now, and a reset link still works.
	if rec := c.post("/reset-password", newPassword(jordanPW)); rec.Code != 422 || changes(hn) != 0 {
		t.Errorf("after five wrong tries = %d, %d changes", rec.Code, changes(hn))
	}
	link := tokenWith("u1", "aal1", "s3", amr("otp", 0))
	hn.f.user(link, fakeUser{ID: "u1", Email: jordan})
	c.openResetLink(t, link)
	where(t, c.post("/reset-password", newPassword("-")), 303, "/dashboard")
}

// Somebody with no password yet (Google, an invite) asks for a link from the form itself.
func TestResetFormMailsALinkInstead(t *testing.T) {
	tok := tokenWith("u1", "aal1", "s1", amr("oauth", time.Hour))
	hn, c := resetHarness(t, tok)
	c.signIn(t, jordan, jordanPW, tok)
	has(t, c.get("/reset-password"), `action="/reset-password/link"`, "Email me a reset link")

	hn.f.on("POST /auth/v1/recover", 429, map[string]any{"code": "over_email_send_rate_limit"})
	has(t, c.post("/reset-password/link", url.Values{}), esc("That's a few too many tries."), currentField)
	if c.cookies["sta-pkce"] != nil {
		t.Error("a refused email left a verifier behind")
	}

	hn.f.on("POST /auth/v1/recover", 200, map[string]any{})
	session := c.cookies["sta-session"].Value
	where(t, c.post("/reset-password/link", url.Values{"email": {"victim@example.com"}}), 303, "/reset-password")
	asked := hn.f.seen("POST /auth/v1/recover")
	if last := asked[len(asked)-1]; last.Body["email"] != jordan || last.Body["code_challenge"] == nil ||
		last.Query.Get("redirect_to") != "http://localhost:8080/auth/callback?next=%2Freset-password" {
		t.Errorf("recover = %v %v, want a link to this account's own address", last.Body["email"], last.Query)
	}
	if c.cookies["sta-session"].Value != session || c.cookies["sta-pkce"] == nil {
		t.Error("asking for a link should keep the session and leave a verifier")
	}
	has(t, c.get("/reset-password"), "Your link is on its way.")

	link := tokenWith("u1", "aal1", "s2", amr("recovery", 0))
	hn.f.user(link, fakeUser{ID: "u1", Email: jordan})
	c.finishCallback(t, link, "")
	hasNot(t, c.get("/reset-password"), currentField, "/reset-password/link")
	where(t, c.post("/reset-password", newPassword("-")), 303, "/dashboard")

	// Signed out, there is no address to send to and nothing is sent.
	n := len(hn.f.seen("POST /auth/v1/recover"))
	where(t, hn.client().post("/reset-password/link", url.Values{"email": {jordan}}), 303, "/forgot-password")
	if rec := c.get("/reset-password/link"); rec.Code != http.StatusMethodNotAllowed && rec.Code != http.StatusNotFound {
		t.Errorf("GET = %d", rec.Code)
	}
	if len(hn.f.seen("POST /auth/v1/recover")) != n {
		t.Error("a link was sent")
	}
}
