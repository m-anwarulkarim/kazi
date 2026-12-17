package sourcing

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

type NotifPublisher interface {
	SendToUser(userID uuid.UUID, data []byte)
	SendToRole(target string, data []byte)
}

type Handler struct {
	engine   *Engine
	notifHub NotifPublisher
}

func NewHandler(engine *Engine) *Handler {
	return &Handler{engine: engine}
}

func (h *Handler) SetNotifHub(hub NotifPublisher) {
	h.notifHub = hub
}

func (h *Handler) RegisterPublicRoutes(r chi.Router, optionalAuth func(http.Handler) http.Handler) {
	r.Get("/image", h.ProxyCandidateImage)
	r.Group(func(r chi.Router) {
		if optionalAuth != nil {
			r.Use(optionalAuth)
		}
		r.Post("/search", h.CustomerSearch)
		r.Post("/seek", h.CustomerCreateSeek)
		r.Get("/seek", h.CustomerListSeek)
		r.Get("/seek/{id}", h.CustomerGetSeek)
		r.Post("/seek/{id}/end", h.CustomerEndSeek)
		r.Get("/merchant-terms", h.GetMerchantSourcingTerms)
		r.Get("/item-details", h.GetCandidateItemDetails)
		r.Post("/orders", h.CreateConciergeOrder)
		r.Get("/orders/track", h.TrackConciergeOrder)
		r.Get("/orders/{id}/negotiation", h.CustomerGetNegotiation)
		r.Post("/orders/{id}/counter", h.CustomerCounterOffer)
		r.Post("/orders/{id}/decision", h.CustomerDecision)
	})
}

func (h *Handler) RegisterCustomerRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(authMiddleware)
		r.Get("/orders/my", h.ListMyConciergeOrders)
		r.Get("/quotations", h.CustomerListQuotations)
		r.Post("/suppliers/suggest", h.SuggestSupplier)
	})
}

func (h *Handler) RegisterAdminRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Group(func(sub chi.Router) {
		sub.Use(authMiddleware)
		sub.Use(middleware.RequireRole("admin", "super_admin"))
		sub.Get("/sourcing/suppliers", h.AdminListSuppliers)
		sub.Post("/sourcing/suppliers", h.AdminAddSupplier)
		sub.Post("/sourcing/suppliers/{id}/confirm", h.AdminConfirmSupplier)
		sub.Post("/sourcing/suppliers/{id}/reject", h.AdminRejectSupplier)
		sub.Post("/sourcing/suppliers/{id}/reactivate", h.AdminReactivateSupplier)
		sub.Delete("/sourcing/suppliers/{id}", h.AdminDeleteSupplier)
		sub.Get("/sourcing/suppliers/{id}/products", h.AdminBrowseSupplierProducts)
		sub.Post("/sourcing/suppliers/import-product", h.AdminImportSupplierProduct)
		sub.Get("/sourcing/automation-settings", h.AdminGetAutomationSettings)
		sub.Put("/sourcing/automation-settings", h.AdminUpdateAutomationSettings)
		sub.Get("/sourcing/orders/{id}/negotiation", h.AdminGetNegotiation)
		sub.Post("/sourcing/orders/{id}/counter", h.AdminCounterOffer)
		sub.Post("/sourcing/orders/{id}/decision", h.AdminDecision)
	})
}

func (h *Handler) RegisterMerchantRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(authMiddleware)
		r.Use(middleware.RequireRole("merchant", "admin", "super_admin"))
		r.Post("/sourcing/search", h.MerchantSearch)
		r.Post("/sourcing/import", h.MerchantImport)
		r.Post("/sourcing/rehost-images", h.MerchantRehostImages)
		r.Post("/sourcing/purchase-stock", h.MerchantPurchaseStock)
		r.Post("/sourcing/bulk-quote", h.MerchantBulkQuote)
		r.Post("/sourcing/seek", h.MerchantCreateSeekTasks)
		r.Get("/sourcing/seek", h.MerchantListSeekTasks)
		r.Post("/sourcing/seek/{id}/end", h.MerchantEndSeekTask)
		r.Post("/sourcing/seek/{id}/retry", h.MerchantRetrySeekTask)
		r.Post("/sourcing/seek/{id}/bulk-quote", h.MerchantRequestSeekBulkQuote)
		r.Get("/sourcing/quotations", h.MerchantListQuotations)
		r.Get("/sourcing/orders/{id}/negotiation", h.MerchantGetNegotiation)
		r.Post("/sourcing/orders/{id}/counter", h.MerchantCounterOffer)
		r.Post("/sourcing/orders/{id}/decision", h.MerchantDecision)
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
	CandidateKey           string   `json:"candidate_key"`
	Title                  string   `json:"title"`
	Brand                  string   `json:"brand,omitempty"`
	ImageURL               string   `json:"image_url,omitempty"`
	ImageURLs              []string `json:"image_urls,omitempty"`
	Description            string   `json:"description,omitempty"`
	Specs                  []string `json:"specs,omitempty"`
	Rating                 float64  `json:"rating,omitempty"`
	ReviewCount            int      `json:"review_count,omitempty"`
	InStock                bool     `json:"in_stock"`
	Badge                  string   `json:"badge"`
	OriginCountry          string   `json:"origin_country,omitempty"`
	DeliveryMethod         string   `json:"delivery_method,omitempty"`
	ETALabel               string   `json:"eta_label"`
	ItemPriceMinor           int64  `json:"item_price_minor"`
	DeliveryChargeMinor      int64  `json:"delivery_charge_minor"`
	DeliveryPriceUnconfirmed bool   `json:"delivery_price_unconfirmed,omitempty"`
	TotalPriceMinor          int64  `json:"total_price_minor"`
	Currency               string   `json:"currency"`
	AdvanceMode            string   `json:"advance_mode"`
	RequiresAdminQuote     bool     `json:"requires_admin_quote,omitempty"`
	GapSharingApplied      bool     `json:"gap_sharing_applied,omitempty"`
	GapDiscountMinor       int64    `json:"gap_discount_minor,omitempty"`
	AdvancePct             float64  `json:"advance_pct"`
	AdvanceRequiredMinor   int64    `json:"advance_required_minor"`
	BalanceOnDeliveryMinor int64    `json:"balance_on_delivery_minor"`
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
	if countryCode != "" && h.engine.db != nil {
		var cidStr string
		if err := h.engine.db.WithContext(r.Context()).Raw(`
			SELECT id::text FROM countries WHERE UPPER(code) = ? AND is_active = true LIMIT 1
		`, countryCode).Scan(&cidStr).Error; err == nil {
			if cid, perr := uuid.Parse(strings.TrimSpace(cidStr)); perr == nil && cid != uuid.Nil {
				countryID = &cid
			}
		}
	}
	if gc := middleware.GetGeoContextFromContext(r.Context()); gc != nil {
		if countryID == nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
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

	var customerIDPtr *uuid.UUID
	if uid := middleware.GetUserID(r); uid != uuid.Nil {
		u := uid
		customerIDPtr = &u
	}

	res, err := h.engine.Search(r.Context(), SearchRequest{
		Query:         q,
		CountryID:     countryID,
		CountryCode:   countryCode,
		ZoneID:        zoneID,
		CustomerID:    customerIDPtr,
		ExternalOnly:  true,
		ForceAllTiers: false,
		MaxResults:    req.MaxResults,
	})
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	limit := req.MaxResults
	if limit < 12 {
		limit = 12
	}
	if limit > 20 {
		limit = 20
	}

	cards := make([]CustomerSourcingCard, 0, len(res.Accepted))
	for _, item := range res.Accepted {
		if item.Tier == 1 || item.Pricing == nil || item.Pricing.TotalPriceMinor <= 0 {
			continue
		}
		eta := strings.TrimSpace(item.ETALabel)
		if eta == "" {
			eta = "3–7 days"
			if item.Tier == 2 {
				eta = "2–4 days"
			}
		}
		key := CacheCandidate(r.Context(), h.engine.rdb, &item)
		imgCount := len(item.ImageURLs)
		if imgCount == 0 && strings.TrimSpace(item.ImageURL) != "" {
			imgCount = 1
		}
		proxiedURLs := buildProxiedImageURLs(key, imgCount)
		proxyImageURL := ""
		if len(proxiedURLs) > 0 {
			proxyImageURL = proxiedURLs[0]
		}
		badge := "Verified Sourcing"
		if len(cards) == 0 {
			badge = "Best Price"
		}
		cards = append(cards, CustomerSourcingCard{
			CandidateKey:           key,
			Title:                  item.Title,
			Brand:                  item.Brand,
			ImageURL:               proxyImageURL,
			ImageURLs:              proxiedURLs,
			Description:            SanitizeTextForBuyer(item.Description, item.SourceDomain),
			Specs:                  SanitizeSpecsForBuyer(item.Specs, item.SourceDomain),
			Rating:                 item.Rating,
			ReviewCount:            item.ReviewCount,
			InStock:                item.InStock,
			Badge:                  badge,
			OriginCountry:          item.OriginCountry,
			DeliveryMethod:         item.DeliveryMethod,
			ETALabel:               eta,
			ItemPriceMinor:           item.Pricing.ItemPriceMinor,
			DeliveryChargeMinor:      item.Pricing.DeliveryChargeMinor,
			DeliveryPriceUnconfirmed: item.DeliveryPriceUnconfirmed || item.Pricing.DeliveryPriceUnconfirmed,
			TotalPriceMinor:          item.Pricing.TotalPriceMinor,
			Currency:               item.Pricing.TargetCurrency,
			AdvanceMode:            item.Pricing.AdvanceMode,
			RequiresAdminQuote:     item.Pricing.RequiresAdminQuote,
			GapSharingApplied:      item.Pricing.GapSharingApplied,
			GapDiscountMinor:       item.Pricing.GapDiscountMinor,
			AdvancePct:             item.Pricing.AdvancePct,
			AdvanceRequiredMinor:   item.Pricing.AdvanceRequiredMinor,
			BalanceOnDeliveryMinor: item.Pricing.BalanceOnDeliveryMinor,
		})
		if len(cards) >= limit {
			break
		}
	}

	response.Success(w, http.StatusOK, "Verified sourcing results", map[string]any{
		"enabled":              true,
		"normalized_query":     res.NormalizedQuery,
		"currency":             res.TargetCurrency,
		"delivery_unavailable": res.DeliveryUnavailable,
		"undeliverable_count":  res.UndeliverableCount,
		"items":                cards,
	})
}

