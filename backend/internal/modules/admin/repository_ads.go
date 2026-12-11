package admin

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

// ── Admin Meta Ads Manager Structs ──────────────────────────────────

type AdminAdCampaignItem struct {
	ID           uuid.UUID  `json:"id" gorm:"column:id"`
	MerchantID   *uuid.UUID `json:"merchant_id" gorm:"column:merchant_id"`
	CountryID    *uuid.UUID `json:"country_id" gorm:"column:country_id"`
	CurrencyCode string     `json:"currency_code" gorm:"column:currency_code"`
	ServiceSlug  *string    `json:"service_slug" gorm:"column:service_slug"`
	MerchantName string     `json:"merchant_name" gorm:"column:merchant_name"`
	MerchantSlug string     `json:"merchant_slug" gorm:"column:merchant_slug"`
	Name         string     `json:"name" gorm:"column:name"`
	Type         string     `json:"type" gorm:"column:type"`
	Objective    string     `json:"objective" gorm:"column:objective"`
	BuyingType   string     `json:"buying_type" gorm:"column:buying_type"`
	BudgetType   string     `json:"budget_type" gorm:"column:budget_type"`
	BudgetTotal  int64      `json:"budget_total" gorm:"column:budget_total"`
	BudgetDaily  int64      `json:"budget_daily" gorm:"column:budget_daily"`
	SpentTotal        int64      `json:"spent_total" gorm:"column:spent_total"`
	LockedBudget      int64      `json:"locked_budget" gorm:"column:locked_budget"`
	RefundedBudget    int64      `json:"refunded_budget" gorm:"column:refunded_budget"`
	BidAmount         int64      `json:"bid_amount" gorm:"column:bid_amount"`
	Status            string     `json:"status" gorm:"column:status"`
	ApprovalStatus    string     `json:"approval_status" gorm:"column:approval_status"`
	RejectionReason   *string    `json:"rejection_reason,omitempty" gorm:"column:rejection_reason"`
	AdSetsCount       int64      `json:"ad_sets_count" gorm:"column:ad_sets_count"`
	AdsCount          int64      `json:"ads_count" gorm:"column:ads_count"`
	Impressions       int64      `json:"impressions" gorm:"column:impressions"`
	Clicks            int64      `json:"clicks" gorm:"column:clicks"`
	Conversions       int64      `json:"conversions" gorm:"column:conversions"`
	AttributedOrders  int64      `json:"attributed_orders" gorm:"column:attributed_orders"`
	AttributedRevenue int64      `json:"attributed_revenue" gorm:"column:attributed_revenue"`
	CTRPct            float64    `json:"ctr_pct" gorm:"-"`
	ROAS              float64    `json:"roas" gorm:"-"`
	StartsAt          *time.Time `json:"starts_at" gorm:"column:starts_at"`
	EndsAt       *time.Time `json:"ends_at" gorm:"column:ends_at"`
	CreatedAt    time.Time  `json:"created_at" gorm:"column:created_at"`
}

type AdminAdSetItem struct {
	ID           uuid.UUID   `json:"id" gorm:"column:id"`
	CampaignID   uuid.UUID   `json:"campaign_id" gorm:"column:campaign_id"`
	CampaignName string      `json:"campaign_name" gorm:"column:campaign_name"`
	MerchantID   *uuid.UUID  `json:"merchant_id" gorm:"column:merchant_id"`
	MerchantName string      `json:"merchant_name" gorm:"column:merchant_name"`
	Name         string      `json:"name" gorm:"column:name"`
	Status       string      `json:"status" gorm:"column:status"`
	BidModel     string      `json:"bid_model" gorm:"column:bid_model"`
	BidAmount    int64       `json:"bid_amount" gorm:"column:bid_amount"`
	BudgetType   string      `json:"budget_type" gorm:"column:budget_type"`
	Budget       int64       `json:"budget" gorm:"column:budget"`
	Spent        int64       `json:"spent" gorm:"column:spent"`
	Placements   models.JSON `json:"placements" gorm:"column:placements"`
	AudienceType string      `json:"audience_type" gorm:"column:audience_type"`
	Targeting    models.JSON `json:"targeting" gorm:"column:targeting"`
	AdsCount     int64       `json:"ads_count" gorm:"column:ads_count"`
	Impressions  int64       `json:"impressions" gorm:"column:impressions"`
	Clicks       int64       `json:"clicks" gorm:"column:clicks"`
	Conversions  int64       `json:"conversions" gorm:"column:conversions"`
	CTRPct       float64     `json:"ctr_pct" gorm:"-"`
	StartsAt     *time.Time  `json:"starts_at" gorm:"column:starts_at"`
	EndsAt       *time.Time  `json:"ends_at" gorm:"column:ends_at"`
	CreatedAt    time.Time   `json:"created_at" gorm:"column:created_at"`
}

