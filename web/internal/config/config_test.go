package config

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

var goodProd = map[string]string{
	"SITE_URL":                  "https://storytail-web.onrender.com",
	"SUPABASE_URL":              "https://abcdefghij.supabase.co",
	"SUPABASE_ANON_KEY":         newKey("publishable"),
	"SUPABASE_SERVICE_ROLE_KEY": newKey("secret"),
	"STA_CRON_SECRET":           hexSecret,
}

// hexSecret is 64 hex digits, as openssl rand -hex 32 prints. It is the SHA-256 of "test".
const hexSecret = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"

// newKey is a made-up Supabase key of the newer kind, in its shape: prefix, 22 characters, an
// underscore and 8 more.
func newKey(kind string) string {
	return "sb_" + kind + "_" + strings.Repeat("xY7-q", 5)[:22] + "_" + "Ab12Cd34"
}

func with(base map[string]string, kv ...string) map[string]string {
	out := make(map[string]string, len(base)+len(kv)/2)
	for k, v := range base {
		out[k] = v
	}
	for i := 0; i+1 < len(kv); i += 2 {
		out[kv[i]] = kv[i+1]
	}
	return out
}

// The fail-closed rule: an unset STA_ENV is production, so a deploy that forgot its
// variables refuses to start instead of opening the local-dev escape hatch.
func TestUnsetEnvIsProductionAndFailsClosed(t *testing.T) {
	c, err := Load(env(map[string]string{}))
	if err == nil {
		t.Fatal("empty environment loaded without error")
	}
	if c.Env != Production {
		t.Errorf("Env = %q, want production", c.Env)
	}
	for _, want := range []string{"SITE_URL", "SUPABASE_URL"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %s: %v", want, err)
		}
	}
	if c.AuthChecksDisabledForLocalDev() {
		t.Error("auth checks disabled in production")
	}
}

func TestGoodProduction(t *testing.T) {
	c, err := Load(env(with(goodProd, "SITE_URL", "https://storytail-web.onrender.com/")))
	if err != nil {
		t.Fatal(err)
	}
	if c.SiteURL != "https://storytail-web.onrender.com" {
		t.Errorf("SiteURL = %q, trailing slash not trimmed", c.SiteURL)
	}
	if c.Port != "8080" {
		t.Errorf("Port = %q, want 8080", c.Port)
	}
	if c.InquiryEmail != "" {
		t.Errorf("InquiryEmail = %q, production must not invent an address", c.InquiryEmail)
	}
	if !c.HotelSearchEnabled {
		t.Error("hotel search should default to on")
	}
	if c.GoogleAuthEnabled {
		t.Error("OAuth should default to off")
	}
}

func TestProductionRefuses(t *testing.T) {
	cases := map[string]map[string]string{
		"http site url":         with(goodProd, "SITE_URL", "http://storytail-web.onrender.com"),
		"site url with a path":  with(goodProd, "SITE_URL", "https://example.com/app"),
		"site url with a query": with(goodProd, "SITE_URL", "https://example.com?x=1"),
		"site url with a user":  with(goodProd, "SITE_URL", "https://me@example.com"),
		"not a url":             with(goodProd, "SITE_URL", "storytail"),
		"http supabase":         with(goodProd, "SUPABASE_URL", "http://abcdefghij.supabase.co"),
		"missing anon key":      with(goodProd, "SUPABASE_ANON_KEY", ""),
		"typo in STA_ENV":       with(goodProd, "STA_ENV", "prod"),
		"bad port":              with(goodProd, "PORT", "eighty"),
		"port out of range":     with(goodProd, "PORT", "70000"),
		"no service role key":   with(goodProd, "SUPABASE_SERVICE_ROLE_KEY", ""),
		"no cron secret":        with(goodProd, "STA_CRON_SECRET", ""),
		"short cron secret":     with(goodProd, "STA_CRON_SECRET", "placeholder"),
	}
	for name, m := range cases {
		if _, err := Load(env(m)); err == nil {
			t.Errorf("%s: loaded without error", name)
		}
	}
}

