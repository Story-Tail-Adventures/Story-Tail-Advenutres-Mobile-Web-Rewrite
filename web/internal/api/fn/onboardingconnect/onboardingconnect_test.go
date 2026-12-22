package onboardingconnect

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/apitest"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/js"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/problem"
)

func TestMethodIsCheckedFirst(t *testing.T) {
	_, err := Func(nil, httptest.NewRequest("GET", "/functions/v1/onboarding-connect", nil))
	if p, ok := problem.As(err); !ok || p.Status != 400 || p.Detail != "Use POST." {
		t.Fatalf("err = %v", err)
	}
}

// The sentences the phone shows, and the one 403.
func TestRefusals(t *testing.T) {
	cases := []struct {
		o      outcome
		status int
		detail string
	}{
		{outcomeExpired, 400, "That code has expired. Message Gyasi and he'll send you a fresh one."},
		{outcomeUsed, 400, "That code has already been used. If that wasn't you, message Gyasi and he'll sort it out."},
		{outcomeRevoked, 400, "That code is no longer active. Message Gyasi and he'll send you a fresh one."},
		{outcomeAlreadyConnected, 400, "You're already linked up with Gyasi, so this code isn't needed. If something's missing, message him and he'll sort it out."},
		{outcomeClaimedByAnother, 400, "That code can't be used on this account. Message Gyasi and he'll sort it out."},
		{outcomeRateLimited, 403, "That's a few tries in a row. Give it fifteen minutes, or message Gyasi and he'll link it for you."},
		{outcomeUnknown, 400, "That code didn't match anything. Check the invitation email \U00002014 codes look like STA-7HX2J9."},
	}
	for _, c := range cases {
		p, ok := problem.As(refusal(c.o))
		if !ok || p.Status != c.status || p.Detail != c.detail {
			t.Errorf("%s: %+v", c.o, p)
		}
	}
}