type AdminAdCreativeItem struct {
	ID            uuid.UUID   `json:"id" gorm:"column:id"`
	CampaignID    uuid.UUID   `json:"campaign_id" gorm:"column:campaign_id"`
	CampaignName  string      `json:"campaign_name" gorm:"column:campaign_name"`
	AdSetID       uuid.UUID   `json:"ad_set_id" gorm:"column:ad_set_id"`
	AdSetName     string      `json:"ad_set_name" gorm:"column:ad_set_name"`
	MerchantID    *uuid.UUID  `json:"merchant_id" gorm:"column:merchant_id"`
	MerchantName  string      `json:"merchant_name" gorm:"column:merchant_name"`
	Name          string      `json:"name" gorm:"column:name"`
	Status        string      `json:"status" gorm:"column:status"`
	Format        string      `json:"format" gorm:"column:format"`
	Headline      *string     `json:"headline" gorm:"column:headline"`
	Body          *string     `json:"body" gorm:"column:body"`
	MediaURL      *string     `json:"media_url" gorm:"column:media_url"`
	CarouselCards models.JSON `json:"carousel_cards" gorm:"column:carousel_cards"`
	CTAText       *string     `json:"cta_text" gorm:"column:cta_text"`
	CTALink       *string     `json:"cta_link" gorm:"column:cta_link"`
	StylePreset   *string     `json:"style_preset" gorm:"column:style_preset"`
	Impressions   int64       `json:"impressions" gorm:"column:impressions"`
	Clicks        int64       `json:"clicks" gorm:"column:clicks"`
	Conversions   int64       `json:"conversions" gorm:"column:conversions"`
	CTRPct        float64     `json:"ctr_pct" gorm:"-"`
	CreatedAt     time.Time   `json:"created_at" gorm:"column:created_at"`
}

type AdminAdsSummary struct {
	TotalCampaigns     int64   `json:"total_campaigns" gorm:"column:total_campaigns"`
	ActiveCount        int64   `json:"active_count" gorm:"column:active_count"`
	PausedCount        int64   `json:"paused_count" gorm:"column:paused_count"`
	PendingReviewCount int64   `json:"pending_review_count" gorm:"column:pending_review_count"`
	TotalAdSets        int64   `json:"total_ad_sets" gorm:"column:total_ad_sets"`
	TotalAds           int64   `json:"total_ads" gorm:"column:total_ads"`
	TotalBudget        int64   `json:"total_budget" gorm:"column:total_budget"`
	TotalSpent         int64   `json:"total_spent" gorm:"column:total_spent"`
	TotalImpr          int64   `json:"total_impressions" gorm:"column:total_impressions"`
	TotalClicks        int64   `json:"total_clicks" gorm:"column:total_clicks"`
	TotalConv          int64   `json:"total_conversions" gorm:"column:total_conversions"`
	AttributedOrders   int64   `json:"attributed_orders" gorm:"column:attributed_orders"`
	AttributedRevenue  int64   `json:"attributed_revenue" gorm:"column:attributed_revenue"`
	AverageCTR         float64 `json:"avg_ctr" gorm:"column:avg_ctr"`
	Revenue            float64 `json:"total_ad_revenue" gorm:"column:total_ad_revenue"`
	ROAS               float64 `json:"roas" gorm:"column:roas"`
}

// ── Level 1: Campaigns ──────────────────────────────────────────────

