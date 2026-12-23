package onboardingconnect

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/apitest"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/edge"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/problem"
)

const otherAccount = "0195a2c0-0000-7000-8000-0000000000ab"

type auditRow struct {
	Event    string `json:"event_type"`
	Actor    string `json:"actor_user_id"`
	Target   string `json:"target_id"`
	Metadata struct {
		Invite string `json:"invite_id"`
		From   string `json:"from_client_id"`
		State  string `json:"state"`
	} `json:"metadata"`
}

// ledger is a pretend database that remembers where the account points, who used the invite,
// where the traveler's rows are and every audit row. It can fail any write.
type ledger struct {
	t          *testing.T
	mu         sync.Mutex
	accountOn  string
	acceptedBy string
	rowsOn     map[string]string // table to client id: one companion, one document
	throwaway  bool              // the sign-up's client row still exists
	pinned     bool              // something points at it, so a delete is refused
	fromHeldBy string            // another account that holds the throwaway by now
	audits     []auditRow

	writes int
	fail   func(nth int, c apitest.Call) (fails, applied bool) // applied: it landed, the answer was lost
}

func newLedger(t *testing.T) *ledger {
	return &ledger{t: t, accountOn: apitest.ClientID, throwaway: true,
		rowsOn: map[string]string{"companion": apitest.ClientID, "travel_document": apitest.ClientID}}
}

func eqOf(c apitest.Call, column string) string {
	return strings.TrimPrefix(c.Query.Get(column), "eq.")
}

func (l *ledger) answer(w http.ResponseWriter, c apitest.Call) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if c.Method != "GET" && c.Method != "HEAD" && !strings.HasPrefix(c.Table, "rpc/") {
		l.writes++
		if l.fail != nil {
			if fails, applied := l.fail(l.writes, c); fails {
				if applied {
					_, _ = l.apply(c)
				}
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		}
	}
	if c.Method == "HEAD" {
		w.Header().Set("Content-Range", "*/0")
		return
	}
	status, reply := l.apply(c)
	if status == 0 {
		apitest.Unexpected(l.t, w, c)
		return
	}
	w.WriteHeader(status)
	_, _ = io.WriteString(w, reply)
}

func (l *ledger) apply(c apitest.Call) (int, string) {
	var body map[string]any
	if strings.HasPrefix(c.Body, "{") {
		_ = json.Unmarshal([]byte(c.Body), &body)
	}
	to, _ := body["client_id"].(string)
	one := func(yes bool, row string) (int, string) {
		if yes {
			return 200, "[" + row + "]"
		}
		return 200, "[]"
	}
	switch {
	case c.Table == "rpc/client_invite_code_hash":
		return 200, `"hash"`
	case c.Is("GET", "client_invite"):
		by, at := "null", "null"
		if l.acceptedBy != "" {
			by, at = `"`+l.acceptedBy+`"`, `"2026-11-06T12:00:00Z"`
		}
		return one(true, `{"id":"`+inviteID+`","client_id":"`+targetClient+`","expires_at":"2026-12-01T00:00:00Z","accepted_at":`+at+`,"accepted_account_id":`+by+`,"revoked_at":null}`)
	case c.Is("GET", "platform_user"):
		held := eqOf(c, "client_id")
		return one(held == l.accountOn || (held == apitest.ClientID && l.fromHeldBy != ""), `{"id":"x"}`)
	case c.Is("GET", "audit_event"):
		for _, a := range slices.Backward(l.audits) {
			if a.Event == eqOf(c, "event_type") && (!c.Query.Has("target_id") || a.Target == eqOf(c, "target_id")) &&
				(!c.Query.Has("actor_user_id") || a.Actor == eqOf(c, "actor_user_id")) &&
				(!c.Query.Has("metadata->>invite_id") || a.Metadata.Invite == eqOf(c, "metadata->>invite_id")) {
				m, _ := json.Marshal(a.Metadata)
				return one(true, `{"id":"a","metadata":`+string(m)+`}`)
			}
		}
		return 200, "[]"
	case c.Is("GET", "travel_preference"):
		return 200, "[]"
	case c.Is("GET", "client"):
		if eqOf(c, "id") == apitest.ClientID && !l.throwaway {
			return 200, "[]"
		}
		return one(true, `{"id":"c","first_name":"Maya","last_name":"Carter","phone":null,"date_of_birth":null,"emergency_contact":null,"mailing_address_id":null,"preferred_name":null}`)
	case c.Is("PATCH", "platform_user") && to != "":
		if l.accountOn != eqOf(c, "client_id") {
			return 200, "[]"
		}
		l.accountOn = to
		return one(true, `{"id":"`+apitest.UserID+`"}`)
	case c.Is("PATCH", "platform_user"): // the name
		return one(true, `{"id":"`+apitest.UserID+`"}`)
	case c.Is("PATCH", "client_invite"):
		if by, accepting := body["accepted_account_id"].(string); accepting {
			if l.acceptedBy != "" {
				return 200, "[]"
			}
			l.acceptedBy = by
		} else if l.acceptedBy == eqOf(c, "accepted_account_id") {
			l.acceptedBy = ""
		}
		return one(true, `{"id":"`+inviteID+`"}`)
	case c.Is("PATCH", "companion"), c.Is("PATCH", "travel_document"):
		if l.rowsOn[c.Table] != eqOf(c, "client_id") {
			return 200, "[]"
		}
		l.rowsOn[c.Table] = to
		return one(true, `{"id":"r"}`)
	case c.Is("DELETE", "client"):
		if eqOf(c, "id") != apitest.ClientID {
			l.t.Errorf("deleted client %s", eqOf(c, "id"))
		}
		if l.pinned {
			return 409, `{"code":"23503","message":"violates foreign key constraint"}`
		}
		l.throwaway = false
		return 204, ""
	case c.Is("PATCH", "client"):
		return 204, "" // archived instead of deleted
	case c.Is("POST", "audit_event"):
		var a auditRow
		_ = json.Unmarshal([]byte(c.Body), &a)
		l.audits = append(l.audits, a)
		return 201, ""
	}
	return 0, ""
}

