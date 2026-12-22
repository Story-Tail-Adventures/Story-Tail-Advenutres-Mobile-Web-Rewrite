// Package onboardingconnect ports supabase/functions/onboarding-connect: Screen 2.1.13
// Connect with Agent, redeeming an invitation code (Screen Inventory §2.1.13, Data-Model
// §6.7, client-auth.jsx C2113_ConnectAgent). P1.
//
// THE MOST CONSEQUENTIAL WRITE IN §2.1. It moves account ownership: afterwards the signed-in
// account points at a DIFFERENT client row, and every policy answers about that traveler
// instead. So the code is a bearer token for somebody's itinerary and passport details.
//
// The plaintext code is never stored, logged, echoed or audited. client_invite_code_hash()
// (SECURITY DEFINER, EXECUTE for the service role alone) hashes it, and only the hash is
// compared. client_invite has RLS on with zero policies.
//
// WHY SO MUCH MIGRATION. handle_user_email_confirmed() already adopts a matching unclaimed
// client at confirmation. This screen is for when it could not (a different address, or two
// matches). By then the traveler has filled in steps 2 to 4 against the throwaway client
// their sign-up created, and redeeming must bring that with them.
package onboardingconnect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/edge"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/guard"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/keylock"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/service"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/audit"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/caller"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/js"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/onboarding"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/problem"
)

// outcome is what happened, in the audit trail's vocabulary. Every attempt writes one, success
// or failure (Data-Model §6.7); it is also the only place the rate limit counts from.
type outcome string

const (
	outcomeOK               outcome = "ok"
	outcomeUnknown          outcome = "unknown"
	outcomeExpired          outcome = "expired"
	outcomeRevoked          outcome = "revoked"
	outcomeUsed             outcome = "used"
	outcomeAlreadyConnected outcome = "already_connected"
	outcomeClaimedByAnother outcome = "claimed_by_another"
	outcomeRateLimited      outcome = "rate_limited"
)

// A code is six characters of a 36-symbol alphabet. Ten attempts a quarter-hour makes
// guessing hopeless without inconveniencing somebody retyping a code off an email.
//
// WHAT THIS DOES NOT STOP: the window is per signed-in account, and accounts are cheap. With
// confirmations on and GoTrue's signup throttling that is slow rather than impossible; the
// budget against one invite is ten times however many mailboxes somebody can work through,
// against a space of about two billion. Counting by target too is the fix if codes shrink.
const (
	maxAttempts   = 10
	attemptWindow = 15 * time.Minute
)

// Func is the function.
func Func(d *edge.Deps, r *http.Request) (*edge.Reply, error) {
	if r.Method != http.MethodPost {
		return nil, problem.BadRequest("Use POST.")
	}
	c, err := edge.RequireUser(d, r)
	if err != nil {
		return nil, err
	}
	currentClientID, err := onboarding.RequireClientID(c)
	if err != nil {
		return nil, err
	}
	body, err := edge.ReadObject(r, edge.ExpectedJSONObject)
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	advance := body.Get("advance").IsTrue()

	code, err := onboarding.OptionalText(body, "code")
	if err != nil {
		return nil, err
	}
	// "I don't have a code" is a first-class exit and writes nothing but the cursor.
	if code.Value == nil {
		if advance {
			if err := advanceCursor(ctx, d, c); err != nil {
				return nil, err
			}
		}
		return edge.OK(js.O("ok", true, "redeemed", false))
	}

	// One account's attempts run one at a time in this process, so the count, the check and
	// the attempt row cannot interleave: 60 concurrent wrong guesses were all checked against
	// a limit of 10 before this (review of #185; the Deno version had the same gap).
	// The turn ends with the redemption: the wizard's cursor below does not need it.
	if err := takeTurn(ctx, d, c, currentClientID, *code.Value); err != nil {
		return nil, err
	}
	if advance {
		if err := advanceCursor(ctx, d, c); err != nil {
			return nil, err
		}
	}
	return edge.OK(js.O("ok", true, "redeemed", true))
}

// attempts holds a turn per account that is trying a code right now.
var attempts keylock.Set

