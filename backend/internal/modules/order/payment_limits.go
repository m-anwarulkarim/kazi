package order

import (
	"fmt"
	"strings"

	"github.com/kazi/delivery-platform/internal/modules/countrycfg"
)

// paymentMethodLimitPrefix returns the payment-methods.<prefix>_min_amount/_max_amount key
// prefix for a checkout method ("" when the method has no admin limits).
func paymentMethodLimitPrefix(method string) string {
	switch m := strings.ToLower(strings.TrimSpace(method)); m {
	case "cod", "wallet", "bkash", "nagad", "rocket", "card", "sslcommerz":
		return m
	}
	return ""
}

func formatMajorOrMinor(minor int64, currency string) string {
	if strings.TrimSpace(currency) == "" {
		currency = "BDT"
	}
	if minor%100 == 0 {
		return fmt.Sprintf("%s%d", countrycfg.Symbol(currency), minor/100)
	}
	return countrycfg.FormatMinor(minor, currency)
}

// paymentLimitError enforces an admin min/max (minor units, 0 = none) for a payment method.
func paymentLimitError(method string, total, minAmount, maxAmount int64, currency ...string) error {
	cur := "BDT"
	if len(currency) > 0 && strings.TrimSpace(currency[0]) != "" {
		cur = currency[0]
	}
	if minAmount > 0 && total < minAmount {
		amt := formatMajorOrMinor(minAmount, cur)
		return pricingErr(
			fmt.Sprintf("%s দিয়ে পেমেন্টে সর্বনিম্ন অর্ডার %s, অন্য মেথড বেছে নিন", method, amt),
			fmt.Sprintf("Minimum order for %s is %s, please choose another payment method", method, amt))
	}
	if maxAmount > 0 && total > maxAmount {
		amt := formatMajorOrMinor(maxAmount, cur)
		return pricingErr(
			fmt.Sprintf("%s দিয়ে পেমেন্টে সর্বোচ্চ অর্ডার %s, অন্য মেথড বেছে নিন", method, amt),
			fmt.Sprintf("Maximum order for %s is %s, please choose another payment method", method, amt))
	}
	return nil
}
