package web

import (
	"strings"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/carddigits"
)

// What a page says when it empties a box itself. The API's own card sentence is shown
// instead whenever it sent one.
const (
	// CardDraftCleared replaces an outage sentence, which would say the words are still there.
	CardDraftCleared = "That didn't send. There was a long number in it that looks like a card number, so we emptied the box to keep it safe. Please write it again without the number."
	// cardDraftAlso follows a refusal that was about something else.
	cardDraftAlso = "We also emptied the box, because it had a long number in it that looks like a card number."
)

// RefusedDraft gets a failed form ready to be drawn again. A server page never shows a card
// number back, so any field holding one is emptied, and the sentence returned says so. Every
// other draft is left as it was typed.
//
// msg is the sentence the page was going to show and outage is the page's own "did not send"
// sentence. draft is the main box: it is also emptied when the API refused for a card number
// that this check did not find.
func RefusedDraft(msg, outage string, draft *string, others ...*string) string {
	cleared := false
	for _, field := range append([]*string{draft}, others...) {
		if carddigits.HasCardNumber(*field) {
			*field, cleared = "", true
		}
	}
	switch {
	case strings.Contains(strings.ToLower(msg), "card number"):
		if !cleared {
			*draft = ""
		}
		return msg
	case !cleared:
		return msg
	case msg == outage:
		return CardDraftCleared
	default:
		return msg + " " + cardDraftAlso
	}
}
