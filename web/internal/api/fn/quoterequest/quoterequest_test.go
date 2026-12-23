package quoterequest

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/apitest"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/edge"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/js"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/problem"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/quote"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/uuid"
)

var now = time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)

const emoji = "\U0001F600"

func TestMethodIsCheckedFirst(t *testing.T) {
	_, err := Func(nil, httptest.NewRequest("GET", "/functions/v1/quote-request", nil))
	p, ok := problem.As(err)
	if !ok || p.Status != 400 || p.Detail != "Use POST." {
		t.Errorf("%v", err)
	}
}

func parsed(t *testing.T, kv ...any) (js.Value, quote.QuoteInput) {
	t.Helper()
	o := js.O("tripId", uuid.NewAt(now), "kind", "hotel")
	for i := 0; i+1 < len(kv); i += 2 {
		o = o.Set(kv[i].(string), kv[i+1])
	}
	b, _ := js.Marshal(o)
	v, err := js.ParseObject(b)
	if err != nil {
		t.Fatal(err)
	}
	in, err := quote.ParseBody(v, now)
	if err != nil {
		t.Fatal(err)
	}
	return v, in
}

func raw(v any) string {
	switch t := v.(type) {
	case json.RawMessage:
		return string(t)
	default:
		b, _ := js.Marshal(t)
		return string(b)
	}
}

// With no emoji across a cut, every value is the domain's own.
func TestCutsLeaveWholeTextAlone(t *testing.T) {
	v, in := parsed(t, "name", "  Bucuti &\n Tara ", "location", "Aruba", "note", strings.Repeat(emoji, 1000),
		"apiReference", "ref", "snapshot", js.O("photoUrl", "https://x/y.jpg", "amenities", []string{emoji, "pool"}, "rating", 4.5))
	c := denoCuts(v, in)
	if !reflect.DeepEqual(c.title, in.Title) || !reflect.DeepEqual(c.displayName, in.DisplayName) ||
		!reflect.DeepEqual(c.location, in.Location) || !reflect.DeepEqual(c.destinations, in.Destinations) ||
		!reflect.DeepEqual(c.notes, in.Note) || !reflect.DeepEqual(c.apiReference, in.APIReference) ||
		!reflect.DeepEqual(c.snapshot, in.Snapshot) {
		t.Errorf("cuts changed whole text: %+v", c)
	}
}

// Where the TypeScript's .slice() stranded half an emoji, the write carries the same lone
// surrogate JSON.stringify sent.
func TestCutsKeepTheLoneHalf(t *testing.T) {
	name := strings.Repeat("a", 119) + emoji
	v, in := parsed(t, "name", name, "location", strings.Repeat("b", 119)+emoji+"c")
	c := denoCuts(v, in)
	wantName := `"` + strings.Repeat("a", 119) + `\ud83d"`
	if raw(c.displayName) != wantName || raw(c.title) != wantName {
		t.Errorf("name %s, title %s", raw(c.displayName), raw(c.title))
	}
	wantLoc := `"` + strings.Repeat("b", 119) + `\ud83d"`
	if raw(c.location) != wantLoc || raw(c.destinations) != "["+wantLoc+"]" {
		t.Errorf("location %s, destinations %s", raw(c.location), raw(c.destinations))
	}

	// The title alone: a short name, and " \U000000B7 " plus a location cut through an emoji at 120.
	v, in = parsed(t, "name", "Sea", "location", strings.Repeat("b", 113)+emoji)
	c = denoCuts(v, in)
	if raw(c.title) != `"Sea `+"\U000000B7"+` `+strings.Repeat("b", 113)+`\ud83d"` {
		t.Errorf("title %s", raw(c.title))
	}
	if raw(c.location) != raw(in.Location) || raw(c.displayName) != raw(in.DisplayName) {
		t.Errorf("location %s or name %s changed", raw(c.location), raw(c.displayName))
	}

	v, in = parsed(t, "name", "x", "note", strings.Repeat("n", 1999)+emoji, "apiReference", strings.Repeat("r", 219)+emoji,
		"snapshot", js.O("propertyToken", strings.Repeat("p", 299)+emoji, "amenities", []any{1, strings.Repeat("m", 59) + emoji, "wifi"}))
	c = denoCuts(v, in)
	if raw(c.notes) != `"`+strings.Repeat("n", 1999)+`\ud83d"` || raw(c.apiReference) != `"`+strings.Repeat("r", 219)+`\ud83d"` {
		t.Errorf("note or reference: %s %s", raw(c.notes), raw(c.apiReference))
	}
	snap := raw(c.snapshot)
	if !strings.Contains(snap, `"propertyToken":"`+strings.Repeat("p", 299)+`\ud83d"`) ||
		!strings.Contains(snap, `"amenities":["`+strings.Repeat("m", 59)+`\ud83d","wifi"]`) ||
		!strings.HasSuffix(snap, `"capturedAt":"2026-11-06T12:00:00.000Z"}`) {
		t.Errorf("snapshot %s", snap)
	}
	if !strings.Contains(raw(in.Snapshot), "\U0000FFFD") {
		t.Error("the domain's own snapshot was changed")
	}
}

