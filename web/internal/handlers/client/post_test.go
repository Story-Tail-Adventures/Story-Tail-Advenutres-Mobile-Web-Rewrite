package client_test

import (
	"net/http"
	"net/url"
	"testing"
)

// A form post whose function runs in Go, as in production. The page has just asked who the
// visitor is, so the function does not ask again, unless what the page learned was anything
// other than a plain yes.
func TestAPostAsksWhoTheVisitorIsOnce(t *testing.T) {
	const tripID = "0195a2c0-1a00-7000-8000-000000000110"
	const mine = `[{"id":"pu-1","role":"client","agent_id":null,"client_id":"c-1","account":{"locked_at":null}}]`
	const onHold = `[{"id":"pu-1","role":"client","agent_id":null,"client_id":"c-1","account":{"locked_at":"2026-11-01T00:00:00Z"}}]`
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
			hn := newHarnessWithKey(t, serviceKey)
			hn.f.lockedAt = c.lockedAt
			hn.f.service = map[string]string{
				"GET /rest/v1/platform_user":                           c.service,
				"GET /rest/v1/trip":                                    `[{"id":"` + tripID + `","client_id":"c-1","agent_id":"a-1","title":"Negril in June","archived_at":null}]`,
				"GET /rest/v1/conversation":                            `[{"id":"conv-1"}]`,
				"POST /rest/v1/message":                                `[{"id":"m-1","created_at":"2026-12-22T12:00:00+00:00"}]`,
				"POST /rest/v1/rpc/conversation_record_client_message": `true`,
				"POST /rest/v1/audit_event":                            ``,
			}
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
	}
}