// Development runs without the backend secrets: every function then passes through.
func TestDevelopmentNeedsNoBackendSecrets(t *testing.T) {
	c, err := Load(env(map[string]string{"STA_ENV": "development"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.SupabaseServiceRoleKey != "" || c.CronSecret != "" {
		t.Error("backend secrets must not be invented")
	}
}

func TestDevelopmentDefaults(t *testing.T) {
	c, err := Load(env(map[string]string{"STA_ENV": "development", "PORT": "8181"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.SiteURL != "http://localhost:8181" {
		t.Errorf("SiteURL = %q", c.SiteURL)
	}
	if c.InquiryEmail != "gyasi@example.com" {
		t.Errorf("InquiryEmail = %q", c.InquiryEmail)
	}
	if !c.AuthChecksDisabledForLocalDev() {
		t.Error("dev with no Supabase should disable auth checks")
	}

	c, err = Load(env(map[string]string{
		"STA_ENV": "development", "SUPABASE_URL": "http://127.0.0.1:54321", "SUPABASE_ANON_KEY": "local",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if c.AuthChecksDisabledForLocalDev() {
		t.Error("dev with Supabase configured must keep auth checks on")
	}
}

func TestDevelopmentRefusesHalfASupabase(t *testing.T) {
	if _, err := Load(env(map[string]string{"STA_ENV": "development", "SUPABASE_URL": "http://127.0.0.1:54321"})); err == nil {
		t.Error("URL without key loaded")
	}
	if _, err := Load(env(map[string]string{"STA_ENV": "development", "SUPABASE_ANON_KEY": "local"})); err == nil {
		t.Error("key without URL loaded")
	}
}

func TestFlags(t *testing.T) {
	c, err := Load(env(with(goodProd,
		"AUTH_GOOGLE_ENABLED", "true", "HOTEL_SEARCH_ENABLED", "false")))
	if err != nil {
		t.Fatal(err)
	}
	if !c.GoogleAuthEnabled {
		t.Error(`AUTH_GOOGLE_ENABLED="true" not read`)
	}
	if c.HotelSearchEnabled {
		t.Error(`HOTEL_SEARCH_ENABLED="false" did not turn search off`)
	}

	c, err = Load(env(with(goodProd, "AUTH_GOOGLE_ENABLED", "TRUE")))
	if err != nil {
		t.Fatal(err)
	}
	if c.GoogleAuthEnabled {
		t.Error(`only the exact string "true" turns a provider on, as in env.ts`)
	}

	c, err = Load(env(with(goodProd, "HOTEL_SEARCH_ENABLED", "FALSE")))
	if err != nil || c.HotelSearchEnabled {
		t.Errorf(`HOTEL_SEARCH_ENABLED="FALSE": enabled=%v err=%v, want off`, c.HotelSearchEnabled, err)
	}
	// A typo must not leave a metered search running.
	for _, v := range []string{"off", "0", "no", "disabled", "flase"} {
		if _, err := Load(env(with(goodProd, "HOTEL_SEARCH_ENABLED", v))); err == nil {
			t.Errorf("HOTEL_SEARCH_ENABLED=%q loaded without error", v)
		}
	}
}

// Secrets must not reach a log line or a %v, whatever verb is used.
func TestSecretsNeverPrinted(t *testing.T) {
	c, err := Load(env(with(goodProd,
		"SUPABASE_ANON_KEY", newKey("publishable")+"SECRET1",
		"SERPAPI_API_KEY", "serp-SECRET-2",
		"STA_HOTEL_SEARCH_TOKEN", "token-SECRET-3",
		"STA_LEAD_FORM_KEY", "lead-SECRET-4",
		"SUPABASE_SERVICE_ROLE_KEY", newKey("secret")+"SECRET5",
		"STA_CRON_SECRET", "cron-SECRET-6-"+hexSecret)))
	if err != nil {
		t.Fatal(err)
	}

	var logged bytes.Buffer
	slog.New(slog.NewJSONHandler(&logged, nil)).Info("start", "config", c)
	asJSON, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}

	outputs := []string{
		logged.String(),
		string(asJSON),
		fmt.Sprintf("%v", c),
		fmt.Sprintf("%+v", c),
		fmt.Sprintf("%#v", c),
		fmt.Sprint(c),
		c.String(),
	}
	for _, out := range outputs {
		if strings.Contains(out, "SECRET") {
			t.Errorf("a secret was printed: %s", out)
		}
	}
	for _, set := range []string{`"serpapi_key_set":true`, `"service_role_key_set":true`, `"cron_secret_set":true`} {
		if !strings.Contains(logged.String(), set) {
			t.Errorf("log line should still say %s: %s", set, logged.String())
		}
	}
}

// THE VALUE THIS TEST EXISTS FOR is the first case: production booted on
// "https://<your-domain-or-onrender-host>" on 2026-11-26, straight out of the .env template,
// because url.Parse reports the angle brackets as a perfectly good Host. The service came up,
// served that text as the canonical link, as og:url, as the Sitemap line and in all 33 sitemap
// entries, and would have built every auth redirect from it. The only way to notice was to read
// robots.txt on the live site.
func TestProductionRefusesAPlaceholderHost(t *testing.T) {
	for _, bad := range []string{
		"https://<your-domain-or-onrender-host>",
		"https://<host>",
		"https://REPLACE-ME",    // no dot: cannot resolve
		"https://localhost",     // reserved, and not a public origin
		"https://example.com",   // RFC 2606, resolves nowhere
		"https://my host.com",   // a space is not a hostname
		"https://-leading.com",  // a label may not start with a hyphen
		"https://trailing-.com", // or end with one
	} {
		if _, err := Load(env(with(goodProd, "SITE_URL", bad))); err == nil {
			t.Errorf("SITE_URL %q was accepted in production", bad)
		}
	}
}

// And the real hosts still load, so the check above cannot be satisfied by refusing everything.
func TestProductionAcceptsRealHosts(t *testing.T) {
	for _, good := range []string{
		"https://story-tail-advenutres-mobile-web-rewrite.onrender.com",
		"https://storytailadventures.com",
		"https://adventures.story-tail.com",
		"https://a.co",
	} {
		if _, err := Load(env(with(goodProd, "SITE_URL", good))); err != nil {
			t.Errorf("SITE_URL %q was refused: %v", good, err)
		}
	}
}

// Development keeps its escape hatches: localhost has no dot and is reserved, and both are
// fine when STA_ENV says development.
func TestDevelopmentStillAllowsLocalhost(t *testing.T) {
	for _, ok := range []string{"http://localhost:8080", "http://127.0.0.1:8080"} {
		if _, err := Load(env(map[string]string{"STA_ENV": "development", "SITE_URL": ok})); err != nil {
			t.Errorf("SITE_URL %q was refused in development: %v", ok, err)
		}
	}
}

// ALLOWED_ORIGIN, EMAIL_SITE_URL and EMAIL_UNSUBSCRIBE_URL are read per request, not held in
// Config, so no startup check saw them. The exact string below is what production was serving
// in its Access-Control-Allow-Origin header while every page and probe looked healthy.
func TestProductionRefusesAPlaceholderInTheRequestTimeURLs(t *testing.T) {
	const placeholder = "https://<your-domain-or-onrender-host>"
	for _, tc := range []struct{ name, value string }{
		{"ALLOWED_ORIGIN", placeholder},
		{"EMAIL_SITE_URL", placeholder},
		{"EMAIL_UNSUBSCRIBE_URL", placeholder + "/functions/v1/email-unsubscribe"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Load(env(with(goodProd, tc.name, tc.value)))
			if err == nil {
				t.Fatalf("%s=%q loaded without error", tc.name, tc.value)
			}
			if !strings.Contains(err.Error(), tc.name) {
				t.Errorf("error does not name %s: %v", tc.name, err)
			}
		})
	}
}

// Each one is optional: an unset value keeps the behaviour it had before this check existed.
func TestRequestTimeURLsStayOptional(t *testing.T) {
	if _, err := Load(env(goodProd)); err != nil {
		t.Fatalf("a good production config was refused with all three unset: %v", err)
	}
}

func TestProductionAcceptsRealRequestTimeURLs(t *testing.T) {
	const host = "https://story-tail-advenutres-mobile-web-rewrite.onrender.com"
	_, err := Load(env(with(goodProd,
		"ALLOWED_ORIGIN", host,
		"EMAIL_SITE_URL", host+"/",
		"EMAIL_UNSUBSCRIBE_URL", host+"/functions/v1/email-unsubscribe",
	)))
	if err != nil {
		t.Fatalf("real hosts refused: %v", err)
	}
}

// "*" is not a leftover placeholder, but it is not an origin either, and edge.CORS copies
// ALLOWED_ORIGIN into the header verbatim. The scheme check refuses it, which is the answer
// we want: a wildcard CORS origin should be a decision, not a config value nobody noticed.
func TestProductionRefusesAWildcardAllowedOrigin(t *testing.T) {
	if _, err := Load(env(with(goodProd, "ALLOWED_ORIGIN", "*"))); err == nil {
		t.Fatal(`ALLOWED_ORIGIN="*" loaded without error`)
	}
}

// Development still runs against localhost and the local Supabase stack over http.
func TestDevelopmentAllowsLocalRequestTimeURLs(t *testing.T) {
	_, err := Load(env(map[string]string{
		"STA_ENV":               "development",
		"ALLOWED_ORIGIN":        "http://localhost:3000",
		"EMAIL_SITE_URL":        "http://localhost:8080",
		"EMAIL_UNSUBSCRIBE_URL": "http://localhost:54321/functions/v1/email-unsubscribe",
	}))
	if err != nil {
		t.Fatalf("development refused local URLs: %v", err)
	}
}

// legacyKey is a Supabase key of the older kind: a JWT whose role claim says what it may do.
// Built here, never copied from a project.
func legacyKey(role string) string {
	enc := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	return enc(`{"alg":"HS256","typ":"JWT"}`) + "." +
		enc(`{"iss":"supabase","ref":"abcdefghij","role":"`+role+`","iat":1,"exp":2}`) + "." + enc("signature")
}

// A deploy with its keys in each other's place, or one key pasted twice, must not start.
func TestProductionRefusesMixedUpSecrets(t *testing.T) {
	for name, c := range map[string]struct {
		kv   []string
		says string // the variable the error must name
		hide string // the value it must not show
	}{
		"one key in both slots":         {[]string{"SUPABASE_ANON_KEY", "sb_secret_abc123", "SUPABASE_SERVICE_ROLE_KEY", "sb_secret_abc123"}, "SUPABASE_ANON_KEY", "sb_secret_abc123"},
		"one legacy key in both slots":  {[]string{"SUPABASE_ANON_KEY", legacyKey("anon"), "SUPABASE_SERVICE_ROLE_KEY", legacyKey("anon")}, "SUPABASE_SERVICE_ROLE_KEY", legacyKey("anon")},
		"service key in the anon slot":  {[]string{"SUPABASE_ANON_KEY", legacyKey("service_role")}, "SUPABASE_ANON_KEY", legacyKey("service_role")},
		"anon key in the service slot":  {[]string{"SUPABASE_SERVICE_ROLE_KEY", legacyKey("anon")}, "SUPABASE_SERVICE_ROLE_KEY", legacyKey("anon")},
		"a user's token as service key": {[]string{"SUPABASE_SERVICE_ROLE_KEY", legacyKey("authenticated")}, "SUPABASE_SERVICE_ROLE_KEY", legacyKey("authenticated")},
		"new keys swapped":              {[]string{"SUPABASE_ANON_KEY", newKey("secret"), "SUPABASE_SERVICE_ROLE_KEY", newKey("publishable")}, "SUPABASE_SERVICE_ROLE_KEY", newKey("secret")},
		"secret key in the anon slot":   {[]string{"SUPABASE_ANON_KEY", newKey("secret") + "x"}, "SUPABASE_ANON_KEY", newKey("secret")},
		"publishable in service slot":   {[]string{"SUPABASE_SERVICE_ROLE_KEY", newKey("publishable") + "x"}, "SUPABASE_SERVICE_ROLE_KEY", newKey("publishable")},
		"anon key in brackets":          {[]string{"SUPABASE_ANON_KEY", "<your-anon-key>"}, "SUPABASE_ANON_KEY", "your-anon"},
		"anon key named":                {[]string{"SUPABASE_ANON_KEY", "your-anon-key"}, "SUPABASE_ANON_KEY", "your-anon"},
		"anon key changeme":             {[]string{"SUPABASE_ANON_KEY", "changeme"}, "SUPABASE_ANON_KEY", "changeme"},
		"service key in brackets":       {[]string{"SUPABASE_SERVICE_ROLE_KEY", "<service-role-key>"}, "SUPABASE_SERVICE_ROLE_KEY", "<service"},
		"service key changeme":          {[]string{"SUPABASE_SERVICE_ROLE_KEY", "changeme"}, "SUPABASE_SERVICE_ROLE_KEY", "changeme"},
		"prefix and a placeholder":      {[]string{"SUPABASE_SERVICE_ROLE_KEY", "sb_secret_" + "your-secret-key-goes-here-please"}, "SUPABASE_SERVICE_ROLE_KEY", "goes-here"},
		"prefix and brackets":           {[]string{"SUPABASE_ANON_KEY", "sb_publishable_<paste-the-rest-of-it-here>"}, "SUPABASE_ANON_KEY", "paste"},
		"prefix and x's":                {[]string{"SUPABASE_ANON_KEY", "sb_publishable_" + strings.Repeat("x", 31)}, "SUPABASE_ANON_KEY", "xxxx"},
		"prefix alone":                  {[]string{"SUPABASE_ANON_KEY", "sb_publishable_"}, "SUPABASE_ANON_KEY", "sb_publishable_\n"},
		"a cut-off key":                 {[]string{"SUPABASE_ANON_KEY", "sb_publishable_abc"}, "SUPABASE_ANON_KEY", "abc"},
		"three words and two dots":      {[]string{"SUPABASE_ANON_KEY", "one.two.three"}, "SUPABASE_ANON_KEY", "one.two"},
		"a token with no role":          {[]string{"SUPABASE_ANON_KEY", legacyKey("")}, "SUPABASE_ANON_KEY", legacyKey("")},
		"a token with no signature":     {[]string{"SUPABASE_ANON_KEY", strings.TrimSuffix(legacyKey("anon"), "c2lnbmF0dXJl")}, "SUPABASE_ANON_KEY", "eyJ"},
		"cron secret hex alphabet":      {[]string{"STA_CRON_SECRET", strings.Repeat("0123456789abcdef", 4)}, "STA_CRON_SECRET", "0123"},
		"cron secret hex, once started": {[]string{"STA_CRON_SECRET", strings.Repeat("456789ABCDEF0123", 2) + "4567"}, "STA_CRON_SECRET", "4567"},
		"cron secret counting up":       {[]string{"STA_CRON_SECRET", "0123456789abcdefghijklmnopqrstuvwxyz"}, "STA_CRON_SECRET", "0123"},
		"cron secret in brackets":       {[]string{"STA_CRON_SECRET", "<paste 32 or more random characters>"}, "STA_CRON_SECRET", "paste"},
		"cron secret with spaces":       {[]string{"STA_CRON_SECRET", hexSecret[:32] + " " + hexSecret[32:]}, "STA_CRON_SECRET", hexSecret[:32]},
		"cron secret is the anon key":   {[]string{"STA_CRON_SECRET", newKey("publishable")}, "SUPABASE_ANON_KEY", newKey("publishable")},
		"cron secret is the lead key":   {[]string{"STA_CRON_SECRET", hexSecret, "STA_LEAD_FORM_KEY", hexSecret}, "STA_LEAD_FORM_KEY", hexSecret},
		"cron secret is a mail secret":  {[]string{"STA_CRON_SECRET", hexSecret, "EMAIL_SMTP_PASSWORD", hexSecret}, "EMAIL_SMTP_PASSWORD", hexSecret},
		"cron secret of one letter":     {[]string{"STA_CRON_SECRET", strings.Repeat("a", 64)}, "STA_CRON_SECRET", "aaaaaaaa"},
		"cron secret of seven letters":  {[]string{"STA_CRON_SECRET", strings.Repeat("abcdefg", 8)}, "STA_CRON_SECRET", "abcdefg"},
		"cron secret changeme":          {[]string{"STA_CRON_SECRET", "ChangeMe-ChangeMe-ChangeMe-ChangeMe"}, "STA_CRON_SECRET", "ChangeMe"},
		"cron secret placeholder":       {[]string{"STA_CRON_SECRET", "placeholder-until-we-pick-a-real-one"}, "STA_CRON_SECRET", "until-we-pick"},
		"cron secret replace me":        {[]string{"STA_CRON_SECRET", "REPLACE_ME_0123456789abcdef0123456789"}, "STA_CRON_SECRET", "REPLACE_ME"},
		"cron secret your secret here":  {[]string{"STA_CRON_SECRET", "<your-cron-secret-32-characters-or-more>"}, "STA_CRON_SECRET", "your-cron"},
		"development on Render":         {[]string{"STA_ENV", "development", "RENDER", "true"}, "STA_ENV", hexSecret},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Load(env(with(goodProd, c.kv...)))
			if err == nil {
				t.Fatal("loaded without error")
			}
			if !strings.Contains(err.Error(), c.says) {
				t.Errorf("the error does not name %s: %v", c.says, err)
			}
			if strings.Contains(err.Error(), c.hide) {
				t.Error("the error shows the value")
			}
		})
	}
}

// The other half, and the more costly one to get wrong: a refusal here takes the site down.
func TestProductionAcceptsRealSecrets(t *testing.T) {
	for name, kv := range map[string][]string{
		"legacy keys":            {"SUPABASE_ANON_KEY", legacyKey("anon"), "SUPABASE_SERVICE_ROLE_KEY", legacyKey("service_role")},
		"new keys":               {"SUPABASE_ANON_KEY", "sb_publishable_" + strings.Repeat("xY7", 10), "SUPABASE_SERVICE_ROLE_KEY", "sb_secret_" + strings.Repeat("aB3", 10)},
		"one of each kind":       {"SUPABASE_ANON_KEY", newKey("publishable"), "SUPABASE_SERVICE_ROLE_KEY", legacyKey("service_role")},
		"one of each, other way": {"SUPABASE_ANON_KEY", legacyKey("anon"), "SUPABASE_SERVICE_ROLE_KEY", newKey("secret")},
		"hex cron secret (rand)": {"STA_CRON_SECRET", hexSecret},
		"short hex cron secret":  {"STA_CRON_SECRET", hexSecret[:32]},
		"base64 cron secret":     {"STA_CRON_SECRET", "n4bQgYhMfWWaL+qgxVrQFaO/TxsrC4Is0V1sFbDwCgg="},
		"on Render":              {"RENDER", "true"},
		"on Render, named":       {"RENDER", "true", "STA_ENV", "production"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Load(env(with(goodProd, kv...))); err != nil {
				t.Errorf("refused: %v", err)
			}
		})
	}
}

// The checks are production's. A laptop may run on whatever the local stack hands out.
func TestDevelopmentSkipsTheSecretChecks(t *testing.T) {
	if _, err := Load(env(map[string]string{
		"STA_ENV": "development", "SUPABASE_URL": "http://127.0.0.1:54321",
		"SUPABASE_ANON_KEY": "same", "SUPABASE_SERVICE_ROLE_KEY": "same", "STA_CRON_SECRET": "changeme",
	})); err != nil {
		t.Errorf("development refused local values: %v", err)
	}
}

// A startup error goes to the host's log. It names the variable and the shape wanted, never
// what was in it: somebody may have pasted a key into the wrong box.
func TestStartupErrorsNeverShowAValue(t *testing.T) {
	const pasted = "PASTED-by-mistake"
	for _, name := range []string{"STA_ENV", "PORT", "SITE_URL", "SUPABASE_URL", "SUPABASE_ANON_KEY",
		"SUPABASE_SERVICE_ROLE_KEY", "STA_CRON_SECRET", "ALLOWED_ORIGIN", "EMAIL_SITE_URL",
		"EMAIL_UNSUBSCRIBE_URL", "HOTEL_SEARCH_ENABLED"} {
		for _, shape := range []string{"%s", "https://%s", "http://%s.co", "ftp://%s", "https://a b/%s", "https://u:%s@a.co", "https://a.co/%%zz%s", "https://%s_.co", "https://a.co:%s", "%%%s"} {
			v := fmt.Sprintf(shape, pasted)
			_, err := Load(env(with(goodProd, name, v)))
			if err == nil {
				// A link may carry a user name, and 32 mixed characters are a secret whatever
				// they spell. Neither is an error, so there is nothing to show.
				if name == "EMAIL_UNSUBSCRIBE_URL" || (name == "STA_CRON_SECRET" && len(v) >= minCronSecret) {
					continue
				}
				t.Errorf("%s=%s loaded", name, v)
				continue
			}
			if !strings.Contains(err.Error(), name) {
				t.Errorf("%s=%s: the error does not name it: %v", name, v, err)
			}
			if strings.Contains(strings.ToLower(err.Error()), "pasted") {
				t.Errorf("%s: the error shows the value: %v", name, err)
			}
		}
	}
}
