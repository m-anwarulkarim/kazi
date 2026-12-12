package finance

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func i64Ptr(v int64) *int64 { return &v }
func f64Ptr(v float64) *float64 { return &v }

func TestValidateTiers(t *testing.T) {
	t.Run("valid non-overlapping tiers", func(t *testing.T) {
		tiers := []CommissionTier{
			{MinAmount: 0, MaxAmount: i64Ptr(1000), RateType: "flat_amount", RateValue: 100},
			{MinAmount: 1000, MaxAmount: i64Ptr(2000), RateType: "flat_amount", RateValue: 200},
			{MinAmount: 2000, MaxAmount: nil, RateType: "percentage", RateValue: 12.5},
		}
		if err := ValidateTiers(tiers); err != nil {
			t.Fatalf("expected valid tiers, got error: %v", err)
		}
	})

	t.Run("overlapping tiers rejected", func(t *testing.T) {
		tiers := []CommissionTier{
			{MinAmount: 0, MaxAmount: i64Ptr(1500), RateType: "flat_amount", RateValue: 100},
			{MinAmount: 1000, MaxAmount: i64Ptr(2000), RateType: "percentage", RateValue: 10},
		}
		if err := ValidateTiers(tiers); err == nil {
			t.Fatal("expected overlap error, got nil")
		}
	})

	t.Run("unbounded tier before another tier rejected", func(t *testing.T) {
		tiers := []CommissionTier{
			{MinAmount: 0, MaxAmount: nil, RateType: "percentage", RateValue: 10},
			{MinAmount: 1000, MaxAmount: i64Ptr(2000), RateType: "percentage", RateValue: 12},
		}
		if err := ValidateTiers(tiers); err == nil {
			t.Fatal("expected unbounded ordering error, got nil")
		}
	})

	t.Run("invalid percentage over 100 rejected", func(t *testing.T) {
		tiers := []CommissionTier{
			{MinAmount: 0, MaxAmount: nil, RateType: "percentage", RateValue: 105},
		}
		if err := ValidateTiers(tiers); err == nil {
			t.Fatal("expected percentage > 100 error, got nil")
		}
	})
}

func TestEvaluateHybridCommission_FixedPercentage(t *testing.T) {
	merchantID := uuid.New()
	ruleID := uuid.New()
	rules := []CommissionRuleSpec{
		{
			ID:         ruleID,
			Name:       "Store 12%",
			RuleType:   "merchant",
			CalcType:   "percentage",
			RatePct:    12.0,
			MerchantID: &merchantID,
			IsActive:   true,
		},
	}

	res := EvaluateHybridCommission(CommissionEvalInput{
		MerchantID:         merchantID,
		PlatformDefaultPct: 15.0,
		CommissionBase:     2500, // 25.00
		Now:                time.Now(),
	}, rules)

	if res.TotalCommission != 300 {
		t.Fatalf("expected 300 minor units (12%% of 2500), got %d", res.TotalCommission)
	}
	if res.NetToMerchant != 2200 {
		t.Fatalf("expected 2200 net to merchant, got %d", res.NetToMerchant)
	}
	if res.WinningScope != "merchant" {
		t.Fatalf("expected winning scope 'merchant', got %q", res.WinningScope)
	}
}

