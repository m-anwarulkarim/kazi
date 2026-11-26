// Package money provides currency-aware formatting shared across admin/finance
// handlers that used to hardcode the Bangladeshi Taka symbol (৳) directly.
// ToPaisa/FromPaisa-style subunit conversion is intentionally left alone in
// admin/order/payment (triplicated but harmless: paisa and pence are both
// 1/100 subunits, so the existing int64(f*100) logic is correct for GBP too).
package money

import "fmt"

var currencySymbols = map[string]string{
	"BDT": "৳",
	"GBP": "£",
	"USD": "$",
	"EUR": "€",
	"INR": "₹",
}

// FormatMoney renders a subunit amount (paisa/pence) with the right symbol
// for the given ISO currency code, defaulting to BDT for back-compat when
// currencyCode is empty (matches Merchant.ResolveCurrency's fallback).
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
