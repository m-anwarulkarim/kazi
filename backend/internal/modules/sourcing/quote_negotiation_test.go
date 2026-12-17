package sourcing

import (
	"strings"
	"testing"
)

func testFXConfigWithCNY() FXConfig {
	return FXConfig{
		Mode: "base_pivot",
		Currencies: map[string]FXCurrencyConfig{
			"BDT": {RateFromBDT: 1.0, MarkupMode: "percentage"},
			"USD": {RateFromBDT: 1.0 / 120.0, MarkupMode: "percentage"}, // 1 USD = 120 BDT
			"GBP": {RateFromBDT: 1.0 / 155.0, MarkupMode: "percentage"}, // 1 GBP = 155 BDT
			"CNY": {RateFromBDT: 7.25 / 120.0, MarkupMode: "percentage"}, // 1 USD = 7.25 CNY
		},
		PairRates: map[string]float64{},
	}
}

func TestBuildSupplierFxXRay_CNYToBDT(t *testing.T) {
	cfg := testFXConfigWithCNY()
	// ¥100.00 CNY (10000 minor) -> ~$13.79 USD -> +2.5% FX ($14.13) -> ~৳1,696 BDT
	xray := BuildSupplierFxXRay(cfg, 10000, 0, "CNY", "BDT", 2.5)

	if xray.RawCurrency != "CNY" || xray.TargetCurrency != "BDT" {
		t.Fatalf("unexpected currencies: %+v", xray)
	}
	if xray.USDBaseMinor < 1370 || xray.USDBaseMinor > 1390 {
		t.Fatalf("expected USDBaseMinor ~1379, got %d", xray.USDBaseMinor)
	}
	if xray.USDWithFeeMinor <= xray.USDBaseMinor {
		t.Fatalf("expected USDWithFeeMinor > USDBaseMinor, got %d <= %d", xray.USDWithFeeMinor, xray.USDBaseMinor)
	}
	if xray.ConvertedLocalMinor < 168000 || xray.ConvertedLocalMinor > 172000 {
		t.Fatalf("expected ConvertedLocalMinor ~169600 minor (৳1696), got %d", xray.ConvertedLocalMinor)
	}
	if !strings.Contains(xray.ChainLabel, "CNY") || !strings.Contains(xray.ChainLabel, "USD") || !strings.Contains(xray.ChainLabel, "+2.5% FX") || !strings.Contains(xray.ChainLabel, "BDT") {
		t.Fatalf("chain label missing expected hops: %q", xray.ChainLabel)
	}
}

func TestBuildSupplierFxXRay_CNYToGBP(t *testing.T) {
	cfg := testFXConfigWithCNY()
	// ¥100.00 CNY + ¥20.00 shipping = ¥120.00 CNY -> ~$16.55 USD -> +2.5% FX ($16.96) -> ~£13.13 GBP
	xray := BuildSupplierFxXRay(cfg, 10000, 2000, "CNY", "GBP", 2.5)

	if xray.RawTotalMinor != 12000 {
		t.Fatalf("expected RawTotalMinor 12000, got %d", xray.RawTotalMinor)
	}
	if xray.ConvertedLocalMinor < 1290 || xray.ConvertedLocalMinor > 1340 {
		t.Fatalf("expected ConvertedLocalMinor ~1313 minor (£13.13), got %d", xray.ConvertedLocalMinor)
	}
	if !strings.Contains(xray.ChainLabel, "GBP") {
		t.Fatalf("expected GBP in ChainLabel, got %q", xray.ChainLabel)
	}
}

func TestNegotiationMultiRoundLifecycleAndNoSelfApproval(t *testing.T) {
	status := "quote_requested"
	lastBy := ""

	// Round 1: Admin sends initial quote -> quoted, lastBy = admin
	if err := ValidateCounterOffer(status); err != nil {
		t.Fatalf("round 1 counter should be allowed: %v", err)
	}
	status = "quoted"
	lastBy = "admin"

	// Self-approval guard: Admin CANNOT approve own offer
	if err := ValidateDecision(status, lastBy, "admin", "approve"); err == nil {
		t.Fatalf("expected error when admin attempts to approve own offer")
	}
	// Buyer CAN approve Admin's offer
	if err := ValidateDecision(status, lastBy, "buyer", "approve"); err != nil {
		t.Fatalf("buyer should be allowed to approve admin offer: %v", err)
	}

	// Round 2: Buyer counters -> counter_offered, lastBy = buyer
	if err := ValidateCounterOffer(status); err != nil {
		t.Fatalf("round 2 buyer counter should be allowed: %v", err)
	}
	status = "counter_offered"
	lastBy = "buyer"

	// Self-approval guard: Buyer CANNOT approve own counter-offer
	if err := ValidateDecision(status, lastBy, "buyer", "approve"); err == nil {
		t.Fatalf("expected error when buyer attempts to approve own counter-offer")
	}

	// Round 3: Admin counters -> counter_offered, lastBy = admin
	if err := ValidateCounterOffer(status); err != nil {
		t.Fatalf("round 3 admin counter should be allowed: %v", err)
	}
	lastBy = "admin"

	// Round 4: Buyer counters again (unlimited rounds!) -> counter_offered, lastBy = buyer
	if err := ValidateCounterOffer(status); err != nil {
		t.Fatalf("round 4 buyer counter should be allowed: %v", err)
	}
	lastBy = "buyer"

	// Round 5: Admin approves Buyer's Round 4 counter-offer
	if err := ValidateDecision(status, lastBy, "admin", "approve"); err != nil {
		t.Fatalf("round 5 admin approve should succeed: %v", err)
	}
	status = "approved"

	// Post-approval: further counter-offers blocked
	if err := ValidateCounterOffer(status); err == nil {
		t.Fatalf("expected counter-offer to be blocked after approval")
	}
}

func TestStripXRayForNonAdmin(t *testing.T) {
	resp := &NegotiationResponse{
		Order: QuotationOrderSummary{
			OrderCode:   "KZ-Q-1001",
			VendorPhone: "+8801711000000",
			SupplierXRay: &AdminSupplierXRay{
				SourceURL:    "https://detail.1688.com/offer/12345.html",
				SourceDomain: "1688.com",
			},
		},
	}
	StripXRayForNonAdmin(resp)
	if resp.Order.SupplierXRay != nil {
		t.Fatalf("SupplierXRay must be nil for non-admin callers")
	}
	if resp.Order.VendorPhone != "" {
		t.Fatalf("VendorPhone must be stripped for non-admin callers")
	}
}
