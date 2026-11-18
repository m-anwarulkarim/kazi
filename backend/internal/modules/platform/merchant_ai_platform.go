package platform

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/middleware"
	aimod "github.com/kazi/delivery-platform/internal/modules/ai"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

func (h *Handler) RegisterMerchantRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	// Public Retail Media Ad Serving & Event Tracking
	r.Get("/ads/active", h.ServeActiveAds)
	r.Post("/ads/{id}/event", h.TrackPublicAdEvent)

	r.Group(func(p chi.Router) {
		p.Use(authMw)

		// Merchant Retail Media Ads
		p.Get("/my/ads", h.ListMerchantAds)
		p.Post("/my/ads", h.CreateMerchantAd)
		p.Put("/my/ads/{id}", h.UpdateMerchantAd)
		p.Delete("/my/ads/{id}", h.DeleteMerchantAd)
		p.Post("/my/ads/{id}/simulate-event", h.RecordMerchantAdEvent)

		// Phase 3: Merchant On-Demand Rider Booking & Order Rider Dispatch
		p.Get("/my/nearby-riders", h.MerchantNearbyRiders)
		p.Get("/my/rider-requests", h.ListMerchantRiderRequests)
		p.Post("/my/book-rider", h.MerchantBookRider)
		p.Post("/my/orders/{id}/dispatch-rider", h.MerchantDispatchOrderRider)
	})
}

func (h *Handler) RegisterAIRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	// Public or customer review summary
	r.Post("/review-summary", h.ReviewSummary)

	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Post("/meal-plan", h.MealPlan)
		p.Post("/chat/stream", h.StreamChat)

		p.Group(func(adm chi.Router) {
			adm.Use(middleware.RequireRole("admin", "super_admin"))
			adm.Post("/admin/nl-query", h.AdminNLQuery)
		})
	})
}

func (h *Handler) resolveMerchantID(r *http.Request) uuid.UUID {
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		return uuid.Nil
	}
	var row struct {
		ID uuid.UUID `gorm:"column:id"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`SELECT id FROM merchants WHERE user_id = ? LIMIT 1`, uid).Scan(&row)
	if row.ID == uuid.Nil {
		role := middleware.GetUserRole(r)
		if role == "super_admin" || role == "admin" {
			_ = h.db.WithContext(r.Context()).Raw(`SELECT id FROM merchants WHERE deleted_at IS NULL ORDER BY created_at ASC LIMIT 1`).Scan(&row)
		}
	}
	return row.ID
}

// ── Merchant Product CRUD ───────────────────────────────────────────

func (h *Handler) MerchantCreateProduct(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "No restaurant linked to this account")
		return
	}
	var req struct {
		CategoryID    string   `json:"category_id"`
		Name          string   `json:"name"`
		NameBn        string   `json:"name_bn"`
		Description   string   `json:"description"`
		PriceBDT      float64  `json:"price"`
		ImageURL      string   `json:"image_url"`
		PrepTimeMin   int      `json:"prep_time_min"`
		StockQuantity int      `json:"stock_quantity"`
		IsAvailable   *bool    `json:"is_available"`
		DietaryTags   []string `json:"dietary_tags"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" || req.PriceBDT <= 0 {
		response.Error(w, http.StatusBadRequest, "Product name and positive price are required")
		return
	}
	var catID *uuid.UUID
	if cid, err := uuid.Parse(req.CategoryID); err == nil {
		catID = &cid
	} else {
		var fb struct{ ID uuid.UUID }
		if err := h.db.WithContext(r.Context()).Raw(`SELECT id FROM product_categories WHERE merchant_id = ? LIMIT 1`, mid).Scan(&fb).Error; err == nil && fb.ID != uuid.Nil {
			catID = &fb.ID
		}
	}
	avail := true
	if req.IsAvailable != nil {
		avail = *req.IsAvailable
	}
	prep := req.PrepTimeMin
	if prep <= 0 {
		prep = 20
	}
	stock := req.StockQuantity
	if stock <= 0 {
		stock = 50
	}
	pricePaisa := int64(req.PriceBDT * 100)
	imgJSON := `[]`
	if strings.TrimSpace(req.ImageURL) != "" {
		b, _ := json.Marshal([]string{strings.TrimSpace(req.ImageURL)})
		imgJSON = string(b)
	}
	newID := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO products (id, merchant_id, category_id, name, name_bn, description, price, currency, image_urls, stock_quantity, track_stock, is_available, prep_time_min, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), ?, 'BDT', ?::jsonb, ?, true, ?, ?, 'active', now(), now())`,
		newID, mid, catID, strings.TrimSpace(req.Name), strings.TrimSpace(req.NameBn), strings.TrimSpace(req.Description),
		pricePaisa, imgJSON, stock, avail, prep,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Product created", map[string]interface{}{
		"id": newID, "name": req.Name, "price": req.PriceBDT, "is_available": avail,
	})
}

func (h *Handler) MerchantUpdateProduct(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if mid == uuid.Nil || err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant or product ID")
		return
	}
	var req struct {
		CategoryID    *string  `json:"category_id"`
		Name          *string  `json:"name"`
		NameBn        *string  `json:"name_bn"`
		Description   *string  `json:"description"`
		PriceBDT      *float64 `json:"price"`
		ImageURL      *string  `json:"image_url"`
		PrepTimeMin   *int     `json:"prep_time_min"`
		StockQuantity *int     `json:"stock_quantity"`
		IsAvailable   *bool    `json:"is_available"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	updates := map[string]interface{}{"updated_at": time.Now().UTC()}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.NameBn != nil {
		updates["name_bn"] = strings.TrimSpace(*req.NameBn)
	}
	if req.Description != nil {
		updates["description"] = strings.TrimSpace(*req.Description)
	}
	if req.PriceBDT != nil && *req.PriceBDT > 0 {
		updates["price"] = int64(*req.PriceBDT * 100)
	}
	if req.PrepTimeMin != nil && *req.PrepTimeMin > 0 {
		updates["prep_time_min"] = *req.PrepTimeMin
	}
	if req.StockQuantity != nil && *req.StockQuantity >= 0 {
		updates["stock_quantity"] = *req.StockQuantity
	}
	if req.IsAvailable != nil {
		updates["is_available"] = *req.IsAvailable
	}
	if req.CategoryID != nil {
		if cid, err := uuid.Parse(*req.CategoryID); err == nil {
			updates["category_id"] = cid
		}
	}
	if req.ImageURL != nil && strings.TrimSpace(*req.ImageURL) != "" {
		b, _ := json.Marshal([]string{strings.TrimSpace(*req.ImageURL)})
		updates["image_urls"] = gorm.Expr("?::jsonb", string(b))
	}
	if err := h.db.WithContext(r.Context()).Table("products").Where("id = ? AND merchant_id = ?", pid, mid).Updates(updates).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Product updated", nil)
}

func (h *Handler) MerchantDeleteProduct(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if mid == uuid.Nil || err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant or product ID")
		return
	}
	if err := h.db.WithContext(r.Context()).Exec(
		`UPDATE products SET deleted_at = now(), is_available = false, status = 'archived', updated_at = now() WHERE id = ? AND merchant_id = ?`,
		pid, mid,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Product deleted", nil)
}

// ── Merchant Retail Media Ads ───────────────────────────────────────

type AdCampaignItem struct {
	ID          uuid.UUID  `json:"id" gorm:"column:id"`
	MerchantID  uuid.UUID  `json:"merchant_id" gorm:"column:merchant_id"`
	Name        string     `json:"name" gorm:"column:name"`
	Type        string     `json:"type" gorm:"column:type"`
	BudgetTotal int64      `json:"budget_total" gorm:"column:budget_total"`
	BudgetDaily int64      `json:"budget_daily" gorm:"column:budget_daily"`
	SpentTotal  int64      `json:"spent_total" gorm:"column:spent_total"`
	BidAmount   int64      `json:"bid_amount" gorm:"column:bid_amount"`
	Status      string     `json:"status" gorm:"column:status"`
	StartsAt    *time.Time `json:"starts_at,omitempty" gorm:"column:starts_at"`
	EndsAt      *time.Time `json:"ends_at,omitempty" gorm:"column:ends_at"`
	CreatedAt   time.Time  `json:"created_at" gorm:"column:created_at"`
	Impressions int64      `json:"impressions" gorm:"column:impressions"`
	Clicks      int64      `json:"clicks" gorm:"column:clicks"`
	Conversions int64      `json:"conversions" gorm:"column:conversions"`
	CTRPct      float64    `json:"ctr_pct" gorm:"-"`
}

