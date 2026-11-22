package admin

import (
	"context"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"time"
)

// ── Admin Ad Campaign Management ────────────────────────────────────

type AdminAdCampaignItem struct {
	ID           uuid.UUID  `json:"id" gorm:"column:id"`
	MerchantID   uuid.UUID  `json:"merchant_id" gorm:"column:merchant_id"`
	MerchantName string     `json:"merchant_name" gorm:"column:merchant_name"`
	MerchantSlug string     `json:"merchant_slug" gorm:"column:merchant_slug"`
	Name         string     `json:"name" gorm:"column:name"`
	Type         string     `json:"type" gorm:"column:type"`
	BudgetTotal  int64      `json:"budget_total" gorm:"column:budget_total"`
	BudgetDaily  int64      `json:"budget_daily" gorm:"column:budget_daily"`
	SpentTotal   int64      `json:"spent_total" gorm:"column:spent_total"`
	BidAmount    int64      `json:"bid_amount" gorm:"column:bid_amount"`
	Status       string     `json:"status" gorm:"column:status"`
	Impressions  int64      `json:"impressions" gorm:"column:impressions"`
	Clicks       int64      `json:"clicks" gorm:"column:clicks"`
	Conversions  int64      `json:"conversions" gorm:"column:conversions"`
	StartsAt     *time.Time `json:"starts_at" gorm:"column:starts_at"`
	EndsAt       *time.Time `json:"ends_at" gorm:"column:ends_at"`
	CreatedAt    time.Time  `json:"created_at" gorm:"column:created_at"`
}

type AdminAdsSummary struct {
	TotalCampaigns int64   `json:"total_campaigns" gorm:"column:total_campaigns"`
	ActiveCount    int64   `json:"active_count" gorm:"column:active_count"`
	PausedCount    int64   `json:"paused_count" gorm:"column:paused_count"`
	TotalBudget    int64   `json:"total_budget" gorm:"column:total_budget"`
	TotalSpent     int64   `json:"total_spent" gorm:"column:total_spent"`
	TotalImpr      int64   `json:"total_impressions" gorm:"column:total_impressions"`
	TotalClicks    int64   `json:"total_clicks" gorm:"column:total_clicks"`
	Revenue        float64 `json:"total_ad_revenue" gorm:"column:total_ad_revenue"`
}

func (r *adminRepo) ListAdCampaigns(ctx context.Context, merchantID *uuid.UUID, status, search string, limit, offset int) ([]AdminAdCampaignItem, int64, error) {
	q := r.db.WithContext(ctx).Table("ad_campaigns c").
		Select(`c.id, c.merchant_id,
			COALESCE(m.business_name, m.name, '') AS merchant_name,
			COALESCE(m.slug, '') AS merchant_slug,
			COALESCE(c.name, '') AS name,
			COALESCE(c.type, 'sponsored_search') AS type,
			COALESCE(c.budget_total, 0) AS budget_total,
			COALESCE(c.budget_daily, 0) AS budget_daily,
			COALESCE(c.spent_total, 0) AS spent_total,
			COALESCE(c.bid_amount, 0) AS bid_amount,
			COALESCE(c.status, 'draft') AS status,
			COALESCE(imp.impressions, 0) AS impressions,
			COALESCE(imp.clicks, 0) AS clicks,
			COALESCE(imp.conversions, 0) AS conversions,
			c.starts_at, c.ends_at, c.created_at`).
		Joins("LEFT JOIN merchants m ON m.id = c.merchant_id").
		Joins(`LEFT JOIN (
			SELECT campaign_id,
				COUNT(*) AS impressions,
				SUM(CASE WHEN clicked THEN 1 ELSE 0 END) AS clicks,
				SUM(CASE WHEN converted THEN 1 ELSE 0 END) AS conversions
			FROM ad_impressions GROUP BY campaign_id
		) imp ON imp.campaign_id = c.id`)

	if merchantID != nil {
		q = q.Where("c.merchant_id = ?", *merchantID)
	}
	if status != "" && status != "all" {
		q = q.Where("c.status = ?", status)
	}
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("(c.name ILIKE ? OR m.business_name ILIKE ? OR m.name ILIKE ?)", like, like, like)
	}

	var total int64
	countQ := r.db.WithContext(ctx).Table("ad_campaigns c").
		Joins("LEFT JOIN merchants m ON m.id = c.merchant_id")
	if merchantID != nil {
		countQ = countQ.Where("c.merchant_id = ?", *merchantID)
	}
	if status != "" && status != "all" {
		countQ = countQ.Where("c.status = ?", status)
	}
	if search != "" {
		like := "%" + search + "%"
		countQ = countQ.Where("(c.name ILIKE ? OR m.business_name ILIKE ? OR m.name ILIKE ?)", like, like, like)
	}
	countQ.Count(&total)

	var items []AdminAdCampaignItem
	err := q.Order("c.created_at DESC").Limit(limit).Offset(offset).Scan(&items).Error
	if items == nil {
		items = []AdminAdCampaignItem{}
	}
	return items, total, err
}