// takeTurn redeems the code when this account's turn comes, and records a refusal before the
// turn ends, so a burst of guesses is countable.
func takeTurn(ctx context.Context, d *edge.Deps, c *caller.Context, currentClientID, code string) error {
	unlock, err := attempts.Lock(ctx, c.PlatformUserID)
	if err != nil {
		return fmt.Errorf("redemption gave up waiting: %w", err)
	}
	defer unlock()
	out, err := redeem(ctx, d, c, currentClientID, code)
	if err != nil {
		return err
	}
	if out != outcomeOK {
		if err := recordAttempt(ctx, d.DB, c, out); err != nil {
			return err
		}
		return refusal(out)
	}
	return nil
}

func advanceCursor(ctx context.Context, d *edge.Deps, c *caller.Context) error {
	return guard.AdvanceOnboarding(ctx, d.DB, c.PlatformUserID, onboarding.NextStep("connect"), false, js.ISOString(d.Now()))
}

// refusal says plainly why the code did not work. SPECIFIC, unlike sign-in: an email address
// is guessable from outside knowledge, a code is not, and the rate limit puts brute force past
// the invitation's lifetime. What IS live is a traveler whose invitation sat in an inbox for
// five weeks and needs to know they want a fresh code, not to retype the old one.
func refusal(o outcome) error {
	switch o {
	case outcomeExpired:
		return problem.BadRequest("That code has expired. Message Gyasi and he'll send you a fresh one.")
	case outcomeUsed:
		return problem.BadRequest("That code has already been used. If that wasn't you, message Gyasi and he'll " +
			"sort it out.")
	case outcomeRevoked:
		return problem.BadRequest("That code is no longer active. Message Gyasi and he'll send you a fresh one.")
	case outcomeAlreadyConnected:
		return problem.BadRequest("You're already linked up with Gyasi, so this code isn't needed. If something's " +
			"missing, message him and he'll sort it out.")
	case outcomeClaimedByAnother:
		// Deliberately vaguer: "another account holds that traveler record" is a fact about
		// somebody else's account, and Gyasi is the one to untangle it.
		return problem.BadRequest("That code can't be used on this account. Message Gyasi and he'll sort it out.")
	case outcomeRateLimited:
		return problem.Forbidden("That's a few tries in a row. Give it fifteen minutes, or message Gyasi and he'll " +
			"link it for you.")
	default:
		return problem.BadRequest("That code didn't match anything. Check the invitation email \U00002014 codes look like " +
			"STA-7HX2J9.")
	}
}

// recordAttempt writes one audit row per refused attempt, with the outcome and never the code
// or its hash. The target is the account doing the trying: most failures have no invite to
// name, and naming the row a guess almost hit would be the leak.
func recordAttempt(ctx context.Context, db *service.Client, c *caller.Context, o outcome) error {
	return audit.Write(ctx, db, c, audit.Spec{
		EventType:    "client_invite.redeem_attempted",
		TargetEntity: "client_invite",
		TargetID:     c.PlatformUserID,
		Metadata:     js.O("outcome", string(o)),
	})
}

func tooManyAttempts(ctx context.Context, db *service.Client, c *caller.Context, now time.Time) (bool, error) {
	since := js.ISOString(now.Add(-attemptWindow))
	n, err := db.From("audit_event").Select("id").
		Eq("actor_user_id", c.PlatformUserID).
		Eq("event_type", "client_invite.redeem_attempted").
		// A refusal is not an attempt against a code. Counting them would let each retry
		// after the limit extend the lockout; the row is still written, it just does not
		// feed the counter.
		Neq("metadata->>outcome", "rate_limited").
		Gte("created_at", since).
		Count(ctx)
	// Fail CLOSED: a broken rate limit nobody notices, on the one endpoint where guessing is
	// the attack, is worse than a 500.
	if err != nil {
		return false, fmt.Errorf("attempt count failed: %w", err)
	}
	return n >= maxAttempts, nil
}

