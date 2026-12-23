package public

import (
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/handlers"
)

func TestAKeptPageIsDrawnOnceForItsDay(t *testing.T) {
	k := &kept{}
	var mu sync.Mutex
	drawn := 0
	draw := func(day string) func() ([]byte, error) {
		return func() ([]byte, error) {
			mu.Lock()
			drawn++
			mu.Unlock()
			return []byte(day), nil
		}
	}
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if b, err := k.get("mon", draw("mon")); err != nil || string(b) != "mon" {
				t.Errorf("got %q %v", b, err)
			}
		})
	}
	wg.Wait()
	if drawn != 1 {
		t.Errorf("fifty visitors at once drew it %d times, want 1", drawn)
	}
	if b, _ := k.get("tue", draw("tue")); string(b) != "tue" || drawn != 2 {
		t.Errorf("the next day got %q after %d drawings", b, drawn)
	}
}

func TestAPageThatWillNotDrawIsNotKept(t *testing.T) {
	k := &kept{}
	if b, err := k.get("mon", func() ([]byte, error) { return []byte("half"), errors.New("no") }); err == nil || b != nil {
		t.Errorf("got %q %v, want the error alone", b, err)
	}
	if b, err := k.get("mon", func() ([]byte, error) { return []byte("whole"), nil }); err != nil || string(b) != "whole" {
		t.Errorf("the next visitor got %q %v", b, err)
	}
	// A drawing that panics must not leave the next visitor waiting for ever.
	func() {
		defer func() { _ = recover() }()
		_, _ = k.get("tue", func() ([]byte, error) { panic("boom") })
	}()
	if b, err := k.get("tue", func() ([]byte, error) { return []byte("whole"), nil }); err != nil || string(b) != "whole" {
		t.Errorf("after a panic: %q %v", b, err)
	}
}

// The date floor turns over in the search time zone and the footer's year in the server's, so
// either one makes a new page.
func TestTheStampTurnsOverWithTheDayAndTheYear(t *testing.T) {
	s := &site{Deps: handlers.Deps{Log: slog.New(slog.DiscardHandler)}}
	at := func(v string) string {
		when, err := time.Parse(time.RFC3339, v)
		if err != nil {
			t.Fatal(err)
		}
		return s.stamp(when)
	}
	if at("2026-06-10T15:00:00Z") != at("2026-06-10T18:00:00Z") {
		t.Error("two hours of one day have two stamps")
	}
	if at("2026-06-10T15:00:00Z") == at("2026-06-11T15:00:00Z") {
		t.Error("two days have one stamp")
	}
	// Midnight UTC on New Year's Eve: a new year in the footer, still the old day in the search.
	if at("2026-12-31T23:59:59Z") == at("2027-01-01T00:00:01Z") {
		t.Error("two years have one stamp")
	}
}
