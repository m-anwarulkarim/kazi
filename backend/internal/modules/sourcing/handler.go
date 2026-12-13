package sourcing

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type Handler struct {
	engine *Engine
}

func NewHandler(engine *Engine) *Handler {
	return &Handler{engine: engine}
}

func (h *Handler) RegisterPublicRoutes(r chi.Router, optionalAuth func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		if optionalAuth != nil {
			r.Use(optionalAuth)
		}
		r.Post("/search", h.CustomerSearch)
	})
}

func (h *Handler) RegisterMerchantRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(authMiddleware)
		r.Use(middleware.RequireRole("merchant", "admin", "super_admin"))
		r.Post("/sourcing/search", h.MerchantSearch)
		r.Post("/sourcing/import", h.MerchantImport)
	})
}

type customerSearchReq struct {
	Query       string `json:"query"`
	CountryCode string `json:"country_code"`
	ZoneID      string `json:"zone_id"`
	MaxResults  int    `json:"max_results"`
}

// CustomerSourcingCard intentionally strips supplier URLs, domains, raw supplier cost,
// commission breakdown, and internal diagnostics so customers see a clean native KAZI experience.
type CustomerSourcingCard struct {
	CandidateKey           string  `json:"candidate_key"`
	Title                  string  `json:"title"`
	Brand                  string  `json:"brand,omitempty"`
	ImageURL               string  `json:"image_url,omitempty"`
	InStock                bool    `json:"in_stock"`
	Badge                  string  `json:"badge"`
	ETALabel               string  `json:"eta_label"`
	TotalPriceMinor        int64   `json:"total_price_minor"`
	Currency               string  `json:"currency"`
	AdvancePct             float64 `json:"advance_pct"`
	AdvanceRequiredMinor   int64   `json:"advance_required_minor"`
	BalanceOnDeliveryMinor int64   `json:"balance_on_delivery_minor"`
}

func makeCandidateKey(sourceURL, title string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(sourceURL) + "|" + strings.TrimSpace(title)))
	return hex.EncodeToString(sum[:8])
}

// CustomerSearch executes native customer zero-miss sourcing strictly gated by Admin's customer_sourcing_enabled.
func (h *Handler) CustomerSearch(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil {
		response.Success(w, http.StatusOK, "Sourcing unavailable", map[string]any{"enabled": false, "items": []CustomerSourcingCard{}})
		return
	}
	var req customerSearchReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	q := strings.TrimSpace(req.Query)
	if len(q) < 2 {
		response.Success(w, http.StatusOK, "Query too short", map[string]any{"enabled": true, "items": []CustomerSourcingCard{}})
		return
	}

	var countryID *uuid.UUID
	countryCode := strings.ToUpper(strings.TrimSpace(req.CountryCode))
	if gc := middleware.GetGeoContextFromContext(r.Context()); gc != nil {
		if !gc.IsGlobal && gc.CountryID != uuid.Nil {
			cid := gc.CountryID
			countryID = &cid
		}
		if countryCode == "" && gc.CountryCode != "" {
			countryCode = strings.ToUpper(gc.CountryCode)
		}
	}
	var zoneID *uuid.UUID
	if strings.TrimSpace(req.ZoneID) != "" {
		if zid, err := uuid.Parse(strings.TrimSpace(req.ZoneID)); err == nil {
			zoneID = &zid
		}
	}

	settings, _ := ResolveEffectiveSettings(r.Context(), h.engine.db, nil, zoneID, countryID)
	if !settings.CustomerSourcingEnabled {
		response.Success(w, http.StatusOK, "Customer sourcing is disabled", map[string]any{
			"enabled": false,
			"items":   []CustomerSourcingCard{},
		})
		return
	}

	res, err := h.engine.Search(r.Context(), SearchRequest{
		Query:         q,
		CountryID:     countryID,
		CountryCode:   countryCode,
		ZoneID:        zoneID,
		ExternalOnly:  true,
		ForceAllTiers: false,
		MaxResults:    req.MaxResults,
	})
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	cards := make([]CustomerSourcingCard, 0, len(res.Accepted))
	for _, item := range res.Accepted {
		if item.Tier == 1 || item.Pricing == nil || item.Pricing.TotalPriceMinor <= 0 {
			continue
		}
		eta := "3–7 days"
		if item.Tier == 2 {
			eta = "2–4 days"
		}
		cards = append(cards, CustomerSourcingCard{
			CandidateKey:           makeCandidateKey(item.SourceURL, item.Title),
			Title:                  item.Title,
			Brand:                  item.Brand,
			ImageURL:               item.ImageURL,
			InStock:                item.InStock,
			Badge:                  "Verified Sourcing",
			ETALabel:               eta,
			TotalPriceMinor:        item.Pricing.TotalPriceMinor,
			Currency:               item.Pricing.TargetCurrency,
			AdvancePct:             item.Pricing.AdvancePct,
			AdvanceRequiredMinor:   item.Pricing.AdvanceRequiredMinor,
			BalanceOnDeliveryMinor: item.Pricing.BalanceOnDeliveryMinor,
		})
	}

	response.Success(w, http.StatusOK, "Verified sourcing results", map[string]any{
		"enabled":          true,
		"normalized_query": res.NormalizedQuery,
		"currency":         res.TargetCurrency,
		"items":            cards,
	})
}

