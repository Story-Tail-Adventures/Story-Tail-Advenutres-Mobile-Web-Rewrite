package web

import (
	"strings"
	"testing"
)

// cardLike is a well-known test number, put together here so no file holds one whole.
func cardLike() string { return strings.Join([]string{"4242", "4242", "4242", "4242"}, " ") }

func TestRefusedDraft(t *testing.T) {
	const outage = "That didn't send. Your words are still here."
	const refusal = "There's a long number here that looks like a card number. Please take it out."
	for name, tc := range map[string]struct {
		draft, msg, wantDraft, wantMsg string
	}{
		"an outage keeps ordinary words":        {"Aruba in May?", outage, "Aruba in May?", outage},
		"another refusal keeps ordinary words":  {"Aruba in May?", "Too long.", "Aruba in May?", "Too long."},
		"a card refusal empties the box":        {"It is " + cardLike(), refusal, "", refusal},
		"a card refusal this page cannot see":   {"It is hidden", refusal, "", refusal},
		"an outage never promises a gone draft": {"It is " + cardLike(), outage, "", CardDraftCleared},
		"another refusal says the box is empty": {"It is " + cardLike(), "Too long.", "", "Too long. " + cardDraftAlso},
	} {
		t.Run(name, func(t *testing.T) {
			draft := tc.draft
			if msg := RefusedDraft(tc.msg, outage, &draft); draft != tc.wantDraft || msg != tc.wantMsg {
				t.Errorf("draft %q, message %q", draft, msg)
			}
		})
	}

	// Only the box that holds the number is emptied when a form has several.
	note, phone := "Aruba in May?", cardLike()
	RefusedDraft(refusal, outage, &note, &phone)
	if note != "Aruba in May?" || phone != "" {
		t.Errorf("note %q, phone %q", note, phone)
	}
}
