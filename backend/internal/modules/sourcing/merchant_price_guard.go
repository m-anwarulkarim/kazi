package sourcing

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const defaultExcessiveMarkupClause = "Merchants sourcing inventory through KAZI Sourcing receive a platform-inclusive Source Price and must price fairly within platform markup guidelines. Excessive or predatory price markups may result in listing removal or temporary store suspension."

// ComputeMerchantVisibleSourcePriceMinor returns the Source Price visible to a merchant:
// - 3rd-party merchants (!isPlatformAffiliate): SourceCostMinor + CommissionMinor (platform commission baked in; raw supplier cost is NEVER exposed)
// - Platform-owned Master Affiliate / Dropship store (isPlatformAffiliate): raw SourceCostMinor
func ComputeMerchantVisibleSourcePriceMinor(p *PriceBreakdown, isPlatformAffiliate bool) int64 {
	if p == nil {
		return 0
	}
	base := p.SourceCostMinor
	if base <= 0 {
		base = p.ItemPriceMinor
	}
	if isPlatformAffiliate {
		return base
	}
	return base + maxInt64(0, p.CommissionMinor)
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

// IsDeliveryPriceUnconfirmed distinguishes genuine free shipping from unscraped/missing shipping on international pages.
func IsDeliveryPriceUnconfirmed(rawShippingMinor int64, shippingExplicitFree bool) bool {
	if rawShippingMinor > 0 {
		return false
	}
	return !shippingExplicitFree
}

// IsPlatformAffiliateMerchant checks merchants.is_platform_affiliate for the given merchant.
func IsPlatformAffiliateMerchant(ctx context.Context, db *gorm.DB, merchantID uuid.UUID) bool {
	if db == nil || merchantID == uuid.Nil {
		return false
	}
	var isAff bool
	_ = db.WithContext(ctx).Raw(
		`SELECT COALESCE(is_platform_affiliate, false) FROM merchants WHERE id = ? LIMIT 1`,
		merchantID,
	).Scan(&isAff).Error
	return isAff
}

type MerchantSourcingPolicy struct {
	MaxMerchantMarkupPct       float64 `json:"max_merchant_markup_pct"`
	ExcessiveMarkupTermsClause string  `json:"excessive_markup_terms_clause"`
	EnableLocalCacheFirst      bool    `json:"enable_local_cache_first"`
}

func LoadMerchantSourcingPolicy(ctx context.Context, db *gorm.DB) MerchantSourcingPolicy {
	pol := MerchantSourcingPolicy{
		MaxMerchantMarkupPct:       35,
		ExcessiveMarkupTermsClause: defaultExcessiveMarkupClause,
		EnableLocalCacheFirst:      true,
	}
	if db == nil {
		return pol
	}
	var rows []struct {
		Key   string `gorm:"column:key"`
		Value string `gorm:"column:value"`
	}
	_ = db.WithContext(ctx).Raw(`
		SELECT key, value FROM system_settings
		WHERE key IN ('sourcing.max_merchant_markup_pct', 'sourcing.excessive_markup_terms_clause', 'sourcing.enable_local_cache_first')
	`).Scan(&rows).Error

	for _, r := range rows {
		raw := strings.TrimSpace(r.Value)
		switch r.Key {
		case "sourcing.max_merchant_markup_pct":
			if f, err := strconv.ParseFloat(strings.Trim(raw, `"`), 64); err == nil && f > 0 && f <= 500 {
				pol.MaxMerchantMarkupPct = f
			}
		case "sourcing.excessive_markup_terms_clause":
			var s string
			if json.Unmarshal([]byte(raw), &s) == nil && strings.TrimSpace(s) != "" {
				pol.ExcessiveMarkupTermsClause = strings.TrimSpace(s)
			} else if clean := strings.Trim(raw, `"`); clean != "" {
				pol.ExcessiveMarkupTermsClause = clean
			}
		case "sourcing.enable_local_cache_first":
			pol.EnableLocalCacheFirst = strings.ToLower(strings.Trim(raw, `"`)) != "false"
		}
	}
	return pol
}
