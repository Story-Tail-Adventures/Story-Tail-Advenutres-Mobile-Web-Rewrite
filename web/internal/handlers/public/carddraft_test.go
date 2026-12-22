package public

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// The guest form keeps what was typed, except a card number.
func TestMessageRefusalDoesNotShowACardNumber(t *testing.T) {
	card := strings.Join([]string{"4242", "4242", "4242", "4242"}, " ")
	for _, status := range []int{http.StatusBadRequest, http.StatusServiceUnavailable} {
		s, fake := formSite(t)
		tmpl := s.template(t, messageSpec)
		fake.answer(status, `{"detail":"Please leave card numbers out."}`)
		b := post(t, s.messagePost(tmpl), "/message", url.Values{
			"firstName": {"Dana"}, "email": {"dana@example.com"}, "message": {"Use " + card},
		}).Body.String()
		if strings.Contains(b, card) || strings.Contains(b, messageUnavailable) {
			t.Errorf("%d: the number, or a promise that the note is still here, was drawn", status)
		}
		if !strings.Contains(b, `value="Dana"`) || !strings.Contains(b, "card number") {
			t.Errorf("%d: the name or the note is missing", status)
		}
	}
}