func (r *adminRepo) ListAdCampaigns(ctx context.Context, merchantID *uuid.UUID, status, search string, limit, offset int) ([]AdminAdCampaignItem, int64, error) {
	gc := middleware.GetGeoContextFromContext(ctx)
	var geoCountryID *uuid.UUID
	if gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		cid := gc.CountryID
		geoCountryID = &cid
	}

	q := r.db.WithContext(ctx).Table("ad_campaigns c").
		Select(`c.id, c.merchant_id, c.country_id, COALESCE(c.currency_code, 'BDT') AS currency_code, c.service_slug,
			COALESCE(m.business_name, 'KAZI SuperApp') AS merchant_name,
			COALESCE(m.slug, '') AS merchant_slug,
			COALESCE(c.name, '') AS name,
			COALESCE(c.type, 'sponsored_search') AS type,
			COALESCE(c.objective, 'traffic') AS objective,
			COALESCE(c.buying_type, 'auction') AS buying_type,
			COALESCE(c.budget_type, 'adset') AS budget_type,
			COALESCE(c.budget_total, 0) AS budget_total,
			COALESCE(c.budget_daily, 0) AS budget_daily,
			COALESCE(c.spent_total, 0) AS spent_total,
			COALESCE(c.locked_budget, 0) AS locked_budget,
			COALESCE(c.refunded_budget, 0) AS refunded_budget,
			COALESCE(c.bid_amount, 0) AS bid_amount,
			COALESCE(c.status, 'draft') AS status,
			COALESCE(c.approval_status, 'approved') AS approval_status,
			c.rejection_reason,
			COALESCE(s.set_count, 0) AS ad_sets_count,
			COALESCE(a.ad_count, 0) AS ads_count,
			COALESCE(imp.impressions, 0) AS impressions,
			COALESCE(imp.clicks, 0) AS clicks,
			COALESCE(imp.conversions, 0) AS conversions,
			COALESCE(conv.attributed_orders, 0) AS attributed_orders,
			COALESCE(conv.attributed_revenue, 0) AS attributed_revenue,
			c.starts_at, c.ends_at, c.created_at`).
		Joins("LEFT JOIN merchants m ON m.id = c.merchant_id").
		Joins(`LEFT JOIN (
			SELECT campaign_id, COUNT(*) AS set_count FROM ad_sets GROUP BY campaign_id
		) s ON s.campaign_id = c.id`).
		Joins(`LEFT JOIN (
			SELECT campaign_id, COUNT(*) AS ad_count FROM ads GROUP BY campaign_id
		) a ON a.campaign_id = c.id`).
		Joins(`LEFT JOIN (
			SELECT campaign_id,
				COUNT(*) AS impressions,
				SUM(CASE WHEN clicked THEN 1 ELSE 0 END) AS clicks,
				SUM(CASE WHEN converted THEN 1 ELSE 0 END) AS conversions
			FROM ad_impressions GROUP BY campaign_id
		) imp ON imp.campaign_id = c.id`).
		Joins(`LEFT JOIN (
			SELECT campaign_id, COUNT(*) AS attributed_orders, COALESCE(SUM(attributed_revenue), 0) AS attributed_revenue
			FROM ad_conversions GROUP BY campaign_id
		) conv ON conv.campaign_id = c.id`)

	if merchantID != nil {
		q = q.Where("c.merchant_id = ?", *merchantID)
	}
	if geoCountryID != nil {
		q = q.Where("(c.country_id IS NULL OR c.country_id = ? OR m.country_id = ?)", *geoCountryID, *geoCountryID)
	}
	if status != "" && status != "all" {
		if status == "pending_review" || status == "rejected" {
			q = q.Where("c.approval_status = ?", status)
		} else {
			q = q.Where("c.status = ?", status)
		}
	}
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("(c.name ILIKE ? OR m.business_name ILIKE ?)", like, like)
	}

	var total int64
	countQ := r.db.WithContext(ctx).Table("ad_campaigns c").
		Joins("LEFT JOIN merchants m ON m.id = c.merchant_id")
	if merchantID != nil {
		countQ = countQ.Where("c.merchant_id = ?", *merchantID)
	}
	if geoCountryID != nil {
		countQ = countQ.Where("(c.country_id IS NULL OR c.country_id = ? OR m.country_id = ?)", *geoCountryID, *geoCountryID)
	}
	if status != "" && status != "all" {
		if status == "pending_review" || status == "rejected" {
			countQ = countQ.Where("c.approval_status = ?", status)
		} else {
			countQ = countQ.Where("c.status = ?", status)
		}
	}
	if search != "" {
		like := "%" + search + "%"
		countQ = countQ.Where("(c.name ILIKE ? OR m.business_name ILIKE ?)", like, like)
	}
	countQ.Count(&total)

	var items []AdminAdCampaignItem
	err := q.Order("c.created_at DESC").Limit(limit).Offset(offset).Scan(&items).Error
	if items == nil {
		items = []AdminAdCampaignItem{}
	}
	for i := range items {
		if items[i].Impressions > 0 {
			items[i].CTRPct = float64(items[i].Clicks) / float64(items[i].Impressions) * 100
		}
		if items[i].AttributedOrders > items[i].Conversions {
			items[i].Conversions = items[i].AttributedOrders
		}
		if items[i].SpentTotal > 0 && items[i].AttributedRevenue > 0 {
			items[i].ROAS = float64(items[i].AttributedRevenue) / float64(items[i].SpentTotal)
		}
	}
	return items, total, err
}

