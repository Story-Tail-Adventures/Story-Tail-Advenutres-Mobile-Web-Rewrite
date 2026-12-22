package hotels

import (
	"sync"
	"time"
)

// The caps on paid lookups (owner ruling 2026-12-22): the page is open to anyone and every
// lookup is billed, so one visitor gets ten an hour and the whole site gets thirty a day.
const (
	visitorCap    = 10
	visitorWindow = time.Hour
	siteCap       = 30
	siteWindow    = 24 * time.Hour
)

// limiter counts the lookups this process has sent. One short list answers both caps, and it
// can never grow past siteCap: anything older than a day is dropped, and nothing is added once
// the site's cap is reached. So a flood of made-up addresses costs no memory, and the site's
// cap does not look at the address at all.
//
// It counts in this process only. A restart starts the day again, and a second instance would
// have its own thirty.
type limiter struct {
	mu   sync.Mutex
	sent []lookup // oldest first
}

type lookup struct {
	at      time.Time
	visitor string
}

// take counts one lookup and returns StatusOK, or counts nothing and says which cap was
// reached. visitor is the address, or "" when there is none: those visitors share one
// allowance.
func (l *limiter) take(now time.Time, visitor string) Status {
	l.mu.Lock()
	defer l.mu.Unlock()

	live := l.sent[:0]
	mine := 0
	for _, s := range l.sent {
		age := now.Sub(s.at)
		if age >= siteWindow {
			continue
		}
		live = append(live, s)
		if s.visitor == visitor && age < visitorWindow {
			mine++
		}
	}
	l.sent = live

	switch {
	case len(l.sent) >= siteCap:
		return StatusBudgetExhausted
	case mine >= visitorCap:
		return StatusVisitorCap
	}
	l.sent = append(l.sent, lookup{at: now, visitor: visitor})
	return StatusOK
}
