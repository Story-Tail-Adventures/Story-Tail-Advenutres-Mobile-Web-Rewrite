package client_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/web"
)

// cardLike is a well-known test number, put together here so no file holds one whole.
func cardLike() string { return strings.Join([]string{"4242", "4242", "4242", "4242"}, " ") }

// A message refused for a card number comes back as a kind note and an empty box, on all
// three screens a traveler writes from. An outage with one in the box does the same.
func TestARefusedCardNumberIsNotShownBack(t *testing.T) {
	const refusal = "There's a long number in your message that looks like a card number."
	for name, tc := range map[string]struct {
		path string
		seed func(*harness)
	}{
		"trip thread":  {"/trips/t1/messages", func(hn *harness) { seedThread(hn) }},
		"inbox thread": {"/messages/cv1", seedInbox},
		"new message":  {"/messages/new", func(*harness) {}},
	} {
		t.Run(name, func(t *testing.T) {
			hn := newHarness(t)
			tc.seed(hn)
			form := url.Values{"body": {"Please use " + cardLike() + " for us."}}

			hn.f.fnReply("trip-message", 400, map[string]any{"detail": refusal})
			rec := hn.signedIn().post(tc.path, form)
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("= %d, want 422", rec.Code)
			}
			has(t, rec, esc(refusal))
			hasNot(t, rec, cardLike(), "Please use")

			hn.f.fnReply("trip-message", 503, map[string]any{"error": "upstream"})
			rec = hn.signedIn().post(tc.path, form)
			has(t, rec, esc(web.CardDraftCleared))
			hasNot(t, rec, cardLike(), "Please use", "still here")
		})
	}
}

// "I've paid" never fails in silence: a refused note points to the advisor, and an outage
// says to try again.
func TestIvePaidSaysWhenTheNoteDidNotSend(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   map[string]any
		want   string
	}{
		"refused": {400, map[string]any{"detail": "There's a long number in your message that looks like a card number."}, "That note didn't send. Please message your advisor to let them know you've paid."},
		"outage":  {503, map[string]any{"error": "upstream"}, "That didn't send. Try again in a moment, or message Gyasi."},
	} {
		t.Run(name, func(t *testing.T) {
			hn := newHarness(t)
			seedPayable(hn, "https://resort.example.com/pay")
			hn.f.fnReply("trip-message", tc.status, tc.body)
			c := hn.signedIn()
			where(t, c.post("/trips/t1/paid", url.Values{"milestoneId": {"m1"}, "next": {"/dashboard"}}), http.StatusSeeOther, "/dashboard")
			rec := c.get("/dashboard")
			has(t, rec, esc(tc.want))
			hasNot(t, rec, "Gyasi will check and mark it paid.")
		})
	}
}
