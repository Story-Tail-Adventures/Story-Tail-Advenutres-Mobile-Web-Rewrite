package client_test

import (
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// What a traveler page asks for, and in what order. A page waits for who the visitor is, then
// for whose trip or thread this is, and only then for everything on it, all at once.

// readName is a call's name in these tests: the table, or the function for an RPC. The one
// conversation a thread page opens is told apart from the inbox list.
func readName(r *http.Request) string {
	name := strings.TrimPrefix(r.URL.Path, "/rest/v1/")
	if name == "conversation" && strings.HasPrefix(r.URL.Query().Get("id"), "eq.") {
		return "conversation(one)"
	}
	return name
}

// stages holds a page to its order. Every read in a stage waits until the whole stage has been
// asked for, so a page that asks for them one after another gets stuck and is reported. gate is
// the read of the stage before that has to be ANSWERED first.
type stage struct {
	gate  string
	reads []string
}

type watcher struct {
	t        *testing.T
	mu       sync.Mutex
	asked    map[string]int
	answered map[string]bool
	stageOf  map[string]int
	stages   []stage
	missing  []int
	full     []chan struct{}
}

func watch(t *testing.T, f *fake, stages ...stage) *watcher {
	w := &watcher{t: t, asked: map[string]int{}, answered: map[string]bool{}, stageOf: map[string]int{}, stages: stages}
	for i, s := range stages {
		for _, name := range s.reads {
			w.stageOf[name] = i
		}
		w.missing = append(w.missing, len(s.reads))
		w.full = append(w.full, make(chan struct{}))
	}
	f.mu.Lock()
	f.around = w.around
	f.mu.Unlock()
	return w
}

func (w *watcher) around(r *http.Request, answer func()) {
	name := readName(r)
	w.mu.Lock()
	w.asked[name]++
	first := w.asked[name] == 1
	i, staged := w.stageOf[name]
	if staged {
		if gate := w.stages[i].gate; !w.answered[gate] {
			w.t.Errorf("%s was asked for before %s was answered", name, gate)
		}
		if first {
			if w.missing[i]--; w.missing[i] == 0 {
				close(w.full[i])
			}
		}
	}
	w.mu.Unlock()
	if staged {
		select {
		case <-w.full[i]:
		case <-time.After(3 * time.Second):
			w.t.Errorf("%s waited alone: the reads of its stage %v did not go together", name, w.stages[i].reads)
		}
	}
	answer()
	w.mu.Lock()
	w.answered[name] = true
	w.mu.Unlock()
}

func (w *watcher) count(name string) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.asked[name]
}

// seedReads is a trip with everything a page can show, and two threads.
func seedReads(hn *harness) {
	hn.f.rows("trip", trip("t1", "Aruba in April", "booked", "2029-04-03", "2029-04-07", 482000))
	hn.f.rows("itinerary", map[string]any{"id": "i1", "trip_id": "t1", "published_at": "2026-11-01T00:00:00Z"})
	hn.f.rows("itinerary_day", map[string]any{"id": "d1", "day_number": 1, "date": "2029-04-03", "label": "Arrival"},
		map[string]any{"id": "d2", "day_number": 2, "date": "2029-04-04", "label": "Beach day"})
	hn.f.rows("itinerary_activity", map[string]any{"id": "a1", "itinerary_day_id": "d1", "block": "afternoon", "title": "Check in"})
	hn.f.rows("trip_component", map[string]any{"id": "c1", "kind": "hotel"})
	hn.f.rows("client", map[string]any{"first_name": "Jordan", "last_name": "Hayes",
		"emergency_contact": map[string]any{"name": "Sam Hayes", "phone": "+13055550199"}})
	seedInbox(hn)
	hn.f.rows("message", map[string]any{"id": "m1", "conversation_id": "cv1", "sender_role": "agent",
		"body": "Locked.", "created_at": "2026-11-25T16:14:00Z"})
}

