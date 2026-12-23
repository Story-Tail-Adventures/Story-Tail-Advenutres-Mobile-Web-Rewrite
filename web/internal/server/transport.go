package server

import "net/http"

// idleSupabaseConns is how many finished connections to Supabase are kept for the next read.
// Go keeps 2 per host, but one page sends up to eight reads at once, so most of them had to
// connect (and shake hands) again on the next page.
const idleSupabaseConns = 32

// supabaseTransport is the one connection pool every Supabase client in the server shares. It
// is Go's default with more idle connections kept; every other setting stays as it was. A
// test that puts its own transport in http.DefaultTransport gets that one, untouched.
func supabaseTransport() http.RoundTripper {
	def, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return http.DefaultTransport
	}
	t := def.Clone()
	t.MaxIdleConnsPerHost = idleSupabaseConns
	return t
}
