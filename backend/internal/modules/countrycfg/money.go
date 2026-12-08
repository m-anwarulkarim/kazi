// Package countrycfg serves public per-country configuration and holds currency-safe money helpers.
package countrycfg

import (
	"fmt"
	"strings"
)

// symbols for supported currencies; unknown currencies fall back to their ISO code.
var symbols = map[string]string{"BDT": "\u09f3", "GBP": "£", "USD": "$", "EUR": "€"}

// Symbol returns the display symbol for an ISO 4217 code.
func Symbol(currency string) string {
	c := strings.ToUpper(strings.TrimSpace(currency))
	if s, ok := symbols[c]; ok {
		return s
	}
	return c
}

// FormatMinor renders an amount stored in minor units (paisa / pence) as "£12.50" or with the BDT / Taka symbol.
// Integer arithmetic only, so there is no float rounding on money.
func FormatMinor(minor int64, currency string) string {
	sign := ""
	if minor < 0 {
		sign = "-"
		minor = -minor
	}
	return fmt.Sprintf("%s%s%d.%02d", sign, Symbol(currency), minor/100, minor%100)
}

// SameCurrency reports whether two amounts may be added (never mix GBP and BDT).
func SameCurrency(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// AddMinor adds two minor-unit amounts and refuses mixed currencies.
func AddMinor(a int64, curA string, b int64, curB string) (int64, error) {
	if !SameCurrency(curA, curB) {
		return 0, fmt.Errorf("cannot add %s and %s amounts", curA, curB)
	}
	return a + b, nil
}