func isPrivateOrLoopbackHost(host string) bool {
	if host == "" || strings.EqualFold(host, "localhost") {
		return true
	}
	ips, err := net.LookupIP(host)
	if err != nil || len(ips) == 0 {
		return true
	}
	for _, ip := range ips {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
			return true
		}
	}
	return false
}

// ProxyCandidateImage streams external candidate product images through our backend
// using the Redis-cached candidate snapshot so third-party supplier domains are never leaked.
func (h *Handler) ProxyCandidateImage(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil || h.engine.rdb == nil {
		http.NotFound(w, r)
		return
	}
	key := strings.TrimSpace(r.URL.Query().Get("key"))
	if key == "" || len(key) > 64 {
		http.NotFound(w, r)
		return
	}
	idx, ok := parseImageProxyIdx(r.URL.Query().Get("idx"))
	if !ok {
		http.NotFound(w, r)
		return
	}

	var detail *EnrichedCandidateDetail
	if rawDetail, err := h.engine.rdb.Get(r.Context(), "sourcing:detail:"+key).Bytes(); err == nil && len(rawDetail) > 0 {
		var d EnrichedCandidateDetail
		if err := json.Unmarshal(rawDetail, &d); err == nil {
			detail = &d
		}
	}

	var cand *SourcingCandidate
	if rawCand, err := h.engine.rdb.Get(r.Context(), "sourcing:candidate:"+key).Bytes(); err == nil && len(rawCand) > 0 {
		var c SourcingCandidate
		if err := json.Unmarshal(rawCand, &c); err == nil {
			cand = &c
		}
	}

	imgURL, found := resolveCandidateImageURL(detail, cand, idx)
	if !found {
		http.NotFound(w, r)
		return
	}
	parsed, err := url.Parse(imgURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		http.NotFound(w, r)
		return
	}
	if isPrivateOrLoopbackHost(parsed.Hostname()) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, imgURL, nil)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; KaziMediaProxy/1.0)")
	req.Header.Set("Accept", "image/avif,image/webp,image/png,image/jpeg,image/*;q=0.8")

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		http.NotFound(w, r)
		return
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
	if err != nil || len(data) == 0 {
		http.NotFound(w, r)
		return
	}
	ct := strings.TrimSpace(resp.Header.Get("Content-Type"))
	if !strings.HasPrefix(strings.ToLower(ct), "image/") {
		ct = http.DetectContentType(data)
	}
	if !strings.HasPrefix(strings.ToLower(ct), "image/") {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

type merchantInfoRow struct {
	ID        uuid.UUID  `gorm:"column:id"`
	CountryID *uuid.UUID `gorm:"column:country_id"`
	ZoneID    *uuid.UUID `gorm:"column:zone_id"`
}

func (h *Handler) resolveMerchantForActor(ctx context.Context, userID uuid.UUID) (*merchantInfoRow, error) {
	var row merchantInfoRow
	if managedID, ok := middleware.GetManagedMerchantID(ctx); ok {
		err := h.engine.db.WithContext(ctx).Raw(`
			SELECT id, country_id, zone_id
			FROM merchants
			WHERE id = ? AND deleted_at IS NULL
			LIMIT 1
		`, managedID).Scan(&row).Error
		if err != nil || row.ID == uuid.Nil {
			return nil, fmt.Errorf("managed merchant store not found")
		}
		return &row, nil
	}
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
	CandidateKey         string   `json:"candidate_key"`
	Tier                 int      `json:"tier"`
	Title                string   `json:"title"`
	Brand                string   `json:"brand,omitempty"`
	ImageURL             string   `json:"image_url,omitempty"`
	ImageURLs            []string `json:"image_urls,omitempty"`
	Description          string   `json:"description,omitempty"`
	Specs                []string `json:"specs,omitempty"`
	Rating               float64  `json:"rating,omitempty"`
	ReviewCount          int      `json:"review_count,omitempty"`
	InStock              bool     `json:"in_stock"`
	ConfidenceScore      int      `json:"confidence_score"`
	SourceCostMinor          int64    `json:"source_cost_minor"`
	DeliveryChargeMinor      int64    `json:"delivery_charge_minor"`
	DeliveryPriceUnconfirmed bool     `json:"delivery_price_unconfirmed,omitempty"`
	OriginCountry            string   `json:"origin_country,omitempty"`
	DeliveryMethod       string   `json:"delivery_method,omitempty"`
	ETALabel             string   `json:"eta_label,omitempty"`
	SuggestedPriceMinor  int64    `json:"suggested_price_minor"`
	MaxAllowedPriceMinor int64    `json:"max_allowed_price_minor"`
	Currency             string   `json:"currency"`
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

	isAffiliate := IsPlatformAffiliateMerchant(r.Context(), h.engine.db, merchant.ID)
	items := make([]MerchantSourcingCandidate, 0, len(res.Accepted))
	for _, c := range res.Accepted {
		if c.Pricing == nil || c.Pricing.SourceCostMinor <= 0 {
			continue
		}
		key := CacheCandidate(r.Context(), h.engine.rdb, &c)
		imgCount := len(c.ImageURLs)
		if imgCount == 0 && strings.TrimSpace(c.ImageURL) != "" {
			imgCount = 1
		}
		proxiedURLs := buildProxiedImageURLs(key, imgCount)
		proxyImg := ""
		if len(proxiedURLs) > 0 {
			proxyImg = proxiedURLs[0]
		}
		srcCost := ComputeMerchantVisibleSourcePriceMinor(c.Pricing, isAffiliate)
		maxPrice := int64(math.Round(float64(srcCost) * (1.0 + maxMarkup/100.0)))
		suggPrice := int64(math.Round(float64(srcCost) * (1.0 + suggestedMarkup/100.0)))
		items = append(items, MerchantSourcingCandidate{
			CandidateKey:             key,
			Tier:                     c.Tier,
			Title:                    c.Title,
			Brand:                    c.Brand,
			ImageURL:                 proxyImg,
			ImageURLs:                proxiedURLs,
			Description:              SanitizeTextForBuyer(c.Description, c.SourceDomain),
			Specs:                    SanitizeSpecsForBuyer(c.Specs, c.SourceDomain),
			Rating:                   c.Rating,
			ReviewCount:              c.ReviewCount,
			InStock:                  c.InStock,
			ConfidenceScore:          c.ConfidenceScore,
			SourceCostMinor:          srcCost,
			DeliveryChargeMinor:      c.Pricing.DeliveryChargeMinor,
			DeliveryPriceUnconfirmed: c.DeliveryPriceUnconfirmed || c.Pricing.DeliveryPriceUnconfirmed,
			OriginCountry:            c.OriginCountry,
			DeliveryMethod:           c.DeliveryMethod,
			ETALabel:                 c.ETALabel,
			SuggestedPriceMinor:      suggPrice,
			MaxAllowedPriceMinor:     maxPrice,
			Currency:                 c.Pricing.TargetCurrency,
		})
	}

	var autoApproveLimitConverted *int64
	if settings.AutoApproveLimitMinor != nil {
		if *settings.AutoApproveLimitMinor <= 0 {
			zero := int64(0)
			autoApproveLimitConverted = &zero
		} else {
			fxCfg := LoadFXConfig(r.Context(), h.engine.db)
			conv, _ := ConvertMinorWithConfig(*settings.AutoApproveLimitMinor, settings.SettingsCurrency, res.TargetCurrency, fxCfg)
			autoApproveLimitConverted = &conv
		}
	}

	response.Success(w, http.StatusOK, "External products found", map[string]any{
		"normalized_query":         res.NormalizedQuery,
		"currency":                 res.TargetCurrency,
		"max_markup_pct":           maxMarkup,
		"approval_mode":            settings.MerchantImportApprovalMode,
		"auto_approve_limit_minor": autoApproveLimitConverted,
		"delivery_unavailable":     res.DeliveryUnavailable,
		"undeliverable_count":      res.UndeliverableCount,
		"items":                    items,
	})
}

type merchantImportReq struct {
	CandidateKey        string   `json:"candidate_key"`
	Title               string   `json:"title"`
	Brand               string   `json:"brand"`
	Description         string   `json:"description"`
	ImageURL            string   `json:"image_url"`
	ImageURLs           []string `json:"image_urls"`
	CategoryID          string   `json:"category_id"`
	SourceURL           string   `json:"source_url"`
	SourceDomain        string   `json:"source_domain"`
	SourceCostMinor     int64    `json:"source_cost_minor"`
	SellingPriceMinor   int64    `json:"selling_price_minor"`
	Currency            string   `json:"currency"`
	SourceTier          int      `json:"source_tier"`
	OriginCountry       string   `json:"origin_country"`
	DeliveryMethod      string   `json:"delivery_method"`
	ETALabel            string   `json:"eta_label"`
	DeliveryChargeMinor int64    `json:"delivery_charge_minor"`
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

	// Securely resolve authoritative source_url, source_domain, images, and source_cost_minor from Redis when candidate_key is provided
	candKey := strings.TrimSpace(req.CandidateKey)
	if candKey == "" && strings.Contains(req.ImageURL, "key=") {
		if parsedImg, perr := url.Parse(strings.TrimSpace(req.ImageURL)); perr == nil {
			if k := strings.TrimSpace(parsedImg.Query().Get("key")); k != "" && len(k) <= 64 {
				candKey = k
			}
		}
	}
	if candKey != "" && h.engine.rdb != nil {
		if rawCand, rerr := h.engine.rdb.Get(r.Context(), "sourcing:candidate:"+candKey).Bytes(); rerr == nil && len(rawCand) > 0 {
			var cached SourcingCandidate
			if uerr := json.Unmarshal(rawCand, &cached); uerr == nil {
				if cached.SourceURL != "" {
					req.SourceURL = cached.SourceURL
				}
				if cached.SourceDomain != "" {
					req.SourceDomain = cached.SourceDomain
				}
				if len(cached.ImageURLs) > 0 && len(req.ImageURLs) == 0 {
					req.ImageURLs = cached.ImageURLs
				}
				if strings.TrimSpace(cached.ImageURL) != "" && (strings.TrimSpace(req.ImageURL) == "" || strings.Contains(req.ImageURL, "/sourcing/image")) {
					req.ImageURL = strings.TrimSpace(cached.ImageURL)
				}
				if cached.Pricing != nil && cached.Pricing.SourceCostMinor > 0 {
					isAff := IsPlatformAffiliateMerchant(r.Context(), h.engine.db, merchant.ID)
					req.SourceCostMinor = ComputeMerchantVisibleSourcePriceMinor(cached.Pricing, isAff)
					if strings.TrimSpace(req.Currency) == "" {
						req.Currency = cached.Pricing.TargetCurrency
					}
					if req.DeliveryChargeMinor <= 0 {
						req.DeliveryChargeMinor = cached.Pricing.DeliveryChargeMinor
					}
				}
				if strings.TrimSpace(req.Title) == "" {
					req.Title = cached.Title
				}
				if strings.TrimSpace(req.Brand) == "" {
					req.Brand = cached.Brand
				}
				if strings.TrimSpace(req.Description) == "" && cached.Description != "" {
					req.Description = SanitizeTextForBuyer(cached.Description, cached.SourceDomain)
				}
				if strings.TrimSpace(req.OriginCountry) == "" {
					req.OriginCountry = cached.OriginCountry
				}
				if strings.TrimSpace(req.DeliveryMethod) == "" {
					req.DeliveryMethod = cached.DeliveryMethod
				}
				if strings.TrimSpace(req.ETALabel) == "" {
					req.ETALabel = cached.ETALabel
				}
			}
		}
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
		var cidStr string
		if err := h.engine.db.WithContext(r.Context()).Raw(
			`SELECT id FROM external_product_cache WHERE source_url = ? LIMIT 1`,
			strings.TrimSpace(req.SourceURL),
		).Scan(&cidStr).Error; err == nil {
			if cid, parseErr := uuid.Parse(strings.TrimSpace(cidStr)); parseErr == nil && cid != uuid.Nil {
				cacheID = &cid
			}
		}
	}

	fxCfg := LoadFXConfig(r.Context(), h.engine.db)
	autoApprove, limitConverted, approveReason := EvaluateMerchantAutoApprove(req.SellingPriceMinor, cur, settings, fxCfg)

	approvalStatus := "pending_review"
	isAvailable := false
	prodStatus := "draft"
	if autoApprove {
		approvalStatus = "approved"
		isAvailable = true
		prodStatus = "active"
	}

	_, targetCountry, _ := h.engine.resolveTargetCountryAndCurrency(r.Context(), SearchRequest{
		CountryID: merchant.CountryID,
	})
	originCountry := strings.ToUpper(strings.TrimSpace(req.OriginCountry))
	if originCountry == "" {
		domOrURL := req.SourceURL
		if strings.TrimSpace(domOrURL) == "" {
			domOrURL = dom
		}
		originCountry = InferOriginCountry(domOrURL, cur, targetCountry)
	}
	_, defaultMethod, defaultETA, _ := EvaluateDeliveryFeasibility(originCountry, targetCountry, settings)
	deliveryMethod := strings.ToLower(strings.TrimSpace(req.DeliveryMethod))
	switch deliveryMethod {
	case "seller_direct", "own_fleet", "courier_api":
	default:
		deliveryMethod = defaultMethod
	}
	etaLabel := strings.TrimSpace(req.ETALabel)
	if etaLabel == "" {
		etaLabel = defaultETA
	}
	deliveryCharge := req.DeliveryChargeMinor
	if deliveryCharge < 0 {
		deliveryCharge = 0
	}

	// Always permanently re-host images into /uploads/products/... (never store expiring Redis proxy URLs)
	fallbackImgs := make([]string, 0, len(req.ImageURLs)+1)
	if strings.TrimSpace(req.ImageURL) != "" {
		fallbackImgs = append(fallbackImgs, strings.TrimSpace(req.ImageURL))
	}
	fallbackImgs = append(fallbackImgs, req.ImageURLs...)
	permanentImgs := h.rehostCandidateImages(r.Context(), candKey, fallbackImgs)
	imgArr := formatPGTextArray(permanentImgs)

	var newProductIDStr string
	if err := h.engine.db.WithContext(r.Context()).Raw(`
		INSERT INTO products (
			merchant_id, category_id, name, brand, description,
			price, cost_price, currency, image_urls,
			is_available, status, translations,
			sourcing_cache_id, sourcing_source_url, sourcing_source_domain,
			sourcing_source_cost_minor, sourcing_markup_pct, sourcing_approval_status,
			sourcing_origin_country, sourcing_delivery_method, sourcing_eta_label, sourcing_delivery_charge_minor,
			created_at, updated_at
		) VALUES (
			?, ?, ?, NULLIF(?, ''), NULLIF(?, ''),
			?, ?, ?, ?::text[],
			?, ?, '{}'::jsonb,
			?, NULLIF(?, ''), NULLIF(?, ''),
			?, ?, ?,
			NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), ?,
			now(), now()
		)
		RETURNING id
	`,
		merchant.ID, catID, title, strings.TrimSpace(req.Brand), strings.TrimSpace(req.Description),
		req.SellingPriceMinor, req.SourceCostMinor, cur, imgArr,
		isAvailable, prodStatus,
		cacheID, strings.TrimSpace(req.SourceURL), dom,
		req.SourceCostMinor, math.Round(markupPct*100)/100, approvalStatus,
		originCountry, deliveryMethod, etaLabel, deliveryCharge,
	).Scan(&newProductIDStr).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to import product into your store")
		return
	}
	newProductID, _ := uuid.Parse(strings.TrimSpace(newProductIDStr))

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
	} else if approveReason != "" {
		msg = approveReason
	}
	response.Success(w, http.StatusCreated, msg, map[string]any{
		"product_id":               newProductID,
		"approval_status":          approvalStatus,
		"approval_reason":          approveReason,
		"auto_approve_limit_minor": limitConverted,
		"is_available":             isAvailable,
		"markup_pct":               math.Round(markupPct*100) / 100,
		"origin_country":           originCountry,
		"delivery_method":          deliveryMethod,
		"eta_label":                etaLabel,
		"delivery_charge_minor":    deliveryCharge,
		"image_urls":               permanentImgs,
	})
}

