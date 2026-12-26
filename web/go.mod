module github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web

go 1.27

// 1.27.5 fixes six advisories that govulncheck traces into our own code (GO-2026-7037, 7038,
// 7039, 7049, 7051 and 7052) in net/http, mime/multipart and encoding/json: form parsing,
// JSON decoding and the outbound client. Earlier: 1.27.4 fixed GO-2026-6859, a MaxBytesReader
// header race in net/http that crashes the HTTP/1 server (internal/api and internal/web both
// wrap request bodies in it), and 1.27.3 fixed GO-2026-6809 in crypto/x509.
//
// This line is the whole Go stack's toolchain: CI reads it through `go-version-file`, so
// every branch's govulncheck fails until it moves. Bump it HERE, on the lowest branch that
// has a go.mod, and let the stacks inherit it; never a different value on two branches.
toolchain go1.27.5

require (
	// Approved by Gyasi 2026-11-26 (docs/IMAP-Go-Library-Security-Review.md). Pinned exactly as
	// its §5 binds it; imported by internal/api/fn/emailinbox only. Read §3 and §6 before any
	// bump: three open upstream bugs are covered by our own deadline and completeness guards,
	// and beta tags can change the API.
	github.com/emersion/go-imap/v2 v2.0.0-beta.10
	// Master commit 64ce5b8, read-only use behind internal/page only.
	// See docs/HTMLX-Library-Security-Review.md before changing it.
	github.com/mdigger/htmlx v1.0.2-0.20250724121124-64ce5b80543b
	// v0.64.0 fixes GO-2026-7051 in idna, which PaySiteName calls. (v0.62.0 fixed GO-2026-6860
	// and GO-2026-6866 in x/net/html.) Never go below it.
	golang.org/x/net v0.65.0
	// Two callers, so do not drop it if one goes: charsets for email-inbox's text parts
	// (ianaindex, htmlindex), and collation plus NFC folding for the public search port
	// and the hotel query normaliser. Already compiled in through x/net either way.
	golang.org/x/text v0.45.0
)

require (
	github.com/emersion/go-message v0.18.2 // indirect
	github.com/emersion/go-sasl v0.0.0-20241020182733-b788ff22d5a6 // indirect
	github.com/mdigger/wstat v1.0.0 // indirect
)
