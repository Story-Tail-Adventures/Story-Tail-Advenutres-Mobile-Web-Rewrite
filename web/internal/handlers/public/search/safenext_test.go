package search

import (
	"net/url"
	"strings"
	"testing"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/gate"
)

// A link's next is either a path on this site or it is not there at all, however the path is
// spelled. The check runs on what the browser is given, after "." and ".." are resolved.
func TestSafeNextRejectsDotSlashHost(t *testing.T) {
	for _, next := range []string{
		"/.//example.com",
		"/./\\example.com",
		"/%2e//example.com",
		"/x/..//example.com",
		"/x/%2E%2e//example.com/y?z",
		"/..//example.com",
		"/.///example.com",
	} {
		for name, href := range map[string]string{
			"JoinHref":  JoinHref(JoinLink{Next: next}),
			"LoginHref": LoginHref(next),
		} {
			u, err := url.Parse(href)
			if err != nil {
				t.Fatalf("%s(%q) = %q: %v", name, next, href, err)
			}
			got := u.Query().Get("next")
			if strings.HasPrefix(got, "//") || strings.HasPrefix(got, `/\`) {
				t.Errorf("%s(%q) carries next=%q, which leaves this site", name, next, got)
			}
			// One rule for the whole site: what a link carries is what the redirect accepts.
			if want := gate.SafeNext(next, ""); got != want {
				t.Errorf("%s(%q) carries next=%q, the redirect check says %q", name, next, got, want)
			}
		}
	}
}
