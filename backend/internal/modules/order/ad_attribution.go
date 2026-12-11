package order

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

const adAttributionWindow = 24 * time.Hour

// IsWithinAttributionWindow reports whether a click timestamp falls within the 24h attribution window before orderTime.
func IsWithinAttributionWindow(clickTime, orderTime time.Time) bool {
	if orderTime.Before(clickTime) {
		return false
	}
	return orderTime.Sub(clickTime) <= adAttributionWindow
}

// attributeOrderToAd links a newly placed order to either an explicit ad_click_id or the
// customer's most recent ad click for this merchant within the last 24 hours.
// Writes to ad_conversions (idempotent on order_id), marks ad_impressions.converted = true,
// and charges CPA ad sets if applicable. Failures never fail checkout.
func (s *orderService) attributeOrderToAd(ctx context.Context, ord *models.Order, rawClickID string) {
	if s.db == nil || ord == nil || ord.ID == uuid.Nil || ord.MerchantID == uuid.Nil {
		return
	}

	var matched struct {
		ImpressionID uuid.UUID  `gorm:"column:impression_id"`
		CampaignID   uuid.UUID  `gorm:"column:campaign_id"`
		AdSetID      *uuid.UUID `gorm:"column:ad_set_id"`
		AdID         *uuid.UUID `gorm:"column:ad_id"`
	}

	// 1. Try explicit ad_click_id (within 24h)
	if cid, err := uuid.Parse(strings.TrimSpace(rawClickID)); err == nil && cid != uuid.Nil {
		_ = s.db.WithContext(ctx).Raw(`
			SELECT imp.id AS impression_id, imp.campaign_id, imp.ad_set_id, imp.ad_id
			FROM ad_impressions imp
			JOIN ad_campaigns c ON c.id = imp.campaign_id
			WHERE imp.id = ?
			  AND imp.clicked = true
			  AND imp.created_at >= now() - interval '24 hours'
			  AND (c.merchant_id IS NULL OR c.merchant_id = ?)
			LIMIT 1`, cid, ord.MerchantID,
		).Scan(&matched).Error
	}

	// 2. Fallback: latest click by this customer for this merchant within 24h
	if matched.CampaignID == uuid.Nil && ord.UserID != uuid.Nil {
		_ = s.db.WithContext(ctx).Raw(`
			SELECT imp.id AS impression_id, imp.campaign_id, imp.ad_set_id, imp.ad_id
			FROM ad_impressions imp
			JOIN ad_campaigns c ON c.id = imp.campaign_id
			WHERE imp.user_id = ?
			  AND imp.clicked = true
			  AND imp.created_at >= now() - interval '24 hours'
			  AND c.merchant_id = ?
			ORDER BY imp.created_at DESC
			LIMIT 1`, ord.UserID, ord.MerchantID,
		).Scan(&matched).Error
	}

	if matched.CampaignID == uuid.Nil {
		return
	}

	currency := strings.TrimSpace(ord.Currency)
	if currency == "" {
		currency = "BDT"
	}

	_ = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`
			INSERT INTO ad_conversions (
				id, campaign_id, ad_set_id, ad_id, impression_id,
				order_id, merchant_id, user_id, attributed_revenue, currency_code, created_at
			)
			VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, ?, ?, ?, now())
			ON CONFLICT (order_id) DO NOTHING`,
			matched.CampaignID, matched.AdSetID, matched.AdID, matched.ImpressionID,
			ord.ID, ord.MerchantID, ord.UserID, ord.TotalAmount, currency,
		)
		if res.Error != nil || res.RowsAffected == 0 {
			return res.Error
		}

		// Mark impression converted
		_ = tx.Exec(`UPDATE ad_impressions SET converted = true WHERE id = ?`, matched.ImpressionID).Error

		// If linked ad_set uses CPA bid model, charge the CPA bid atomically
		if matched.AdSetID != nil && *matched.AdSetID != uuid.Nil {
			var adSet struct {
				BidModel   string `gorm:"column:bid_model"`
				BidAmount  int64  `gorm:"column:bid_amount"`
				BudgetType string `gorm:"column:budget_type"`
				Budget     int64  `gorm:"column:budget"`
				Spent      int64  `gorm:"column:spent"`
			}
			if err := tx.Raw(`
				SELECT COALESCE(bid_model,'cpc') AS bid_model, COALESCE(bid_amount,0) AS bid_amount,
				       COALESCE(budget_type,'daily') AS budget_type, COALESCE(budget,0) AS budget, COALESCE(spent,0) AS spent
				FROM ad_sets WHERE id = ? FOR UPDATE`, *matched.AdSetID,
			).Take(&adSet).Error; err == nil && strings.EqualFold(adSet.BidModel, "cpa") && adSet.BidAmount > 0 {
				_ = tx.Exec(`UPDATE ad_sets SET spent = spent + ?, updated_at = now() WHERE id = ?`, adSet.BidAmount, *matched.AdSetID).Error
				_ = tx.Exec(`UPDATE ad_campaigns SET spent_total = spent_total + ?, updated_at = now() WHERE id = ?`, adSet.BidAmount, matched.CampaignID).Error
				_ = tx.Exec(`UPDATE ad_impressions SET cost = cost + ? WHERE id = ?`, adSet.BidAmount, matched.ImpressionID).Error
				if strings.EqualFold(adSet.BudgetType, "daily") {
					_ = tx.Exec(`
						INSERT INTO ad_daily_spend (ad_set_id, spend_date, spent, updated_at)
						VALUES (?, CURRENT_DATE, ?, now())
						ON CONFLICT (ad_set_id, spend_date)
						DO UPDATE SET spent = ad_daily_spend.spent + EXCLUDED.spent, updated_at = now()`,
						*matched.AdSetID, adSet.BidAmount,
					).Error
				}
			}
		}
		return nil
	})
}
