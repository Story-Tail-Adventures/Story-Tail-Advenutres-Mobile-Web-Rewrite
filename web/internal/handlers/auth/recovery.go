package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/supa"
)

// The proof that this browser's session came from a reset link, kept for the few minutes it
// takes to choose a new password. With it, /reset-password works as it always has; without it
// the form asks for the current password first (owner ruling 2026-12-22, Screen Inventory
// §2.1.5).
//
// A cookie the server signs, for one account and until one moment, so the browser cannot make
// one up and it means nothing to anybody else who signs in here. The key lives only in this
// process: a restart inside those minutes means the form asks for the current password, and a
// fresh link puts that right.
const (
	recoveryCookie       = "sta-recovery"
	secureRecoveryCookie = "__Host-sta-recovery"
	recoveryFor          = 10 * time.Minute // long enough to answer a second factor on the way
)

type recoveryProof struct {
	key    []byte
	secure bool
	now    func() time.Time
}

func newRecoveryProof(secure bool, now func() time.Time) *recoveryProof {
	key := make([]byte, sha256.Size)
	_, _ = rand.Read(key) // never fails: crypto/rand stops the program instead
	return &recoveryProof{key: key, secure: secure, now: now}
}

func (p *recoveryProof) name() string {
	if p.secure {
		return secureRecoveryCookie
	}
	return recoveryCookie
}

func (p *recoveryProof) sign(userID, expires string) string {
	mac := hmac.New(sha256.New, p.key)
	mac.Write([]byte(expires + "|" + userID))
	return hex.EncodeToString(mac.Sum(nil))
}

func (p *recoveryProof) set(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: p.name(), Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: p.secure, SameSite: http.SameSiteLaxMode,
	})
}

// keep records that the session t was opened by a reset link.
func (p *recoveryProof) keep(w http.ResponseWriter, t supa.Tokens) {
	claims, err := supa.ReadClaims(t.AccessToken)
	if err != nil || claims.Sub == "" {
		return // no account to tie it to: the form will ask for the current password
	}
	expires := strconv.FormatInt(p.now().Add(recoveryFor).Unix(), 10)
	p.set(w, expires+"."+p.sign(claims.Sub, expires), int(recoveryFor/time.Second))
}

// holds reports whether this browser has a live proof for this account.
func (p *recoveryProof) holds(r *http.Request, userID string) bool {
	c, err := r.Cookie(p.name())
	if err != nil || userID == "" {
		return false
	}
	expires, sig, ok := strings.Cut(c.Value, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(p.sign(userID, expires))) {
		return false
	}
	until, err := strconv.ParseInt(expires, 10, 64)
	return err == nil && p.now().Unix() < until
}

// clear drops the proof: the password is set, or the visitor signed out.
func (p *recoveryProof) clear(w http.ResponseWriter) { p.set(w, "", -1) }