type AdCampaignSummary struct {
	ActiveCount      int     `json:"active_count"`
	PausedCount      int     `json:"paused_count"`
	TotalBudget      int64   `json:"total_budget"`
	TotalSpent       int64   `json:"total_spent"`
	TotalImpressions int64   `json:"total_impressions"`
	TotalClicks      int64   `json:"total_clicks"`
	TotalConversions int64   `json:"total_conversions"`
	CTRPct           float64 `json:"ctr_pct"`
	ROAS             float64 `json:"roas"`
}

func normalizeAdType(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "sponsored_search", "sponsored_listing":
		return "sponsored_search", true
	case "banner", "home_banner":
		return "banner", true
	case "featured", "featured_dish":
		return "featured", true
	case "checkout":
		return "checkout", true
	default:
		return "", false
	}
}

func parseFlexibleAdTime(raw string) (time.Time, error) {
	s := strings.TrimSpace(raw)
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid timestamp format (expected RFC3339 or YYYY-MM-DD)")
}

func (h *Handler) ListMerchantAds(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}

	rows := []AdCampaignItem{}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT
			c.id,
			c.merchant_id,
			COALESCE(c.name, '') AS name,
			COALESCE(c.type, 'sponsored_search') AS type,
			COALESCE(c.budget_total, 0) AS budget_total,
			COALESCE(c.budget_daily, 0) AS budget_daily,
			COALESCE(c.spent_total, 0) AS spent_total,
			COALESCE(c.bid_amount, 0) AS bid_amount,
			COALESCE(c.status, 'active') AS status,
			c.starts_at,
			c.ends_at,
			c.created_at,
			COALESCE(imp.impressions, 0) AS impressions,
			COALESCE(imp.clicks, 0) AS clicks,
			COALESCE(imp.conversions, 0) AS conversions
		FROM ad_campaigns c
		LEFT JOIN (
			SELECT
				campaign_id,
				COUNT(*) AS impressions,
				COUNT(*) FILTER (WHERE clicked = true) AS clicks,
				COUNT(*) FILTER (WHERE converted = true) AS conversions
			FROM ad_impressions
			GROUP BY campaign_id
		) imp ON imp.campaign_id = c.id
		WHERE c.merchant_id = ?
		ORDER BY c.created_at DESC`, mid).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load ad campaigns: "+err.Error())
		return
	}
	if rows == nil {
		rows = []AdCampaignItem{}
	}

	summary := AdCampaignSummary{}
	for i := range rows {
		if rows[i].Impressions > 0 {
			rows[i].CTRPct = math.Round((float64(rows[i].Clicks)/float64(rows[i].Impressions))*10000) / 100
		}
		switch rows[i].Status {
		case "active":
			summary.ActiveCount++
		case "paused":
			summary.PausedCount++
		}
		summary.TotalBudget += rows[i].BudgetTotal
		summary.TotalSpent += rows[i].SpentTotal
		summary.TotalImpressions += rows[i].Impressions
		summary.TotalClicks += rows[i].Clicks
		summary.TotalConversions += rows[i].Conversions
	}
	if summary.TotalImpressions > 0 {
		summary.CTRPct = math.Round((float64(summary.TotalClicks)/float64(summary.TotalImpressions))*10000) / 100
	}
	if summary.TotalSpent > 0 && summary.TotalConversions > 0 {
		var avgOrderPaisa float64
		_ = h.db.WithContext(r.Context()).Raw(
			`SELECT COALESCE(AVG(total_amount)::float8, 0) FROM orders WHERE merchant_id = ? AND status != 'cancelled'`,
			mid,
		).Scan(&avgOrderPaisa)
		if avgOrderPaisa > 0 {
			roas := (float64(summary.TotalConversions) * avgOrderPaisa) / float64(summary.TotalSpent)
			summary.ROAS = math.Round(roas*100) / 100
		}
	}

	response.Success(w, http.StatusOK, "Ad campaigns", map[string]interface{}{
		"campaigns": rows,
		"summary":   summary,
	})
}

func (h *Handler) CreateMerchantAd(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}

	var req struct {
		Name           string  `json:"name"`
		Type           string  `json:"type"`
		BudgetTotalBDT float64 `json:"budget_total_bdt"`
		BudgetDailyBDT float64 `json:"budget_daily_bdt"`
		BidAmountBDT   float64 `json:"bid_amount_bdt"`
		StartsAt       *string `json:"starts_at"`
		EndsAt         *string `json:"ends_at"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	name := strings.TrimSpace(req.Name)
	if len([]rune(name)) < 2 {
		response.Error(w, http.StatusBadRequest, "Campaign name must be at least 2 characters")
		return
	}

	adType, ok := normalizeAdType(req.Type)
	if !ok {
		response.Error(w, http.StatusBadRequest, "Invalid campaign type (allowed: sponsored_search, banner, checkout, featured)")
		return
	}

	if req.BudgetTotalBDT < 100 {
		response.Error(w, http.StatusBadRequest, "budget_total_bdt must be at least 100 BDT")
		return
	}
	if req.BudgetDailyBDT < 50 {
		response.Error(w, http.StatusBadRequest, "budget_daily_bdt must be at least 50 BDT")
		return
	}
	if req.BudgetDailyBDT > req.BudgetTotalBDT {
		response.Error(w, http.StatusBadRequest, "budget_daily_bdt cannot exceed budget_total_bdt")
		return
	}
	if req.BidAmountBDT < 1 {
		response.Error(w, http.StatusBadRequest, "bid_amount_bdt must be at least 1 BDT")
		return
	}

	now := time.Now().UTC()
	startsAt := now
	if req.StartsAt != nil && strings.TrimSpace(*req.StartsAt) != "" {
		parsed, err := parseFlexibleAdTime(*req.StartsAt)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid starts_at: "+err.Error())
			return
		}
		startsAt = parsed
	}
	endsAt := startsAt.Add(14 * 24 * time.Hour)
	if req.EndsAt != nil && strings.TrimSpace(*req.EndsAt) != "" {
		parsed, err := parseFlexibleAdTime(*req.EndsAt)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid ends_at: "+err.Error())
			return
		}
		endsAt = parsed
	}
	if !endsAt.After(startsAt) {
		response.Error(w, http.StatusBadRequest, "ends_at must be after starts_at")
		return
	}

	budgetTotal := int64(math.Round(req.BudgetTotalBDT * 100))
	budgetDaily := int64(math.Round(req.BudgetDailyBDT * 100))
	bidAmount := int64(math.Round(req.BidAmountBDT * 100))

	id := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO ad_campaigns (id, merchant_id, name, type, budget_total, budget_daily, spent_total, bid_amount, status, starts_at, ends_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 0, ?, 'active', ?, ?, now(), now())`,
		id, mid, name, adType,
		budgetTotal, budgetDaily, bidAmount,
		startsAt, endsAt,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Ad campaign created", AdCampaignItem{
		ID:          id,
		MerchantID:  mid,
		Name:        name,
		Type:        adType,
		BudgetTotal: budgetTotal,
		BudgetDaily: budgetDaily,
		SpentTotal:  0,
		BidAmount:   bidAmount,
		Status:      "active",
		StartsAt:    &startsAt,
		EndsAt:      &endsAt,
		CreatedAt:   now,
		Impressions: 0,
		Clicks:      0,
		Conversions: 0,
		CTRPct:      0,
	})
}

func (h *Handler) UpdateMerchantAd(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid campaign ID")
		return
	}

	var req struct {
		Name           *string  `json:"name"`
		Type           *string  `json:"type"`
		BudgetTotalBDT *float64 `json:"budget_total_bdt"`
		BudgetDailyBDT *float64 `json:"budget_daily_bdt"`
		BidAmountBDT   *float64 `json:"bid_amount_bdt"`
		Status         *string  `json:"status"`
		StartsAt       *string  `json:"starts_at"`
		EndsAt         *string  `json:"ends_at"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	var existing AdCampaignItem
	findErr := h.db.WithContext(r.Context()).Table("ad_campaigns").
		Select("id, merchant_id, COALESCE(name, '') AS name, COALESCE(type, 'sponsored_search') AS type, COALESCE(budget_total, 0) AS budget_total, COALESCE(budget_daily, 0) AS budget_daily, COALESCE(spent_total, 0) AS spent_total, COALESCE(bid_amount, 0) AS bid_amount, COALESCE(status, 'draft') AS status, starts_at, ends_at, created_at").
		Where("id = ? AND merchant_id = ?", id, mid).
		Take(&existing).Error
	if findErr != nil {
		if errors.Is(findErr, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Ad campaign not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, findErr.Error())
		return
	}

	updates := map[string]interface{}{"updated_at": time.Now().UTC()}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if len([]rune(name)) < 2 {
			response.Error(w, http.StatusBadRequest, "Campaign name must be at least 2 characters")
			return
		}
		existing.Name = name
		updates["name"] = name
	}

	if req.Type != nil {
		adType, ok := normalizeAdType(*req.Type)
		if !ok {
			response.Error(w, http.StatusBadRequest, "Invalid campaign type (allowed: sponsored_search, banner, checkout, featured)")
			return
		}
		existing.Type = adType
		updates["type"] = adType
	}

	if req.BudgetTotalBDT != nil {
		if *req.BudgetTotalBDT < 100 {
			response.Error(w, http.StatusBadRequest, "budget_total_bdt must be at least 100 BDT")
			return
		}
		existing.BudgetTotal = int64(math.Round(*req.BudgetTotalBDT * 100))
		updates["budget_total"] = existing.BudgetTotal
	}

	if req.BudgetDailyBDT != nil {
		if *req.BudgetDailyBDT < 50 {
			response.Error(w, http.StatusBadRequest, "budget_daily_bdt must be at least 50 BDT")
			return
		}
		existing.BudgetDaily = int64(math.Round(*req.BudgetDailyBDT * 100))
		updates["budget_daily"] = existing.BudgetDaily
	}

	if existing.BudgetTotal > 0 && existing.BudgetDaily > existing.BudgetTotal {
		response.Error(w, http.StatusBadRequest, "budget_daily_bdt cannot exceed budget_total_bdt")
		return
	}

	if req.BidAmountBDT != nil {
		if *req.BidAmountBDT < 1 {
			response.Error(w, http.StatusBadRequest, "bid_amount_bdt must be at least 1 BDT")
			return
		}
		existing.BidAmount = int64(math.Round(*req.BidAmountBDT * 100))
		updates["bid_amount"] = existing.BidAmount
	}

	if req.Status != nil {
		st := strings.ToLower(strings.TrimSpace(*req.Status))
		switch st {
		case "draft", "active", "paused", "completed":
			existing.Status = st
			updates["status"] = st
		default:
			response.Error(w, http.StatusBadRequest, "Invalid status (allowed: draft, active, paused, completed)")
			return
		}
	}

	if req.StartsAt != nil && strings.TrimSpace(*req.StartsAt) != "" {
		parsed, err := parseFlexibleAdTime(*req.StartsAt)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid starts_at: "+err.Error())
			return
		}
		existing.StartsAt = &parsed
		updates["starts_at"] = parsed
	}

	if req.EndsAt != nil && strings.TrimSpace(*req.EndsAt) != "" {
		parsed, err := parseFlexibleAdTime(*req.EndsAt)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid ends_at: "+err.Error())
			return
		}
		existing.EndsAt = &parsed
		updates["ends_at"] = parsed
	}

	if existing.StartsAt != nil && existing.EndsAt != nil && !existing.EndsAt.After(*existing.StartsAt) {
		response.Error(w, http.StatusBadRequest, "ends_at must be after starts_at")
		return
	}

	res := h.db.WithContext(r.Context()).Table("ad_campaigns").
		Where("id = ? AND merchant_id = ?", id, mid).
		Updates(updates)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Ad campaign not found")
		return
	}

	response.Success(w, http.StatusOK, "Ad campaign updated", existing)
}