func (r *adminRepo) GetAdCampaignByID(ctx context.Context, id uuid.UUID) (*AdminAdCampaignItem, error) {
	var item AdminAdCampaignItem
	err := r.db.WithContext(ctx).Table("ad_campaigns c").
		Select(`c.id, c.merchant_id, c.country_id, COALESCE(c.currency_code, 'BDT') AS currency_code, c.service_slug,
			COALESCE(m.business_name, 'KAZI SuperApp') AS merchant_name,
			COALESCE(m.slug, '') AS merchant_slug,
			COALESCE(c.name, '') AS name,
			COALESCE(c.type, 'sponsored_search') AS type,
			COALESCE(c.objective, 'traffic') AS objective,
			COALESCE(c.buying_type, 'auction') AS buying_type,
			COALESCE(c.budget_type, 'adset') AS budget_type,
			COALESCE(c.budget_total, 0) AS budget_total,
			COALESCE(c.budget_daily, 0) AS budget_daily,
			COALESCE(c.spent_total, 0) AS spent_total,
			COALESCE(c.bid_amount, 0) AS bid_amount,
			COALESCE(c.status, 'draft') AS status,
			COALESCE(s.set_count, 0) AS ad_sets_count,
			COALESCE(a.ad_count, 0) AS ads_count,
			COALESCE(imp.impressions, 0) AS impressions,
			COALESCE(imp.clicks, 0) AS clicks,
			COALESCE(imp.conversions, 0) AS conversions,
			c.starts_at, c.ends_at, c.created_at`).
		Joins("LEFT JOIN merchants m ON m.id = c.merchant_id").
		Joins(`LEFT JOIN (
			SELECT campaign_id, COUNT(*) AS set_count FROM ad_sets GROUP BY campaign_id
		) s ON s.campaign_id = c.id`).
		Joins(`LEFT JOIN (
			SELECT campaign_id, COUNT(*) AS ad_count FROM ads GROUP BY campaign_id
		) a ON a.campaign_id = c.id`).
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
	if item.Impressions > 0 {
		item.CTRPct = float64(item.Clicks) / float64(item.Impressions) * 100
	}
	return &item, nil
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

// ── Level 2: Ad Sets ────────────────────────────────────────────────

func (r *adminRepo) ListAdSets(ctx context.Context, campaignID, merchantID *uuid.UUID, status, search string, limit, offset int) ([]AdminAdSetItem, int64, error) {
	q := r.db.WithContext(ctx).Table("ad_sets s").
		Select(`s.id, s.campaign_id,
			COALESCE(c.name, 'Untitled Campaign') AS campaign_name,
			s.merchant_id,
			COALESCE(m.business_name, 'KAZI SuperApp') AS merchant_name,
			s.name, s.status, s.bid_model, s.bid_amount, s.budget_type, s.budget, s.spent,
			s.placements, s.audience_type, s.targeting,
			COALESCE(a.ad_count, 0) AS ads_count,
			COALESCE(imp.impressions, 0) AS impressions,
			COALESCE(imp.clicks, 0) AS clicks,
			COALESCE(imp.conversions, 0) AS conversions,
			s.starts_at, s.ends_at, s.created_at`).
		Joins("LEFT JOIN ad_campaigns c ON c.id = s.campaign_id").
		Joins("LEFT JOIN merchants m ON m.id = s.merchant_id").
		Joins(`LEFT JOIN (
			SELECT ad_set_id, COUNT(*) AS ad_count FROM ads GROUP BY ad_set_id
		) a ON a.ad_set_id = s.id`).
		Joins(`LEFT JOIN (
			SELECT ad_set_id,
				COUNT(*) AS impressions,
				SUM(CASE WHEN clicked THEN 1 ELSE 0 END) AS clicks,
				SUM(CASE WHEN converted THEN 1 ELSE 0 END) AS conversions
			FROM ad_impressions GROUP BY ad_set_id
		) imp ON imp.ad_set_id = s.id`)

	if campaignID != nil {
		q = q.Where("s.campaign_id = ?", *campaignID)
	}
	if merchantID != nil {
		q = q.Where("s.merchant_id = ?", *merchantID)
	}
	if status != "" && status != "all" {
		q = q.Where("s.status = ?", status)
	}
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("(s.name ILIKE ? OR c.name ILIKE ? OR m.business_name ILIKE ?)", like, like, like)
	}

	var total int64
	countQ := r.db.WithContext(ctx).Table("ad_sets s").
		Joins("LEFT JOIN ad_campaigns c ON c.id = s.campaign_id").
		Joins("LEFT JOIN merchants m ON m.id = s.merchant_id")
	if campaignID != nil {
		countQ = countQ.Where("s.campaign_id = ?", *campaignID)
	}
	if merchantID != nil {
		countQ = countQ.Where("s.merchant_id = ?", *merchantID)
	}
	if status != "" && status != "all" {
		countQ = countQ.Where("s.status = ?", status)
	}
	if search != "" {
		like := "%" + search + "%"
		countQ = countQ.Where("(s.name ILIKE ? OR c.name ILIKE ? OR m.business_name ILIKE ?)", like, like, like)
	}
	countQ.Count(&total)

	var items []AdminAdSetItem
	err := q.Order("s.created_at DESC").Limit(limit).Offset(offset).Scan(&items).Error
	if items == nil {
		items = []AdminAdSetItem{}
	}
	for i := range items {
		if items[i].Impressions > 0 {
			items[i].CTRPct = float64(items[i].Clicks) / float64(items[i].Impressions) * 100
		}
	}
	return items, total, err
}

