package trips_test

import "testing"

// The advisor's role, name and time zone are one row, so a page reads it once: before
// anything else, and never again for the name.
func TestAPageReadsTheAdvisorsOwnRowOnce(t *testing.T) {
	a := detailApp(t)
	rec := a.get("/agent/trips/" + tripID)
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	has(t, rec, ">GS<")
	if a.fake.ownRowReads != 1 {
		t.Errorf("platform_user was read %d times, want 1", a.fake.ownRowReads)
	}
}

// A role that cannot be read is not an advisor's: the visitor goes home and no trip is read.
func TestAFailedOwnRowReadOpensNothing(t *testing.T) {
	a := detailApp(t)
	a.fake.ownRowDown = true
	rec := a.get("/agent/trips/" + tripID)
	if rec.Code != 303 || rec.Header().Get("Location") != "/dashboard" {
		t.Errorf("got %d %q, want a redirect to /dashboard", rec.Code, rec.Header().Get("Location"))
	}
	if n := a.fake.readCount(); n != 0 {
		t.Errorf("%d reads ran for a visitor whose role is unknown", n)
	}
}
