package restaurant

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type merchantCommissionRuleView struct {
	ID                  uuid.UUID                `json:"id"`
	Name                string                   `json:"name"`
	RuleType            string                   `json:"rule_type"`
	CalcType            string                   `json:"calc_type"`
	TierBasis           string                   `json:"tier_basis"`
	CommissionPct       float64                  `json:"commission_pct"`
	FlatAmount          int64                    `json:"flat_amount"`
	ApplyPer            string                   `json:"apply_per"`
	Tiers               []finance.CommissionTier `json:"tiers"`
	CategoryName        string                   `json:"category_name,omitempty"`
	ProductName         string                   `json:"product_name,omitempty"`
	MinOrder            int64                    `json:"min_order"`
	Priority            int                      `json:"priority"`
	IsActive            bool                     `json:"is_active"`
}

type merchantCommissionRequestView struct {
	ID                 uuid.UUID   `json:"id"`
	MerchantID         uuid.UUID   `json:"merchant_id"`
	Scope              string      `json:"scope"`
	CategoryID         *uuid.UUID  `json:"category_id,omitempty"`
	CategoryName       string      `json:"category_name,omitempty"`
	ProductID          *uuid.UUID  `json:"product_id,omitempty"`
	ProductName        string      `json:"product_name,omitempty"`
	ProposedCalcType   string      `json:"proposed_calc_type"`
	ProposedTierBasis  string      `json:"proposed_tier_basis"`
	ProposedPct        *float64    `json:"proposed_pct,omitempty"`
	ProposedFlatAmount int64       `json:"proposed_flat_amount"`
	ProposedApplyPer   string      `json:"proposed_apply_per"`
	ProposedTiers      models.JSON `json:"proposed_tiers"`
	Reason             string      `json:"reason"`
	Status             string      `json:"status"`
	AdminNote          *string     `json:"admin_note,omitempty"`
	ReviewedAt         *time.Time  `json:"reviewed_at,omitempty"`
	CreatedAt          time.Time   `json:"created_at"`
}

type createMerchantCommissionRequestBody struct {
	Scope              string                   `json:"scope"`              // merchant | category | product
	CategoryID         *uuid.UUID               `json:"category_id,omitempty"`
	ProductID          *uuid.UUID               `json:"product_id,omitempty"`
	ProposedCalcType   string                   `json:"proposed_calc_type"` // percentage | flat_amount | tiered
	ProposedTierBasis  string                   `json:"proposed_tier_basis,omitempty"`
	ProposedPct        *float64                 `json:"proposed_pct,omitempty"`
	ProposedFlatAmount int64                    `json:"proposed_flat_amount"`
	ProposedApplyPer   string                   `json:"proposed_apply_per,omitempty"`
	ProposedTiers      []finance.CommissionTier `json:"proposed_tiers,omitempty"`
	Reason             string                   `json:"reason"`
}

type merchantCommissionPreviewBody struct {
	OrderAmountPaisa int64                         `json:"order_amount_paisa"`
	Items            []finance.CommissionLineInput `json:"items,omitempty"`
}

