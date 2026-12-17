package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/sourcing"
	"github.com/kazi/delivery-platform/internal/settingscrypt"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

type sourcingCommissionTier struct {
	MinAmountMinor int64   `json:"min_amount_minor"`
	MaxAmountMinor *int64  `json:"max_amount_minor,omitempty"`
	RatePct        float64 `json:"rate_pct"`
	FlatMinor      int64   `json:"flat_minor"`
}

type sourcingSettingsDTO struct {
	ID                         uuid.UUID                `json:"id"`
	ScopeType                  string                   `json:"scope_type"`
	ScopeID                    *uuid.UUID               `json:"scope_id,omitempty"`
	ScopeLabel                 string                   `json:"scope_label"`
	SettingsCurrency           string                   `json:"settings_currency"`
	CustomerSourcingEnabled    bool                     `json:"customer_sourcing_enabled"`
	MerchantImportEnabled      bool                     `json:"merchant_import_enabled"`
	Tier2PartnerAPIsEnabled    bool                     `json:"tier2_partner_apis_enabled"`
	Tier3WebSearchEnabled      bool                     `json:"tier3_web_search_enabled"`
	AllowedDomains             []string                 `json:"allowed_domains"`
	BlockedDomains             []string                 `json:"blocked_domains"`
	CommissionType             string                   `json:"commission_type"`
	CommissionFixed            int64                    `json:"commission_fixed"`
	CommissionPct              float64                  `json:"commission_pct"`
	CommissionTiers            []sourcingCommissionTier `json:"commission_tiers"`
	InboundShippingBuffer      int64                    `json:"inbound_shipping_buffer"`
	LastMileDeliveryFee        int64                    `json:"last_mile_delivery_fee"`
	CustomerAdvancePct         float64                  `json:"customer_advance_pct"`
	MerchantMaxMarkupPct       float64                  `json:"merchant_max_markup_pct"`
	MerchantImportApprovalMode string                   `json:"merchant_import_approval_mode"`
	AutoApproveLimitMinor      *int64                   `json:"auto_approve_limit_minor"`
	GapSharingEnabled          bool                     `json:"gap_sharing_enabled"`
	GapShareMode               string                   `json:"gap_share_mode"`
	GapBuyerSharePct           float64                  `json:"gap_buyer_share_pct"`
	GapBuyerFixedMinor         int64                    `json:"gap_buyer_fixed_minor"`
	GapMinMarginPct            float64                  `json:"gap_min_margin_pct"`
	AdvanceTiersEnabled        bool                     `json:"advance_tiers_enabled"`
	AdvanceTiers               []sourcing.AdvanceTier   `json:"advance_tiers"`
	DeliverableOriginCountries []string                 `json:"deliverable_origin_countries"`
	BlockedOriginCountries     []string                 `json:"blocked_origin_countries"`
	DefaultDeliveryMethod      string                   `json:"default_delivery_method"`
	DefaultETADaysMin          int                      `json:"default_eta_days_min"`
	DefaultETADaysMax          int                      `json:"default_eta_days_max"`
	UpdatedAt                  time.Time                `json:"updated_at"`
}

type sourcingSettingsUpsertReq struct {
	ScopeType                  string                   `json:"scope_type"`
	ScopeID                    *string                  `json:"scope_id"`
	CustomerSourcingEnabled    bool                     `json:"customer_sourcing_enabled"`
	MerchantImportEnabled      bool                     `json:"merchant_import_enabled"`
	Tier2PartnerAPIsEnabled    bool                     `json:"tier2_partner_apis_enabled"`
	Tier3WebSearchEnabled      bool                     `json:"tier3_web_search_enabled"`
	AllowedDomains             []string                 `json:"allowed_domains"`
	BlockedDomains             []string                 `json:"blocked_domains"`
	CommissionType             string                   `json:"commission_type"`
	CommissionFixed            int64                    `json:"commission_fixed"`
	CommissionPct              float64                  `json:"commission_pct"`
	CommissionTiers            []sourcingCommissionTier `json:"commission_tiers"`
	InboundShippingBuffer      int64                    `json:"inbound_shipping_buffer"`
	LastMileDeliveryFee        int64                    `json:"last_mile_delivery_fee"`
	CustomerAdvancePct         float64                  `json:"customer_advance_pct"`
	MerchantMaxMarkupPct       float64                  `json:"merchant_max_markup_pct"`
	MerchantImportApprovalMode string                   `json:"merchant_import_approval_mode"`
	AutoApproveLimitMinor      *int64                   `json:"auto_approve_limit_minor"`
	GapSharingEnabled          bool                     `json:"gap_sharing_enabled"`
	GapShareMode               string                   `json:"gap_share_mode"`
	GapBuyerSharePct           float64                  `json:"gap_buyer_share_pct"`
	GapBuyerFixedMinor         int64                    `json:"gap_buyer_fixed_minor"`
	GapMinMarginPct            float64                  `json:"gap_min_margin_pct"`
	AdvanceTiersEnabled        bool                     `json:"advance_tiers_enabled"`
	AdvanceTiers               []sourcing.AdvanceTier   `json:"advance_tiers"`
	DeliverableOriginCountries []string                 `json:"deliverable_origin_countries"`
	BlockedOriginCountries     []string                 `json:"blocked_origin_countries"`
	DefaultDeliveryMethod      string                   `json:"default_delivery_method"`
	DefaultETADaysMin          int                      `json:"default_eta_days_min"`
	DefaultETADaysMax          int                      `json:"default_eta_days_max"`
}