func (l *ledger) count(event string) int {
	n := 0
	for _, a := range l.audits {
		if a.Event == event {
			n++
		}
	}
	return n
}

// deps answers the sign-in read with wherever the account points now.
func (l *ledger) deps() *edge.Deps {
	d, _ := apitest.SignedInAs(l.t, time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC), func() string {
		l.mu.Lock()
		defer l.mu.Unlock()
		return l.accountOn
	}, l.answer)
	return d
}

func redeemCode(d *edge.Deps) string {
	_, err := apitest.Post(Func, d, `{"code":"STA-7HX2J9"}`)
	if err == nil {
		return "redeemed"
	}
	if p, ok := problem.As(err); ok {
		return p.Detail
	}
	return "500"
}

func (l *ledger) wantFinished(t *testing.T, name string) {
	t.Helper()
	if l.accountOn != targetClient || l.acceptedBy != apitest.UserID ||
		l.rowsOn["companion"] != targetClient || l.rowsOn["travel_document"] != targetClient {
		t.Errorf("%s: account on %s, invite used by %q, rows on %v", name, l.accountOn, l.acceptedBy, l.rowsOn)
	}
	if n := l.count("client_invite.redeemed"); n != 1 {
		t.Errorf("%s: %d redeemed rows, want 1", name, n)
	}
	if n := l.count("client.disposed"); n == 0 || (!l.pinned && l.throwaway) {
		t.Errorf("%s: %d disposed rows, throwaway still there %v", name, n, l.throwaway)
	}
}

// Whatever write goes wrong, and however, the traveler's next try ends in a finished redemption
// with everything moved and on the record.
func TestConnectEveryFailureCanBeRetried(t *testing.T) {
	clean := newLedger(t)
	if got := redeemCode(clean.deps()); got != "redeemed" {
		t.Fatalf("with nothing failing: %s", got)
	}
	clean.wantFinished(t, "clean")

	for _, pinned := range []bool{false, true} {
		for _, how := range []string{"this write is refused", "the answer to this write is lost", "the database goes away here"} {
			for step := 1; step <= clean.writes+1; step++ {
				name := fmt.Sprintf("write %d, %s, pinned %v", step, how, pinned)
				l := newLedger(t)
				l.pinned = pinned
				failed := ""
				l.fail = func(nth int, c apitest.Call) (bool, bool) {
					if nth == step {
						failed = c.Method + " " + c.Table
					}
					return nth == step || (nth > step && how == "the database goes away here"), how == "the answer to this write is lost"
				}
				d := l.deps()
				first := redeemCode(d)
				if failed == "" {
					continue // fewer writes than that
				}
				name += " (" + failed + ")"
				if first != "500" {
					t.Errorf("%s: answered %q", name, first)
				}
				if (l.accountOn == targetClient || l.acceptedBy != "") && l.count("client_invite.redeem_started") == 0 {
					t.Errorf("%s: an unfinished redemption with nothing on the record", name)
				}
				finished := l.count("client_invite.redeemed") == 1 // it all landed, only the last answer was lost
				l.fail = nil
				if again := redeemCode(d); again != "redeemed" && !finished {
					t.Errorf("%s: the retry answered %q", name, again)
				}
				l.wantFinished(t, name)
			}
		}
	}
}

