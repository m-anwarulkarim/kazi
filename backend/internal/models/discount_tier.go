package models

import (
	"encoding/json"
	"math"
	"sort"
	"strings"
	"time"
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

// NormalizeAndValidateDiscountTiers cleans, validates, deduplicates, and sorts tiers ascending by min_value.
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

// MarshalDiscountTiers marshals normalized tiers to models.JSON (always valid JSON array).
func MarshalDiscountTiers(tiers []ProductDiscountTier) JSON {
	if len(tiers) == 0 {
		return JSON("[]")
	}
	b, err := json.Marshal(tiers)
	if err != nil {
		return JSON("[]")
	}
	return JSON(b)
}

// ParseOptionalTimestamp parses an RFC3339 or HTML datetime-local string into *time.Time.
func ParseOptionalTimestamp(raw *string) *time.Time {
	if raw == nil {
		return nil
	}
	s := strings.TrimSpace(*raw)
	if s == "" {
		return nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04"} {
		if ts, err := time.Parse(layout, s); err == nil {
			utc := ts.UTC()
			return &utc
		}
	}
	return nil
}
