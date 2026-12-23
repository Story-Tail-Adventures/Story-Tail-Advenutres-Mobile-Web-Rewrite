package money

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// An automatic reply refused for a card number comes back empty: not in the box, not in the
// preview line, and not in the label. The dates stay, and so does everything else.
func TestARefusedAutoReplyDoesNotShowTheCardNumber(t *testing.T) {
	card := strings.Join([]string{"4242", "4242", "4242", "4242"}, " ")
	form := url.Values{
		"op": {"save_time_off"}, "timeOffId": {"0195a2c0-1a00-7000-8000-0000000000b9"}, "isNew": {"1"},
		"startsOn": {"2026-12-10"}, "endsOn": {"2026-12-12"}, "label": {"Rest week"},
		"autoReplyEnabled": {"1"}, "autoReplyText": {"Back soon. Use " + card},
	}
	for _, rep := range []reply{
		{Status: 400, Body: `{"detail":"There's a long number here that looks like a card number."}`},
		{Status: 503, Body: `{}`},
	} {
		wd := newWorld(t)
		seedSettings(wd)
		wd.fake.functions["POST agent-settings"] = rep
		rec := wd.post("/agent/settings?tab=availability&away=new", form)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("= %d", rec.Code)
		}
		b := rec.Body.String()
		has(t, b, "looks like a card number", `value="2026-12-10"`, `value="Rest week"`, `name="autoReplyText"`)
		if strings.Contains(b, card) || strings.Contains(b, "Back soon.") || strings.Contains(b, "Clients will read:") {
			t.Errorf("a %d drew the refused reply back", rep.Status)
		}
	}
}