func (r *adminRepo) GetAdsSummary(ctx context.Context, merchantID *uuid.UUID) (*AdminAdsSummary, error) {
	q := r.db.WithContext(ctx).Table("ad_campaigns c").
		Select(`COUNT(c.id) AS total_campaigns,
			SUM(CASE WHEN c.status = 'active' THEN 1 ELSE 0 END) AS active_count,
			SUM(CASE WHEN c.status = 'paused' THEN 1 ELSE 0 END) AS paused_count,
			COALESCE(SUM(c.budget_total), 0) AS total_budget,
			COALESCE(SUM(c.spent_total), 0) AS total_spent,
			COALESCE(SUM(imp.impressions), 0) AS total_impressions,
			COALESCE(SUM(imp.clicks), 0) AS total_clicks,
			COALESCE(SUM(CASE WHEN imp.clicked THEN imp.cost ELSE 0 END), 0) AS total_ad_revenue`).
		Joins(`LEFT JOIN (
			SELECT campaign_id, COUNT(*) AS impressions,
				SUM(CASE WHEN clicked THEN 1 ELSE 0 END) AS clicks,
				clicked, cost
			FROM ad_impressions GROUP BY campaign_id, clicked, cost
		) imp ON imp.campaign_id = c.id`)
	if merchantID != nil {
		q = q.Where("c.merchant_id = ?", *merchantID)
	}
	var s AdminAdsSummary
	err := q.Scan(&s).Error
	return &s, err
}

func (r *adminRepo) CreateAdCampaign(ctx context.Context, camp *models.AdCampaign) error {
	return r.db.WithContext(ctx).Create(camp).Error
}

func (r *adminRepo) UpdateAdCampaign(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&models.AdCampaign{}).Where("id = ?", id).Updates(updates).Error
}

func (r *adminRepo) DeleteAdCampaign(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.AdCampaign{}, "id = ?", id).Error
}

func (r *adminRepo) GetAdCampaignByID(ctx context.Context, id uuid.UUID) (*AdminAdCampaignItem, error) {
	var item AdminAdCampaignItem
	err := r.db.WithContext(ctx).Table("ad_campaigns c").
		Select(`c.id, c.merchant_id,
			COALESCE(m.business_name, m.name, '') AS merchant_name,
			COALESCE(m.slug, '') AS merchant_slug,
			COALESCE(c.name, '') AS name,
			COALESCE(c.type, 'sponsored_search') AS type,
			COALESCE(c.budget_total, 0) AS budget_total,
			COALESCE(c.budget_daily, 0) AS budget_daily,
			COALESCE(c.spent_total, 0) AS spent_total,
			COALESCE(c.bid_amount, 0) AS bid_amount,
			COALESCE(c.status, 'draft') AS status,
			COALESCE(imp.impressions, 0) AS impressions,
			COALESCE(imp.clicks, 0) AS clicks,
			COALESCE(imp.conversions, 0) AS conversions,
			c.starts_at, c.ends_at, c.created_at`).
		Joins("LEFT JOIN merchants m ON m.id = c.merchant_id").
		Joins(`LEFT JOIN (
			SELECT campaign_id,
				COUNT(*) AS impressions,
				SUM(CASE WHEN clicked THEN 1 ELSE 0 END) AS clicks,
				SUM(CASE WHEN converted THEN 1 ELSE 0 END) AS conversions
			FROM ad_impressions GROUP BY campaign_id
		) imp ON imp.campaign_id = c.id`).
		Where("c.id = ?", id).
		Take(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}
