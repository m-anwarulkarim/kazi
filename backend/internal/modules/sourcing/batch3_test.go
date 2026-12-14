package sourcing

import (
	"strings"
	"testing"
)

func int64Ptr(v int64) *int64 { return &v }

func TestPricingBrain_GapSharing(t *testing.T) {
	rates := FXRates{"BDT": 1.0, "GBP": 0.0066}

	t.Run("percentage mode splits gap between buyer and platform", func(t *testing.T) {
		s := DefaultGlobalSettings()
		s.CommissionType = "percentage"
		s.CommissionPct = 10.0
		s.InboundShippingBuffer = 5000 // 50 BDT
		s.LastMileDeliveryFee = 5000   // 50 BDT -> delivery = 10000
		s.GapSharingEnabled = true
		s.GapShareMode = "percentage"
		s.GapBuyerSharePct = 50.0
		s.GapMinMarginPct = 5.0

		// Source cost = 100000 (1000 BDT), delivery = 10000, normal total = 120000
		pb := CalculatePricing(3, 100000, 0, "BDT", "BDT", s, rates)
		if pb.DeliveryChargeMinor != 10000 || pb.ItemPriceMinor != 110000 || pb.TotalPriceMinor != 120000 {
			t.Fatalf("unexpected base breakdown: %+v", pb)
		}

		// Buyer previously paid 150000 (1500 BDT).
		// Landed cost = 100000 + 10000 = 110000; gap = 150000 - 110000 = 40000.
		// Buyer share 50% of 40000 = 20000 -> targetOffer = 150000 - 20000 = 130000.
		// Min margin floor = 110000 + 5% of 100000 (5000) = 115000.
		ApplyPricingBrain(pb, 150000, "BDT", s, rates)
		if !pb.GapSharingApplied {
			t.Fatalf("expected gap sharing to be applied")
		}
		if pb.TotalPriceMinor != 130000 {
			t.Fatalf("expected TotalPriceMinor=130000, got %d", pb.TotalPriceMinor)
		}
		if pb.ItemPriceMinor != 120000 {
			t.Fatalf("expected ItemPriceMinor=120000, got %d", pb.ItemPriceMinor)
		}
		if pb.PriorBaselineMinor != 150000 || pb.GapDiscountMinor != 20000 {
			t.Fatalf("expected prior=150000 discount=20000, got prior=%d discount=%d", pb.PriorBaselineMinor, pb.GapDiscountMinor)
		}
		// Advance (30% of 130000 = 39000) must be recomputed
		if pb.AdvanceRequiredMinor != 39000 || pb.BalanceOnDeliveryMinor != 91000 {
			t.Fatalf("expected recomputed advance=39000 balance=91000, got %d/%d", pb.AdvanceRequiredMinor, pb.BalanceOnDeliveryMinor)
		}
	})

	t.Run("fixed mode converts buyer fixed discount and clamps to min margin floor", func(t *testing.T) {
		s := DefaultGlobalSettings()
		s.InboundShippingBuffer = 5000
		s.LastMileDeliveryFee = 5000
		s.GapSharingEnabled = true
		s.GapShareMode = "fixed"
		s.GapBuyerFixedMinor = 50000 // 500 BDT fixed discount off baseline
		s.GapMinMarginPct = 10.0     // 10% min margin on source cost

		// Source cost = 100000, delivery = 10000, minMarginFloor = 100000 + 10000 + 10000 = 120000
		pb := CalculatePricing(3, 100000, 0, "BDT", "BDT", s, rates)
		// Baseline = 140000; 140000 - 50000 = 90000 -> clamped up to minMarginFloor = 120000!
		ApplyPricingBrain(pb, 140000, "BDT", s, rates)
		if !pb.GapSharingApplied {
			t.Fatalf("expected gap sharing to apply with floor clamp")
		}
		if pb.TotalPriceMinor != 120000 {
			t.Fatalf("expected floor clamp to 120000, got %d", pb.TotalPriceMinor)
		}
		if pb.GapDiscountMinor != 20000 {
			t.Fatalf("expected GapDiscountMinor=20000, got %d", pb.GapDiscountMinor)
		}
	})

	t.Run("fixed mode without hitting floor", func(t *testing.T) {
		s := DefaultGlobalSettings()
		s.InboundShippingBuffer = 5000
		s.LastMileDeliveryFee = 5000
		s.GapSharingEnabled = true
		s.GapShareMode = "fixed"
		s.GapBuyerFixedMinor = 15000
		s.GapMinMarginPct = 5.0

		pb := CalculatePricing(3, 100000, 0, "BDT", "BDT", s, rates)
		ApplyPricingBrain(pb, 150000, "BDT", s, rates)
		if !pb.GapSharingApplied || pb.TotalPriceMinor != 135000 || pb.GapDiscountMinor != 15000 {
			t.Fatalf("expected fixed discount 15000 -> total 135000, got %+v", pb)
		}
	})

	t.Run("does not apply when disabled or baseline <= total", func(t *testing.T) {
		s := DefaultGlobalSettings()
		s.GapSharingEnabled = false
		pb := CalculatePricing(3, 100000, 0, "BDT", "BDT", s, rates)
		ApplyPricingBrain(pb, 200000, "BDT", s, rates)
		if pb.GapSharingApplied {
			t.Fatalf("expected gap sharing NOT to apply when disabled")
		}

		s.GapSharingEnabled = true
		pb2 := CalculatePricing(3, 100000, 0, "BDT", "BDT", s, rates)
		ApplyPricingBrain(pb2, 100000, "BDT", s, rates) // baseline < total (121000)
		if pb2.GapSharingApplied {
			t.Fatalf("expected gap sharing NOT to apply when baseline <= total")
		}
	})
}