// --- Permanent Image Re-Hosting & Merchant B2B Sourcing Endpoints ---

func formatPGTextArray(items []string) string {
	if len(items) == 0 {
		return "{}"
	}
	escaped := make([]string, 0, len(items))
	for _, s := range items {
		clean := strings.TrimSpace(s)
		if clean == "" {
			continue
		}
		clean = strings.ReplaceAll(clean, `\`, `\\`)
		clean = strings.ReplaceAll(clean, `"`, `\"`)
		escaped = append(escaped, `"`+clean+`"`)
	}
	if len(escaped) == 0 {
		return "{}"
	}
	return "{" + strings.Join(escaped, ",") + "}"
}

func extForImageContentType(ct string) string {
	lower := strings.ToLower(strings.TrimSpace(ct))
	switch {
	case strings.Contains(lower, "png"):
		return ".png"
	case strings.Contains(lower, "webp"):
		return ".webp"
	case strings.Contains(lower, "gif"):
		return ".gif"
	case strings.Contains(lower, "avif"):
		return ".avif"
	default:
		return ".jpg"
	}
}

func resolveUploadRoot() string {
	uploadRoot := strings.TrimSpace(os.Getenv("UPLOAD_DIR"))
	if uploadRoot == "" {
		uploadRoot = "./uploads"
	}
	return uploadRoot
}

func downloadAndSaveProductImage(ctx context.Context, rawURL string, productsDir string) (string, bool) {
	u := strings.TrimSpace(rawURL)
	if u == "" {
		return "", false
	}
	// Already a permanent local upload path
	if strings.HasPrefix(u, "/uploads/products/") && !strings.Contains(u, "..") {
		return u, true
	}
	// Never persist expiring proxy links
	if strings.HasPrefix(u, "/api/v1/sourcing/image") {
		return "", false
	}
	parsed, err := url.Parse(u)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return "", false
	}
	if isPrivateOrLoopbackHost(parsed.Hostname()) {
		return "", false
	}

	dlCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(dlCtx, http.MethodGet, u, nil)
	if err != nil {
		return "", false
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; KaziMediaRehost/1.0)")
	req.Header.Set("Accept", "image/avif,image/webp,image/png,image/jpeg,image/*;q=0.8")

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", false
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
	if err != nil || len(data) == 0 {
		return "", false
	}
	ct := strings.TrimSpace(resp.Header.Get("Content-Type"))
	if !strings.HasPrefix(strings.ToLower(ct), "image/") {
		ct = http.DetectContentType(data)
	}
	if !strings.HasPrefix(strings.ToLower(ct), "image/") {
		return "", false
	}

	ext := extForImageContentType(ct)
	filename := fmt.Sprintf("src_%s%s", strings.ReplaceAll(uuid.NewString(), "-", ""), ext)
	dstPath := filepath.Join(productsDir, filename)
	if err := os.WriteFile(dstPath, data, 0o644); err != nil {
		return "", false
	}
	return "/uploads/products/" + filename, true
}

