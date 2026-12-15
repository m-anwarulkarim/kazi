package admin

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"log"
	"math"
	"sort"
	"time"
)

var (
	ErrRefundNotFound         = errors.New("refund claim not found")
	ErrRefundAlreadyProcessed = errors.New("refund claim has already been processed")
	ErrCommissionRuleNotFound = errors.New("commission rule not found")
	ErrValidation             = errors.New("validation error")
)

// ── Commission Rules ────────────────────────────────────────────────

const commissionRulesSelect = `commission_rules.*,
	COALESCE(rc_c.name, '') AS country_name,
	COALESCE(rc_c.code, '') AS country_code,
	COALESCE(zones.name, '') AS zone_name,
	COALESCE(merchants.business_name, '') AS merchant_name,
	COALESCE(merchants.logo_url, '') AS merchant_logo,
	COALESCE(NULLIF(products.currency, ''), NULLIF(mc_c.currency_code, ''), NULLIF(zc_c.currency_code, ''), NULLIF(rc_c.currency_code, ''), '') AS currency,
	COALESCE(merchant_categories.name, '') AS category_name,
	COALESCE(products.name, '') AS product_name,
	COALESCE(product_categories.name, '') AS product_category_name`

func (r *adminRepo) GetCommissionRules(ctx context.Context) ([]CommissionRule, error) {
	var rules []CommissionRule
	err := r.db.WithContext(ctx).Table("commission_rules").
		Select(commissionRulesSelect).
		Joins("LEFT JOIN countries AS rc_c ON rc_c.id = commission_rules.country_id").
		Joins("LEFT JOIN zones ON zones.id = commission_rules.zone_id").
		Joins("LEFT JOIN cities AS z_city ON z_city.id = zones.city_id").
		Joins("LEFT JOIN countries AS zc_c ON zc_c.id = z_city.country_id").
		Joins("LEFT JOIN merchants ON merchants.id = commission_rules.merchant_id").
		Joins("LEFT JOIN countries AS mc_c ON mc_c.id = merchants.country_id").
		Joins("LEFT JOIN merchant_categories ON merchant_categories.id = commission_rules.category_id").
		Joins("LEFT JOIN products ON products.id = commission_rules.product_id").
		Joins("LEFT JOIN product_categories ON product_categories.id = commission_rules.product_category_id").
		Order("commission_rules.priority DESC, commission_rules.created_at DESC").
		Scan(&rules).Error
	if rules == nil {
		rules = []CommissionRule{}
	}
	return rules, err
}

func (r *adminRepo) GetCommissionRuleByID(ctx context.Context, id uuid.UUID) (*CommissionRule, error) {
	var rules []CommissionRule
	err := r.db.WithContext(ctx).Table("commission_rules").
		Select(commissionRulesSelect).
		Joins("LEFT JOIN countries AS rc_c ON rc_c.id = commission_rules.country_id").
		Joins("LEFT JOIN zones ON zones.id = commission_rules.zone_id").
		Joins("LEFT JOIN cities AS z_city ON z_city.id = zones.city_id").
		Joins("LEFT JOIN countries AS zc_c ON zc_c.id = z_city.country_id").
		Joins("LEFT JOIN merchants ON merchants.id = commission_rules.merchant_id").
		Joins("LEFT JOIN countries AS mc_c ON mc_c.id = merchants.country_id").
		Joins("LEFT JOIN merchant_categories ON merchant_categories.id = commission_rules.category_id").
		Joins("LEFT JOIN products ON products.id = commission_rules.product_id").
		Joins("LEFT JOIN product_categories ON product_categories.id = commission_rules.product_category_id").
		Where("commission_rules.id = ?", id).
		Limit(1).
		Scan(&rules).Error
	if err != nil {
		return nil, err
	}
	if len(rules) == 0 {
		return nil, ErrCommissionRuleNotFound
	}
	return &rules[0], nil
}

