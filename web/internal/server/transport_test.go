package server

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/assets"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/config"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/pages"
)

func TestSupabaseTransportIsTheDefaultWithMoreKept(t *testing.T) {
	def := http.DefaultTransport.(*http.Transport)
	got, ok := supabaseTransport().(*http.Transport)
	if !ok || got == def {
		t.Fatalf("got %T, want a clone of the default transport", got)
	}
	if got.MaxIdleConnsPerHost != idleSupabaseConns {
		t.Errorf("keeps %d idle connections, want %d", got.MaxIdleConnsPerHost, idleSupabaseConns)
	}
	if got.TLSHandshakeTimeout != def.TLSHandshakeTimeout || got.IdleConnTimeout != def.IdleConnTimeout ||
		got.ExpectContinueTimeout != def.ExpectContinueTimeout || got.ResponseHeaderTimeout != def.ResponseHeaderTimeout ||
		got.MaxConnsPerHost != def.MaxConnsPerHost || got.ForceAttemptHTTP2 != def.ForceAttemptHTTP2 {
		t.Error("a timeout or a limit differs from the default")
	}
	if c := got.TLSClientConfig; c != nil && c.InsecureSkipVerify {
		t.Error("certificates are not checked")
	}
}

func TestSupabaseTransportLeavesATestsOwnAlone(t *testing.T) {
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	http.DefaultTransport = noOutbound{t}
	if _, ok := supabaseTransport().(noOutbound); !ok {
		t.Error("the transport a test put in place was not used")
	}
}

// Every client the server builds keeps its connections. Eight calls are held until all eight
// are in flight, so each needs its own connection; the second eight must find them waiting.
func TestTheServerKeepsItsSupabaseConnections(t *testing.T) {
	const together = 8
	for _, c := range []struct {
		name, serviceKey, method, target, form string
		upstream                               string // the call that is held until all eight are in
	}{
		{"pages", "", "POST", "/login", "email=a%40example.com&password=not-a-password", "/auth/v1/token"},
		{"passed through", "", "POST", "/functions/v1/trip-message", "", "/functions/v1/trip-message"},
		{"token check", "service", "POST", "/functions/v1/trip-message", "", "/auth/v1/user"},
		{"service role", "service", "POST", "/functions/v1/trip-message", "", "/rest/v1/platform_user"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var conns, held atomic.Int64
			var mu sync.Mutex
			full := make(chan struct{})
			srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == c.upstream {
					held.Add(1)
					mu.Lock()
					ch := full
					if held.Load()%together == 0 {
						close(full)
						full = make(chan struct{})
					}
					mu.Unlock()
					select {
					case <-ch:
					case <-time.After(5 * time.Second):
						t.Error("the eight calls were never in flight together")
					}
				}
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Path == "/auth/v1/user" {
					_, _ = io.WriteString(w, `{"id":"0190a000-0000-7000-8000-000000000001","email":"a@example.com"}`)
					return
				}
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, `{"message":"no"}`)
			}))
			srv.Config.ConnState = func(_ net.Conn, s http.ConnState) {
				if s == http.StateNew {
					conns.Add(1)
				}
			}
			srv.Start()
			t.Cleanup(srv.Close)

			cfg := config.Config{Env: config.Development, Port: "8080", SiteURL: "http://localhost:8080",
				SupabaseURL: srv.URL, SupabaseAnonKey: "anon", SupabaseServiceRoleKey: c.serviceKey}
			h, err := New(cfg, pages.FS, assets.FS, slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}
			round := func() {
				var wg sync.WaitGroup
				for range together {
					wg.Go(func() {
						req := httptest.NewRequest(c.method, c.target, strings.NewReader(c.form))
						if c.form != "" {
							req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
						} else {
							req.Header.Set("Content-Type", "application/json")
						}
						req.Header.Set("Authorization", "Bearer made.up.token")
						h.ServeHTTP(httptest.NewRecorder(), req)
					})
				}
				wg.Wait()
				time.Sleep(20 * time.Millisecond) // a connection goes back just after its reply is read
			}
			round()
			warm := conns.Load()
			round()
			if held.Load() != 2*together {
				t.Fatalf("%s was called %d times, want %d", c.upstream, held.Load(), 2*together)
			}
			if again := conns.Load() - warm; again > 1 {
				t.Errorf("the second eight calls opened %d new connections, want none", again)
			}
		})
	}
}