// rehostCandidateImages downloads up to 6 gallery images for a candidate (from Redis detail/candidate
// or fallback URLs) and persists them permanently under UPLOAD_DIR/products/, returning /uploads/products/... URLs.
func (h *Handler) rehostCandidateImages(ctx context.Context, candKey string, fallbackURLs []string) []string {
	var sourceURLs []string

	// Keep any already-rehosted local /uploads/products/... paths first
	for _, fu := range fallbackURLs {
		clean := strings.TrimSpace(fu)
		if strings.HasPrefix(clean, "/uploads/products/") && !strings.Contains(clean, "..") {
			sourceURLs = append(sourceURLs, clean)
		}
	}

	if len(sourceURLs) == 0 && candKey != "" && h.engine != nil && h.engine.rdb != nil {
		if rawDetail, err := h.engine.rdb.Get(ctx, "sourcing:detail:"+candKey).Bytes(); err == nil && len(rawDetail) > 0 {
			var detail EnrichedCandidateDetail
			if err := json.Unmarshal(rawDetail, &detail); err == nil && len(detail.RawImageURLs) > 0 {
				sourceURLs = append(sourceURLs, detail.RawImageURLs...)
			}
		}
		if len(sourceURLs) == 0 {
			if rawCand, err := h.engine.rdb.Get(ctx, "sourcing:candidate:"+candKey).Bytes(); err == nil && len(rawCand) > 0 {
				var cand SourcingCandidate
				if err := json.Unmarshal(rawCand, &cand); err == nil {
					if len(cand.ImageURLs) > 0 {
						sourceURLs = append(sourceURLs, cand.ImageURLs...)
					} else if strings.TrimSpace(cand.ImageURL) != "" {
						sourceURLs = append(sourceURLs, strings.TrimSpace(cand.ImageURL))
					}
				}
			}
		}
	}

	if len(sourceURLs) == 0 {
		for _, fu := range fallbackURLs {
			clean := strings.TrimSpace(fu)
			if strings.HasPrefix(clean, "http://") || strings.HasPrefix(clean, "https://") {
				sourceURLs = append(sourceURLs, clean)
			}
		}
	}

	if len(sourceURLs) == 0 {
		return []string{}
	}
	if len(sourceURLs) > maxGalleryImages {
		sourceURLs = sourceURLs[:maxGalleryImages]
	}

	productsDir := filepath.Join(resolveUploadRoot(), "products")
	if err := os.MkdirAll(productsDir, 0o755); err != nil {
		return []string{}
	}

	out := make([]string, 0, len(sourceURLs))
	seen := make(map[string]struct{}, len(sourceURLs))
	for _, raw := range sourceURLs {
		if len(out) >= maxGalleryImages {
			break
		}
		saved, ok := downloadAndSaveProductImage(ctx, raw, productsDir)
		if !ok || saved == "" {
			// Fallback: preserve valid external http(s) URL so Admin & catalog never show an empty placeholder
			if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
				saved = raw
			} else {
				continue
			}
		}
		if _, dup := seen[saved]; dup {
			continue
		}
		seen[saved] = struct{}{}
		out = append(out, saved)
	}
	return out
}

type merchantRehostImagesReq struct {
	CandidateKey string `json:"candidate_key"`
}

// MerchantRehostImages downloads and permanently stores up to 6 candidate gallery images in /uploads/products/.
func (h *Handler) MerchantRehostImages(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil || h.engine.rdb == nil {
		response.Error(w, http.StatusServiceUnavailable, "Sourcing engine unavailable")
		return
	}
	var req merchantRehostImagesReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	key := strings.TrimSpace(req.CandidateKey)
	if key == "" || len(key) > 64 {
		response.Error(w, http.StatusBadRequest, "candidate_key is required")
		return
	}
	urls := h.rehostCandidateImages(r.Context(), key, nil)
	response.Success(w, http.StatusOK, "Images re-hosted permanently", map[string]any{
		"image_urls": urls,
	})
}

type merchantPurchaseStockReq struct {
	CandidateKey    string `json:"candidate_key"`
	Quantity        int    `json:"quantity"`
	DeliveryAddress string `json:"delivery_address"`
	Notes           string `json:"notes"`
}