func TestJSONUnits(t *testing.T) {
	for in, want := range map[string]string{
		"plain":                  `"plain"`,
		"say \"hi\"\n<&>":        `"say \"hi\"\n<&>"`,
		emoji + "\U00002028\x7f": `"` + emoji + "\U00002028\x7f" + `"`,
	} {
		if got := string(jsonUnits(utf16Of(in))); got != want {
			t.Errorf("%q: %s, want %s", in, got, want)
		}
	}
	if got := string(jsonUnits([]uint16{'a', 0xdc00, 'b'})); got != `"a\udc00b"` {
		t.Errorf("lone low half: %s", got)
	}
}

func utf16Of(s string) []uint16 { return utf16.Encode([]rune(s)) }

// book is a pretend database that remembers: the trips, and the audit row each request leaves.
// The limit is counted from it the way Postgres would count.
type book struct {
	t       *testing.T
	mu      sync.Mutex
	at      time.Time
	trips   map[string]string // id to status
	sent    []time.Time       // one per trip.inquiry_created row
	alerts  int
	refuse  string               // "METHOD table" that answers 500
	arrived func(c apitest.Call) // called before a call is answered, outside the lock
}

func (b *book) clock() time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.at
}

func (b *book) answer(w http.ResponseWriter, c apitest.Call) {
	if b.arrived != nil {
		b.arrived(c)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.refuse == c.Method+" "+c.Table {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	switch {
	case c.Is("GET", "client"):
		_, _ = io.WriteString(w, `[{"id":"`+apitest.ClientID+`","agent_id":"a1","first_name":"Jo"}]`)
	case c.Is("GET", "trip"):
		if c.Query.Get("client_id") != "eq."+apitest.ClientID {
			b.t.Errorf("looked for a trip that may not be theirs: %v", c.Query)
		}
		id := strings.TrimPrefix(c.Query.Get("id"), "eq.")
		if _, there := b.trips[id]; there {
			_, _ = io.WriteString(w, `[{"id":"`+id+`"}]`)
			return
		}
		_, _ = io.WriteString(w, `[]`)
	case c.Is("HEAD", "audit_event"):
		if c.Query.Get("event_type") != "eq.trip.inquiry_created" || c.Query.Get("actor_user_id") != "eq."+apitest.UserID {
			b.t.Errorf("counted %v", c.Query)
		}
		since, err := time.Parse(time.RFC3339Nano, strings.TrimPrefix(c.Query.Get("created_at"), "gte."))
		if err != nil {
			b.t.Errorf("counted since %q", c.Query.Get("created_at"))
		}
		n := 0
		for _, at := range b.sent {
			if !at.Before(since) {
				n++
			}
		}
		w.Header().Set("Content-Range", fmt.Sprintf("*/%d", n))
	case c.Is("POST", "trip"):
		if c.Merges() {
			b.t.Error("the trip was written as an upsert")
		}
		var row struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal([]byte(c.Body), &row)
		if _, there := b.trips[row.ID]; there {
			w.WriteHeader(http.StatusConflict)
			_, _ = io.WriteString(w, `{"code":"23505","message":"duplicate key value violates unique constraint"}`)
			return
		}
		b.trips[row.ID] = "inquiry"
		w.WriteHeader(http.StatusCreated)
	case c.Is("POST", "trip_component"):
		w.WriteHeader(http.StatusCreated)
	case c.Is("POST", "audit_event"):
		if !strings.Contains(c.Body, `"trip.inquiry_created"`) || !strings.Contains(c.Body, `"actor_user_id":"`+apitest.UserID+`"`) {
			b.t.Errorf("audited %s", c.Body)
		}
		b.sent = append(b.sent, b.at)
		w.WriteHeader(http.StatusCreated)
	case c.Is("POST", "rpc/alert_quote_request"):
		b.alerts++
		_, _ = io.WriteString(w, `null`)
	default:
		apitest.Unexpected(b.t, w, c)
	}
}

func newBook(t *testing.T) (*book, *edge.Deps) {
	b := &book{t: t, at: now, trips: map[string]string{}}
	d, _ := apitest.SignedInClient(t, now, b.answer)
	d.Now = b.clock
	return b, d
}

// ask sends one quote request and answers its status and sentence. A plain error is a 500.
func ask(ctx context.Context, d *edge.Deps, tripID string) (int, string) {
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(`{"tripId":"`+tripID+`","kind":"hotel","name":"Bucuti"}`))
	r.Header.Set("Authorization", "Bearer token")
	reply, err := Func(d, r)
	if err == nil {
		return reply.Status, ""
	}
	if p, ok := problem.As(err); ok {
		return p.Status, p.Detail
	}
	return 500, ""
}

// At most 5 an hour and 20 a day for one client (BRD §6.5). Over it nothing is written.
func TestQuoteRequestIsRateLimited(t *testing.T) {
	b, d := newBook(t)
	ctx := context.Background()
	for i := 1; i <= 7; i++ {
		status, detail := ask(ctx, d, uuid.NewAt(b.clock()))
		if (i <= 5 && status != 201) || (i > 5 && (status != 429 || detail != hourlyRefusal)) {
			t.Errorf("request %d in the hour: %d %q", i, status, detail)
		}
	}
	if len(b.trips) != 5 || len(b.sent) != 5 || b.alerts != 5 {
		t.Errorf("%d trips, %d audit rows, %d alerts", len(b.trips), len(b.sent), b.alerts)
	}
	for hour := 1; hour <= 4; hour++ {
		b.mu.Lock()
		b.at = b.at.Add(61 * time.Minute)
		b.mu.Unlock()
		for i := 1; i <= 5; i++ {
			status, detail := ask(ctx, d, uuid.NewAt(b.clock()))
			if (hour <= 3 && status != 201) || (hour == 4 && (status != 429 || detail != dailyRefusal)) {
				t.Errorf("hour %d, request %d: %d %q", hour, i, status, detail)
			}
		}
	}
	if len(b.trips) != 20 {
		t.Errorf("%d trips in a day", len(b.trips))
	}
}

// Requests that arrive together are counted one at a time.
func TestQuoteRequestBurstStopsAtTheLimit(t *testing.T) {
	b, d := newBook(t)
	b.arrived = func(apitest.Call) { time.Sleep(time.Millisecond) } // a network hop
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ask(context.Background(), d, uuid.NewAt(now))
		}()
	}
	wg.Wait()
	if len(b.trips) != maxPerHour || b.alerts != maxPerHour {
		t.Errorf("%d trips and %d alerts from a burst, want %d", len(b.trips), b.alerts, maxPerHour)
	}
}

