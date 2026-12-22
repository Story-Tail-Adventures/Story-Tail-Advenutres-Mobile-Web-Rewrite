package tripmessage

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/edge"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/service"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/carddigits"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/js"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/message"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/problem"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/supa"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/uuid"
)

var now = time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)

const (
	docA = "0195a2c0-0000-7000-8000-00000000000a"
	docB = "0195a2c0-0000-7000-8000-00000000000b"
	docC = "0195a2c0-0000-7000-8000-00000000000c"
)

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

// signedInClient is a Deps whose sign-in answers as a client and whose database refuses
// everything else, so a test can say what was never reached.
func signedInClient(t *testing.T) (*edge.Deps, *[]string) {
	t.Helper()
	const user = "0195a2c0-0000-7000-8000-0000000000aa"
	reached := &[]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/user"):
			_, _ = io.WriteString(w, `{"id":"`+user+`"}`)
		case strings.HasSuffix(r.URL.Path, "/platform_user"):
			_, _ = io.WriteString(w, `[{"id":"`+user+`","role":"client","agent_id":null,"client_id":"`+user+`","account":{"locked_at":null}}]`)
		default:
			*reached = append(*reached, r.Method+" "+r.URL.Path)
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	t.Cleanup(srv.Close)
	return &edge.Deps{
		DB:   service.New(srv.URL, "k", nil),
		Auth: supa.New(srv.URL, "anon", nil),
		Log:  slog.New(slog.NewTextHandler(io.Discard, nil)),
		Now:  func() time.Time { return now },
	}, reached
}

func post(d *edge.Deps, in string) error {
	r := httptest.NewRequest("POST", "/functions/v1/trip-message", strings.NewReader(in))
	r.Header.Set("Authorization", "Bearer token")
	_, err := Func(d, r)
	return err
}

func TestTripMessageRefusesCardNumber(t *testing.T) {
	card := cardNumber(t)
	d, reached := signedInClient(t)
	for _, text := range []string{
		"My card is " + card,
		card[:4] + " " + card[4:8] + " " + card[8:12] + " " + card[12:],
		"ref" + card[:4] + "-" + card[4:8] + "-" + card[8:12] + "-" + card[12:] + ", thanks!",
	} {
		err := post(d, `{"messageId":"`+uuid.NewAt(now)+`","body":"`+text+`"}`)
		wantDetail(t, err, 400, message.CardNumberRefusal)
	}
	if len(*reached) != 0 {
		t.Errorf("a refused message reached the database: %v", *reached)
	}

	// A long reference that is not a card number still goes through the check.
	last := (int(card[15]-'0') + 1) % 10
	ref := card[:15] + strconv.Itoa(last)
	if _, err := parse(body(t, `{"messageId":"`+uuid.NewAt(now)+`","body":"Booking `+ref+`"}`), now); err != nil {
		t.Errorf("a booking reference was refused: %v", err)
	}
}

func TestAttachmentIdsMustBeUUIDs(t *testing.T) {
	d, reached := signedInClient(t)
	for _, bad := range []string{"", "a", docA + ",x", docA + `)`, "null"} {
		err := post(d, `{"messageId":"`+uuid.NewAt(now)+`","body":"hi","attachmentDocumentIds":["`+docB+`","`+bad+`"]}`)
		wantDetail(t, err, 400, "attachmentDocumentIds must be document ids.")
	}
	if len(*reached) != 0 {
		t.Errorf("a refused message reached the database: %v", *reached)
	}
}

func body(t *testing.T, s string) js.Value {
	t.Helper()
	v, err := js.ParseObject([]byte(s))
	if err != nil {
		t.Fatalf("parse %s: %v", s, err)
	}
	return v
}

func wantDetail(t *testing.T, err error, status int, detail string) {
	t.Helper()
	p, ok := problem.As(err)
	if !ok || p.Status != status || p.Detail != detail {
		t.Errorf("got %v, want %d %q", err, status, detail)
	}
}

func TestMethodIsCheckedFirst(t *testing.T) {
	_, err := Func(nil, httptest.NewRequest("GET", "/functions/v1/trip-message", nil))
	wantDetail(t, err, 400, "Use POST.")
}