// MerchantPurchaseStock lets a merchant purchase sourced stock for their own inventory.
func (h *Handler) MerchantPurchaseStock(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil || h.engine.db == nil || h.engine.rdb == nil {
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
		response.Error(w, http.StatusForbidden, "External product sourcing is currently disabled by Admin")
		return
	}

	var req merchantPurchaseStockReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	candKey := strings.TrimSpace(req.CandidateKey)
	if candKey == "" {
		response.Error(w, http.StatusBadRequest, "candidate_key is required")
		return
	}
	qty := req.Quantity
	if qty < 1 {
		qty = 1
	}
	if qty > 10000 {
		response.Error(w, http.StatusBadRequest, "Quantity exceeds maximum allowed (10,000)")
		return
	}
	address := strings.TrimSpace(req.DeliveryAddress)
	if address == "" {
		_ = h.engine.db.WithContext(r.Context()).Raw(`SELECT COALESCE(address, '') FROM merchants WHERE id = ? LIMIT 1`, merchant.ID).Scan(&address).Error
		address = strings.TrimSpace(address)
	}
	if len(address) < 3 {
		response.Error(w, http.StatusBadRequest, "Please provide a delivery address")
		return
	}

	rawCand, err := h.engine.rdb.Get(r.Context(), "sourcing:candidate:"+candKey).Bytes()
	if err != nil || len(rawCand) == 0 {
		response.Error(w, http.StatusGone, "This sourcing quote has expired. Please search again.")
		return
	}
	var cand SourcingCandidate
	if err := json.Unmarshal(rawCand, &cand); err != nil || cand.Pricing == nil {
		response.Error(w, http.StatusGone, "This sourcing quote has expired. Please search again.")
		return
	}
	if cand.SourceURL != "" {
		if ok, _, reason := CheckDomainPolicy(cand.SourceURL, settings.AllowedDomains, settings.BlockedDomains); !ok {
			response.Error(w, http.StatusForbidden, reason)
			return
		}
	}

	resolvedCountryID, targetCountry, targetCurrency := h.engine.resolveTargetCountryAndCurrency(r.Context(), SearchRequest{
		CountryID: merchant.CountryID,
	})
	rates := LoadFXRates(r.Context(), h.engine.db)
	pricing := CalculatePricing(
		cand.Tier,
		cand.Pricing.RawSourcePriceMinor*int64(qty),
		cand.Pricing.RawSourceShippingMinor*int64(qty),
		cand.Pricing.SourceCurrency,
		targetCurrency,
		settings,
		rates,
	)

	originCountry := strings.ToUpper(strings.TrimSpace(cand.OriginCountry))
	if originCountry == "" {
		originCountry = InferOriginCountry(cand.SourceURL, cand.Pricing.SourceCurrency, targetCountry)
	}
	_, defaultMethod, defaultETA, _ := EvaluateDeliveryFeasibility(originCountry, targetCountry, settings)
	deliveryMethod := strings.ToLower(strings.TrimSpace(cand.DeliveryMethod))
	switch deliveryMethod {
	case "seller_direct", "own_fleet", "courier_api":
	default:
		deliveryMethod = defaultMethod
	}
	etaLabel := strings.TrimSpace(cand.ETALabel)
	if etaLabel == "" {
		etaLabel = defaultETA
	}

	permanentImgs := h.rehostCandidateImages(r.Context(), candKey, nil)
	primaryImg := ""
	if len(permanentImgs) > 0 {
		primaryImg = permanentImgs[0]
	} else {
		primaryImg = cand.ImageURL
	}
	imgJSON, _ := json.Marshal(permanentImgs)
	sanitizedDesc := SanitizeTextForBuyer(cand.Description, cand.SourceDomain)

	snapshotJSON, _ := json.Marshal(map[string]any{
		"candidate_key": candKey,
		"title":         cand.Title,
		"brand":         cand.Brand,
		"image_url":     primaryImg,
		"image_urls":    permanentImgs,
		"tier":          cand.Tier,
		"quantity":      qty,
	})

	orderID := uuid.New()
	orderCode := fmt.Sprintf("B2B-%s-%s", time.Now().UTC().Format("20060102"), strings.ToUpper(orderID.String()[:4]))
	sourceTier := cand.Tier
	if sourceTier != 2 && sourceTier != 3 {
		sourceTier = 3
	}
	notes := strings.TrimSpace(req.Notes)

	if err := h.engine.db.WithContext(r.Context()).Exec(`
		INSERT INTO external_sourcing_orders (
			id, order_code, order_kind, customer_id, merchant_id, country_id,
			source_tier, partner_source_id, source_url, source_domain,
			product_snapshot, image_urls, description, notes, quantity,
			source_cost_minor, commission_minor, inbound_shipping_minor, last_mile_fee_minor,
			delivery_charge_minor, advance_pct, requires_admin_quote,
			origin_country, delivery_method, eta_label,
			total_price_minor, advance_required_minor, advance_paid_minor,
			currency, status, payment_method, delivery_address, delivery_notes,
			created_at, updated_at
		) VALUES (
			?, ?, 'merchant_stock_purchase', ?, ?, ?,
			?, ?, ?, ?,
			?::jsonb, ?::jsonb, NULLIF(?, ''), NULLIF(?, ''), ?,
			?, ?, ?, ?,
			?, ?, ?,
			NULLIF(?, ''), ?, NULLIF(?, ''),
			?, ?, 0,
			?, 'quoted', 'manual_bank', ?, NULLIF(?, ''),
			now(), now()
		)
	`,
		orderID, orderCode, userID, merchant.ID, resolvedCountryID,
		sourceTier, cand.PartnerSourceID, cand.SourceURL, cand.SourceDomain,
		string(snapshotJSON), string(imgJSON), sanitizedDesc, notes, qty,
		pricing.SourceCostMinor, pricing.CommissionMinor, pricing.InboundShippingMinor, pricing.LastMileFeeMinor,
		pricing.DeliveryChargeMinor, pricing.AdvancePct, pricing.RequiresAdminQuote,
		originCountry, deliveryMethod, etaLabel,
		pricing.TotalPriceMinor, pricing.AdvanceRequiredMinor,
		pricing.TargetCurrency, address, notes,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to submit stock purchase order")
		return
	}
	h.persistOrderFxXRay(r.Context(), orderID, &cand, pricing, "", "")

	response.Success(w, http.StatusCreated, "Stock purchase request submitted", map[string]any{
		"id":                     orderID,
		"order_code":             orderCode,
		"order_kind":             "merchant_stock_purchase",
		"status":                 "quoted",
		"quantity":               qty,
		"total_price_minor":      pricing.TotalPriceMinor,
		"advance_required_minor": pricing.AdvanceRequiredMinor,
		"currency":               pricing.TargetCurrency,
		"image_urls":             permanentImgs,
		"delivery_address":       address,
		"notes":                  notes,
	})
}

type merchantBulkQuoteReq struct {
	CandidateKey         string `json:"candidate_key"`
	Quantity             int    `json:"quantity"`
	TargetUnitPriceMinor int64  `json:"target_unit_price_minor"`
	Notes                string `json:"notes"`
}

