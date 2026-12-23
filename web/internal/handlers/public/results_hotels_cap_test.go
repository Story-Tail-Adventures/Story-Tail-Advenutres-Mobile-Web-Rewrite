package public

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/handlers/public/hotels"
)

// Every hotel search is billed, and the page is open to anyone, so the site caps them: ten an
// hour for one visitor and thirty a day for everybody together (owner ruling 2026-12-22).
func TestHotelSearchHasACap(t *testing.T) {
	const (
		aHotel  = "Sea Glass Resort"
		resting = "Live hotel search is resting today."
		pause   = "Live hotel search is taking a short rest."
	)
	// start puts one searcher behind the real page, as the server does at startup, with a clock
	// the test moves.
	start := func(t *testing.T) (p *provider, search func(addr string, n int) string, wait func(time.Duration)) {
		t.Helper()
		s, tmpl := resultsSite(t)
		p = &provider{reply: goodReply}
		fake := httptest.NewServer(p)
		t.Cleanup(fake.Close)
		now := time.Now()
		s.hotelFinder = hotels.New(hotels.Config{
			Enabled: true, APIKey: echoKey, BaseURL: fake.URL, Log: s.Log,
			Now: func() time.Time { return now },
		})
		h := s.results(tmpl)
		in, out := soon()
		search = func(addr string, n int) string {
			t.Helper()
			r := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/explore/results?mode=hotels&dest=Town%d&in=%s&out=%s", n, in, out), nil)
			if addr != "" {
				r.Header.Set("Cf-Connecting-Ip", addr)
			}
			w := httptest.NewRecorder()
			h(w, r)
			if w.Code != http.StatusOK {
				t.Fatalf("status %d", w.Code)
			}
			return w.Body.String()
		}
		return p, search, func(d time.Duration) { now = now.Add(d) }
	}

	t.Run("one visitor: ten an hour", func(t *testing.T) {
		p, search, wait := start(t)
		var last string
		for i := range 300 {
			last = search("198.51.100.7", i)
			if i == 9 && !strings.Contains(last, aHotel) {
				t.Error("the tenth search did not run")
			}
		}
		if p.calls != 10 {
			t.Errorf("300 searches reached the provider %d times, want 10", p.calls)
		}
		if !strings.Contains(last, pause) || strings.Contains(last, aHotel) {
			t.Error("over the cap, the page does not say to come back soon")
		}
		if !strings.Contains(search("198.51.100.8", 1), aHotel) {
			t.Error("another visitor was held back too")
		}
		wait(time.Hour)
		if !strings.Contains(search("198.51.100.7", 1), aHotel) {
			t.Error("an hour later the visitor is still held back")
		}
	})

	t.Run("the whole site: thirty a day, whatever the address", func(t *testing.T) {
		p, search, wait := start(t)
		var last string
		for i := range 40 {
			last = search(fmt.Sprintf("203.0.113.%d", i+1), i)
			wait(30 * time.Minute)
		}
		if p.calls != 30 {
			t.Errorf("40 addresses reached the provider %d times, want 30", p.calls)
		}
		if !strings.Contains(last, resting) {
			t.Error("over the day's cap, the page does not say it is resting today")
		}
		// The same words answer for a spent month, so they may promise neither.
		for _, w := range []string{hotelsExhausted.Title, hotelsExhausted.Body} {
			for _, bad := range []string{"month", "tomorrow", "hour"} {
				if strings.Contains(w, bad) {
					t.Errorf("the resting state says %q, which is not true of every cap", bad)
				}
			}
		}
		wait(24 * time.Hour)
		if !strings.Contains(search("203.0.113.99", 1), aHotel) {
			t.Error("a day later search is still resting")
		}
	})

	t.Run("no address: one shared allowance", func(t *testing.T) {
		p, search, _ := start(t)
		for i := range 20 {
			search("", i)
		}
		if p.calls != 10 {
			t.Errorf("%d calls, want 10", p.calls)
		}
	})
}