type inviteRow struct {
	ID                string  `json:"id"`
	ClientID          string  `json:"client_id"`
	ExpiresAt         string  `json:"expires_at"`
	AcceptedAt        *string `json:"accepted_at"`
	AcceptedAccountID *string `json:"accepted_account_id"`
	RevokedAt         *string `json:"revoked_at"`
}

func set(s *string) bool { return s != nil && *s != "" }

// classify is the part of redeem that needs nothing but the invite row: "" means the code
// is good so far and the holder check comes next.
func classify(found bool, inv inviteRow, now time.Time, currentClientID string) outcome {
	switch {
	case !found:
		return outcomeUnknown
	case set(inv.RevokedAt):
		return outcomeRevoked
	case set(inv.AcceptedAt):
		return outcomeUsed
	}
	// new Date(expires_at).getTime() <= Date.now(); an unreadable date is NaN, never <=.
	if t, ok := js.ParseDate(inv.ExpiresAt); ok && t.UnixMilli() <= now.UnixMilli() {
		return outcomeExpired
	}
	if inv.ClientID == currentClientID {
		return outcomeAlreadyConnected
	}
	return ""
}

func redeem(ctx context.Context, d *edge.Deps, c *caller.Context, currentClientID, code string) (outcome, error) {
	limited, err := tooManyAttempts(ctx, d.DB, c, d.Now())
	if err != nil {
		return "", err
	}
	if limited {
		return outcomeRateLimited, nil
	}

	var codeHash string
	if err := d.DB.RPC(ctx, "client_invite_code_hash", js.O("p_code", code), &codeHash); err != nil {
		return "", fmt.Errorf("code hash failed: %w", err)
	}

	var inv inviteRow
	found, err := d.DB.From("client_invite").Select("id, client_id, expires_at, accepted_at, accepted_account_id, revoked_at").
		Eq("code_hash", codeHash).MaybeSingle(ctx, &inv)
	if err != nil {
		return "", fmt.Errorf("invite read failed: %w", err)
	}
	if found && !set(inv.RevokedAt) {
		m, unfinished, err := findUnfinished(ctx, d.DB, c, inv, currentClientID)
		if err != nil {
			return "", err
		}
		if unfinished {
			return migrate(ctx, d, c, m)
		}
	}
	if o := classify(found, inv, d.Now(), currentClientID); o != "" {
		return o, nil
	}

	// Somebody else's account already holds the target. The partial unique index
	// platform_user_client would refuse the move anyway; this turns that into an answer.
	var holder struct {
		ID string `json:"id"`
	}
	held, err := d.DB.From("platform_user").Select("id").Eq("client_id", inv.ClientID).MaybeSingle(ctx, &holder)
	if err != nil {
		return "", fmt.Errorf("holder read failed: %w", err)
	}
	if held {
		return outcomeClaimedByAnother, nil
	}

	return migrate(ctx, d, c, migration{from: currentClientID, to: inv.ClientID, inviteID: inv.ID})
}

// migration is one redemption: the throwaway client, the invited one, and the invite. The three
// flags say what an earlier try by the same account already got done.
type migration struct {
	from, to, inviteID         string
	resumed, claimed, accepted bool
}

// The audit events a redemption leaves. Started is written before anything changes and redeemed
// last, so a started row with no redeemed row is a redemption that stopped partway: it says who,
// which invite and which throwaway, and it is what a retry picks up from. Unfinished is written on
// top when something failed, if the database still answers, and says where things were left.
const (
	eventStarted    = "client_invite.redeem_started"
	eventUnfinished = "client_invite.redeem_unfinished"
	eventRedeemed   = "client_invite.redeemed"
)

// Where a failed redemption was left, for the unfinished row.
const (
	leftGivenBack   = "given_back"           // the account is on the throwaway and the code works again
	leftOnTarget    = "account_not_returned" // the account is still on the invited record
	leftInviteUsed  = "invite_not_reopened"  // the account went back, the invite still reads as used
	leftCleanupOnly = "cleanup_failed"       // everything moved, the throwaway or a record is left
)

