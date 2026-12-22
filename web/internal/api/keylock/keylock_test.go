package keylock

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestOneKeyTakesTurnsAndNothingIsKept(t *testing.T) {
	var s Set
	var wg sync.WaitGroup
	inside, most, runs := 0, 0, 0 // written only while holding the key, so -race checks the lock
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			unlock, err := s.Lock(context.Background(), "a")
			if err != nil {
				t.Error(err)
				return
			}
			inside++
			most = max(most, inside)
			runs++
			inside--
			unlock()
		}()
	}
	wg.Wait()
	if most != 1 || runs != 100 {
		t.Errorf("%d at once, %d runs", most, runs)
	}
	if len(s.held) != 0 {
		t.Errorf("%d keys kept", len(s.held))
	}
}

func TestOtherKeysAreNotHeldUpAndAWaiterCanLeave(t *testing.T) {
	var s Set
	unlock, _ := s.Lock(context.Background(), "a")
	other, err := s.Lock(context.Background(), "b")
	if err != nil {
		t.Fatal(err)
	}
	other()
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.Lock(gone, "a"); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
	unlock()
	if len(s.held) != 0 {
		t.Errorf("%d keys kept", len(s.held))
	}
}