func TestEvaluateMerchantAutoApprove(t *testing.T) {
	fxCfg := FXConfig{
		Mode: "base_pivot",
		Currencies: map[string]FXCurrencyConfig{
			"BDT": {RateFromBDT: 1.0, MarkupMode: "percentage"},
			"GBP": {RateFromBDT: 0.0066, MarkupMode: "percentage"},
			"USD": {RateFromBDT: 0.0084, MarkupMode: "percentage"},
		},
		PairRates: map[string]float64{},
	}

	t.Run("admin_review mode always requires review", func(t *testing.T) {
		s := DefaultGlobalSettings()
		s.MerchantImportApprovalMode = "admin_review"
		ok, lim, reason := EvaluateMerchantAutoApprove(1000, "BDT", s, fxCfg)
		if ok || lim != nil || reason == "" {
			t.Fatalf("expected admin_review to reject auto-approve, got ok=%v lim=%v reason=%q", ok, lim, reason)
		}
	})

	t.Run("auto_approve with nil limit is unlimited", func(t *testing.T) {
		s := DefaultGlobalSettings()
		s.MerchantImportApprovalMode = "auto_approve"
		s.AutoApproveLimitMinor = nil
		ok, lim, reason := EvaluateMerchantAutoApprove(99999999, "BDT", s, fxCfg)
		if !ok || lim != nil || reason != "" {
			t.Fatalf("expected nil limit to auto-approve any amount, got ok=%v lim=%v reason=%q", ok, lim, reason)
		}
	})

	t.Run("auto_approve with 0 limit requires admin review for all imports", func(t *testing.T) {
		s := DefaultGlobalSettings()
		s.MerchantImportApprovalMode = "auto_approve"
		s.AutoApproveLimitMinor = int64Ptr(0)
		ok, lim, reason := EvaluateMerchantAutoApprove(100, "BDT", s, fxCfg)
		if ok || lim == nil || *lim != 0 || reason == "" {
			t.Fatalf("expected 0 limit to require review, got ok=%v lim=%v reason=%q", ok, lim, reason)
		}
	})

	t.Run("auto_approve with positive limit converts cross-currency BDT -> GBP", func(t *testing.T) {
		s := DefaultGlobalSettings()
		s.SettingsCurrency = "BDT"
		s.MerchantImportApprovalMode = "auto_approve"
		// 1000000 paisa = 10,000 BDT -> in GBP at 0.0066 = 6600 pence (£66.00)
		s.AutoApproveLimitMinor = int64Ptr(1000000)

		okBelow, limBelow, _ := EvaluateMerchantAutoApprove(6500, "GBP", s, fxCfg)
		if !okBelow || limBelow == nil || *limBelow != 6600 {
			t.Fatalf("expected £65.00 <= £66.00 to auto-approve, got ok=%v lim=%v", okBelow, limBelow)
		}

		okAbove, limAbove, reason := EvaluateMerchantAutoApprove(7000, "GBP", s, fxCfg)
		if okAbove || limAbove == nil || *limAbove != 6600 || reason == "" {
			t.Fatalf("expected £70.00 > £66.00 to require review, got ok=%v lim=%v reason=%q", okAbove, limAbove, reason)
		}
	})
}

