package admin

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ── Campaigns ───────────────────────────────────────────────────────

func (r *adminRepo) GetCampaigns(ctx context.Context) ([]Campaign, error) {
	var campaigns []Campaign
	err := r.db.WithContext(ctx).Raw(`
		SELECT c.id, c.name, c.campaign_type, c.description, c.discount_type, c.discount_value,
		       c.min_order, c.max_discount, c.budget, c.spent, c.usage_limit,
		       GREATEST(COALESCE(c.used_count, 0), COALESCE(cp.used_count, 0)) AS used_count,
		       c.coupon_code, c.target_audience, c.is_active, c.starts_at, c.ends_at,
		       c.created_by, c.created_at, c.updated_at
		FROM campaigns c
		LEFT JOIN coupons cp ON UPPER(cp.code) = UPPER(COALESCE(c.coupon_code, ''))
		ORDER BY c.created_at DESC
	`).Scan(&campaigns).Error
	if campaigns == nil {
		campaigns = []Campaign{}
	}
	return campaigns, err
}

func (r *adminRepo) GetCampaignByID(ctx context.Context, id uuid.UUID) (*Campaign, error) {
	var c Campaign
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *adminRepo) CreateCampaign(ctx context.Context, c *Campaign) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *adminRepo) UpdateCampaign(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&Campaign{}).Where("id = ?", id).Updates(updates).Error
}

func (r *adminRepo) DeleteCampaign(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&Campaign{}, "id = ?", id).Error
}

// SyncCampaignToCoupon keeps the public checkout `coupons` table in sync with admin `campaigns`
// so every campaign created, edited, paused, or reactivated in /admin/campaigns immediately
// works in checkout (POST /coupons/validate) and public active campaigns (GET /campaigns).
func (r *adminRepo) SyncCampaignToCoupon(ctx context.Context, c *Campaign, oldCode, titleBn, applicableTo string) error {
	if c == nil {
		return nil
	}
	newCode := ""
	if c.CouponCode != nil {
		newCode = strings.ToUpper(strings.TrimSpace(*c.CouponCode))
	}
	oldUpper := strings.ToUpper(strings.TrimSpace(oldCode))
	if oldUpper != "" && oldUpper != newCode {
		_ = r.DeactivateCouponByCode(ctx, oldUpper)
	}
	if newCode == "" {
		return nil
	}

	couponType := strings.ToLower(strings.TrimSpace(c.DiscountType))
	var couponVal int64
	switch couponType {
	case "flat", "fixed":
		couponType = "fixed"
		// Campaign stores major currency integer; coupons.value is in minor units (paisa/pence).
		couponVal = int64(c.DiscountValue) * 100
	case "free_delivery":
		couponType = "free_delivery"
		couponVal = 0
	case "bogo", "buy_one_get_one", "buy_1_get_1":
		couponType = "bogo"
		if c.DiscountValue > 0 {
			couponVal = int64(c.DiscountValue)
		} else {
			couponVal = 100
		}
	case "cashback":
		couponType = "cashback"
		couponVal = int64(c.DiscountValue) * 100
	default:
		couponType = "percentage"
		// coupons.value stores basis points (15% = 1500), matching order.ValidateCoupon and admin UI.
		couponVal = int64(c.DiscountValue) * 100
	}

	appTo := strings.ToLower(strings.TrimSpace(applicableTo))
	switch appTo {
	case "all", "food", "grocery", "pharmacy":
	default:
		appTo = "all"
	}

	var desc interface{}
	if c.Description != nil && strings.TrimSpace(*c.Description) != "" {
		desc = strings.TrimSpace(*c.Description)
	}
	var titleBnVal interface{}
	if strings.TrimSpace(titleBn) != "" {
		titleBnVal = strings.TrimSpace(titleBn)
	}
	var minOrder interface{}
	if c.MinOrder > 0 {
		minOrder = c.MinOrder
	}

	return r.db.WithContext(ctx).Exec(`
		INSERT INTO coupons (
			code, title, title_bn, description, type, value,
			max_discount, min_order_amount, max_uses_total, max_uses_per_user,
			applicable_to, starts_at, expires_at, is_active, created_by
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?, ?, ?)
		ON CONFLICT (code) DO UPDATE SET
			title            = EXCLUDED.title,
			title_bn         = COALESCE(EXCLUDED.title_bn, coupons.title_bn),
			description      = COALESCE(EXCLUDED.description, coupons.description),
			type             = EXCLUDED.type,
			value            = EXCLUDED.value,
			max_discount     = EXCLUDED.max_discount,
			min_order_amount = EXCLUDED.min_order_amount,
			max_uses_total   = EXCLUDED.max_uses_total,
			applicable_to    = EXCLUDED.applicable_to,
			starts_at        = EXCLUDED.starts_at,
			expires_at       = EXCLUDED.expires_at,
			is_active        = EXCLUDED.is_active
	`,
		newCode, c.Name, titleBnVal, desc, couponType, couponVal,
		c.MaxDiscount, minOrder, c.UsageLimit,
		appTo, c.StartsAt, c.EndsAt, c.IsActive, c.CreatedBy,
	).Error
}

func (r *adminRepo) DeactivateCouponByCode(ctx context.Context, code string) error {
	clean := strings.ToUpper(strings.TrimSpace(code))
	if clean == "" {
		return nil
	}
	return r.db.WithContext(ctx).Exec(`UPDATE coupons SET is_active = false WHERE UPPER(code) = ?`, clean).Error
}
