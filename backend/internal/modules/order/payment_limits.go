package order

import (
	"fmt"
	"strings"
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

func formatTaka(paisa int64) string {
	if paisa%100 == 0 {
		return fmt.Sprintf("%d", paisa/100)
	}
	return fmt.Sprintf("%.2f", float64(paisa)/100)
}

// paymentLimitError enforces an admin min/max (paisa, 0 = none) for a payment method.
func paymentLimitError(method string, total, minAmount, maxAmount int64) error {
	if minAmount > 0 && total < minAmount {
		return pricingErr(
			fmt.Sprintf("%s দিয়ে পেমেন্টে সর্বনিম্ন অর্ডার ৳%s, অন্য মেথড বেছে নিন", method, formatTaka(minAmount)),
			fmt.Sprintf("Minimum order for %s is ৳%s, please choose another payment method", method, formatTaka(minAmount)))
	}
	if maxAmount > 0 && total > maxAmount {
		return pricingErr(
			fmt.Sprintf("%s দিয়ে পেমেন্টে সর্বোচ্চ অর্ডার ৳%s, অন্য মেথড বেছে নিন", method, formatTaka(maxAmount)),
			fmt.Sprintf("Maximum order for %s is ৳%s, please choose another payment method", method, formatTaka(maxAmount)))
	}
	return nil
}