// MerchantBulkQuote lets a merchant request a custom B2B bulk wholesale quote from Admin Sourcing Desk.
func (h *Handler) MerchantBulkQuote(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil || h.engine.db == nil || h.engine.rdb == nil {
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
		response.Error(w, http.StatusForbidden, "External product sourcing is currently disabled by Admin")
		return
	}

	var req merchantBulkQuoteReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	candKey := strings.TrimSpace(req.CandidateKey)
	if candKey == "" {
		response.Error(w, http.StatusBadRequest, "candidate_key is required")
		return
	}
	qty := req.Quantity
	if qty < 1 {
		response.Error(w, http.StatusBadRequest, "Quantity must be at least 1")
		return
	}
	if qty > 100000 {
		response.Error(w, http.StatusBadRequest, "Quantity exceeds maximum allowed (100,000)")
		return
	}

	rawCand, err := h.engine.rdb.Get(r.Context(), "sourcing:candidate:"+candKey).Bytes()
	if err != nil || len(rawCand) == 0 {
		response.Error(w, http.StatusGone, "This sourcing quote has expired. Please search again.")
		return
	}
	var cand SourcingCandidate
	if err := json.Unmarshal(rawCand, &cand); err != nil || cand.Pricing == nil {
		response.Error(w, http.StatusGone, "This sourcing quote has expired. Please search again.")
		return
	}

	resolvedCountryID, targetCountry, targetCurrency := h.engine.resolveTargetCountryAndCurrency(r.Context(), SearchRequest{
		CountryID: merchant.CountryID,
	})
	rates := LoadFXRates(r.Context(), h.engine.db)
	pricing := CalculatePricing(
		cand.Tier,
		cand.Pricing.RawSourcePriceMinor*int64(qty),
		cand.Pricing.RawSourceShippingMinor*int64(qty),
		cand.Pricing.SourceCurrency,
		targetCurrency,
		settings,
		rates,
	)

	originCountry := strings.ToUpper(strings.TrimSpace(cand.OriginCountry))
	if originCountry == "" {
		originCountry = InferOriginCountry(cand.SourceURL, cand.Pricing.SourceCurrency, targetCountry)
	}
	_, defaultMethod, defaultETA, _ := EvaluateDeliveryFeasibility(originCountry, targetCountry, settings)
	deliveryMethod := strings.ToLower(strings.TrimSpace(cand.DeliveryMethod))
	switch deliveryMethod {
	case "seller_direct", "own_fleet", "courier_api":
	default:
		deliveryMethod = defaultMethod
	}
	etaLabel := strings.TrimSpace(cand.ETALabel)
	if etaLabel == "" {
		etaLabel = defaultETA
	}

	var address string
	_ = h.engine.db.WithContext(r.Context()).Raw(`SELECT COALESCE(address, '') FROM merchants WHERE id = ? LIMIT 1`, merchant.ID).Scan(&address).Error

	permanentImgs := h.rehostCandidateImages(r.Context(), candKey, nil)
	primaryImg := ""
	if len(permanentImgs) > 0 {
		primaryImg = permanentImgs[0]
	} else {
		primaryImg = cand.ImageURL
	}
	imgJSON, _ := json.Marshal(permanentImgs)
	sanitizedDesc := SanitizeTextForBuyer(cand.Description, cand.SourceDomain)

	snapshotJSON, _ := json.Marshal(map[string]any{
		"candidate_key": candKey,
		"title":         cand.Title,
		"brand":         cand.Brand,
		"image_url":     primaryImg,
		"image_urls":    permanentImgs,
		"tier":          cand.Tier,
		"quantity":      qty,
	})

	orderID := uuid.New()
	orderCode := fmt.Sprintf("RFQ-%s-%s", time.Now().UTC().Format("20060102"), strings.ToUpper(orderID.String()[:4]))
	sourceTier := cand.Tier
	if sourceTier != 2 && sourceTier != 3 {
		sourceTier = 3
	}
	var targetUnitPrice *int64
	if req.TargetUnitPriceMinor > 0 {
		v := req.TargetUnitPriceMinor
		targetUnitPrice = &v
	}
	notes := strings.TrimSpace(req.Notes)

	if err := h.engine.db.WithContext(r.Context()).Exec(`
		INSERT INTO external_sourcing_orders (
			id, order_code, order_kind, customer_id, merchant_id, country_id,
			source_tier, partner_source_id, source_url, source_domain,
			product_snapshot, image_urls, description, notes, quantity,
			target_unit_price_minor,
			source_cost_minor, commission_minor, inbound_shipping_minor, last_mile_fee_minor,
			delivery_charge_minor, advance_pct, requires_admin_quote,
			origin_country, delivery_method, eta_label,
			total_price_minor, advance_required_minor, advance_paid_minor,
			currency, status, payment_method, delivery_address, delivery_notes,
			created_at, updated_at
		) VALUES (
			?, ?, 'merchant_bulk_quote', ?, ?, ?,
			?, ?, ?, ?,
			?::jsonb, ?::jsonb, NULLIF(?, ''), NULLIF(?, ''), ?,
			?,
			?, ?, ?, ?,
			?, ?, true,
			NULLIF(?, ''), ?, NULLIF(?, ''),
			?, ?, 0,
			?, 'quote_requested', 'manual_bank', ?, NULLIF(?, ''),
			now(), now()
		)
	`,
		orderID, orderCode, userID, merchant.ID, resolvedCountryID,
		sourceTier, cand.PartnerSourceID, cand.SourceURL, cand.SourceDomain,
		string(snapshotJSON), string(imgJSON), sanitizedDesc, notes, qty,
		targetUnitPrice,
		pricing.SourceCostMinor, pricing.CommissionMinor, pricing.InboundShippingMinor, pricing.LastMileFeeMinor,
		pricing.DeliveryChargeMinor, pricing.AdvancePct,
		originCountry, deliveryMethod, etaLabel,
		pricing.TotalPriceMinor, pricing.AdvanceRequiredMinor,
		pricing.TargetCurrency, strings.TrimSpace(address), notes,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to submit bulk quote request")
		return
	}
	h.persistOrderFxXRay(r.Context(), orderID, &cand, pricing, "", "")

	response.Success(w, http.StatusCreated, "Bulk quote request submitted", map[string]any{
		"id":                      orderID,
		"order_code":              orderCode,
		"order_kind":              "merchant_bulk_quote",
		"status":                  "quote_requested",
		"quantity":                qty,
		"target_unit_price_minor": targetUnitPrice,
		"total_price_minor":       pricing.TotalPriceMinor,
		"currency":                pricing.TargetCurrency,
		"image_urls":              permanentImgs,
		"notes":                   notes,
	})
}

type createConciergeOrderReq struct {
	CandidateKey    string `json:"candidate_key"`
	Quantity        int    `json:"quantity"`
	DeliveryAddress string `json:"delivery_address"`
	DeliveryNotes   string `json:"delivery_notes"`
	CustomerPhone   string `json:"customer_phone"`
	GuestName       string `json:"guest_name"`
	GuestPhone      string `json:"guest_phone"`
	GuestEmail      string `json:"guest_email"`
	PaymentMethod   string `json:"payment_method"` // "wallet" | "cod_advance_pending" | "manual_bank"
	CountryCode     string `json:"country_code"`
	ZoneID          string `json:"zone_id"`
}

