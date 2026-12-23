// Package client serves the traveler's pages: Screen Inventory §2.2 to §2.6 (dashboard,
// trips, itinerary, documents, messages, account). docs/GO-MIGRATION.md Phase 4.
//
// Every route is mounted with rt.Protected and wears the (client) shell. Before any of them
// renders, this package does what app/(client)/layout.tsx does, in the same order:
//
//	LoadStatus          the caller's own platform_user row
//	OnboardingRedirect  an unfinished wizard goes back to it (and the wizard's own layout
//	                    is what stops that being a loop)
//	ClientDecision      an agent goes to their worklist; an admin gets the no-access state
//	own client row      for the avatar's initials and the greeting. It starts only after
//	                    the decision, because an advisor's own read of client is their book,
//	                    and it runs beside the page's reads
//
// THE TRAVELER NEVER WRITES MONEY. Payment milestones are read-only here: the pay link is
// the advisor's, shown through the https-only setter and labelled with its host so a
// look-alike domain cannot pass as the real one, and "I've paid" posts a trip MESSAGE and
// marks nothing (CLAUDE.md rule 4). There is no card field anywhere on this surface and no
// key for one.
//
// A FAILED READ IS NOT AN EMPTY RESULT. "No trips yet" when the read actually errored is a
// lie to somebody who has six trips, so each loader says which happened and the pages show
// the error state where Next showed its RetryState.
package client

import (
	"cmp"
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/gate"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/handlers"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/page"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/session"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/shell"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/supa"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/web"
)

// Specs declares every page this area fills.
var Specs = []page.Spec{
	noAccessSpec, dashboardSpec, tripsSpec, tripSpec, itinerarySpec, itineraryDaySpec,
	tripDocumentsSpec, memoriesSpec, threadSpec, messagesSpec, messageNewSpec, tripUpdateSpec, accountSpec, connectedSpec, privacySpec, closeSpec, personalSpec, accountPreferencesSpec, securitySpec,
}

// noAccessSpec is the shell's state for an admin, who has no traveler pages at all.
var noAccessSpec = page.Spec{File: "client/no-access.html", Layout: shell.Client}

type area struct {
	handlers.Deps
	// noAccess is rendered in place of any page when the caller is an admin.
	noAccess *page.Template
	// off is development with no Supabase: the pages render with nothing read, as Next's
	// authChecksDisabledForLocalDev did, so the shell can be worked on without a stack.
	off bool
	now func() time.Time
}

// Mount registers this area's routes.
func Mount(rt *gate.Router, d handlers.Deps) error {
	a := &area{Deps: d, off: d.Config.AuthChecksDisabledForLocalDev(), now: time.Now}
	var err error
	if a.noAccess, err = d.Pages.Template(noAccessSpec.File); err != nil {
		return err
	}
	for _, mount := range []func(*gate.Router) error{
		a.mountDashboard, a.mountTrips, a.mountTrip,
		a.mountItinerary, a.mountItineraryDay, a.mountDocuments, a.mountMemories, a.mountPaid,
		a.mountThread, a.mountMessages, a.mountMessageNew, a.mountTripUpdate, a.mountAccount, a.mountConnected, a.mountPrivacy, a.mountClose, a.mountPersonal, a.mountAccountPreferences, a.mountSecurity,
	} {
		if err := mount(rt); err != nil {
			return err
		}
	}
	return nil
}

// visitor is the signed-in traveler, and what the shell needs to draw itself.
type visitor struct {
	session.State
	// userID is the platform_user id, for "added by you", and zone is the traveler's own IANA
	// zone. Both come from the status read. When it failed, userID is empty and zone is the
	// fallback: a bad or missing zone costs a wrong hour, never a blank thread.
	userID string
	zone   string
	// own waits for the traveler's own client row. It is read at most once per request, and
	// its zero value answers for a visitor nothing is read for.
	own func() clientOwnRow
}

// clientNameColumns are the client columns every page needs.
const clientNameColumns = "first_name,last_name,preferred_name"

