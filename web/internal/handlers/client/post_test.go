package client_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const (
	tripID = "0195a2c0-1a00-7000-8000-000000000110"
	mine   = `[{"id":"pu-1","role":"client","agent_id":null,"client_id":"c-1","account":{"locked_at":null}}]`
	onHold = `[{"id":"pu-1","role":"client","agent_id":null,"client_id":"c-1","account":{"locked_at":"2026-11-01T00:00:00Z"}}]`
)

// messageService is what the service role is answered while a message is sent. platformUser is
// the sender's own row.
func messageService(platformUser string) map[string]string {
	return map[string]string{
		"GET /rest/v1/platform_user":                           platformUser,
		"GET /rest/v1/trip":                                    `[{"id":"` + tripID + `","client_id":"c-1","agent_id":"a-1","title":"Negril in June","archived_at":null}]`,
		"GET /rest/v1/conversation":                            `[{"id":"conv-1"}]`,
		"POST /rest/v1/message":                                `[{"id":"m-1","created_at":"2026-12-22T12:00:00+00:00"}]`,
		"POST /rest/v1/rpc/conversation_record_client_message": `true`,
		"POST /rest/v1/audit_event":                            ``,
	}
}

// A form post whose function runs in Go, as in production. The page has just asked who the
// visitor is, so the function does not ask again, unless what the page learned was anything
// other than a plain yes.
func TestAPostAsksWhoTheVisitorIsOnce(t *testing.T) {
	for _, c := range []struct {
		name     string
		lockedAt any    // what the page's own read says
		service  string // what the function's read says
		reads    int    // of platform_user, by page and function together
		to       string
		sent     bool
	}{
		{"an ordinary account", nil, mine, 1, "/trips/" + tripID + "/messages", true},
		// The page never decides that an account is on hold. The function does, from its own read.
		{"an account on hold", "2026-11-01T00:00:00Z", onHold, 2, "/login?next=%2Ftrips%2F" + tripID + "%2Fmessages", false},
		{"a hold the page cannot read", 7, onHold, 2, "/login?next=%2Ftrips%2F" + tripID + "%2Fmessages", false},
		{"a hold the page cannot read, and no hold", false, mine, 2, "/trips/" + tripID + "/messages", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			hn := newHarnessInMemory(t, serviceKey)
			hn.f.lockedAt = c.lockedAt
			hn.f.service = messageService(c.service)
			// On synctest's clock no time passes, so a slow test machine cannot make the answer old.
			synctest.Test(t, func(t *testing.T) {
				visitor := hn.signedIn()
				w := watch(t, hn.f)
				rec := visitor.post("/trips/"+tripID+"/messages", url.Values{"body": {"Can we add a night?"}})
				if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != c.to {
					t.Errorf("= %d to %q, want 303 to %q", rec.Code, rec.Header().Get("Location"), c.to)
				}
				if n := w.count("/auth/v1/user"); n != 1 {
					t.Errorf("GoTrue was asked %d times, want 1", n)
				}
				if n := w.count("platform_user"); n != c.reads {
					t.Errorf("platform_user was read %d times, want %d", n, c.reads)
				}
				want := 0
				if c.sent {
					want = 1
				}
				if m, a := w.count("message"), w.count("audit_event"); m != want || a != want {
					t.Errorf("%d messages and %d audit rows written, want %d of each", m, a, want)
				}
				if c.sent {
					msg := hn.f.one(t, "POST /rest/v1/message").Body
					if msg["sender_user_id"] != "pu-1" {
						t.Errorf("the message is not from the visitor: %v", msg)
					}
				}
			})
		})
	}
}

// slowForm is a form that arrives late: the first read waits, then before runs, and only then
// does the form come.
type slowForm struct {
	wait   time.Duration
	before func()
	form   *strings.Reader
	begun  bool
}

func (s *slowForm) Read(p []byte) (int, error) {
	if !s.begun {
		s.begun = true
		time.Sleep(s.wait)
		s.before()
	}
	return s.form.Read(p)
}

// The page is asked who the visitor is before their form has arrived, and they decide how long
// the form takes. What changed in that time counts: an account put on hold, or a session that
// was ended, sends nothing. The waits are on synctest's clock and take no real time.
func TestAFormThatArrivesLateIsCheckedAgain(t *testing.T) {
	hold := func(f *fake) { f.lockedAt, f.service = "2026-11-01T00:00:00Z", messageService(onHold) }
	signOut := func(f *fake) { f.signedOut = true }
	nothing := func(*fake) {}
	const thread, signIn = "/trips/" + tripID + "/messages", "/login?next=%2Ftrips%2F" + tripID + "%2Fmessages"
	for _, c := range []struct {
		name          string
		wait          time.Duration
		meanwhile     func(*fake)
		to            string
		gotrue, reads int // by page and function together
		sent          int
	}{
		{"put on hold, 2 s", 2 * time.Second, hold, signIn, 2, 2, 0},
		{"put on hold, 0.3 s", 300 * time.Millisecond, hold, signIn, 2, 2, 0},
		{"signed out, 2 s", 2 * time.Second, signOut, signIn, 2, 1, 0},
		{"signed out, 0.3 s", 300 * time.Millisecond, signOut, signIn, 2, 1, 0},
		{"nothing changed, 2 s", 2 * time.Second, nothing, thread, 2, 2, 1},
		{"an ordinary fast form", 20 * time.Millisecond, nothing, thread, 1, 1, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			hn := newHarnessInMemory(t, serviceKey)
			hn.f.service = messageService(mine)
			synctest.Test(t, func(t *testing.T) {
				visitor := hn.signedIn()
				w := watch(t, hn.f)
				rec := visitor.send("POST", thread, &slowForm{
					wait: c.wait,
					before: func() {
						hn.f.mu.Lock()
						defer hn.f.mu.Unlock()
						c.meanwhile(hn.f)
					},
					form: strings.NewReader(url.Values{"body": {"Can we add a night?"}}.Encode()),
				})
				where(t, rec, http.StatusSeeOther, c.to)
				if m, a := w.count("message"), w.count("audit_event"); m != c.sent || a != c.sent {
					t.Errorf("%d messages and %d audit rows written, want %d of each", m, a, c.sent)
				}
				if g, n := w.count("/auth/v1/user"), w.count("platform_user"); g != c.gotrue || n != c.reads {
					t.Errorf("GoTrue asked %d times and platform_user read %d times, want %d and %d", g, n, c.gotrue, c.reads)
				}
			})
		})
	}
}
