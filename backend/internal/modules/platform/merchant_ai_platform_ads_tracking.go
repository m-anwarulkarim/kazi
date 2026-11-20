package platform

import (
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
	"net/http"
	"strconv"
	"strings"
)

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
