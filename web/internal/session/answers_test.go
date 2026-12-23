package session

import (
	"context"
	"testing"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/supa"
)

func signedIn(userID, token string) context.Context {
	return WithState(context.Background(), State{SignedIn: true, User: supa.User{ID: userID}, AccessToken: token})
}

func TestVerifiedOnlyForThisRequestsOwnToken(t *testing.T) {
	if id, ok := Verified(signedIn("u-1", "tok"), "tok"); !ok || id != "u-1" {
		t.Errorf("the gate's own answer = %q %v", id, ok)
	}
	old := signedIn("u-1", "tok")
	old.Value(answersKey{}).(*answers).at = time.Now().Add(-answersGoodFor - time.Millisecond)
	for name, c := range map[string]struct {
		ctx   context.Context
		token string
	}{
		"no gate":                {context.Background(), "tok"},
		"another token":          {signedIn("u-1", "tok"), "tok2"},
		"no token":               {signedIn("u-1", ""), ""},
		"no user id":             {signedIn("", "tok"), "tok"},
		"signed out":             {WithState(context.Background(), State{User: supa.User{ID: "u-1"}, AccessToken: "tok"}), "tok"},
		"auth unavailable":       {WithState(context.Background(), State{Unavailable: true, AccessToken: "tok"}), "tok"},
		"an answer that is old":  {old, "tok"},
		"signed out over signed": {WithState(signedIn("u-1", "tok"), State{}), "tok"},
	} {
		if id, ok := Verified(c.ctx, c.token); ok || id != "" {
			t.Errorf("%s: %q %v, want nothing", name, id, ok)
		}
	}
}

func TestOwnIsForTheSameVisitorAndOnce(t *testing.T) {
	mine := Own{AccountID: "u-1", ID: "pu-1", Role: "client"}

	ctx := signedIn("u-1", "tok")
	KeepOwn(ctx, "tok", mine)
	if o := TakeOwn(ctx, "other"); o != nil {
		t.Errorf("another token took %+v", o)
	}
	if o := TakeOwn(signedIn("u-1", "tok"), "tok"); o != nil {
		t.Errorf("another request took %+v", o)
	}
	if o := TakeOwn(ctx, "tok"); o == nil || o.ID != "pu-1" {
		t.Errorf("took %+v", o)
	}
	if o := TakeOwn(ctx, "tok"); o != nil {
		t.Errorf("a second function took %+v; the first may have changed it", o)
	}

	for name, o := range map[string]Own{
		"somebody else's row": {AccountID: "u-2", ID: "pu-2", Role: "agent"},
		"no account":          {ID: "pu-1", Role: "client"},
		"no id":               {AccountID: "u-1", Role: "client"},
		"no role":             {AccountID: "u-1", ID: "pu-1"},
	} {
		KeepOwn(ctx, "tok", o)
		if got := TakeOwn(ctx, "tok"); got != nil {
			t.Errorf("%s was kept: %+v", name, got)
		}
	}
	KeepOwn(ctx, "other", mine)
	if o := TakeOwn(ctx, "tok"); o != nil {
		t.Errorf("kept a row read with another token: %+v", o)
	}
	KeepOwn(context.Background(), "tok", mine) // no gate: nothing to keep it on, and no panic
}
