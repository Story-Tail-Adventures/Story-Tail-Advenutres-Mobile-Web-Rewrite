package auth

import (
	"fmt"
	"testing"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/session"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/supa"
)

var recoveryNow = time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)

func recoveryState(id, user string, method string, at time.Time) session.State {
	return session.State{SignedIn: true, SessionID: id, User: supa.User{ID: user}, AMR: supa.AMR{{Method: method, At: at}}}
}

func TestRecoveryProofEdges(t *testing.T) {
	now := recoveryNow
	p := newRecoveryProofs(func() time.Time { return now })
	for name, c := range map[string]struct {
		st   session.State
		want bool
	}{
		"just now":                    {recoveryState("s", "u", "recovery", now), true},
		"nearly ten minutes":          {recoveryState("s", "u", "recovery", now.Add(-recoveryFor+time.Second)), true},
		"ten minutes":                 {recoveryState("s", "u", "recovery", now.Add(-recoveryFor)), false},
		"the auth clock a bit ahead":  {recoveryState("s", "u", "recovery", now.Add(30*time.Second)), true},
		"a time well in the future":   {recoveryState("s", "u", "recovery", now.Add(time.Hour)), false},
		"no time":                     {recoveryState("s", "u", "recovery", time.Time{}), false},
		"another method":              {recoveryState("s", "u", "otp", now), false},
		"an old entry, and a new otp": {session.State{SignedIn: true, SessionID: "s", User: supa.User{ID: "u"}, AMR: supa.AMR{{Method: "totp", At: now}, {Method: "recovery", At: now.Add(-time.Hour)}}}, false},
		"signed out":                  {session.State{SessionID: "s", AMR: supa.AMR{{Method: "recovery", At: now}}}, false},
	} {
		if got := p.holds(c.st); got != c.want {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}

	// Used stays used for as long as the evidence could still count.
	st := recoveryState("s", "u", "recovery", now.Add(clockSkew))
	if !p.claim(st) || p.claim(st) {
		t.Fatal("a claim should work once")
	}
	for ; now.Before(recoveryNow.Add(time.Hour)); now = now.Add(time.Minute) {
		p.confirmed(supa.Tokens{}) // nothing to read: ignored
		p.claim(recoveryState("other", "u", "recovery", now))
		if p.holds(st) {
			t.Fatalf("usable again after %v", now.Sub(recoveryNow))
		}
	}
}

func TestWhatIsRememberedIsBounded(t *testing.T) {
	now := recoveryNow
	clock := func() time.Time { return now }
	p, g := newRecoveryProofs(clock), newWrongPasswords(clock)
	for i := range maxRemembered + 500 {
		id := fmt.Sprintf("id-%d", i)
		fits := i < maxRemembered
		if got := p.claim(recoveryState(id, id, "recovery", now)); got != fits {
			t.Fatalf("claim %d = %v", i, got)
		}
		if got := g.try(id); got != fits {
			t.Fatalf("try %d = %v", i, got)
		}
	}
	if len(p.sessions) != maxRemembered || len(g.at) != maxRemembered {
		t.Fatalf("kept %d and %d", len(p.sessions), len(g.at))
	}
	now = now.Add(time.Hour)
	if !p.claim(recoveryState("late", "late", "recovery", now)) || !g.try("late") || len(p.sessions) != 1 || len(g.at) != 1 {
		t.Errorf("after an hour: kept %d and %d, want 1 of each", len(p.sessions), len(g.at))
	}
}

func TestWrongPasswordsRunOut(t *testing.T) {
	now := recoveryNow
	g := newWrongPasswords(func() time.Time { return now })
	for range maxWrong {
		if !g.try("u") {
			t.Fatal("refused too early")
		}
	}
	if g.try("u") || !g.try("someone-else") {
		t.Error("the count is not the account's own")
	}
	now = now.Add(wrongWindow)
	if !g.try("u") {
		t.Error("still refused after the window")
	}
	g.notWrong("u")
	for range maxWrong {
		if !g.try("u") {
			t.Fatal("a try taken back still counted")
		}
	}
}
