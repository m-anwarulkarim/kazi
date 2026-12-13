package sourcing

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/search"
	"gorm.io/gorm"
)

func searchTier1Internal(
	ctx context.Context,
	db *gorm.DB,
	searchClient *search.SearchClient,
	query string,
	countryID *uuid.UUID,
	merchantID *uuid.UUID,
	targetCurrency string,
	settings *ResolvedSettings,
	rates FXRates,
	limit int,
) []SourcingCandidate {
	if db == nil || strings.TrimSpace(query) == "" {
		return []SourcingCandidate{}
	}
	if limit <= 0 || limit > 20 {
		limit = 8
	}

	cleanQ := strings.TrimSpace(query)
	prefix := cleanQ + "%"
	contains := "%" + cleanQ + "%"

	// Optional Meilisearch ID boost when available
	var meiliIDs []string
	if searchClient != nil {
		if res, err := searchClient.SearchProducts(ctx, search.SearchOpts{Query: cleanQ, Limit: int64(limit)}); err == nil && res != nil {
			for _, hit := range res.HitMaps() {
				if rawID, ok := hit["id"]; ok {
					idStr := strings.Trim(string(rawID), `"`)
					if _, uerr := uuid.Parse(idStr); uerr == nil {
						meiliIDs = append(meiliIDs, idStr)
					}
				}
			}
		}
	}

	type row struct {
		ProductID    uuid.UUID `gorm:"column:product_id"`
		MerchantID   uuid.UUID `gorm:"column:merchant_id"`
		MerchantName string    `gorm:"column:merchant_name"`
		Name         string    `gorm:"column:name"`
		Brand        string    `gorm:"column:brand"`
		PriceMinor   int64     `gorm:"column:price_minor"`
		Currency     string    `gorm:"column:currency"`
		ImageURL     string    `gorm:"column:image_url"`
	}

	sql := `
		SELECT
			p.id AS product_id,
			m.id AS merchant_id,
			m.business_name AS merchant_name,
			p.name,
			COALESCE(p.brand, '') AS brand,
			COALESCE(p.price, 0) AS price_minor,
			COALESCE(NULLIF(UPPER(c.currency_code), ''), NULLIF(UPPER(c.currency), ''), 'BDT') AS currency,
			COALESCE(p.image_urls[1], '') AS image_url
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id AND m.deleted_at IS NULL AND m.status = 'active'
		LEFT JOIN countries c ON c.id = m.country_id
		WHERE p.deleted_at IS NULL
		  AND p.is_available = true
		  AND (
			p.name ILIKE ?
			OR COALESCE(p.name_bn, '') ILIKE ?
			OR COALESCE(p.brand, '') ILIKE ?
			OR COALESCE(p.sku, '') ILIKE ?
	`
	args := []any{contains, contains, contains, contains}
	if len(meiliIDs) > 0 {
		sql += ` OR p.id::text IN ? `
		args = append(args, meiliIDs)
	}
	sql += `)`

	if countryID != nil && *countryID != uuid.Nil {
		sql += ` AND m.country_id = ? `
		args = append(args, *countryID)
	}
	if merchantID != nil && *merchantID != uuid.Nil {
		sql += ` AND m.id = ? `
		args = append(args, *merchantID)
	}
	sql += `
		ORDER BY
			CASE WHEN p.name ILIKE ? THEN 0 ELSE 1 END,
			p.price ASC
		LIMIT ?
	`
	args = append(args, prefix, limit)

	var rows []row
	if err := db.WithContext(ctx).Raw(sql, args...).Scan(&rows).Error; err != nil {
		return []SourcingCandidate{}
	}

	out := make([]SourcingCandidate, 0, len(rows))
	for _, r := range rows {
		pid := r.ProductID
		mid := r.MerchantID
		out = append(out, SourcingCandidate{
			Tier:            1,
			SourceName:      r.MerchantName,
			SourceDomain:    "kazi.internal",
			ProductID:       &pid,
			MerchantID:      &mid,
			MerchantName:    r.MerchantName,
			Title:           r.Name,
			Brand:           r.Brand,
			ImageURL:        r.ImageURL,
			InStock:         true,
			ConfidenceScore: 100,
			Pricing:         CalculatePricing(1, r.PriceMinor, 0, r.Currency, targetCurrency, settings, rates),
		})
	}
	return out
}