func (r *adminRepo) GetAdSetByID(ctx context.Context, id uuid.UUID) (*AdminAdSetItem, error) {
	var item AdminAdSetItem
	err := r.db.WithContext(ctx).Table("ad_sets s").
		Select(`s.id, s.campaign_id,
			COALESCE(c.name, 'Untitled Campaign') AS campaign_name,
			s.merchant_id,
			COALESCE(m.business_name, 'KAZI SuperApp') AS merchant_name,
			s.name, s.status, s.bid_model, s.bid_amount, s.budget_type, s.budget, s.spent,
			s.placements, s.audience_type, s.targeting,
			COALESCE(a.ad_count, 0) AS ads_count,
			COALESCE(imp.impressions, 0) AS impressions,
			COALESCE(imp.clicks, 0) AS clicks,
			COALESCE(imp.conversions, 0) AS conversions,
			s.starts_at, s.ends_at, s.created_at`).
		Joins("LEFT JOIN ad_campaigns c ON c.id = s.campaign_id").
		Joins("LEFT JOIN merchants m ON m.id = s.merchant_id").
		Joins(`LEFT JOIN (
			SELECT ad_set_id, COUNT(*) AS ad_count FROM ads GROUP BY ad_set_id
		) a ON a.ad_set_id = s.id`).
		Joins(`LEFT JOIN (
			SELECT ad_set_id,
				COUNT(*) AS impressions,
				SUM(CASE WHEN clicked THEN 1 ELSE 0 END) AS clicks,
				SUM(CASE WHEN converted THEN 1 ELSE 0 END) AS conversions
			FROM ad_impressions GROUP BY ad_set_id
		) imp ON imp.ad_set_id = s.id`).
		Where("s.id = ?", id).
		Take(&item).Error
	if err != nil {
		return nil, err
	}
	if item.Impressions > 0 {
		item.CTRPct = float64(item.Clicks) / float64(item.Impressions) * 100
	}
	return &item, nil
}

func (r *adminRepo) CreateAdSet(ctx context.Context, set *models.AdSet) error {
	return r.db.WithContext(ctx).Create(set).Error
}

func (r *adminRepo) UpdateAdSet(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&models.AdSet{}).Where("id = ?", id).Updates(updates).Error
}

func (r *adminRepo) DeleteAdSet(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.AdSet{}, "id = ?", id).Error
}

// ── Level 3: Ads / Creatives ────────────────────────────────────────

func (r *adminRepo) ListAds(ctx context.Context, campaignID, adSetID, merchantID *uuid.UUID, status, search string, limit, offset int) ([]AdminAdCreativeItem, int64, error) {
	q := r.db.WithContext(ctx).Table("ads a").
		Select(`a.id, a.campaign_id,
			COALESCE(c.name, 'Untitled Campaign') AS campaign_name,
			a.ad_set_id,
			COALESCE(s.name, 'Untitled Ad Set') AS ad_set_name,
			a.merchant_id,
			COALESCE(m.business_name, 'KAZI SuperApp') AS merchant_name,
			a.name, a.status, a.format, a.headline, a.body, a.media_url, a.carousel_cards, a.cta_text, a.cta_link, a.style_preset,
			COALESCE(imp.impressions, 0) AS impressions,
			COALESCE(imp.clicks, 0) AS clicks,
			COALESCE(imp.conversions, 0) AS conversions,
			a.created_at`).
		Joins("LEFT JOIN ad_campaigns c ON c.id = a.campaign_id").
		Joins("LEFT JOIN ad_sets s ON s.id = a.ad_set_id").
		Joins("LEFT JOIN merchants m ON m.id = a.merchant_id").
		Joins(`LEFT JOIN (
			SELECT ad_id,
				COUNT(*) AS impressions,
				SUM(CASE WHEN clicked THEN 1 ELSE 0 END) AS clicks,
				SUM(CASE WHEN converted THEN 1 ELSE 0 END) AS conversions
			FROM ad_impressions GROUP BY ad_id
		) imp ON imp.ad_id = a.id`)

	if campaignID != nil {
		q = q.Where("a.campaign_id = ?", *campaignID)
	}
	if adSetID != nil {
		q = q.Where("a.ad_set_id = ?", *adSetID)
	}
	if merchantID != nil {
		q = q.Where("a.merchant_id = ?", *merchantID)
	}
	if status != "" && status != "all" {
		q = q.Where("a.status = ?", status)
	}
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("(a.name ILIKE ? OR a.headline ILIKE ? OR c.name ILIKE ? OR m.business_name ILIKE ?)", like, like, like, like)
	}

	var total int64
	countQ := r.db.WithContext(ctx).Table("ads a").
		Joins("LEFT JOIN ad_campaigns c ON c.id = a.campaign_id").
		Joins("LEFT JOIN ad_sets s ON s.id = a.ad_set_id").
		Joins("LEFT JOIN merchants m ON m.id = a.merchant_id")
	if campaignID != nil {
		countQ = countQ.Where("a.campaign_id = ?", *campaignID)
	}
	if adSetID != nil {
		countQ = countQ.Where("a.ad_set_id = ?", *adSetID)
	}
	if merchantID != nil {
		countQ = countQ.Where("a.merchant_id = ?", *merchantID)
	}
	if status != "" && status != "all" {
		countQ = countQ.Where("a.status = ?", status)
	}
	if search != "" {
		like := "%" + search + "%"
		countQ = countQ.Where("(a.name ILIKE ? OR a.headline ILIKE ? OR c.name ILIKE ? OR m.business_name ILIKE ?)", like, like, like, like)
	}
	countQ.Count(&total)

	var items []AdminAdCreativeItem
	err := q.Order("a.created_at DESC").Limit(limit).Offset(offset).Scan(&items).Error
	if items == nil {
		items = []AdminAdCreativeItem{}
	}
	for i := range items {
		if items[i].Impressions > 0 {
			items[i].CTRPct = float64(items[i].Clicks) / float64(items[i].Impressions) * 100
		}
	}
	return items, total, err
}

