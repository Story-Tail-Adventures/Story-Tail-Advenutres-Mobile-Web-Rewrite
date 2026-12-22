// Package apitest is a pretend Supabase for tests that run a whole function: the caller is
// signed in as a client, and every other call to the database is recorded and answered by the
// test. Only _test.go files import it.
package apitest

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/edge"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/service"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/supa"
)

const (
	// UserID is the caller's account and platform_user id.
	UserID = "0195a2c0-0000-7000-8000-0000000000aa"
	// ClientID is the caller's client id.
	ClientID = "0195a2c0-0000-7000-8000-0000000000cc"
)

// Call is one request the function made to the database.
type Call struct {
	Method, Table string // Table is "rpc/name" for a function call
	Query         url.Values
	Header        http.Header
	Body          string
}

// Is reports whether the call is this method on this table.
func (c Call) Is(method, table string) bool { return c.Method == method && c.Table == table }

// Merges reports whether the call is an upsert, a POST that changes a row already holding the
// key. A plain insert goes to the same address with the same body: only the Prefer header tells
// the two apart.
func (c Call) Merges() bool {
	return c.Method == http.MethodPost && strings.Contains(c.Header.Get("Prefer"), "resolution=")
}

// Unexpected fails the test for a call it has no answer for, and answers 500. It is what a fake's
// default case should do: an easy "fine" there hides a write nobody meant.
func Unexpected(t testing.TB, w http.ResponseWriter, c Call) {
	t.Helper()
	t.Errorf("unexpected call: %s %s?%s", c.Method, c.Table, c.Query.Encode())
	w.WriteHeader(http.StatusInternalServerError)
}

// SignedInClient is a Deps whose caller is signed in as ClientID. answer replies to everything
// after sign-in; nil answers 500, for a test that says the database was never reached. Requests
// may run at the same time: the recording is guarded, and answer has to guard its own state.
func SignedInClient(t testing.TB, now time.Time, answer func(http.ResponseWriter, Call)) (*edge.Deps, *[]Call) {
	t.Helper()
	return SignedInAs(t, now, func() string { return ClientID }, answer)
}

// SignedInAs is SignedInClient for a test that moves the account: clientID says which client it
// points at each time it signs in.
func SignedInAs(t testing.TB, now time.Time, clientID func() string, answer func(http.ResponseWriter, Call)) (*edge.Deps, *[]Call) {
	t.Helper()
	calls := &[]Call{}
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasPrefix(r.URL.Path, "/auth/v1/") {
			_, _ = io.WriteString(w, `{"id":"`+UserID+`"}`)
			return
		}
		b, _ := io.ReadAll(r.Body)
		c := Call{r.Method, strings.TrimPrefix(r.URL.Path, "/rest/v1/"), r.URL.Query(), r.Header, string(b)}
		if c.Is(http.MethodGet, "platform_user") && c.Query.Has("account_id") { // RequireUser's own read
			_, _ = io.WriteString(w, `[{"id":"`+UserID+`","role":"client","agent_id":null,"client_id":"`+clientID()+`","account":{"locked_at":null}}]`)
			return
		}
		mu.Lock()
		*calls = append(*calls, c)
		mu.Unlock()
		if answer == nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		answer(w, c)
	}))
	t.Cleanup(srv.Close)
	return &edge.Deps{
		DB:   service.New(srv.URL, "k", nil),
		Auth: supa.New(srv.URL, "anon", nil),
		Log:  slog.New(slog.NewTextHandler(io.Discard, nil)),
		Now:  func() time.Time { return now },
		Env:  func(string) string { return "" },
	}, calls
}

// Post runs a function on a JSON body with a bearer token.
func Post(f edge.Func, d *edge.Deps, body string) (*edge.Reply, error) {
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer token")
	return f(d, r)
}