type partnerAPISourceDTO struct {
	ID              uuid.UUID  `json:"id"`
	Name            string     `json:"name"`
	Slug            string     `json:"slug"`
	AdapterType     string     `json:"adapter_type"`
	BaseURL         string     `json:"base_url"`
	HasCredentials  bool       `json:"has_credentials"`
	CredentialsHint string     `json:"credentials_hint"`
	CountryCodes    []string   `json:"country_codes"`
	IsEnabled       bool       `json:"is_enabled"`
	SyncStatus      string     `json:"sync_status"`
	LastSyncedAt    *time.Time `json:"last_synced_at,omitempty"`
	LastError       *string    `json:"last_error,omitempty"`
	Priority        int        `json:"priority"`
	RateLimitRPM    int        `json:"rate_limit_rpm"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type partnerAPISourceReq struct {
	Name         string   `json:"name"`
	AdapterType  string   `json:"adapter_type"`
	BaseURL      string   `json:"base_url"`
	Credentials  string   `json:"credentials"`
	CountryCodes []string `json:"country_codes"`
	IsEnabled    *bool    `json:"is_enabled"`
	Priority     *int     `json:"priority"`
	RateLimitRPM *int     `json:"rate_limit_rpm"`
}

type sourcingServiceProbe struct {
	Status     string `json:"status"`
	URL        string `json:"url"`
	LatencyMS  int64  `json:"latency_ms"`
	HTTPStatus int    `json:"http_status,omitempty"`
	Error      string `json:"error,omitempty"`
}

func probeInternalService(ctx context.Context, targetURL, bearerToken string) sourcingServiceProbe {
	start := time.Now()
	client := &http.Client{Timeout: 3 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return sourcingServiceProbe{Status: "unhealthy", URL: targetURL, LatencyMS: time.Since(start).Milliseconds(), Error: err.Error()}
	}
	if strings.TrimSpace(bearerToken) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(bearerToken))
	}
	resp, err := client.Do(req)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return sourcingServiceProbe{Status: "unreachable", URL: targetURL, LatencyMS: latency, Error: err.Error()}
	}
	defer resp.Body.Close()
	status := "healthy"
	if resp.StatusCode >= 400 {
		status = "unhealthy"
	}
	return sourcingServiceProbe{
		Status:     status,
		URL:        targetURL,
		LatencyMS:  latency,
		HTTPStatus: resp.StatusCode,
	}
}

// GetSourcingHealth actively pings private-network SearXNG and Crawl4AI containers.
func (h *AdminHandler) GetSourcingHealth(w http.ResponseWriter, r *http.Request) {
	searxBase := strings.TrimRight(strings.TrimSpace(os.Getenv("SEARXNG_URL")), "/")
	if searxBase == "" {
		searxBase = "http://searxng:8080"
	}
	crawlBase := strings.TrimRight(strings.TrimSpace(os.Getenv("CRAWL4AI_URL")), "/")
	if crawlBase == "" {
		crawlBase = "http://crawl4ai:11235"
	}
	crawlToken := strings.TrimSpace(os.Getenv("CRAWL4AI_API_TOKEN"))

	var searxProbe, crawlProbe sourcingServiceProbe
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		searxProbe = probeInternalService(r.Context(), searxBase+"/healthz", "")
	}()
	go func() {
		defer wg.Done()
		crawlProbe = probeInternalService(r.Context(), crawlBase+"/health", crawlToken)
	}()
	wg.Wait()

	response.Success(w, http.StatusOK, "Sourcing engine health checked", map[string]any{
		"searxng":    searxProbe,
		"crawl4ai":   crawlProbe,
		"checked_at": time.Now().UTC(),
	})
}

type sourcingSettingsScanRow struct {
	ID                            uuid.UUID  `gorm:"column:id"`
	ScopeType                     string     `gorm:"column:scope_type"`
	ScopeID                       *uuid.UUID `gorm:"column:scope_id"`
	ScopeLabel                    string     `gorm:"column:scope_label"`
	SettingsCurrency              string     `gorm:"column:settings_currency"`
	CustomerSourcingEnabled       bool       `gorm:"column:customer_sourcing_enabled"`
	MerchantImportEnabled         bool       `gorm:"column:merchant_import_enabled"`
	Tier2PartnerAPIsEnabled       bool       `gorm:"column:tier2_partner_apis_enabled"`
	Tier3WebSearchEnabled         bool       `gorm:"column:tier3_web_search_enabled"`
	AllowedDomainsRaw             []byte     `gorm:"column:allowed_domains"`
	BlockedDomainsRaw             []byte     `gorm:"column:blocked_domains"`
	CommissionType                string     `gorm:"column:commission_type"`
	CommissionFixed               int64      `gorm:"column:commission_fixed"`
	CommissionPct                 float64    `gorm:"column:commission_pct"`
	CommissionTiersRaw            []byte     `gorm:"column:commission_tiers"`
	InboundShippingBuffer         int64      `gorm:"column:inbound_shipping_buffer"`
	LastMileDeliveryFee           int64      `gorm:"column:last_mile_delivery_fee"`
	CustomerAdvancePct            float64    `gorm:"column:customer_advance_pct"`
	MerchantMaxMarkupPct          float64    `gorm:"column:merchant_max_markup_pct"`
	MerchantImportApprovalMode    string     `gorm:"column:merchant_import_approval_mode"`
	AutoApproveLimitMinor         *int64     `gorm:"column:auto_approve_limit_minor"`
	GapSharingEnabled             bool       `gorm:"column:gap_sharing_enabled"`
	GapShareMode                  string     `gorm:"column:gap_share_mode"`
	GapBuyerSharePct              float64    `gorm:"column:gap_buyer_share_pct"`
	GapBuyerFixedMinor            int64      `gorm:"column:gap_buyer_fixed_minor"`
	GapMinMarginPct               float64    `gorm:"column:gap_min_margin_pct"`
	AdvanceTiersEnabled           bool       `gorm:"column:advance_tiers_enabled"`
	AdvanceTiersRaw               []byte     `gorm:"column:advance_tiers"`
	DeliverableOriginCountriesRaw []byte     `gorm:"column:deliverable_origin_countries"`
	BlockedOriginCountriesRaw     []byte     `gorm:"column:blocked_origin_countries"`
	DefaultDeliveryMethod         string     `gorm:"column:default_delivery_method"`
	DefaultETADaysMin             int        `gorm:"column:default_eta_days_min"`
	DefaultETADaysMax             int        `gorm:"column:default_eta_days_max"`
	UpdatedAt                     time.Time  `gorm:"column:updated_at"`
}

func (r sourcingSettingsScanRow) toDTO() sourcingSettingsDTO {
	var allowed, blocked, deliverableOrigins, blockedOrigins []string
	var tiers []sourcingCommissionTier
	var advTiers []sourcing.AdvanceTier
	_ = json.Unmarshal(r.AllowedDomainsRaw, &allowed)
	_ = json.Unmarshal(r.BlockedDomainsRaw, &blocked)
	_ = json.Unmarshal(r.CommissionTiersRaw, &tiers)
	_ = json.Unmarshal(r.AdvanceTiersRaw, &advTiers)
	_ = json.Unmarshal(r.DeliverableOriginCountriesRaw, &deliverableOrigins)
	_ = json.Unmarshal(r.BlockedOriginCountriesRaw, &blockedOrigins)
	if allowed == nil {
		allowed = []string{}
	}
	if blocked == nil {
		blocked = []string{}
	}
	if tiers == nil {
		tiers = []sourcingCommissionTier{}
	}
	if advTiers == nil {
		advTiers = []sourcing.AdvanceTier{}
	}
	if deliverableOrigins == nil {
		deliverableOrigins = []string{}
	}
	if blockedOrigins == nil {
		blockedOrigins = []string{}
	}
	label := strings.TrimSpace(r.ScopeLabel)
	if label == "" {
		if r.ScopeType == "global" {
			label = "Global Default"
		} else {
			label = strings.ToUpper(r.ScopeType)
		}
	}
	settingsCur := strings.ToUpper(strings.TrimSpace(r.SettingsCurrency))
	if settingsCur == "" {
		settingsCur = "BDT"
	}
	gapMode := strings.ToLower(strings.TrimSpace(r.GapShareMode))
	if gapMode != "fixed" {
		gapMode = "percentage"
	}
	delivMethod := strings.ToLower(strings.TrimSpace(r.DefaultDeliveryMethod))
	switch delivMethod {
	case "seller_direct", "own_fleet", "courier_api":
	default:
		delivMethod = "own_fleet"
	}
	etaMin := r.DefaultETADaysMin
	if etaMin <= 0 {
		etaMin = 2
	}
	etaMax := r.DefaultETADaysMax
	if etaMax <= 0 {
		etaMax = 5
	}
	if etaMax < etaMin {
		etaMax = etaMin
	}
	return sourcingSettingsDTO{
		ID:                         r.ID,
		ScopeType:                  r.ScopeType,
		ScopeID:                    r.ScopeID,
		ScopeLabel:                 label,
		SettingsCurrency:           settingsCur,
		CustomerSourcingEnabled:    r.CustomerSourcingEnabled,
		MerchantImportEnabled:      r.MerchantImportEnabled,
		Tier2PartnerAPIsEnabled:    r.Tier2PartnerAPIsEnabled,
		Tier3WebSearchEnabled:      r.Tier3WebSearchEnabled,
		AllowedDomains:             allowed,
		BlockedDomains:             blocked,
		CommissionType:             r.CommissionType,
		CommissionFixed:            r.CommissionFixed,
		CommissionPct:              r.CommissionPct,
		CommissionTiers:            tiers,
		InboundShippingBuffer:      r.InboundShippingBuffer,
		LastMileDeliveryFee:        r.LastMileDeliveryFee,
		CustomerAdvancePct:         r.CustomerAdvancePct,
		MerchantMaxMarkupPct:       r.MerchantMaxMarkupPct,
		MerchantImportApprovalMode: r.MerchantImportApprovalMode,
		AutoApproveLimitMinor:      r.AutoApproveLimitMinor,
		GapSharingEnabled:          r.GapSharingEnabled,
		GapShareMode:               gapMode,
		GapBuyerSharePct:           r.GapBuyerSharePct,
		GapBuyerFixedMinor:         r.GapBuyerFixedMinor,
		GapMinMarginPct:            r.GapMinMarginPct,
		AdvanceTiersEnabled:        r.AdvanceTiersEnabled,
		AdvanceTiers:               advTiers,
		DeliverableOriginCountries: deliverableOrigins,
		BlockedOriginCountries:     blockedOrigins,
		DefaultDeliveryMethod:      delivMethod,
		DefaultETADaysMin:          etaMin,
		DefaultETADaysMax:          etaMax,
		UpdatedAt:                  r.UpdatedAt,
	}
}

const sourcingSettingsSelectSQL = `
	SELECT
		s.id,
		s.scope_type,
		s.scope_id,
		CASE
			WHEN s.scope_type = 'global' THEN 'Global Default'
			WHEN s.scope_type = 'country' THEN COALESCE(c.name || ' (' || c.code || ')', 'Country Override')
			WHEN s.scope_type = 'zone' THEN COALESCE(z.name, 'Zone Override')
			WHEN s.scope_type = 'merchant' THEN COALESCE(m.business_name, 'Merchant Override')
			ELSE s.scope_type
		END AS scope_label,
		COALESCE(
			NULLIF(UPPER(c.currency_code), ''), NULLIF(UPPER(c.currency), ''),
			NULLIF(UPPER(cz.currency_code), ''), NULLIF(UPPER(cz.currency), ''),
			NULLIF(UPPER(cm.currency_code), ''), NULLIF(UPPER(cm.currency), ''),
			'BDT'
		) AS settings_currency,
		s.customer_sourcing_enabled,
		s.merchant_import_enabled,
		s.tier2_partner_apis_enabled,
		s.tier3_web_search_enabled,
		s.allowed_domains,
		s.blocked_domains,
		s.commission_type,
		s.commission_fixed,
		s.commission_pct,
		s.commission_tiers,
		s.inbound_shipping_buffer,
		s.last_mile_delivery_fee,
		s.customer_advance_pct,
		s.merchant_max_markup_pct,
		s.merchant_import_approval_mode,
		s.auto_approve_limit_minor,
		s.gap_sharing_enabled,
		s.gap_share_mode,
		s.gap_buyer_share_pct,
		s.gap_buyer_fixed_minor,
		s.gap_min_margin_pct,
		s.advance_tiers_enabled,
		s.advance_tiers,
		s.deliverable_origin_countries,
		s.blocked_origin_countries,
		s.default_delivery_method,
		s.default_eta_days_min,
		s.default_eta_days_max,
		s.updated_at
	FROM sourcing_settings s
	LEFT JOIN countries c ON s.scope_type = 'country' AND s.scope_id = c.id
	LEFT JOIN zones z ON s.scope_type = 'zone' AND s.scope_id = z.id
	LEFT JOIN countries cz ON cz.id = z.country_id
	LEFT JOIN merchants m ON s.scope_type = 'merchant' AND s.scope_id = m.id
	LEFT JOIN countries cm ON cm.id = m.country_id
`

func sanitizeDomains(list []string) []string {
	seen := make(map[string]struct{}, len(list))
	out := make([]string, 0, len(list))
	for _, raw := range list {
		d := strings.ToLower(strings.TrimSpace(raw))
		d = strings.TrimPrefix(d, "https://")
		d = strings.TrimPrefix(d, "http://")
		d = strings.TrimPrefix(d, "www.")
		if idx := strings.IndexAny(d, "/?#"); idx >= 0 {
			d = d[:idx]
		}
		d = strings.Trim(d, ". ")
		if d == "" || !strings.Contains(d, ".") {
			continue
		}
		if _, ok := seen[d]; !ok {
			seen[d] = struct{}{}
			out = append(out, d)
		}
	}
	return out
}

// GetSourcingSettings lists all global and scoped sourcing settings rows.
func (h *AdminHandler) GetSourcingSettings(w http.ResponseWriter, r *http.Request) {
	var rows []sourcingSettingsScanRow
	if err := h.db().WithContext(r.Context()).Raw(sourcingSettingsSelectSQL + `
		ORDER BY
			CASE s.scope_type
				WHEN 'global' THEN 0
				WHEN 'country' THEN 1
				WHEN 'zone' THEN 2
				ELSE 3
			END,
			s.updated_at DESC
	`).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load sourcing settings")
		return
	}

	items := make([]sourcingSettingsDTO, 0, len(rows))
	for _, rw := range rows {
		items = append(items, rw.toDTO())
	}
	response.Success(w, http.StatusOK, "Sourcing settings loaded", map[string]any{
		"items": items,
	})
}

// UpsertSourcingSettings creates or updates global or scoped sourcing settings.
func (h *AdminHandler) UpsertSourcingSettings(w http.ResponseWriter, r *http.Request) {
	var req sourcingSettingsUpsertReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	scopeType := strings.ToLower(strings.TrimSpace(req.ScopeType))
	if scopeType == "" {
		scopeType = "global"
	}
	switch scopeType {
	case "global", "country", "zone", "merchant":
	default:
		response.Error(w, http.StatusBadRequest, "scope_type must be global, country, zone, or merchant")
		return
	}

	var scopeUUID *uuid.UUID
	if scopeType != "global" {
		if req.ScopeID == nil || strings.TrimSpace(*req.ScopeID) == "" {
			response.Error(w, http.StatusBadRequest, "scope_id is required for non-global overrides")
			return
		}
		parsed, err := uuid.Parse(strings.TrimSpace(*req.ScopeID))
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid scope_id UUID")
			return
		}
		scopeUUID = &parsed
	}

	commType := strings.ToLower(strings.TrimSpace(req.CommissionType))
	if commType == "" {
		commType = "percentage"
	}
	switch commType {
	case "fixed", "percentage", "tiered":
	default:
		response.Error(w, http.StatusBadRequest, "commission_type must be fixed, percentage, or tiered")
		return
	}

	approvalMode := strings.ToLower(strings.TrimSpace(req.MerchantImportApprovalMode))
	if approvalMode == "" {
		approvalMode = "admin_review"
	}
	if approvalMode != "auto_approve" && approvalMode != "admin_review" {
		response.Error(w, http.StatusBadRequest, "merchant_import_approval_mode must be auto_approve or admin_review")
		return
	}

	if req.CommissionFixed < 0 || req.InboundShippingBuffer < 0 || req.LastMileDeliveryFee < 0 {
		response.Error(w, http.StatusBadRequest, "Fee and fixed commission amounts cannot be negative")
		return
	}
	if req.CommissionPct < 0 || req.CommissionPct > 100 || req.CustomerAdvancePct < 0 || req.CustomerAdvancePct > 100 {
		response.Error(w, http.StatusBadRequest, "Commission % and customer advance % must be between 0 and 100")
		return
	}
	if req.MerchantMaxMarkupPct < 0 || req.MerchantMaxMarkupPct > 500 {
		response.Error(w, http.StatusBadRequest, "Merchant max markup % must be between 0 and 500")
		return
	}
	if req.AutoApproveLimitMinor != nil && *req.AutoApproveLimitMinor < 0 {
		response.Error(w, http.StatusBadRequest, "auto_approve_limit_minor cannot be negative")
		return
	}
	gapMode := strings.ToLower(strings.TrimSpace(req.GapShareMode))
	if gapMode == "" {
		gapMode = "percentage"
	}
	if gapMode != "percentage" && gapMode != "fixed" {
		response.Error(w, http.StatusBadRequest, "gap_share_mode must be percentage or fixed")
		return
	}
	if req.GapBuyerSharePct < 0 || req.GapBuyerSharePct > 100 || req.GapMinMarginPct < 0 || req.GapMinMarginPct > 100 {
		response.Error(w, http.StatusBadRequest, "Gap buyer share % and min margin % must be between 0 and 100")
		return
	}
	if req.GapBuyerFixedMinor < 0 {
		response.Error(w, http.StatusBadRequest, "gap_buyer_fixed_minor cannot be negative")
		return
	}
	delivMethod := strings.ToLower(strings.TrimSpace(req.DefaultDeliveryMethod))
	if delivMethod == "" {
		delivMethod = "own_fleet"
	}
	switch delivMethod {
	case "seller_direct", "own_fleet", "courier_api":
	default:
		response.Error(w, http.StatusBadRequest, "default_delivery_method must be seller_direct, own_fleet, or courier_api")
		return
	}
	etaMin := req.DefaultETADaysMin
	if etaMin <= 0 {
		etaMin = 2
	}
	etaMax := req.DefaultETADaysMax
	if etaMax <= 0 {
		etaMax = 5
	}
	if etaMax < etaMin {
		etaMax = etaMin
	}

	allowedJSON, _ := json.Marshal(sanitizeDomains(req.AllowedDomains))
	blockedJSON, _ := json.Marshal(sanitizeDomains(req.BlockedDomains))
	tiers := req.CommissionTiers
	if tiers == nil {
		tiers = []sourcingCommissionTier{}
	}
	tiersJSON, _ := json.Marshal(tiers)
	advTiers := req.AdvanceTiers
	if advTiers == nil {
		advTiers = []sourcing.AdvanceTier{}
	}
	advTiersJSON, _ := json.Marshal(advTiers)
	delivOriginsJSON, _ := json.Marshal(sanitizeCountryCodes(req.DeliverableOriginCountries))
	blockedOriginsJSON, _ := json.Marshal(sanitizeCountryCodes(req.BlockedOriginCountries))

	actorID := middleware.GetUserID(r)
	var updatedBy *uuid.UUID
	if actorID != uuid.Nil {
		updatedBy = &actorID
	}

	var savedIDStr string
	err := h.db().WithContext(r.Context()).Raw(`
		INSERT INTO sourcing_settings (
			scope_type, scope_id,
			customer_sourcing_enabled, merchant_import_enabled,
			tier2_partner_apis_enabled, tier3_web_search_enabled,
			allowed_domains, blocked_domains,
			commission_type, commission_fixed, commission_pct, commission_tiers,
			inbound_shipping_buffer, last_mile_delivery_fee, customer_advance_pct,
			merchant_max_markup_pct, merchant_import_approval_mode,
			auto_approve_limit_minor,
			gap_sharing_enabled, gap_share_mode, gap_buyer_share_pct,
			gap_buyer_fixed_minor, gap_min_margin_pct,
			advance_tiers_enabled, advance_tiers,
			deliverable_origin_countries, blocked_origin_countries,
			default_delivery_method, default_eta_days_min, default_eta_days_max,
			updated_by, created_at, updated_at
		) VALUES (
			?, ?,
			?, ?,
			?, ?,
			?::jsonb, ?::jsonb,
			?, ?, ?, ?::jsonb,
			?, ?, ?,
			?, ?,
			?,
			?, ?, ?,
			?, ?,
			?, ?::jsonb,
			?::jsonb, ?::jsonb,
			?, ?, ?,
			?, now(), now()
		)
		ON CONFLICT (scope_type, COALESCE(scope_id, '00000000-0000-0000-0000-000000000000'::uuid))
		DO UPDATE SET
			customer_sourcing_enabled = EXCLUDED.customer_sourcing_enabled,
			merchant_import_enabled = EXCLUDED.merchant_import_enabled,
			tier2_partner_apis_enabled = EXCLUDED.tier2_partner_apis_enabled,
			tier3_web_search_enabled = EXCLUDED.tier3_web_search_enabled,
			allowed_domains = EXCLUDED.allowed_domains,
			blocked_domains = EXCLUDED.blocked_domains,
			commission_type = EXCLUDED.commission_type,
			commission_fixed = EXCLUDED.commission_fixed,
			commission_pct = EXCLUDED.commission_pct,
			commission_tiers = EXCLUDED.commission_tiers,
			inbound_shipping_buffer = EXCLUDED.inbound_shipping_buffer,
			last_mile_delivery_fee = EXCLUDED.last_mile_delivery_fee,
			customer_advance_pct = EXCLUDED.customer_advance_pct,
			merchant_max_markup_pct = EXCLUDED.merchant_max_markup_pct,
			merchant_import_approval_mode = EXCLUDED.merchant_import_approval_mode,
			auto_approve_limit_minor = EXCLUDED.auto_approve_limit_minor,
			gap_sharing_enabled = EXCLUDED.gap_sharing_enabled,
			gap_share_mode = EXCLUDED.gap_share_mode,
			gap_buyer_share_pct = EXCLUDED.gap_buyer_share_pct,
			gap_buyer_fixed_minor = EXCLUDED.gap_buyer_fixed_minor,
			gap_min_margin_pct = EXCLUDED.gap_min_margin_pct,
			advance_tiers_enabled = EXCLUDED.advance_tiers_enabled,
			advance_tiers = EXCLUDED.advance_tiers,
			deliverable_origin_countries = EXCLUDED.deliverable_origin_countries,
			blocked_origin_countries = EXCLUDED.blocked_origin_countries,
			default_delivery_method = EXCLUDED.default_delivery_method,
			default_eta_days_min = EXCLUDED.default_eta_days_min,
			default_eta_days_max = EXCLUDED.default_eta_days_max,
			updated_by = EXCLUDED.updated_by,
			updated_at = now()
		RETURNING id
	`,
		scopeType, scopeUUID,
		req.CustomerSourcingEnabled, req.MerchantImportEnabled,
		req.Tier2PartnerAPIsEnabled, req.Tier3WebSearchEnabled,
		string(allowedJSON), string(blockedJSON),
		commType, req.CommissionFixed, req.CommissionPct, string(tiersJSON),
		req.InboundShippingBuffer, req.LastMileDeliveryFee, req.CustomerAdvancePct,
		req.MerchantMaxMarkupPct, approvalMode,
		req.AutoApproveLimitMinor,
		req.GapSharingEnabled, gapMode, req.GapBuyerSharePct,
		req.GapBuyerFixedMinor, req.GapMinMarginPct,
		req.AdvanceTiersEnabled, string(advTiersJSON),
		string(delivOriginsJSON), string(blockedOriginsJSON),
		delivMethod, etaMin, etaMax,
		updatedBy,
	).Scan(&savedIDStr).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save sourcing settings")
		return
	}
	savedID, err := uuid.Parse(strings.TrimSpace(savedIDStr))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save sourcing settings")
		return
	}

	if actorID != uuid.Nil {
		_ = writeAudit(h.db(), actorID, "admin.sourcing.settings.upsert", "sourcing_settings", &savedID, map[string]any{
			"scope_type": scopeType,
			"scope_id":   scopeUUID,
		})
	}

	var saved sourcingSettingsScanRow
	if err := h.db().WithContext(r.Context()).Raw(sourcingSettingsSelectSQL+` WHERE s.id = ? LIMIT 1`, savedID).Scan(&saved).Error; err != nil {
		response.Success(w, http.StatusOK, "Sourcing settings saved", map[string]any{"id": savedID})
		return
	}
	response.Success(w, http.StatusOK, "Sourcing settings saved", saved.toDTO())
}

// DeleteSourcingSettingsOverride deletes a non-global scope override.
func (h *AdminHandler) DeleteSourcingSettingsOverride(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid settings ID")
		return
	}
	var scopeType string
	if err := h.db().WithContext(r.Context()).Raw(`SELECT scope_type FROM sourcing_settings WHERE id = ? LIMIT 1`, id).Scan(&scopeType).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to look up override")
		return
	}
	if scopeType == "" {
		response.Error(w, http.StatusNotFound, "Sourcing override not found")
		return
	}
	if scopeType == "global" {
		response.Error(w, http.StatusBadRequest, "Global default sourcing settings cannot be deleted")
		return
	}
	if err := h.db().WithContext(r.Context()).Exec(`DELETE FROM sourcing_settings WHERE id = ?`, id).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete override")
		return
	}
	if actorID := middleware.GetUserID(r); actorID != uuid.Nil {
		_ = writeAudit(h.db(), actorID, "admin.sourcing.settings.delete", "sourcing_settings", &id, map[string]any{"scope_type": scopeType})
	}
	response.Success(w, http.StatusOK, "Scope override removed", map[string]any{"id": id})
}

type partnerSourceScanRow struct {
	ID                   uuid.UUID  `gorm:"column:id"`
	Name                 string     `gorm:"column:name"`
	Slug                 string     `gorm:"column:slug"`
	AdapterType          string     `gorm:"column:adapter_type"`
	BaseURL              string     `gorm:"column:base_url"`
	CredentialsEncrypted string     `gorm:"column:credentials_encrypted"`
	CredentialsHint      string     `gorm:"column:credentials_hint"`
	CountryCodesRaw      []byte     `gorm:"column:country_codes"`
	IsEnabled            bool       `gorm:"column:is_enabled"`
	SyncStatus           string     `gorm:"column:sync_status"`
	LastSyncedAt         *time.Time `gorm:"column:last_synced_at"`
	LastError            *string    `gorm:"column:last_error"`
	Priority             int        `gorm:"column:priority"`
	RateLimitRPM         int        `gorm:"column:rate_limit_rpm"`
	CreatedAt            time.Time  `gorm:"column:created_at"`
	UpdatedAt            time.Time  `gorm:"column:updated_at"`
}

func (r partnerSourceScanRow) toDTO() partnerAPISourceDTO {
	var codes []string
	_ = json.Unmarshal(r.CountryCodesRaw, &codes)
	if codes == nil {
		codes = []string{}
	}
	return partnerAPISourceDTO{
		ID:              r.ID,
		Name:            r.Name,
		Slug:            r.Slug,
		AdapterType:     r.AdapterType,
		BaseURL:         r.BaseURL,
		HasCredentials:  strings.TrimSpace(r.CredentialsEncrypted) != "",
		CredentialsHint: r.CredentialsHint,
		CountryCodes:    codes,
		IsEnabled:       r.IsEnabled,
		SyncStatus:      r.SyncStatus,
		LastSyncedAt:    r.LastSyncedAt,
		LastError:       r.LastError,
		Priority:        r.Priority,
		RateLimitRPM:    r.RateLimitRPM,
		CreatedAt:       r.CreatedAt,
		UpdatedAt:       r.UpdatedAt,
	}
}

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

func makePartnerSlug(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = nonSlugChars.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		s = "partner-source"
	}
	return s
}

func maskCredentialHint(plain string) string {
	clean := strings.TrimSpace(plain)
	if clean == "" {
		return ""
	}
	if len(clean) <= 4 {
		return "••••"
	}
	return "••••" + clean[len(clean)-4:]
}

func validatePartnerURL(raw string) (string, error) {
	clean := strings.TrimSpace(raw)
	u, err := url.Parse(clean)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("base_url must be a valid http:// or https:// URL")
	}
	return clean, nil
}

func sanitizeCountryCodes(codes []string) []string {
	seen := make(map[string]struct{}, len(codes))
	out := make([]string, 0, len(codes))
	for _, c := range codes {
		cc := strings.ToUpper(strings.TrimSpace(c))
		if len(cc) < 2 || len(cc) > 3 {
			continue
		}
		if _, ok := seen[cc]; !ok {
			seen[cc] = struct{}{}
			out = append(out, cc)
		}
	}
	return out
}

// ListPartnerAPISources lists all non-deleted Tier-2 Partner API sources with masked credentials.
func (h *AdminHandler) ListPartnerAPISources(w http.ResponseWriter, r *http.Request) {
	var rows []partnerSourceScanRow
	if err := h.db().WithContext(r.Context()).Raw(`
		SELECT id, name, slug, adapter_type, base_url, credentials_encrypted, credentials_hint,
		       country_codes, is_enabled, sync_status, last_synced_at, last_error,
		       priority, rate_limit_rpm, created_at, updated_at
		FROM partner_api_sources
		WHERE deleted_at IS NULL
		ORDER BY priority ASC, created_at DESC
	`).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load partner API sources")
		return
	}
	items := make([]partnerAPISourceDTO, 0, len(rows))
	for _, rw := range rows {
		items = append(items, rw.toDTO())
	}
	response.Success(w, http.StatusOK, "Partner API sources loaded", map[string]any{
		"items": items,
	})
}

// CreatePartnerAPISource creates a new Tier-2 Partner API source with encrypted credentials.
func (h *AdminHandler) CreatePartnerAPISource(w http.ResponseWriter, r *http.Request) {
	var req partnerAPISourceReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	name := strings.TrimSpace(req.Name)
	if len(name) < 2 {
		response.Error(w, http.StatusBadRequest, "Source name is required (min 2 characters)")
		return
	}
	adapterType := strings.ToLower(strings.TrimSpace(req.AdapterType))
	if adapterType == "" {
		adapterType = "rest_json"
	}
	switch adapterType {
	case "shopify", "woocommerce", "rest_json", "affiliate_feed", "serpapi_shopping", "serpapi_amazon", "custom":
	default:
		response.Error(w, http.StatusBadRequest, "Invalid adapter_type")
		return
	}
	rawBaseURL := strings.TrimSpace(req.BaseURL)
	if rawBaseURL == "" && (adapterType == "serpapi_shopping" || adapterType == "serpapi_amazon") {
		rawBaseURL = "https://serpapi.com/search.json"
	}
	baseURL, err := validatePartnerURL(rawBaseURL)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	encCreds := ""
	credHint := ""
	if strings.TrimSpace(req.Credentials) != "" {
		enc, cerr := settingscrypt.Encrypt(strings.TrimSpace(req.Credentials))
		if cerr != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to encrypt credentials")
			return
		}
		encCreds = enc
		credHint = maskCredentialHint(req.Credentials)
	}

	isEnabled := true
	if req.IsEnabled != nil {
		isEnabled = *req.IsEnabled
	}
	priority := 100
	if req.Priority != nil && *req.Priority >= 0 {
		priority = *req.Priority
	}
	rpm := 60
	if req.RateLimitRPM != nil && *req.RateLimitRPM > 0 {
		rpm = *req.RateLimitRPM
	}
	codesJSON, _ := json.Marshal(sanitizeCountryCodes(req.CountryCodes))

	slug := makePartnerSlug(name)
	var existingSlug int64
	_ = h.db().WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM partner_api_sources WHERE slug = ? AND deleted_at IS NULL`, slug).Scan(&existingSlug).Error
	if existingSlug > 0 {
		slug = fmt.Sprintf("%s-%s", slug, uuid.NewString()[:6])
	}

	actorID := middleware.GetUserID(r)
	var createdBy *uuid.UUID
	if actorID != uuid.Nil {
		createdBy = &actorID
	}

	var created partnerSourceScanRow
	if err := h.db().WithContext(r.Context()).Raw(`
		INSERT INTO partner_api_sources (
			name, slug, adapter_type, base_url, credentials_encrypted, credentials_hint,
			country_codes, is_enabled, sync_status, priority, rate_limit_rpm,
			created_by, created_at, updated_at
		) VALUES (
			?, ?, ?, ?, ?, ?,
			?::jsonb, ?, 'idle', ?, ?,
			?, now(), now()
		)
		RETURNING id, name, slug, adapter_type, base_url, credentials_encrypted, credentials_hint,
		          country_codes, is_enabled, sync_status, last_synced_at, last_error,
		          priority, rate_limit_rpm, created_at, updated_at
	`, name, slug, adapterType, baseURL, encCreds, credHint, string(codesJSON), isEnabled, priority, rpm, createdBy).Scan(&created).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create partner API source")
		return
	}

	if actorID != uuid.Nil {
		_ = writeAudit(h.db(), actorID, "admin.sourcing.partner_source.create", "partner_api_source", &created.ID, map[string]any{
			"name":         name,
			"adapter_type": adapterType,
		})
	}
	response.Success(w, http.StatusCreated, "Partner API source created", created.toDTO())
}