func TestTieredAdvancePaymentSlots(t *testing.T) {
	rates := FXRates{"BDT": 1.0, "GBP": 0.0066}

	s := DefaultGlobalSettings()
	s.InboundShippingBuffer = 0
	s.LastMileDeliveryFee = 0
	s.CommissionPct = 0
	s.AdvanceTiersEnabled = true
	s.AdvanceTiers = []AdvanceTier{
		{MinAmountMinor: 0, MaxAmountMinor: int64Ptr(50000), AdvancePct: 100, Mode: "full_payment"},
		{MinAmountMinor: 50001, MaxAmountMinor: int64Ptr(500000), AdvancePct: 25, Mode: "advance"},
		{MinAmountMinor: 500001, MaxAmountMinor: nil, AdvancePct: 50, Mode: "admin_quote"},
	}

	// Tier 1: full_payment (300 BDT = 30000)
	pFull := CalculatePricing(3, 30000, 0, "BDT", "BDT", s, rates)
	if pFull.AdvanceMode != "full_payment" || pFull.AdvancePct != 100 || pFull.AdvanceRequiredMinor != 30000 || pFull.BalanceOnDeliveryMinor != 0 || pFull.RequiresAdminQuote {
		t.Fatalf("expected full_payment tier, got %+v", pFull)
	}

	// Tier 2: advance (2000 BDT = 200000 -> 25% = 50000, balance = 150000)
	pAdv := CalculatePricing(3, 200000, 0, "BDT", "BDT", s, rates)
	if pAdv.AdvanceMode != "advance" || pAdv.AdvancePct != 25 || pAdv.AdvanceRequiredMinor != 50000 || pAdv.BalanceOnDeliveryMinor != 150000 || pAdv.RequiresAdminQuote {
		t.Fatalf("expected advance tier, got %+v", pAdv)
	}

	// Tier 3: admin_quote (10000 BDT = 1000000 -> 50% = 500000, requires_admin_quote=true)
	pQuote := CalculatePricing(3, 1000000, 0, "BDT", "BDT", s, rates)
	if pQuote.AdvanceMode != "admin_quote" || !pQuote.RequiresAdminQuote || pQuote.AdvancePct != 50 || pQuote.AdvanceRequiredMinor != 500000 || pQuote.BalanceOnDeliveryMinor != 500000 {
		t.Fatalf("expected admin_quote tier, got %+v", pQuote)
	}

	// Fallback when AdvanceTiersEnabled is false
	s.AdvanceTiersEnabled = false
	s.CustomerAdvancePct = 30
	pFallback := CalculatePricing(3, 30000, 0, "BDT", "BDT", s, rates)
	if pFallback.AdvanceMode != "advance" || pFallback.AdvancePct != 30 || pFallback.AdvanceRequiredMinor != 9000 || pFallback.RequiresAdminQuote {
		t.Fatalf("expected fallback 30%% advance when tiers disabled, got %+v", pFallback)
	}
}