type CustomerConciergeOrderDTO struct {
	ID                     uuid.UUID  `json:"id"`
	OrderCode              string     `json:"order_code"`
	GuestToken             string     `json:"guest_token,omitempty"`
	Title                  string     `json:"title"`
	Brand                  string     `json:"brand,omitempty"`
	ImageURL               string     `json:"image_url,omitempty"`
	Quantity               int        `json:"quantity"`
	OriginCountry          string     `json:"origin_country,omitempty"`
	DeliveryMethod         string     `json:"delivery_method,omitempty"`
	ETALabel               string     `json:"eta_label,omitempty"`
	DeliveryChargeMinor    int64      `json:"delivery_charge_minor,omitempty"`
	AdvancePct             float64    `json:"advance_pct,omitempty"`
	RequiresAdminQuote     bool       `json:"requires_admin_quote,omitempty"`
	TotalPriceMinor        int64      `json:"total_price_minor"`
	AdvanceRequiredMinor   int64      `json:"advance_required_minor"`
	AdvancePaidMinor       int64      `json:"advance_paid_minor"`
	BalanceOnDeliveryMinor int64      `json:"balance_on_delivery_minor"`
	Currency               string     `json:"currency"`
	PaymentMethod          string     `json:"payment_method"`
	DeliveryAddress        string     `json:"delivery_address"`
	Status                 string     `json:"status"`
	RiderName              string     `json:"rider_name,omitempty"`
	RiderPhone             string     `json:"rider_phone,omitempty"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
	DeliveredAt            *time.Time `json:"delivered_at,omitempty"`
}

// CreateConciergeOrder re-verifies candidate pricing server-side, enforces customer_sourcing_enabled,
// debits KAZI Wallet when payment_method == "wallet", and creates an isolated external_sourcing_orders row.
func (h *Handler) CreateConciergeOrder(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil || h.engine.db == nil {
		response.Error(w, http.StatusServiceUnavailable, "Sourcing engine unavailable")
		return
	}
	userID := middleware.GetUserID(r)
	isGuest := userID == uuid.Nil

	var req createConciergeOrderReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	guestName := strings.TrimSpace(req.GuestName)
	guestPhone := strings.TrimSpace(req.GuestPhone)
	if guestPhone == "" {
		guestPhone = strings.TrimSpace(req.CustomerPhone)
	}
	guestEmail := strings.TrimSpace(req.GuestEmail)
	if isGuest {
		if len(guestName) < 2 {
			response.Error(w, http.StatusBadRequest, "Please enter your full name")
			return
		}
		if len(guestPhone) < 6 {
			response.Error(w, http.StatusBadRequest, "Please enter a valid contact phone number")
			return
		}
	}
	candKey := strings.TrimSpace(req.CandidateKey)
	if candKey == "" {
		response.Error(w, http.StatusBadRequest, "candidate_key is required")
		return
	}
	qty := req.Quantity
	if qty < 1 {
		qty = 1
	}
	if qty > 20 {
		response.Error(w, http.StatusBadRequest, "Maximum quantity per concierge order is 20")
		return
	}
	address := strings.TrimSpace(req.DeliveryAddress)
	if len(address) < 5 {
		response.Error(w, http.StatusBadRequest, "Please enter a complete delivery address")
		return
	}
	payMethod := strings.ToLower(strings.TrimSpace(req.PaymentMethod))
	if payMethod == "" {
		if isGuest {
			payMethod = "cod_advance_pending"
		} else {
			payMethod = "wallet"
		}
	}
	switch payMethod {
	case "wallet", "cod_advance_pending", "manual_bank":
	default:
		response.Error(w, http.StatusBadRequest, "payment_method must be wallet, cod_advance_pending, or manual_bank")
		return
	}
	if isGuest && payMethod == "wallet" {
		response.Error(w, http.StatusBadRequest, "Guest checkout does not support KAZI Wallet; please choose Cash on Delivery / Pay on Confirmation")
		return
	}

	var countryID *uuid.UUID
	countryCode := strings.ToUpper(strings.TrimSpace(req.CountryCode))
	if countryCode != "" && h.engine.db != nil {
		var cidStr string
		if err := h.engine.db.WithContext(r.Context()).Raw(`
			SELECT id::text FROM countries WHERE UPPER(code) = ? AND is_active = true LIMIT 1
		`, countryCode).Scan(&cidStr).Error; err == nil {
			if cid, perr := uuid.Parse(strings.TrimSpace(cidStr)); perr == nil && cid != uuid.Nil {
				countryID = &cid
			}
		}
	}
	if gc := middleware.GetGeoContextFromContext(r.Context()); gc != nil {
		if countryID == nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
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
		response.Error(w, http.StatusForbidden, "Customer Concierge Sourcing is currently disabled for your region")
		return
	}

	// Reload authoritative server-side candidate snapshot from Redis
	var cand SourcingCandidate
	loaded := false
	if h.engine.rdb != nil {
		if raw, err := h.engine.rdb.Get(r.Context(), "sourcing:candidate:"+candKey).Bytes(); err == nil && len(raw) > 0 {
			if err := json.Unmarshal(raw, &cand); err == nil && cand.Title != "" {
				loaded = true
			}
		}
	}
	if !loaded || cand.Pricing == nil {
		response.Error(w, http.StatusGone, "This sourcing quote has expired. Please search again to refresh live pricing.")
		return
	}

	// Re-verify Domain Policy & recalculate live pricing for requested quantity
	if cand.SourceURL != "" {
		if ok, _, reason := CheckDomainPolicy(cand.SourceURL, settings.AllowedDomains, settings.BlockedDomains); !ok {
			response.Error(w, http.StatusForbidden, reason)
			return
		}
	}
	resolvedCountryID, targetCountry, targetCurrency := h.engine.resolveTargetCountryAndCurrency(r.Context(), SearchRequest{
		CountryID:   countryID,
		CountryCode: countryCode,
	})
	if countryID == nil {
		countryID = resolvedCountryID
	}
	rates := LoadFXRates(r.Context(), h.engine.db)
	pricing := CalculatePricing(
		cand.Tier,
		cand.Pricing.RawSourcePriceMinor*int64(qty),
		cand.Pricing.RawSourceShippingMinor*int64(qty),
		cand.Pricing.SourceCurrency,
		targetCurrency,
		settings,
		rates,
	)
	if settings.GapSharingEnabled && cand.Pricing.PriorBaselineMinor > 0 {
		ApplyPricingBrain(pricing, cand.Pricing.PriorBaselineMinor*int64(qty), targetCurrency, settings, rates)
	}

	originCountry := strings.ToUpper(strings.TrimSpace(cand.OriginCountry))
	if originCountry == "" {
		domOrURL := cand.SourceURL
		if strings.TrimSpace(domOrURL) == "" {
			domOrURL = cand.SourceDomain
		}
		originCountry = InferOriginCountry(domOrURL, cand.Pricing.SourceCurrency, targetCountry)
	}
	_, defaultMethod, defaultETA, _ := EvaluateDeliveryFeasibility(originCountry, targetCountry, settings)
	deliveryMethod := strings.ToLower(strings.TrimSpace(cand.DeliveryMethod))
	switch deliveryMethod {
	case "seller_direct", "own_fleet", "courier_api":
	default:
		deliveryMethod = defaultMethod
	}
	etaLabel := strings.TrimSpace(cand.ETALabel)
	if etaLabel == "" {
		etaLabel = defaultETA
	}

	orderImgs := dedupeImageURLs(append([]string{cand.ImageURL}, cand.ImageURLs...), maxGalleryImages)
	if orderImgs == nil {
		orderImgs = []string{}
	}
	orderImgsJSON, _ := json.Marshal(orderImgs)
	sanitizedDesc := SanitizeTextForBuyer(cand.Description, cand.SourceDomain)

	snapshotJSON, _ := json.Marshal(map[string]any{
		"candidate_key": candKey,
		"title":         cand.Title,
		"brand":         cand.Brand,
		"image_url":     cand.ImageURL,
		"image_urls":    orderImgs,
		"tier":          cand.Tier,
		"quantity":      qty,
	})

	orderID := uuid.New()
	orderCode := fmt.Sprintf("SRC-%s-%s", time.Now().UTC().Format("20060102"), strings.ToUpper(orderID.String()[:4]))
	guestToken := ""
	var customerIDPtr *uuid.UUID
	if isGuest {
		guestToken = strings.ReplaceAll(uuid.NewString(), "-", "")
	} else {
		uid := userID
		customerIDPtr = &uid
	}
	effectivePhone := strings.TrimSpace(req.CustomerPhone)
	if effectivePhone == "" {
		effectivePhone = guestPhone
	}
	status := "quoted"
	var advancePaid int64 = 0

	txErr := h.engine.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if pricing.RequiresAdminQuote {
			status = "quoted"
		} else if pricing.AdvanceRequiredMinor <= 0 {
			status = "advance_paid"
		} else if payMethod == "wallet" && !isGuest {
			var wRow struct {
				ID      uuid.UUID `gorm:"column:id"`
				Balance int64     `gorm:"column:balance"`
			}
			if err := tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? AND is_active = true FOR UPDATE`, userID).Scan(&wRow).Error; err != nil {
				return err
			}
			if wRow.ID == uuid.Nil {
				return fmt.Errorf("insufficient_wallet:no active KAZI wallet found")
			}
			if wRow.Balance < pricing.AdvanceRequiredMinor {
				return fmt.Errorf("insufficient_wallet:insufficient KAZI wallet balance for advance payment")
			}
			newBal := wRow.Balance - pricing.AdvanceRequiredMinor
			if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newBal, wRow.ID).Error; err != nil {
				return err
			}
			desc := fmt.Sprintf("Concierge sourcing advance for %s (%s)", orderCode, cand.Title)
			if err := tx.Exec(`
				INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
				VALUES (gen_random_uuid(), ?, 'debit', ?, ?, 'sourcing_order', ?, ?, now())
			`, wRow.ID, pricing.AdvanceRequiredMinor, newBal, orderID, desc).Error; err != nil {
				return err
			}
			advancePaid = pricing.AdvanceRequiredMinor
			status = "advance_paid"
		}

		sourceTier := cand.Tier
		if sourceTier != 2 && sourceTier != 3 {
			sourceTier = 3
		}
		return tx.Exec(`
			INSERT INTO external_sourcing_orders (
				id, order_code, order_kind, customer_id, country_id,
				guest_name, guest_phone, guest_email, guest_token,
				source_tier, partner_source_id, source_url, source_domain,
				product_snapshot, image_urls, description, quantity,
				source_cost_minor, commission_minor, inbound_shipping_minor, last_mile_fee_minor,
				delivery_charge_minor, advance_pct, requires_admin_quote,
				origin_country, delivery_method, eta_label,
				total_price_minor, advance_required_minor, advance_paid_minor,
				currency, status, payment_method, delivery_address, delivery_notes, customer_phone,
				created_at, updated_at
			) VALUES (
				?, ?, 'customer_concierge', ?, ?,
				NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''),
				?, ?, ?, ?,
				?::jsonb, ?::jsonb, NULLIF(?, ''), ?,
				?, ?, ?, ?,
				?, ?, ?,
				NULLIF(?, ''), ?, NULLIF(?, ''),
				?, ?, ?,
				?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''),
				now(), now()
			)
		`,
			orderID, orderCode, customerIDPtr, countryID,
			guestName, guestPhone, guestEmail, guestToken,
			sourceTier, cand.PartnerSourceID, cand.SourceURL, cand.SourceDomain,
			string(snapshotJSON), string(orderImgsJSON), sanitizedDesc, qty,
			pricing.SourceCostMinor, pricing.CommissionMinor, pricing.InboundShippingMinor, pricing.LastMileFeeMinor,
			pricing.DeliveryChargeMinor, pricing.AdvancePct, pricing.RequiresAdminQuote,
			originCountry, deliveryMethod, etaLabel,
			pricing.TotalPriceMinor, pricing.AdvanceRequiredMinor, advancePaid,
			pricing.TargetCurrency, status, payMethod, address, strings.TrimSpace(req.DeliveryNotes), effectivePhone,
		).Error
	})
	if txErr != nil {
		if strings.HasPrefix(txErr.Error(), "insufficient_wallet:") {
			response.Error(w, http.StatusPaymentRequired, strings.TrimPrefix(txErr.Error(), "insufficient_wallet:"))
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to create Concierge Sourcing order")
		return
	}
	h.persistOrderFxXRay(r.Context(), orderID, &cand, pricing, "", "")

	now := time.Now().UTC()
	response.Success(w, http.StatusCreated, "Verified Sourcing order placed", CustomerConciergeOrderDTO{
		ID:                     orderID,
		OrderCode:              orderCode,
		GuestToken:             guestToken,
		Title:                  cand.Title,
		Brand:                  cand.Brand,
		ImageURL:               cand.ImageURL,
		Quantity:               qty,
		OriginCountry:          originCountry,
		DeliveryMethod:         deliveryMethod,
		ETALabel:               etaLabel,
		DeliveryChargeMinor:    pricing.DeliveryChargeMinor,
		AdvancePct:             pricing.AdvancePct,
		RequiresAdminQuote:     pricing.RequiresAdminQuote,
		TotalPriceMinor:        pricing.TotalPriceMinor,
		AdvanceRequiredMinor:   pricing.AdvanceRequiredMinor,
		AdvancePaidMinor:       advancePaid,
		BalanceOnDeliveryMinor: pricing.TotalPriceMinor - advancePaid,
		Currency:               pricing.TargetCurrency,
		PaymentMethod:          payMethod,
		DeliveryAddress:        address,
		Status:                 status,
		CreatedAt:              now,
		UpdatedAt:              now,
	})
}

