package money

import (
	"net/http"
	"strings"
	"testing"
)

// The role, the name and the time zone are one row, read once per page.
func TestAPageReadsTheAdvisorsOwnRowOnce(t *testing.T) {
	wd := newWorld(t)
	wd.seedDashboard()
	rec := wd.get("/agent/commission")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), ">GS<") {
		t.Fatalf("status %d, or no initials on the page", rec.Code)
	}
	if wd.fake.ownRowReads != 1 {
		t.Errorf("platform_user was read %d times, want 1", wd.fake.ownRowReads)
	}
}