func TestAPageAsksForItsReadsTogether(t *testing.T) {
	who := "platform_user"
	for _, c := range []struct {
		page   string
		stages []stage
	}{
		{"/dashboard", []stage{
			{who, []string{"trip", "conversation", "client"}},
			{"trip", []string{"payment_milestone", "itinerary"}},
		}},
		{"/trips/t1", []stage{
			{who, []string{"trip", "client"}},
			{"trip", []string{"itinerary", "itinerary_day", "payment_milestone", "trip_component", "document", "conversation"}},
		}},
		{"/trips/t1/itinerary", []stage{
			{who, []string{"trip", "client"}},
			{"trip", []string{"itinerary", "itinerary_day", "itinerary_activity", "trip_component"}},
		}},
		{"/trips/t1/itinerary/1", []stage{
			{who, []string{"trip", "client"}},
			{"trip", []string{"itinerary", "itinerary_day", "itinerary_activity", "trip_component"}},
		}},
		{"/messages/cv1", []stage{
			{who, []string{"conversation", "conversation(one)", "client"}},
			{"conversation(one)", []string{"message", "message_attachment", "rpc/client_advisor_card"}},
		}},
		{"/trips/t1/messages", []stage{
			{who, []string{"trip", "client"}},
			{"trip", []string{"conversation", "rpc/client_advisor_card"}},
			{"conversation", []string{"message", "message_attachment"}},
		}},
		{"/trips/t1/update", []stage{
			{who, []string{"trip", "client"}},
			{"trip", []string{"payment_milestone", "proposal", "itinerary"}},
		}},
		{"/trips/t1/documents", []stage{{who, []string{"trip", "document", "client"}}}},
		{"/documents", []stage{{who, []string{"trip", "document", "client"}}}},
	} {
		t.Run(c.page, func(t *testing.T) {
			hn := newHarness(t)
			seedReads(hn)
			visitor := hn.signedIn()
			w := watch(t, hn.f, c.stages...)
			if rec := visitor.get(c.page); rec.Code != http.StatusOK {
				t.Fatalf("status %d", rec.Code)
			}
			// The traveler's own two rows are read once each, whatever the page shows.
			for _, own := range []string{who, "client"} {
				if n := w.count(own); n != 1 {
					t.Errorf("%s was read %d times, want 1", own, n)
				}
			}
			for _, s := range c.stages {
				for _, name := range s.reads {
					if n := w.count(name); n != 1 {
						t.Errorf("%s was read %d times, want 1", name, n)
					}
				}
			}
		})
	}
}

// Nothing that hangs off a trip or a thread is asked for until the visitor's right to it is
// known, and nothing on the traveler's side at all for somebody who does not belong there.
func TestNothingIsReadForAVisitorItIsNotFor(t *testing.T) {
	for _, c := range []struct {
		name, page string
		set        func(*harness)
		status     int
		to         string
		mayRead    []string
	}{
		{"not their trip", "/trips/someone-elses", func(*harness) {}, 404, "", []string{"trip", "client"}},
		{"not their itinerary", "/trips/someone-elses/itinerary", func(*harness) {}, 200, "", []string{"trip", "client"}},
		{"not their trip's thread", "/trips/someone-elses/messages", func(*harness) {}, 404, "", []string{"trip", "client"}},
		{"not their thread", "/messages/someone-elses", func(*harness) {}, 404, "", []string{"conversation", "conversation(one)", "client"}},
		{"an advisor", "/trips/t1", func(hn *harness) { hn.f.role = "agent" }, 303, "/agent", nil},
		{"an admin", "/trips/t1", func(hn *harness) { hn.f.role = "admin" }, 403, "", nil},
		{"an unfinished wizard", "/trips/t1", func(hn *harness) { hn.f.step = "profile" }, 303, "/onboarding/profile", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			hn := newHarness(t)
			seedReads(hn)
			visitor := hn.signedIn()
			c.set(hn)
			w := watch(t, hn.f)
			rec := visitor.get(c.page)
			if rec.Code != c.status || rec.Header().Get("Location") != c.to {
				t.Errorf("= %d %q, want %d %q", rec.Code, rec.Header().Get("Location"), c.status, c.to)
			}
			allowed := map[string]bool{"/auth/v1/user": true, "platform_user": true}
			for _, name := range c.mayRead {
				allowed[name] = true
			}
			w.mu.Lock()
			defer w.mu.Unlock()
			for name := range w.asked {
				if !allowed[name] {
					t.Errorf("%s was read", name)
				}
			}
		})
	}
}

// One failed read among several does what it did when they ran in a line: a read the page
// cannot do without takes the page, and any other is only missing from it.
func TestOneFailedReadAmongSeveral(t *testing.T) {
	const down = http.StatusServiceUnavailable
	for _, c := range []struct {
		page, failing string
		status        int
		says          string
	}{
		{"/dashboard", "trip", down, ""},
		{"/dashboard", "conversation", 200, "Aruba in April"},
		{"/dashboard", "itinerary", 200, "Aruba in April"},
		{"/dashboard", "client", 200, "Hello, there."},
		{"/trips/t1", "trip", down, ""},
		{"/trips/t1", "itinerary", 200, "Aruba in April"},
		{"/trips/t1", "itinerary_day", 200, "Aruba in April"},
		{"/trips/t1", "conversation", 200, "Aruba in April"},
		{"/trips/t1", "platform_user", 200, "Aruba in April"},
		{"/trips/t1/itinerary", "itinerary", down, ""},
		{"/trips/t1/itinerary", "itinerary_day", down, ""},
		{"/trips/t1/itinerary", "itinerary_activity", 200, "Arrival"},
		{"/trips/t1/itinerary", "trip_component", 200, "Arrival"},
		{"/trips/t1/itinerary", "client", 200, "Arrival"},
		{"/trips/t1/itinerary/1", "client", 200, "Arrival"},
		{"/messages/cv1", "conversation", down, ""},
		{"/messages/cv1", "message", down, ""},
		{"/messages/cv1", "message_attachment", 200, "Locked."},
		{"/messages/cv1", "platform_user", 200, "Locked."},
		{"/trips/t1/messages", "message", down, ""},
		{"/trips/t1/update", "proposal", 404, ""},
		{"/documents", "document", down, ""},
		{"/documents", "trip", 200, ""},
	} {
		t.Run(c.page+" without "+c.failing, func(t *testing.T) {
			hn := newHarness(t)
			seedReads(hn)
			if c.page == "/dashboard" && c.failing == "client" {
				hn.f.rows("trip")
			}
			visitor := hn.signedIn()
			hn.f.failTable(c.failing)
			rec := visitor.get(c.page)
			if rec.Code != c.status {
				t.Errorf("status %d, want %d", rec.Code, c.status)
			}
			has(t, rec, c.says)
			if c.status == down {
				hasNot(t, rec, "Locked.", "Arrival")
			}
		})
	}
}

