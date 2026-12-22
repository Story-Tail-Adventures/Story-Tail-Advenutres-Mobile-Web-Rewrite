package hotels

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func from(visitor string) Args {
	a := arubaArgs()
	a.Visitor = visitor
	return a
}

var (
	goodAnswer = reply{body: `{"properties":[]}`}
	badGateway = reply{status: 502, body: `{"error":"bad gateway"}`}
)

// The paid caps count searches the provider answered, once each.
func TestThePaidCapsCountAnsweredSearches(t *testing.T) {
	fake, srv := newFake(t, slices.Repeat([]reply{goodAnswer}, siteCap)...)
	s, _ := testSearcher(t, srv.URL)

	noDates := arubaArgs()
	noDates.CheckIn = ""
	for range 20 {
		s.Search(context.Background(), noDates)
	}
	for i := range visitorCap + 5 {
		want := StatusEmpty
		if i >= visitorCap {
			want = StatusVisitorCap
		}
		if got := s.Search(context.Background(), from("a")).Status; got != want {
			t.Fatalf("search %d = %q, want %q", i+1, got, want)
		}
	}
	for i := range siteCap {
		s.Search(context.Background(), from(fmt.Sprint(i)))
	}
	if got := s.Search(context.Background(), from("fresh")).Status; got != StatusBudgetExhausted {
		t.Errorf("past the day's cap = %q, want %q", got, StatusBudgetExhausted)
	}
	if got := len(fake.calls()); got != siteCap {
		t.Errorf("calls = %d, want %d", got, siteCap)
	}
}

// A search that failed twice and then came back is one paid search, and a search that failed
// for good is none.
func TestFailedCallsDoNotSpendThePaidCaps(t *testing.T) {
	var queue []reply
	for range visitorCap {
		queue = append(queue, badGateway, badGateway, goodAnswer)
	}
	_, srv := newFake(t, queue...)
	s, _ := testSearcher(t, srv.URL)
	for i := range visitorCap {
		if got := s.Search(context.Background(), from("a")).Status; got != StatusEmpty {
			t.Fatalf("search %d = %q", i+1, got)
		}
	}
	if got := len(s.limit.paid); got != visitorCap {
		t.Errorf("counted %d paid searches, want %d", got, visitorCap)
	}

	for name, r := range map[string]reply{
		"a 502":                  badGateway,
		"a bad key":              {status: 401, body: `{"error":"Invalid API key."}`},
		"a 200 that is an error": {body: `{"error":"We had trouble with that search."}`},
		"a redirect":             {status: 302, location: "https://example.com/"},
	} {
		_, srv := newFake(t, slices.Repeat([]reply{r}, 1+maxRetries)...)
		s, _ := testSearcher(t, srv.URL)
		s.Search(context.Background(), from("a"))
		if got := len(s.limit.paid); got != 0 {
			t.Errorf("%s was counted as %d paid searches", name, got)
		}
	}

	// A 200 we could not read was still answered, and is one search however often it is tried.
	// So was one that says there is nothing to show.
	for _, body := range []string{`not json`, `{"error":"Google Hotels hasn't returned any results for this query."}`} {
		_, srv = newFake(t, slices.Repeat([]reply{{body: body}}, 1+maxRetries)...)
		s, _ = testSearcher(t, srv.URL)
		s.Search(context.Background(), from("a"))
		if got := len(s.limit.paid); got != 1 {
			t.Errorf("a 200 saying %s was counted %d times, want 1", body, got)
		}
	}
}

// While the provider is failing, the second ceiling stops the calls.
func TestTheAttemptCeilings(t *testing.T) {
	fake, srv := newFake(t, slices.Repeat([]reply{badGateway}, siteAttempts+20)...)
	s, _ := testSearcher(t, srv.URL)

	var last Status
	for range visitorCap + 5 {
		last = s.Search(context.Background(), from("a")).Status
	}
	if got := len(fake.calls()); got != visitorAttempts || last != StatusVisitorCap {
		t.Errorf("one visitor: %d calls ending %q, want %d ending %q", got, last, visitorAttempts, StatusVisitorCap)
	}
	for i := range siteCap + 5 {
		last = s.Search(context.Background(), from(fmt.Sprint(i))).Status
	}
	if got := len(fake.calls()); got != siteAttempts || last != StatusBudgetExhausted {
		t.Errorf("the site: %d calls ending %q, want %d ending %q", got, last, siteAttempts, StatusBudgetExhausted)
	}
	if len(s.limit.paid) != 0 {
		t.Errorf("%d places were not given back", len(s.limit.paid))
	}
	if visitorAttempts != 30 || siteAttempts != 90 {
		t.Errorf("ceilings are %d and %d, want 30 and 90", visitorAttempts, siteAttempts)
	}
}

