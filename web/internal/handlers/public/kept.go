package public

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/page"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/web"
)

// kept is one public page, drawn once and served to everybody until the day changes.
//
// ONLY A PAGE THAT IS THE SAME FOR EVERY VISITOR MAY BE KEPT. The copy is drawn with no
// request in hand (build is given nil), so nothing about whoever happened to ask first, not
// a cookie, a query or an address, can be in it. The signed-in chrome on these pages is
// painted by the browser from its own flag cookie, so it is not in the bytes either. Never
// use this for the front door, a form, or anything mounted with a gate.
type kept struct {
	mu    sync.Mutex
	stamp string // what day body was drawn for
	body  []byte
}

// get returns the copy for stamp, drawing it when there is none. Visitors who arrive while it
// is being drawn wait for that one copy. A page that will not draw is not kept.
func (k *kept) get(stamp string, draw func() ([]byte, error)) ([]byte, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.body != nil && k.stamp == stamp {
		return k.body, nil
	}
	body, err := draw()
	if err != nil {
		return nil, err
	}
	k.stamp, k.body = stamp, body
	return body, nil
}

// keep serves the page build fills at path from one kept copy.
//
// The request reaches these pages in one place only: with analytics on, the page carries its
// own redacted address, and that keeps utm_ parameters. A request whose address would differ
// from the plain page's gets a page of its own, drawn for it and not kept.
func (s *site) keep(path string, build func(r *http.Request) *page.Doc) http.HandlerFunc {
	k := &kept{}
	return func(w http.ResponseWriter, r *http.Request) {
		if s.analytics(r, path) != s.analytics(nil, path) {
			s.render(w, build(r))
			return
		}
		body, err := k.get(s.stamp(time.Now()), func() ([]byte, error) { return build(nil).Bytes() })
		if err != nil {
			s.Log.Error("page did not render", "err", err)
			web.Error(w, http.StatusInternalServerError)
			return
		}
		web.Write(w, s.Log, body, http.StatusOK, web.Shared)
	}
}

// stamp names everything in a kept page that time changes: the date floor of its search bar,
// in the search time zone, and the footer's year, in the server's.
func (s *site) stamp(now time.Time) string {
	return s.todayAt(now) + " " + strconv.Itoa(now.Year())
}