// UpdatePartnerAPISource updates a Tier-2 Partner API source, preserving existing encrypted credentials if blank.
func (h *AdminHandler) UpdatePartnerAPISource(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid partner source ID")
		return
	}
	var req partnerAPISourceReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	var existing partnerSourceScanRow
	if err := h.db().WithContext(r.Context()).Raw(`
		SELECT id, name, slug, adapter_type, base_url, credentials_encrypted, credentials_hint,
		       country_codes, is_enabled, sync_status, last_synced_at, last_error,
		       priority, rate_limit_rpm, created_at, updated_at
		FROM partner_api_sources
		WHERE id = ? AND deleted_at IS NULL
		LIMIT 1
	`, id).Scan(&existing).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to look up partner API source")
		return
	}
	if existing.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Partner API source not found")
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = existing.Name
	}
	adapterType := strings.ToLower(strings.TrimSpace(req.AdapterType))
	if adapterType == "" {
		adapterType = existing.AdapterType
	}
	switch adapterType {
	case "shopify", "woocommerce", "rest_json", "affiliate_feed", "serpapi_shopping", "serpapi_amazon", "custom":
	default:
		response.Error(w, http.StatusBadRequest, "Invalid adapter_type")
		return
	}
	baseURL := existing.BaseURL
	if strings.TrimSpace(req.BaseURL) != "" {
		validURL, verr := validatePartnerURL(req.BaseURL)
		if verr != nil {
			response.Error(w, http.StatusBadRequest, verr.Error())
			return
		}
		baseURL = validURL
	}

	encCreds := existing.CredentialsEncrypted
	credHint := existing.CredentialsHint
	if strings.TrimSpace(req.Credentials) != "" {
		enc, cerr := settingscrypt.Encrypt(strings.TrimSpace(req.Credentials))
		if cerr != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to encrypt credentials")
			return
		}
		encCreds = enc
		credHint = maskCredentialHint(req.Credentials)
	}

	isEnabled := existing.IsEnabled
	if req.IsEnabled != nil {
		isEnabled = *req.IsEnabled
	}
	priority := existing.Priority
	if req.Priority != nil && *req.Priority >= 0 {
		priority = *req.Priority
	}
	rpm := existing.RateLimitRPM
	if req.RateLimitRPM != nil && *req.RateLimitRPM > 0 {
		rpm = *req.RateLimitRPM
	}
	codesJSON := existing.CountryCodesRaw
	if req.CountryCodes != nil {
		codesJSON, _ = json.Marshal(sanitizeCountryCodes(req.CountryCodes))
	}

	var updated partnerSourceScanRow
	if err := h.db().WithContext(r.Context()).Raw(`
		UPDATE partner_api_sources
		SET name = ?, adapter_type = ?, base_url = ?,
		    credentials_encrypted = ?, credentials_hint = ?,
		    country_codes = ?::jsonb, is_enabled = ?,
		    priority = ?, rate_limit_rpm = ?, updated_at = now()
		WHERE id = ? AND deleted_at IS NULL
		RETURNING id, name, slug, adapter_type, base_url, credentials_encrypted, credentials_hint,
		          country_codes, is_enabled, sync_status, last_synced_at, last_error,
		          priority, rate_limit_rpm, created_at, updated_at
	`, name, adapterType, baseURL, encCreds, credHint, string(codesJSON), isEnabled, priority, rpm, id).Scan(&updated).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update partner API source")
		return
	}

	if actorID := middleware.GetUserID(r); actorID != uuid.Nil {
		_ = writeAudit(h.db(), actorID, "admin.sourcing.partner_source.update", "partner_api_source", &id, map[string]any{
			"name":       name,
			"is_enabled": isEnabled,
		})
	}
	response.Success(w, http.StatusOK, "Partner API source updated", updated.toDTO())
}