func TestClassify(t *testing.T) {
	now := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	s := func(v string) *string { return &v }
	live := inviteRow{ID: "i", ClientID: "target", ExpiresAt: "2026-12-06T12:00:00.123456+00:00"}
	cases := []struct {
		name  string
		found bool
		inv   inviteRow
		want  outcome
	}{
		{"no row", false, live, outcomeUnknown},
		{"revoked beats used and expired", true, inviteRow{ClientID: "target", ExpiresAt: "2020-01-01T00:00:00+00:00", RevokedAt: s("x"), AcceptedAt: s("y")}, outcomeRevoked},
		{"used beats expired", true, inviteRow{ClientID: "target", ExpiresAt: "2020-01-01T00:00:00+00:00", AcceptedAt: s("y")}, outcomeUsed},
		{"expired", true, inviteRow{ClientID: "target", ExpiresAt: "2026-11-06T11:59:59.999+00:00"}, outcomeExpired},
		{"expiring this millisecond is expired", true, inviteRow{ClientID: "target", ExpiresAt: "2026-11-06T12:00:00.000999+00:00"}, outcomeExpired},
		{"a millisecond left", true, inviteRow{ClientID: "target", ExpiresAt: "2026-11-06T12:00:00.001+00:00"}, ""},
		{"expired beats already connected", true, inviteRow{ClientID: "mine", ExpiresAt: "2020-01-01T00:00:00+00:00"}, outcomeExpired},
		{"already connected", true, inviteRow{ClientID: "mine", ExpiresAt: live.ExpiresAt}, outcomeAlreadyConnected},
		{"unreadable expiry is not expired (NaN)", true, inviteRow{ClientID: "target", ExpiresAt: "soon"}, ""},
		{"good so far", true, live, ""},
	}
	for _, c := range cases {
		if got := classify(c.found, c.inv, now, "mine"); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func val(t *testing.T, s string) js.Value {
	t.Helper()
	v, err := js.Parse([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestMergePatch(t *testing.T) {
	from := val(t, `{"id":"f","preferred_destinations":["Aruba"],"travel_styles":[],"dietary_restrictions":["none"],
		"dietary_notes":"","accessibility_needs":["mobility"],"accessibility_notes":null,"loyalty_programs":[{"program":"IHG","number":null,"tier":null}],
		"budget_band":"mid","favorite_past_trips":"Kyoto"}`)
	to := val(t, `{"id":"t","preferred_destinations":["Rome"],"travel_styles":["cruise"],"dietary_restrictions":[],
		"dietary_notes":null,"accessibility_needs":["quiet_room"],"accessibility_notes":"ramp","loyalty_programs":[],
		"budget_band":null,"favorite_past_trips":null}`)
	p := mergePatch(from, to)
	b, _ := js.Marshal(p)
	want := `{"dietary_restrictions":["none"],"dietary_notes":"","loyalty_programs":[{"program":"IHG","number":null,"tier":null}],"budget_band":"mid","favorite_past_trips":"Kyoto"}`
	if string(b) != want {
		t.Errorf("\n got %s\nwant %s", b, want)
	}
	if got := strings.Join(sortedKeys(p), ","); got != "budget_band,dietary_notes,dietary_restrictions,favorite_past_trips,loyalty_programs" {
		t.Errorf("fields %s", got)
	}
	if len(mergePatch(to, to)) != 0 {
		t.Error("a row merged into itself changes nothing")
	}
}

func TestRescuePatch(t *testing.T) {
	from := val(t, `{"phone":"+13055550184","date_of_birth":null,"emergency_contact":{"name":"A","phone":"+1","relationship":null},"mailing_address_id":"a1","preferred_name":"Mo"}`)
	to := val(t, `{"phone":null,"date_of_birth":"1990-01-01","emergency_contact":null,"mailing_address_id":"a2","preferred_name":null}`)
	b, _ := js.Marshal(rescuePatch(from, to))
	if string(b) != `{"phone":"+13055550184","emergency_contact":{"name":"A","phone":"+1","relationship":null},"preferred_name":"Mo"}` {
		t.Errorf("%s", b)
	}
	if got := strings.Join(sortedKeys(rescuePatch(from, val(t, `{"phone":null,"date_of_birth":null,"emergency_contact":null,"mailing_address_id":null,"preferred_name":null}`))), ","); got != "emergency_contact,mailing_address_id,phone,preferred_name" {
		t.Errorf("fields %s", got)
	}
}

// Concurrent attempts by one account run one at a time; another account is not held up.
func TestAttemptsAreSerialisedPerAccount(t *testing.T) {
	unlock := lockAttempts("pu-a")
	done := make(chan string, 2)
	go func() { u := lockAttempts("pu-a"); done <- "a"; u() }()
	go func() { u := lockAttempts("pu-b"); done <- "b"; u() }()
	if first := <-done; first != "b" {
		t.Fatalf("pu-a's second attempt ran while the first held the lock")
	}
	unlock()
	if second := <-done; second != "a" {
		t.Fatalf("pu-a's second attempt never ran")
	}
}

const (
	targetClient = "0195a2c0-0000-7000-8000-0000000000dd"
	inviteID     = "0195a2c0-0000-7000-8000-0000000000ee"
)

// world is the database one redemption meets: a good code for targetClient, nobody holding it
// when asked. The two fields are how a test makes it go wrong.
type world struct {
	claim  func(http.ResponseWriter) // answers the first move of the account
	accept string                    // the rows the invite update changed
	fail   string                    // "METHOD table" that answers 500
}

const duplicateHolder = `{"code":"23505","message":"duplicate key value violates unique constraint \"platform_user_client\""}`

func redeemIn(t *testing.T, wd world) ([]string, []apitest.Call, error) {
	t.Helper()
	claimed := false
	d, calls := apitest.SignedInClient(t, time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC), func(w http.ResponseWriter, c apitest.Call) {
		if wd.fail == c.Method+" "+c.Table {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		reply := `[]`
		switch {
		case c.Method == "HEAD":
			w.Header().Set("Content-Range", "*/0")
			return
		case c.Table == "rpc/client_invite_code_hash":
			reply = `"hash"`
		case c.Is("GET", "client_invite"):
			reply = `[{"id":"` + inviteID + `","client_id":"` + targetClient + `","expires_at":"2026-12-01T00:00:00Z","accepted_at":null,"revoked_at":null}]`
		case c.Is("PATCH", "client_invite"):
			reply = wd.accept
		case c.Is("PATCH", "platform_user") && !claimed:
			claimed = true
			if wd.claim != nil {
				wd.claim(w)
				return
			}
			reply = `[{"id":"` + apitest.UserID + `"}]`
		case c.Is("PATCH", "platform_user"):
			reply = `[{"id":"` + apitest.UserID + `"}]`
		case c.Is("GET", "client"):
			reply = `[{"first_name":"Maya","last_name":"Carter","phone":null,"date_of_birth":null,"emergency_contact":null,"mailing_address_id":null,"preferred_name":null}]`
		case c.Is("PATCH", "companion"):
			reply = `[{"id":"c1"}]`
		}
		_, _ = io.WriteString(w, reply)
	})
	_, err := apitest.Post(Func, d, `{"code":"STA-7HX2J9"}`)
	var wrote []string
	for _, c := range *calls {
		if c.Method != "GET" && c.Method != "HEAD" && !strings.HasPrefix(c.Table, "rpc/") {
			wrote = append(wrote, c.Method+" "+c.Table)
		}
	}
	return wrote, *calls, err
}

func auditBody(calls []apitest.Call) string {
	out := ""
	for _, c := range calls {
		if c.Is("POST", "audit_event") {
			out += c.Body
		}
	}
	return out
}

// The claim comes first, so whoever loses it has had nothing of theirs moved.
func TestConnectRaceLeavesLosersRowsAlone(t *testing.T) {
	wrote, calls, err := redeemIn(t, world{claim: func(w http.ResponseWriter) {
		w.WriteHeader(http.StatusConflict)
		_, _ = io.WriteString(w, duplicateHolder)
	}})
	want, _ := problem.As(refusal(outcomeClaimedByAnother))
	if p, ok := problem.As(err); !ok || p.Detail != want.Detail {
		t.Errorf("got %v", err)
	}
	if !slices.Equal(wrote, []string{"PATCH platform_user", "POST audit_event"}) {
		t.Errorf("wrote %v", wrote)
	}
	if got := auditBody(calls); !strings.Contains(got, `"claimed_by_another"`) {
		t.Errorf("the attempt was not recorded: %s", got)
	}

	// The account itself was moved from another tab: nothing to claim.
	wrote, _, err = redeemIn(t, world{claim: func(w http.ResponseWriter) { _, _ = io.WriteString(w, `[]`) }})
	want, _ = problem.As(refusal(outcomeAlreadyConnected))
	if p, ok := problem.As(err); !ok || p.Detail != want.Detail {
		t.Errorf("got %v", err)
	}
	if !slices.Equal(wrote, []string{"PATCH platform_user", "POST audit_event"}) {
		t.Errorf("wrote %v", wrote)
	}

	// The code was used by somebody else in the meantime: the account goes back.
	wrote, calls, err = redeemIn(t, world{accept: `[]`})
	want, _ = problem.As(refusal(outcomeUsed))
	if p, ok := problem.As(err); !ok || p.Detail != want.Detail {
		t.Errorf("got %v", err)
	}
	if !slices.Equal(wrote, []string{"PATCH platform_user", "PATCH client_invite", "PATCH platform_user", "POST audit_event"}) {
		t.Errorf("wrote %v", wrote)
	}
	if !movedBack(calls) {
		t.Error("the account was not moved back")
	}
}

// movedBack reports whether the last account update points at the client it started on, and only
// if it still points at the target.
func movedBack(calls []apitest.Call) bool {
	var last apitest.Call
	for _, c := range calls {
		if c.Is("PATCH", "platform_user") {
			last = c
		}
	}
	return strings.Contains(last.Body, `"client_id":"`+apitest.ClientID+`"`) && last.Query.Get("client_id") == "eq."+targetClient
}

func TestConnectMovesEverythingAfterTheClaim(t *testing.T) {
	wrote, calls, err := redeemIn(t, world{accept: `[{"id":"` + inviteID + `"}]`})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(wrote, []string{"PATCH platform_user", "PATCH client_invite", "PATCH companion", "PATCH travel_document",
		"PATCH platform_user", "DELETE client", "POST audit_event", "POST audit_event"}) {
		t.Errorf("wrote %v", wrote)
	}
	if got := auditBody(calls); !strings.Contains(got, `"client_invite.redeemed"`) || !strings.Contains(got, `"client.disposed"`) {
		t.Errorf("audits %s", got)
	}
}

// A failure while moving the rows gives the claim back, so the same code works on a retry.
func TestConnectGivesTheClaimBackWhenMovingFails(t *testing.T) {
	wrote, calls, err := redeemIn(t, world{accept: `[{"id":"` + inviteID + `"}]`, fail: "PATCH travel_document"})
	if _, ok := problem.As(err); err == nil || ok {
		t.Errorf("got %v, want a plain error", err)
	}
	if !slices.Equal(wrote, []string{"PATCH platform_user", "PATCH client_invite", "PATCH companion", "PATCH travel_document",
		"PATCH platform_user", "PATCH client_invite"}) {
		t.Errorf("wrote %v", wrote)
	}
	if !movedBack(calls) {
		t.Error("the account was not moved back")
	}
	if last := calls[len(calls)-1]; !strings.Contains(last.Body, `"accepted_at":null`) || !strings.Contains(last.Body, `"accepted_account_id":null`) {
		t.Errorf("the invite was not reopened: %s", last.Body)
	}
}