func (h *RestaurantHandler) GetMyCommission(w http.ResponseWriter, r *http.Request) {
	merchantID, err := h.getMerchantIDForUser(r)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Merchant store not found")
		return
	}

	db := h.service.GetDB().WithContext(r.Context())

	var defaultRate float64 = 15.0
	var zoneID *uuid.UUID
	var mRow struct {
		CommissionRate *float64   `gorm:"column:commission_rate"`
		ZoneID         *uuid.UUID `gorm:"column:zone_id"`
	}
	if err := db.Raw(`SELECT commission_rate, zone_id FROM merchants WHERE id = ? LIMIT 1`, merchantID).Scan(&mRow).Error; err == nil {
		if mRow.CommissionRate != nil && *mRow.CommissionRate > 0 {
			defaultRate = *mRow.CommissionRate
		}
		zoneID = mRow.ZoneID
	}

	type rawRule struct {
		ID            uuid.UUID  `gorm:"column:id"`
		Name          string     `gorm:"column:name"`
		RuleType      string     `gorm:"column:rule_type"`
		CalcType      string     `gorm:"column:calc_type"`
		TierBasis     string     `gorm:"column:tier_basis"`
		CommissionPct float64    `gorm:"column:commission_pct"`
		FlatAmount    int64      `gorm:"column:flat_amount"`
		ApplyPer      string     `gorm:"column:apply_per"`
		TiersRaw      []byte     `gorm:"column:tiers"`
		CategoryName  string     `gorm:"column:category_name"`
		ProductName   string     `gorm:"column:product_name"`
		MinOrder      int64      `gorm:"column:min_order"`
		Priority      int        `gorm:"column:priority"`
		IsActive      bool       `gorm:"column:is_active"`
	}
	var rawRules []rawRule
	_ = db.Raw(`
		SELECT cr.id, cr.name, cr.rule_type,
		       COALESCE(NULLIF(cr.calc_type, ''), 'percentage') AS calc_type,
		       COALESCE(NULLIF(cr.tier_basis, ''), 'amount') AS tier_basis,
		       COALESCE(cr.commission_pct, 0) AS commission_pct,
		       COALESCE(cr.flat_amount, 0) AS flat_amount,
		       COALESCE(NULLIF(cr.apply_per, ''), 'order') AS apply_per,
		       COALESCE(cr.tiers, '[]'::jsonb) AS tiers,
		       COALESCE(pc.name, mc.name, '') AS category_name,
		       COALESCE(p.name, '') AS product_name,
		       COALESCE(cr.min_order, 0) AS min_order,
		       COALESCE(cr.priority, 0) AS priority,
		       COALESCE(cr.is_active, true) AS is_active
		FROM commission_rules cr
		LEFT JOIN product_categories pc ON pc.id = cr.product_category_id
		LEFT JOIN merchant_categories mc ON mc.id = cr.category_id
		LEFT JOIN products p ON p.id = cr.product_id
		WHERE cr.is_active = true
		  AND (
		    cr.merchant_id = ?
		    OR (cr.rule_type = 'zone' AND cr.zone_id = ?)
		    OR (cr.rule_type = 'global')
		    OR (cr.rule_type = 'product' AND p.merchant_id = ?)
		    OR (cr.rule_type = 'category' AND pc.merchant_id = ?)
		  )
		ORDER BY cr.priority DESC, cr.created_at DESC
	`, merchantID, zoneID, merchantID, merchantID).Scan(&rawRules).Error

	storeRules := []merchantCommissionRuleView{}
	categoryRules := []merchantCommissionRuleView{}
	productRules := []merchantCommissionRuleView{}
	for _, rr := range rawRules {
		var tiers []finance.CommissionTier
		if len(rr.TiersRaw) > 0 {
			_ = json.Unmarshal(rr.TiersRaw, &tiers)
		}
		if tiers == nil {
			tiers = []finance.CommissionTier{}
		}
		v := merchantCommissionRuleView{
			ID:            rr.ID,
			Name:          rr.Name,
			RuleType:      rr.RuleType,
			CalcType:      rr.CalcType,
			TierBasis:     rr.TierBasis,
			CommissionPct: rr.CommissionPct,
			FlatAmount:    rr.FlatAmount,
			ApplyPer:      rr.ApplyPer,
			Tiers:         tiers,
			CategoryName:  rr.CategoryName,
			ProductName:   rr.ProductName,
			MinOrder:      rr.MinOrder,
			Priority:      rr.Priority,
			IsActive:      rr.IsActive,
		}
		switch rr.RuleType {
		case "product":
			productRules = append(productRules, v)
		case "category":
			categoryRules = append(categoryRules, v)
		default:
			storeRules = append(storeRules, v)
		}
	}

	var reqs []merchantCommissionRequestView
	_ = db.Raw(`
		SELECT mcr.id, mcr.merchant_id, mcr.scope, mcr.category_id, mcr.product_id,
		       COALESCE(pc.name, mc.name, '') AS category_name,
		       COALESCE(p.name, '') AS product_name,
		       mcr.proposed_calc_type, COALESCE(NULLIF(mcr.proposed_tier_basis, ''), 'amount') AS proposed_tier_basis,
		       mcr.proposed_pct, mcr.proposed_flat_amount,
		       mcr.proposed_apply_per, COALESCE(mcr.proposed_tiers, '[]'::jsonb) AS proposed_tiers,
		       mcr.reason, mcr.status, mcr.admin_note, mcr.reviewed_at, mcr.created_at
		FROM merchant_commission_requests mcr
		LEFT JOIN product_categories pc ON pc.id = mcr.category_id
		LEFT JOIN merchant_categories mc ON mc.id = mcr.category_id
		LEFT JOIN products p ON p.id = mcr.product_id
		WHERE mcr.merchant_id = ?
		ORDER BY mcr.created_at DESC
		LIMIT 30
	`, merchantID).Scan(&reqs).Error
	if reqs == nil {
		reqs = []merchantCommissionRequestView{}
	}

	response.Success(w, http.StatusOK, "Merchant commission configuration loaded", map[string]any{
		"default_rate_pct": defaultRate,
		"store_rules":      storeRules,
		"category_rules":   categoryRules,
		"product_rules":    productRules,
		"recent_requests":  reqs,
	})
}