// findUnfinished finds a redemption of this invite that this same account began and that never
// finished. Only two states can be one: the invite was accepted by this account, or the account
// is on the invited record with the invite still open. Everything else costs no extra read.
func findUnfinished(ctx context.Context, db *service.Client, c *caller.Context, inv inviteRow, currentClientID string) (migration, bool, error) {
	m := migration{
		from: currentClientID, to: inv.ClientID, inviteID: inv.ID,
		resumed:  true,
		claimed:  currentClientID == inv.ClientID,
		accepted: set(inv.AcceptedAt) && inv.AcceptedAccountID != nil && *inv.AcceptedAccountID == c.AccountID,
	}
	if !m.accepted && (set(inv.AcceptedAt) || !m.claimed) {
		return m, false, nil
	}

	var started []struct {
		Metadata struct {
			From string `json:"from_client_id"`
		} `json:"metadata"`
	}
	if err := db.From("audit_event").Select("metadata").Eq("target_entity", "client_invite").Eq("target_id", inv.ID).
		Eq("event_type", eventStarted).Eq("actor_user_id", c.PlatformUserID).
		Order("created_at", false).Limit(1).Rows(ctx, &started); err != nil {
		return m, false, fmt.Errorf("started lookup failed: %w", err)
	}
	if len(started) == 0 {
		return m, false, nil
	}
	var redeemed []struct {
		ID string `json:"id"`
	}
	if err := db.From("audit_event").Select("id").Eq("actor_user_id", c.PlatformUserID).
		Eq("event_type", eventRedeemed).Eq("metadata->>invite_id", inv.ID).Limit(1).Rows(ctx, &redeemed); err != nil {
		return m, false, fmt.Errorf("redeemed lookup failed: %w", err)
	}
	if len(redeemed) > 0 {
		return m, false, nil
	}
	if m.claimed {
		m.from = started[0].Metadata.From // the account no longer says which throwaway it came from
	}
	return m, m.from != "" && m.from != m.to, nil
}

// migrate moves the account, and everything the traveler entered, onto the target client.
//
// CLAIM FIRST. Two people can hold a good code for one record at the same moment, and only one
// can have it. So the account pointer moves before anything else: the partial unique index
// platform_user_client lets one of them through, and the other is refused with nothing of
// theirs moved. The invite is accepted next, for the same reason. Then come the children, the
// profile fields, the name and the cleanup.
//
// NOT ATOMIC: these are separate PostgREST round trips, so any of them can be the last. A failure
// while the rows are moving gives the claim back, so the account is on the throwaway again with
// some children moved. If that fails as well, or the process dies, or only the cleanup is left,
// the started row lets the same account enter the same code again and carry on from where it
// stopped (findUnfinished). Every step is safe to run twice. The throwaway is only disposed of at
// the end. Rows moved before a failure that was given back stay on the invited record until the
// retry; moving everything in one SQL transaction is the clean fix, and is open.
func migrate(ctx context.Context, d *edge.Deps, c *caller.Context, m migration) (outcome, error) {
	db := d.DB
	if !m.claimed {
		if err := audit.Write(ctx, db, c, m.event(eventStarted, "")); err != nil {
			return "", err
		}
		if lost, err := claimClient(ctx, d, c, m.from, m.to); err != nil || lost != "" {
			return lost, err
		}
	}

	if !m.accepted {
		// Only if still unaccepted: two tabs, or one impatient double-click, must not both win.
		// Asking for the rows back is load-bearing: PostgREST does not error on an update that
		// matches nothing, and the loser must not go on to write a second redeemed row.
		var accepted []struct {
			ID string `json:"id"`
		}
		if err := db.From("client_invite").Eq("id", m.inviteID).Is("accepted_at", nil).Select("id").
			Update(ctx, js.O("accepted_at", js.ISOString(d.Now()), "accepted_account_id", c.AccountID), &accepted); err != nil {
			giveBack(ctx, d, c, m, true)
			return "", fmt.Errorf("invite accept failed: %w", err)
		}
		if len(accepted) == 0 {
			giveBack(ctx, d, c, m, false)
			return outcomeUsed, nil
		}
	}

	moved, err := moveAndTidy(ctx, d, c, m)
	if err != nil {
		return "", err
	}

	// Ids and counts, never the code, its hash, or a field VALUE. After a resumed redemption the
	// counts are what THIS try moved.
	if err := audit.Write(ctx, db, c, audit.Spec{
		EventType:    eventRedeemed,
		TargetEntity: "client",
		TargetID:     m.to,
		Metadata: js.O(
			"source", "onboarding-connect",
			"invite_id", m.inviteID,
			"from_client_id", m.from,
			"migrated", js.O("travel_preference", moved.preferences, "companion", moved.companions, "travel_document", moved.documents),
			"client_fields", moved.fields,
			"resumed", m.resumed,
		),
	}); err != nil {
		return "", err
	}
	return outcomeOK, nil
}

