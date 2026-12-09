// Package money provides currency-aware formatting shared across admin/finance
// handlers that used to hardcode the BDT / Taka symbol directly.
// ToPaisa/FromPaisa-style subunit conversion is intentionally left alone in
// admin/order/payment (triplicated but harmless: paisa and pence are both
// 1/100 subunits, so the existing int64(f*100) logic is correct for GBP too).
package money

import "fmt"

var currencySymbols = map[string]string{
	"BDT": "\u09f3",
	"GBP": "£",
	"USD": "$",
	"EUR": "€",
	"INR": "₹",
}

// FormatMoney renders a subunit amount (paisa/pence) with the right symbol
// for the given ISO currency code, defaulting to BDT for back-compat when
// currencyCode is empty (matches Merchant.ResolveCurrency's fallback).
//
// Deprecated for new code: this looks the symbol up from a hardcoded map, so
// it only knows BDT/GBP/USD/EUR/INR. Call sites that have a resolved
// *models.Country (via middleware.GetGeoContext) should use FormatWithCountry
// instead, which takes the symbol from the DB.
func FormatMoney(amountSubunit int64, currencyCode string) string {
	if currencyCode == "" {
		currencyCode = "BDT"
	}
	symbol, ok := currencySymbols[currencyCode]
	if !ok {
		return fmt.Sprintf("%s %.2f", currencyCode, float64(amountSubunit)/100.0)
	}
	return fmt.Sprintf("%s%.2f", symbol, float64(amountSubunit)/100.0)
}

// FormatWithCountry renders a subunit amount using a currency symbol supplied
// by the caller — normally countries.currency_symbol for the request's
// resolved country — instead of a hardcoded lookup table. This is the
// currency-agnostic replacement for reaching for FormatMoney/a literal "৳" or
// "£" at a call site that already has a GeoContext or Country in hand.
// Falls back to printing the bare ISO code when no symbol is available, same
// as FormatMoney's unknown-currency behavior.
func FormatWithCountry(amountSubunit int64, currencyCode, currencySymbol string) string {
	sign := ""
	amt := amountSubunit
	if amt < 0 {
		sign = "-"
		amt = -amt
	}
	if currencySymbol == "" {
		if currencyCode == "" {
			currencyCode = "?"
		}
		return fmt.Sprintf("%s%s %.2f", sign, currencyCode, float64(amt)/100.0)
	}
	return fmt.Sprintf("%s%s%.2f", sign, currencySymbol, float64(amt)/100.0)
}
