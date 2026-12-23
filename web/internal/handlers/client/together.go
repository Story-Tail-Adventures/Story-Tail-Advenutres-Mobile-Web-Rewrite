package client

import "sync"

// together runs reads side by side and waits for all of them. Only reads the visitor is
// already allowed go in one call: a read that decides whether they may see the rest (whose
// trip is this, whose thread) runs first, on its own.
//
// A panic in one of them comes back on the caller's goroutine, where the server's recovery
// turns it into a 500. Left on its own goroutine it would take the whole process down.
func together(reads ...func()) {
	var (
		wg     sync.WaitGroup
		once   sync.Once
		caught any
	)
	for _, read := range reads {
		wg.Go(func() {
			defer func() {
				if p := recover(); p != nil {
					once.Do(func() { caught = p })
				}
			}()
			read()
		})
	}
	wg.Wait()
	if caught != nil {
		panic(caught)
	}
}
