package auth

import (
	"sync"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/session"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/supa"
)

// What /reset-password needs to remember, all of it on the server: which sessions a reset link
// opened, which have used that, and how many wrong current passwords an account has had (owner
// ruling 2026-12-22, Screen Inventory §2.1.5). None of it is in a cookie or a URL, so there is
// nothing for a browser to set, keep or send again.
//
// It lives in this process. A restart forgets it, which can only make the form ask for the
// current password (and offer a new link), except that a used callback link opened less than
// ten minutes ago could be used once more in its own session.

const (
	// recoveryFor is how long after a reset link opened a session the link still counts: time
	// to answer a second factor and choose a password.
	recoveryFor = 10 * time.Minute
	// clockSkew is how far ahead of ours the auth server's clock may be.
	clockSkew = time.Minute
	// maxWrong wrong current passwords in wrongWindow, and the form stops asking.
	maxWrong    = 5
	wrongWindow = 15 * time.Minute
	// maxRemembered bounds each map. Every entry is a real session or account that GoTrue
	// vouched for, so this is far away; when full, the answer is no.
	maxRemembered = 10_000
)

// recoveryProofs decides whether a session came from a reset link.
//
// THE EVIDENCE IS THE AUTH SERVER'S. A link the visitor asked for finishes at /auth/callback,
// and GoTrue lists the session in its token's "amr" claim as method "recovery" with the time.
// session.Load reads that only from a token GoTrue has just accepted.
//
// An advisor's link finishes at /auth/confirm, by token hash, and there GoTrue is understood to
// write "otp" for a reset link, a sign-in link and an invite alike, so the claim cannot tell
// them apart. For those the server notes the session itself, at the moment GoTrue accepts the
// hash as a recovery one.
type recoveryProofs struct {
	now func() time.Time
	mu  sync.Mutex
	// sessions is keyed by the token's session_id.
	sessions map[string]recoverySession
}

type recoverySession struct {
	userID    string
	confirmed time.Time // when /auth/confirm opened it with a reset link, or zero
	used      bool      // its one change is made, or is being made now
	keepUntil time.Time
}

func newRecoveryProofs(now func() time.Time) *recoveryProofs {
	return &recoveryProofs{now: now, sessions: map[string]recoverySession{}}
}

// recent reports whether at is within recoveryFor of now.
func recent(at, now time.Time) bool {
	age := now.Sub(at)
	return !at.IsZero() && age < recoveryFor && age >= -clockSkew
}

// confirmed notes a session GoTrue has just opened for a reset link's token hash.
func (p *recoveryProofs) confirmed(t supa.Tokens) {
	claims, err := supa.ReadClaims(t.AccessToken) // straight from GoTrue, not from the browser
	if err != nil || claims.SessionID == "" || claims.Sub == "" {
		return // the form will ask for the current password
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	if _, known := p.sessions[claims.SessionID]; known || !p.room(now) {
		return
	}
	p.sessions[claims.SessionID] = recoverySession{userID: claims.Sub, confirmed: now, keepUntil: now.Add(2 * recoveryFor)}
}

// room drops what has expired and reports whether one more fits.
func (p *recoveryProofs) room(now time.Time) bool {
	for id, s := range p.sessions {
		if !now.Before(s.keepUntil) {
			delete(p.sessions, id)
		}
	}
	return len(p.sessions) < maxRemembered
}

func (p *recoveryProofs) valid(st session.State, now time.Time) bool {
	if !st.SignedIn || st.SessionID == "" {
		return false
	}
	s, known := p.sessions[st.SessionID]
	if known && (s.used || s.userID != st.User.ID) {
		return false
	}
	if known && recent(s.confirmed, now) {
		return true
	}
	for _, e := range st.AMR {
		if e.Method == "recovery" && recent(e.At, now) {
			return true
		}
	}
	return false
}

// holds reports whether this session may set a password with no current one. It spends nothing.
func (p *recoveryProofs) holds(st session.State) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.valid(st, p.now())
}

// claim is holds and "used" in one step, so of two posts at once only one gets through.
func (p *recoveryProofs) claim(st session.State) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	if !p.valid(st, now) {
		return false
	}
	s, known := p.sessions[st.SessionID]
	if !known && !p.room(now) {
		return false
	}
	// Kept until well after the evidence itself is too old to count.
	s.userID, s.used, s.keepUntil = st.User.ID, true, now.Add(2*recoveryFor)
	p.sessions[st.SessionID] = s
	return true
}

// release gives a claim back: the auth server refused the change, so nothing was changed.
func (p *recoveryProofs) release(st session.State) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if s, known := p.sessions[st.SessionID]; known {
		s.used = false
		p.sessions[st.SessionID] = s
	}
}

// wrongPasswords counts wrong current passwords by account, never by address: an address is
// easy to change, and the account is what is being guessed at.
type wrongPasswords struct {
	now func() time.Time
	mu  sync.Mutex
	at  map[string][]time.Time // by user id, at most maxWrong each
}

func newWrongPasswords(now func() time.Time) *wrongPasswords {
	return &wrongPasswords{now: now, at: map[string][]time.Time{}}
}

func (g *wrongPasswords) live(userID string, now time.Time) []time.Time {
	var out []time.Time
	for _, t := range g.at[userID] {
		if now.Sub(t) < wrongWindow {
			out = append(out, t)
		}
	}
	return out
}

// try counts one try as wrong before it is made, so tries at the same moment cannot slip past,
// and reports whether it may be made. A try that was not wrong is taken back with notWrong.
func (g *wrongPasswords) try(userID string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	mine := g.live(userID, now)
	if len(mine) >= maxWrong {
		return false
	}
	if len(g.at) >= maxRemembered {
		for id := range g.at {
			if len(g.live(id, now)) == 0 {
				delete(g.at, id)
			}
		}
		if _, known := g.at[userID]; !known && len(g.at) >= maxRemembered {
			return false
		}
	}
	g.at[userID] = append(mine, now)
	return true
}

// notWrong takes back the latest try: the password was right, or nobody could say.
func (g *wrongPasswords) notWrong(userID string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if mine := g.at[userID]; len(mine) > 1 {
		g.at[userID] = mine[:len(mine)-1]
	} else {
		delete(g.at, userID)
	}
}