func (r *adminRepo) GetAdByID(ctx context.Context, id uuid.UUID) (*AdminAdCreativeItem, error) {
	var item AdminAdCreativeItem
	err := r.db.WithContext(ctx).Table("ads a").
		Select(`a.id, a.campaign_id,
			COALESCE(c.name, 'Untitled Campaign') AS campaign_name,
			a.ad_set_id,
			COALESCE(s.name, 'Untitled Ad Set') AS ad_set_name,
			a.merchant_id,
			COALESCE(m.business_name, 'KAZI SuperApp') AS merchant_name,
			a.name, a.status, a.format, a.headline, a.body, a.media_url, a.carousel_cards, a.cta_text, a.cta_link, a.style_preset,
			COALESCE(imp.impressions, 0) AS impressions,
			COALESCE(imp.clicks, 0) AS clicks,
			COALESCE(imp.conversions, 0) AS conversions,
			a.created_at`).
		Joins("LEFT JOIN ad_campaigns c ON c.id = a.campaign_id").
		Joins("LEFT JOIN ad_sets s ON s.id = a.ad_set_id").
		Joins("LEFT JOIN merchants m ON m.id = a.merchant_id").
		Joins(`LEFT JOIN (
			SELECT ad_id,
				COUNT(*) AS impressions,
				SUM(CASE WHEN clicked THEN 1 ELSE 0 END) AS clicks,
				SUM(CASE WHEN converted THEN 1 ELSE 0 END) AS conversions
			FROM ad_impressions GROUP BY ad_id
		) imp ON imp.ad_id = a.id`).
		Where("a.id = ?", id).
		Take(&item).Error
	if err != nil {
		return nil, err
	}
	if item.Impressions > 0 {
		item.CTRPct = float64(item.Clicks) / float64(item.Impressions) * 100
	}
	return &item, nil
}

func (r *adminRepo) CreateAd(ctx context.Context, ad *models.Ad) error {
	return r.db.WithContext(ctx).Create(ad).Error
}

func (r *adminRepo) UpdateAd(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&models.Ad{}).Where("id = ?", id).Updates(updates).Error
}

func (r *adminRepo) DeleteAd(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Ad{}, "id = ?", id).Error
}

// ── Master Ads Manager Summary ──────────────────────────────────────