func (h *Handler) DeleteMerchantAd(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid campaign ID")
		return
	}

	res := h.db.WithContext(r.Context()).Exec(`DELETE FROM ad_campaigns WHERE id = ? AND merchant_id = ?`, id, mid)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Ad campaign not found")
		return
	}
	response.Success(w, http.StatusOK, "Ad campaign deleted", map[string]interface{}{"id": id})
}

func (h *Handler) ServeActiveAds(w http.ResponseWriter, r *http.Request) {
	placementParam := strings.TrimSpace(r.URL.Query().Get("type"))
	if placementParam == "" {
		placementParam = strings.TrimSpace(r.URL.Query().Get("placement"))
	}
	filterType := ""
	if placementParam != "" {
		norm, ok := normalizeAdType(placementParam)
		if !ok {
			response.Error(w, http.StatusBadRequest, "Invalid ad type filter")
			return
		}
		filterType = norm
	}

	limit := 10
	if rawLim := strings.TrimSpace(r.URL.Query().Get("limit")); rawLim != "" {
		if n, err := strconv.Atoi(rawLim); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > 25 {
		limit = 25
	}

	type servedAd struct {
		ID           uuid.UUID `json:"id" gorm:"column:id"`
		MerchantID   uuid.UUID `json:"merchant_id" gorm:"column:merchant_id"`
		MerchantName string    `json:"merchant_name" gorm:"column:merchant_name"`
		MerchantSlug string    `json:"merchant_slug" gorm:"column:merchant_slug"`
		LogoURL      string    `json:"logo_url" gorm:"column:logo_url"`
		RatingAvg    float64   `json:"rating_avg" gorm:"column:rating_avg"`
		Name         string    `json:"name" gorm:"column:name"`
		Type         string    `json:"type" gorm:"column:type"`
		BidAmount    int64     `json:"bid_amount" gorm:"column:bid_amount"`
	}

	ads := []servedAd{}
	q := h.db.WithContext(r.Context()).Table("ad_campaigns c").
		Select(`c.id, c.merchant_id, COALESCE(m.business_name, '') AS merchant_name, COALESCE(m.slug, '') AS merchant_slug, COALESCE(m.logo_url, '') AS logo_url, COALESCE(m.rating_avg, 0) AS rating_avg, COALESCE(c.name, '') AS name, COALESCE(c.type, 'sponsored_search') AS type, COALESCE(c.bid_amount, 0) AS bid_amount`).
		Joins("JOIN merchants m ON m.id = c.merchant_id").
		Where("c.status = 'active' AND (c.budget_total IS NULL OR c.budget_total = 0 OR c.spent_total < c.budget_total)").
		Where("(c.starts_at IS NULL OR c.starts_at <= now()) AND (c.ends_at IS NULL OR c.ends_at >= now())")
	if filterType != "" {
		q = q.Where("c.type = ?", filterType)
	}
	if err := q.Order("c.bid_amount DESC, c.created_at DESC").Limit(limit).Scan(&ads).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load active ads")
		return
	}
	if ads == nil {
		ads = []servedAd{}
	}
	response.Success(w, http.StatusOK, "Active ad campaigns", ads)
}

func (h *Handler) RecordMerchantAdEvent(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	h.handleAdEventTracking(w, r, &mid)
}

func (h *Handler) TrackPublicAdEvent(w http.ResponseWriter, r *http.Request) {
	h.handleAdEventTracking(w, r, nil)
}