func TestEvaluateHybridCommission_FlatOrderAndItemWithClamping(t *testing.T) {
	merchantID := uuid.New()
	p1 := uuid.New()

	t.Run("flat per order", func(t *testing.T) {
		rules := []CommissionRuleSpec{
			{
				ID:         uuid.New(),
				Name:       "Flat 1.50/order",
				RuleType:   "merchant",
				CalcType:   "flat_amount",
				FlatAmount: 150,
				ApplyPer:   "order",
				MerchantID: &merchantID,
				IsActive:   true,
			},
		}
		res := EvaluateHybridCommission(CommissionEvalInput{
			MerchantID:         merchantID,
			PlatformDefaultPct: 15.0,
			CommissionBase:     4000,
			Items: []CommissionLineInput{
				{ProductID: &p1, Name: "Item A", Quantity: 3, LineTotal: 4000},
			},
			Now: time.Now(),
		}, rules)

		if res.TotalCommission != 150 {
			t.Fatalf("expected 150 flat per order, got %d", res.TotalCommission)
		}
	})

	t.Run("flat per item", func(t *testing.T) {
		rules := []CommissionRuleSpec{
			{
				ID:         uuid.New(),
				Name:       "Flat 0.50/item",
				RuleType:   "product",
				CalcType:   "flat_amount",
				FlatAmount: 50,
				ApplyPer:   "item",
				ProductID:  &p1,
				IsActive:   true,
			},
		}
		res := EvaluateHybridCommission(CommissionEvalInput{
			MerchantID:         merchantID,
			PlatformDefaultPct: 15.0,
			CommissionBase:     3000,
			Items: []CommissionLineInput{
				{ProductID: &p1, Name: "Pack", Quantity: 4, LineTotal: 3000},
			},
			Now: time.Now(),
		}, rules)

		if res.TotalCommission != 200 {
			t.Fatalf("expected 200 (4 items * 50), got %d", res.TotalCommission)
		}
	})

	t.Run("flat fee clamped to commission base", func(t *testing.T) {
		rules := []CommissionRuleSpec{
			{
				ID:         uuid.New(),
				Name:       "High Flat Fee",
				RuleType:   "merchant",
				CalcType:   "flat_amount",
				FlatAmount: 5000,
				ApplyPer:   "order",
				MerchantID: &merchantID,
				IsActive:   true,
			},
		}
		res := EvaluateHybridCommission(CommissionEvalInput{
			MerchantID:         merchantID,
			PlatformDefaultPct: 15.0,
			CommissionBase:     800,
			Now:                time.Now(),
		}, rules)

		if res.TotalCommission != 800 {
			t.Fatalf("expected clamped commission 800, got %d", res.TotalCommission)
		}
		if res.NetToMerchant != 0 {
			t.Fatalf("expected 0 net to merchant when clamped, got %d", res.NetToMerchant)
		}
	})
}

func TestEvaluateHybridCommission_TieredRangeBoundaries(t *testing.T) {
	merchantID := uuid.New()
	rules := []CommissionRuleSpec{
		{
			ID:         uuid.New(),
			Name:       "UK Tiered Slabs",
			RuleType:   "merchant",
			CalcType:   "tiered",
			MerchantID: &merchantID,
			IsActive:   true,
			Tiers: []CommissionTier{
				{MinAmount: 0, MaxAmount: i64Ptr(1000), RateType: "flat_amount", RateValue: 100},    // £0-£10 -> £1
				{MinAmount: 1000, MaxAmount: i64Ptr(2000), RateType: "flat_amount", RateValue: 200}, // £10-£20 -> £2
				{MinAmount: 2000, MaxAmount: nil, RateType: "percentage", RateValue: 12.0},          // £20+ -> 12%
			},
		},
	}

	cases := []struct {
		name     string
		base     int64
		expected int64
	}{
		{"below 10", 999, 100},
		{"exact boundary 10", 1000, 200},
		{"between 10 and 20", 1500, 200},
		{"exact boundary 20", 2000, 240}, // 12% of 2000
		{"above 20", 5000, 600},          // 12% of 5000
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := EvaluateHybridCommission(CommissionEvalInput{
				MerchantID:         merchantID,
				PlatformDefaultPct: 15.0,
				CommissionBase:     tc.base,
				Now:                time.Now(),
			}, rules)
			if res.TotalCommission != tc.expected {
				t.Fatalf("base=%d: expected %d, got %d", tc.base, tc.expected, res.TotalCommission)
			}
		})
	}
}