// What the client sent is what counts: not where the advisor has moved it since, and not a trip
// the advisor made by hand.
func TestQuoteRequestCountsWhatTheClientSent(t *testing.T) {
	b, d := newBook(t)
	for i := 0; i < 30; i++ {
		b.trips[uuid.NewAt(now)] = "inquiry" // the advisor's own work: no request behind it
	}
	for i := 0; i < maxPerHour; i++ {
		if status, _ := ask(context.Background(), d, uuid.NewAt(now)); status != 201 {
			t.Fatalf("request %d: %d", i, status)
		}
	}
	for id := range b.trips {
		b.trips[id] = "cancelled"
	}
	if status, detail := ask(context.Background(), d, uuid.NewAt(now)); status != 429 || detail != hourlyRefusal {
		t.Errorf("after the advisor cancelled them: %d %q", status, detail)
	}
}

// A retry of a request that landed hears that it landed, even with the hour used up.
func TestQuoteRequestRepeatIsAnsweredBeforeTheLimit(t *testing.T) {
	b, d := newBook(t)
	last := ""
	for i := 0; i < maxPerHour; i++ {
		last = uuid.NewAt(now)
		ask(context.Background(), d, last)
	}
	if status, detail := ask(context.Background(), d, last); status != 400 || detail != "That request has already been sent." {
		t.Errorf("%d %q", status, detail)
	}
	if len(b.trips) != maxPerHour || len(b.sent) != maxPerHour {
		t.Errorf("%d trips, %d audit rows", len(b.trips), len(b.sent))
	}
}

// A caller who goes away once the trip is being written still leaves the row the limit counts.
func TestQuoteRequestIsCountedWhenTheCallerHangsUp(t *testing.T) {
	b, d := newBook(t)
	ctx, hangUp := context.WithCancel(context.Background())
	defer hangUp()
	b.arrived = func(c apitest.Call) {
		if c.Is("POST", "trip") {
			hangUp()
		}
	}
	ask(ctx, d, uuid.NewAt(now))
	if len(b.trips) != 1 || len(b.sent) != 1 {
		t.Errorf("%d trips and %d audit rows", len(b.trips), len(b.sent))
	}
}

// When the count cannot be read, nothing gets past it.
func TestQuoteRequestWithoutACountWritesNothing(t *testing.T) {
	for _, down := range []string{"HEAD audit_event", "GET trip"} {
		b, d := newBook(t)
		b.refuse = down
		if status, _ := ask(context.Background(), d, uuid.NewAt(now)); status != 500 || len(b.trips) != 0 || b.alerts != 0 {
			t.Errorf("%s down: %d, %d trips, %d alerts", down, status, len(b.trips), b.alerts)
		}
	}
}