// TogglePartnerAPISource flips is_enabled for a Partner API source.
func (h *AdminHandler) TogglePartnerAPISource(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid partner source ID")
		return
	}
	var updated partnerSourceScanRow
	if err := h.db().WithContext(r.Context()).Raw(`
		UPDATE partner_api_sources
		SET is_enabled = NOT is_enabled, updated_at = now()
		WHERE id = ? AND deleted_at IS NULL
		RETURNING id, name, slug, adapter_type, base_url, credentials_encrypted, credentials_hint,
		          country_codes, is_enabled, sync_status, last_synced_at, last_error,
		          priority, rate_limit_rpm, created_at, updated_at
	`, id).Scan(&updated).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to toggle partner API source")
		return
	}
	if updated.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Partner API source not found")
		return
	}
	if actorID := middleware.GetUserID(r); actorID != uuid.Nil {
		_ = writeAudit(h.db(), actorID, "admin.sourcing.partner_source.toggle", "partner_api_source", &id, map[string]any{
			"is_enabled": updated.IsEnabled,
		})
	}
	response.Success(w, http.StatusOK, "Partner API source updated", updated.toDTO())
}

// DeletePartnerAPISource soft-deletes a Tier-2 Partner API source.
func (h *AdminHandler) DeletePartnerAPISource(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid partner source ID")
		return
	}
	res := h.db().WithContext(r.Context()).Exec(`
		UPDATE partner_api_sources
		SET deleted_at = now(), is_enabled = false, updated_at = now()
		WHERE id = ? AND deleted_at IS NULL
	`, id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete partner API source")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Partner API source not found")
		return
	}
	if actorID := middleware.GetUserID(r); actorID != uuid.Nil {
		_ = writeAudit(h.db(), actorID, "admin.sourcing.partner_source.delete", "partner_api_source", &id, nil)
	}
	response.Success(w, http.StatusOK, "Partner API source deleted", map[string]any{"id": id})
}

type serpApiStatusDTO struct {
	HasAPIKey         bool       `json:"has_api_key"`
	CredentialsHint   string     `json:"credentials_hint"`
	EnableShopping    bool       `json:"enable_shopping"`
	EnableAmazon      bool       `json:"enable_amazon"`
	CountryCodes      []string   `json:"country_codes"`
	RateLimitRPM      int        `json:"rate_limit_rpm"`
	Tier2Enabled      bool       `json:"tier2_enabled"`
	SyncStatus        string     `json:"sync_status"`
	LastSyncedAt      *time.Time `json:"last_synced_at,omitempty"`
	LastError         *string    `json:"last_error,omitempty"`
}

func (h *AdminHandler) loadSerpApiState(ctx context.Context) (serpApiStatusDTO, []partnerSourceScanRow, error) {
	var rows []partnerSourceScanRow
	if err := h.db().WithContext(ctx).Raw(`
		SELECT id, name, slug, adapter_type, base_url, credentials_encrypted, credentials_hint,
		       country_codes, is_enabled, sync_status, last_synced_at, last_error,
		       priority, rate_limit_rpm, created_at, updated_at
		FROM partner_api_sources
		WHERE deleted_at IS NULL AND adapter_type IN ('serpapi_shopping', 'serpapi_amazon')
		ORDER BY priority ASC, created_at DESC
	`).Scan(&rows).Error; err != nil {
		return serpApiStatusDTO{}, nil, err
	}

	out := serpApiStatusDTO{
		CountryCodes: []string{"GB", "BD", "US"},
		RateLimitRPM: 60,
		SyncStatus:   "idle",
	}
	for _, rw := range rows {
		if strings.TrimSpace(rw.CredentialsEncrypted) != "" {
			out.HasAPIKey = true
		}
		if out.CredentialsHint == "" && strings.TrimSpace(rw.CredentialsHint) != "" {
			out.CredentialsHint = rw.CredentialsHint
		}
		if rw.AdapterType == "serpapi_shopping" && rw.IsEnabled {
			out.EnableShopping = true
		}
		if rw.AdapterType == "serpapi_amazon" && rw.IsEnabled {
			out.EnableAmazon = true
		}
		if rw.RateLimitRPM > 0 {
			out.RateLimitRPM = rw.RateLimitRPM
		}
		if len(rw.CountryCodesRaw) > 0 {
			var codes []string
			if json.Unmarshal(rw.CountryCodesRaw, &codes) == nil && len(codes) > 0 {
				out.CountryCodes = codes
			}
		}
		if rw.SyncStatus != "" && out.SyncStatus == "idle" {
			out.SyncStatus = rw.SyncStatus
		}
		if out.LastSyncedAt == nil && rw.LastSyncedAt != nil {
			out.LastSyncedAt = rw.LastSyncedAt
		}
		if out.LastError == nil && rw.LastError != nil {
			out.LastError = rw.LastError
		}
	}

	var tier2 bool
	_ = h.db().WithContext(ctx).Raw(`
		SELECT COALESCE(tier2_partner_apis_enabled, false)
		FROM sourcing_settings
		WHERE scope_type = 'global'
		LIMIT 1
	`).Scan(&tier2).Error
	out.Tier2Enabled = tier2
	return out, rows, nil
}

// GetSerpApiStatus returns the synced SerpApi setup & Tier-2 Partner API status from partner_api_sources.
func (h *AdminHandler) GetSerpApiStatus(w http.ResponseWriter, r *http.Request) {
	status, _, err := h.loadSerpApiState(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load SerpApi status")
		return
	}
	response.Success(w, http.StatusOK, "SerpApi status loaded", status)
}

type saveSerpApiReq struct {
	APIKey         string   `json:"api_key"`
	EnableShopping bool     `json:"enable_shopping"`
	EnableAmazon   bool     `json:"enable_amazon"`
	CountryCodes   []string `json:"country_codes"`
	RateLimitRPM   *int     `json:"rate_limit_rpm"`
	EnableTier2    *bool    `json:"enable_tier2"`
}

// SaveSerpApiSettings upserts canonical serpapi_shopping & serpapi_amazon rows in partner_api_sources.
func (h *AdminHandler) SaveSerpApiSettings(w http.ResponseWriter, r *http.Request) {
	var req saveSerpApiReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	_, existingRows, err := h.loadSerpApiState(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load existing SerpApi configuration")
		return
	}

	var encCreds, credHint string
	if cleanKey := strings.TrimSpace(req.APIKey); cleanKey != "" {
		enc, cerr := settingscrypt.Encrypt(cleanKey)
		if cerr != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to encrypt SerpApi key")
			return
		}
		encCreds = enc
		credHint = maskCredentialHint(cleanKey)
	} else {
		for _, rw := range existingRows {
			if strings.TrimSpace(rw.CredentialsEncrypted) != "" {
				encCreds = rw.CredentialsEncrypted
				credHint = rw.CredentialsHint
				break
			}
		}
	}

	if encCreds == "" && (req.EnableShopping || req.EnableAmazon) {
		response.Error(w, http.StatusBadRequest, "SerpApi API key is required before enabling engines")
		return
	}

	rpm := 60
	if req.RateLimitRPM != nil && *req.RateLimitRPM > 0 {
		rpm = *req.RateLimitRPM
	}
	codes := sanitizeCountryCodes(req.CountryCodes)
	if len(codes) == 0 {
		codes = []string{"GB", "BD", "US"}
	}
	codesJSON, _ := json.Marshal(codes)

	actorID := middleware.GetUserID(r)
	var createdBy *uuid.UUID
	if actorID != uuid.Nil {
		createdBy = &actorID
	}

	type engineSpec struct {
		AdapterType string
		Name        string
		Slug        string
		Enabled     bool
		Priority    int
	}
	specs := []engineSpec{
		{AdapterType: "serpapi_shopping", Name: "SerpApi — Google Shopping", Slug: "serpapi-google-shopping", Enabled: req.EnableShopping, Priority: 10},
		{AdapterType: "serpapi_amazon", Name: "SerpApi — Amazon", Slug: "serpapi-amazon", Enabled: req.EnableAmazon, Priority: 20},
	}

	existingByAdapter := make(map[string]partnerSourceScanRow, len(existingRows))
	for _, rw := range existingRows {
		if _, ok := existingByAdapter[rw.AdapterType]; !ok {
			existingByAdapter[rw.AdapterType] = rw
		}
	}

	txErr := h.db().WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		for _, sp := range specs {
			if cur, ok := existingByAdapter[sp.AdapterType]; ok {
				if err := tx.Exec(`
					UPDATE partner_api_sources
					SET credentials_encrypted = ?, credentials_hint = ?,
					    country_codes = ?::jsonb, is_enabled = ?,
					    rate_limit_rpm = ?, base_url = 'https://serpapi.com/search.json',
					    updated_at = now()
					WHERE id = ? AND deleted_at IS NULL
				`, encCreds, credHint, string(codesJSON), sp.Enabled, rpm, cur.ID).Error; err != nil {
					return err
				}
			} else if encCreds != "" {
				if err := tx.Exec(`
					INSERT INTO partner_api_sources (
						name, slug, adapter_type, base_url, credentials_encrypted, credentials_hint,
						country_codes, is_enabled, sync_status, priority, rate_limit_rpm,
						created_by, created_at, updated_at
					) VALUES (
						?, ?, ?, 'https://serpapi.com/search.json', ?, ?,
						?::jsonb, ?, 'idle', ?, ?,
						?, now(), now()
					)
				`, sp.Name, sp.Slug, sp.AdapterType, encCreds, credHint, string(codesJSON), sp.Enabled, sp.Priority, rpm, createdBy).Error; err != nil {
					return err
				}
			}
		}
		if req.EnableTier2 != nil {
			if err := tx.Exec(`
				UPDATE sourcing_settings
				SET tier2_partner_apis_enabled = ?, updated_at = now()
				WHERE scope_type = 'global'
			`, *req.EnableTier2).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if txErr != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save SerpApi settings")
		return
	}

	if actorID != uuid.Nil {
		_ = writeAudit(h.db(), actorID, "admin.sourcing.serpapi.update", "partner_api_source", nil, map[string]any{
			"enable_shopping": req.EnableShopping,
			"enable_amazon":   req.EnableAmazon,
			"enable_tier2":    req.EnableTier2,
		})
	}

	status, _, _ := h.loadSerpApiState(r.Context())
	response.Success(w, http.StatusOK, "SerpApi settings saved", status)
}