func (h *Handler) handleAdEventTracking(w http.ResponseWriter, r *http.Request, ownerMerchantID *uuid.UUID) {
	campaignID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid campaign ID")
		return
	}

	var req struct {
		EventType string `json:"event_type"`
		Event     string `json:"event"`
		Type      string `json:"type"`
		Placement string `json:"placement"`
		Count     int    `json:"count"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	evType := strings.ToLower(strings.TrimSpace(req.EventType))
	if evType == "" {
		evType = strings.ToLower(strings.TrimSpace(req.Event))
	}
	if evType == "" {
		evType = strings.ToLower(strings.TrimSpace(req.Type))
	}
	switch evType {
	case "impression", "click", "conversion":
	default:
		response.Error(w, http.StatusBadRequest, "event_type must be one of: impression, click, conversion")
		return
	}

	count := req.Count
	if count <= 0 {
		count = 1
	}
	if count > 50 {
		count = 50
	}

	var userPtr *uuid.UUID
	if uid := middleware.GetUserID(r); uid != uuid.Nil {
		u := uid
		userPtr = &u
	}

	var out struct {
		CampaignID  uuid.UUID
		EventType   string
		Count       int
		CostAdded   int64
		SpentTotal  int64
		BudgetTotal int64
		Status      string
		Exhausted   bool
	}

	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var camp struct {
			ID          uuid.UUID `gorm:"column:id"`
			MerchantID  uuid.UUID `gorm:"column:merchant_id"`
			Type        string    `gorm:"column:type"`
			BudgetTotal int64     `gorm:"column:budget_total"`
			SpentTotal  int64     `gorm:"column:spent_total"`
			BidAmount   int64     `gorm:"column:bid_amount"`
			Status      string    `gorm:"column:status"`
		}
		q := tx.Table("ad_campaigns").
			Select("id, merchant_id, COALESCE(type, 'sponsored_search') AS type, COALESCE(budget_total, 0) AS budget_total, COALESCE(spent_total, 0) AS spent_total, COALESCE(bid_amount, 0) AS bid_amount, COALESCE(status, 'draft') AS status").
			Where("id = ?", campaignID)
		if ownerMerchantID != nil {
			q = q.Where("merchant_id = ?", *ownerMerchantID)
		}
		if err := q.Take(&camp).Error; err != nil {
			return err
		}

		// Public tracking only accepts active campaigns
		if ownerMerchantID == nil && camp.Status != "active" {
			return errors.New("campaign_not_active")
		}

		placement := strings.TrimSpace(req.Placement)
		if placement == "" {
			placement = camp.Type
		}
		if len(placement) > 30 {
			placement = placement[:30]
		}

		clicked := evType == "click"
		converted := evType == "conversion"
		perEventCost := int64(0)
		if clicked {
			perEventCost = camp.BidAmount
		}

		for i := 0; i < count; i++ {
			if err := tx.Exec(`
				INSERT INTO ad_impressions (id, campaign_id, user_id, placement, clicked, converted, cost, created_at)
				VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, now())`,
				camp.ID, userPtr, placement, clicked, converted, perEventCost,
			).Error; err != nil {
				return err
			}
		}

		totalCostAdded := perEventCost * int64(count)
		newSpent := camp.SpentTotal + totalCostAdded
		newStatus := camp.Status
		exhausted := false

		if clicked && totalCostAdded > 0 {
			if camp.BudgetTotal > 0 && newSpent >= camp.BudgetTotal {
				newStatus = "exhausted"
				exhausted = true
			}
			if err := tx.Exec(`
				UPDATE ad_campaigns
				SET spent_total = ?, status = ?, updated_at = now()
				WHERE id = ?`,
				newSpent, newStatus, camp.ID,
			).Error; err != nil {
				return err
			}
		}

		out.CampaignID = camp.ID
		out.EventType = evType
		out.Count = count
		out.CostAdded = totalCostAdded
		out.SpentTotal = newSpent
		out.BudgetTotal = camp.BudgetTotal
		out.Status = newStatus
		out.Exhausted = exhausted
		return nil
	})
	if txErr != nil {
		if errors.Is(txErr, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Ad campaign not found")
			return
		}
		if txErr.Error() == "campaign_not_active" {
			response.Error(w, http.StatusConflict, "Ad campaign is not active")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to record ad event: "+txErr.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Ad event recorded", map[string]interface{}{
		"campaign_id":  out.CampaignID,
		"event_type":   out.EventType,
		"count":        out.Count,
		"cost_added":   out.CostAdded,
		"spent_total":  out.SpentTotal,
		"budget_total": out.BudgetTotal,
		"status":       out.Status,
		"exhausted":    out.Exhausted,
	})
}

// ── AI Extended Endpoints ───────────────────────────────────────────

type aiAuditMeta struct {
	Feature    string
	Prompt     string
	Response   string
	TokensIn   int
	TokensOut  int
	LatencyMs  int64
	Cached     bool
	Flagged    bool
	FlagReason string
	Status     string // success, fallback, error, blocked, rate_limited
}

func (h *Handler) recordAIAudit(r *http.Request, feature, prompt, resp string, latencyMs int) {
	h.recordAIAuditFull(r, aiAuditMeta{
		Feature:   feature,
		Prompt:    prompt,
		Response:  resp,
		LatencyMs: int64(latencyMs),
		Status:    "success",
	})
}

func (h *Handler) recordAIAuditFull(r *http.Request, meta aiAuditMeta) {
	uid := middleware.GetUserID(r)
	role := middleware.GetUserRole(r)
	if role == "" {
		if uid == uuid.Nil {
			role = "guest"
		} else {
			role = "customer"
		}
	}

	providerName := "mock"
	modelName := "mock"
	if h.ai != nil && h.ai.Provider() != nil {
		providerName = aicore.ResolveProviderName(h.ai.Provider())
		modelName = h.ai.Provider().ModelName()
	}
	if strings.TrimSpace(meta.Status) == "" {
		meta.Status = "success"
	}

	if h.ai != nil {
		h.ai.RecordAuditLog(r.Context(), aimod.AIAuditEntry{
			UserID:     uid,
			UserRole:   role,
			Feature:    meta.Feature,
			Provider:   providerName,
			Model:      modelName,
			Prompt:     meta.Prompt,
			Response:   meta.Response,
			TokensIn:   meta.TokensIn,
			TokensOut:  meta.TokensOut,
			LatencyMs:  meta.LatencyMs,
			Cached:     meta.Cached,
			Flagged:    meta.Flagged,
			FlagReason: meta.FlagReason,
			Status:     meta.Status,
		})
		return
	}

	var userPtr *uuid.UUID
	if uid != uuid.Nil {
		u := uid
		userPtr = &u
	}
	var flagReasonPtr *string
	if fr := strings.TrimSpace(meta.FlagReason); fr != "" {
		truncated := aicore.TruncateRunes(fr, 500)
		flagReasonPtr = &truncated
	}

	promptPreview := aicore.TruncateRunes(strings.TrimSpace(meta.Prompt), 300)
	respPreview := aicore.TruncateRunes(strings.TrimSpace(meta.Response), 300)

	middleware.RecordAIRequest(meta.Feature)
	_ = h.db.WithContext(r.Context()).Exec(`
		INSERT INTO ai_audit_logs (
			id, user_id, user_role, feature, provider, model,
			prompt_preview, response_preview, tokens_in, tokens_out,
			latency_ms, cached, flagged, flag_reason, status, created_at
		) VALUES (
			gen_random_uuid(), ?, ?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?, ?, now()
		)`,
		userPtr,
		aicore.TruncateRunes(role, 30),
		aicore.TruncateRunes(meta.Feature, 60),
		aicore.TruncateRunes(providerName, 30),
		aicore.TruncateRunes(modelName, 80),
		promptPreview,
		respPreview,
		meta.TokensIn,
		meta.TokensOut,
		int(meta.LatencyMs),
		meta.Cached,
		meta.Flagged,
		flagReasonPtr,
		aicore.TruncateRunes(meta.Status, 20),
	)
}

func (h *Handler) MealPlan(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var req struct {
		Goal      string  `json:"goal"` // weight_loss, high_protein, family_feast, budget_friendly
		Days      int     `json:"days"`
		BudgetBDT float64 `json:"budget_bdt"`
		Dietary   string  `json:"dietary"` // halal, veg, low_carb, spicy
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}
	if req.Days <= 0 || req.Days > 7 {
		req.Days = 3
	}
	if req.BudgetBDT <= 0 {
		req.BudgetBDT = 1500
	}

	var products []struct {
		ID           uuid.UUID `json:"id"`
		MerchantID   uuid.UUID `json:"merchant_id"`
		MerchantName string    `json:"merchant_name"`
		Name         string    `json:"name"`
		PricePaisa   int64     `json:"-"`
		PriceBDT     float64   `json:"price_bdt"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT p.id, p.merchant_id, COALESCE(m.business_name, 'Kazi Kitchen') AS merchant_name, p.name, p.price AS price_paisa
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id
		WHERE p.is_available = true AND p.deleted_at IS NULL
		ORDER BY p.is_featured DESC, p.created_at DESC LIMIT 12`).Scan(&products)
	for i := range products {
		products[i].PriceBDT = float64(products[i].PricePaisa) / 100.0
	}

	planText := ""
	auditStatus := "fallback"
	prompt := fmt.Sprintf("Create a concise Bengali %d-day meal plan for goal=%s, dietary=%s, budget=৳%.0f using popular Bangladeshi dishes.", req.Days, req.Goal, req.Dietary, req.BudgetBDT)
	if h.ai != nil {
		gen, err := h.ai.GenerateContent(aimod.WithSkipAudit(r.Context()), prompt, "You are KAZI SuperApp AI Nutrition & Meal Planner in Bengali. Be practical, concise, and helpful.")
		if err == nil && gen != "" {
			planText = gen
			auditStatus = "success"
		} else if err != nil {
			auditStatus = "error"
		}
	}
	if planText == "" {
		planText = fmt.Sprintf("আপনার %d দিনের (%s) মিল প্ল্যান তৈরি হয়েছে — দৈনিক আনুমানিক বাজেট ৳%.0f। নিচের রেডি-টু-কার্ট আইটেমগুলো সরাসরি অর্ডার করতে পারবেন।", req.Days, req.Goal, req.BudgetBDT/float64(req.Days))
	}

	h.recordAIAuditFull(r, aiAuditMeta{
		Feature:   "meal_plan",
		Prompt:    prompt,
		Response:  planText,
		LatencyMs: time.Since(start).Milliseconds(),
		Status:    auditStatus,
	})
	response.Success(w, http.StatusOK, "AI Meal plan generated", map[string]interface{}{
		"summary":            planText,
		"days":               req.Days,
		"budget_bdt":         req.BudgetBDT,
		"suggested_products": products,
	})
}

func (h *Handler) ReviewSummary(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var req struct {
		MerchantID string `json:"merchant_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	mid, err := uuid.Parse(req.MerchantID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant_id")
		return
	}
	var revs []struct {
		Rating  float64 `json:"rating"`
		Comment string  `json:"comment"`
	}
	_ = h.db.WithContext(r.Context()).Raw(
		`SELECT rating::float AS rating, COALESCE(comment, '') AS comment FROM reviews WHERE merchant_id = ? ORDER BY created_at DESC LIMIT 30`,
		mid,
	).Scan(&revs)

	var sum float64
	var pos, neg int
	var comments []string
	for _, rv := range revs {
		sum += rv.Rating
		if rv.Rating >= 4 {
			pos++
		} else if rv.Rating <= 2 {
			neg++
		}
		if strings.TrimSpace(rv.Comment) != "" {
			comments = append(comments, rv.Comment)
		}
	}
	avg := 0.0
	if len(revs) > 0 {
		avg = sum / float64(len(revs))
	}
	summary := "গ্রাহকদের রিভিউ অনুযায়ী খাবারের মান ও প্যাকেজিং সন্তোষজনক এবং ডেলিভারি সময়মতো সম্পন্ন হয়েছে।"
	auditStatus := "fallback"
	if len(revs) == 0 {
		summary = "এই রেস্তোরাঁয় এখনো কোনো রিভিউ যুক্ত হয়নি — প্রথম রিভিউ দিয়ে অন্যদের সাহায্য করুন!"
	} else if h.ai != nil && len(comments) > 0 {
		joined := strings.Join(comments, " | ")
		gen, err := h.ai.Summarize(aimod.WithSkipAudit(r.Context()), "Summarize these restaurant customer reviews in 2 concise Bengali sentences: "+joined, 180)
		if err == nil && gen != "" {
			summary = gen
			auditStatus = "success"
		} else if err != nil {
			auditStatus = "error"
		}
	}
	h.recordAIAuditFull(r, aiAuditMeta{
		Feature:   "review_summary",
		Prompt:    req.MerchantID,
		Response:  summary,
		LatencyMs: time.Since(start).Milliseconds(),
		Status:    auditStatus,
	})
	response.Success(w, http.StatusOK, "AI review summary", map[string]interface{}{
		"total_reviews":  len(revs),
		"average_rating": avg,
		"positive_count": pos,
		"negative_count": neg,
		"summary":        summary,
	})
}

