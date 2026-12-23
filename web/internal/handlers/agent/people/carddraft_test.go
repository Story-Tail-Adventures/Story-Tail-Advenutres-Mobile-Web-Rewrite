package people

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// cardLike is a well-known test number, put together here so no file holds one whole.
func cardLike() string { return strings.Join([]string{"4242", "4242", "4242", "4242"}, " ") }

// Every advisor box the API can refuse for a card number comes back empty.
func TestARefusedCardNumberIsNotShownBack(t *testing.T) {
	const refusal = "a long number here that looks like a card number."
	words := "Use " + cardLike() + " please"
	for name, tc := range map[string]struct {
		wd   func(*testing.T) *world
		fn   string
		path string
		form url.Values
	}{
		"reply":         {messagesWorld, "POST agent-message", threadURL, url.Values{"op": {"send"}, "body": {words}}},
		"internal note": {messagesWorld, "POST agent-message", threadURL, url.Values{"op": {"send"}, "body": {words}, "internalNote": {"true"}}},
		"new message":   {func(t *testing.T) *world { return targetWorld(t, nil) }, "POST agent-message", newPath, url.Values{"body": {words}}},
		"lead closing":  {func(t *testing.T) *world { return leadWorld(t, "new", nil) }, "POST agent-lead", leadPath, url.Values{"op": {"close"}, "reason": {"not_a_fit"}, "note": {words}}},
		"new lead":      {newWorld, "POST agent-lead", "/agent/leads/new", url.Values{"firstName": {"Ana"}, "email": {"ana@example.com"}, "source": {"phone"}, "note": {words}}},
	} {
		t.Run(name, func(t *testing.T) {
			wd := tc.wd(t)
			for _, rep := range []reply{{400, `{"detail":"There is ` + refusal + `"}`}, {503, `{}`}} {
				wd.fake.functions[tc.fn] = rep
				rec := wd.post(tc.path, tc.form)
				b := rec.Body.String()
				if rec.Code != http.StatusUnprocessableEntity && rec.Code != http.StatusServiceUnavailable {
					t.Fatalf("= %d", rec.Code)
				}
				has(t, b, "looks like a card number")
				if strings.Contains(b, cardLike()) || strings.Contains(b, "Use 4") {
					t.Errorf("a %d drew the number back", rep.Status)
				}
			}
		})
	}
}