// When undoing a failed redemption fails too, the audit trail says where things were left.
func TestConnectRecordsWhereItWasLeft(t *testing.T) {
	for state, undo := range map[string]func(apitest.Call) bool{
		"account_not_returned": func(c apitest.Call) bool {
			return c.Is("PATCH", "platform_user") && eqOf(c, "client_id") == targetClient
		},
		"invite_not_reopened": func(c apitest.Call) bool {
			return c.Is("PATCH", "client_invite") && strings.Contains(c.Body, `"accepted_at":null`)
		},
		"given_back":     func(apitest.Call) bool { return false },
		"cleanup_failed": nil,
	} {
		l := newLedger(t)
		l.fail = func(_ int, c apitest.Call) (bool, bool) {
			if undo == nil {
				return c.Is("DELETE", "client"), false
			}
			return c.Is("PATCH", "travel_document") || undo(c), false
		}
		redeemCode(l.deps())
		var got []string
		for _, a := range l.audits {
			if a.Event == "client_invite.redeem_unfinished" {
				if a.Target != inviteID || a.Actor != apitest.UserID || a.Metadata.From != apitest.ClientID {
					t.Errorf("%s: %+v", state, a)
				}
				got = append(got, a.Metadata.State)
			}
		}
		if !slices.Equal(got, []string{state}) {
			t.Errorf("%s: recorded %v", state, got)
		}
	}
}

// Only the account that started can finish: its code stays used for everybody else, and a code
// that was redeemed long ago is still used.
func TestConnectOnlyResumesItsOwnUnfinishedRedemption(t *testing.T) {
	used, _ := problem.As(refusal(outcomeUsed))
	started := auditRow{Event: "client_invite.redeem_started", Target: inviteID}
	for name, set := range map[string]func(*ledger){
		"used by another account, which never finished": func(l *ledger) {
			l.acceptedBy, started.Actor = otherAccount, otherAccount
			l.audits = []auditRow{started}
		},
		"used by this account before any of this was recorded": func(l *ledger) { l.acceptedBy = apitest.UserID },
	} {
		l := newLedger(t)
		set(l)
		if got := redeemCode(l.deps()); got != used.Detail {
			t.Errorf("%s: %q", name, got)
		}
		if l.accountOn != apitest.ClientID || l.rowsOn["companion"] != apitest.ClientID {
			t.Errorf("%s: something moved", name)
		}
	}
}

// The throwaway was handed to somebody else before the retry: nothing of theirs moves, and it is
// not deleted.
func TestConnectRetryLeavesAThrowawaySomebodyElseHolds(t *testing.T) {
	l := newLedger(t)
	l.fail = func(nth int, _ apitest.Call) (bool, bool) { return nth >= 4, false }
	d := l.deps()
	redeemCode(d)
	l.fail, l.fromHeldBy = nil, otherAccount
	if got := redeemCode(d); got != "redeemed" {
		t.Errorf("got %q", got)
	}
	if l.rowsOn["companion"] != apitest.ClientID || !l.throwaway || l.count("client.disposed") != 0 {
		t.Errorf("rows on %v, throwaway there %v", l.rowsOn, l.throwaway)
	}
}

func TestConnectManyClicksAtOnceRedeemOnce(t *testing.T) {
	l := newLedger(t)
	d := l.deps()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); redeemCode(d) }()
	}
	wg.Wait()
	l.wantFinished(t, "twenty clicks")
}