func TestDeliveryFeasibilityAndFallthrough(t *testing.T) {
	t.Run("InferOriginCountry TLD and currency inference", func(t *testing.T) {
		cases := []struct {
			url, cur, target, want string
		}{
			{"https://www.amazon.co.uk/dp/B123", "USD", "BD", "GB"},
			{"https://startech.com.bd/item", "", "US", "BD"},
			{"https://shop.de/product", "EUR", "BD", "DE"},
			{"https://store.example.com/item", "GBP", "BD", "GB"},
			{"https://store.example.com/item", "AED", "BD", "AE"},
			{"https://store.example.com/item", "SAR", "BD", "SA"},
			{"https://store.example.com/item", "INR", "BD", "IN"},
			{"https://store.example.com/item", "", "BD", "BD"},
		}
		for _, tc := range cases {
			got := InferOriginCountry(tc.url, tc.cur, tc.target)
			if got != tc.want {
				t.Errorf("InferOriginCountry(%q, %q, %q) = %q, want %q", tc.url, tc.cur, tc.target, got, tc.want)
			}
		}
	})

	t.Run("blocked and allowed origins + fallthrough to 2nd cheapest deliverable", func(t *testing.T) {
		s := DefaultGlobalSettings()
		s.BlockedOriginCountries = []string{"CN"}
		s.DeliverableOriginCountries = []string{"BD", "GB"}
		s.DefaultDeliveryMethod = "own_fleet"
		s.DefaultETADaysMin = 2
		s.DefaultETADaysMax = 5

		rates := FXRates{"BDT": 1.0}
		// Sorted cheapest -> most expensive:
		// 1. Cheapest is CN (blocked)
		// 2. 2nd cheapest is US (not in deliverable origins)
		// 3. 3rd cheapest is GB (deliverable cross-border!)
		// 4. 4th cheapest is BD (deliverable local!)
		cands := []SourcingCandidate{
			{Tier: 3, SourceDomain: "cheap.cn", SourceURL: "https://cheap.cn/1", Title: "Item CN", Pricing: CalculatePricing(3, 50000, 0, "BDT", "BDT", s, rates)},
			{Tier: 3, SourceDomain: "mid.com", SourceURL: "https://mid.com/2", Title: "Item US", Pricing: &PriceBreakdown{SourceCurrency: "USD", TargetCurrency: "BDT", SourceCostMinor: 70000, TotalPriceMinor: 80000}},
			{Tier: 2, SourceDomain: "ukshop.co.uk", SourceURL: "https://ukshop.co.uk/3", Title: "Item GB", Pricing: CalculatePricing(2, 90000, 0, "BDT", "BDT", s, rates)},
			{Tier: 3, SourceDomain: "local.com.bd", SourceURL: "https://local.com.bd/4", Title: "Item BD", Pricing: CalculatePricing(3, 100000, 0, "BDT", "BDT", s, rates)},
		}

		accepted, filtered, undeliv := applyFeasibilityAndPricingBrain(cands, "BD", "BDT", s, rates, 0)
		if undeliv != 2 {
			t.Fatalf("expected 2 undeliverable candidates, got %d", undeliv)
		}
		if len(filtered) != 2 {
			t.Fatalf("expected 2 filtered entries, got %d", len(filtered))
		}
		for _, f := range filtered {
			if f.Stage != "delivery_feasibility" {
				t.Errorf("expected stage delivery_feasibility, got %q", f.Stage)
			}
		}
		if len(accepted) != 2 {
			t.Fatalf("expected 2 deliverable candidates, got %d", len(accepted))
		}
		// 3rd cheapest (GB) must now be #1!
		if accepted[0].OriginCountry != "GB" || !accepted[0].Deliverable || !strings.Contains(accepted[0].ETALabel, "Cross-Border from GB") {
			t.Fatalf("expected GB candidate to become #1 deliverable with cross-border ETA, got %+v", accepted[0])
		}
		if accepted[1].OriginCountry != "BD" || !strings.Contains(accepted[1].ETALabel, "Local") {
			t.Fatalf("expected BD candidate #2 with local ETA, got %+v", accepted[1])
		}
	})

	t.Run("delivery_unavailable when 0 candidates are deliverable", func(t *testing.T) {
		s := DefaultGlobalSettings()
		s.BlockedOriginCountries = []string{"CN", "US"}
		rates := FXRates{"BDT": 1.0}
		cands := []SourcingCandidate{
			{Tier: 3, SourceDomain: "a.cn", SourceURL: "https://a.cn/1", Title: "Only CN", Pricing: CalculatePricing(3, 50000, 0, "BDT", "BDT", s, rates)},
		}
		accepted, filtered, undeliv := applyFeasibilityAndPricingBrain(cands, "BD", "BDT", s, rates, 0)
		deliveryUnavailable := len(accepted) == 0 && undeliv > 0
		if !deliveryUnavailable || len(filtered) != 1 || undeliv != 1 {
			t.Fatalf("expected delivery_unavailable=true with 1 filtered, got accepted=%d undeliv=%d", len(accepted), undeliv)
		}
	})
}