func (r *adminRepo) GetAdsSummary(ctx context.Context, merchantID *uuid.UUID) (*AdminAdsSummary, error) {
	var s AdminAdsSummary
	gc := middleware.GetGeoContextFromContext(ctx)
	var geoCountryID *uuid.UUID
	if gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		cid := gc.CountryID
		geoCountryID = &cid
	}

	campQ := r.db.WithContext(ctx).Table("ad_campaigns c").
		Joins("LEFT JOIN merchants m ON m.id = c.merchant_id")
	if merchantID != nil {
		campQ = campQ.Where("c.merchant_id = ?", *merchantID)
	}
	if geoCountryID != nil {
		campQ = campQ.Where("(c.country_id IS NULL OR c.country_id = ? OR m.country_id = ?)", *geoCountryID, *geoCountryID)
	}
	var campStats struct {
		TotalCampaigns     int64 `gorm:"column:total_campaigns"`
		ActiveCount        int64 `gorm:"column:active_count"`
		PausedCount        int64 `gorm:"column:paused_count"`
		PendingReviewCount int64 `gorm:"column:pending_review_count"`
		TotalBudget        int64 `gorm:"column:total_budget"`
		TotalSpent         int64 `gorm:"column:total_spent"`
	}
	_ = campQ.Select(`COUNT(*) AS total_campaigns,
		COALESCE(SUM(CASE WHEN c.status = 'active' AND COALESCE(c.approval_status,'approved') = 'approved' THEN 1 ELSE 0 END), 0) AS active_count,
		COALESCE(SUM(CASE WHEN c.status = 'paused' THEN 1 ELSE 0 END), 0) AS paused_count,
		COALESCE(SUM(CASE WHEN c.approval_status = 'pending_review' THEN 1 ELSE 0 END), 0) AS pending_review_count,
		COALESCE(SUM(c.budget_total), 0) AS total_budget,
		COALESCE(SUM(c.spent_total), 0) AS total_spent`).Scan(&campStats).Error

	s.TotalCampaigns = campStats.TotalCampaigns
	s.ActiveCount = campStats.ActiveCount
	s.PausedCount = campStats.PausedCount
	s.PendingReviewCount = campStats.PendingReviewCount
	s.TotalBudget = campStats.TotalBudget
	s.TotalSpent = campStats.TotalSpent

	setQ := r.db.WithContext(ctx).Table("ad_sets")
	if merchantID != nil {
		setQ = setQ.Where("merchant_id = ?", *merchantID)
	}
	_ = setQ.Count(&s.TotalAdSets).Error

	adsQ := r.db.WithContext(ctx).Table("ads")
	if merchantID != nil {
		adsQ = adsQ.Where("merchant_id = ?", *merchantID)
	}
	_ = adsQ.Count(&s.TotalAds).Error

	impQ := r.db.WithContext(ctx).Table("ad_impressions imp")
	if merchantID != nil {
		impQ = impQ.Joins("JOIN ad_campaigns c ON c.id = imp.campaign_id").Where("c.merchant_id = ?", *merchantID)
	}
	var impStats struct {
		TotalImpr    int64   `gorm:"column:total_impressions"`
		TotalClicks  int64   `gorm:"column:total_clicks"`
		TotalConv    int64   `gorm:"column:total_conversions"`
		TotalRevenue float64 `gorm:"column:total_ad_revenue"`
	}
	_ = impQ.Select(`COUNT(*) AS total_impressions,
		COALESCE(SUM(CASE WHEN clicked THEN 1 ELSE 0 END), 0) AS total_clicks,
		COALESCE(SUM(CASE WHEN converted THEN 1 ELSE 0 END), 0) AS total_conversions,
		COALESCE(SUM(cost), 0) AS total_ad_revenue`).Scan(&impStats).Error

	convQ := r.db.WithContext(ctx).Table("ad_conversions conv")
	if merchantID != nil {
		convQ = convQ.Where("conv.merchant_id = ?", *merchantID)
	}
	var convStats struct {
		Orders  int64 `gorm:"column:attributed_orders"`
		Revenue int64 `gorm:"column:attributed_revenue"`
	}
	_ = convQ.Select(`COUNT(*) AS attributed_orders, COALESCE(SUM(attributed_revenue), 0) AS attributed_revenue`).Scan(&convStats).Error

	s.TotalImpr = impStats.TotalImpr
	s.TotalClicks = impStats.TotalClicks
	if convStats.Orders > impStats.TotalConv {
		s.TotalConv = convStats.Orders
	} else {
		s.TotalConv = impStats.TotalConv
	}
	s.Revenue = impStats.TotalRevenue
	s.AttributedOrders = convStats.Orders
	s.AttributedRevenue = convStats.Revenue
	if s.TotalSpent > 0 && convStats.Revenue > 0 {
		s.ROAS = float64(convStats.Revenue) / float64(s.TotalSpent)
	}

	if s.TotalImpr > 0 {
		s.AverageCTR = float64(s.TotalClicks) / float64(s.TotalImpr) * 100
	}

	return &s, nil
}

