package hotels

import (
	"slices"
	"sync"
	"time"
)

// The caps on hotel search, all in one place. The page is open to anyone and every answered
// search is billed.
//
// THE FIRST TWO ARE THE OWNER'S RULING of 2026-12-22, and only the owner changes them. Two
// things about them are waiting on a new ruling: 30 a day is about 900 a month, and the plan
// in docs/Free-Travel-APIs.md is 250 a month; and one address can use the whole site's day.
const (
	visitorCap     = 10 // answered searches an hour, one visitor
	siteCap        = 30 // answered searches a day, the whole site
	attemptsPerCap = 3  // requests sent, answered or not, for each one of those
)

const (
	visitorWindow   = time.Hour
	siteWindow      = 24 * time.Hour
	visitorAttempts = visitorCap * attemptsPerCap
	siteAttempts    = siteCap * attemptsPerCap
)

// limiter keeps two short lists. paid is the searches the provider answered, plus a place held
// for each one now on its way; sent is every request, so a provider that keeps failing is not
// called without end. Neither list can grow past its cap for the site: anything older than a
// day is dropped, and nothing is added once the cap is reached. So a flood of made-up addresses
// costs no memory, and the site's caps do not look at the address at all.
//
// It counts in this process only. A restart starts the day again, and a second instance would
// have its own.
type limiter struct {
	mu   sync.Mutex
	paid []*lookup // oldest first
	sent []*lookup // oldest first
}

type lookup struct {
	at      time.Time
	visitor string
}

// reserve holds a paid place for one search, or says which cap was reached. The place is taken
// before anything is sent, so searches running at the same time cannot pass the cap together.
// It stays counted unless release gives it back. visitor is the address, or "" when there is
// none: those visitors share one allowance.
func (l *limiter) reserve(now time.Time, visitor string) (*lookup, Status) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return add(&l.paid, now, visitor, visitorCap, siteCap)
}

// release gives back a place whose search the provider never answered.
func (l *limiter) release(place *lookup) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.paid = slices.DeleteFunc(l.paid, func(p *lookup) bool { return p == place })
}

// attempt counts one request about to be sent, or says which ceiling was reached.
func (l *limiter) attempt(now time.Time, visitor string) Status {
	l.mu.Lock()
	defer l.mu.Unlock()
	_, got := add(&l.sent, now, visitor, visitorAttempts, siteAttempts)
	return got
}

// add drops what is older than a day and appends one lookup, unless a cap is reached.
func add(list *[]*lookup, now time.Time, visitor string, perVisitor, perSite int) (*lookup, Status) {
	*list = slices.DeleteFunc(*list, func(p *lookup) bool { return now.Sub(p.at) >= siteWindow })
	mine := 0
	for _, p := range *list {
		if p.visitor == visitor && now.Sub(p.at) < visitorWindow {
			mine++
		}
	}
	switch {
	case len(*list) >= perSite:
		return nil, StatusBudgetExhausted
	case mine >= perVisitor:
		return nil, StatusVisitorCap
	}
	p := &lookup{at: now, visitor: visitor}
	*list = append(*list, p)
	return p, StatusOK
}