func (h *Handler) AdminNLQuery(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var req struct {
		Question string `json:"question"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Question) == "" {
		response.Error(w, http.StatusBadRequest, "Question is required")
		return
	}

	var kpis struct {
		TotalOrders    int64 `json:"total_orders"`
		DeliveredCount int64 `json:"delivered_orders"`
		TotalGMVPaisa  int64 `json:"total_gmv_paisa"`
		TotalMerchants int64 `json:"total_merchants"`
		TotalUsers     int64 `json:"total_users"`
		ActiveDrivers  int64 `json:"active_drivers"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*), COUNT(*) FILTER (WHERE status='delivered'), COALESCE(SUM(total_amount) FILTER (WHERE status='delivered'),0) FROM orders`).Row().Scan(&kpis.TotalOrders, &kpis.DeliveredCount, &kpis.TotalGMVPaisa)
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM merchants`).Scan(&kpis.TotalMerchants)
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM users`).Scan(&kpis.TotalUsers)
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM drivers WHERE status IN ('online','busy')`).Scan(&kpis.ActiveDrivers)

	gmvBDT := float64(kpis.TotalGMVPaisa) / 100.0
	contextStr := fmt.Sprintf(
		"Live KAZI SuperApp DB Metrics: TotalOrders=%d, DeliveredOrders=%d, DeliveredGMV=৳%.2f, Merchants=%d, Users=%d, ActiveDrivers=%d.",
		kpis.TotalOrders, kpis.DeliveredCount, gmvBDT, kpis.TotalMerchants, kpis.TotalUsers, kpis.ActiveDrivers,
	)

	answer := fmt.Sprintf("লাইভ ডাটাবেজ বিশ্লেষণ: মোট অর্ডার %dটি (সম্পন্ন %dটি), মোট GMV ৳%.2f, মার্চেন্ট %dটি, ইউজার %d জন এবং সক্রিয় রাইডার %d জন।",
		kpis.TotalOrders, kpis.DeliveredCount, gmvBDT, kpis.TotalMerchants, kpis.TotalUsers, kpis.ActiveDrivers)
	auditStatus := "fallback"
	if h.ai != nil {
		gen, err := h.ai.GenerateContent(aimod.WithSkipAudit(r.Context()), contextStr+"\nAdmin Question: "+req.Question, "You are KAZI SuperApp Executive BI Analyst. Answer concisely in Bengali using ONLY the provided live metrics.")
		if err == nil && gen != "" {
			answer = gen
			auditStatus = "success"
		} else if err != nil {
			auditStatus = "error"
		}
	}

	h.recordAIAuditFull(r, aiAuditMeta{
		Feature:   "admin_nl_query",
		Prompt:    req.Question,
		Response:  answer,
		LatencyMs: time.Since(start).Milliseconds(),
		Status:    auditStatus,
	})
	response.Success(w, http.StatusOK, "NL BI query executed", map[string]interface{}{
		"question": req.Question,
		"answer":   answer,
		"metrics":  kpis,
		"gmv_bdt":  gmvBDT,
	})
}

