package client_test

import (
	"net/http"
	"strings"
	"testing"
)

// Screen 2.5.8, Connected accounts.

func TestConnectedShowsWhichProviderSignedYouIn(t *testing.T) {
	hn := newHarness(t)
	hn.f.rows("account", map[string]any{"auth_provider": "google"})
	rec := hn.signedIn().get("/account/connected")

	has(t, rec, "Connected accounts", "How you sign in.",
		"Google", ">Connected<", ">Unlink<",
		// Signed in through a provider, so there is no password on this account.
		esc("You sign in through the provider above"),
		esc("Unlinking never deletes anything."))
	hasNot(t, rec, esc("You sign in with an email address and password."), ">Not connected<")
}

// auth_provider keeps an unused apple value (Data-Model §5.1). If a stored account ever carries
// it, both screens still draw, and neither names a provider the app does not offer.
func TestAStoredAppleAccountStillRendersWithNeutralWording(t *testing.T) {
	hn := newHarness(t)
	hn.f.rows("account", map[string]any{"auth_provider": "apple"})
	c := hn.signedIn()
	for _, path := range []string{"/account/connected", "/account/security"} {
		rec := c.get(path)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s = %d", path, rec.Code)
		}
		has(t, rec, esc("You sign in with another account, so there is no password here to change."))
		hasNot(t, rec, "Apple", "with apple", esc("the provider above"), esc("You sign in with an email address"))
	}
	// Google is still the one row, and it is not the account they use.
	has(t, c.get("/account/connected"), "Google", ">Not connected<")
}

func TestAnEmailAccountIsToldWhatLinkingWouldBuy(t *testing.T) {
	hn := newHarness(t)
	hn.f.rows("account", map[string]any{"auth_provider": "email"})
	rec := hn.signedIn().get("/account/connected")
	has(t, rec, esc("You sign in with an email address and password."), ">Link<")
	// ">Unlink<" rather than "Unlink": the safety note contains the word "Unlinking".
	hasNot(t, rec, ">Unlink<", ">Connected<")
}

// A FAILED read is not the same as "no provider". Telling somebody who signs in with Google
// that they are not connected is worse than saying nothing about it.
func TestAFailedProviderReadDoesNotClaimNothingIsConnected(t *testing.T) {
	hn := newHarness(t)
	hn.f.failTable("account")
	rec := hn.signedIn().get("/account/connected")
	// The rows still draw, because the page is about how sign-in works — but nothing says
	// "Connected", and the note is the one that is true either way.
	has(t, rec, "Google", esc("You sign in with an email address and password."))
	hasNot(t, rec, ">Unlink<", ">Connected<")
}

// The artboard adds a Facebook row marked "Not connected · available", and Apple was ruled out
// on 2026-12-23. A provider the app does not offer must not be drawn.
func TestOnlyTheProvidersWeOfferAreDrawn(t *testing.T) {
	hn := newHarness(t)
	body := hn.signedIn().get("/account/connected").Body.String()
	for _, never := range []string{"Apple", "Facebook", "Twitter", "GitHub"} {
		if strings.Contains(body, never) {
			t.Errorf("the page offers %s, which the app does not", never)
		}
	}
}

// Both actions are disabled, with the reason on them: linking needs linkIdentity and a
// re-authentication story, and a button that silently does nothing is worse than one that
// says why.
func TestNeitherActionPretendsToWork(t *testing.T) {
	hn := newHarness(t)
	hn.f.rows("account", map[string]any{"auth_provider": "google"})
	body := hn.signedIn().get("/account/connected").Body.String()
	for _, slot := range formSlots(body) {
		f := readForm(t, body, slot)
		for _, b := range f.submits {
			t.Errorf("form %q offers a submit %q; nothing on 2.5.8 can be submitted", slot, b.value)
		}
	}
	// Twice per provider, inside the list: a disabled button has pointer-events: none, so
	// the wrapping span carries the same title and the reason still shows on hover. Scoped
	// to the list because the shell's own chrome uses the same sentence.
	list := body
	if i := strings.Index(list, `<ul class="cl-providers">`); i >= 0 {
		list = list[i:]
		if j := strings.Index(list, "</ul>"); j >= 0 {
			list = list[:j]
		}
	}
	if got := strings.Count(list, "Coming with the next release"); got != 2 {
		t.Errorf("the reason appears %d times in the list, want one per button and one per wrapper", got)
	}
}
