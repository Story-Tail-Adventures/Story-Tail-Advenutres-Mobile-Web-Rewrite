package public_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/assets"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/config"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/server"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/web"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/pages"
)

// Two visitors at the same moment, one signed in and one not, many times over (run it with
// -race). The kept pages are the same for both and carry nothing of either. The pages that are
// not the same for both, the front door and the dashboard, still answer each one their own way.
func TestTwoVisitorsAtOnceEachGetTheirOwnRightPage(t *testing.T) {
	const email, id = "marker@example.com", "0190a000-0000-7000-8000-00000000abcd"
	supa := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/auth/v1/user" {
			_, _ = io.WriteString(w, `{"id":"`+id+`","email":"`+email+`"}`)
			return
		}
		_, _ = io.WriteString(w, `[]`)
	}))
	t.Cleanup(supa.Close)
	newServer := func() http.Handler {
		h, err := server.New(config.Config{Env: config.Production, Port: "8080", SiteURL: "https://app.story-tail.com",
			SupabaseURL: supa.URL, SupabaseAnonKey: "anon", AnalyticsMeasurementID: "G-TEST123"},
			pages.FS, assets.FS, slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	const cookie = "__Host-sta-session"
	kept := []string{"/caribbean", "/cruises", "/honeymoons"}

	// What each page is when nobody else is about, from a server of its own.
	want := map[string]string{}
	quiet := newServer()
	for _, p := range kept {
		want[p] = fetch(quiet, p, "").Body.String()
	}
	landing := fetch(quiet, "/", "").Body.String()

	h := newServer() // nothing is kept yet, so the first drawing is raced for too
	var wg sync.WaitGroup
	for range 25 {
		for _, session := range []string{"", sessionCookie()} {
			for _, p := range kept {
				wg.Go(func() {
					rec := fetchNamed(h, p, cookie, session)
					got := rec.Body.String()
					if rec.Code != http.StatusOK || got != want[p] {
						t.Errorf("%s (signed in %v): status %d, or not the page", p, session != "", rec.Code)
					}
					if rec.Header().Get("Cache-Control") != web.PublicCacheControl || len(rec.Header().Values("Set-Cookie")) > 0 {
						t.Errorf("%s: headers %v", p, rec.Header())
					}
					for _, mine := range []string{email, id, session} {
						if mine != "" && strings.Contains(got, mine) {
							t.Errorf("%s carries something of the signed-in visitor", p)
						}
					}
				})
			}
			wg.Go(func() {
				rec := fetchNamed(h, "/", cookie, session)
				if session == "" && (rec.Code != http.StatusOK || rec.Body.String() != landing) {
					t.Errorf("/ signed out = %d, or not the landing page", rec.Code)
				}
				if session != "" && rec.Header().Get("Location") != "/dashboard" {
					t.Errorf("/ signed in = %d to %q", rec.Code, rec.Header().Get("Location"))
				}
			})
			wg.Go(func() {
				rec := fetchNamed(h, "/dashboard", cookie, session)
				if session == "" && rec.Header().Get("Location") != "/login?next=%2Fdashboard" {
					t.Errorf("/dashboard signed out = %d to %q", rec.Code, rec.Header().Get("Location"))
				}
				if session != "" && rec.Code != http.StatusOK {
					t.Errorf("/dashboard signed in = %d", rec.Code)
				}
			})
		}
	}
	wg.Wait()
}

// The first visitor of the day must leave nothing behind: the kept page is drawn from no
// request at all, and a page that does depend on the request is never the kept one.
func TestNothingAboutAVisitorReachesTheKeptPage(t *testing.T) {
	h := serverWithAnalytics(t, "G-TEST123")
	get := func(target string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.AddCookie(&http.Cookie{Name: "sta-authed", Value: "1"})
		req.Header.Set("User-Agent", "marker-agent")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d", target, rec.Code)
		}
		return rec
	}
	for _, path := range []string{"/caribbean", "/cruises", "/honeymoons"} {
		first := get(path + "?utm_source=marker-campaign&name=marker-name").Body.String()
		if !strings.Contains(first, `?utm_source=marker-campaign"`) || strings.Contains(first, "marker-name") {
			t.Errorf("%s: the campaign visitor did not get their own page", path)
		}
		plain := get(path).Body.String()
		if strings.Contains(plain, "marker-") {
			t.Errorf("%s: the kept page carries something of the visitor before it", path)
		}
		// A query that changes nothing on the page is served the same copy.
		if got := get(path + "?name=marker-name").Body.String(); got != plain {
			t.Errorf("%s: a query the page does not use changed it", path)
		}
		if again := get(path + "?utm_source=marker-campaign").Body.String(); again != first {
			t.Errorf("%s: the campaign visitor was served the kept page", path)
		}
	}
}

// Through the whole server, a kept page costs a write and not a drawing. Drawing one of these
// takes more than 6,000 allocations; serving it takes about 40.
func TestAKeptPageIsNotDrawnAgain(t *testing.T) {
	h, _ := publicServer(t, config.Production)
	for _, path := range []string{"/caribbean", "/cruises", "/honeymoons"} {
		fetch(h, path, "")
		if n := testing.AllocsPerRun(20, func() { fetch(h, path, "") }); n > 500 {
			t.Errorf("GET %s makes %.0f allocations, so it is drawn every time", path, n)
		}
	}
}
