package sourcing

import (
	"context"
	"testing"
)

func TestCheckDomainPolicy(t *testing.T) {
	// Blacklist always wins over whitelist (including subdomains)
	ok, stage, _ := CheckDomainPolicy("https://shop.evil.com/item/123", []string{"evil.com"}, []string{"evil.com"})
	if ok || stage != "domain_blacklist" {
		t.Fatalf("expected blacklist to win, got ok=%v stage=%s", ok, stage)
	}

	// Whitelist enforces allowed hosts when non-empty
	ok, stage, _ = CheckDomainPolicy("https://www.amazon.co.uk/dp/B0123", []string{"amazon.co.uk"}, nil)
	if !ok || stage != "" {
		t.Fatalf("expected amazon.co.uk to be allowed, got ok=%v stage=%s", ok, stage)
	}

	ok, stage, _ = CheckDomainPolicy("https://random-store.net/item", []string{"amazon.co.uk"}, nil)
	if ok || stage != "domain_whitelist" {
		t.Fatalf("expected non-whitelisted domain to be rejected, got ok=%v stage=%s", ok, stage)
	}

	// Empty whitelist allows any non-blocked host
	ok, stage, _ = CheckDomainPolicy("https://startech.com.bd/laptop", nil, []string{"spam.xyz"})
	if !ok || stage != "" {
		t.Fatalf("expected open mode to allow non-blocked host, got ok=%v stage=%s", ok, stage)
	}
}

func TestConvertMinor(t *testing.T) {
	rates := FXRates{
		"BDT": 1.0,
		"USD": 0.0084,
		"GBP": 0.0066,
	}

	// Same currency
	got, fx := ConvertMinor(150000, "BDT", "BDT", rates)
	if got != 150000 || fx != 1.0 {
		t.Fatalf("same currency mismatch: got=%d fx=%f", got, fx)
	}

	// GBP 10.00 (1000 pence) -> BDT: 1000 * (1.0 / 0.0066) = 151515 paisa (~1515.15 BDT)
	got, _ = ConvertMinor(1000, "GBP", "BDT", rates)
	if got != 151515 {
		t.Fatalf("expected 151515 paisa for 10 GBP, got %d", got)
	}
}

func TestCalculatePricing_Models(t *testing.T) {
	rates := FXRates{"BDT": 1.0}

	// 1. Tier 1 internal: zero external commission & zero inbound buffer
	s := DefaultGlobalSettings()
	p1 := CalculatePricing(1, 100000, 0, "BDT", "BDT", s, rates)
	if p1.CommissionMinor != 0 || p1.TotalPriceMinor != 100000 {
		t.Fatalf("tier 1 should have 0 commission, got %+v", p1)
	}

	// 2. Percentage model: 1000 BDT (100000) + 10% (10000) + 50 BDT (5000) + 60 BDT (6000) = 121000; 30% advance = 36300
	pPct := CalculatePricing(3, 100000, 0, "BDT", "BDT", s, rates)
	if pPct.CommissionMinor != 10000 || pPct.TotalPriceMinor != 121000 || pPct.AdvanceRequiredMinor != 36300 || pPct.BalanceOnDeliveryMinor != 84700 {
		t.Fatalf("percentage pricing mismatch: %+v", pPct)
	}

	// 3. Fixed model
	sFixed := DefaultGlobalSettings()
	sFixed.CommissionType = "fixed"
	sFixed.CommissionFixed = 25000
	pFix := CalculatePricing(3, 100000, 0, "BDT", "BDT", sFixed, rates)
	if pFix.CommissionMinor != 25000 || pFix.TotalPriceMinor != 136000 {
		t.Fatalf("fixed pricing mismatch: %+v", pFix)
	}

	// 4. Tiered model
	maxLow := int64(50000)
	sTier := DefaultGlobalSettings()
	sTier.CommissionType = "tiered"
	sTier.CommissionTiers = []CommissionTier{
		{MinAmountMinor: 0, MaxAmountMinor: &maxLow, RatePct: 15, FlatMinor: 1000},
		{MinAmountMinor: 50001, MaxAmountMinor: nil, RatePct: 8, FlatMinor: 2000},
	}
	pTier := CalculatePricing(3, 100000, 0, "BDT", "BDT", sTier, rates)
	// 8% of 100000 = 8000 + 2000 flat = 10000
	if pTier.CommissionMinor != 10000 {
		t.Fatalf("tiered pricing mismatch: expected 10000, got %d", pTier.CommissionMinor)
	}
}

