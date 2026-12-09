package order

import (
	"errors"
	"strings"
	"testing"
)

func TestPaymentLimitError(t *testing.T) {
	if err := paymentLimitError("bkash", 5000, 0, 0); err != nil {
		t.Fatalf("no limits must pass: %v", err)
	}
	if err := paymentLimitError("bkash", 5000, 10000, 0); err == nil || !strings.Contains(err.Error(), "100") {
		t.Fatalf("below min must fail and name the minimum, got %v", err)
	}
	if err := paymentLimitError("bkash", 500000, 0, 100000); err == nil || !strings.Contains(err.Error(), "1000") {
		t.Fatalf("above max must fail and name the limit, got %v", err)
	}
	if err := paymentLimitError("bkash", 10000, 10000, 10000); err != nil {
		t.Fatalf("boundary values must pass: %v", err)
	}
	var pe *PricingError
	if err := paymentLimitError("cod", 1, 100, 0); !errors.As(err, &pe) {
		t.Fatal("must be a PricingError so it maps to 422")
	}
}

func TestPaymentMethodLimitPrefix(t *testing.T) {
	if paymentMethodLimitPrefix(" BKash ") != "bkash" || paymentMethodLimitPrefix("monopoly") != "" {
		t.Fatal("prefix mapping wrong")
	}
}