type merchantInfoRow struct {
	ID        uuid.UUID  `gorm:"column:id"`
	CountryID *uuid.UUID `gorm:"column:country_id"`
	ZoneID    *uuid.UUID `gorm:"column:zone_id"`
}

func (h *Handler) resolveMerchantForActor(ctx context.Context, userID uuid.UUID) (*merchantInfoRow, error) {
	var row merchantInfoRow
	err := h.engine.db.WithContext(ctx).Raw(`
		SELECT id, country_id, zone_id
		FROM merchants
		WHERE user_id = ? AND deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT 1
	`, userID).Scan(&row).Error
	if err != nil || row.ID == uuid.Nil {
		return nil, fmt.Errorf("merchant store not found for this account")
	}
	return &row, nil
}

type merchantSearchReq struct {
	Query       string `json:"query"`
	BypassCache bool   `json:"bypass_cache"`
}

type MerchantSourcingCandidate struct {
	Tier                 int    `json:"tier"`
	SourceDomain         string `json:"source_domain"`
	SourceURL            string `json:"source_url"`
	Title                string `json:"title"`
	Brand                string `json:"brand,omitempty"`
	ImageURL             string `json:"image_url,omitempty"`
	InStock              bool   `json:"in_stock"`
	ConfidenceScore      int    `json:"confidence_score"`
	SourceCostMinor      int64  `json:"source_cost_minor"`
	SuggestedPriceMinor  int64  `json:"suggested_price_minor"`
	MaxAllowedPriceMinor int64  `json:"max_allowed_price_minor"`
	Currency             string `json:"currency"`
}