func (h *Handler) StreamChat(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var req struct {
		Message string `json:"message"`
		Lang    string `json:"lang"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Message) == "" {
		response.Error(w, http.StatusBadRequest, "message is required")
		return
	}

	reply := "আসসালামু আলাইকুম! আমি কাজী সুপারঅ্যাপ AI অ্যাসিস্ট্যান্ট। খাবার অর্ডার, টার্বো মার্ট, পার্সেল বা যেকোনো সেবায় কীভাবে সাহায্য করতে পারি?"
	auditStatus := "fallback"
	if h.ai != nil {
		gen, err := h.ai.GenerateContent(aimod.WithSkipAudit(r.Context()), req.Message, "You are KAZI SuperApp AI Shopping Assistant in Bangladesh. Respond concisely and warmly in Bengali unless asked in English.")
		if err == nil && gen != "" {
			reply = gen
			auditStatus = "success"
		} else if err != nil {
			auditStatus = "error"
		}
	}

	h.recordAIAuditFull(r, aiAuditMeta{
		Feature:   "chat_stream",
		Prompt:    req.Message,
		Response:  reply,
		LatencyMs: time.Since(start).Milliseconds(),
		Status:    auditStatus,
	})

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher, ok := w.(http.Flusher)

	words := strings.Fields(reply)
	for i, word := range words {
		chunk := word
		if i < len(words)-1 {
			chunk += " "
		}
		b, _ := json.Marshal(map[string]string{"token": chunk})
		fmt.Fprintf(w, "data: %s\n\n", b)
		if ok {
			flusher.Flush()
		}
		time.Sleep(15 * time.Millisecond)
	}
	fmt.Fprintf(w, "data: {\"done\":true}\n\n")
	if ok {
		flusher.Flush()
	}
}

// ── Phase 3: Merchant On-Demand Rider Booking & Order Rider Dispatch ──

func (h *Handler) MerchantNearbyRiders(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "মার্চেন্ট প্রোফাইল পাওয়া যায়নি")
		return
	}

	var shop struct {
		Lat float64 `gorm:"column:lat"`
		Lng float64 `gorm:"column:lng"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT
			COALESCE(ST_Y(location::geometry), 23.7465) AS lat,
			COALESCE(ST_X(location::geometry), 90.3742) AS lng
		FROM merchants WHERE id = ? LIMIT 1
	`, mid).Scan(&shop)
	if shop.Lat == 0 {
		shop.Lat, shop.Lng = 23.7465, 90.3742
	}

	var riders []map[string]interface{}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT
			d.id,
			COALESCE(u.full_name, 'KAZI Rider') AS full_name,
			COALESCE(u.phone, '') AS phone,
			COALESCE(d.vehicle_type, 'bike') AS vehicle_type,
			COALESCE(d.vehicle_number, '') AS vehicle_number,
			COALESCE(d.rating_avg, 4.9) AS rating_avg,
			d.status,
			CASE WHEN d.current_location IS NOT NULL THEN ST_Y(d.current_location::geometry) ELSE NULL END AS lat,
			CASE WHEN d.current_location IS NOT NULL THEN ST_X(d.current_location::geometry) ELSE NULL END AS lng,
			CASE WHEN d.current_location IS NOT NULL
				THEN ROUND((ST_Distance(d.current_location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 2)
				ELSE 1.5
			END AS distance_km
		FROM drivers d
		LEFT JOIN users u ON u.id = d.user_id
		WHERE d.status IN ('online', 'busy') AND d.deleted_at IS NULL
		ORDER BY CASE WHEN d.status = 'online' THEN 0 ELSE 1 END ASC, distance_km ASC
		LIMIT 15
	`, shop.Lng, shop.Lat).Scan(&riders)
	if riders == nil {
		riders = []map[string]interface{}{}
	}

	onlineCount := 0
	busyCount := 0
	for _, rdr := range riders {
		st, _ := rdr["status"].(string)
		if st == "online" {
			onlineCount++
		} else if st == "busy" {
			busyCount++
		}
	}

	response.Success(w, http.StatusOK, "Nearby active riders", map[string]interface{}{
		"online_count":       onlineCount,
		"busy_count":         busyCount,
		"total_active_count": len(riders),
		"shop_lat":           shop.Lat,
		"shop_lng":           shop.Lng,
		"riders":             riders,
	})
}

func (h *Handler) ListMerchantRiderRequests(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "মার্চেন্ট প্রোফাইল পাওয়া যায়নি")
		return
	}
	uid := middleware.GetUserID(r)

	var rows []map[string]interface{}
	_ = h.db.WithContext(r.Context()).
		Raw(parcelSelectWithDriverSQL+` WHERE p.merchant_id = ? OR (p.user_id = ? AND p.booked_by_role = 'merchant') ORDER BY p.created_at DESC LIMIT 50`, mid, uid).
		Scan(&rows)
	if rows == nil {
		rows = []map[string]interface{}{}
	}
	response.Success(w, http.StatusOK, "Merchant rider requests", rows)
}