func (r *adminRepo) GetCommissionTargets(ctx context.Context) (*CommissionTargetsResponse, error) {
	resp := &CommissionTargetsResponse{
		Countries:         []CommissionTargetCountry{},
		Cities:            []CommissionTargetCity{},
		Zones:             []CommissionTargetZone{},
		Merchants:         []CommissionTargetMerchant{},
		Categories:        []CommissionTargetCategory{},
		Products:          []CommissionTargetProduct{},
		ProductCategories: []CommissionTargetProductCategory{},
	}

	_ = r.db.WithContext(ctx).Raw(`
		SELECT id, code, name, COALESCE(currency_code, 'BDT') AS currency_code
		FROM countries
		WHERE is_active = true
		ORDER BY name ASC
	`).Scan(&resp.Countries).Error
	if resp.Countries == nil {
		resp.Countries = []CommissionTargetCountry{}
	}

	_ = r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT ON (LOWER(TRIM(city_name)))
			TRIM(city_name) AS name,
			COALESCE(country_code, '') AS country_code,
			COALESCE(currency, 'BDT') AS currency
		FROM (
			SELECT ct.name AS city_name, cn.code AS country_code, cn.currency_code AS currency
			FROM cities ct
			LEFT JOIN countries cn ON cn.id = ct.country_id
			WHERE COALESCE(TRIM(ct.name), '') <> ''
			UNION ALL
			SELECT m.city_name, cn.code AS country_code, cn.currency_code AS currency
			FROM merchants m
			LEFT JOIN countries cn ON cn.id = m.country_id
			WHERE m.deleted_at IS NULL AND COALESCE(TRIM(m.city_name), '') <> ''
		) sub
		ORDER BY LOWER(TRIM(city_name)), name ASC
	`).Scan(&resp.Cities).Error
	if resp.Cities == nil {
		resp.Cities = []CommissionTargetCity{}
	}

	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			z.id,
			z.name,
			COALESCE(ct.name, '') AS city_name,
			COALESCE(cn.currency_code, 'BDT') AS currency
		FROM zones z
		LEFT JOIN cities ct ON ct.id = z.city_id
		LEFT JOIN countries cn ON cn.id = ct.country_id
		WHERE z.is_active = true
		ORDER BY z.name ASC
	`).Scan(&resp.Zones).Error; err != nil {
		return nil, err
	}
	if resp.Zones == nil {
		resp.Zones = []CommissionTargetZone{}
	}

	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			m.id,
			m.business_name AS name,
			COALESCE(m.logo_url, '') AS logo_url,
			COALESCE(m.business_type, '') AS business_type,
			m.zone_id,
			COALESCE(z.name, '') AS zone_name,
			COALESCE(cn.currency_code, 'BDT') AS currency,
			COALESCE(m.commission_rate, 15.00) AS commission_rate
		FROM merchants m
		LEFT JOIN zones z ON z.id = m.zone_id
		LEFT JOIN countries cn ON cn.id = m.country_id
		WHERE m.deleted_at IS NULL
		ORDER BY m.business_name ASC
	`).Scan(&resp.Merchants).Error; err != nil {
		return nil, err
	}
	if resp.Merchants == nil {
		resp.Merchants = []CommissionTargetMerchant{}
	}

	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			mc.id,
			mc.name,
			COALESCE(mc.name_bn, '') AS name_bn,
			COALESCE(mc.icon_url, '') AS icon_url,
			COALESCE(v.slug, '') AS vertical_slug
		FROM merchant_categories mc
		LEFT JOIN verticals v ON v.id = mc.vertical_id
		WHERE mc.is_active = true
		ORDER BY mc.sort_order ASC, mc.name ASC
	`).Scan(&resp.Categories).Error; err != nil {
		return nil, err
	}
	if resp.Categories == nil {
		resp.Categories = []CommissionTargetCategory{}
	}

	_ = r.db.WithContext(ctx).Raw(`
		SELECT
			p.id,
			p.merchant_id,
			COALESCE(m.business_name, '') AS merchant_name,
			p.category_id,
			p.name,
			COALESCE(p.image_urls[1], '') AS image_url,
			COALESCE(NULLIF(p.currency, ''), 'BDT') AS currency,
			COALESCE(p.price, 0) AS price
		FROM products p
		LEFT JOIN merchants m ON m.id = p.merchant_id
		WHERE p.deleted_at IS NULL
		ORDER BY p.name ASC
		LIMIT 500
	`).Scan(&resp.Products).Error
	if resp.Products == nil {
		resp.Products = []CommissionTargetProduct{}
	}

	_ = r.db.WithContext(ctx).Raw(`
		SELECT
			pc.id,
			pc.merchant_id,
			COALESCE(m.business_name, '') AS merchant_name,
			pc.name,
			COALESCE(pc.icon_url, '') AS icon_url
		FROM product_categories pc
		LEFT JOIN merchants m ON m.id = pc.merchant_id
		WHERE pc.is_active = true
		ORDER BY pc.name ASC
		LIMIT 500
	`).Scan(&resp.ProductCategories).Error
	if resp.ProductCategories == nil {
		resp.ProductCategories = []CommissionTargetProductCategory{}
	}

	return resp, nil
}

func (r *adminRepo) CreateCommissionRule(ctx context.Context, rule *CommissionRule) error {
	return r.db.WithContext(ctx).Create(rule).Error
}

func (r *adminRepo) UpdateCommissionRule(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	res := r.db.WithContext(ctx).Model(&CommissionRule{}).Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrCommissionRuleNotFound
	}
	return nil
}

func (r *adminRepo) DeleteCommissionRule(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&CommissionRule{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrCommissionRuleNotFound
	}
	return nil
}

func commissionRuleSpecificity(ruleType string) int {
	switch ruleType {
	case "merchant":
		return 4
	case "category":
		return 3
	case "zone":
		return 2
	case "global":
		return 1
	default:
		return 0
	}
}

