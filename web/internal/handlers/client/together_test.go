package client

import (
	"sync/atomic"
	"testing"
)

func TestTogetherWaitsForAllAndHandsBackAPanic(t *testing.T) {
	var ran atomic.Int32
	defer func() {
		if p := recover(); p != "boom" {
			t.Errorf("recovered %v, want the read's own panic on this goroutine", p)
		}
		if ran.Load() != 2 {
			t.Errorf("%d reads finished before it returned, want 2", ran.Load())
		}
	}()
	together(
		func() { ran.Add(1) },
		func() { panic("boom") },
		func() { ran.Add(1) },
	)
}
