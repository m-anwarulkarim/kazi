package admin

import (
	"context"
	"encoding/json"
	"fmt"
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
	ID                         uuid.UUID  `gorm:"column:id"`
	ScopeType                  string     `gorm:"column:scope_type"`
	ScopeID                    *uuid.UUID `gorm:"column:scope_id"`
	ScopeLabel                 string     `gorm:"column:scope_label"`
	CustomerSourcingEnabled    bool       `gorm:"column:customer_sourcing_enabled"`
	MerchantImportEnabled      bool       `gorm:"column:merchant_import_enabled"`
	Tier2PartnerAPIsEnabled    bool       `gorm:"column:tier2_partner_apis_enabled"`
	Tier3WebSearchEnabled      bool       `gorm:"column:tier3_web_search_enabled"`
	AllowedDomainsRaw          []byte     `gorm:"column:allowed_domains"`
	BlockedDomainsRaw          []byte     `gorm:"column:blocked_domains"`
	CommissionType             string     `gorm:"column:commission_type"`
	CommissionFixed            int64      `gorm:"column:commission_fixed"`
	CommissionPct              float64    `gorm:"column:commission_pct"`
	CommissionTiersRaw         []byte     `gorm:"column:commission_tiers"`
	InboundShippingBuffer      int64      `gorm:"column:inbound_shipping_buffer"`
	LastMileDeliveryFee        int64      `gorm:"column:last_mile_delivery_fee"`
	CustomerAdvancePct         float64    `gorm:"column:customer_advance_pct"`
	MerchantMaxMarkupPct       float64    `gorm:"column:merchant_max_markup_pct"`
	MerchantImportApprovalMode string     `gorm:"column:merchant_import_approval_mode"`
	UpdatedAt                  time.Time  `gorm:"column:updated_at"`
}