func TestParseRefusals(t *testing.T) {
	id := uuid.NewAt(now)
	q := func(rest string) string { return `{"messageId":"` + id + `"` + rest + `}` }
	long := strings.Repeat("a", maxBody-1) + "\U0001F600" // 8001 UTF-16 units
	for _, c := range []struct{ name, in, detail string }{
		{"no id", `{}`, "Send a messageId."},
		{"id not a string", `{"messageId":7}`, "Send a messageId."},
		{"not v7", `{"messageId":"banana"}`, "messageId must be a recent UUID v7: Not a UUID v7: banana"},
		{"v4", `{"messageId":"0195a2c0-1a00-4000-8000-000000000001"}`,
			"messageId must be a recent UUID v7: Not a UUID v7: 0195a2c0-1a00-4000-8000-000000000001"},
		{"old", `{"messageId":"` + uuid.NewAt(now.Add(-61*time.Minute)) + `"}`,
			"messageId must be a recent UUID v7: UUID v7 timestamp is more than 3600000ms old"},
		{"future", `{"messageId":"` + uuid.NewAt(now.Add(61*time.Minute)) + `"}`,
			"messageId must be a recent UUID v7: UUID v7 timestamp is more than 3600000ms in the future"},
		{"trip number", q(`,"tripId":5`), "tripId must be a string."},
		{"trip object", q(`,"tripId":{}`), "tripId must be a string."},
		{"conversation bool", q(`,"conversationId":false`), "conversationId must be a string."},
		{"trip checked before conversation", q(`,"conversationId":1,"tripId":1`), "tripId must be a string."},
		{"both", q(`,"tripId":"a","conversationId":"b"`), "Send a tripId or a conversationId, not both."},
		{"both, even empty", q(`,"tripId":"","conversationId":""`), "Send a tripId or a conversationId, not both."},
		{"no body", q(``), "A message needs something in it."},
		{"blank body", q(`,"body":" \n\t` + "\U000000a0" + ` "`), "A message needs something in it."},
		{"body number", q(`,"body":42`), "A message needs something in it."},
		{"long body", q(`,"body":"` + long + `"`), "Keep it under 8000 characters."},
		{"attachments object", q(`,"body":"hi","attachmentDocumentIds":{}`), "attachmentDocumentIds must be an array."},
		{"attachments string", q(`,"body":"hi","attachmentDocumentIds":"x"`), "attachmentDocumentIds must be an array."},
		{"too many", q(`,"body":"hi","attachmentDocumentIds":["1","2","3","4","5","6","7","8","9","10","11"]`), "At most 10 attachments."},
		{"not strings", q(`,"body":"hi","attachmentDocumentIds":["a",null]`), "attachmentDocumentIds must be strings."},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := parse(body(t, c.in), now)
			wantDetail(t, err, 400, c.detail)
		})
	}
}

func TestParseAccepts(t *testing.T) {
	id := uuid.NewAt(now.Add(-59 * time.Minute))
	got, err := parse(body(t, `{"messageId":"`+id+`","body":"  hello  ","attachmentDocumentIds":["`+docB+`","`+docA+`","`+docB+`","`+docC+`","`+docA+`"]}`), now)
	if err != nil {
		t.Fatal(err)
	}
	if got.MessageID != id || got.Body != "hello" || got.TripGiven || got.TripID != nil || got.ConversationID != nil {
		t.Errorf("got %+v", got)
	}
	if !reflect.DeepEqual(got.Attachments, []string{docB, docA, docC}) {
		t.Errorf("attachments %v", got.Attachments)
	}

	// An explicit null tripId is "given" (the audit metadata carries null), absent is not.
	got, _ = parse(body(t, `{"messageId":"`+id+`","body":"x","tripId":null,"conversationId":"c"}`), now)
	if !got.TripGiven || got.TripID != nil || got.ConversationID == nil || *got.ConversationID != "c" {
		t.Errorf("got %+v", got)
	}
	got, _ = parse(body(t, `{"messageId":"`+id+`","body":"x","tripId":"t","attachmentDocumentIds":null}`), now)
	if !got.TripGiven || got.TripID == nil || *got.TripID != "t" || got.Attachments != nil {
		t.Errorf("got %+v", got)
	}
	// Exactly 8000 UTF-16 units is allowed.
	if _, err := parse(body(t, `{"messageId":"`+id+`","body":"`+strings.Repeat("a", 7998)+"\U0001F600"+`"}`), now); err != nil {
		t.Errorf("8000 units refused: %v", err)
	}
}

func TestPreview(t *testing.T) {
	str := func(u []uint16) string { return string(utf16.Decode(u)) }
	if got := str(previewUnits("  hello \n\n  world\t ")); got != "hello world" {
		t.Errorf("one line: %q", got)
	}
	// A space after unit 120 is close enough: cut there.
	in := strings.Repeat("a", 125) + " " + strings.Repeat("b", 30)
	if got := str(previewUnits(in)); got != strings.Repeat("a", 125)+"\U00002026" {
		t.Errorf("word boundary: %q", got)
	}
	// A space at or before 120 is too far back: cut at 140.
	in = strings.Repeat("a", 120) + " " + strings.Repeat("b", 30)
	if got := str(previewUnits(in)); got != strings.Repeat("a", 120)+" "+strings.Repeat("b", 19)+"\U00002026" {
		t.Errorf("hard cut: %q", got)
	}
	if got := str(previewUnits(strings.Repeat("x", 140))); got != strings.Repeat("x", 140) {
		t.Errorf("140 fits: %q", got)
	}
	// An emoji across the cut leaves its high half, which JSON.stringify escapes.
	in = strings.Repeat("a", 139) + "\U0001F600" + "bbb"
	if got := string(previewJSON(in)); got != `"`+strings.Repeat("a", 139)+`\ud83d`+"\U00002026"+`"` {
		t.Errorf("lone surrogate: %s", got)
	}
	if got := string(previewJSON("say \"hi\" <ok> \U0001F600 \x01")); got != `"say \"hi\" <ok> `+"\U0001F600"+` \u0001"` {
		t.Errorf("escaping: %s", got)
	}
}

func TestRecentV7Problem(t *testing.T) {
	ms := now.Add(500 * time.Microsecond) // Date.now() has no sub-millisecond part
	if got := recentV7Problem(uuid.NewAt(now.Add(-time.Hour)), ms); got != "" {
		t.Errorf("exactly an hour old: %q", got)
	}
	if got := recentV7Problem(strings.ToUpper(uuid.NewAt(now)), now); got != "" {
		t.Errorf("upper case: %q", got)
	}
}