// MerchantSearch lets a merchant search Tier-2/Tier-3 external products strictly governed by merchant_import_enabled.
func (h *Handler) MerchantSearch(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil || h.engine.db == nil {
		response.Error(w, http.StatusServiceUnavailable, "Sourcing engine unavailable")
		return
	}
	userID := middleware.GetUserID(r)
	merchant, err := h.resolveMerchantForActor(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, err.Error())
		return
	}

	settings, _ := ResolveEffectiveSettings(r.Context(), h.engine.db, &merchant.ID, merchant.ZoneID, merchant.CountryID)
	if !settings.MerchantImportEnabled {
		response.Error(w, http.StatusForbidden, "External product sourcing & import is currently disabled by Admin")
		return
	}

	var req merchantSearchReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	q := strings.TrimSpace(req.Query)
	if len(q) < 2 {
		response.Error(w, http.StatusBadRequest, "Enter at least 2 characters to search")
		return
	}

	res, err := h.engine.Search(r.Context(), SearchRequest{
		Query:        q,
		MerchantID:   &merchant.ID,
		ZoneID:       merchant.ZoneID,
		CountryID:    merchant.CountryID,
		ExternalOnly: true,
		BypassCache:  req.BypassCache,
		MaxResults:   8,
	})
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	maxMarkup := settings.MerchantMaxMarkupPct
	if maxMarkup < 0 {
		maxMarkup = 0
	}
	suggestedMarkup := math.Min(maxMarkup, 15.0)

	items := make([]MerchantSourcingCandidate, 0, len(res.Accepted))
	for _, c := range res.Accepted {
		if c.Pricing == nil || c.Pricing.SourceCostMinor <= 0 {
			continue
		}
		srcCost := c.Pricing.SourceCostMinor
		maxPrice := int64(math.Round(float64(srcCost) * (1.0 + maxMarkup/100.0)))
		suggPrice := int64(math.Round(float64(srcCost) * (1.0 + suggestedMarkup/100.0)))
		items = append(items, MerchantSourcingCandidate{
			Tier:                 c.Tier,
			SourceDomain:         c.SourceDomain,
			SourceURL:            c.SourceURL,
			Title:                c.Title,
			Brand:                c.Brand,
			ImageURL:             c.ImageURL,
			InStock:              c.InStock,
			ConfidenceScore:      c.ConfidenceScore,
			SourceCostMinor:      srcCost,
			SuggestedPriceMinor:  suggPrice,
			MaxAllowedPriceMinor: maxPrice,
			Currency:             c.Pricing.TargetCurrency,
		})
	}

	response.Success(w, http.StatusOK, "External products found", map[string]any{
		"normalized_query": res.NormalizedQuery,
		"currency":         res.TargetCurrency,
		"max_markup_pct":   maxMarkup,
		"approval_mode":    settings.MerchantImportApprovalMode,
		"items":            items,
	})
}

type merchantImportReq struct {
	Title             string `json:"title"`
	Brand             string `json:"brand"`
	Description       string `json:"description"`
	ImageURL          string `json:"image_url"`
	CategoryID        string `json:"category_id"`
	SourceURL         string `json:"source_url"`
	SourceDomain      string `json:"source_domain"`
	SourceCostMinor   int64  `json:"source_cost_minor"`
	SellingPriceMinor int64  `json:"selling_price_minor"`
	Currency          string `json:"currency"`
	SourceTier        int    `json:"source_tier"`
}