// event is an audit row about the redemption itself, by id only. The invite is named here, unlike
// in recordAttempt, because this account held its code.
func (m migration) event(eventType, state string) audit.Spec {
	meta := js.O("source", "onboarding-connect", "invite_id", m.inviteID, "from_client_id", m.from, "to_client_id", m.to)
	if state != "" {
		meta = meta.Set("state", state)
	}
	return audit.Spec{EventType: eventType, TargetEntity: "client_invite", TargetID: m.inviteID, Metadata: meta}
}

// moveAndTidy brings the traveler's rows across and removes the throwaway. A resumed redemption
// first asks how far the last one got, and leaves the throwaway alone when somebody else holds it.
func moveAndTidy(ctx context.Context, d *edge.Deps, c *caller.Context, m migration) (moved movedCounts, err error) {
	moved.fields = []string{}
	gone := false
	if m.resumed {
		tidied, err := guard.AuditExists(ctx, d.DB, "client.disposed", "client", m.from)
		if err != nil || tidied {
			return moved, err
		}
		var holder, throwaway struct {
			ID string `json:"id"`
		}
		held, err := d.DB.From("platform_user").Select("id").Eq("client_id", m.from).Neq("id", c.PlatformUserID).MaybeSingle(ctx, &holder)
		if err != nil {
			return moved, fmt.Errorf("throwaway holder read failed: %w", err)
		}
		if held {
			return moved, nil
		}
		there, err := d.DB.From("client").Select("id").Eq("id", m.from).MaybeSingle(ctx, &throwaway)
		if err != nil {
			return moved, fmt.Errorf("throwaway read failed: %w", err)
		}
		gone = !there
	}

	if gone { // deleted last time, before its audit row was written
		return moved, audit.Write(ctx, d.DB, c, disposedSpec(m.from))
	}
	if moved, err = carryOver(ctx, d, c, m.from, m.to); err != nil {
		giveBack(ctx, d, c, m, true)
		return moved, err
	}
	if err := disposeOf(ctx, d, c, m.from); err != nil {
		after, cancel := afterwards(ctx)
		defer cancel()
		recordUnfinished(after, d, c, m, leftCleanupOnly)
		return moved, err
	}
	return moved, nil
}

// claimClient points the account at the target, or says who got there first. "" is a claim won.
func claimClient(ctx context.Context, d *edge.Deps, c *caller.Context, fromClientID, toClientID string) (outcome, error) {
	var claimed []struct {
		ID string `json:"id"`
	}
	err := d.DB.From("platform_user").Eq("id", c.PlatformUserID).Eq("client_id", fromClientID).Select("id").
		Update(ctx, js.O("client_id", toClientID, "updated_at", js.ISOString(d.Now())), &claimed)
	var se *service.Error
	switch {
	case errors.As(err, &se) && se.Code == "23505":
		return outcomeClaimedByAnother, nil
	case err != nil:
		return "", fmt.Errorf("account move failed: %w", err)
	case len(claimed) == 0: // this account was connected from another tab since it was read
		return outcomeAlreadyConnected, nil
	}
	return "", nil
}

// afterwards is a context for putting things right after a failure. It outlives the caller, since
// their hanging up is one way to get here, and is short, since the account's turn is still held.
func afterwards(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
}

