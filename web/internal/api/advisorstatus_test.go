package api

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

// An advisor function asks two things before its own work: whose token this is, then who they
// are to us. Whether they are still with the agency comes with the second answer. When it does
// not come in a shape we know, it is read on its own, as it always was.
func TestTheAdvisorsStatusComesWithTheirRow(t *testing.T) {
	const body = `{"tripId":"0195a2c0-1a00-7000-8000-000000000110","notes":"Window seat please","expectedVersion":7}`
	const gotrue, row, agentRow = "GET /auth/v1/user", "GET /rest/v1/platform_user", "GET /rest/v1/agent"
	aal1 := jwt(`{"sub":"u-agent","aal":"aal1"}`)
	for _, c := range []struct {
		name, token string
		role        string
		embed       string // how platform_user answers for agent:agent_id(status)
		agent       string // how public.agent answers when it is asked
		before      []string
		status      int
		detail      string
		works       bool
	}{
		{"with the agency", agentToken, "agent", `,"agent":{"status":"active"}`, "", []string{gotrue, row}, 0, "", true},
		{"paused still works", agentToken, "agent", `,"agent":[{"status":"inactive"}]`, "", []string{gotrue, row}, 0, "", true},
		{"left the agency", agentToken, "agent", `,"agent":{"status":"archived"}`, "", []string{gotrue, row}, 403, "This advisor account is closed.", false},
		{"no status, then active", agentToken, "agent", ``, `[{"status":"active"}]`, []string{gotrue, row, agentRow}, 0, "", true},
		{"no status, then archived", agentToken, "agent", `,"agent":null`, `[{"status":"archived"}]`, []string{gotrue, row, agentRow}, 403, "This advisor account is closed.", false},
		{"an odd status, then no row", agentToken, "agent", `,"agent":{"status":7}`, `[]`, []string{gotrue, row, agentRow}, 403, "This advisor account is closed.", false},
		{"no status, and the read fails", agentToken, "agent", `,"agent":[]`, "", []string{gotrue, row, agentRow}, 500, "", false},
		{"no second factor", aal1, "agent", `,"agent":{"status":"archived"}`, "", []string{gotrue, row}, 403, "Finish signing in with your authenticator code to open the advisor side.", false},
		{"a traveler", agentToken, "client", `,"agent":{"status":"active"}`, "", []string{gotrue, row}, 403, "This is the advisor's side of the platform.", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			var mu sync.Mutex
			var seen []string
			var asked string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				key := r.Method + " " + r.URL.Path
				mu.Lock()
				seen = append(seen, key)
				if key == row {
					asked = r.URL.Query().Get("select")
				}
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				switch {
				case key == gotrue:
					_, _ = io.WriteString(w, `{"id":"u-agent"}`)
				case key == row:
					_, _ = io.WriteString(w, `[{"id":"pu-a","role":"`+c.role+`","agent_id":"a-1","client_id":null,"account":{"locked_at":null}`+c.embed+`}]`)
				case key == agentRow && c.agent != "":
					_, _ = io.WriteString(w, c.agent)
				default:
					w.WriteHeader(http.StatusInternalServerError)
				}
			}))
			t.Cleanup(srv.Close)
			g := New(Config{SupabaseURL: srv.URL, AnonKey: "anon", ServiceRoleKey: "service-key",
				Getenv: func(string) string { return "" }}, nil, slog.New(slog.DiscardHandler))
			rec := post(g, "agent-trip-notes", c.token, body)

			mu.Lock()
			defer mu.Unlock()
			n := min(len(c.before), len(seen))
			if !slices.Equal(seen[:n], c.before) {
				t.Errorf("asked %v first, want %v", seen, c.before)
			}
			if worked := len(seen) > len(c.before); worked != c.works {
				t.Errorf("its own work started = %v, want %v: %v", worked, c.works, seen)
			}
			if !strings.Contains(asked, "account:account_id(locked_at)") || !strings.Contains(asked, "agent:agent_id(status)") {
				t.Errorf("the caller's row was read without the hold or the status: %s", asked)
			}
			if c.status != 0 && rec.Code != c.status {
				t.Errorf("status %d, want %d", rec.Code, c.status)
			}
			if !strings.Contains(rec.Body.String(), c.detail) {
				t.Errorf("reply %s, want %q in it", rec.Body, c.detail)
			}
		})
	}
}
