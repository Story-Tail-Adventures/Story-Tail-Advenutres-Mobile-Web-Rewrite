// Package carddigits ports supabase/functions/_shared/cardDigits.ts: the rules for finding a
// card number in free text (Data-Model §18, CLAUDE.md rule 1).
//
// THE LOOSE RULE (FindCardSpans, HasCardNumber, MaskCardNumbers) is any run of digit groups that
// joins to 13 to 19 digits and passes Luhn. It errs toward hiding more. The maskers use it (push,
// email and emailed replies), and so do the guards on short fields where a long number has no
// business being: pay links and leads. Twins: the Deno original, web/lib/trips/payLink.ts, SQL
// public.text_has_card_digits, and maskCardNumbers in
// mobile/shared/.../domain/agent/AgentNotifications.kt.
//
// THE STRICT RULE (LooksLikePaymentCard) also wants a real card brand's prefix and length, and
// the digits grouped the way a card is written. Refusing a whole message is a bigger step than
// hiding a few digits, and by chance the loose rule fits one ticket number in ten and more dates
// and phone numbers than that. So messages, internal notes and the automatic reply are refused
// by this one. Everything it finds the loose rule finds too, so nothing is refused that would
// not have been masked. It has NO twin in SQL or Kotlin yet: only Go refuses by it.
//
// NEITHER RULE sees a number broken up by a line break, a tab, a slash or an invisible
// character, or written in full-width digits. Widening the separators has to happen in every
// twin at once.
package carddigits

import (
	"regexp"
	"strconv"
)

// digitRun is ASCII digit groups joined by up to three spaces, dots, dashes, or no-break,
// thin or narrow no-break spaces (U+00A0, U+2009, U+202F): the ways people write a card
// number. Letters, underscores and other punctuation end a run but never hide one. ASCII
// digits only, like the SQL twin, so the two can never disagree.
var (
	digitRun = regexp.MustCompile("[0-9]+(?:[ .\U000000A0\U00002009\U0000202F-]{1,3}[0-9]+)*")
	group    = regexp.MustCompile("[0-9]+")
)

// LuhnValid reports whether an all-digit string passes the Luhn check.
func LuhnValid(digits string) bool {
	total := 0
	double := false
	for i := len(digits) - 1; i >= 0; i-- {
		d := int(digits[i]) - '0'
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		total += d
		double = !double
	}
	return total%10 == 0
}

// Span is a card number found in text: its byte offsets, and its digits with the separators
// taken out. (The Deno version kept UTF-16 offsets; offsets only ever slice the same string,
// so bytes are the Go equivalent.)
type Span struct {
	Start, End int
	Digits     string
}

// digitGroup is one unbroken stretch of digits and where it sits in the text.
type digitGroup struct {
	start, end int
	digits     string
}

// runs splits the text into runs, each one its digit groups in order.
func runs(text string) [][]digitGroup {
	var out [][]digitGroup
	for _, run := range digitRun.FindAllStringIndex(text, -1) {
		var groups []digitGroup
		for _, m := range group.FindAllStringIndex(text[run[0]:run[1]], -1) {
			start, end := run[0]+m[0], run[0]+m[1]
			groups = append(groups, digitGroup{start, end, text[start:end]})
		}
		out = append(out, groups)
	}
	return out
}

// FindCardSpans returns every span of whole digit groups in a run that joins to 13 to 19
// digits passing Luhn. Every starting group is tried, so a short number in front ("Paid 12
// 4111...") cannot swallow the card. From each start the longest such span wins (it errs
// toward hiding more), and the search goes on after it, so spans never overlap.
func FindCardSpans(text string) []Span {
	var spans []Span
	for _, groups := range runs(text) {
		for i := 0; i < len(groups); {
			digits := ""
			best := -1
			bestDigits := ""
			for j := i; j < len(groups); j++ {
				digits += groups[j].digits
				if len(digits) > 19 {
					break
				}
				if len(digits) >= 13 && LuhnValid(digits) {
					best = j
					bestDigits = digits
				}
			}
			if best < 0 {
				i++
				continue
			}
			spans = append(spans, Span{Start: groups[i].start, End: groups[best].end, Digits: bestDigits})
			i = best + 1
		}
	}
	return spans
}

// LooksLikePaymentCard reports whether the text holds a number that is very likely a payment
// card: a span the loose rule could find, starting like a card brand, as long as that brand's
// numbers are, and written in one piece or in a card's groups. Every span is looked at, not just
// the longest, so an expiry date or a security code typed after the number cannot hide it.
func LooksLikePaymentCard(text string) bool {
	for _, groups := range runs(text) {
		for i := range groups {
			digits, layout := "", ""
			for j := i; j < len(groups); j++ {
				digits += groups[j].digits
				if len(digits) > 19 {
					break
				}
				layout += strconv.Itoa(len(groups[j].digits))
				if len(digits) >= 13 && (j == i || cardLayouts[layout]) && brandFits(digits) && LuhnValid(digits) {
					return true
				}
			}
		}
	}
	return false
}

// cardLayouts is how a card number is grouped on the card and by people copying it, as the
// size of each group in order.
var cardLayouts = map[string]bool{
	"4444": true, "44441": true, "44442": true, "44443": true, // most cards, and the long ones
	"465": true, // Amex
	"464": true, // Diners
}

// brandFits reports whether the digits start like a card brand and are as long as its numbers.
// digits holds at least 13.
func brandFits(digits string) bool {
	n := len(digits)
	p4, _ := strconv.Atoi(digits[:4])
	p3, p2 := p4/10, p4/100
	switch {
	case p2/10 == 4: // Visa
		return n == 16 || n == 19
	case p2 >= 51 && p2 <= 55, p4 >= 2221 && p4 <= 2720: // Mastercard
		return n == 16
	case p2 == 34, p2 == 37: // Amex
		return n == 15
	case p4 == 6011, p3 >= 644 && p3 <= 649, p2 == 65: // Discover
		return n >= 16
	case p3 >= 300 && p3 <= 305, p2 == 36, p2 == 38, p2 == 39: // Diners
		return n >= 14
	case p4 >= 3528 && p4 <= 3589: // JCB
		return n >= 16
	case p2 == 62: // UnionPay
		return n >= 16
	}
	return false
}

// HasCardNumber reports whether the text holds a card number by the loose rule.
func HasCardNumber(text string) bool { return len(FindCardSpans(text)) > 0 }

// MaskCardNumbers replaces each card number with four bullets, a space and its last four
// digits; the rest of the text stays.
func MaskCardNumbers(text string) string {
	out := ""
	at := 0
	for _, s := range FindCardSpans(text) {
		out += text[at:s.Start] + "\U00002022\U00002022\U00002022\U00002022 " + s.Digits[len(s.Digits)-4:]
		at = s.End
	}
	return out + text[at:]
}