// giveBack undoes a claim after a failure: the account first, then the invite when this account
// may have accepted it. A failure here is recorded and logged, not returned: the traveler reads
// about the first one, and entering the code again picks up from wherever this got to.
func giveBack(ctx context.Context, d *edge.Deps, c *caller.Context, m migration, reopen bool) {
	ctx, cancel := afterwards(ctx)
	defer cancel()
	if err := d.DB.From("platform_user").Eq("id", c.PlatformUserID).Eq("client_id", m.to).
		Update(ctx, js.O("client_id", m.from, "updated_at", js.ISOString(d.Now())), nil); err != nil {
		d.Log.Error("onboarding-connect could not give the claim back", "db_code", dbCode(err))
		recordUnfinished(ctx, d, c, m, leftOnTarget)
		return // the account still holds the record, so the invite stays used
	}
	if reopen {
		if err := d.DB.From("client_invite").Eq("id", m.inviteID).Eq("accepted_account_id", c.AccountID).
			Update(ctx, js.O("accepted_at", nil, "accepted_account_id", nil), nil); err != nil {
			d.Log.Error("onboarding-connect could not reopen the invite", "db_code", dbCode(err))
			recordUnfinished(ctx, d, c, m, leftInviteUsed)
			return
		}
	}
	recordUnfinished(ctx, d, c, m, leftGivenBack)
}

// recordUnfinished says where a failed redemption was left. The started row is already there, so
// losing this one loses detail and not the fact.
func recordUnfinished(ctx context.Context, d *edge.Deps, c *caller.Context, m migration, state string) {
	if err := audit.Write(ctx, d.DB, c, m.event(eventUnfinished, state)); err != nil {
		d.Log.Error("onboarding-connect could not record an unfinished redemption", "state", state, "db_code", dbCode(err))
	}
}

func dbCode(err error) string {
	var se *service.Error
	if errors.As(err, &se) {
		return se.Code
	}
	return ""
}

// movedCounts is what carryOver moved, for the audit row.
type movedCounts struct {
	preferences, companions, documents int
	fields                             []string
}

// carryOver brings what the traveler entered on the throwaway onto the target, and gives the
// account the target's name.
func carryOver(ctx context.Context, d *edge.Deps, c *caller.Context, fromClientID, toClientID string) (m movedCounts, err error) {
	db := d.DB
	if m.preferences, err = mergePreferences(ctx, d, c, fromClientID, toClientID); err != nil {
		return m, err
	}
	if m.companions, err = repoint(ctx, db, "companion", fromClientID, toClientID); err != nil {
		return m, err
	}
	if m.documents, err = repoint(ctx, db, "travel_document", fromClientID, toClientID); err != nil {
		return m, err
	}
	if m.fields, err = rescueClientFields(ctx, d, c, fromClientID, toClientID); err != nil {
		return m, err
	}

	// The advisor's spelling of the name wins, the precedent handle_user_email_confirmed()
	// sets: somebody who typed "maya carter" should still be greeted as Maya Carter.
	var target struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}
	if err := db.From("client").Select("first_name, last_name").Eq("id", toClientID).Single(ctx, &target); err != nil {
		return m, fmt.Errorf("target read failed: %w", err)
	}
	if err := db.From("platform_user").Eq("id", c.PlatformUserID).Update(ctx, js.O(
		"display_name", js.Trim(target.FirstName+" "+target.LastName),
		"updated_at", js.ISOString(d.Now()),
	), nil); err != nil {
		return m, fmt.Errorf("name update failed: %w", err)
	}
	return m, nil
}

const preferenceColumns = "id, preferred_destinations, travel_styles, dietary_restrictions, dietary_notes, " +
	"accessibility_needs, accessibility_notes, loyalty_programs, budget_band, favorite_past_trips"

// readRow reads one row as a js.Value object (absent: found false). The columns here are
// text, text[] and jsonb with no money in them; reading them as JavaScript values is what
// supabase-js did, and writing them back through js.Value is JSON.stringify's output.
func readRow(ctx context.Context, q *service.Query, single bool) (js.Value, bool, error) {
	var raw json.RawMessage
	found := true
	var err error
	if single {
		err = q.Single(ctx, &raw)
	} else {
		found, err = q.MaybeSingle(ctx, &raw)
	}
	if err != nil || !found {
		return js.Value{}, found, err
	}
	v, err := js.Parse(raw)
	if err != nil {
		return js.Value{}, false, fmt.Errorf("decoding the row: %w", err)
	}
	return v, true, nil
}

