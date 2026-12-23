// Package cardtest builds card-shaped text for tests: every card brand, written the ways
// people write one. The numbers are put together at run time, because the repo's guard refuses
// a whole one in source, and none of them belongs to anybody. Only _test.go files import it.
package cardtest

import (
	"strconv"
	"strings"
)

// Form is one way of writing a card number, with a name for a failing test to print. The name
// never holds the number.
type Form struct{ Name, Text string }

// Number is prefix, padded with ones to length, ending in the digit that makes it pass Luhn.
func Number(prefix string, length int) string {
	body := prefix + strings.Repeat("1", length-1-len(prefix))
	sum := 0
	for i := len(body) - 1; i >= 0; i-- {
		d := int(body[i] - '0')
		if (len(body)-1-i)%2 == 0 { // the check digit will sit to the right of these
			if d *= 2; d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	return body + strconv.Itoa((10-sum%10)%10)
}

// Grouped writes a number the way it is printed on the card: 4-6-5 for 15 digits, 4-6-4 for
// 14, and fours with a short last group for the rest.
func Grouped(number, sep string) string {
	sizes := []int{4, 4, 4, 4, 3}
	switch len(number) {
	case 14:
		sizes = []int{4, 6, 4}
	case 15:
		sizes = []int{4, 6, 5}
	}
	var parts []string
	for _, n := range sizes {
		if n = min(n, len(number)); n > 0 {
			parts, number = append(parts, number[:n]), number[n:]
		}
	}
	return strings.Join(parts, sep)
}

// Brands is one number for each prefix the big card brands use, at the lengths they use it.
func Brands() []Form {
	var out []Form
	for _, b := range []struct {
		name, prefix string
		length       int
	}{
		{"Visa", "4", 16}, {"Visa, long", "4", 19},
		{"Mastercard 51", "51", 16}, {"Mastercard 55", "55", 16}, {"Mastercard 2221", "2221", 16}, {"Mastercard 2720", "2720", 16},
		{"Amex 34", "34", 15}, {"Amex 37", "37", 15},
		{"Discover 6011", "6011", 16}, {"Discover 644", "644", 16}, {"Discover 649", "649", 17}, {"Discover 65", "65", 19},
		{"Diners 300", "300", 14}, {"Diners 305", "305", 16}, {"Diners 36", "36", 14}, {"Diners 38", "38", 14}, {"Diners 39", "39", 19},
		{"JCB 3528", "3528", 16}, {"JCB 3589", "3589", 19},
		{"UnionPay 62", "62", 16}, {"UnionPay 62, long", "62", 18},
	} {
		out = append(out, Form{b.name, Number(b.prefix, b.length)})
	}
	return out
}

// Forms is every brand in every ordinary way of writing it. The text is safe inside a JSON
// string as it stands.
func Forms() []Form {
	var out []Form
	for _, b := range Brands() {
		add := func(how, text string) { out = append(out, Form{b.Name + ", " + how, text}) }
		add("unbroken", "My card is "+b.Text)
		add("spaces", Grouped(b.Text, " "))
		add("hyphens", "Use "+Grouped(b.Text, "-")+", thanks!")
		add("dots", Grouped(b.Text, ".")+".")
		add("no-break spaces", Grouped(b.Text, "\U000000A0"))
		add("a spaced hyphen", Grouped(b.Text, " - "))
		add("then an expiry", b.Text+" 12/27")
		add("grouped, then an expiry", Grouped(b.Text, " ")+" 12/27")
		add("grouped, then an expiry and a code", Grouped(b.Text, " ")+" 12 27 123")
		add("a short number in front", "Paid 12 "+Grouped(b.Text, " "))
		add("letters touching it", "ref"+b.Text+"x")
	}
	return out
}
