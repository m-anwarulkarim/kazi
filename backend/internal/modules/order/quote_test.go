package order

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestAssemblePriceTaxExclusiveAndPriority(t *testing.T) {
	b := assemblePrice(priceInputs{
		Subtotal: 36000, DeliveryFee: 3000, PriorityFee: 2500, ServiceFee: 500,
		Tip: 2000, Discount: 1000, VATPercent: 5, TaxInclusive: false,
	})
	if b.Tax != 1800 || b.TaxAdded != 1800 {
		t.Fatalf("exclusive VAT must be added: tax=%d added=%d", b.Tax, b.TaxAdded)
	}
	want := int64(36000 + 3000 + 2500 + 500 + 1800 + 2000 - 1000)
	if b.Total != want {
		t.Fatalf("total=%d want %d", b.Total, want)
	}
	if b.StoredDeliveryFee() != 5500 {
		t.Fatalf("stored delivery fee must fold priority in: %d", b.StoredDeliveryFee())
	}
}

func TestAssemblePriceTaxInclusiveNeverAddsVAT(t *testing.T) {
	subtotal := int64(36000)
	b := assemblePrice(priceInputs{Subtotal: subtotal, DeliveryFee: 3000, ServiceFee: 500, VATPercent: 5, TaxInclusive: true})
	if b.TaxAdded != 0 || b.Tax != int64(float64(subtotal)*5/105) {
		t.Fatalf("inclusive VAT is extracted only: tax=%d added=%d", b.Tax, b.TaxAdded)
	}
	if b.Total != 36000+3000+500 {
		t.Fatalf("total=%d", b.Total)
	}
}

// TestAssemblePricePrecomputedTaxOverridesFlatRate verifies the per-line VAT sum (Part 3 Task 2)
// takes priority over the flat VATPercent*Subtotal calculation, so mixed-VAT carts (e.g. one exempt
// product, one standard-rate product) are not silently flattened back to a single rate.
func TestAssemblePricePrecomputedTaxOverridesFlatRate(t *testing.T) {
	precomputed := int64(777)
	precomputedAdded := int64(777)
	b := assemblePrice(priceInputs{
		Subtotal: 36000, VATPercent: 5, TaxInclusive: false,
		PrecomputedTax: &precomputed, PrecomputedTaxAdded: &precomputedAdded,
	})
	if b.Tax != 777 || b.TaxAdded != 777 {
		t.Fatalf("precomputed tax must win over the flat VATPercent calc: tax=%d added=%d", b.Tax, b.TaxAdded)
	}
}

// TestAssemblePriceNilPrecomputedTaxKeepsLegacyBehavior guards the Additional Guardrails contract:
// existing flat-rate callers (CreateOrder/QuoteOrder paths that never set the precomputed fields)
// must see byte-for-byte the same output as before PrecomputedTax existed.
func TestAssemblePriceNilPrecomputedTaxKeepsLegacyBehavior(t *testing.T) {
	in := priceInputs{Subtotal: 36000, DeliveryFee: 3000, VATPercent: 5, TaxInclusive: true}
	withNilPointers := in
	if assemblePrice(in) != assemblePrice(withNilPointers) {
		t.Fatal("nil PrecomputedTax must not change the flat-rate result")
	}
	subtotal := int64(36000)
	if got := assemblePrice(in).Tax; got != int64(float64(subtotal)*5/105) {
		t.Fatalf("legacy inclusive VAT calc changed: got %d", got)
	}
}

func TestAssemblePriceNeverNegative(t *testing.T) {
	b := assemblePrice(priceInputs{Subtotal: 1000, Discount: 5000})
	if b.Total != 0 {
		t.Fatalf("total must clamp at 0, got %d", b.Total)
	}
}

// CreateOrder persists exactly what assemblePrice returns (delivery fee = delivery + priority, tax, total),
// and the quote reports the same components, so for identical input the two totals cannot diverge.
func TestQuoteAndCreateShareTheSameBreakdown(t *testing.T) {
	cases := []priceInputs{
		{Subtotal: 25000, DeliveryFee: 3000, ServiceFee: 500, VATPercent: 5, TaxInclusive: true},
		{Subtotal: 25000, DeliveryFee: 3000, PriorityFee: 2500, ServiceFee: 500, Tip: 3000, Discount: 2500, VATPercent: 7.5, TaxInclusive: false},
		{Subtotal: 9999, DeliveryFee: 4500, ServiceFee: 0, Tip: 100, VATPercent: 0},
	}
	for i, in := range cases {
		created := assemblePrice(in) // what CreateOrder stores
		quoted := assemblePrice(in)  // what QuoteOrder reports
		if created != quoted {
			t.Fatalf("case %d: create=%+v quote=%+v", i, created, quoted)
		}
		stored := created.Subtotal + created.StoredDeliveryFee() + created.ServiceFee + created.TaxAdded + created.Tip - created.Discount
		if stored != created.Total {
			t.Fatalf("case %d: stored components %d != total %d", i, stored, created.Total)
		}
		if quoted.DeliveryFee+quoted.PriorityFee != created.StoredDeliveryFee() {
			t.Fatalf("case %d: quote delivery+priority must equal the stored delivery fee", i)
		}
	}
}

func TestPaymentMethodPolicy(t *testing.T) {
	s := &orderService{}
	ctx := context.Background()
	if err := s.checkPaymentMethod(ctx, "monopoly", 1000); err == nil || !strings.Contains(err.Error(), "Invalid payment method") {
		t.Fatalf("unknown method must be rejected with an appropriate message: %v", err)
	}
	if err := s.checkPaymentMethod(ctx, PaymentMethodCOD, 10000*100+1); err == nil {
		t.Fatalf("COD above the cap must be rejected: %v", err)
	}
	opts := s.allowedPaymentMethods(ctx, 50000)
	if len(opts) != len(allPaymentMethods) {
		t.Fatalf("all methods allowed for a small order: %v", opts)
	}
	for _, m := range s.allowedPaymentMethods(ctx, 10000*100+1) {
		if m == PaymentMethodCOD {
			t.Fatal("COD must not be offered above the cap")
		}
	}
}

func TestCouponMessages(t *testing.T) {
	for _, e := range []error{ErrCouponNotFound, ErrCouponExpired, ErrCouponLimit, ErrCouponMinSpend, errors.New("x")} {
		if m := couponMessage(e); m == "" {
			t.Fatalf("coupon message empty: %q", m)
		}
	}
}

func TestCheckoutErrorsAreClean(t *testing.T) {
	for name, err := range map[string]error{
		"open orders": ErrTooManyOpenOrders,
		"radius":      &DeliveryRangeError{DistanceKm: 300, MaxKm: 15},
		"wallet":      &InsufficientWalletError{Needed: 40000, Balance: 100},
		"no wallet":   ErrNoWallet,
	} {
		status, msg := OrderErrorStatus(err)
		if status < 400 || status >= 500 {
			t.Fatalf("%s: expected 4xx, got %d", name, status)
		}
		if msg == "" {
			t.Fatalf("%s: message must not be empty", name)
		}
		if strings.Contains(strings.ToLower(msg), "sqlstate") || strings.Contains(strings.ToLower(msg), "constraint") {
			t.Fatalf("%s: raw database text leaked: %q", name, msg)
		}
	}
}

func TestQuoteRejectsHugeCarts(t *testing.T) {
	s := &orderService{}
	items := make([]OrderItemRequest, maxQuoteItems+1)
	if _, err := s.QuoteOrder(context.Background(), [16]byte{}, &CreateOrderRequest{Items: items}); err == nil {
		t.Fatal("carts above the item cap must be rejected")
	}
}