type testSerpApiReq struct {
	APIKey string `json:"api_key"`
}

// TestSerpApiConnection checks SerpApi account & monthly quota without consuming search credits.
func (h *AdminHandler) TestSerpApiConnection(w http.ResponseWriter, r *http.Request) {
	var req testSerpApiReq
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}

	status, rows, err := h.loadSerpApiState(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load SerpApi configuration")
		return
	}

	apiKey := strings.TrimSpace(req.APIKey)
	if apiKey == "" {
		for _, rw := range rows {
			if strings.TrimSpace(rw.CredentialsEncrypted) != "" {
				apiKey = strings.TrimSpace(settingscrypt.MustDecrypt(rw.CredentialsEncrypted))
				if apiKey != "" {
					break
				}
			}
		}
	}
	if apiKey == "" {
		response.Error(w, http.StatusBadRequest, "No SerpApi API key provided or saved yet")
		return
	}

	accountURL := "https://serpapi.com/account.json?api_key=" + url.QueryEscape(apiKey)
	httpReq, err := http.NewRequestWithContext(r.Context(), http.MethodGet, accountURL, nil)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid SerpApi request")
		return
	}
	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		errMsg := "SerpApi unreachable: " + err.Error()
		_ = h.db().WithContext(r.Context()).Exec(`
			UPDATE partner_api_sources
			SET sync_status = 'error', last_error = ?, last_synced_at = now(), updated_at = now()
			WHERE deleted_at IS NULL AND adapter_type IN ('serpapi_shopping', 'serpapi_amazon')
		`, errMsg).Error
		response.Success(w, http.StatusOK, "SerpApi test completed", map[string]any{
			"connected":      false,
			"rate_limit_rpm": status.RateLimitRPM,
			"tier2_enabled":  status.Tier2Enabled,
			"last_error":     errMsg,
		})
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 128*1024))
	var parsed struct {
		AccountEmail      string `json:"account_email"`
		PlanName          string `json:"plan_name"`
		SearchesPerMonth  int    `json:"searches_per_month"`
		ThisMonthUsage    int    `json:"this_month_usage"`
		TotalSearchesLeft int    `json:"total_searches_left"`
		Error             string `json:"error"`
	}
	_ = json.Unmarshal(body, &parsed)

	if resp.StatusCode >= 400 || parsed.Error != "" {
		errMsg := parsed.Error
		if errMsg == "" {
			errMsg = fmt.Sprintf("SerpApi returned HTTP %d", resp.StatusCode)
		}
		_ = h.db().WithContext(r.Context()).Exec(`
			UPDATE partner_api_sources
			SET sync_status = 'error', last_error = ?, last_synced_at = now(), updated_at = now()
			WHERE deleted_at IS NULL AND adapter_type IN ('serpapi_shopping', 'serpapi_amazon')
		`, errMsg).Error
		response.Success(w, http.StatusOK, "SerpApi test completed", map[string]any{
			"connected":      false,
			"rate_limit_rpm": status.RateLimitRPM,
			"tier2_enabled":  status.Tier2Enabled,
			"last_error":     errMsg,
		})
		return
	}

	_ = h.db().WithContext(r.Context()).Exec(`
		UPDATE partner_api_sources
		SET sync_status = 'healthy', last_error = NULL, last_synced_at = now(), updated_at = now()
		WHERE deleted_at IS NULL AND adapter_type IN ('serpapi_shopping', 'serpapi_amazon')
	`).Error

	response.Success(w, http.StatusOK, "SerpApi connected", map[string]any{
		"connected":           true,
		"account_email":       parsed.AccountEmail,
		"plan_name":           parsed.PlanName,
		"searches_per_month":  parsed.SearchesPerMonth,
		"this_month_usage":    parsed.ThisMonthUsage,
		"total_searches_left": parsed.TotalSearchesLeft,
		"rate_limit_rpm":      status.RateLimitRPM,
		"tier2_enabled":       status.Tier2Enabled,
		"last_error":          nil,
	})
}

type adminSourcingTestSearchReq struct {
	Query         string `json:"query"`
	ScopeType     string `json:"scope_type"`
	ScopeID       string `json:"scope_id"`
	CountryCode   string `json:"country_code"`
	ForceAllTiers bool   `json:"force_all_tiers"`
	BypassCache   bool   `json:"bypass_cache"`
	MaxResults    int    `json:"max_results"`
}

// TestSourcingSearch executes a live 3-tier diagnostic search from the Admin Control Center.
func (h *AdminHandler) TestSourcingSearch(w http.ResponseWriter, r *http.Request) {
	if h.sourcingEngine == nil {
		response.Error(w, http.StatusServiceUnavailable, "Sourcing engine is not initialized")
		return
	}
	var req adminSourcingTestSearchReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if strings.TrimSpace(req.Query) == "" {
		response.Error(w, http.StatusBadRequest, "Search query is required")
		return
	}

	sReq := sourcing.SearchRequest{
		Query:         strings.TrimSpace(req.Query),
		ScopeType:     strings.ToLower(strings.TrimSpace(req.ScopeType)),
		CountryCode:   strings.ToUpper(strings.TrimSpace(req.CountryCode)),
		ForceAllTiers: req.ForceAllTiers,
		BypassCache:   req.BypassCache,
		MaxResults:    req.MaxResults,
	}
	if strings.TrimSpace(req.ScopeID) != "" {
		if parsed, err := uuid.Parse(strings.TrimSpace(req.ScopeID)); err == nil {
			sReq.ScopeID = &parsed
		}
	}

	result, err := h.sourcingEngine.Search(r.Context(), sReq)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	h.sourcingEngine.CacheSearchCandidates(r.Context(), result)
	response.Success(w, http.StatusOK, "Live sourcing test completed", result)
}

type adminBlockSourcingDomainReq struct {
	Domain    string `json:"domain"`
	ScopeType string `json:"scope_type"`
	ScopeID   string `json:"scope_id"`
}

// BlockSourcingDomain adds a domain to blocked_domains for the selected scope (1-click block from Live Tester).
func (h *AdminHandler) BlockSourcingDomain(w http.ResponseWriter, r *http.Request) {
	var req adminBlockSourcingDomainReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	dom := sourcing.NormalizeDomain(req.Domain)
	if dom == "" || !strings.Contains(dom, ".") {
		response.Error(w, http.StatusBadRequest, "Invalid domain")
		return
	}
	scopeType := strings.ToLower(strings.TrimSpace(req.ScopeType))
	if scopeType == "" {
		scopeType = "global"
	}
	var scopeUUID *uuid.UUID
	if scopeType != "global" {
		if parsed, err := uuid.Parse(strings.TrimSpace(req.ScopeID)); err == nil {
			scopeUUID = &parsed
		} else {
			scopeType = "global"
		}
	}

	// Load target row or global fallback
	var target sourcingSettingsScanRow
	if scopeType == "global" {
		_ = h.db().WithContext(r.Context()).Raw(sourcingSettingsSelectSQL + ` WHERE s.scope_type = 'global' AND s.scope_id IS NULL LIMIT 1`).Scan(&target).Error
	} else {
		_ = h.db().WithContext(r.Context()).Raw(sourcingSettingsSelectSQL+` WHERE s.scope_type = ? AND s.scope_id = ? LIMIT 1`, scopeType, *scopeUUID).Scan(&target).Error
		if target.ID == uuid.Nil {
			// Fall back to global row for 1-click block if scoped override doesn't exist yet
			scopeType = "global"
			scopeUUID = nil
			_ = h.db().WithContext(r.Context()).Raw(sourcingSettingsSelectSQL + ` WHERE s.scope_type = 'global' AND s.scope_id IS NULL LIMIT 1`).Scan(&target).Error
		}
	}
	if target.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Sourcing settings row not found")
		return
	}

	dto := target.toDTO()
	merged := sanitizeDomains(append(dto.BlockedDomains, dom))
	blockedJSON, _ := json.Marshal(merged)

	if err := h.db().WithContext(r.Context()).Exec(
		`UPDATE sourcing_settings SET blocked_domains = ?::jsonb, updated_at = now() WHERE id = ?`,
		string(blockedJSON), target.ID,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update blocked domains")
		return
	}
	if actorID := middleware.GetUserID(r); actorID != uuid.Nil {
		_ = writeAudit(h.db(), actorID, "admin.sourcing.domain.block", "sourcing_settings", &target.ID, map[string]any{
			"domain":     dom,
			"scope_type": scopeType,
		})
	}
	response.Success(w, http.StatusOK, "Domain blocked", map[string]any{
		"domain":          dom,
		"scope_type":      scopeType,
		"settings_id":     target.ID,
		"blocked_domains": merged,
	})
}

type adminSourcingImportRow struct {
	ID                  uuid.UUID  `gorm:"column:id" json:"id"`
	MerchantID          uuid.UUID  `gorm:"column:merchant_id" json:"merchant_id"`
	MerchantName        string     `gorm:"column:merchant_name" json:"merchant_name"`
	Name                string     `gorm:"column:name" json:"name"`
	Brand               string     `gorm:"column:brand" json:"brand"`
	ImageURL            string     `gorm:"column:image_url" json:"image_url"`
	PriceMinor          int64      `gorm:"column:price" json:"price_minor"`
	SourceCostMinor     int64      `gorm:"column:sourcing_source_cost_minor" json:"source_cost_minor"`
	CommissionMinor     int64      `gorm:"column:commission_minor" json:"commission_minor"`
	DeliveryChargeMinor int64      `gorm:"column:sourcing_delivery_charge_minor" json:"delivery_charge_minor"`
	OriginCountry       string     `gorm:"column:sourcing_origin_country" json:"origin_country,omitempty"`
	DeliveryMethod      string     `gorm:"column:sourcing_delivery_method" json:"delivery_method,omitempty"`
	ETALabel            string     `gorm:"column:sourcing_eta_label" json:"eta_label,omitempty"`
	MarkupPct           float64    `gorm:"column:sourcing_markup_pct" json:"markup_pct"`
	Currency            string     `gorm:"column:currency" json:"currency"`
	SourceDomain        string     `gorm:"column:sourcing_source_domain" json:"source_domain"`
	SourceURL           string     `gorm:"column:sourcing_source_url" json:"source_url"`
	ApprovalStatus      string     `gorm:"column:sourcing_approval_status" json:"approval_status"`
	RejectionReason     string     `gorm:"column:sourcing_rejection_reason" json:"rejection_reason,omitempty"`
	IsAvailable         bool       `gorm:"column:is_available" json:"is_available"`
	ReviewedAt          *time.Time `gorm:"column:sourcing_reviewed_at" json:"reviewed_at,omitempty"`
	CreatedAt           time.Time  `gorm:"column:created_at" json:"created_at"`
}

