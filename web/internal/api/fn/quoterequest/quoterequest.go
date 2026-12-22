// Package quoterequest ports supabase/functions/quote-request: turn a search result into a trip
// in `inquiry` status. Screen 2.3.8 / 2.0.4. P2. Roles: client.
//
// WHY A TRIP AND NOT A LEAD: Gyasi's decision of 2026-09-09 (BRD §6.5). trip.status already
// defaults to inquiry, so "awaiting a quote" needed no new entity. trip.client_id and the
// client's names are NOT NULL, so there is no anonymous path: the caller is a signed-in client.
//
// WHY THE SERVICE ROLE: client write grants are revoked (a PostgREST insert would match
// nothing and look like it worked). The caller is resolved from their own token and the client
// row read back before anything is written; the service role writes, it does not decide.
//
// MONEY STAYS ZERO. A hotel result's indicative nightly rate is not a quote: cost_cents and
// commission_cents keep their zero defaults (they roll into the trip's totals and commission
// forecasting); the provider's figure rides in trip_component.payload under a name that says
// what it is.
package quoterequest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/edge"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/keylock"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/service"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/audit"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/caller"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/js"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/problem"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/quote"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/trip"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/uuid"
)

// How many quote requests one client may send (BRD §6.5, ruled 2026-12-22). Every one makes a
// trip and alerts the advisor.
const (
	maxPerHour = 5
	maxPerDay  = 20

	// The two sentences promise nothing about the earlier requests: the advisor may have answered
	// or closed them already. "A day" and not "tomorrow", since the window is 24 hours.
	hourlyRefusal = "That's a few requests close together. Give it an hour, then send the next one. If it can't wait, send Gyasi a message instead."
	dailyRefusal  = "That's as many requests as we can take in one day. Give it a day, then send the next one. If it can't wait, send Gyasi a message instead."
	repeatRefusal = "That request has already been sent."

	// writeTime is how long the writes of one request may take once they start.
	writeTime = 30 * time.Second
)

// sending makes one client's requests take turns, so the limit is checked against what is
// already in and not against what is about to be.
var sending keylock.Set

// Func is the function.
func Func(d *edge.Deps, r *http.Request) (*edge.Reply, error) {
	if r.Method != http.MethodPost {
		return nil, problem.BadRequest("Use POST.")
	}
	c, err := edge.RequireUser(d, r)
	if err != nil {
		return nil, err
	}
	// Advisors have their own way into the trip builder (3.4.x); a trip made here belongs to
	// the caller.
	if err := caller.RequireRole(c, caller.RoleClient); err != nil {
		return nil, err
	}
	clientID, err := trip.RequireClientID(c)
	if err != nil {
		return nil, err
	}
	payload, err := edge.ReadObject(r, edge.SendJSONObject)
	if err != nil {
		return nil, err
	}
	input, err := quote.ParseBody(payload, d.Now())
	if err != nil {
		return nil, err
	}
	cuts := denoCuts(payload, input)
	ctx := r.Context()

	// The agent comes off the client, never the request: naming your own agent would put a
	// trip in somebody else's workspace (trip.agent_id is denormalized, Data-Model §19.1).
	var client struct {
		ID        string  `json:"id"`
		AgentID   string  `json:"agent_id"`
		FirstName *string `json:"first_name"`
	}
	found, err := d.DB.From("client").Select("id, agent_id, first_name").Eq("id", clientID).MaybeSingle(ctx, &client)
	if err != nil {
		return nil, fmt.Errorf("client lookup failed: %w", err)
	}
	if !found {
		return nil, problem.NotFound("No client record for this account.")
	}

	if err := create(ctx, d, c, client.ID, client.AgentID, input, cuts); err != nil {
		return nil, err
	}

	// §3.12.3: tell the advisor (push and/or email, by their switches and hours). A failure
	// costs the alert, never the traveler's request.
	if err := d.DB.RPC(ctx, "alert_quote_request", js.O("p_trip_id", input.TripID), nil); err != nil {
		d.Log.Error("quote-request advisor alert failed", "db_code", dbCode(err))
	}

	return &edge.Reply{Status: http.StatusCreated, Body: js.O("tripId", input.TripID, "status", "inquiry")}, nil
}

