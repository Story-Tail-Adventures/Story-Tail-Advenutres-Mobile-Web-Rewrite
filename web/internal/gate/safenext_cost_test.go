package gate

import "testing"

// SafeNext runs on every link a public page builds and on every gated request, so the table it
// cleans a path with is made once and not per call.
func TestSafeNextMakesNoReplacerPerCall(t *testing.T) {
	SafeNext("/trips/1?tab=itinerary", "/") // the first call builds it
	if n := testing.AllocsPerRun(200, func() { SafeNext("/trips/1?tab=itinerary", "/") }); n > 8 {
		t.Errorf("SafeNext makes %.0f allocations a call, want at most 8", n)
	}
}

func BenchmarkSafeNext(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		SafeNext("/trips/1?tab=itinerary", "/")
	}
}
