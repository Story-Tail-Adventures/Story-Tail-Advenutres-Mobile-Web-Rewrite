package onboardingcompanions

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/api/apitest"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/js"
	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/problem"
)

func TestMethodIsCheckedFirst(t *testing.T) {
	_, err := Func(nil, httptest.NewRequest("GET", "/functions/v1/onboarding-companions", nil))
	if p, ok := problem.As(err); !ok || p.Status != 400 || p.Detail != "Use POST." {
		t.Fatalf("err = %v", err)
	}
}

func obj(t *testing.T, s string) js.Value {
	t.Helper()
	v, err := js.ParseObject([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func wantProblem(t *testing.T, label string, err error, status int, detail string) {
	t.Helper()
	if p, ok := problem.As(err); !ok || p.Status != status || p.Detail != detail {
		t.Errorf("%s: err = %v, want %d %q", label, err, status, detail)
	}
}

func TestParseAction(t *testing.T) {
	for body, want := range map[string]string{
		`{}`: "add", `{"action":null}`: "add", `{"action":"  "}`: "add", `{"action":" edit "}`: "edit",
		`{"action":"remove"}`: "remove", `{"action":"none"}`: "none", `{"action":"Delete"}`: "Delete",
	} {
		got, err := parseAction(obj(t, body))
		if err != nil || got != want {
			t.Errorf("%s: %q %v", body, got, err)
		}
	}
	_, err := parseAction(obj(t, `{"action":1}`))
	wantProblem(t, "number", err, 400, "action must be a string or null.")
}

func TestRequireID(t *testing.T) {
	const id = "0195a2c0-1a00-7000-8000-000000000013"
	for body, want := range map[string]string{
		`{}`:                   "This action needs the companion's id.",
		`{"id":null}`:          "This action needs the companion's id.",
		`{"id":"   "}`:         "This action needs the companion's id.",
		`{"id":"abc"}`:         "That is not a companion id.",
		`{"id":"` + id + `x"}`: "That is not a companion id.",
		`{"id":7}`:             "id must be a string or null.",
	} {
		_, err := requireID(obj(t, body))
		wantProblem(t, body, err, 400, want)
	}
	got, err := requireID(obj(t, `{"id":" `+id+` "}`))
	if err != nil || got != id {
		t.Errorf("%q %v", got, err)
	}
}

func TestParseCompanionRefusals(t *testing.T) {
	long := func(n int) string { return strings.Repeat("a", n) }
	cases := map[string]string{
		`{}`:                                                "A companion needs a first and a last name.",
		`{"firstName":"Sam"}`:                               "A companion needs a first and a last name.",
		`{"firstName":" ","lastName":"Lee"}`:                "A companion needs a first and a last name.",
		`{"firstName":1,"lastName":"Lee"}`:                  "firstName must be a string or null.",
		`{"firstName":"Sam","lastName":false}`:              "lastName must be a string or null.",
		`{"firstName":"` + long(81) + `","lastName":"Lee"}`: "A name is at most 80 characters.",
		`{"firstName":"Sam","lastName":"` + long(81) + `"}`: "A name is at most 80 characters.",
		`{"firstName":"Sam","lastName":"Lee","relationship":"` + long(41) + `"}`: "A relationship is at most 40 characters.",
		`{"firstName":"Sam","lastName":"Lee","relationship":[]}`:                 "relationship must be a string or null.",
		`{"firstName":"Sam","lastName":"Lee","passportNumber":null}`:             "Passport numbers are not accepted yet \U00002014 send only passportExpiry and passportCountry.",
		`{"firstName":"Sam","lastName":"Lee","dateOfBirth":"2001-13-01"}`:        "dateOfBirth is not a real date.",
		`{"firstName":"Sam","lastName":"Lee","passportExpiry":"tomorrow"}`:       "passportExpiry must be a date in YYYY-MM-DD form.",
		`{"firstName":"Sam","lastName":"Lee","passportCountry":"U"}`:             "passportCountry must be a two-letter country code.",
		// Order: the passport number is refused before the dates are read.
		`{"firstName":"Sam","lastName":"Lee","passportNumber":"1","dateOfBirth":"x"}`: "Passport numbers are not accepted yet \U00002014 send only passportExpiry and passportCountry.",
	}
	for body, want := range cases {
		_, err := parseCompanion(obj(t, body), "now")
		wantProblem(t, body, err, 400, want)
	}
}

// A full replace: every column is written, absent ones as null.
func TestParseCompanionRow(t *testing.T) {
	row, err := parseCompanion(obj(t, `{"firstName":" Sam ","lastName":"Lee","passportCountry":"gb","dateOfBirth":"2012-02-29"}`), "2026-11-06T00:00:00.000Z")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := js.Marshal(row.object())
	want := `{"first_name":"Sam","last_name":"Lee","relationship":null,"date_of_birth":"2012-02-29","passport_expiry":null,"passport_country":"GB","updated_at":"2026-11-06T00:00:00.000Z"}`
	if string(b) != want {
		t.Errorf("\n got %s\nwant %s", b, want)
	}
	if got := strings.Join(rowFields, ","); got != "date_of_birth,first_name,last_name,passport_country,passport_expiry,relationship,updated_at" {
		t.Errorf("fields %s", got)
	}
}

func TestRemoveCompanionNotOwnedIs404AndWritesNoAudit(t *testing.T) {
	const id = "0195a2c0-1a00-7000-8000-000000000013"
	now := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name, read, changed string
		status              int
		patches, audits     int
	}{
		{"not on their list, theirs or nobody's", `[]`, `[]`, 404, 0, 0},
		{"theirs", `[{"id":"` + id + `","archived_at":null}]`, `[{"id":"` + id + `"}]`, 200, 1, 1},
		{"theirs, already removed", `[{"id":"` + id + `","archived_at":"2026-11-05T00:00:00Z"}]`, `[]`, 200, 0, 0},
		{"removed in another tab a moment ago", `[{"id":"` + id + `","archived_at":null}]`, `[]`, 200, 1, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			patches, audits := 0, 0
			d, _ := apitest.SignedInClient(t, now, func(w http.ResponseWriter, call apitest.Call) {
				if call.Table == "companion" && (call.Query.Get("id") != "eq."+id || call.Query.Get("client_id") != "eq."+apitest.ClientID) {
					t.Errorf("%s companion without both ids: %v", call.Method, call.Query)
				}
				switch {
				case call.Is("GET", "companion"):
					_, _ = io.WriteString(w, c.read)
				case call.Is("PATCH", "companion"):
					patches++
					_, _ = io.WriteString(w, c.changed)
				case call.Is("POST", "audit_event"):
					audits++
					w.WriteHeader(http.StatusCreated)
				default:
					t.Errorf("unexpected %s %s", call.Method, call.Table)
				}
			})
			_, err := apitest.Post(Func, d, `{"action":"remove","id":"`+id+`"}`)
			if c.status == 200 && err != nil {
				t.Errorf("got %v", err)
			}
			if c.status == 404 {
				wantProblem(t, c.name, err, 404, "That companion is not on your list.")
			}
			if patches != c.patches || audits != c.audits {
				t.Errorf("%d updates and %d audit rows, want %d and %d", patches, audits, c.patches, c.audits)
			}
		})
	}
}
