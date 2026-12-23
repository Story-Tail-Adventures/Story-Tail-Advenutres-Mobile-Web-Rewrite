package auth_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// A login with no password yet chooses one right after the link that proved its mailbox, and the
// database is the only thing that can say it has none.

const needsRoute = "POST /rest/v1/rpc/my_login_needs_password"

func confirmLink(typ, next string) url.Values {
	return url.Values{"token_hash": {strings.Repeat("ab", 28)}, "type": {typ}, "next": {next}}
}

func TestALinkLeadsToChoosingAPassword(t *testing.T) {
	const page = "Choose your password"
	for _, typ := range []string{"magiclink", "invite"} {
		t.Run("/auth/confirm, "+typ, func(t *testing.T) {
			tok := tokenWith("u1", "aal1", "s1", amr("otp", 0))
			hn, c := resetHarness(t, tok)
			hn.f.on(needsRoute, 200, true)
			hn.f.on("POST /auth/v1/verify", 200, map[string]any{"access_token": tok, "refresh_token": "r"})
			where(t, c.post("/auth/confirm", confirmLink(typ, "/trips/6")), 303, "/reset-password?next=%2Ftrips%2F6")
			if asked := hn.f.seen(needsRoute); len(asked) != 1 || asked[0].Header.Get("Authorization") != "Bearer "+tok {
				t.Errorf("asked %+v, want once, as the person the link signed in", asked)
			}
			rec := c.get("/reset-password?next=%2Ftrips%2F6")
			has(t, rec, page, `name="next" value="/trips/6"`)
			hasNot(t, rec, currentField, "/reset-password/link")

			v := newPassword("-")
			v.Set("next", "/trips/6")
			where(t, c.post("/reset-password", v), 303, "/trips/6")
			if changes(hn) != 1 || len(passwordChecks(hn)) != 0 {
				t.Errorf("%d changes, %d password checks; want 1 and 0", changes(hn), len(passwordChecks(hn)))
			}

			// It has one now, so the next change asks for it.
			hn.f.on(needsRoute, 200, false)
			refused(t, c)
		})
	}
	t.Run("/auth/callback, a sign-up", func(t *testing.T) {
		tok := tokenWith("u1", "aal1", "s1", amr("email/signup", 0))
		hn, c := resetHarness(t, tok)
		hn.f.on(needsRoute, 200, true)
		c.askForReset() // leaves a verifier in this browser, as a sign-up does
		hn.f.on("POST /auth/v1/token", 200, map[string]any{"access_token": tok, "refresh_token": "r"})
		where(t, c.get("/auth/callback?code=abc&next=/dashboard"), 303, "/reset-password")
		has(t, c.get("/reset-password"), page)
		where(t, c.post("/reset-password", newPassword("-")), 303, "/dashboard")
	})
	t.Run("a login that has a password goes on", func(t *testing.T) {
		tok := tokenWith("u1", "aal1", "s1", amr("otp", 0))
		hn, c := resetHarness(t, tok)
		hn.f.on(needsRoute, 200, false)
		hn.f.on("POST /auth/v1/verify", 200, map[string]any{"access_token": tok, "refresh_token": "r"})
		where(t, c.post("/auth/confirm", confirmLink("magiclink", "/trips/6")), 303, "/trips/6")
	})
	t.Run("Google is not asked", func(t *testing.T) {
		tok := tokenWith("u1", "aal1", "s1", amr("oauth", 0))
		hn, c := resetHarness(t, tok)
		hn.f.on(needsRoute, 200, true)
		c.askForReset()
		hn.f.on("POST /auth/v1/token", 200, map[string]any{"access_token": tok, "refresh_token": "r"})
		where(t, c.get("/auth/callback?code=abc&next=/dashboard"), 303, "/dashboard")
	})
	t.Run("a next that leaves the site is dropped", func(t *testing.T) {
		tok := tokenWith("u1", "aal1", "s1", amr("otp", 0))
		hn, c := resetHarness(t, tok)
		hn.f.on(needsRoute, 200, true)
		c.openResetLink(t, tok)
		v := newPassword("-")
		v.Set("next", "//evil.example")
		where(t, c.post("/reset-password", v), 303, "/dashboard")
	})
}

// Whatever the browser sends, a login that has a password is asked for it.
func TestTheBrowserCannotClaimToHaveNoPassword(t *testing.T) {
	tok := tokenWith("u1", "aal1", "s1", amr("otp", time.Hour))
	for name, answer := range map[string]struct {
		status int
		body   any
	}{
		"the database says it has one":   {200, false},
		"the database does not answer":   {503, map[string]any{}},
		"the function is not there":      {404, map[string]any{"code": "PGRST202"}},
		"the answer is not a yes or no":  {200, "true"},
		"the answer is empty":            {200, nil},
		"the database refuses the token": {401, map[string]any{}},
	} {
		t.Run(name, func(t *testing.T) {
			hn, c := resetHarness(t, tok)
			c.signIn(t, jordan, jordanPW, tok)
			hn.f.on(needsRoute, answer.status, answer.body)
			refused(t, c)
			for _, claim := range []string{"needs_password", "needsPassword", "first", "proof", "my_login_needs_password", "none"} {
				v := newPassword("-")
				v.Set(claim, "true")
				c.cookies["sta-"+claim] = &http.Cookie{Name: "sta-" + claim, Value: "true"}
				if rec := c.post("/reset-password?"+claim+"=true&type=signup", v); rec.Code != 422 {
					t.Errorf("claiming %q = %d, want 422", claim, rec.Code)
				}
			}
			if changes(hn) != 0 {
				t.Error("the password was changed")
			}
		})
	}
}

// A link opened in another browser cannot sign anybody in, but the email is confirmed by then.
func TestALinkInAnotherBrowserSaysHowToCarryOn(t *testing.T) {
	c := newHarness(t, opts{}).client()
	where(t, c.get("/auth/callback?code=abc"), 303, "/login")
	has(t, c.get("/login"), esc("tap “Forgot?” to choose your password"))
}

// The wrong-password answer points to a way through and never says whether there is an account.
func TestWrongPasswordPointsToTheReset(t *testing.T) {
	hn := newHarness(t, opts{})
	hn.f.on("POST /auth/v1/token", 400, map[string]any{"code": "invalid_credentials"})
	rec := hn.client().post("/login", url.Values{"email": {jordan}, "password": {jordanPW}})
	has(t, rec, esc("That email and password don't match. If yours has stopped working, you can choose a new one."), `href="/forgot-password"`, "Reset your password")
}