// create checks that this is a new request and within the limit, then writes the trip, its
// component and its audit row. One client's requests run through here one at a time.
func create(ctx context.Context, d *edge.Deps, c *caller.Context, clientID, agentID string, input quote.QuoteInput, cuts writeCuts) error {
	unlock, err := sending.Lock(ctx, clientID)
	if err != nil {
		return fmt.Errorf("quote request gave up waiting: %w", err)
	}
	defer unlock()

	// A retry of a request that landed: said first, so it never reads as over the limit.
	var sent struct {
		ID string `json:"id"`
	}
	found, err := d.DB.From("trip").Select("id").Eq("id", input.TripID).Eq("client_id", clientID).MaybeSingle(ctx, &sent)
	if err != nil {
		return fmt.Errorf("repeat check failed: %w", err)
	}
	if found {
		return problem.BadRequest(repeatRefusal)
	}
	if err := checkLimit(ctx, d.DB, c.PlatformUserID, d.Now()); err != nil {
		return err
	}

	// From here on the caller going away changes nothing: a trip whose audit row was never
	// written would be a trip the limit does not see.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), writeTime)
	defer cancel()

	tripID := input.TripID
	componentID := uuid.New()

	err = d.DB.From("trip").Insert(ctx, js.O(
		"id", tripID,
		"client_id", clientID,
		"agent_id", agentID,
		"title", cuts.title,
		"trip_type", input.TripType,
		// status is left to its DEFAULT of 'inquiry': that default IS the "awaiting a quote"
		// state, and naming it here would make a second place to change it.
		"start_date", input.CheckIn,
		"end_date", input.CheckOut,
		"destinations", cuts.destinations,
		"traveler_count", input.Travelers,
		"notes", cuts.notes,
	), nil)
	if err != nil {
		// A duplicate id is a retried submission: the trip already exists. Another running copy
		// of the server may have written it since the check above.
		var se *service.Error
		if errors.As(err, &se) && se.Code == "23505" {
			return problem.BadRequest(repeatRefusal)
		}
		return fmt.Errorf("trip insert failed: %w", err)
	}

	componentErr := d.DB.From("trip_component").Insert(ctx, js.O(
		"id", componentID,
		"trip_id", tripID,
		"kind", input.Kind,
		"display_name", cuts.displayName,
		"start_date", input.CheckIn,
		"end_date", input.CheckOut,
		"location", cuts.location,
		// cost_cents and commission_cents keep their zero defaults. See the package doc.
		"payload", cuts.snapshot,
		"api_source", input.APISource,
		"api_reference", cuts.apiReference,
	), nil)
	// A missing component is a poorer inquiry, not a failed one: logged, not rolled back (no
	// transaction spans the two round trips, and losing the trip would be worse).
	if componentErr != nil {
		d.Log.Error("quote-request component insert failed", "db_code", dbCode(componentErr))
	}

	return audit.Write(ctx, d.DB, c, audit.Spec{
		EventType:    "trip.inquiry_created", // checkLimit counts these rows
		TargetEntity: "trip",
		TargetID:     tripID,
		// Not the snapshot: an audit row is a trail, not a copy of the payload.
		Metadata: js.O("kind", input.Kind, "apiSource", input.APISource, "componentWritten", componentErr == nil),
	})
}

// checkLimit answers 429 when this client has sent all the quote requests the limit allows. A
// count that fails stops the request rather than letting it past the limit.
//
// IT COUNTS THE AUDIT ROWS, one trip.inquiry_created per request, by the account that sent it.
// Only this function writes that event, and audit rows are never changed or deleted, so a request
// still counts after the advisor has moved, cancelled or archived the trip, and a trip the advisor
// made by hand never does. The trip row itself does not say who made it. The one gap: a trip
// whose audit insert failed (the caller was told 500) is not counted.
//
// The caller holds this client's turn, so the count and the insert cannot interleave WITHIN ONE
// RUNNING COPY of the server. Two copies, as during a deploy, could each let a few through.
// Closing that takes one SQL function that counts and inserts together.
func checkLimit(ctx context.Context, db *service.Client, platformUserID string, now time.Time) error {
	for _, l := range []struct {
		window  time.Duration
		max     int64
		refusal string
	}{
		{24 * time.Hour, maxPerDay, dailyRefusal}, // first: when both are full, tomorrow is the true answer
		{time.Hour, maxPerHour, hourlyRefusal},
	} {
		n, err := db.From("audit_event").Select("id").Eq("actor_user_id", platformUserID).Eq("event_type", "trip.inquiry_created").
			Gte("created_at", js.ISOString(now.Add(-l.window))).Count(ctx)
		if err != nil {
			return fmt.Errorf("quote request count failed: %w", err)
		}
		if n >= l.max {
			return problem.New(http.StatusTooManyRequests, "Too Many Requests", l.refusal)
		}
	}
	return nil
}

func dbCode(err error) string {
	var se *service.Error
	if errors.As(err, &se) {
		return se.Code
	}
	return ""
}

