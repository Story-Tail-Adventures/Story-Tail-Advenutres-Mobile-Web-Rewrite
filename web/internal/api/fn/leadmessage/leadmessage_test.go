package leadmessage

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/edge"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/carddigits"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/js"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/lead"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/problem"
)

// The branches that answer before the database: the method, the body, the bot checks and
// the field checks. (The rest is proven against Deno in difftest/leads_test.go.)
func TestBeforeTheDatabase(t *testing.T) {
	now := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	d := &edge.Deps{Now: func() time.Time { return now }, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Env: func(string) string { return "" }}
	long := strconv.FormatInt(now.Add(-time.Minute).UnixMilli(), 10)
	cases := []struct {
		name, method, body string
		status             int
		detail             string
	}{
		{"GET", "GET", "", 400, "Use POST."},
		{"not an object", "POST", `[1]`, 400, "Send a JSON object."},
		{"no startedAt", "POST", `{}`, 400, "Send startedAt, the moment the form was drawn."},
		{"honeypot", "POST", `{"website":"x","startedAt":` + long + `}`, 200, ""},
		{"too fast", "POST", `{"startedAt":` + strconv.FormatInt(now.UnixMilli()-500, 10) + `}`, 200, ""},
		{"no first name", "POST", `{"startedAt":` + long + `,"email":"a@b.co","message":"hi"}`, 400, ""},
	}
	for _, c := range cases {
		r := httptest.NewRequest(c.method, "/", strings.NewReader(c.body))
		reply, err := Func(d, r)
		if c.status == 200 {
			b, _ := js.Marshal(reply.Body)
			if err != nil || string(b) != `{"ok":true}` {
				t.Errorf("%s: %v %s", c.name, err, b)
			}
			continue
		}
		p, ok := problem.As(err)
		if !ok || p.Status != c.status || (c.detail != "" && p.Detail != c.detail) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}

// cardNumber is a Luhn-valid number built at run time: the repo's guard refuses one in source.
func cardNumber(t *testing.T) string {
	t.Helper()
	for d := 0; d <= 9; d++ {
		if n := "4" + strings.Repeat("1", 14) + strconv.Itoa(d); carddigits.LuhnValid(n) {
			return n
		}
	}
	t.Fatal("no check digit")
	return ""
}

// The database is nil here, so a note that got as far as a write would panic.
func TestLeadMessageRefusesCardNumber(t *testing.T) {
	now := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	d := &edge.Deps{Now: func() time.Time { return now }, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Env: func(string) string { return "" }}
	card := cardNumber(t)
	for _, text := range []string{"My card is " + card, card[:4] + " " + card[4:8] + " " + card[8:12] + " " + card[12:]} {
		body := `{"startedAt":` + strconv.FormatInt(now.Add(-time.Minute).UnixMilli(), 10) +
			`,"firstName":"Jordan","email":"jordan@example.com","message":"` + text + `"}`
		_, err := Func(d, httptest.NewRequest("POST", "/", strings.NewReader(body)))
		p, ok := problem.As(err)
		if !ok || p.Status != 400 || p.Detail != lead.CardNumberRefusal {
			t.Errorf("got %v", err)
		}
	}
}