func isEmptyArray(v js.Value) bool {
	a, ok := v.Array()
	return ok && len(a) == 0
}

// mergePatch is the "never overwrite" merge: the target keeps everything it has and only
// what it is missing is filled in. An empty array counts as missing, which is exactly what
// the `none` sentinel exists to distinguish it from.
func mergePatch(from, to js.Value) js.Ordered {
	patch := js.O()
	obj, _ := from.Object()
	for _, key := range obj.Keys() {
		if key == "id" {
			continue
		}
		mine, theirs := from.Get(key), to.Get(key)
		theirsEmpty := theirs.IsNull() || isEmptyArray(theirs)
		mineHasSomething := !mine.IsNull() && !isEmptyArray(mine)
		if theirsEmpty && mineHasSomething {
			patch = patch.Set(key, mine)
		}
	}
	return patch
}

// rescuePatch copies what the traveler entered, only where the target has nothing.
func rescuePatch(from, to js.Value) js.Ordered {
	patch := js.O()
	obj, _ := from.Object()
	for _, key := range obj.Keys() {
		if !from.Get(key).IsNull() && to.Get(key).IsNull() {
			patch = patch.Set(key, from.Get(key))
		}
	}
	return patch
}

func sortedKeys(o js.Ordered) []string {
	keys := make([]string, 0, len(o))
	for _, f := range o {
		keys = append(keys, f.Key)
	}
	sort.Strings(keys)
	return keys
}

// mergePreferences handles travel_preference, which is 1:1 (client_id UNIQUE), so a blind
// re-point raises 23505. No target row: the traveler's moves across. Both: MERGED, because
// §3.3.9 lets an advisor fill preferences in directly, so the target's row can hold dietary
// needs taken down over the phone.
func mergePreferences(ctx context.Context, d *edge.Deps, c *caller.Context, fromClientID, toClientID string) (int, error) {
	db := d.DB
	// Both reads run, as Promise.all ran them; the errors are then checked in order.
	from, fromFound, fromErr := readRow(ctx, db.From("travel_preference").Select(preferenceColumns).Eq("client_id", fromClientID), false)
	to, toFound, toErr := readRow(ctx, db.From("travel_preference").Select(preferenceColumns).Eq("client_id", toClientID), false)
	if fromErr != nil {
		return 0, fmt.Errorf("preference read failed: %w", fromErr)
	}
	if toErr != nil {
		return 0, fmt.Errorf("target preference read failed: %w", toErr)
	}
	if !fromFound {
		return 0, nil
	}
	if !toFound {
		return repoint(ctx, db, "travel_preference", fromClientID, toClientID)
	}

	toID, _ := to.Get("id").Str()
	fromID, _ := from.Get("id").Str()
	patch := mergePatch(from, to)
	fields := sortedKeys(patch)
	if len(fields) > 0 {
		patch = patch.Set("updated_at", js.ISOString(d.Now()))
		if err := db.From("travel_preference").Eq("id", toID).Update(ctx, patch, nil); err != nil {
			return 0, fmt.Errorf("preference merge failed: %w", err)
		}
	}

	// Column names only: two of these hold health-adjacent answers. Written even when
	// nothing merged, as the Deno function did.
	if err := audit.Write(ctx, db, c, audit.Spec{
		EventType:    "travel_preference.updated",
		TargetEntity: "travel_preference",
		TargetID:     toID,
		Metadata:     js.O("source", "onboarding-connect", "reason", "invite_redeemed", "fields", fields),
	}); err != nil {
		return 0, err
	}

	if err := db.From("travel_preference").Eq("id", fromID).Delete(ctx, nil); err != nil {
		return 0, fmt.Errorf("preference cleanup failed: %w", err)
	}
	if len(fields) > 0 {
		return 1, nil
	}
	return 0, nil
}

