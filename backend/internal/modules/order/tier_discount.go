package order

import (
	"encoding/json"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/kazi/delivery-platform/internal/models"
)

const (
	DiscountModeNone           = "none"
	DiscountModeSingle         = "single"
	DiscountModeTieredQuantity = "tiered_quantity"
	DiscountModeTieredAmount   = "tiered_amount"

	TierRewardUnitPrice  = "unit_price"
	TierRewardFlatOff    = "flat_off"
	TierRewardPercentOff = "percent_off"
)

// ProductDiscountTier defines a single quantity- or amount-based discount tier.
// MinValue is item quantity (integer >= 1) when DiscountMode == "tiered_quantity",
// or minimum line spend in minor currency units when DiscountMode == "tiered_amount".
// RewardValue is minor currency units for "unit_price" / "flat_off", or percentage (0..95) for "percent_off".
type ProductDiscountTier struct {
	MinValue    int64   `json:"min_value"`
	RewardType  string  `json:"reward_type"`
	RewardValue float64 `json:"reward_value"`
	Label       string  `json:"label,omitempty"`
}

// TierDiscountResult is the evaluated server-side discount for a single order line.
type TierDiscountResult struct {
	BaseLineMinor      int64                `json:"base_line_minor"`
	EffectiveLineMinor int64                `json:"effective_line_minor"`
	DiscountMinor      int64                `json:"discount_minor"`
	EffectiveUnitMinor int64                `json:"effective_unit_minor"`
	AppliedTier        *ProductDiscountTier `json:"applied_tier,omitempty"`
	NextTier           *ProductDiscountTier `json:"next_tier,omitempty"`
}

// NormalizeAndValidateDiscountTiers cleans, validates, and sorts product discount tiers ascending by min_value.
func NormalizeAndValidateDiscountTiers(mode string, raw []ProductDiscountTier) (string, []ProductDiscountTier) {
	m := strings.ToLower(strings.TrimSpace(mode))
	switch m {
	case DiscountModeNone, DiscountModeSingle, DiscountModeTieredQuantity, DiscountModeTieredAmount:
	default:
		m = DiscountModeNone
	}
	if m != DiscountModeTieredQuantity && m != DiscountModeTieredAmount {
		return m, []ProductDiscountTier{}
	}

	cleaned := make([]ProductDiscountTier, 0, len(raw))
	for _, t := range raw {
		if t.MinValue <= 0 {
			continue
		}
		rt := strings.ToLower(strings.TrimSpace(t.RewardType))
		switch rt {
		case TierRewardUnitPrice, TierRewardFlatOff, TierRewardPercentOff:
		default:
			continue
		}
		val := t.RewardValue
		if math.IsNaN(val) || math.IsInf(val, 0) || val < 0 {
			continue
		}
		if rt == TierRewardPercentOff {
			if val > 95 {
				val = 95
			}
			if val == 0 {
				continue
			}
		} else if val <= 0 {
			continue
		}
		cleaned = append(cleaned, ProductDiscountTier{
			MinValue:    t.MinValue,
			RewardType:  rt,
			RewardValue: val,
			Label:       strings.TrimSpace(t.Label),
		})
	}

	sort.SliceStable(cleaned, func(i, j int) bool {
		return cleaned[i].MinValue < cleaned[j].MinValue
	})

	// Deduplicate identical min_value keeping the latest entry
	dedup := make([]ProductDiscountTier, 0, len(cleaned))
	for _, t := range cleaned {
		if len(dedup) > 0 && dedup[len(dedup)-1].MinValue == t.MinValue {
			dedup[len(dedup)-1] = t
		} else {
			dedup = append(dedup, t)
		}
	}

	if len(dedup) == 0 {
		return DiscountModeNone, []ProductDiscountTier{}
	}
	return m, dedup
}

func parseProductTiers(raw models.JSON) []ProductDiscountTier {
	if len(raw) == 0 {
		return nil
	}
	var tiers []ProductDiscountTier
	if err := json.Unmarshal(raw, &tiers); err != nil {
		return nil
	}
	return tiers
}

// EvaluateProductTierDiscount computes the authoritative tier discount for a product line at time now.
func EvaluateProductTierDiscount(p models.Product, unitMinor int64, qty int, now time.Time) TierDiscountResult {
	if qty < 0 {
		qty = 0
	}
	if unitMinor < 0 {
		unitMinor = 0
	}
	baseLine := unitMinor * int64(qty)
	res := TierDiscountResult{
		BaseLineMinor:      baseLine,
		EffectiveLineMinor: baseLine,
		DiscountMinor:      0,
		EffectiveUnitMinor: unitMinor,
	}

	mode := strings.ToLower(strings.TrimSpace(p.DiscountMode))
	if mode != DiscountModeTieredQuantity && mode != DiscountModeTieredAmount {
		return res
	}
	if qty == 0 || unitMinor == 0 {
		return res
	}

	// Enforce optional schedule window
	if p.DiscountStartsAt != nil && now.Before(*p.DiscountStartsAt) {
		return res
	}
	if p.DiscountEndsAt != nil && now.After(*p.DiscountEndsAt) {
		return res
	}

	_, tiers := NormalizeAndValidateDiscountTiers(mode, parseProductTiers(p.DiscountTiers))
	if len(tiers) == 0 {
		return res
	}

	metric := int64(qty)
	if mode == DiscountModeTieredAmount {
		metric = baseLine
	}

	var applied *ProductDiscountTier
	var next *ProductDiscountTier
	for i := range tiers {
		if metric >= tiers[i].MinValue {
			tCopy := tiers[i]
			applied = &tCopy
		} else if next == nil {
			tCopy := tiers[i]
			next = &tCopy
		}
	}

	res.AppliedTier = applied
	res.NextTier = next
	if applied == nil {
		return res
	}

	var discount int64
	switch applied.RewardType {
	case TierRewardUnitPrice:
		targetUnit := int64(math.Round(applied.RewardValue))
		if targetUnit < 0 {
			targetUnit = 0
		}
		if targetUnit < unitMinor {
			discount = (unitMinor - targetUnit) * int64(qty)
		}
	case TierRewardFlatOff:
		flat := int64(math.Round(applied.RewardValue))
		if flat > 0 {
			discount = flat
		}
	case TierRewardPercentOff:
		pct := applied.RewardValue
		if pct > 95 {
			pct = 95
		}
		if pct > 0 {
			discount = int64(math.Round(float64(baseLine) * pct / 100.0))
		}
	}

	if discount < 0 {
		discount = 0
	}
	if discount > baseLine {
		discount = baseLine
	}
	res.DiscountMinor = discount
	res.EffectiveLineMinor = baseLine - discount
	if qty > 0 {
		res.EffectiveUnitMinor = res.EffectiveLineMinor / int64(qty)
	}
	return res
}
