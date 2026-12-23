package session

import (
	"context"
	"sync"
	"time"
)

// What this request has already been told about its visitor, for a function the page calls in
// process. A form post used to ask GoTrue who the visitor is, and read their platform_user
// row, once for the page and once more for the function.
//
// It lives in ONE request's context and dies with it. Nothing about an identity, a role or a
// lock is ever kept from one request to the next.

// answersGoodFor bounds how old an answer may be when it is used again. The page asks before
// it reads the form, and how long the form takes is up to whoever sends it. An account can be
// put on hold, or signed out, in that time. So this is about what one page's own reads take
// and no more; past it, ask again. Asking again costs two reads, so never raise it for speed.
const answersGoodFor = 250 * time.Millisecond

// Own is the visitor's own platform_user row, read in this request, for an account that is
// not on hold. There is no field for a lock: a row that says anything else is never kept.
type Own struct {
	AccountID string // auth.users.id
	ID        string // platform_user.id
	Role      string
	AgentID   *string
	ClientID  *string
}

type answersKey struct{}

type answers struct {
	at  time.Time // when the gate put the state on the request, just after GoTrue answered
	mu  sync.Mutex
	own *Own
}

// Verified returns the user GoTrue named for accessToken in THIS request. It is false for a
// request the gate did not check, for any other token, and once the answer is no longer
// fresh; the caller must then ask GoTrue itself.
func Verified(ctx context.Context, accessToken string) (userID string, ok bool) {
	st, a := given(ctx, accessToken)
	if a == nil {
		return "", false
	}
	return st.User.ID, true
}

func given(ctx context.Context, accessToken string) (State, *answers) {
	st, _ := From(ctx)
	a, _ := ctx.Value(answersKey{}).(*answers)
	if a == nil || !st.SignedIn || st.User.ID == "" || accessToken == "" || st.AccessToken != accessToken ||
		time.Since(a.at) > answersGoodFor {
		return State{}, nil
	}
	return st, a
}

// KeepOwn holds the visitor's own row for the next function this request calls. A row that is
// not this visitor's, or is not whole, is dropped.
func KeepOwn(ctx context.Context, accessToken string, o Own) {
	st, a := given(ctx, accessToken)
	if a == nil || o.AccountID != st.User.ID || o.ID == "" || o.Role == "" {
		return
	}
	a.mu.Lock()
	a.own = &o
	a.mu.Unlock()
}

// TakeOwn returns the row KeepOwn held, once, or nil. Once, because the function it goes to
// may change the row (joining an advisor moves client_id), so a second one must read again.
func TakeOwn(ctx context.Context, accessToken string) *Own {
	_, a := given(ctx, accessToken)
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	o := a.own
	a.own = nil
	return o
}