// MerchantImport adds a sourced external product to the merchant's store catalog,
// strictly enforcing merchant_import_enabled, merchant_max_markup_pct, and merchant_import_approval_mode.
func (h *Handler) MerchantImport(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil || h.engine.db == nil {
		response.Error(w, http.StatusServiceUnavailable, "Sourcing engine unavailable")
		return
	}
	userID := middleware.GetUserID(r)
	merchant, err := h.resolveMerchantForActor(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, err.Error())
		return
	}

	settings, _ := ResolveEffectiveSettings(r.Context(), h.engine.db, &merchant.ID, merchant.ZoneID, merchant.CountryID)
	if !settings.MerchantImportEnabled {
		response.Error(w, http.StatusForbidden, "External product import is disabled by Admin")
		return
	}

	var req merchantImportReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	title := strings.TrimSpace(req.Title)
	if len(title) < 2 {
		response.Error(w, http.StatusBadRequest, "Product title is required")
		return
	}
	if req.SourceCostMinor <= 0 || req.SellingPriceMinor <= 0 {
		response.Error(w, http.StatusBadRequest, "Source cost and selling price must be greater than 0")
		return
	}

	// Enforce domain policy on import as well
	if strings.TrimSpace(req.SourceURL) != "" {
		if ok, _, reason := CheckDomainPolicy(req.SourceURL, settings.AllowedDomains, settings.BlockedDomains); !ok {
			response.Error(w, http.StatusForbidden, reason)
			return
		}
	}

	markupPct := 0.0
	if req.SellingPriceMinor > req.SourceCostMinor {
		markupPct = (float64(req.SellingPriceMinor-req.SourceCostMinor) / float64(req.SourceCostMinor)) * 100.0
	}
	if markupPct > settings.MerchantMaxMarkupPct+0.01 {
		response.Error(w, http.StatusBadRequest, fmt.Sprintf(
			"Selling price markup (%.1f%%) exceeds the Admin limit of %.1f%%",
			markupPct, settings.MerchantMaxMarkupPct,
		))
		return
	}

	var catID *uuid.UUID
	if strings.TrimSpace(req.CategoryID) != "" {
		if parsed, err := uuid.Parse(strings.TrimSpace(req.CategoryID)); err == nil {
			catID = &parsed
		}
	}
	cur := strings.ToUpper(strings.TrimSpace(req.Currency))
	if cur == "" {
		cur = "BDT"
	}
	dom := NormalizeDomain(req.SourceDomain)
	if dom == "" && req.SourceURL != "" {
		dom = NormalizeDomain(req.SourceURL)
	}

	// Link existing external_product_cache row if present
	var cacheID *uuid.UUID
	if strings.TrimSpace(req.SourceURL) != "" {
		var cid uuid.UUID
		if err := h.engine.db.WithContext(r.Context()).Raw(
			`SELECT id FROM external_product_cache WHERE source_url = ? LIMIT 1`,
			strings.TrimSpace(req.SourceURL),
		).Scan(&cid).Error; err == nil && cid != uuid.Nil {
			cacheID = &cid
		}
	}

	approvalStatus := "pending_review"
	isAvailable := false
	prodStatus := "pending"
	if settings.MerchantImportApprovalMode == "auto_approve" {
		approvalStatus = "approved"
		isAvailable = true
		prodStatus = "active"
	}

	imgArr := "{}"
	if strings.TrimSpace(req.ImageURL) != "" {
		cleanImg := strings.ReplaceAll(strings.TrimSpace(req.ImageURL), `"`, `\"`)
		imgArr = fmt.Sprintf(`{"%s"}`, cleanImg)
	}

	var newProductID uuid.UUID
	if err := h.engine.db.WithContext(r.Context()).Raw(`
		INSERT INTO products (
			merchant_id, category_id, name, brand, description,
			price, cost_price, currency, image_urls,
			is_available, status, translations,
			sourcing_cache_id, sourcing_source_url, sourcing_source_domain,
			sourcing_source_cost_minor, sourcing_markup_pct, sourcing_approval_status,
			created_at, updated_at
		) VALUES (
			?, ?, ?, NULLIF(?, ''), NULLIF(?, ''),
			?, ?, ?, ?::text[],
			?, ?, '{}'::jsonb,
			?, NULLIF(?, ''), NULLIF(?, ''),
			?, ?, ?,
			now(), now()
		)
		RETURNING id
	`,
		merchant.ID, catID, title, strings.TrimSpace(req.Brand), strings.TrimSpace(req.Description),
		req.SellingPriceMinor, req.SourceCostMinor, cur, imgArr,
		isAvailable, prodStatus,
		cacheID, strings.TrimSpace(req.SourceURL), dom,
		req.SourceCostMinor, math.Round(markupPct*100)/100, approvalStatus,
	).Scan(&newProductID).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to import product into your store")
		return
	}

	// Invalidate merchant menu cache
	if h.engine.rdb != nil {
		_ = h.engine.rdb.Del(r.Context(),
			fmt.Sprintf("rest:menu:%s", merchant.ID.String()),
			fmt.Sprintf("restaurant:menu:%s", merchant.ID.String()),
		).Err()
	}

	msg := "Product imported and submitted for Admin review"
	if approvalStatus == "approved" {
		msg = "Product imported and published to your store"
	}
	response.Success(w, http.StatusCreated, msg, map[string]any{
		"product_id":      newProductID,
		"approval_status": approvalStatus,
		"is_available":    isAvailable,
		"markup_pct":      math.Round(markupPct*100) / 100,
	})
}