// repoint moves every row of table from one client to the other and counts them.
func repoint(ctx context.Context, db *service.Client, table, fromClientID, toClientID string) (int, error) {
	var rows []struct {
		ID string `json:"id"`
	}
	if err := db.From(table).Eq("client_id", fromClientID).Select("id").
		Update(ctx, js.O("client_id", toClientID), &rows); err != nil {
		return 0, fmt.Errorf("%s repoint failed: %w", table, err)
	}
	return len(rows), nil
}

const clientColumns = "phone, date_of_birth, emergency_contact, mailing_address_id, preferred_name"

// rescueClientFields copies what the traveler typed on steps 2 and 3 onto the target, never
// overwriting: the advisor has had this record for weeks and may know better. client is a
// rule-3 table, so the write is audited, with field names and no contents.
func rescueClientFields(ctx context.Context, d *edge.Deps, c *caller.Context, fromClientID, toClientID string) ([]string, error) {
	db := d.DB
	from, _, fromErr := readRow(ctx, db.From("client").Select(clientColumns).Eq("id", fromClientID), true)
	to, _, toErr := readRow(ctx, db.From("client").Select(clientColumns).Eq("id", toClientID), true)
	if fromErr != nil {
		return nil, fmt.Errorf("throwaway read failed: %w", fromErr)
	}
	if toErr != nil {
		return nil, fmt.Errorf("target read failed: %w", toErr)
	}

	patch := rescuePatch(from, to)
	fields := sortedKeys(patch)
	if len(fields) == 0 {
		return fields, nil
	}

	write := append(js.O(), patch...).Set("updated_at", js.ISOString(d.Now()))
	if _, err := audit.With(ctx, db, c, audit.Spec{
		EventType:    "client.updated",
		TargetEntity: "client",
		TargetID:     toClientID,
		Metadata:     js.O("source", "onboarding-connect", "reason", "invite_redeemed", "fields", fields),
	}, func() (struct{}, error) {
		if err := db.From("client").Eq("id", toClientID).Update(ctx, write, nil); err != nil {
			return struct{}{}, fmt.Errorf("client rescue failed: %w", err)
		}
		return struct{}{}, nil
	}); err != nil {
		return nil, err
	}

	// The throwaway's pointer is dropped AFTER the target holds it. The other order left a
	// crash window where nothing pointed at the address and a retry lost it silently. Two
	// clients pointing at one address for a moment is recoverable; none is not.
	for _, f := range patch {
		if f.Key == "mailing_address_id" {
			if err := db.From("client").Eq("id", fromClientID).Update(ctx, js.O("mailing_address_id", nil), nil); err != nil {
				return nil, fmt.Errorf("address unlink failed: %w", err)
			}
			break
		}
	}
	return fields, nil
}

func disposedSpec(throwawayID string) audit.Spec {
	return audit.Spec{
		EventType:    "client.disposed",
		TargetEntity: "client",
		TargetID:     throwawayID,
		Metadata:     js.O("source", "onboarding-connect", "reason", "invite_redeemed"),
	}
}

// disposeOf removes the client row the sign-up made: delete, falling back to archive on a
// foreign key, as handle_user_email_confirmed() does. Audited WITH the deletion, not in the
// closing summary: this sequence is not transactional, and a client row must never vanish
// with no record.
func disposeOf(ctx context.Context, d *edge.Deps, c *caller.Context, throwawayID string) error {
	db := d.DB
	_, err := audit.With(ctx, db, c, disposedSpec(throwawayID), func() (struct{}, error) {
		err := db.From("client").Eq("id", throwawayID).Delete(ctx, nil)
		if err == nil {
			return struct{}{}, nil
		}
		var se *service.Error
		if !errors.As(err, &se) || se.Code != "23503" {
			return struct{}{}, fmt.Errorf("throwaway delete failed: %w", err)
		}
		if err := db.From("client").Eq("id", throwawayID).Update(ctx,
			js.O("status", "archived", "archived_at", js.ISOString(d.Now())), nil); err != nil {
			return struct{}{}, fmt.Errorf("throwaway archive failed: %w", err)
		}
		return struct{}{}, nil
	})
	return err
}