// ---- the cuts Deno made in UTF-16 ----
//
// domain/quote's text() cuts a field to so many UTF-16 units with js.Slice, which turns half
// an emoji into U+FFFD. The TypeScript kept the half: JSON.stringify sent it as a lone
// surrogate escape (\ud83d), and Postgres refused the write (the trip insert, a 500; or the
// component insert, componentWritten false). Every written field that can end in such a cut
// is recomputed here in UTF-16, and where Deno's would end in a lone surrogate the same JSON
// is sent, so the database answers the same. Otherwise the domain's values go as they are.

type writeCuts struct {
	title, destinations, notes, displayName, location, apiReference any
	snapshot                                                        js.Ordered
}

func denoCuts(payload js.Value, in quote.QuoteInput) writeCuts {
	name := units(payload.Get("name"), quote.MaxTitle)
	out := writeCuts{
		title:        in.Title,
		destinations: in.Destinations,
		notes:        in.Note,
		displayName:  in.DisplayName,
		location:     in.Location,
		apiReference: in.APIReference,
		snapshot:     in.Snapshot,
	}
	title := name
	if in.Location != nil {
		loc := units(payload.Get("location"), 120)
		joined := append(append(append([]uint16{}, name...), utf16.Encode([]rune(" \U000000B7 "))...), loc...)
		if len(joined) > quote.MaxTitle {
			joined = joined[:quote.MaxTitle]
		}
		title = joined
		if lone(loc) {
			out.location = jsonUnits(loc)
			out.destinations = json.RawMessage("[" + string(jsonUnits(loc)) + "]")
		}
	}
	if lone(title) {
		out.title = jsonUnits(title)
	}
	if lone(name) {
		out.displayName = jsonUnits(name)
	}
	if in.Note != nil {
		if u := units(payload.Get("note"), quote.MaxNote); lone(u) {
			out.notes = jsonUnits(u)
		}
	}
	if in.APIReference != nil {
		if u := units(payload.Get("apiReference"), 220); lone(u) {
			out.apiReference = jsonUnits(u)
		}
	}

	snap := payload.Get("snapshot")
	if !snap.IsPlainObject() {
		return out
	}
	fixed := append(js.Ordered{}, in.Snapshot...)
	changed := false
	for _, key := range []string{"propertyType", "photoUrl", "propertyToken"} {
		if u := units(snap.Get(key), 300); lone(u) {
			fixed, changed = fixed.Set(key, jsonUnits(u)), true
		}
	}
	if items, ok := snap.Get("amenities").Array(); ok {
		var parts []string
		anyLone := false
		for _, it := range items {
			s, ok := it.Str()
			if !ok || len(parts) == 12 {
				continue
			}
			u := utf16.Encode([]rune(s))
			if len(u) > 60 {
				u = u[:60]
			}
			anyLone = anyLone || lone(u)
			parts = append(parts, string(jsonUnits(u)))
		}
		if anyLone {
			fixed, changed = fixed.Set("amenities", json.RawMessage("["+strings.Join(parts, ",")+"]")), true
		}
	}
	if changed {
		out.snapshot = fixed
	}
	return out
}

var (
	controlChars = regexp.MustCompile(`\p{Cc}`)
	spaceRuns    = js.Regexp(`\s+`, "")
)

// units is the TypeScript text() in UTF-16 units: controls to spaces, white-space runs to one
// space, trimmed, cut to max units. nil when the value is not a string.
func units(v js.Value, max int) []uint16 {
	s, ok := v.Str()
	if !ok {
		return nil
	}
	u := utf16.Encode([]rune(js.Trim(spaceRuns.ReplaceAllString(controlChars.ReplaceAllString(s, " "), " "))))
	if len(u) > max {
		u = u[:max]
	}
	return u
}

// lone reports whether a cut left the high half of a pair at the end. A cut from the start
// can strand nothing else.
func lone(u []uint16) bool {
	return len(u) > 0 && u[len(u)-1] >= 0xd800 && u[len(u)-1] <= 0xdbff
}

// jsonUnits is JSON.stringify of a UTF-16 string, a lone surrogate written as \udXXX.
func jsonUnits(u []uint16) json.RawMessage {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(u); i++ {
		c := u[i]
		switch {
		case c >= 0xd800 && c <= 0xdbff && i+1 < len(u) && u[i+1] >= 0xdc00 && u[i+1] <= 0xdfff:
			b.WriteRune(utf16.DecodeRune(rune(c), rune(u[i+1])))
			i++
		case c >= 0xd800 && c <= 0xdfff:
			fmt.Fprintf(&b, `\u%04x`, c)
		default:
			s, _ := js.Marshal(string(rune(c)))
			b.Write(s[1 : len(s)-1])
		}
	}
	b.WriteByte('"')
	return json.RawMessage(b.String())
}
