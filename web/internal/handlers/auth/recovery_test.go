package auth

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/supa"
)

// The proof is for one account, for ten minutes, from this server, and unaltered.
func TestRecoveryProof(t *testing.T) {
	now := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	p := newRecoveryProof(true, func() time.Time { return now })
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"u1"}`))

	w := httptest.NewRecorder()
	p.keep(w, supa.Tokens{AccessToken: "h." + payload + ".s"})
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %v", cookies)
	}
	c := cookies[0]
	if c.Name != "__Host-sta-recovery" || !c.Secure || !c.HttpOnly || c.Path != "/" || c.Domain != "" || c.SameSite != http.SameSiteLaxMode || c.MaxAge != 600 {
		t.Errorf("cookie = %+v", c)
	}
	holds := func(p *recoveryProof, value, user string) bool {
		r := httptest.NewRequest(http.MethodGet, "/reset-password", nil)
		r.AddCookie(&http.Cookie{Name: "__Host-sta-recovery", Value: value})
		return p.holds(r, user)
	}
	if !holds(p, c.Value, "u1") {
		t.Error("a fresh proof does not hold")
	}
	if holds(p, c.Value, "u2") || holds(p, c.Value, "") {
		t.Error("it holds for another account")
	}
	if holds(p, "9"+c.Value, "u1") {
		t.Error("it holds with a later end time")
	}
	if holds(newRecoveryProof(true, p.now), c.Value, "u1") {
		t.Error("it holds under another key")
	}
	now = now.Add(recoveryFor)
	if holds(p, c.Value, "u1") {
		t.Error("it holds after ten minutes")
	}

	// A token nobody can read proves nothing.
	w = httptest.NewRecorder()
	p.keep(w, supa.Tokens{AccessToken: "not-a-token"})
	if len(w.Result().Cookies()) != 0 {
		t.Error("a proof with no account was kept")
	}
}
