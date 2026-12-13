package order

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

func mustJSON(t *testing.T, v interface{}) models.JSON {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal json: %v", err)
	}
	return models.JSON(b)
}

func TestEvaluateProductTierDiscount_QuantityUnitPriceAndClamping(t *testing.T) {
	now := time.Now().UTC()
	p := models.Product{
		ID:           uuid.New(),
		Name:         "Organic Milk 1L",
		Price:        10000, // 100.00 BDT
		Currency:     "BDT",
		DiscountMode: DiscountModeTieredQuantity,
		DiscountTiers: mustJSON(t, []ProductDiscountTier{
			{MinValue: 6, RewardType: TierRewardUnitPrice, RewardValue: 8500},
			{MinValue: 3, RewardType: TierRewardUnitPrice, RewardValue: 9000},
		}),
	}

	// Below first tier: qty 2 -> no discount, next tier = 3
	r2 := EvaluateProductTierDiscount(p, p.Price, 2, now)
	if r2.DiscountMinor != 0 || r2.EffectiveLineMinor != 20000 {
		t.Fatalf("qty=2 expected 0 discount / 20000 line, got %d / %d", r2.DiscountMinor, r2.EffectiveLineMinor)
	}
	if r2.NextTier == nil || r2.NextTier.MinValue != 3 {
		t.Fatalf("qty=2 expected next tier min=3, got %+v", r2.NextTier)
	}

	// Hits first tier: qty 3 -> 90.00/ea = 270.00 (discount 30.00), next tier = 6
	r3 := EvaluateProductTierDiscount(p, p.Price, 3, now)
	if r3.DiscountMinor != 3000 || r3.EffectiveLineMinor != 27000 || r3.EffectiveUnitMinor != 9000 {
		t.Fatalf("qty=3 expected 3000 discount / 27000 line / 9000 unit, got %+v", r3)
	}
	if r3.AppliedTier == nil || r3.AppliedTier.MinValue != 3 || r3.NextTier == nil || r3.NextTier.MinValue != 6 {
		t.Fatalf("qty=3 unexpected tier pointers: applied=%+v next=%+v", r3.AppliedTier, r3.NextTier)
	}

	// Hits highest tier: qty 6 -> 85.00/ea = 510.00 (discount 90.00), next tier = nil
	r6 := EvaluateProductTierDiscount(p, p.Price, 6, now)
	if r6.DiscountMinor != 9000 || r6.EffectiveLineMinor != 51000 || r6.NextTier != nil {
		t.Fatalf("qty=6 expected 9000 discount / 51000 line / nil next, got %+v", r6)
	}
}

func TestEvaluateProductTierDiscount_AmountMultiCurrencyGBP(t *testing.T) {
	now := time.Now().UTC()
	p := models.Product{
		ID:           uuid.New(),
		Name:         "Artisan Coffee Beans",
		Price:        1500, // £15.00
		Currency:     "GBP",
		DiscountMode: DiscountModeTieredAmount,
		DiscountTiers: mustJSON(t, []ProductDiscountTier{
			{MinValue: 3000, RewardType: TierRewardFlatOff, RewardValue: 500},   // Spend £30+ -> £5 off
			{MinValue: 6000, RewardType: TierRewardPercentOff, RewardValue: 20}, // Spend £60+ -> 20% off
		}),
	}

	// Spend £15 -> no discount
	r1 := EvaluateProductTierDiscount(p, p.Price, 1, now)
	if r1.DiscountMinor != 0 || r1.EffectiveLineMinor != 1500 {
		t.Fatalf("£15 expected 0 discount, got %+v", r1)
	}

	// Spend £30 (qty 2) -> £5 off = £25
	r2 := EvaluateProductTierDiscount(p, p.Price, 2, now)
	if r2.DiscountMinor != 500 || r2.EffectiveLineMinor != 2500 {
		t.Fatalf("£30 expected 500 discount / 2500 line, got %+v", r2)
	}

	// Spend £60 (qty 4) -> 20% off = £12 off = £48
	r4 := EvaluateProductTierDiscount(p, p.Price, 4, now)
	if r4.DiscountMinor != 1200 || r4.EffectiveLineMinor != 4800 {
		t.Fatalf("£60 expected 1200 discount / 4800 line, got %+v", r4)
	}
}

func TestEvaluateProductTierDiscount_ScheduleAndClamping(t *testing.T) {
	now := time.Now().UTC()
	future := now.Add(2 * time.Hour)
	past := now.Add(-2 * time.Hour)

	pFuture := models.Product{
		Price:            1000,
		DiscountMode:     DiscountModeTieredQuantity,
		DiscountStartsAt: &future,
		DiscountTiers:    mustJSON(t, []ProductDiscountTier{{MinValue: 1, RewardType: TierRewardPercentOff, RewardValue: 50}}),
	}
	if r := EvaluateProductTierDiscount(pFuture, 1000, 2, now); r.DiscountMinor != 0 {
		t.Fatalf("future schedule should not apply, got %+v", r)
	}

	pExpired := models.Product{
		Price:          1000,
		DiscountMode:   DiscountModeTieredQuantity,
		DiscountEndsAt: &past,
		DiscountTiers:  mustJSON(t, []ProductDiscountTier{{MinValue: 1, RewardType: TierRewardPercentOff, RewardValue: 50}}),
	}
	if r := EvaluateProductTierDiscount(pExpired, 1000, 2, now); r.DiscountMinor != 0 {
		t.Fatalf("expired schedule should not apply, got %+v", r)
	}

	// Clamping: percent_off > 95 is clamped to 95%, flat_off > lineTotal is clamped to baseLine
	pClampPct := models.Product{
		Price:         1000,
		DiscountMode:  DiscountModeTieredQuantity,
		DiscountTiers: mustJSON(t, []ProductDiscountTier{{MinValue: 1, RewardType: TierRewardPercentOff, RewardValue: 150}}),
	}
	if r := EvaluateProductTierDiscount(pClampPct, 1000, 1, now); r.DiscountMinor != 950 || r.EffectiveLineMinor != 50 {
		t.Fatalf("expected 95%% clamp (950/50), got %+v", r)
	}

	pClampFlat := models.Product{
		Price:         1000,
		DiscountMode:  DiscountModeTieredAmount,
		DiscountTiers: mustJSON(t, []ProductDiscountTier{{MinValue: 500, RewardType: TierRewardFlatOff, RewardValue: 9999}}),
	}
	if r := EvaluateProductTierDiscount(pClampFlat, 1000, 1, now); r.DiscountMinor != 1000 || r.EffectiveLineMinor != 0 {
		t.Fatalf("expected flat_off clamped to baseLine (1000/0), got %+v", r)
	}
}