func TestEvaluateHybridCommission_TieredByQuantity(t *testing.T) {
	merchantID := uuid.New()
	prodID := uuid.New()
	rules := []CommissionRuleSpec{
		{
			ID:         uuid.New(),
			Name:       "Bulk Qty Tiered",
			RuleType:   "product",
			CalcType:   "tiered",
			TierBasis:  "quantity",
			ApplyPer:   "item",
			MerchantID: &merchantID,
			ProductID:  &prodID,
			IsActive:   true,
			Tiers: []CommissionTier{
				{MinAmount: 1, MaxAmount: i64Ptr(5), RateType: "percentage", RateValue: 20.0},  // 1-4 pcs -> 20%
				{MinAmount: 5, MaxAmount: i64Ptr(10), RateType: "percentage", RateValue: 12.0}, // 5-9 pcs -> 12%
				{MinAmount: 10, MaxAmount: nil, RateType: "flat_amount", RateValue: 500},       // 10+ pcs -> 500 minor/item
			},
		},
	}

	cases := []struct {
		name     string
		qty      int
		lineTot  int64
		expected int64
	}{
		{"qty 1 (tier 1: 20%)", 1, 10000, 2000},
		{"qty 4 (tier 1: 20%)", 4, 40000, 8000},
		{"qty 5 (tier 2 boundary: 12%)", 5, 50000, 6000},
		{"qty 9 (tier 2: 12%)", 9, 90000, 10800},
		{"qty 10 (tier 3 boundary: 500/item)", 10, 100000, 5000},
		{"qty 15 (tier 3 open-ended: 500/item)", 15, 150000, 7500},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := EvaluateHybridCommission(CommissionEvalInput{
				MerchantID:         merchantID,
				PlatformDefaultPct: 15.0,
				CommissionBase:     tc.lineTot,
				Items: []CommissionLineInput{{
					ProductID: &prodID,
					Name:      "Bulk Pack",
					Quantity:  tc.qty,
					LineTotal: tc.lineTot,
				}},
				Now: time.Now(),
			}, rules)
			if res.TotalCommission != tc.expected {
				t.Fatalf("qty=%d: expected %d, got %d (rate=%s)", tc.qty, tc.expected, res.TotalCommission, res.Lines[0].RateLabel)
			}
		})
	}
}

func TestEvaluateHybridCommission_3LevelPriorityMixedBasket(t *testing.T) {
	merchantID := uuid.New()
	zoneID := uuid.New()
	catDrinks := uuid.New()
	catMain := uuid.New()
	prodPromo := uuid.New()
	prodFlat := uuid.New()
	prodDrink := uuid.New()
	prodMain1 := uuid.New()
	prodMain2 := uuid.New()

	rules := []CommissionRuleSpec{
		// Level 0: Global 18%
		{
			ID:       uuid.New(),
			Name:     "Global 18%",
			RuleType: "global",
			CalcType: "percentage",
			RatePct:  18.0,
			IsActive: true,
		},
		// Level 1: Zone 16%
		{
			ID:       uuid.New(),
			Name:     "Zone 16%",
			RuleType: "zone",
			CalcType: "percentage",
			RatePct:  16.0,
			ZoneID:   &zoneID,
			IsActive: true,
		},
		// Level 2: Store-level flat £1.50/order for fallback items
		{
			ID:         uuid.New(),
			Name:       "Store Flat 150/order",
			RuleType:   "merchant",
			CalcType:   "flat_amount",
			FlatAmount: 150,
			ApplyPer:   "order",
			MerchantID: &merchantID,
			IsActive:   true,
		},
		// Level 3: Global Category (Drinks 10%)
		{
			ID:                uuid.New(),
			Name:              "Drinks Category 10%",
			RuleType:          "category",
			CalcType:          "percentage",
			RatePct:           10.0,
			ProductCategoryID: &catDrinks,
			IsActive:          true,
		},
		// Level 5: Product Promo 2%
		{
			ID:        uuid.New(),
			Name:      "Promo Product 2%",
			RuleType:  "product",
			CalcType:  "percentage",
			RatePct:   2.0,
			ProductID: &prodPromo,
			IsActive:  true,
		},
		// Level 5: Product Flat 50/item
		{
			ID:         uuid.New(),
			Name:       "Flat Product 50/item",
			RuleType:   "product",
			CalcType:   "flat_amount",
			FlatAmount: 50,
			ApplyPer:   "item",
			ProductID:  &prodFlat,
			IsActive:   true,
		},
	}

	// Basket total = 1000 + 2000 + 1000 + 1500 + 500 = 6000
	res := EvaluateHybridCommission(CommissionEvalInput{
		MerchantID:         merchantID,
		ZoneID:             &zoneID,
		PlatformDefaultPct: 15.0,
		CommissionBase:     6000,
		Items: []CommissionLineInput{
			{ProductID: &prodPromo, ProductCategoryID: &catDrinks, Name: "Promo Soda", Quantity: 1, LineTotal: 1000}, // Product 2% -> 20
			{ProductID: &prodFlat, ProductCategoryID: &catMain, Name: "Flat Box", Quantity: 2, LineTotal: 2000},     // Product 50/item * 2 -> 100
			{ProductID: &prodDrink, ProductCategoryID: &catDrinks, Name: "Cola", Quantity: 1, LineTotal: 1000},      // Category 10% -> 100
			{ProductID: &prodMain1, ProductCategoryID: &catMain, Name: "Burger", Quantity: 1, LineTotal: 1500},      // Store fallback (group flat 150 once)
			{ProductID: &prodMain2, ProductCategoryID: &catMain, Name: "Fries", Quantity: 1, LineTotal: 500},        // Store fallback (same order-flat group)
		},
		Now: time.Now(),
	}, rules)

	// Expected total: 20 + 100 + 100 + 150 (applied ONCE across Burger + Fries) = 370
	if res.TotalCommission != 370 {
		t.Fatalf("expected hybrid total commission 370, got %d (lines=%+v)", res.TotalCommission, res.Lines)
	}
	if !res.IsHybrid {
		t.Fatal("expected IsHybrid=true for mixed-rule basket")
	}
	if res.WinningScope != "hybrid" {
		t.Fatalf("expected winning scope 'hybrid', got %q", res.WinningScope)
	}
}

