// Package names normalises people's names and Kenyan phone numbers. It is pure
// Go with no app dependencies so the API and the POS use the exact same rules.
//
// Every person record stores first_name, middle_name, last_name separately —
// never a single name blob (guide.md §5). Display names are always computed
// here, never stored again.
package names

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// PersonName holds the three stored name parts.
type PersonName struct {
	First  string
	Middle string // optional; empty when absent
	Last   string
}

// Normalise trims, collapses internal whitespace and title-cases each part for
// storage. It errors when first or last is empty.
func Normalise(first, middle, last string) (PersonName, error) {
	p := PersonName{First: part(first), Middle: part(middle), Last: part(last)}
	if p.First == "" || p.Last == "" {
		return PersonName{}, errors.New("names: first and last name are required")
	}
	return p, nil
}

// MustNormalise is Normalise for tests and seed data.
func MustNormalise(first, middle, last string) PersonName {
	p, err := Normalise(first, middle, last)
	if err != nil {
		panic(err)
	}
	return p
}

// Display returns "First Middle Last" (middle dropped when empty) — the full
// display name used on documents and screens.
func (p PersonName) Display() string {
	if p.Middle == "" {
		return p.First + " " + p.Last
	}
	return p.First + " " + p.Middle + " " + p.Last
}

// Short returns "First L." — compact form for receipts and chips.
func (p PersonName) Short() string {
	if p.Last == "" {
		return p.First
	}
	return fmt.Sprintf("%s %c.", p.First, []rune(p.Last)[0])
}

// Initials returns "FL" for avatars.
func (p PersonName) Initials() string {
	var b strings.Builder
	for _, s := range []string{p.First, p.Last} {
		if s != "" {
			b.WriteRune([]rune(s)[0])
		}
	}
	return strings.ToUpper(b.String())
}

// part cleans one name part: collapse whitespace runs, title-case each word
// (preserving apostrophes and hyphens, e.g. "waithera-njeri", "O'chieng").
func part(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		words[i] = title(w)
	}
	return strings.Join(words, " ")
}

// title upper-cases the first letter after each word boundary (start or '-')
// and lower-cases the rest. An apostrophe is mid-word, not a boundary:
// Kenyan names keep the letter after it lower ("O'chieng").
func title(w string) string {
	rs := []rune(strings.ToLower(w))
	capNext := true
	for i, r := range rs {
		switch {
		case r == '-':
			capNext = true
		case capNext && unicode.IsLetter(r):
			rs[i] = unicode.ToUpper(r)
			capNext = false
		}
	}
	return string(rs)
}

// ErrInvalidPhone is returned by PhoneKE for numbers that cannot be a Kenyan
// mobile MSISDN.
var ErrInvalidPhone = errors.New("names: invalid Kenyan phone number")

// PhoneKE normalises a Kenyan mobile number to "+254XXXXXXXXX" (9 digits after
// the country code, starting 7 or 1 — Safaricom/Airtel/Telkom/Jamii mobile
// ranges). Accepted input shapes:
//
//	+254712345678 · 254712345678 · 00254712345678 · 0712345678 · 712345678
//	spaces, dashes, dots and parentheses are ignored.
//
// Landlines and non-mobile ranges are rejected: phones are identity in this
// product — receipts and notifications go by SMS/WhatsApp.
func PhoneKE(raw string) (string, error) {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		switch {
		case unicode.IsDigit(r):
			b.WriteRune(r)
		case r == '+' && b.Len() == 0:
			// keep leading + as a marker; digits only afterwards
		case r == ' ' || r == '-' || r == '.' || r == '(' || r == ')':
		default:
			return "", ErrInvalidPhone
		}
	}
	d := b.String()

	if strings.HasPrefix(d, "00254") {
		d = d[2:] // 00254… → 254…
	}
	switch {
	case strings.HasPrefix(d, "254"):
		d = d[3:]
	case strings.HasPrefix(d, "0"):
		d = d[1:]
	}
	// d is now the national significant number: 9 digits starting 7 or 1.
	if len(d) != 9 || (d[0] != '7' && d[0] != '1') {
		return "", ErrInvalidPhone
	}
	return "+254" + d, nil
}
