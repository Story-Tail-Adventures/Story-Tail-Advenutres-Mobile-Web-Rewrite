package supa

import (
	"encoding/base64"
	"testing"
	"time"
)

// An amr claim in a shape we do not know must not cost the caller the other claims: the gate
// reads aal from the same token.
func TestReadClaimsAMR(t *testing.T) {
	for amr, want := range map[string]int{
		`[{"method":"totp","timestamp":1766400100},{"method":"recovery","timestamp":1766400000}]`: 2,
		`["recovery"]`: 0,
		`[{"method":"recovery"},{"method":"recovery","timestamp":"soon"},7,{"method":"otp","timestamp":1766400000}]`: 1,
		`"recovery"`: 0,
		`null`:       0,
		`{}`:         0,
	} {
		c, err := ReadClaims("h." + base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"u","aal":"aal2","session_id":"s","amr":`+amr+`}`)) + ".s")
		if err != nil || c.AAL != "aal2" || c.Sub != "u" || c.SessionID != "s" || len(c.AMR) != want {
			t.Errorf("%s: %+v, %v; want %d entries", amr, c, err, want)
		}
		if want == 2 && (c.AMR[1].Method != "recovery" || !c.AMR[1].At.Equal(time.Unix(1766400000, 0))) {
			t.Errorf("entry = %+v", c.AMR[1])
		}
	}
}