func TestHybridCommission_DoubleEntryJournalBalance(t *testing.T) {
	merchantID := uuid.New()
	driverID := uuid.New()
	cfg := Config{
		DefaultCommissionPct:  15.0,
		RiderDeliverySharePct: 80.0,
		RiderMinDeliveryPay:   2500,
		DiscountFundedBy:      "merchant",
	}

	// Tax-inclusive subtotal 10000 with 1000 tax and 1000 merchant-funded discount => commission base = 8000
	orderIn := OrderInput{
		Subtotal:    10000,
		DeliveryFee: 4000,
		ServiceFee:  500,
		Tax:         1000,
		Discount:    1000,
		Tip:         500,
		Total:       14000, // 10000 + 4000 + 500 + 500 - 1000 (tax inclusive)
		HasDriver:   true,
	}

	baseSp := computeOrderSplitBase(orderIn, cfg)
	if baseSp.Base != 8000 {
		t.Fatalf("expected commission base 8000 (10000 - 1000 tax - 1000 merchant discount), got %d", baseSp.Base)
	}

	rules := []CommissionRuleSpec{
		{
			ID:         uuid.New(),
			Name:       "Tiered Promo",
			RuleType:   "merchant",
			CalcType:   "tiered",
			MerchantID: &merchantID,
			IsActive:   true,
			Tiers: []CommissionTier{
				{MinAmount: 0, MaxAmount: i64Ptr(5000), RateType: "flat_amount", RateValue: 300},
				{MinAmount: 5000, MaxAmount: nil, RateType: "percentage", RateValue: 10.0},
			},
		},
	}

	eval := EvaluateHybridCommission(CommissionEvalInput{
		MerchantID:         merchantID,
		MerchantDefaultPct: f64Ptr(15.0),
		PlatformDefaultPct: 15.0,
		CommissionBase:     baseSp.Base,
		Now:                time.Now(),
	}, rules)

	// 10% of 8000 = 800
	if eval.TotalCommission != 800 {
		t.Fatalf("expected 800 commission on adjusted base 8000, got %d", eval.TotalCommission)
	}

	sp := computeOrderSplitWithAmount(orderIn, cfg, eval.TotalCommission, eval.EffectiveRateBP)
	lines := orderLines(sp, uuid.New(), merchantID, &driverID, false)

	var debits, credits int64
	for _, ln := range lines {
		if ln.Direction == DirDebit {
			debits += ln.Amount
		} else {
			credits += ln.Amount
		}
	}
	if debits != credits {
		t.Fatalf("double-entry journal unbalanced: debits=%d credits=%d lines=%+v", debits, credits, lines)
	}
	if sp.Commission != 800 {
		t.Fatalf("expected split commission 800, got %d", sp.Commission)
	}
	if sp.MerchantNet != 7200 {
		t.Fatalf("expected merchant net 7200, got %d", sp.MerchantNet)
	}
}
