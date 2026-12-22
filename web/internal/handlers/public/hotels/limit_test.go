package hotels

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"
)

// The caps count what is sent: a second try is another billed lookup, and a search that never
// goes out costs nothing.
func TestTheCapsCountRequests(t *testing.T) {
	fake, srv := newFake(t, slices.Repeat([]reply{{status: 502, body: `{"error":"bad gateway"}`}}, 60)...)
	s, _ := testSearcher(t, srv.URL)

	noDates := arubaArgs()
	noDates.CheckIn = ""
	for range 20 {
		s.Search(context.Background(), noDates)
	}
	if got := len(fake.calls()); got != 0 {
		t.Fatalf("a search with no dates was sent %d times", got)
	}

	var last Status
	for range 5 {
		last = s.Search(context.Background(), arubaArgs()).Status
	}
	if got := len(fake.calls()); got != visitorCap {
		t.Errorf("calls = %d, want %d", got, visitorCap)
	}
	if last != StatusVisitorCap {
		t.Errorf("status = %q, want %q", last, StatusVisitorCap)
	}
}

func TestTheCapsHoldUnderConcurrentSearches(t *testing.T) {
	var l limiter
	now := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	var wg sync.WaitGroup
	var mu sync.Mutex
	admitted := 0
	for i := range 2000 {
		wg.Go(func() {
			if l.take(now, fmt.Sprintf("visitor-%d", i)) == StatusOK {
				mu.Lock()
				admitted++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if admitted != siteCap || len(l.sent) != siteCap {
		t.Errorf("admitted %d and kept %d, want %d of each", admitted, len(l.sent), siteCap)
	}
	if got := l.take(now.Add(siteWindow), "later"); got != StatusOK || len(l.sent) != 1 {
		t.Errorf("a day later: %q with %d kept, want ok with 1", got, len(l.sent))
	}
}