// ListMerchantSourcingImports lists merchant-imported sourced products for Admin review & control.
func (h *AdminHandler) ListMerchantSourcingImports(w http.ResponseWriter, r *http.Request) {
	statusFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	if statusFilter == "" {
		statusFilter = "pending_review"
	}

	sql := `
		SELECT
			p.id, p.merchant_id, COALESCE(m.business_name, 'Store') AS merchant_name,
			p.name, COALESCE(p.brand, '') AS brand,
			COALESCE(p.image_urls[1], '') AS image_url,
			COALESCE(p.price, 0) AS price,
			COALESCE(p.sourcing_source_cost_minor, 0) AS sourcing_source_cost_minor,
			GREATEST(0, COALESCE(p.price, 0) - COALESCE(p.sourcing_source_cost_minor, 0)) AS commission_minor,
			COALESCE(p.sourcing_delivery_charge_minor, 0) AS sourcing_delivery_charge_minor,
			COALESCE(p.sourcing_origin_country, '') AS sourcing_origin_country,
			COALESCE(p.sourcing_delivery_method, '') AS sourcing_delivery_method,
			COALESCE(p.sourcing_eta_label, '') AS sourcing_eta_label,
			COALESCE(p.sourcing_markup_pct, 0) AS sourcing_markup_pct,
			COALESCE(NULLIF(UPPER(p.currency), ''), 'BDT') AS currency,
			COALESCE(p.sourcing_source_domain, '') AS sourcing_source_domain,
			COALESCE(p.sourcing_source_url, '') AS sourcing_source_url,
			p.sourcing_approval_status,
			COALESCE(p.sourcing_rejection_reason, '') AS sourcing_rejection_reason,
			COALESCE(p.is_available, false) AS is_available,
			p.sourcing_reviewed_at,
			p.created_at
		FROM products p
		LEFT JOIN merchants m ON m.id = p.merchant_id
		WHERE p.deleted_at IS NULL
		  AND p.sourcing_approval_status IS NOT NULL
	`
	args := []any{}
	if statusFilter != "all" {
		sql += ` AND p.sourcing_approval_status = ? `
		args = append(args, statusFilter)
	}
	sql += ` ORDER BY p.created_at DESC LIMIT 100 `

	var items []adminSourcingImportRow
	if err := h.db().WithContext(r.Context()).Raw(sql, args...).Scan(&items).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load merchant sourcing imports")
		return
	}
	if items == nil {
		items = []adminSourcingImportRow{}
	}

	var pendingCount int64
	_ = h.db().WithContext(r.Context()).Raw(`
		SELECT COUNT(*) FROM products
		WHERE deleted_at IS NULL AND sourcing_approval_status = 'pending_review'
	`).Scan(&pendingCount).Error

	response.Success(w, http.StatusOK, "Merchant sourcing imports loaded", map[string]any{
		"items":         items,
		"pending_count": pendingCount,
	})
}

type adminApproveImportReq struct {
	OverridePriceMinor  *int64  `json:"override_price_minor"`
	CommissionMinor     *int64  `json:"commission_minor"`
	DeliveryChargeMinor *int64  `json:"delivery_charge_minor"`
	OriginCountry       *string `json:"origin_country"`
	DeliveryMethod      *string `json:"delivery_method"`
	ETALabel            *string `json:"eta_label"`
}

// ApproveMerchantSourcingImport approves a merchant-imported sourced product (with optional price & delivery override).
func (h *AdminHandler) ApproveMerchantSourcingImport(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	var req adminApproveImportReq
	_ = json.NewDecoder(r.Body).Decode(&req)

	var prod struct {
		ID                  uuid.UUID `gorm:"column:id"`
		MerchantID          uuid.UUID `gorm:"column:merchant_id"`
		Price               int64     `gorm:"column:price"`
		SourceCostMinor     int64     `gorm:"column:sourcing_source_cost_minor"`
		DeliveryChargeMinor int64     `gorm:"column:sourcing_delivery_charge_minor"`
		OriginCountry       string    `gorm:"column:sourcing_origin_country"`
		DeliveryMethod      string    `gorm:"column:sourcing_delivery_method"`
		ETALabel            string    `gorm:"column:sourcing_eta_label"`
	}
	if err := h.db().WithContext(r.Context()).Raw(`
		SELECT id, merchant_id, price,
		       COALESCE(sourcing_source_cost_minor, 0) AS sourcing_source_cost_minor,
		       COALESCE(sourcing_delivery_charge_minor, 0) AS sourcing_delivery_charge_minor,
		       COALESCE(sourcing_origin_country, '') AS sourcing_origin_country,
		       COALESCE(sourcing_delivery_method, '') AS sourcing_delivery_method,
		       COALESCE(sourcing_eta_label, '') AS sourcing_eta_label
		FROM products
		WHERE id = ? AND deleted_at IS NULL AND sourcing_approval_status IS NOT NULL
		LIMIT 1
	`, id).Scan(&prod).Error; err != nil || prod.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Sourced product import not found")
		return
	}

	finalPrice := prod.Price
	if req.OverridePriceMinor != nil && *req.OverridePriceMinor > 0 {
		finalPrice = *req.OverridePriceMinor
	} else if req.CommissionMinor != nil && *req.CommissionMinor >= 0 && prod.SourceCostMinor > 0 {
		finalPrice = prod.SourceCostMinor + *req.CommissionMinor
	}
	commissionMinor := int64(0)
	if finalPrice > prod.SourceCostMinor {
		commissionMinor = finalPrice - prod.SourceCostMinor
	}
	markupPct := 0.0
	if prod.SourceCostMinor > 0 && finalPrice > prod.SourceCostMinor {
		markupPct = (float64(finalPrice-prod.SourceCostMinor) / float64(prod.SourceCostMinor)) * 100.0
	}

	deliveryCharge := prod.DeliveryChargeMinor
	if req.DeliveryChargeMinor != nil && *req.DeliveryChargeMinor >= 0 {
		deliveryCharge = *req.DeliveryChargeMinor
	}
	originCountry := prod.OriginCountry
	if req.OriginCountry != nil {
		originCountry = strings.ToUpper(strings.TrimSpace(*req.OriginCountry))
	}
	deliveryMethod := prod.DeliveryMethod
	if req.DeliveryMethod != nil {
		dm := strings.ToLower(strings.TrimSpace(*req.DeliveryMethod))
		switch dm {
		case "seller_direct", "own_fleet", "courier_api":
			deliveryMethod = dm
		}
	}
	etaLabel := prod.ETALabel
	if req.ETALabel != nil {
		etaLabel = strings.TrimSpace(*req.ETALabel)
	}

	actorID := middleware.GetUserID(r)
	var reviewer *uuid.UUID
	if actorID != uuid.Nil {
		reviewer = &actorID
	}

	if err := h.db().WithContext(r.Context()).Exec(`
		UPDATE products
		SET price = ?,
		    sourcing_markup_pct = ?,
		    sourcing_delivery_charge_minor = ?,
		    sourcing_origin_country = NULLIF(?, ''),
		    sourcing_delivery_method = NULLIF(?, ''),
		    sourcing_eta_label = NULLIF(?, ''),
		    sourcing_approval_status = 'approved',
		    sourcing_rejection_reason = NULL,
		    sourcing_reviewed_by = ?,
		    sourcing_reviewed_at = now(),
		    is_available = true,
		    status = 'active',
		    updated_at = now()
		WHERE id = ?
	`, finalPrice, markupPct, deliveryCharge, originCountry, deliveryMethod, etaLabel, reviewer, id).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to approve imported product")
		return
	}

	if rdb := h.service.GetRDB(); rdb != nil {
		_ = rdb.Del(r.Context(),
			fmt.Sprintf("rest:menu:%s", prod.MerchantID.String()),
			fmt.Sprintf("restaurant:menu:%s", prod.MerchantID.String()),
		).Err()
	}
	if actorID != uuid.Nil {
		_ = writeAudit(h.db(), actorID, "admin.sourcing.import.approve", "product", &id, map[string]any{
			"merchant_id":           prod.MerchantID.String(),
			"final_price":           finalPrice,
			"commission_minor":      commissionMinor,
			"delivery_charge_minor": deliveryCharge,
			"origin_country":        originCountry,
			"delivery_method":       deliveryMethod,
			"eta_label":             etaLabel,
		})
	}
	response.Success(w, http.StatusOK, "Imported product approved and published", map[string]any{
		"id":                    id,
		"price_minor":           finalPrice,
		"commission_minor":      commissionMinor,
		"delivery_charge_minor": deliveryCharge,
		"origin_country":        originCountry,
		"delivery_method":       deliveryMethod,
		"eta_label":             etaLabel,
	})
}

type adminRejectImportReq struct {
	Reason string `json:"reason"`
}

// RejectMerchantSourcingImport rejects a merchant-imported sourced product with a reason.
func (h *AdminHandler) RejectMerchantSourcingImport(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	var req adminRejectImportReq
	_ = json.NewDecoder(r.Body).Decode(&req)
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "Rejected by Admin"
	}

	var merchantIDStr string
	if err := h.db().WithContext(r.Context()).Raw(`
		SELECT merchant_id FROM products
		WHERE id = ? AND deleted_at IS NULL AND sourcing_approval_status IS NOT NULL
		LIMIT 1
	`, id).Scan(&merchantIDStr).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Sourced product import not found")
		return
	}
	merchantID, err := uuid.Parse(strings.TrimSpace(merchantIDStr))
	if err != nil || merchantID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Sourced product import not found")
		return
	}

	actorID := middleware.GetUserID(r)
	var reviewer *uuid.UUID
	if actorID != uuid.Nil {
		reviewer = &actorID
	}

	if err := h.db().WithContext(r.Context()).Exec(`
		UPDATE products
		SET sourcing_approval_status = 'rejected',
		    sourcing_rejection_reason = ?,
		    sourcing_reviewed_by = ?,
		    sourcing_reviewed_at = now(),
		    is_available = false,
		    status = 'archived',
		    updated_at = now()
		WHERE id = ?
	`, reason, reviewer, id).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to reject imported product")
		return
	}

	if rdb := h.service.GetRDB(); rdb != nil {
		_ = rdb.Del(r.Context(),
			fmt.Sprintf("rest:menu:%s", merchantID.String()),
			fmt.Sprintf("restaurant:menu:%s", merchantID.String()),
		).Err()
	}
	if actorID != uuid.Nil {
		_ = writeAudit(h.db(), actorID, "admin.sourcing.import.reject", "product", &id, map[string]any{
			"merchant_id": merchantID.String(),
			"reason":      reason,
		})
	}
	response.Success(w, http.StatusOK, "Imported product rejected", map[string]any{
		"id":     id,
		"reason": reason,
	})
}