// ListMyConciergeOrders returns the authenticated customer's concierge orders without leaking raw supplier URLs/domains.
func (h *Handler) ListMyConciergeOrders(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil || h.engine.db == nil {
		response.Error(w, http.StatusServiceUnavailable, "Sourcing engine unavailable")
		return
	}
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var rows []struct {
		ID                   uuid.UUID  `gorm:"column:id"`
		OrderCode            string     `gorm:"column:order_code"`
		ProductSnapshotRaw   []byte     `gorm:"column:product_snapshot"`
		Quantity             int        `gorm:"column:quantity"`
		TotalPriceMinor      int64      `gorm:"column:total_price_minor"`
		AdvanceRequiredMinor int64      `gorm:"column:advance_required_minor"`
		AdvancePaidMinor     int64      `gorm:"column:advance_paid_minor"`
		Currency             string     `gorm:"column:currency"`
		PaymentMethod        string     `gorm:"column:payment_method"`
		DeliveryAddress      string     `gorm:"column:delivery_address"`
		Status               string     `gorm:"column:status"`
		RiderName            string     `gorm:"column:rider_name"`
		RiderPhone           string     `gorm:"column:rider_phone"`
		CreatedAt            time.Time  `gorm:"column:created_at"`
		UpdatedAt            time.Time  `gorm:"column:updated_at"`
		DeliveredAt          *time.Time `gorm:"column:delivered_at"`
	}
	if err := h.engine.db.WithContext(r.Context()).Raw(`
		SELECT
			o.id,
			COALESCE(o.order_code, 'SRC-' || UPPER(LEFT(o.id::text, 8))) AS order_code,
			o.product_snapshot,
			COALESCE(o.quantity, 1) AS quantity,
			o.total_price_minor,
			o.advance_required_minor,
			o.advance_paid_minor,
			o.currency,
			COALESCE(o.payment_method, 'wallet') AS payment_method,
			COALESCE(o.delivery_address, '') AS delivery_address,
			o.status,
			COALESCE(du.full_name, '') AS rider_name,
			COALESCE(du.phone, '') AS rider_phone,
			o.created_at,
			o.updated_at,
			o.delivered_at
		FROM external_sourcing_orders o
		LEFT JOIN drivers d ON d.id = o.driver_id
		LEFT JOIN users du ON du.id = d.user_id
		WHERE o.customer_id = ?
		ORDER BY o.created_at DESC
		LIMIT 50
	`, userID).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load concierge orders")
		return
	}

	items := make([]CustomerConciergeOrderDTO, 0, len(rows))
	for _, rw := range rows {
		var snap struct {
			Title    string `json:"title"`
			Brand    string `json:"brand"`
			ImageURL string `json:"image_url"`
		}
		_ = json.Unmarshal(rw.ProductSnapshotRaw, &snap)
		bal := rw.TotalPriceMinor - rw.AdvancePaidMinor
		if bal < 0 {
			bal = 0
		}
		items = append(items, CustomerConciergeOrderDTO{
			ID:                     rw.ID,
			OrderCode:              rw.OrderCode,
			Title:                  snap.Title,
			Brand:                  snap.Brand,
			ImageURL:               snap.ImageURL,
			Quantity:               rw.Quantity,
			TotalPriceMinor:        rw.TotalPriceMinor,
			AdvanceRequiredMinor:   rw.AdvanceRequiredMinor,
			AdvancePaidMinor:       rw.AdvancePaidMinor,
			BalanceOnDeliveryMinor: bal,
			Currency:               rw.Currency,
			PaymentMethod:          rw.PaymentMethod,
			DeliveryAddress:        rw.DeliveryAddress,
			Status:                 rw.Status,
			RiderName:              rw.RiderName,
			RiderPhone:             rw.RiderPhone,
			CreatedAt:              rw.CreatedAt,
			UpdatedAt:              rw.UpdatedAt,
			DeliveredAt:            rw.DeliveredAt,
		})
	}
	response.Success(w, http.StatusOK, "Concierge orders loaded", map[string]any{"items": items})
}

// TrackConciergeOrder allows guests (via order_code + guest_token) or the owning customer to track a sourcing order.
func (h *Handler) TrackConciergeOrder(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil || h.engine.db == nil {
		response.Error(w, http.StatusServiceUnavailable, "Sourcing engine unavailable")
		return
	}
	orderCode := strings.TrimSpace(r.URL.Query().Get("order_code"))
	guestToken := strings.TrimSpace(r.URL.Query().Get("token"))
	userID := middleware.GetUserID(r)
	if orderCode == "" {
		response.Error(w, http.StatusBadRequest, "order_code is required")
		return
	}
	if guestToken == "" && userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Tracking token is required")
		return
	}

	var rw struct {
		ID                   uuid.UUID  `gorm:"column:id"`
		OrderCode            string     `gorm:"column:order_code"`
		ProductSnapshotRaw   []byte     `gorm:"column:product_snapshot"`
		Quantity             int        `gorm:"column:quantity"`
		TotalPriceMinor      int64      `gorm:"column:total_price_minor"`
		AdvanceRequiredMinor int64      `gorm:"column:advance_required_minor"`
		AdvancePaidMinor     int64      `gorm:"column:advance_paid_minor"`
		Currency             string     `gorm:"column:currency"`
		PaymentMethod        string     `gorm:"column:payment_method"`
		DeliveryAddress      string     `gorm:"column:delivery_address"`
		Status               string     `gorm:"column:status"`
		RiderName            string     `gorm:"column:rider_name"`
		RiderPhone           string     `gorm:"column:rider_phone"`
		CreatedAt            time.Time  `gorm:"column:created_at"`
		UpdatedAt            time.Time  `gorm:"column:updated_at"`
		DeliveredAt          *time.Time `gorm:"column:delivered_at"`
	}

	q := h.engine.db.WithContext(r.Context()).Raw(`
		SELECT
			o.id,
			COALESCE(o.order_code, 'SRC-' || UPPER(LEFT(o.id::text, 8))) AS order_code,
			o.product_snapshot,
			COALESCE(o.quantity, 1) AS quantity,
			o.total_price_minor,
			o.advance_required_minor,
			o.advance_paid_minor,
			o.currency,
			COALESCE(o.payment_method, 'cod_advance_pending') AS payment_method,
			COALESCE(o.delivery_address, '') AS delivery_address,
			o.status,
			COALESCE(du.full_name, '') AS rider_name,
			COALESCE(du.phone, '') AS rider_phone,
			o.created_at,
			o.updated_at,
			o.delivered_at
		FROM external_sourcing_orders o
		LEFT JOIN drivers d ON d.id = o.driver_id
		LEFT JOIN users du ON du.id = d.user_id
		WHERE UPPER(o.order_code) = UPPER(?)
		  AND ((? <> '' AND o.guest_token = ?) OR (? <> '00000000-0000-0000-0000-000000000000' AND o.customer_id = ?))
		LIMIT 1
	`, orderCode, guestToken, guestToken, userID.String(), userID)

	if err := q.Scan(&rw).Error; err != nil || rw.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Sourcing order not found")
		return
	}

	var snap struct {
		Title    string `json:"title"`
		Brand    string `json:"brand"`
		ImageURL string `json:"image_url"`
	}
	_ = json.Unmarshal(rw.ProductSnapshotRaw, &snap)
	bal := rw.TotalPriceMinor - rw.AdvancePaidMinor
	if bal < 0 {
		bal = 0
	}
	response.Success(w, http.StatusOK, "Sourcing order loaded", CustomerConciergeOrderDTO{
		ID:                     rw.ID,
		OrderCode:              rw.OrderCode,
		Title:                  snap.Title,
		Brand:                  snap.Brand,
		ImageURL:               snap.ImageURL,
		Quantity:               rw.Quantity,
		TotalPriceMinor:        rw.TotalPriceMinor,
		AdvanceRequiredMinor:   rw.AdvanceRequiredMinor,
		AdvancePaidMinor:       rw.AdvancePaidMinor,
		BalanceOnDeliveryMinor: bal,
		Currency:               rw.Currency,
		PaymentMethod:          rw.PaymentMethod,
		DeliveryAddress:        rw.DeliveryAddress,
		Status:                 rw.Status,
		RiderName:              rw.RiderName,
		RiderPhone:             rw.RiderPhone,
		CreatedAt:              rw.CreatedAt,
		UpdatedAt:              rw.UpdatedAt,
		DeliveredAt:            rw.DeliveredAt,
	})
}
