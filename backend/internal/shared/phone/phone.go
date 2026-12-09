// Package phone provides country-aware phone number normalization and validation
// shared across auth, customer, merchant, and rider modules.
package phone

import (
	"errors"
	"strings"
)

var (
	// ErrInvalidPhone is returned when a phone number does not match the target market format.
	ErrInvalidPhone = errors.New("invalid_phone")
)

var bnToASCIIDigits = map[rune]rune{
	'\u09e6': '0', '\u09e7': '1', '\u09e8': '2', '\u09e9': '3', '\u09ea': '4',
	'\u09eb': '5', '\u09ec': '6', '\u09ed': '7', '\u09ee': '8', '\u09ef': '9',
}

// ToASCIIDigits converts Bengali numerals into ASCII digits.
func ToASCIIDigits(raw string) string {
	var sb strings.Builder
	sb.Grow(len(raw))
	for _, r := range raw {
		if d, ok := bnToASCIIDigits[r]; ok {
			r = d
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

// AllASCIIDigits reports whether s is non-empty and contains only ASCII digits '0'..'9'.
func AllASCIIDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func stripFormatting(raw string) string {
	s := ToASCIIDigits(strings.TrimSpace(raw))
	return strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "").Replace(s)
}

// CanonicalCountry normalizes country aliases (e.g. "UK", "GBR") to ISO 3166-1 alpha-2 ("GB", "US", "BD").
func CanonicalCountry(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "GB", "UK", "GBR":
		return "GB"
	case "US", "USA":
		return "US"
	case "BD", "BGD":
		return "BD"
	default:
		return strings.ToUpper(strings.TrimSpace(raw))
	}
}

// ResolveCountry resolves the canonical market country ("BD", "GB", "US") from an optional
// explicit code plus a raw phone prefix fallback.
func ResolveCountry(explicitCountry, rawPhone string) string {
	c := CanonicalCountry(explicitCountry)
	if c == "GB" || c == "US" {
		return c
	}
	p := stripFormatting(rawPhone)
	switch {
	case strings.HasPrefix(p, "+44") || strings.HasPrefix(p, "447"):
		return "GB"
	case strings.HasPrefix(p, "+1"):
		return "US"
	case c == "BD":
		return "BD"
	default:
		return "BD"
	}
}

// NormalizeBD returns the 11-digit local Bangladeshi mobile form (01XXXXXXXXX).
func NormalizeBD(raw string) (string, error) {
	s := stripFormatting(raw)
	hadPlus := strings.HasPrefix(s, "+")
	s = strings.TrimPrefix(s, "+")
	if hadPlus && !strings.HasPrefix(s, "880") && !strings.HasPrefix(s, "00880") {
		return "", ErrInvalidPhone
	}
	switch {
	case strings.HasPrefix(s, "00880"):
		s = s[4:]
	case strings.HasPrefix(s, "8801"):
		s = s[2:]
	}
	if len(s) == 10 && strings.HasPrefix(s, "1") {
		s = "0" + s
	}
	if len(s) != 11 || !strings.HasPrefix(s, "01") || s[2] < '3' || s[2] > '9' || !AllASCIIDigits(s) {
		return "", ErrInvalidPhone
	}
	return s, nil
}

// NormalizeUK returns the 11-digit local UK mobile form (07XXXXXXXXX).
// Accepts 07XXXXXXXXX, +447XXXXXXXXX, 447XXXXXXXXX, +4407XXXXXXXXX, 4407XXXXXXXXX,
// and 10-digit 7XXXXXXXXX (without '+') when a UK user omits the leading 0.
func NormalizeUK(raw string) (string, error) {
	s := stripFormatting(raw)
	hadPlus := strings.HasPrefix(s, "+")
	s = strings.TrimPrefix(s, "+")
	if hadPlus && !strings.HasPrefix(s, "44") && !strings.HasPrefix(s, "0044") {
		return "", ErrInvalidPhone
	}
	if strings.HasPrefix(s, "0044") {
		s = s[4:]
	} else if strings.HasPrefix(s, "44") {
		s = s[2:]
	}
	if !hadPlus && len(s) == 10 && strings.HasPrefix(s, "7") {
		s = "0" + s
	} else if hadPlus && len(s) == 10 && strings.HasPrefix(s, "7") {
		// Had +44/+0044 stripped cleanly above -> restore leading 0
		s = "0" + s
	}
	if len(s) != 11 || !strings.HasPrefix(s, "07") || !AllASCIIDigits(s) {
		return "", ErrInvalidPhone
	}
	return s, nil
}

// NormalizeUS returns the 10-digit local US NANP form (NPANXXXXXX).
func NormalizeUS(raw string) (string, error) {
	s := stripFormatting(raw)
	hadPlus := strings.HasPrefix(s, "+")
	s = strings.TrimPrefix(s, "+")
	if hadPlus && !strings.HasPrefix(s, "1") {
		return "", ErrInvalidPhone
	}
	if len(s) == 11 && strings.HasPrefix(s, "1") {
		s = s[1:]
	}
	if len(s) != 10 || !AllASCIIDigits(s) || s[0] < '2' || s[0] > '9' || s[3] < '2' || s[3] > '9' {
		return "", ErrInvalidPhone
	}
	return s, nil
}

// ErrUnsupportedCountry is returned by NormalizeWithCountryConfig when
// countryCode isn't one of our market-specific validators (GB/US/BD) and the
// generic E.164-shape fallback can't confirm the number either. Unlike
// NormalizeLocal/NormalizeE164, this never silently treats an unknown country
// as Bangladesh.
var ErrUnsupportedCountry = errors.New("unsupported_country")

// NormalizeWithCountryConfig validates raw against countryCode's market format
// when we have a dedicated validator (GB/US/BD today), using phoneCode (the
// country's dialing prefix, e.g. "+880", from countries.phone_code) as a
// generic fallback for any other country: it only requires the number strip
// to the country's dial code and leave a plausible run of digits, since we
// don't ship a per-digit validator for every market. This is the
// non-defaulting counterpart to NormalizeLocal — an unrecognized country
// returns ErrUnsupportedCountry/ErrInvalidPhone instead of being coerced into
// Bangladesh's format.
func NormalizeWithCountryConfig(raw, phoneCode, countryCode string) (string, error) {
	switch CanonicalCountry(countryCode) {
	case "GB":
		return NormalizeUK(raw)
	case "US":
		return NormalizeUS(raw)
	case "BD":
		return NormalizeBD(raw)
	}

	// Generic fallback for a market with no dedicated validator: strip the
	// supplied dial code (if present) and the local trunk "0", and accept a
	// plausible 7-15 digit NSN (ITU E.164 limit), per phoneCode from the
	// country's own config rather than any hardcoded prefix.
	s := stripFormatting(raw)
	hadPlus := strings.HasPrefix(s, "+")
	s = strings.TrimPrefix(s, "+")

	dial := strings.TrimPrefix(strings.TrimSpace(phoneCode), "+")
	switch {
	case dial != "" && strings.HasPrefix(s, dial):
		s = s[len(dial):]
	case hadPlus:
		// Had a "+" but it didn't match this country's own dial code —
		// the number belongs to a different market than claimed.
		return "", ErrInvalidPhone
	}
	s = strings.TrimPrefix(s, "0")

	if len(s) < 7 || len(s) > 15 || !AllASCIIDigits(s) {
		return "", ErrUnsupportedCountry
	}
	return s, nil
}

// NormalizeLocal validates raw against the market format for countryCode and returns its local form.
func NormalizeLocal(raw, countryCode string) (string, error) {
	switch CanonicalCountry(countryCode) {
	case "GB":
		return NormalizeUK(raw)
	case "US":
		return NormalizeUS(raw)
	default:
		return NormalizeBD(raw)
	}
}

// NormalizeE164 validates raw against the market format for countryCode and returns canonical E.164
// (+8801XXXXXXXXX, +447XXXXXXXXX, or +1NPANXXXXXX).
func NormalizeE164(raw, countryCode string) (string, error) {
	switch CanonicalCountry(countryCode) {
	case "GB":
		local, err := NormalizeUK(raw)
		if err != nil {
			return "", err
		}
		return "+44" + local[1:], nil
	case "US":
		local, err := NormalizeUS(raw)
		if err != nil {
			return "", err
		}
		return "+1" + local, nil
	default:
		local, err := NormalizeBD(raw)
		if err != nil {
			return "", err
		}
		return "+88" + local, nil
	}
}

// LookupVariants returns deduplicated phone format variants (raw, E.164, local) to match DB rows
// across legacy local and canonical E.164 formats.
func LookupVariants(raw string) []string {
	clean := stripFormatting(raw)
	seen := make(map[string]struct{}, 6)
	out := make([]string, 0, 6)
	add := func(v string) {
		v = strings.TrimSpace(v)
		if v == "" {
			return
		}
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			out = append(out, v)
		}
	}

	add(strings.TrimSpace(raw))
	add(clean)

	if bd, err := NormalizeBD(raw); err == nil {
		add(bd)
		add("+88" + bd)
		add("88" + bd)
	}
	if uk, err := NormalizeUK(raw); err == nil {
		add(uk)
		add("+44" + uk[1:])
		add("44" + uk[1:])
	}
	if us, err := NormalizeUS(raw); err == nil {
		add(us)
		add("+1" + us)
		add("1" + us)
	}
	return out
}