func (r *adminRepo) ResolveCommission(ctx context.Context, orderAmountPaisa int64, merchantID, zoneID, categoryID *uuid.UUID) (*CommissionResolution, error) {
	if orderAmountPaisa < 0 {
		orderAmountPaisa = 0
	}

	effZoneID := zoneID
	effCategoryID := categoryID
	hasMerchantRate := false
	var merchantRate float64

	if merchantID != nil && *merchantID != uuid.Nil {
		var mRow struct {
			ZoneID         *uuid.UUID `gorm:"column:zone_id"`
			CommissionRate float64    `gorm:"column:commission_rate"`
		}
		res := r.db.WithContext(ctx).Raw(`
			SELECT zone_id, COALESCE(commission_rate, 15.00) AS commission_rate
			FROM merchants
			WHERE id = ?
			LIMIT 1
		`, *merchantID).Scan(&mRow)
		if res.Error == nil && res.RowsAffected > 0 {
			hasMerchantRate = true
			merchantRate = mRow.CommissionRate
			if effZoneID == nil && mRow.ZoneID != nil {
				z := *mRow.ZoneID
				effZoneID = &z
			}
		}

		if effCategoryID == nil {
			var cRow struct {
				CategoryID uuid.UUID `gorm:"column:category_id"`
			}
			cRes := r.db.WithContext(ctx).Raw(`
				SELECT category_id
				FROM merchant_category_map
				WHERE merchant_id = ?
				LIMIT 1
			`, *merchantID).Scan(&cRow)
			if cRes.Error == nil && cRes.RowsAffected > 0 && cRow.CategoryID != uuid.Nil {
				c := cRow.CategoryID
				effCategoryID = &c
			}
		}
	}

	var activeRules []CommissionRule
	err := r.db.WithContext(ctx).Table("commission_rules").
		Select(commissionRulesSelect).
		Joins("LEFT JOIN zones ON zones.id = commission_rules.zone_id").
		Joins("LEFT JOIN merchants ON merchants.id = commission_rules.merchant_id").
		Joins("LEFT JOIN merchant_categories ON merchant_categories.id = commission_rules.category_id").
		Where("commission_rules.is_active = true").
		Where("(commission_rules.starts_at IS NULL OR commission_rules.starts_at <= NOW())").
		Where("(commission_rules.ends_at IS NULL OR commission_rules.ends_at >= NOW())").
		Where("commission_rules.min_order <= ?", orderAmountPaisa).
		Order("commission_rules.priority DESC, commission_rules.created_at DESC").
		Scan(&activeRules).Error
	if err != nil {
		return nil, err
	}

	matched := make([]CommissionRule, 0, len(activeRules))
	for _, rule := range activeRules {
		switch rule.RuleType {
		case "global":
			matched = append(matched, rule)
		case "zone":
			if effZoneID != nil && rule.ZoneID != nil && *rule.ZoneID == *effZoneID {
				matched = append(matched, rule)
			}
		case "category":
			if effCategoryID != nil && rule.CategoryID != nil && *rule.CategoryID == *effCategoryID {
				matched = append(matched, rule)
			}
		case "merchant":
			if merchantID != nil && rule.MerchantID != nil && *rule.MerchantID == *merchantID {
				matched = append(matched, rule)
			}
		}
	}

	sort.SliceStable(matched, func(i, j int) bool {
		if matched[i].Priority != matched[j].Priority {
			return matched[i].Priority > matched[j].Priority
		}
		si := commissionRuleSpecificity(matched[i].RuleType)
		sj := commissionRuleSpecificity(matched[j].RuleType)
		if si != sj {
			return si > sj
		}
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})

	out := &CommissionResolution{
		OrderAmountPaisa: orderAmountPaisa,
		EvaluatedCount:   len(activeRules),
	}

	if len(matched) > 0 {
		winner := matched[0]
		out.MatchedRule = &winner
		out.FallbackUsed = false
		out.CommissionPct = winner.CommissionPct
		out.ServiceFeePaisa = winner.ServiceFee
	} else {
		out.FallbackUsed = true
		out.ServiceFeePaisa = 0
		if hasMerchantRate {
			out.CommissionPct = merchantRate
			out.FallbackSource = "merchant_default"
		} else {
			out.CommissionPct = 15.00
			out.FallbackSource = "platform_default"
		}
	}

	out.CommissionAmountPaisa = int64(math.Round(float64(orderAmountPaisa) * out.CommissionPct / 100.0))
	out.NetToMerchantPaisa = orderAmountPaisa - out.CommissionAmountPaisa
	if out.NetToMerchantPaisa < 0 {
		out.NetToMerchantPaisa = 0
	}

	return out, nil
}

// recordOrderCommissionLedger settles a delivered order through the finance engine (commission,
// rider pay, COD cash liability) which also writes the legacy merchant_commission_ledger row.
func (r *adminRepo) recordOrderCommissionLedger(ctx context.Context, orderID uuid.UUID) {
	if orderID == uuid.Nil {
		return
	}
	if _, err := finance.SettleDeliveredOrder(ctx, r.db, orderID); err != nil {
		log.Printf("[admin] finance settlement failed for order %s: %v", orderID, err)
	}
}
