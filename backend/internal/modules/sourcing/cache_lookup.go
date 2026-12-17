package sourcing

import (
	"context"
	"encoding/json"
	"strings"

	"gorm.io/gorm"
)

type cachedSupplierRow struct {
	SourceTier               int     `gorm:"column:source_tier"`
	SourceDomain             string  `gorm:"column:source_domain"`
	SourceURL                string  `gorm:"column:source_url"`
	Title                    string  `gorm:"column:title"`
	Description              string  `gorm:"column:description"`
	Brand                    string  `gorm:"column:brand"`
	ImagesJSON               string  `gorm:"column:images_json"`
	RawPriceMinor            int64   `gorm:"column:raw_price_minor"`
	Currency                 string  `gorm:"column:currency"`
	Availability             string  `gorm:"column:availability"`
	DeliveryPriceUnconfirmed bool    `gorm:"column:delivery_price_unconfirmed"`
	Similarity               float64 `gorm:"column:similarity"`
	SupplierBoost            int     `gorm:"column:supplier_boost"`
}

// SearchLocalSupplierCache queries external_product_cache via pg_trgm before launching slow external scrapes,
// boosting verified domains in sourcing_supplier_websites.
func SearchLocalSupplierCache(
	ctx context.Context,
	db *gorm.DB,
	query string,
	targetCountry string,
	targetCurrency string,
	settings *ResolvedSettings,
	rates FXRates,
	limit int,
) []SourcingCandidate {
	if db == nil || strings.TrimSpace(query) == "" {
		return nil
	}
	pol := LoadMerchantSourcingPolicy(ctx, db)
	if !pol.EnableLocalCacheFirst {
		return nil
	}
	if limit <= 0 {
		limit = 8
	}

	var rows []cachedSupplierRow
	err := db.WithContext(ctx).Raw(`
		SELECT e.source_tier, e.source_domain, e.source_url, e.title,
		       COALESCE(e.description, '') AS description,
		       COALESCE(e.brand, '') AS brand,
		       COALESCE(e.images::text, '[]') AS images_json,
		       e.raw_price_minor, COALESCE(NULLIF(e.currency, ''), 'GBP') AS currency,
		       COALESCE(e.availability, 'in_stock') AS availability,
		       COALESCE(e.delivery_price_unconfirmed, false) AS delivery_price_unconfirmed,
		       similarity(LOWER(e.title), LOWER(?)) AS similarity,
		       CASE WHEN sw.id IS NOT NULL THEN COALESCE(sw.priority, 50) ELSE 0 END AS supplier_boost
		FROM external_product_cache e
		LEFT JOIN sourcing_supplier_websites sw
		       ON LOWER(sw.domain) = LOWER(e.source_domain)
		      AND sw.status IN ('active', 'temporary_active')
		WHERE e.raw_price_minor > 0
		  AND e.expires_at > NOW() - INTERVAL '7 days'
		  AND similarity(LOWER(e.title), LOWER(?)) >= 0.36
		ORDER BY (sw.id IS NOT NULL) DESC, similarity DESC, e.raw_price_minor ASC
		LIMIT ?
	`, query, query, limit).Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil
	}

	out := make([]SourcingCandidate, 0, len(rows))
	for _, r := range rows {
		var imgs []string
		_ = json.Unmarshal([]byte(r.ImagesJSON), &imgs)
		primaryImg := ""
		if len(imgs) > 0 {
			primaryImg = imgs[0]
		}
		pb := CalculatePricing(r.SourceTier, r.RawPriceMinor, 0, r.Currency, targetCurrency, settings, rates)
		if pb != nil {
			pb.DeliveryPriceUnconfirmed = r.DeliveryPriceUnconfirmed
		}
		conf := int(r.Similarity * 100)
		if conf < 60 {
			conf = 60
		}
		if conf > 98 {
			conf = 98
		}
		out = append(out, SourcingCandidate{
			Tier:                     r.SourceTier,
			SourceName:               r.SourceDomain,
			SourceDomain:             r.SourceDomain,
			SourceURL:                r.SourceURL,
			Title:                    r.Title,
			Brand:                    r.Brand,
			ImageURL:                 primaryImg,
			ImageURLs:                imgs,
			Description:              r.Description,
			InStock:                  strings.ToLower(r.Availability) != "out_of_stock",
			ConfidenceScore:          conf,
			OriginCountry:            strings.ToUpper(targetCountry),
			DeliveryMethod:           "Global Express",
			ETALabel:                 "3-7 days",
			Deliverable:              true,
			DeliveryPriceUnconfirmed: r.DeliveryPriceUnconfirmed,
			Pricing:                  pb,
		})
	}
	return out
}