func (h *RestaurantHandler) PreviewMyCommission(w http.ResponseWriter, r *http.Request) {
	merchantID, err := h.getMerchantIDForUser(r)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Merchant store not found")
		return
	}
	var body merchantCommissionPreviewBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	base := body.OrderAmountPaisa
	if base <= 0 && len(body.Items) > 0 {
		for _, it := range body.Items {
			base += it.LineTotal
		}
	}
	if base <= 0 {
		response.Error(w, http.StatusBadRequest, "order_amount_paisa must be greater than 0")
		return
	}

	db := h.service.GetDB()
	cfg := finance.LoadConfig(r.Context(), db)
	evalRes, err := finance.EvaluateOrderCommissionDB(r.Context(), db, merchantID, nil, base, body.Items, cfg)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to preview commission")
		return
	}
	response.Success(w, http.StatusOK, "Commission preview computed", evalRes)
}

func (h *RestaurantHandler) GetMyCommissionRequests(w http.ResponseWriter, r *http.Request) {
	merchantID, err := h.getMerchantIDForUser(r)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Merchant store not found")
		return
	}
	var reqs []merchantCommissionRequestView
	_ = h.service.GetDB().WithContext(r.Context()).Raw(`
		SELECT mcr.id, mcr.merchant_id, mcr.scope, mcr.category_id, mcr.product_id,
		       COALESCE(pc.name, mc.name, '') AS category_name,
		       COALESCE(p.name, '') AS product_name,
		       mcr.proposed_calc_type, COALESCE(NULLIF(mcr.proposed_tier_basis, ''), 'amount') AS proposed_tier_basis,
		       mcr.proposed_pct, mcr.proposed_flat_amount,
		       mcr.proposed_apply_per, COALESCE(mcr.proposed_tiers, '[]'::jsonb) AS proposed_tiers,
		       mcr.reason, mcr.status, mcr.admin_note, mcr.reviewed_at, mcr.created_at
		FROM merchant_commission_requests mcr
		LEFT JOIN product_categories pc ON pc.id = mcr.category_id
		LEFT JOIN merchant_categories mc ON mc.id = mcr.category_id
		LEFT JOIN products p ON p.id = mcr.product_id
		WHERE mcr.merchant_id = ?
		ORDER BY mcr.created_at DESC
		LIMIT 50
	`, merchantID).Scan(&reqs).Error
	if reqs == nil {
		reqs = []merchantCommissionRequestView{}
	}
	response.Success(w, http.StatusOK, "Commission requests retrieved", reqs)
}

