package client_test

import (
	"net/http"
	"strings"
	"testing"
)

// A trip Gyasi has only started to write up. The itinerary is published, so the page is
// theirs to read, but it holds one day or none yet: there is nothing to pick between, and the
// day strip leaves the page.

func seedShortItinerary(hn *harness, days ...map[string]any) {
	seedItinerary(hn)
	hn.f.rows("itinerary_day", days...)
	if len(days) == 0 {
		hn.f.rows("itinerary_activity")
	}
}

func TestAnItineraryWithNoDaysYetSaysSo(t *testing.T) {
	hn := newHarness(t)
	seedShortItinerary(hn)
	rec := hn.signedIn().get("/trips/t1/itinerary")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	// The trip, the note and the info card are all still worth reading without a day.
	has(t, rec, "Aruba in April", "Four nights of nothing to do, which is the point.",
		"No days yet", "Gyasi adds the days as the pieces of the trip are confirmed.",
		"Important info", `href="/trips/t1"`)
	// Published with no days is not the same as not published, and no sample row ships.
	hasNot(t, rec, "cl-day-strip", "cl-day-chip", "cl-days", "cl-day-head", "cl-activity",
		"/itinerary/1", esc("Your itinerary isn't ready yet"))
}

func TestAnItineraryWithOneDayHasNoDayStrip(t *testing.T) {
	hn := newHarness(t)
	seedShortItinerary(hn, map[string]any{"id": "d1", "day_number": 1, "date": "2029-04-03", "label": "Arrival"})
	rec := hn.signedIn().get("/trips/t1/itinerary")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	has(t, rec, "Aruba in April", "Day 01", "Arrival", "Check in at the resort", "14:00", "Important info")
	hasNot(t, rec, "cl-day-strip", "cl-day-chip", "No days yet", "Day 02")
	// Without the strip, the day's own heading is the one way to its page.
	if n := strings.Count(rec.Body.String(), `href="/trips/t1/itinerary/1"`); n != 1 {
		t.Errorf("%d links to the day, want 1", n)
	}
}
