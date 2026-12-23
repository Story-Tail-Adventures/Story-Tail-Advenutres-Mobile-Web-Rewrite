package edge

import "testing"

// Only a readable "not locked" lets somebody in. Anything else is treated as on hold.
func TestLockedAtFailsClosedOnBadEmbed(t *testing.T) {
	for raw, locked := range map[string]bool{
		`{"locked_at":null}`:                     false,
		`[{"locked_at":null}]`:                   false,
		`{"locked_at":"2026-11-01T00:00:00Z"}`:   true,
		`[{"locked_at":"2026-11-01T00:00:00Z"}]`: true,
		``:                                       true,
		`null`:                                   true,
		`"no"`:                                   true,
		`7`:                                      true,
		`{`:                                      true,
		`{}`:                                     true,
		`{"locked_at":5}`:                        true,
		`{"locked_at":false}`:                    true,
		`[]`:                                     true,
		`[null]`:                                 true,
		`[5]`:                                    true,
		`[{"locked_at":null},{"locked_at":"2026-11-01T00:00:00Z"}]`: true,
	} {
		if got := lockedAt([]byte(raw)); got != locked {
			t.Errorf("%s: locked %v, want %v", raw, got, locked)
		}
	}
}
