// Package caller holds AuthContext from supabase/functions/_shared/auth.ts and the checks
// that need nothing but it: requireRole and requireRecentMfa.
//
// Who the caller is gets decided in internal/api/edge (a GoTrue /auth/v1/user call, then
// the platform_user row). This package only holds the answer, so domain code that branches on
// the caller's role (requireClientId, requireAgentId) can be tested without a network.
package caller

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/js"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/problem"
)

// Roles, as the user_role enum spells them.
const (
	RoleClient = "client"
	RoleAgent  = "agent"
	RoleAdmin  = "admin"
)

// Context is AuthContext.
type Context struct {
	// AccountID is auth.users.id, which IS public.account.id (Data-Model §5.1.1).
	AccountID      string
	PlatformUserID string
	Role           string
	AgentID        *string
	ClientID       *string
	// AgentStatus is public.agent.status for AgentID, read with the caller's own row on the
	// service role in this same request. Empty means nobody has read it yet, never "fine":
	// guard.RequireAgentID then reads it.
	AgentStatus string
	// AAL is "aal1" (password only) or "aal2" (a second factor was verified).
	AAL string
	// SecondFactorAt is when a SECOND factor was last verified, from the token's amr
	// claim. Nil when none.
	SecondFactorAt *time.Time
	// IP and UserAgent go onto audit_event rows. Nil when the request had none.
	IP        *string
	UserAgent *string
}

// Locked reads account.locked_at from the embedded resource, which PostgREST returns as an
// object (or, for a to-many shape, an array of one).
//
// FAIL CLOSED: only a locked_at that is there and null means "not locked". Every platform_user
// has an account, so any other shape is a reply we do not understand, and it reads as on hold.
func Locked(raw json.RawMessage) bool {
	var one map[string]json.RawMessage
	if json.Unmarshal(raw, &one) != nil {
		var many []map[string]json.RawMessage
		if json.Unmarshal(raw, &many) != nil || len(many) != 1 {
			return true
		}
		one = many[0]
	}
	v, ok := one["locked_at"]
	return !ok || string(v) != "null"
}

// AgentStatus reads agent.status from the embedded resource (an object, or an array of one).
// Any other shape is "", which means not known: the caller of this must read the row itself.
func AgentStatus(raw json.RawMessage) string {
	type row struct {
		Status string `json:"status"`
	}
	var one row
	if json.Unmarshal(raw, &one) == nil {
		return one.Status
	}
	var many []row
	if json.Unmarshal(raw, &many) == nil && len(many) == 1 {
		return many[0].Status
	}
	return ""
}

// RequireRole is requireRole: 403 unless the caller holds one of the roles.
func RequireRole(c *Context, roles ...string) error {
	for _, r := range roles {
		if c.Role == r {
			return nil
		}
	}
	return problem.Forbidden("Requires role: " + strings.Join(roles, " or ") + ".")
}

// RequireRecentMfa is requireRecentMfa: a SECOND FACTOR VERIFIED RECENTLY, not merely
// enrolled. "Has MFA enrolled" is true forever once set up; "was challenged in the last 15
// minutes" is what protects a sensitive action from a stolen session. maxAgeSeconds is 900
// where the Deno callers passed nothing.
func RequireRecentMfa(c *Context, maxAgeSeconds float64, now time.Time) error {
	if c.AAL != "aal2" {
		return problem.Forbidden("This action requires multi-factor authentication.")
	}
	if c.SecondFactorAt == nil {
		// Fail closed: aal2 without a datable second-factor entry cannot prove freshness.
		return problem.Forbidden("Could not determine when MFA was last verified.")
	}
	age := float64(now.Sub(*c.SecondFactorAt).Milliseconds()) / 1000
	if age > maxAgeSeconds {
		return problem.Forbidden("MFA was verified " + js.NumberString(js.Round(age)) +
			"s ago; this action requires it within " + js.NumberString(maxAgeSeconds) + "s.")
	}
	return nil
}