func (r sourcingSettingsScanRow) toDTO() sourcingSettingsDTO {
	var allowed, blocked []string
	var tiers []sourcingCommissionTier
	_ = json.Unmarshal(r.AllowedDomainsRaw, &allowed)
	_ = json.Unmarshal(r.BlockedDomainsRaw, &blocked)
	_ = json.Unmarshal(r.CommissionTiersRaw, &tiers)
	if allowed == nil {
		allowed = []string{}
	}
	if blocked == nil {
		blocked = []string{}
	}
	if tiers == nil {
		tiers = []sourcingCommissionTier{}
	}
	label := strings.TrimSpace(r.ScopeLabel)
	if label == "" {
		if r.ScopeType == "global" {
			label = "Global Default"
		} else {
			label = strings.ToUpper(r.ScopeType)
		}
	}
	return sourcingSettingsDTO{
		ID:                         r.ID,
		ScopeType:                  r.ScopeType,
		ScopeID:                    r.ScopeID,
		ScopeLabel:                 label,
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
		s.updated_at
	FROM sourcing_settings s
	LEFT JOIN countries c ON s.scope_type = 'country' AND s.scope_id = c.id
	LEFT JOIN zones z ON s.scope_type = 'zone' AND s.scope_id = z.id
	LEFT JOIN merchants m ON s.scope_type = 'merchant' AND s.scope_id = m.id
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

	allowedJSON, _ := json.Marshal(sanitizeDomains(req.AllowedDomains))
	blockedJSON, _ := json.Marshal(sanitizeDomains(req.BlockedDomains))
	tiers := req.CommissionTiers
	if tiers == nil {
		tiers = []sourcingCommissionTier{}
	}
	tiersJSON, _ := json.Marshal(tiers)

	actorID := middleware.GetUserID(r)
	var updatedBy *uuid.UUID
	if actorID != uuid.Nil {
		updatedBy = &actorID
	}

	var savedID uuid.UUID
	err := h.db().WithContext(r.Context()).Raw(`
		INSERT INTO sourcing_settings (
			scope_type, scope_id,
			customer_sourcing_enabled, merchant_import_enabled,
			tier2_partner_apis_enabled, tier3_web_search_enabled,
			allowed_domains, blocked_domains,
			commission_type, commission_fixed, commission_pct, commission_tiers,
			inbound_shipping_buffer, last_mile_delivery_fee, customer_advance_pct,
			merchant_max_markup_pct, merchant_import_approval_mode,
			updated_by, created_at, updated_at
		) VALUES (
			?, ?,
			?, ?,
			?, ?,
			?::jsonb, ?::jsonb,
			?, ?, ?, ?::jsonb,
			?, ?, ?,
			?, ?,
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
		updatedBy,
	).Scan(&savedID).Error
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
	case "shopify", "woocommerce", "rest_json", "affiliate_feed", "custom":
	default:
		response.Error(w, http.StatusBadRequest, "Invalid adapter_type")
		return
	}
	baseURL, err := validatePartnerURL(req.BaseURL)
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
	case "shopify", "woocommerce", "rest_json", "affiliate_feed", "custom":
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
	ID              uuid.UUID  `gorm:"column:id" json:"id"`
	MerchantID      uuid.UUID  `gorm:"column:merchant_id" json:"merchant_id"`
	MerchantName    string     `gorm:"column:merchant_name" json:"merchant_name"`
	Name            string     `gorm:"column:name" json:"name"`
	Brand           string     `gorm:"column:brand" json:"brand"`
	ImageURL        string     `gorm:"column:image_url" json:"image_url"`
	PriceMinor      int64      `gorm:"column:price" json:"price_minor"`
	SourceCostMinor int64      `gorm:"column:sourcing_source_cost_minor" json:"source_cost_minor"`
	MarkupPct       float64    `gorm:"column:sourcing_markup_pct" json:"markup_pct"`
	Currency        string     `gorm:"column:currency" json:"currency"`
	SourceDomain    string     `gorm:"column:sourcing_source_domain" json:"source_domain"`
	SourceURL       string     `gorm:"column:sourcing_source_url" json:"source_url"`
	ApprovalStatus  string     `gorm:"column:sourcing_approval_status" json:"approval_status"`
	RejectionReason string     `gorm:"column:sourcing_rejection_reason" json:"rejection_reason,omitempty"`
	IsAvailable     bool       `gorm:"column:is_available" json:"is_available"`
	ReviewedAt      *time.Time `gorm:"column:sourcing_reviewed_at" json:"reviewed_at,omitempty"`
	CreatedAt       time.Time  `gorm:"column:created_at" json:"created_at"`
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
	OverridePriceMinor *int64 `json:"override_price_minor"`
}

// ApproveMerchantSourcingImport approves a merchant-imported sourced product (with optional price override).
func (h *AdminHandler) ApproveMerchantSourcingImport(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	var req adminApproveImportReq
	_ = json.NewDecoder(r.Body).Decode(&req)

	var prod struct {
		ID              uuid.UUID `gorm:"column:id"`
		MerchantID      uuid.UUID `gorm:"column:merchant_id"`
		Price           int64     `gorm:"column:price"`
		SourceCostMinor int64     `gorm:"column:sourcing_source_cost_minor"`
	}
	if err := h.db().WithContext(r.Context()).Raw(`
		SELECT id, merchant_id, price, COALESCE(sourcing_source_cost_minor, 0) AS sourcing_source_cost_minor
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
	}
	markupPct := 0.0
	if prod.SourceCostMinor > 0 && finalPrice > prod.SourceCostMinor {
		markupPct = (float64(finalPrice-prod.SourceCostMinor) / float64(prod.SourceCostMinor)) * 100.0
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
		    sourcing_approval_status = 'approved',
		    sourcing_rejection_reason = NULL,
		    sourcing_reviewed_by = ?,
		    sourcing_reviewed_at = now(),
		    is_available = true,
		    status = 'active',
		    updated_at = now()
		WHERE id = ?
	`, finalPrice, markupPct, reviewer, id).Error; err != nil {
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
			"merchant_id": prod.MerchantID.String(),
			"final_price": finalPrice,
		})
	}
	response.Success(w, http.StatusOK, "Imported product approved and published", map[string]any{
		"id":          id,
		"price_minor": finalPrice,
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

	var merchantID uuid.UUID
	if err := h.db().WithContext(r.Context()).Raw(`
		SELECT merchant_id FROM products
		WHERE id = ? AND deleted_at IS NULL AND sourcing_approval_status IS NOT NULL
		LIMIT 1
	`, id).Scan(&merchantID).Error; err != nil || merchantID == uuid.Nil {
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
		    status = 'rejected',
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