// A visitor who left before anything was sent, or before the provider answered, used no paid
// place.
func TestACancelledSearchSpendsNothing(t *testing.T) {
	fake, srv := newFake(t)
	s, _ := testSearcher(t, srv.URL)
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	s.Search(gone, from("a"))
	if len(fake.calls()) != 0 || len(s.limit.paid) != 0 || len(s.limit.sent) != 0 {
		t.Errorf("already gone: %d calls, %d paid, %d attempts; want none", len(fake.calls()), len(s.limit.paid), len(s.limit.sent))
	}

	ctx, leave := context.WithCancel(context.Background())
	slow := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		leave()
		<-r.Context().Done()
	}))
	defer slow.Close()
	s, _ = testSearcher(t, slow.URL)
	s.Search(ctx, from("a"))
	if len(s.limit.paid) != 0 || len(s.limit.sent) != 1 {
		t.Errorf("left half way: %d paid, %d attempts; want 0 and 1", len(s.limit.paid), len(s.limit.sent))
	}
}

// Many searches at once, every one held open until all have been let in or turned away: the
// cap is asked before a call goes out, not when the answer comes back.
func TestTheCapsHoldUnderConcurrentSearches(t *testing.T) {
	const crowd = 200
	for name, tc := range map[string]struct {
		visitor func(int) string
		want    int64
	}{
		"many visitors": {func(i int) string { return fmt.Sprint(i) }, siteCap},
		"one visitor":   {func(int) string { return "same" }, visitorCap},
	} {
		var calls, refused atomic.Int64
		open := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			<-open
			_, _ = w.Write([]byte(goodAnswer.body))
		}))
		s := New(Config{Enabled: true, APIKey: testKey, BaseURL: srv.URL})
		var wg sync.WaitGroup
		for i := range crowd {
			wg.Go(func() {
				if st := s.Search(context.Background(), from(tc.visitor(i))).Status; st != StatusEmpty {
					refused.Add(1)
				}
			})
		}
		deadline := time.Now().Add(8 * time.Second)
		for refused.Load()+calls.Load() < crowd && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		close(open)
		wg.Wait()
		srv.Close()
		if calls.Load() != tc.want || refused.Load() != crowd-tc.want {
			t.Errorf("%s: %d calls and %d refused, want %d and %d", name, calls.Load(), refused.Load(), tc.want, crowd-tc.want)
		}
		if got := len(s.limit.paid); int64(got) != tc.want {
			t.Errorf("%s: %d counted, want %d", name, got, tc.want)
		}
	}
}

// The windows open again on time, tries while capped do not push them back, and a flood of
// addresses is not remembered.
func TestTheCapsRollOver(t *testing.T) {
	start := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	var l limiter
	for range visitorCap {
		if _, got := l.reserve(start, "a"); got != StatusOK {
			t.Fatal(got)
		}
	}
	for _, c := range []struct {
		after time.Duration
		want  Status
	}{{0, StatusVisitorCap}, {-2 * time.Hour, StatusVisitorCap}, {visitorWindow - 1, StatusVisitorCap}, {visitorWindow, StatusOK}} {
		if _, got := l.reserve(start.Add(c.after), "a"); got != c.want {
			t.Errorf("one visitor after %v = %q, want %q", c.after, got, c.want)
		}
	}

	l = limiter{}
	for i := range 5000 {
		_, _ = l.reserve(start, fmt.Sprint(i))
		_ = l.attempt(start, fmt.Sprint(i))
	}
	if len(l.paid) != siteCap || len(l.sent) != siteAttempts {
		t.Errorf("kept %d and %d, want %d and %d", len(l.paid), len(l.sent), siteCap, siteAttempts)
	}
	if _, got := l.reserve(start.Add(siteWindow-1), "z"); got != StatusBudgetExhausted {
		t.Errorf("just under a day = %q", got)
	}
	if _, got := l.reserve(start.Add(siteWindow), "z"); got != StatusOK || len(l.paid) != 1 {
		t.Errorf("a day later = %q with %d kept, want ok with 1", got, len(l.paid))
	}
}