// enter is the (client) layout's gate. ok is false when it has already answered.
func (a *area) enter(w http.ResponseWriter, r *http.Request) (visitor, bool) {
	return a.enterReading(w, r, clientNameColumns)
}

// enterReading is enter for a page that shows more of the traveler's own client row than
// their name, so the page does not read the row a second time.
func (a *area) enterReading(w http.ResponseWriter, r *http.Request, clientColumns string) (visitor, bool) {
	st, _ := session.From(r.Context())
	v := visitor{State: st, zone: FallbackTimeZone, own: func() clientOwnRow { return clientOwnRow{} }}
	if a.off {
		return v, true
	}
	status := shell.LoadStatus(r.Context(), a.Supa, st.AccessToken, a.Log)
	if to := shell.OnboardingRedirect(status); to != "" {
		web.SeeOther(w, r, to)
		return v, false
	}
	switch d := shell.ClientDecision(status); d.Kind {
	case shell.Redirect:
		web.SeeOther(w, r, d.To)
		return v, false
	case shell.Unauthorized:
		// An admin: Story-Tail has no admin area, and neither the traveler's side nor the
		// advisor's worklist is theirs. One page says so, in place of whichever they asked
		// for, rather than every screen growing an empty state for a case that is not empty.
		a.render(w, r, v, a.noAccess.New(), http.StatusForbidden)
		return v, false
	}
	if status != nil {
		v.userID, v.zone = status.ID, cmp.Or(status.TimeZone, FallbackTimeZone)
	}
	v.own = sync.OnceValue(func() clientOwnRow {
		return a.loadOwnClient(r.Context(), st.AccessToken, clientColumns)
	})
	if r.Method == http.MethodGet {
		// Every GET ends in a page, so the read starts now and runs beside the page's own.
		// A post reads it only if it draws a page. OnceValue hands a panic to whoever asks
		// for the row, so this goroutine drops its copy instead of ending the process.
		go func() {
			defer func() { _ = recover() }()
			v.own()
		}()
	}
	return v, true
}

// clientOwnRow is the traveler's own client row: their name, and what a page asked for on top.
type clientOwnRow struct {
	FirstName     *string `json:"first_name"`
	LastName      *string `json:"last_name"`
	PreferredName *string `json:"preferred_name"`
	// EmergencyContact is jsonb with no CHECK on its shape, so it is decoded apart from the
	// name: an odd one must not cost the page the traveler's initials.
	EmergencyContact json.RawMessage `json:"emergency_contact"`
}

// loadOwnClient reads the row. A read that failed or found nothing is an empty row: the
// avatar and the greeting fall back, and the page is not lost over them.
func (a *area) loadOwnClient(ctx context.Context, token, columns string) clientOwnRow {
	row, found, err := supa.MaybeOne[clientOwnRow](ctx, a.Supa, token, "client", supa.Q().Select(columns))
	if err != nil {
		// A page that answered without waiting (a redirect) ends the request, and this read
		// with it. That is not a failure worth a line.
		if ctx.Err() == nil {
			a.Log.Warn("client: own row read failed", "err", err)
		}
		return clientOwnRow{}
	}
	if !found {
		return clientOwnRow{}
	}
	return row
}

// firstName is the name they go by: the preferred one, or the first.
func (r clientOwnRow) firstName() string {
	return cmp.Or(text(r.PreferredName), text(r.FirstName))
}

// initials are the avatar's letters.
func (v visitor) initials() string {
	row := v.own()
	return shell.InitialsFor(row.firstName(), text(row.LastName))
}

// render writes a filled traveler page. None of them is ever cached.
func (a *area) render(w http.ResponseWriter, r *http.Request, v visitor, d *page.Doc, status int) {
	shell.FillClient(d, r.URL.Path, shell.Chrome{
		Initials: v.initials(),
		Flash:    web.TakeFlash(w, r, a.SecureCookies),
	})
	web.Render(w, a.Log, d, status, web.Private)
}

// today is the date these pages compare against, in UTC.
func (a *area) today() string { return todayISO(a.now()) }