func (r *adminRepo) ReviewAdCampaign(ctx context.Context, id, reviewerID uuid.UUID, action, reason string) (*AdminAdCampaignItem, error) {
	action = strings.ToLower(strings.TrimSpace(action))
	if action != "approve" && action != "reject" {
		return nil, errors.New("action must be approve or reject")
	}

	now := time.Now().UTC()
	var merchantID *uuid.UUID
	var campName string

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var c struct {
			ID             uuid.UUID  `gorm:"column:id"`
			MerchantID     *uuid.UUID `gorm:"column:merchant_id"`
			Name           string     `gorm:"column:name"`
			LockedBudget   int64      `gorm:"column:locked_budget"`
			SpentTotal     int64      `gorm:"column:spent_total"`
			RefundedBudget int64      `gorm:"column:refunded_budget"`
		}
		if err := tx.Raw(`
			SELECT id, merchant_id, COALESCE(name, 'Ad Campaign') AS name,
			       COALESCE(locked_budget, 0) AS locked_budget,
			       COALESCE(spent_total, 0) AS spent_total,
			       COALESCE(refunded_budget, 0) AS refunded_budget
			FROM ad_campaigns WHERE id = ? FOR UPDATE`, id,
		).Take(&c).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("ad campaign not found")
			}
			return err
		}
		merchantID = c.MerchantID
		campName = c.Name

		if action == "approve" {
			return tx.Exec(`
				UPDATE ad_campaigns
				SET approval_status = 'approved', rejection_reason = NULL,
				    reviewed_by = ?, reviewed_at = ?, status = 'active', updated_at = ?
				WHERE id = ?`,
				reviewerID, now, now, id,
			).Error
		}

		// Reject: pause campaign and auto-refund unspent locked budget to merchant wallet
		refundAmt := c.LockedBudget - c.SpentTotal - c.RefundedBudget
		if refundAmt < 0 {
			refundAmt = 0
		}
		if refundAmt > 0 && c.MerchantID != nil && *c.MerchantID != uuid.Nil {
			var ownerUserID uuid.UUID
			if err := tx.Raw(`SELECT user_id FROM merchants WHERE id = ?`, *c.MerchantID).Scan(&ownerUserID).Error; err == nil && ownerUserID != uuid.Nil {
				var w struct {
					ID      uuid.UUID `gorm:"column:id"`
					Balance int64     `gorm:"column:balance"`
				}
				if err := tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? FOR UPDATE`, ownerUserID).Take(&w).Error; err == nil {
					newBal := w.Balance + refundAmt
					if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = ? WHERE id = ?`, newBal, now, w.ID).Error; err != nil {
						return err
					}
					desc := fmt.Sprintf("Unspent ad budget refund (rejected: %s)", campName)
					if err := tx.Exec(`
						INSERT INTO wallet_transactions (id, created_at, wallet_id, type, amount, balance_after, reference_type, reference_id, description)
						VALUES (gen_random_uuid(), ?, ?, 'refund', ?, ?, 'ad_campaign', ?, ?)`,
						now, w.ID, refundAmt, newBal, id, desc,
					).Error; err != nil {
						return err
					}
				}
			}
		}

		return tx.Exec(`
			UPDATE ad_campaigns
			SET approval_status = 'rejected', rejection_reason = ?,
			    reviewed_by = ?, reviewed_at = ?, status = 'paused',
			    refunded_budget = refunded_budget + ?, updated_at = ?
			WHERE id = ?`,
			reason, reviewerID, now, refundAmt, now, id,
		).Error
	})
	if err != nil {
		return nil, err
	}

	// Best-effort notification to merchant owner
	if merchantID != nil && *merchantID != uuid.Nil {
		var ownerUserID uuid.UUID
		if err := r.db.WithContext(ctx).Raw(`SELECT user_id FROM merchants WHERE id = ?`, *merchantID).Scan(&ownerUserID).Error; err == nil && ownerUserID != uuid.Nil {
			title := "Ad Campaign Approved"
			body := fmt.Sprintf("Your ad campaign \"%s\" has been approved and is now live.", campName)
			if action == "reject" {
				title = "Ad Campaign Rejected"
				body = fmt.Sprintf("Your ad campaign \"%s\" was rejected (%s). Any unspent locked budget has been refunded to your wallet.", campName, reason)
			}
			_ = r.db.WithContext(ctx).Exec(`
				INSERT INTO notifications (id, user_id, title, body, type, is_read, created_at)
				VALUES (gen_random_uuid(), ?, ?, ?, 'ad_moderation', false, now())`,
				ownerUserID, title, body,
			).Error
		}
	}

	return r.GetAdCampaignByID(ctx, id)
}

func (s *adminService) ReviewAdCampaign(ctx context.Context, id, reviewerID uuid.UUID, action, reason string) (*AdminAdCampaignItem, error) {
	item, err := s.repo.ReviewAdCampaign(ctx, id, reviewerID, action, reason)
	if err != nil {
		return nil, err
	}
	badge := "APPROVED"
	badgeColor := "bg-emerald-50 text-emerald-700 border-emerald-200"
	if strings.EqualFold(action, "reject") {
		badge = "REJECTED"
		badgeColor = "bg-rose-50 text-rose-700 border-rose-200"
	}
	s.logAdminAction(
		ctx,
		"Ad Campaign Reviewed",
		fmt.Sprintf("Ad campaign %s %s (%s)", id.String()[:8], strings.ToLower(action)+"ed", reason),
		"AD_CAMPAIGN",
		id.String(),
		badge,
		badgeColor,
	)
	return item, nil
}