func TestCalculatePricing_CrossCurrencySettingsConversion(t *testing.T) {
	rates := FXRates{
		"BDT": 1.0,
		"GBP": 0.0066,
	}

	// Global settings are in BDT (inbound=5000 paisa = ৳50, last_mile=6000 paisa = ৳60).
	// When pricing a GBP product (£0.16 = 16 pence), BDT fees must convert to GBP:
	//   5000 * 0.0066 = 33 pence (£0.33)
	//   6000 * 0.0066 = 40 pence (£0.40)
	//   10% of 16 = 2 pence (£0.02)
	//   Total = 16 + 2 + 33 + 40 = 91 pence (£0.91), NOT 11018 pence (£110.18).
	s := DefaultGlobalSettings()
	p := CalculatePricing(3, 16, 0, "GBP", "GBP", s, rates)
	if p.InboundShippingMinor != 33 {
		t.Fatalf("expected converted inbound 33p (£0.33), got %d", p.InboundShippingMinor)
	}
	if p.LastMileFeeMinor != 40 {
		t.Fatalf("expected converted last-mile 40p (£0.40), got %d", p.LastMileFeeMinor)
	}
	if p.CommissionMinor != 2 {
		t.Fatalf("expected 10%% commission 2p, got %d", p.CommissionMinor)
	}
	if p.TotalPriceMinor != 91 {
		t.Fatalf("expected total 91p (£0.91), got %d", p.TotalPriceMinor)
	}

	// Fixed commission in BDT (10000 paisa = ৳100) should convert to 66p in GBP
	sFixed := DefaultGlobalSettings()
	sFixed.CommissionType = "fixed"
	sFixed.CommissionFixed = 10000
	pFixed := CalculatePricing(3, 1000, 0, "GBP", "GBP", sFixed, rates)
	if pFixed.CommissionMinor != 66 {
		t.Fatalf("expected fixed commission 66p, got %d", pFixed.CommissionMinor)
	}

	// Country-scoped GBP settings should NOT be double-converted when target is GBP
	sUK := DefaultGlobalSettings()
	sUK.ScopeType = "country"
	sUK.SettingsCurrency = "GBP"
	sUK.InboundShippingBuffer = 250 // £2.50
	sUK.LastMileDeliveryFee = 300   // £3.00
	pUK := CalculatePricing(3, 1000, 0, "GBP", "GBP", sUK, rates)
	if pUK.InboundShippingMinor != 250 || pUK.LastMileFeeMinor != 300 || pUK.TotalPriceMinor != 1650 {
		t.Fatalf("expected UK scoped GBP fees untouched (250/300/1650), got %+v", pUK)
	}
}

func TestAIMatchGuard_RejectsAccessoryDeterministically(t *testing.T) {
	norm := normalizedQueryResult{
		NormalizedQuery: "iPhone 16 Pro Max 256GB",
		CoreProduct:     "iPhone 16 Pro Max",
		ExcludedTerms:   []string{"case", "cover", "charger"},
	}
	res := RunAIMatchGuard(context.Background(), nil, norm, "https://shop.example.com/1", "Silicone Case for iPhone 16 Pro Max", "£12.99", "GBP")
	if res.IsExactMatch {
		t.Fatalf("expected accessory case to be rejected, got %+v", res)
	}
}