// An itinerary that is not there is "not published yet" even when its days would not read.
func TestNoItineraryWinsOverItsFailedDays(t *testing.T) {
	hn := newHarness(t)
	seedReads(hn)
	hn.f.rows("itinerary")
	visitor := hn.signedIn()
	hn.f.failTable("itinerary_day")
	if rec := visitor.get("/trips/t1/itinerary"); rec.Code != http.StatusOK {
		t.Errorf("status %d, want 200", rec.Code)
	}
}

// The days, the activities and the attachments are found through what they belong to. The fake
// does not follow an embed, so the filter itself is what is held here: without it the policy
// would return every trip's rows, or every thread's.
func TestAReadThroughAnEmbedNamesItsTripOrThread(t *testing.T) {
	hn := newHarness(t)
	seedReads(hn)
	visitor := hn.signedIn()
	visitor.get("/trips/t1/itinerary")
	visitor.get("/messages/cv1")
	for _, c := range []struct{ table, embed, column, want string }{
		{"itinerary_day", "itinerary!inner(trip_id)", "itinerary.trip_id", "eq.t1"},
		{"itinerary_activity", "itinerary_day!inner(itinerary!inner(trip_id))", "itinerary_day.itinerary.trip_id", "eq.t1"},
		{"message_attachment", "message!inner(conversation_id)", "message.conversation_id", "eq.cv1"},
	} {
		q := hn.f.one(t, "GET /rest/v1/"+c.table).Query
		if got := q.Get(c.column); got != c.want {
			t.Errorf("%s: %s = %q, want %q", c.table, c.column, got, c.want)
		}
		if !strings.Contains(q.Get("select"), c.embed) {
			t.Errorf("%s does not join %s, so its filter would drop no rows: %s", c.table, c.embed, q.Get("select"))
		}
	}
}

// Both itinerary screens show the emergency contact. It is jsonb nobody checks the shape of:
// an odd one is left out, and the name it was read with is kept.
func TestTheEmergencyContactIsOnBothItineraryScreens(t *testing.T) {
	for _, page := range []string{"/trips/t1/itinerary", "/trips/t1/itinerary/1"} {
		t.Run(page, func(t *testing.T) {
			hn := newHarness(t)
			seedReads(hn)
			visitor := hn.signedIn()
			has(t, visitor.get(page), "Emergency contact", "Sam Hayes · +13055550199", ">JH<")
			// The fake answers with every column it holds, so the ones asked for are held here.
			if asked := hn.f.one(t, "GET /rest/v1/client").Query.Get("select"); !strings.Contains(asked, "emergency_contact") {
				t.Errorf("the contact was not asked for: %s", asked)
			}

			hn.f.rows("client", map[string]any{"first_name": "Jordan", "last_name": "Hayes", "emergency_contact": "call Sam"})
			rec := visitor.get(page)
			if rec.Code != http.StatusOK {
				t.Errorf("status %d", rec.Code)
			}
			has(t, rec, ">JH<")
			hasNot(t, rec, "call Sam", "Emergency contact")
		})
	}
}

// A post that ends in a redirect draws no avatar, so it does not read the name.
func TestAPostThatRedirectsReadsNoName(t *testing.T) {
	hn := newHarness(t)
	seedReads(hn)
	visitor := hn.signedIn()
	w := watch(t, hn.f)
	if rec := visitor.post("/trips/t1/messages", map[string][]string{"body": {"Can we add a night?"}}); rec.Code != http.StatusSeeOther {
		t.Fatalf("status %d", rec.Code)
	}
	if n := w.count("client"); n != 0 {
		t.Errorf("client was read %d times, want 0", n)
	}
}