type adminConciergeOrderDTO struct {
	ID                     uuid.UUID  `json:"id"`
	OrderCode              string     `json:"order_code"`
	OrderKind              string     `json:"order_kind"`
	CandidateKey           string     `json:"candidate_key,omitempty"`
	CustomerID             uuid.UUID  `json:"customer_id"`
	CustomerName           string     `json:"customer_name"`
	CustomerPhone          string     `json:"customer_phone"`
	MerchantID             *uuid.UUID `json:"merchant_id,omitempty"`
	MerchantName           string     `json:"merchant_name,omitempty"`
	Title                  string     `json:"title"`
	Brand                  string     `json:"brand,omitempty"`
	ImageURL               string     `json:"image_url,omitempty"`
	ImageURLs              []string   `json:"image_urls,omitempty"`
	Description            string     `json:"description,omitempty"`
	Notes                  string     `json:"notes,omitempty"`
	Quantity               int        `json:"quantity"`
	TargetUnitPriceMinor   *int64     `json:"target_unit_price_minor,omitempty"`
	SourceTier             int        `json:"source_tier"`
	SourceDomain           string     `json:"source_domain"`
	SourceURL              string     `json:"source_url"`
	SourceCostMinor        int64      `json:"source_cost_minor"`
	CommissionMinor        int64      `json:"commission_minor"`
	InboundShippingMinor   int64      `json:"inbound_shipping_minor"`
	LastMileFeeMinor       int64      `json:"last_mile_fee_minor"`
	DeliveryChargeMinor    int64      `json:"delivery_charge_minor"`
	TotalPriceMinor        int64      `json:"total_price_minor"`
	QuotedTotalMinor       int64      `json:"quoted_total_minor"`
	AdvancePct             float64    `json:"advance_pct"`
	AdvanceRequiredMinor   int64      `json:"advance_required_minor"`
	AdvancePaidMinor       int64      `json:"advance_paid_minor"`
	BalanceOnDeliveryMinor int64      `json:"balance_on_delivery_minor"`
	OriginCountry          string     `json:"origin_country,omitempty"`
	DeliveryMethod         string     `json:"delivery_method,omitempty"`
	ETALabel               string     `json:"eta_label,omitempty"`
	RequiresAdminQuote     bool       `json:"requires_admin_quote"`
	Currency               string     `json:"currency"`
	PaymentMethod          string     `json:"payment_method"`
	DeliveryAddress        string     `json:"delivery_address"`
	DeliveryNotes          string     `json:"delivery_notes,omitempty"`
	Status                 string     `json:"status"`
	AdminNotes             string     `json:"admin_notes,omitempty"`
	DriverID               *uuid.UUID `json:"driver_id,omitempty"`
	RiderName              string     `json:"rider_name,omitempty"`
	RiderPhone             string     `json:"rider_phone,omitempty"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
	DeliveredAt            *time.Time `json:"delivered_at,omitempty"`
}

// ListAdminConciergeOrders lists all Concierge Sourcing orders for the Admin Sourcing Order Desk.
func (h *AdminHandler) ListAdminConciergeOrders(w http.ResponseWriter, r *http.Request) {
	statusFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	if statusFilter == "" {
		statusFilter = "all"
	}
	orderKindFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("order_kind")))
	if orderKindFilter == "" {
		orderKindFilter = "all"
	}

	sql := `
		SELECT
			o.id,
			COALESCE(o.order_code, 'SRC-' || UPPER(LEFT(o.id::text, 8))) AS order_code,
			COALESCE(NULLIF(o.order_kind, ''), 'customer_concierge') AS order_kind,
			o.customer_id,
			COALESCE(NULLIF(cu.full_name, ''), NULLIF(o.guest_name, ''), 'Guest Customer') AS customer_name,
			COALESCE(NULLIF(o.customer_phone, ''), NULLIF(o.guest_phone, ''), cu.phone, '') AS customer_phone,
			o.merchant_id,
			COALESCE(m.business_name, '') AS merchant_name,
			o.product_snapshot,
			COALESCE(o.image_urls, '[]'::jsonb) AS image_urls,
			COALESCE(o.description, '') AS description,
			COALESCE(o.notes, '') AS notes,
			o.target_unit_price_minor,
			COALESCE(o.quantity, 1) AS quantity,
			o.source_tier,
			COALESCE(o.source_domain, '') AS source_domain,
			COALESCE(o.source_url, '') AS source_url,
			o.source_cost_minor,
			o.commission_minor,
			o.inbound_shipping_minor,
			o.last_mile_fee_minor,
			COALESCE(NULLIF(o.delivery_charge_minor, 0), o.inbound_shipping_minor + o.last_mile_fee_minor) AS delivery_charge_minor,
			o.total_price_minor,
			COALESCE(o.advance_pct, 0) AS advance_pct,
			o.advance_required_minor,
			o.advance_paid_minor,
			COALESCE(o.origin_country, '') AS origin_country,
			COALESCE(o.delivery_method, 'own_fleet') AS delivery_method,
			COALESCE(o.eta_label, '') AS eta_label,
			COALESCE(o.requires_admin_quote, false) AS requires_admin_quote,
			o.currency,
			COALESCE(o.payment_method, 'wallet') AS payment_method,
			COALESCE(o.delivery_address, '') AS delivery_address,
			COALESCE(o.delivery_notes, '') AS delivery_notes,
			o.status,
			COALESCE(o.admin_notes, '') AS admin_notes,
			o.driver_id,
			COALESCE(du.full_name, '') AS rider_name,
			COALESCE(du.phone, '') AS rider_phone,
			o.created_at,
			o.updated_at,
			o.delivered_at
		FROM external_sourcing_orders o
		LEFT JOIN users cu ON cu.id = o.customer_id
		LEFT JOIN merchants m ON m.id = o.merchant_id
		LEFT JOIN drivers d ON d.id = o.driver_id
		LEFT JOIN users du ON du.id = d.user_id
		WHERE 1=1
	`
	args := []any{}
	if statusFilter == "active" {
		sql += ` AND o.status NOT IN ('delivered', 'cancelled', 'refunded') `
	} else if statusFilter != "all" {
		sql += ` AND o.status = ? `
		args = append(args, statusFilter)
	}
	switch orderKindFilter {
	case "customer_concierge", "merchant_stock_purchase", "merchant_bulk_quote":
		sql += ` AND COALESCE(NULLIF(o.order_kind, ''), 'customer_concierge') = ? `
		args = append(args, orderKindFilter)
	}
	sql += ` ORDER BY o.created_at DESC LIMIT 100 `

	var rows []struct {
		ID                   uuid.UUID  `gorm:"column:id"`
		OrderCode            string     `gorm:"column:order_code"`
		OrderKind            string     `gorm:"column:order_kind"`
		CustomerID           uuid.UUID  `gorm:"column:customer_id"`
		CustomerName         string     `gorm:"column:customer_name"`
		CustomerPhone        string     `gorm:"column:customer_phone"`
		MerchantID           *uuid.UUID `gorm:"column:merchant_id"`
		MerchantName         string     `gorm:"column:merchant_name"`
		ProductSnapshotRaw   []byte     `gorm:"column:product_snapshot"`
		ImageURLsRaw         []byte     `gorm:"column:image_urls"`
		Description          string     `gorm:"column:description"`
		Notes                string     `gorm:"column:notes"`
		TargetUnitPriceMinor *int64     `gorm:"column:target_unit_price_minor"`
		Quantity             int        `gorm:"column:quantity"`
		SourceTier           int        `gorm:"column:source_tier"`
		SourceDomain         string     `gorm:"column:source_domain"`
		SourceURL            string     `gorm:"column:source_url"`
		SourceCostMinor      int64      `gorm:"column:source_cost_minor"`
		CommissionMinor      int64      `gorm:"column:commission_minor"`
		InboundShippingMinor int64      `gorm:"column:inbound_shipping_minor"`
		LastMileFeeMinor     int64      `gorm:"column:last_mile_fee_minor"`
		DeliveryChargeMinor  int64      `gorm:"column:delivery_charge_minor"`
		TotalPriceMinor      int64      `gorm:"column:total_price_minor"`
		AdvancePct           float64    `gorm:"column:advance_pct"`
		AdvanceRequiredMinor int64      `gorm:"column:advance_required_minor"`
		AdvancePaidMinor     int64      `gorm:"column:advance_paid_minor"`
		OriginCountry        string     `gorm:"column:origin_country"`
		DeliveryMethod       string     `gorm:"column:delivery_method"`
		ETALabel             string     `gorm:"column:eta_label"`
		RequiresAdminQuote   bool       `gorm:"column:requires_admin_quote"`
		Currency             string     `gorm:"column:currency"`
		PaymentMethod        string     `gorm:"column:payment_method"`
		DeliveryAddress      string     `gorm:"column:delivery_address"`
		DeliveryNotes        string     `gorm:"column:delivery_notes"`
		Status               string     `gorm:"column:status"`
		AdminNotes           string     `gorm:"column:admin_notes"`
		DriverID             *uuid.UUID `gorm:"column:driver_id"`
		RiderName            string     `gorm:"column:rider_name"`
		RiderPhone           string     `gorm:"column:rider_phone"`
		CreatedAt            time.Time  `gorm:"column:created_at"`
		UpdatedAt            time.Time  `gorm:"column:updated_at"`
		DeliveredAt          *time.Time `gorm:"column:delivered_at"`
	}
	if err := h.db().WithContext(r.Context()).Raw(sql, args...).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load concierge orders")
		return
	}

	items := make([]adminConciergeOrderDTO, 0, len(rows))
	for _, rw := range rows {
		var snap struct {
			CandidateKey string   `json:"candidate_key"`
			Title        string   `json:"title"`
			Brand        string   `json:"brand"`
			ImageURL     string   `json:"image_url"`
			ImageURLs    []string `json:"image_urls"`
		}
		_ = json.Unmarshal(rw.ProductSnapshotRaw, &snap)
		var imgURLs []string
		_ = json.Unmarshal(rw.ImageURLsRaw, &imgURLs)
		if len(imgURLs) == 0 && len(snap.ImageURLs) > 0 {
			imgURLs = snap.ImageURLs
		}
		if len(imgURLs) == 0 && strings.TrimSpace(snap.ImageURL) != "" {
			imgURLs = []string{strings.TrimSpace(snap.ImageURL)}
		}
		candKey := strings.TrimSpace(snap.CandidateKey)
		if candKey == "" && (rw.SourceURL != "" || snap.Title != "") {
			candKey = sourcing.MakeCandidateKey(rw.SourceURL, snap.Title)
		}
		bal := rw.TotalPriceMinor - rw.AdvancePaidMinor
		if bal < 0 {
			bal = 0
		}
		items = append(items, adminConciergeOrderDTO{
			ID:                     rw.ID,
			OrderCode:              rw.OrderCode,
			OrderKind:              rw.OrderKind,
			CandidateKey:           candKey,
			CustomerID:             rw.CustomerID,
			CustomerName:           rw.CustomerName,
			CustomerPhone:          rw.CustomerPhone,
			MerchantID:             rw.MerchantID,
			MerchantName:           rw.MerchantName,
			Title:                  snap.Title,
			Brand:                  snap.Brand,
			ImageURL:               snap.ImageURL,
			ImageURLs:              imgURLs,
			Description:            rw.Description,
			Notes:                  rw.Notes,
			Quantity:               rw.Quantity,
			TargetUnitPriceMinor:   rw.TargetUnitPriceMinor,
			SourceTier:             rw.SourceTier,
			SourceDomain:           rw.SourceDomain,
			SourceURL:              rw.SourceURL,
			SourceCostMinor:        rw.SourceCostMinor,
			CommissionMinor:        rw.CommissionMinor,
			InboundShippingMinor:   rw.InboundShippingMinor,
			LastMileFeeMinor:       rw.LastMileFeeMinor,
			DeliveryChargeMinor:    rw.DeliveryChargeMinor,
			TotalPriceMinor:        rw.TotalPriceMinor,
			QuotedTotalMinor:       rw.TotalPriceMinor,
			AdvancePct:             rw.AdvancePct,
			AdvanceRequiredMinor:   rw.AdvanceRequiredMinor,
			AdvancePaidMinor:       rw.AdvancePaidMinor,
			BalanceOnDeliveryMinor: bal,
			OriginCountry:          rw.OriginCountry,
			DeliveryMethod:         rw.DeliveryMethod,
			ETALabel:               rw.ETALabel,
			RequiresAdminQuote:     rw.RequiresAdminQuote,
			Currency:               rw.Currency,
			PaymentMethod:          rw.PaymentMethod,
			DeliveryAddress:        rw.DeliveryAddress,
			DeliveryNotes:          rw.DeliveryNotes,
			Status:                 rw.Status,
			AdminNotes:             rw.AdminNotes,
			DriverID:               rw.DriverID,
			RiderName:              rw.RiderName,
			RiderPhone:             rw.RiderPhone,
			CreatedAt:              rw.CreatedAt,
			UpdatedAt:              rw.UpdatedAt,
			DeliveredAt:            rw.DeliveredAt,
		})
	}

	var activeCount int64
	_ = h.db().WithContext(r.Context()).Raw(`
		SELECT COUNT(*) FROM external_sourcing_orders
		WHERE status NOT IN ('delivered', 'cancelled', 'refunded')
	`).Scan(&activeCount).Error

	response.Success(w, http.StatusOK, "Concierge orders loaded", map[string]any{
		"items":        items,
		"active_count": activeCount,
	})
}

type adminConciergeStatusReq struct {
	Status          string `json:"status"`
	AdminNotes      string `json:"admin_notes"`
	MarkAdvancePaid bool   `json:"mark_advance_paid"`
}

// UpdateAdminConciergeOrderStatus updates concierge order status and handles automatic KAZI Wallet refunds when refunded.
func (h *AdminHandler) UpdateAdminConciergeOrderStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid concierge order ID")
		return
	}
	var req adminConciergeStatusReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	nextStatus := strings.ToLower(strings.TrimSpace(req.Status))
	switch nextStatus {
	case "quote_requested", "quoted", "advance_paid", "purchasing", "inbound_transit", "arrived_hub", "out_for_delivery", "delivered", "cancelled", "refunded":
	default:
		response.Error(w, http.StatusBadRequest, "Invalid concierge order status")
		return
	}

	txErr := h.db().WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var cur struct {
			ID                   uuid.UUID `gorm:"column:id"`
			OrderCode            string    `gorm:"column:order_code"`
			CustomerID           *uuid.UUID `gorm:"column:customer_id"`
			Status               string    `gorm:"column:status"`
			PaymentMethod        string    `gorm:"column:payment_method"`
			AdvanceRequiredMinor int64     `gorm:"column:advance_required_minor"`
			AdvancePaidMinor     int64     `gorm:"column:advance_paid_minor"`
		}
		if err := tx.Raw(`
			SELECT id, COALESCE(order_code, id::text) AS order_code, customer_id, status,
			       COALESCE(payment_method, 'wallet') AS payment_method,
			       advance_required_minor, advance_paid_minor
			FROM external_sourcing_orders
			WHERE id = ? FOR UPDATE
		`, id).Scan(&cur).Error; err != nil {
			return err
		}
		if cur.ID == uuid.Nil {
			return gorm.ErrRecordNotFound
		}

		advPaid := cur.AdvancePaidMinor
		if req.MarkAdvancePaid && advPaid < cur.AdvanceRequiredMinor {
			advPaid = cur.AdvanceRequiredMinor
		}

		// Automatic atomic KAZI Wallet refund when transitioning a wallet-paid order to refunded
		if nextStatus == "refunded" && cur.Status != "refunded" && cur.PaymentMethod == "wallet" && cur.AdvancePaidMinor > 0 && cur.CustomerID != nil {
			var wRow struct {
				ID      uuid.UUID `gorm:"column:id"`
				Balance int64     `gorm:"column:balance"`
			}
			if err := tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? FOR UPDATE`, *cur.CustomerID).Scan(&wRow).Error; err == nil && wRow.ID != uuid.Nil {
				newBal := wRow.Balance + cur.AdvancePaidMinor
				if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newBal, wRow.ID).Error; err != nil {
					return err
				}
				desc := fmt.Sprintf("Refund for concierge order %s", cur.OrderCode)
				if err := tx.Exec(`
					INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
					VALUES (gen_random_uuid(), ?, 'credit', ?, ?, 'sourcing_order_refund', ?, ?, now())
				`, wRow.ID, cur.AdvancePaidMinor, newBal, cur.ID, desc).Error; err != nil {
					return err
				}
			}
		}

		deliveredAtExpr := "delivered_at"
		if nextStatus == "delivered" {
			deliveredAtExpr = "COALESCE(delivered_at, now())"
		}
		return tx.Exec(`
			UPDATE external_sourcing_orders
			SET status = ?,
			    advance_paid_minor = ?,
			    admin_notes = COALESCE(NULLIF(?, ''), admin_notes),
			    delivered_at = `+deliveredAtExpr+`,
			    updated_at = now()
			WHERE id = ?
		`, nextStatus, advPaid, strings.TrimSpace(req.AdminNotes), id).Error
	})
	if txErr != nil {
		if txErr == gorm.ErrRecordNotFound {
			response.Error(w, http.StatusNotFound, "Concierge order not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to update concierge order status")
		return
	}

	if actorID := middleware.GetUserID(r); actorID != uuid.Nil {
		_ = writeAudit(h.db(), actorID, "admin.sourcing.order.status", "external_sourcing_order", &id, map[string]any{
			"status":            nextStatus,
			"mark_advance_paid": req.MarkAdvancePaid,
		})
	}
	response.Success(w, http.StatusOK, "Concierge order status updated", map[string]any{"id": id, "status": nextStatus})
}