func (h *Handler) MerchantBookRider(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "মার্চেন্ট প্রোফাইল পাওয়া যায়নি")
		return
	}
	uid := middleware.GetUserID(r)

	var req struct {
		SenderName     string  `json:"sender_name"`
		SenderPhone    string  `json:"sender_phone"`
		PickupAddress  string  `json:"pickup_address"`
		PickupLat      float64 `json:"pickup_lat"`
		PickupLng      float64 `json:"pickup_lng"`
		ReceiverName   string  `json:"receiver_name"`
		ReceiverPhone  string  `json:"receiver_phone"`
		DropoffAddress string  `json:"dropoff_address"`
		DropoffLat     float64 `json:"dropoff_lat"`
		DropoffLng     float64 `json:"dropoff_lng"`
		ParcelCategory string  `json:"parcel_category"`
		WeightKg       float64 `json:"weight_kg"`
		IsFragile      bool    `json:"is_fragile"`
		CODAmountBDT   float64 `json:"cod_amount_bdt"`
		PaymentMethod  string  `json:"payment_method"`
		Notes          string  `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "অবৈধ রিকোয়েস্ট")
		return
	}
	if strings.TrimSpace(req.ReceiverName) == "" || strings.TrimSpace(req.ReceiverPhone) == "" || strings.TrimSpace(req.DropoffAddress) == "" {
		response.Error(w, http.StatusBadRequest, "কাস্টমারের নাম, ফোন নম্বর ও ডেলিভারি ঠিকানা আবশ্যক")
		return
	}
	cleanPhone := strings.NewReplacer(" ", "", "-", "", "+88", "").Replace(strings.TrimSpace(req.ReceiverPhone))
	validBDPhone := len(cleanPhone) == 11 && strings.HasPrefix(cleanPhone, "01") && cleanPhone[2] >= '3' && cleanPhone[2] <= '9'
	if validBDPhone {
		for i := 0; i < len(cleanPhone); i++ {
			if cleanPhone[i] < '0' || cleanPhone[i] > '9' {
				validBDPhone = false
				break
			}
		}
	}
	if !validBDPhone {
		response.Error(w, http.StatusBadRequest, "সঠিক ১১-ডিজিটের বাংলাদেশি ফোন নম্বর দিন (যেমন: 017XXXXXXXX)")
		return
	}
	req.ReceiverPhone = cleanPhone

	// Auto-fill pickup info from Merchant's store profile if not explicitly provided
	var shop struct {
		BusinessName string  `gorm:"column:business_name"`
		Phone        string  `gorm:"column:phone"`
		FullAddress  string  `gorm:"column:full_address"`
		Lat          float64 `gorm:"column:lat"`
		Lng          float64 `gorm:"column:lng"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT
			COALESCE(business_name, 'KAZI Merchant') AS business_name,
			COALESCE(phone, '') AS phone,
			COALESCE(full_address, 'ঢাকা') AS full_address,
			COALESCE(ST_Y(location::geometry), 23.7465) AS lat,
			COALESCE(ST_X(location::geometry), 90.3742) AS lng
		FROM merchants WHERE id = ? LIMIT 1
	`, mid).Scan(&shop)

	if strings.TrimSpace(req.SenderName) == "" {
		req.SenderName = shop.BusinessName
	}
	if strings.TrimSpace(req.SenderPhone) == "" {
		req.SenderPhone = shop.Phone
	}
	if strings.TrimSpace(req.PickupAddress) == "" {
		req.PickupAddress = shop.FullAddress
	}
	if req.PickupLat == 0 {
		req.PickupLat, req.PickupLng = shop.Lat, shop.Lng
	}
	if req.PickupLat == 0 {
		req.PickupLat, req.PickupLng = 23.7465, 90.3742
	}
	if req.DropoffLat == 0 {
		req.DropoffLat, req.DropoffLng = 23.7925, 90.4078
	}
	if req.WeightKg <= 0 {
		req.WeightKg = 1.0
	}
	if req.ParcelCategory == "" {
		req.ParcelCategory = "food"
	}
	if req.PaymentMethod == "" {
		req.PaymentMethod = "cod"
	}

	distKm := parcelHaversineKm(req.PickupLat, req.PickupLng, req.DropoffLat, req.DropoffLng)
	extraDist := math.Max(0, distKm-3.0) * 8.0
	feeBDT := math.Round(60.0 + extraDist + math.Max(0, req.WeightKg-1.0)*20.0)
	if feeBDT < 60 {
		feeBDT = 60
	}
	if req.IsFragile {
		feeBDT += 30
	}
	feePaisa := int64(feeBDT * 100)
	codPaisa := int64(math.Max(0, req.CODAmountBDT) * 100)

	id := uuid.New()
	code := fmt.Sprintf("KZM-%d%03d", time.Now().Unix()%10000, rand.Intn(1000))
	pickupPin := generateParcel4DigitCode()
	deliveryOTP := generateParcel4DigitCode()

	// Proactively look for best available nearby verified driver (online first, then busy with capacity)
	var candidates []struct {
		ID            uuid.UUID `gorm:"column:id"`
		UserID        uuid.UUID `gorm:"column:user_id"`
		Status        string    `gorm:"column:status"`
		FullName      string    `gorm:"column:full_name"`
		Phone         string    `gorm:"column:phone"`
		VehicleType   string    `gorm:"column:vehicle_type"`
		VehicleNumber string    `gorm:"column:vehicle_number"`
		RatingAvg     float64   `gorm:"column:rating_avg"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT
			d.id, d.user_id, d.status,
			COALESCE(u.full_name, 'KAZI Rider') AS full_name,
			COALESCE(u.phone, '') AS phone,
			COALESCE(d.vehicle_type, 'bike') AS vehicle_type,
			COALESCE(d.vehicle_number, '') AS vehicle_number,
			COALESCE(d.rating_avg, 5.0) AS rating_avg
		FROM drivers d
		LEFT JOIN users u ON u.id = d.user_id
		LEFT JOIN (
			SELECT driver_id, COUNT(*)::int AS cnt FROM orders
			WHERE driver_id IS NOT NULL AND status NOT IN ('delivered','cancelled','refunded')
			GROUP BY driver_id
		) ao ON ao.driver_id = d.id
		LEFT JOIN (
			SELECT driver_id, COUNT(*)::int AS cnt FROM ride_trips
			WHERE driver_id IS NOT NULL AND status NOT IN ('completed','cancelled')
			GROUP BY driver_id
		) ar ON ar.driver_id = d.id
		LEFT JOIN (
			SELECT driver_id, COUNT(*)::int AS cnt FROM parcel_orders
			WHERE driver_id IS NOT NULL AND status NOT IN ('delivered','cancelled')
			GROUP BY driver_id
		) ap ON ap.driver_id = d.id
		WHERE d.deleted_at IS NULL
		  AND d.is_verified = true
		  AND d.status IN ('online', 'busy')
		  AND (COALESCE(ao.cnt, 0) + COALESCE(ar.cnt, 0) + COALESCE(ap.cnt, 0)) < 3
		ORDER BY
			CASE d.status WHEN 'online' THEN 1 ELSE 2 END ASC,
			(COALESCE(ao.cnt, 0) + COALESCE(ar.cnt, 0) + COALESCE(ap.cnt, 0)) ASC,
			CASE WHEN d.current_location IS NOT NULL
				THEN ST_Distance(d.current_location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography)
				ELSE 999999999 END ASC,
			d.rating_avg DESC
		LIMIT 1
	`, req.PickupLng, req.PickupLat).Scan(&candidates)

	initialStatus := "placed"
	var drvPtr *uuid.UUID
	var chosenDriverMap map[string]interface{}

	if len(candidates) > 0 {
		c := candidates[0]
		drvPtr = &c.ID
		initialStatus = "rider_assigned"
		chosenDriverMap = map[string]interface{}{
			"id":             c.ID,
			"user_id":        c.UserID,
			"full_name":      c.FullName,
			"phone":          c.Phone,
			"vehicle_type":   c.VehicleType,
			"vehicle_number": c.VehicleNumber,
			"rating_avg":     c.RatingAvg,
		}
	}

	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO parcel_orders (
			id, tracking_code, user_id, merchant_id, driver_id, booked_by_role,
			sender_name, sender_phone, pickup_address, pickup_lat, pickup_lng,
			receiver_name, receiver_phone, dropoff_address, dropoff_lat, dropoff_lng,
			parcel_category, weight_kg, is_fragile, delivery_fee, cod_amount,
			payment_method, status, accepted_at, notes, pickup_pin, delivery_otp, created_at, updated_at
		) VALUES (
			?, ?, ?, ?, ?, 'merchant',
			?, ?, ?, ?, ?,
			?, ?, ?, ?, ?,
			?, ?, ?, ?, ?,
			?, ?, CASE WHEN ? = 'rider_assigned' THEN now() ELSE NULL END, ?, ?, ?, now(), now()
		)`,
		id, code, uid, mid, drvPtr,
		req.SenderName, req.SenderPhone, req.PickupAddress, req.PickupLat, req.PickupLng,
		req.ReceiverName, req.ReceiverPhone, req.DropoffAddress, req.DropoffLat, req.DropoffLng,
		req.ParcelCategory, req.WeightKg, req.IsFragile, feePaisa, codPaisa,
		req.PaymentMethod, initialStatus, initialStatus, req.Notes, pickupPin, deliveryOTP,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	if drvPtr != nil && len(candidates) > 0 {
		c := candidates[0]
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE drivers SET status = 'busy', updated_at = now() WHERE id = ?`, c.ID)
		h.sendDispatchNotification(r.Context(), c.UserID, "parcel_assigned",
			"নতুন অন-ডিমান্ড রাইডার বুকিং অ্যাসাইন হয়েছে!",
			fmt.Sprintf("স্টোর %s থেকে পার্সেল ডেলিভারি (গন্তব্য: %s)। ট্র্যাকিং #%s · পিকআপ PIN: %s", req.SenderName, req.DropoffAddress, code, pickupPin),
			map[string]interface{}{
				"entity_type":     "parcel",
				"entity_id":       id.String(),
				"tracking_code":   code,
				"pickup_pin":      pickupPin,
				"pickup_address":  req.PickupAddress,
				"dropoff_address": req.DropoffAddress,
			},
		)
		h.sendDispatchNotification(r.Context(), uid, "parcel_update",
			"রাইডার নিশ্চিত হয়েছে!",
			fmt.Sprintf("আপনার ট্র্যাকিং #%s-এর জন্য %s পিকআপের উদ্দেশ্যে রওনা দিয়েছেন।", code, c.FullName),
			map[string]interface{}{
				"entity_type":  "parcel",
				"entity_id":    id.String(),
				"driver_name":  c.FullName,
				"driver_phone": c.Phone,
			},
		)
	}

	var onlineCount int64
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM drivers WHERE status IN ('online', 'busy') AND deleted_at IS NULL`).Scan(&onlineCount)

	respData := map[string]interface{}{
		"id":                    id,
		"tracking_code":         code,
		"merchant_id":           mid,
		"booked_by_role":        "merchant",
		"delivery_fee":          feePaisa,
		"delivery_fee_bdt":      feeBDT,
		"cod_amount":            codPaisa,
		"distance_km":           math.Round(distKm*10) / 10,
		"pickup_pin":            pickupPin,
		"delivery_otp":          deliveryOTP,
		"status":                initialStatus,
		"assigned":              drvPtr != nil,
		"driver":                chosenDriverMap,
		"nearby_drivers_online": onlineCount,
	}

	msg := "KAZI রাইডার রিকোয়েস্ট সফলভাবে পাঠানো হয়েছে!"
	if drvPtr != nil && chosenDriverMap != nil {
		msg = fmt.Sprintf("KAZI রাইডার %s পিকআপের জন্য নিশ্চিত হয়েছেন!", chosenDriverMap["full_name"])
	}
	response.Success(w, http.StatusCreated, msg, respData)
}

