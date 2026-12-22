// Package keylock makes requests that share a key (one client, one account) take turns inside
// this process, while requests with other keys run side by side.
//
// IT HOLDS WITHIN ONE RUNNING COPY OF THE SERVER ONLY. Two copies, as during a deploy, do not see
// each other's locks. Something that must be true across copies needs a constraint or a single
// statement in the database.
package keylock

import (
	"context"
	"sync"
)

// Set is a set of locks by key. The zero value is ready to use. A key takes up memory only while
// somebody holds it or waits for it.
type Set struct {
	mu   sync.Mutex
	held map[string]*entry
}

type entry struct {
	turn  chan struct{} // holds one token while the key is taken
	users int           // the holder and everybody waiting
}

// Lock waits for this key's turn and returns the function that ends it, to be called once. It
// gives up with the context's error when the caller goes away first.
func (s *Set) Lock(ctx context.Context, key string) (unlock func(), err error) {
	s.mu.Lock()
	e := s.held[key]
	if e == nil {
		e = &entry{turn: make(chan struct{}, 1)}
		if s.held == nil {
			s.held = map[string]*entry{}
		}
		s.held[key] = e
	}
	e.users++
	s.mu.Unlock()

	leave := func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if e.users--; e.users == 0 {
			delete(s.held, key)
		}
	}
	select {
	case e.turn <- struct{}{}:
		return func() { <-e.turn; leave() }, nil
	case <-ctx.Done():
		leave()
		return nil, ctx.Err()
	}
}