type adminConciergeOverridePriceReq struct {
	QuotedTotalMinor     *int64   `json:"quoted_total_minor"`
	TotalPriceMinor      *int64   `json:"total_price_minor"`
	SourceCostMinor      *int64   `json:"source_cost_minor"`
	CommissionMinor      *int64   `json:"commission_minor"`
	DeliveryChargeMinor  *int64   `json:"delivery_charge_minor"`
	AdvancePct           *float64 `json:"advance_pct"`
	AdvanceRequiredMinor *int64   `json:"advance_required_minor"`
	OriginCountry        *string  `json:"origin_country"`
	DeliveryMethod       *string  `json:"delivery_method"`
	ETALabel             *string  `json:"eta_label"`
	RequiresAdminQuote   *bool    `json:"requires_admin_quote"`
	AdminNotes           string   `json:"admin_notes"`
}

// OverrideAdminConciergeOrderPrice lets Super Admin adjust quote pricing, delivery metadata, or notes on a concierge order.
func (h *AdminHandler) OverrideAdminConciergeOrderPrice(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid concierge order ID")
		return
	}
	var req adminConciergeOverridePriceReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	var cur struct {
		ID                   uuid.UUID `gorm:"column:id"`
		SourceCostMinor      int64     `gorm:"column:source_cost_minor"`
		CommissionMinor      int64     `gorm:"column:commission_minor"`
		DeliveryChargeMinor  int64     `gorm:"column:delivery_charge_minor"`
		TotalPriceMinor      int64     `gorm:"column:total_price_minor"`
		AdvancePct           float64   `gorm:"column:advance_pct"`
		AdvanceRequiredMinor int64     `gorm:"column:advance_required_minor"`
		AdvancePaidMinor     int64     `gorm:"column:advance_paid_minor"`
		OriginCountry        string    `gorm:"column:origin_country"`
		DeliveryMethod       string    `gorm:"column:delivery_method"`
		ETALabel             string    `gorm:"column:eta_label"`
		RequiresAdminQuote   bool      `gorm:"column:requires_admin_quote"`
	}
	if err := h.db().WithContext(r.Context()).Raw(`
		SELECT id,
		       source_cost_minor,
		       commission_minor,
		       COALESCE(NULLIF(delivery_charge_minor, 0), inbound_shipping_minor + last_mile_fee_minor) AS delivery_charge_minor,
		       total_price_minor,
		       COALESCE(advance_pct, 0) AS advance_pct,
		       advance_required_minor,
		       advance_paid_minor,
		       COALESCE(origin_country, '') AS origin_country,
		       COALESCE(delivery_method, 'own_fleet') AS delivery_method,
		       COALESCE(eta_label, '') AS eta_label,
		       COALESCE(requires_admin_quote, false) AS requires_admin_quote
		FROM external_sourcing_orders WHERE id = ? LIMIT 1
	`, id).Scan(&cur).Error; err != nil || cur.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Concierge order not found")
		return
	}

	srcCost := cur.SourceCostMinor
	commMinor := cur.CommissionMinor
	delivCharge := cur.DeliveryChargeMinor
	total := cur.TotalPriceMinor
	advPct := cur.AdvancePct
	advReq := cur.AdvanceRequiredMinor
	originCountry := cur.OriginCountry
	deliveryMethod := cur.DeliveryMethod
	etaLabel := cur.ETALabel
	requiresQuote := cur.RequiresAdminQuote

	totalChanged := false
	if req.SourceCostMinor != nil && *req.SourceCostMinor >= 0 {
		srcCost = *req.SourceCostMinor
	}
	if req.CommissionMinor != nil && *req.CommissionMinor >= 0 {
		commMinor = *req.CommissionMinor
	}
	if req.DeliveryChargeMinor != nil && *req.DeliveryChargeMinor >= 0 {
		delivCharge = *req.DeliveryChargeMinor
	}
	if req.QuotedTotalMinor != nil && *req.QuotedTotalMinor > 0 {
		total = *req.QuotedTotalMinor
		totalChanged = true
	} else if req.TotalPriceMinor != nil && *req.TotalPriceMinor > 0 {
		total = *req.TotalPriceMinor
		totalChanged = true
	}
	if req.AdvancePct != nil {
		pct := *req.AdvancePct
		if pct < 0 {
			pct = 0
		}
		if pct > 100 {
			pct = 100
		}
		advPct = pct
		if req.AdvanceRequiredMinor == nil {
			advReq = int64(math.Round(float64(total) * advPct / 100.0))
		}
	}
	if req.AdvanceRequiredMinor != nil && *req.AdvanceRequiredMinor >= 0 {
		advReq = *req.AdvanceRequiredMinor
	} else if totalChanged && req.AdvancePct == nil && advPct > 0 {
		advReq = int64(math.Round(float64(total) * advPct / 100.0))
	}
	if req.OriginCountry != nil {
		originCountry = strings.ToUpper(strings.TrimSpace(*req.OriginCountry))
	}
	if req.DeliveryMethod != nil {
		dm := strings.ToLower(strings.TrimSpace(*req.DeliveryMethod))
		switch dm {
		case "seller_direct", "own_fleet", "courier_api":
			deliveryMethod = dm
		default:
			response.Error(w, http.StatusBadRequest, "delivery_method must be seller_direct, own_fleet, or courier_api")
			return
		}
	}
	if deliveryMethod == "" {
		deliveryMethod = "own_fleet"
	}
	if req.ETALabel != nil {
		etaLabel = strings.TrimSpace(*req.ETALabel)
	}
	if req.RequiresAdminQuote != nil {
		requiresQuote = *req.RequiresAdminQuote
	}

	balanceOnDelivery := total - advReq
	if cur.AdvancePaidMinor > 0 {
		balanceOnDelivery = total - cur.AdvancePaidMinor
	}
	if balanceOnDelivery < 0 {
		balanceOnDelivery = 0
	}

	if err := h.db().WithContext(r.Context()).Exec(`
		UPDATE external_sourcing_orders
		SET source_cost_minor = ?,
		    commission_minor = ?,
		    delivery_charge_minor = ?,
		    total_price_minor = ?,
		    advance_pct = ?,
		    advance_required_minor = ?,
		    origin_country = NULLIF(?, ''),
		    delivery_method = ?,
		    eta_label = NULLIF(?, ''),
		    requires_admin_quote = ?,
		    admin_notes = COALESCE(NULLIF(?, ''), admin_notes),
		    updated_at = now()
		WHERE id = ?
	`, srcCost, commMinor, delivCharge, total, advPct, advReq, originCountry, deliveryMethod, etaLabel, requiresQuote, strings.TrimSpace(req.AdminNotes), id).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to override concierge order price")
		return
	}

	if actorID := middleware.GetUserID(r); actorID != uuid.Nil {
		_ = writeAudit(h.db(), actorID, "admin.sourcing.order.override_price", "external_sourcing_order", &id, map[string]any{
			"quoted_total_minor":        total,
			"total_price_minor":         total,
			"source_cost_minor":         srcCost,
			"commission_minor":          commMinor,
			"delivery_charge_minor":     delivCharge,
			"advance_pct":               advPct,
			"advance_required_minor":    advReq,
			"balance_on_delivery_minor": balanceOnDelivery,
			"origin_country":            originCountry,
			"delivery_method":           deliveryMethod,
			"eta_label":                 etaLabel,
			"requires_admin_quote":      requiresQuote,
		})
	}
	response.Success(w, http.StatusOK, "Concierge order pricing updated", map[string]any{
		"id":                        id,
		"quoted_total_minor":        total,
		"total_price_minor":         total,
		"commission_minor":          commMinor,
		"delivery_charge_minor":     delivCharge,
		"advance_pct":               advPct,
		"advance_required_minor":    advReq,
		"balance_on_delivery_minor": balanceOnDelivery,
		"origin_country":            originCountry,
		"delivery_method":           deliveryMethod,
		"eta_label":                 etaLabel,
		"requires_admin_quote":      requiresQuote,
	})
}

type adminConciergeAssignRiderReq struct {
	DriverID string `json:"driver_id"`
}

// AssignAdminConciergeOrderRider assigns a KAZI Rider to a concierge order and advances arrived_hub -> out_for_delivery.
func (h *AdminHandler) AssignAdminConciergeOrderRider(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid concierge order ID")
		return
	}
	var req adminConciergeAssignRiderReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	driverID, err := uuid.Parse(strings.TrimSpace(req.DriverID))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Valid driver_id is required")
		return
	}

	var curStatus string
	if err := h.db().WithContext(r.Context()).Raw(`SELECT status FROM external_sourcing_orders WHERE id = ? LIMIT 1`, id).Scan(&curStatus).Error; err != nil || curStatus == "" {
		response.Error(w, http.StatusNotFound, "Concierge order not found")
		return
	}
	if curStatus == "cancelled" || curStatus == "refunded" || curStatus == "delivered" {
		response.Error(w, http.StatusBadRequest, "Cannot assign a rider to a "+curStatus+" order")
		return
	}
	nextStatus := curStatus
	if curStatus == "arrived_hub" {
		nextStatus = "out_for_delivery"
	}

	if err := h.db().WithContext(r.Context()).Exec(`
		UPDATE external_sourcing_orders
		SET driver_id = ?,
		    driver_assigned_at = now(),
		    status = ?,
		    updated_at = now()
		WHERE id = ?
	`, driverID, nextStatus, id).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to assign rider")
		return
	}

	if actorID := middleware.GetUserID(r); actorID != uuid.Nil {
		_ = writeAudit(h.db(), actorID, "admin.sourcing.order.assign_rider", "external_sourcing_order", &id, map[string]any{
			"driver_id": driverID.String(),
			"status":    nextStatus,
		})
	}
	response.Success(w, http.StatusOK, "KAZI Rider assigned to concierge order", map[string]any{
		"id":        id,
		"driver_id": driverID,
		"status":    nextStatus,
	})
}