func (h *Handler) MerchantDispatchOrderRider(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "মার্চেন্ট প্রোফাইল পাওয়া যায়নি")
		return
	}
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}

	var req struct {
		AutoAssign bool `json:"auto_assign"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	var ord struct {
		ID          uuid.UUID  `gorm:"column:id"`
		OrderNumber string     `gorm:"column:order_number"`
		MerchantID  uuid.UUID  `gorm:"column:merchant_id"`
		DriverID    *uuid.UUID `gorm:"column:driver_id"`
		Status      string     `gorm:"column:status"`
	}
	if err := h.db.WithContext(r.Context()).Table("orders").
		Select("id, order_number, merchant_id, driver_id, status").
		Where("id = ?", orderID).Take(&ord).Error; err != nil {
		response.Error(w, http.StatusNotFound, "অর্ডার পাওয়া যায়নি")
		return
	}
	uid := middleware.GetUserID(r)
	role := strings.ToLower(middleware.GetUserRole(r))
	isAdmin := role == "admin" || role == "super_admin"
	var ownsCount int64
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM merchants WHERE id = ? AND user_id = ?`, ord.MerchantID, uid).Scan(&ownsCount)
	if ord.MerchantID != mid && ownsCount == 0 && !isAdmin {
		response.Error(w, http.StatusForbidden, "এই অর্ডারটি আপনার স্টোরের নয়")
		return
	}
	if ord.Status == "delivered" || ord.Status == "cancelled" {
		response.Error(w, http.StatusBadRequest, "সম্পন্ন বা বাতিল অর্ডারে রাইডার ডাকা যাবে না")
		return
	}

	// If already assigned, return current rider details
	if ord.DriverID != nil {
		var drv map[string]interface{}
		_ = h.db.WithContext(r.Context()).Raw(`
			SELECT d.id, COALESCE(u.full_name, 'KAZI Rider') AS full_name, COALESCE(u.phone, '') AS phone,
			       COALESCE(d.vehicle_type, 'bike') AS vehicle_type, COALESCE(d.vehicle_number, '') AS vehicle_number
			FROM drivers d LEFT JOIN users u ON u.id = d.user_id WHERE d.id = ? LIMIT 1
		`, *ord.DriverID).Scan(&drv)
		response.Success(w, http.StatusOK, "এই অর্ডারে ইতিমধ্যে একজন রাইডার অ্যাসাইন করা আছে", map[string]interface{}{
			"assigned": true,
			"driver":   drv,
		})
		return
	}

	// Ensure order is visible to riders (if still pending, move to confirmed with timestamp)
	if ord.Status == "pending" {
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE orders SET status = 'confirmed', confirmed_at = COALESCE(confirmed_at, now()), updated_at = now() WHERE id = ?`, orderID)
	} else {
		_ = h.db.WithContext(r.Context()).Exec(`UPDATE orders SET updated_at = now() WHERE id = ?`, orderID)
	}

	// Rank online and active verified riders by workload and PostGIS proximity to merchant location
	var candidates []struct {
		ID            uuid.UUID `gorm:"column:id"`
		UserID        uuid.UUID `gorm:"column:user_id"`
		FullName      string    `gorm:"column:full_name"`
		Phone         string    `gorm:"column:phone"`
		VehicleType   string    `gorm:"column:vehicle_type"`
		VehicleNumber string    `gorm:"column:vehicle_number"`
		RatingAvg     float64   `gorm:"column:rating_avg"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT
			d.id, d.user_id,
			COALESCE(u.full_name, 'KAZI Rider') AS full_name,
			COALESCE(u.phone, '') AS phone,
			COALESCE(d.vehicle_type, 'motorcycle') AS vehicle_type,
			COALESCE(d.vehicle_number, '') AS vehicle_number,
			COALESCE(d.rating_avg, 5.0) AS rating_avg
		FROM drivers d
		LEFT JOIN users u ON u.id = d.user_id
		LEFT JOIN merchants m ON m.id = ?
		LEFT JOIN (
			SELECT driver_id, COUNT(*)::int AS cnt FROM orders
			WHERE driver_id IS NOT NULL AND status NOT IN ('delivered','cancelled','refunded')
			GROUP BY driver_id
		) ao ON ao.driver_id = d.id
		LEFT JOIN (
			SELECT driver_id, COUNT(*)::int AS cnt FROM ride_trips
			WHERE driver_id IS NOT NULL AND status NOT IN ('completed','cancelled')
			GROUP BY driver_id
		) ar ON ar.driver_id = d.id
		LEFT JOIN (
			SELECT driver_id, COUNT(*)::int AS cnt FROM parcel_orders
			WHERE driver_id IS NOT NULL AND status NOT IN ('delivered','cancelled')
			GROUP BY driver_id
		) ap ON ap.driver_id = d.id
		WHERE d.deleted_at IS NULL
		  AND d.is_verified = true
		  AND d.status IN ('online', 'busy')
		  AND (COALESCE(ao.cnt, 0) + COALESCE(ar.cnt, 0) + COALESCE(ap.cnt, 0)) < 3
		ORDER BY
			CASE d.status WHEN 'online' THEN 1 ELSE 2 END ASC,
			(COALESCE(ao.cnt, 0) + COALESCE(ar.cnt, 0) + COALESCE(ap.cnt, 0)) ASC,
			CASE WHEN d.current_location IS NOT NULL AND m.location IS NOT NULL
				THEN ST_Distance(d.current_location, m.location)
				ELSE 999999999 END ASC,
			d.rating_avg DESC
		LIMIT 10
	`, ord.MerchantID).Scan(&candidates)

	if req.AutoAssign && len(candidates) > 0 {
		chosen := candidates[0]
		res := h.db.WithContext(r.Context()).Exec(
			`UPDATE orders SET driver_id = ?, updated_at = now() WHERE id = ? AND driver_id IS NULL`,
			chosen.ID, orderID,
		)
		if res.Error == nil && res.RowsAffected == 1 {
			_ = h.db.WithContext(r.Context()).Exec(
				`UPDATE drivers SET status = 'busy', updated_at = now() WHERE id = ?`,
				chosen.ID,
			)

			// Notify assigned rider via in-app & WebSocket
			var shopName string
			_ = h.db.WithContext(r.Context()).Raw(`SELECT COALESCE(business_name, 'Store') FROM merchants WHERE id = ?`, ord.MerchantID).Scan(&shopName)
			h.sendDispatchNotification(r.Context(), chosen.UserID, "order_assigned",
				"নতুন ফুড অর্ডার ডেলিভারি অ্যাসাইন হয়েছে!",
				fmt.Sprintf("অর্ডার #%s স্টোর %s থেকে পিকআপ করুন।", ord.OrderNumber, shopName),
				map[string]interface{}{
					"entity_type":  "order",
					"entity_id":    orderID.String(),
					"order_number": ord.OrderNumber,
				},
			)

			// Notify customer that rider is on the way
			var custID uuid.UUID
			_ = h.db.WithContext(r.Context()).Table("orders").Select("user_id").Where("id = ?", orderID).Scan(&custID)
			if custID != uuid.Nil {
				h.sendDispatchNotification(r.Context(), custID, "order_update",
					"রাইডার নিশ্চিত হয়েছে!",
					fmt.Sprintf("আপনার অর্ডার #%s-এর জন্য রাইডার %s অ্যাসাইন হয়েছেন।", ord.OrderNumber, chosen.FullName),
					map[string]interface{}{
						"order_id":     orderID.String(),
						"order_number": ord.OrderNumber,
						"driver_name":  chosen.FullName,
						"driver_phone": chosen.Phone,
					},
				)
			}

			response.Success(w, http.StatusOK, fmt.Sprintf("রাইডার %s অর্ডার #%s-এর জন্য নির্ধারিত হয়েছেন!", chosen.FullName, ord.OrderNumber), map[string]interface{}{
				"assigned":               true,
				"online_riders_notified": len(candidates),
				"driver": map[string]interface{}{
					"id":             chosen.ID,
					"full_name":      chosen.FullName,
					"phone":          chosen.Phone,
					"vehicle_type":   chosen.VehicleType,
					"vehicle_number": chosen.VehicleNumber,
					"rating_avg":     chosen.RatingAvg,
				},
			})
			return
		}
	}

	response.Success(w, http.StatusOK, fmt.Sprintf("কাছাকাছি %d জন রাইডারকে ডিসপ্যাচ রিকোয়েস্ট পাঠানো হয়েছে", len(candidates)), map[string]interface{}{
		"assigned":               false,
		"dispatched":             true,
		"online_riders_notified": len(candidates),
	})
}