func (h *RestaurantHandler) CreateMyCommissionRequest(w http.ResponseWriter, r *http.Request) {
	merchantID, err := h.getMerchantIDForUser(r)
	if err != nil {
		response.Error(w, http.StatusNotFound, "Merchant store not found")
		return
	}
	userID := middleware.GetUserID(r)
	var body createMerchantCommissionRequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	scope := strings.ToLower(strings.TrimSpace(body.Scope))
	if scope != "merchant" && scope != "category" && scope != "product" {
		response.Error(w, http.StatusBadRequest, "scope must be 'merchant', 'category', or 'product'")
		return
	}
	calcType := strings.ToLower(strings.TrimSpace(body.ProposedCalcType))
	if calcType != "percentage" && calcType != "flat_amount" && calcType != "tiered" {
		response.Error(w, http.StatusBadRequest, "proposed_calc_type must be 'percentage', 'flat_amount', or 'tiered'")
		return
	}
	if calcType == "percentage" {
		if body.ProposedPct == nil || *body.ProposedPct < 0 || *body.ProposedPct > 100 {
			response.Error(w, http.StatusBadRequest, "proposed_pct must be between 0 and 100")
			return
		}
	}
	if calcType == "flat_amount" && body.ProposedFlatAmount < 0 {
		response.Error(w, http.StatusBadRequest, "proposed_flat_amount must be >= 0")
		return
	}
	if calcType == "tiered" {
		if err := finance.ValidateTiers(body.ProposedTiers); err != nil {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	reason := strings.TrimSpace(body.Reason)
	if len(reason) < 5 {
		response.Error(w, http.StatusBadRequest, "Please provide a brief justification (at least 5 characters)")
		return
	}
	applyPer := strings.ToLower(strings.TrimSpace(body.ProposedApplyPer))
	if applyPer != "item" {
		applyPer = "order"
	}
	tierBasis := strings.ToLower(strings.TrimSpace(body.ProposedTierBasis))
	if tierBasis != "quantity" {
		tierBasis = "amount"
	}

	db := h.service.GetDB().WithContext(r.Context())

	// Reject duplicate pending request for the same scope/target
	var dup int64
	dq := db.Table("merchant_commission_requests").Where("merchant_id = ? AND scope = ? AND status = 'pending'", merchantID, scope)
	if scope == "category" && body.CategoryID != nil {
		dq = dq.Where("category_id = ?", *body.CategoryID)
	} else if scope == "product" && body.ProductID != nil {
		dq = dq.Where("product_id = ?", *body.ProductID)
	}
	_ = dq.Count(&dup).Error
	if dup > 0 {
		response.Error(w, http.StatusConflict, "A pending commission request already exists for this scope")
		return
	}

	tiersBytes, _ := json.Marshal(body.ProposedTiers)
	if len(body.ProposedTiers) == 0 {
		tiersBytes = []byte("[]")
	}

	newID := uuid.New()
	if err := db.Exec(`
		INSERT INTO merchant_commission_requests
			(id, merchant_id, requested_by, scope, category_id, product_id,
			 proposed_calc_type, proposed_tier_basis, proposed_pct, proposed_flat_amount, proposed_apply_per,
			 proposed_tiers, reason, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?, 'pending', now(), now())
	`, newID, merchantID, userID, scope, body.CategoryID, body.ProductID,
		calcType, tierBasis, body.ProposedPct, body.ProposedFlatAmount, applyPer,
		string(tiersBytes), reason).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to submit commission request")
		return
	}

	response.Success(w, http.StatusCreated, "Commission negotiation request submitted for Super Admin review", map[string]any{
		"id":     newID,
		"status": "pending",
	})
}
