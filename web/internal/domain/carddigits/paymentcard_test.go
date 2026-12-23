package carddigits

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/Story-Tail-Adventures/Story-Tail-Advenutres-Mobile-Web-Rewrite/web/internal/domain/carddigits/cardtest"
)

func TestLooksLikePaymentCardFindsEveryOrdinaryForm(t *testing.T) {
	for _, f := range cardtest.Forms() {
		if !LooksLikePaymentCard(f.Text) {
			t.Errorf("%s was let through", f.Name)
		}
	}
}

// Luhn-valid numbers that are not a card: no brand starts that way, the length is wrong for the
// brand, or the groups are not how a card is written.
func TestLooksLikePaymentCardLeavesOtherNumbers(t *testing.T) {
	visa := cardtest.Number("4", 16)
	for name, text := range map[string]string{
		"no brand":                   cardtest.Number("1", 16),
		"a brand's near miss, 2721":  cardtest.Number("2721", 16),
		"a brand's near miss, 2220":  cardtest.Number("2220", 16),
		"a brand's near miss, 56":    cardtest.Number("56", 16),
		"a brand's near miss, 643":   cardtest.Number("643", 16),
		"a brand's near miss, 306":   cardtest.Number("306", 16),
		"a brand's near miss, 3590":  cardtest.Number("3590", 16),
		"Visa's prefix, 13 digits":   cardtest.Number("4", 13),
		"Visa's prefix, 17 digits":   cardtest.Number("4", 17),
		"Amex's prefix, 16 digits":   cardtest.Number("37", 16),
		"groups of a phone number":   visa[:3] + "-" + visa[3:6] + "-" + visa[6:10] + " " + visa[10:13] + "-" + visa[13:],
		"groups of a date and times": visa[:4] + "-" + visa[4:6] + "-" + visa[6:8] + " " + visa[8:10] + "." + visa[10:12] + " " + visa[12:],
		"four groups out of order":   visa[:2] + " " + visa[2:6] + " " + visa[6:10] + " " + visa[10:14] + " " + visa[14:],
		"fails Luhn":                 visa[:15] + string('0'+(visa[15]-'0'+1)%10),
		"nothing":                    "",
	} {
		if LooksLikePaymentCard(text) {
			t.Errorf("%s: taken for a card", name)
		}
	}
}

// travelText makes the numbers people really send about a trip. seen is called with each one.
func travelText(rng *rand.Rand, trials int, seen func(category, text string)) {
	digits := func(n int) string {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte('0' + rng.Intn(10))
		}
		return string(b)
	}
	day := func() (int, int) { return 1 + rng.Intn(12), 1 + rng.Intn(21) }
	phone := func() string { return digits(3) + "-" + digits(3) + "-" + digits(4) }
	for _, g := range []struct {
		name string
		gen  func() string
	}{
		{"13 digit e-ticket number", func() string { return "Ticket " + digits(13) }},
		{"14 digit itinerary number", func() string { return "Itinerary " + digits(14) }},
		{supplierReference, func() string { return "Ref " + digits(16) }},
		{"10 digit confirmation", func() string { return "Conf " + digits(10) }},
		{"two phone numbers with a word between", func() string { return "Call " + phone() + " or " + phone() }},
		{"two phone numbers on one line", func() string { return phone() + " " + phone() }},
		{"phone with country code and extension", func() string {
			return "+1 " + digits(3) + " " + digits(3) + " " + digits(4) + " " + digits(4)
		}},
		{"date range, month first", func() string {
			m, d := day()
			return fmt.Sprintf("We sail %02d-%02d-2026 - %02d-%02d-2026", m, d, m, d+7)
		}},
		{"date range, year first", func() string {
			m, d := day()
			return fmt.Sprintf("We sail 2026-%02d-%02d - 2026-%02d-%02d", m, d, m, d+7)
		}},
		{"date range with dots", func() string {
			m, d := day()
			return fmt.Sprintf("%02d.%02d.2026 - %02d.%02d.2026", d, m, d+7, m)
		}},
		{"date and flight times", func() string {
			m, d := day()
			return fmt.Sprintf("%02d-%02d-2026 %02d.%02d - %02d.%02d", m, d, rng.Intn(24), rng.Intn(60), rng.Intn(24), rng.Intn(60))
		}},
		{"date range with slashes", func() string {
			m, d := day()
			return fmt.Sprintf("%02d/%02d/2026 - %02d/%02d/2026", m, d, m, d+7)
		}},
		{"two prices and a date", func() string {
			m, d := day()
			return fmt.Sprintf("%d.%s %d.%s %02d-%02d-2026", 1+rng.Intn(9), digits(3), 1+rng.Intn(9), digits(3), m, d)
		}},
	} {
		for i := 0; i < trials; i++ {
			seen(g.name, g.gen())
		}
	}
}

const supplierReference = "16 digit supplier reference"

// An honest message must go through. A 16 digit reference is the one that can really look like
// a card: about one in forty does.
func TestLooksLikePaymentCardRarelyRefusesTravelText(t *testing.T) {
	const trials = 20000
	strict, loose := map[string]int{}, map[string]int{}
	var order []string
	travelText(rand.New(rand.NewSource(20261222)), trials, func(category, text string) {
		if _, known := strict[category]; !known {
			strict[category] = 0
			order = append(order, category)
		}
		if LooksLikePaymentCard(text) {
			strict[category]++
		}
		if HasCardNumber(text) {
			loose[category]++
		}
	})
	for _, category := range order {
		rate := 100 * float64(strict[category]) / trials
		t.Logf("%-40s strict %5.2f%%   loose %5.2f%%", category, rate, 100*float64(loose[category])/trials)
		limit := 1.0
		if category == supplierReference {
			limit = 3.0
		}
		if rate >= limit {
			t.Errorf("%s: %.2f%% refused, want under %.0f%%", category, rate, limit)
		}
	}
}

// Whatever is refused would also have been masked: the strict rule only ever narrows.
func TestStrictImpliesLoose(t *testing.T) {
	check := func(text string) bool {
		strict := LooksLikePaymentCard(text)
		if strict && !HasCardNumber(text) {
			t.Fatalf("refused but not masked: a text of %d bytes", len(text))
		}
		return strict
	}
	for _, f := range cardtest.Forms() {
		check(f.Text)
	}
	rng := rand.New(rand.NewSource(1))
	travelText(rng, 2000, func(_, text string) { check(text) })

	// Card pieces, stray digits and every separator, inside the class and outside it.
	brands := cardtest.Brands()
	seps := []string{"", " ", "  ", "   ", "    ", "-", ".", " - ", "\U000000A0", "\U00002009", "\U0000202F", "\n", "\t", "/", ",", "x", "\U0000200B"}
	hits := 0
	for i := 0; i < 50000; i++ {
		var b strings.Builder
		for j := rng.Intn(4); j >= 0; j-- {
			n := brands[rng.Intn(len(brands))].Text
			if rng.Intn(3) == 0 {
				n = n[:1+rng.Intn(len(n))]
			}
			if rng.Intn(2) == 0 {
				n = cardtest.Grouped(n, seps[rng.Intn(len(seps))])
			}
			b.WriteString(n + seps[rng.Intn(len(seps))])
		}
		if check(b.String()) {
			hits++
		}
	}
	if hits < 1000 {
		t.Errorf("only %d of the texts were refused, so this proved little", hits)
	}
}
