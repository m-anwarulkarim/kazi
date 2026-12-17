package sourcing

import (
	"time"

	"github.com/google/uuid"
)

type CommissionTier struct {
	MinAmountMinor int64   `json:"min_amount_minor"`
	MaxAmountMinor *int64  `json:"max_amount_minor,omitempty"`
	RatePct        float64 `json:"rate_pct"`
	FlatMinor      int64   `json:"flat_minor"`
}

type AdvanceTier struct {
	MinAmountMinor int64   `json:"min_amount_minor"`
	MaxAmountMinor *int64  `json:"max_amount_minor,omitempty"`
	AdvancePct     float64 `json:"advance_pct"`
	Mode           string  `json:"mode"` // "full_payment" | "advance" | "admin_quote"
}

type ResolvedSettings struct {
	ID                         uuid.UUID        `json:"id"`
	ScopeType                  string           `json:"scope_type"`
	ScopeID                    *uuid.UUID       `json:"scope_id,omitempty"`
	ScopeLabel                 string           `json:"scope_label"`
	SettingsCurrency           string           `json:"settings_currency"`
	CustomerSourcingEnabled    bool             `json:"customer_sourcing_enabled"`
	MerchantImportEnabled      bool             `json:"merchant_import_enabled"`
	Tier2PartnerAPIsEnabled    bool             `json:"tier2_partner_apis_enabled"`
	Tier3WebSearchEnabled      bool             `json:"tier3_web_search_enabled"`
	AllowedDomains             []string         `json:"allowed_domains"`
	BlockedDomains             []string         `json:"blocked_domains"`
	CommissionType             string           `json:"commission_type"`
	CommissionFixed            int64            `json:"commission_fixed"`
	CommissionPct              float64          `json:"commission_pct"`
	CommissionTiers            []CommissionTier `json:"commission_tiers"`
	InboundShippingBuffer      int64            `json:"inbound_shipping_buffer"`
	LastMileDeliveryFee        int64            `json:"last_mile_delivery_fee"`
	CustomerAdvancePct         float64          `json:"customer_advance_pct"`
	MerchantMaxMarkupPct       float64          `json:"merchant_max_markup_pct"`
	MerchantImportApprovalMode string           `json:"merchant_import_approval_mode"`
	AutoApproveLimitMinor      *int64           `json:"auto_approve_limit_minor"`
	GapSharingEnabled          bool             `json:"gap_sharing_enabled"`
	GapShareMode               string           `json:"gap_share_mode"`
	GapBuyerSharePct           float64          `json:"gap_buyer_share_pct"`
	GapBuyerFixedMinor         int64            `json:"gap_buyer_fixed_minor"`
	GapMinMarginPct            float64          `json:"gap_min_margin_pct"`
	AdvanceTiersEnabled        bool             `json:"advance_tiers_enabled"`
	AdvanceTiers               []AdvanceTier    `json:"advance_tiers"`
	DeliverableOriginCountries []string         `json:"deliverable_origin_countries"`
	BlockedOriginCountries     []string         `json:"blocked_origin_countries"`
	DefaultDeliveryMethod      string           `json:"default_delivery_method"`
	DefaultETADaysMin          int              `json:"default_eta_days_min"`
	DefaultETADaysMax          int              `json:"default_eta_days_max"`
}

type PriceBreakdown struct {
	RawSourcePriceMinor    int64   `json:"raw_source_price_minor"`
	RawSourceShippingMinor int64   `json:"raw_source_shipping_minor"`
	SourceCurrency         string  `json:"source_currency"`
	TargetCurrency         string  `json:"target_currency"`
	FXRateApplied          float64 `json:"fx_rate_applied"`
	SourceCostMinor        int64   `json:"source_cost_minor"`
	CommissionMinor        int64   `json:"commission_minor"`
	InboundShippingMinor   int64   `json:"inbound_shipping_minor"`
	LastMileFeeMinor       int64   `json:"last_mile_fee_minor"`
	ItemPriceMinor         int64   `json:"item_price_minor"`
	DeliveryChargeMinor    int64   `json:"delivery_charge_minor"`
	PriorBaselineMinor     int64   `json:"prior_baseline_minor,omitempty"`
	GapDiscountMinor       int64   `json:"gap_discount_minor,omitempty"`
	GapSharingApplied      bool    `json:"gap_sharing_applied,omitempty"`
	TotalPriceMinor        int64   `json:"total_price_minor"`
	AdvanceMode            string  `json:"advance_mode"`
	RequiresAdminQuote     bool    `json:"requires_admin_quote,omitempty"`
	AdvancePct             float64 `json:"advance_pct"`
	AdvanceRequiredMinor     int64 `json:"advance_required_minor"`
	BalanceOnDeliveryMinor   int64 `json:"balance_on_delivery_minor"`
	DeliveryPriceUnconfirmed bool  `json:"delivery_price_unconfirmed,omitempty"`
}

type SourcingCandidate struct {
	CandidateKey    string          `json:"candidate_key,omitempty"`
	Tier            int             `json:"tier"` // 1 = KAZI Internal, 2 = Partner API, 3 = Web Search/Crawl
	SourceName      string          `json:"source_name"`
	SourceDomain    string          `json:"source_domain"`
	SourceURL       string          `json:"source_url,omitempty"`
	PartnerSourceID *uuid.UUID      `json:"partner_source_id,omitempty"`
	ProductID       *uuid.UUID      `json:"product_id,omitempty"`
	MerchantID      *uuid.UUID      `json:"merchant_id,omitempty"`
	MerchantName    string          `json:"merchant_name,omitempty"`
	ExternalID      string          `json:"external_id,omitempty"`
	Title           string          `json:"title"`
	Brand           string          `json:"brand,omitempty"`
	ImageURL        string          `json:"image_url,omitempty"`
	ImageURLs       []string        `json:"image_urls,omitempty"`
	Description     string          `json:"description,omitempty"`
	Specs           []string        `json:"specs,omitempty"`
	Rating          float64         `json:"rating,omitempty"`
	ReviewCount     int             `json:"review_count,omitempty"`
	InStock         bool            `json:"in_stock"`
	ConfidenceScore int             `json:"confidence_score"` // 0-100
	OriginCountry   string          `json:"origin_country,omitempty"`
	DeliveryMethod  string          `json:"delivery_method,omitempty"`
	ETALabel        string          `json:"eta_label,omitempty"`
	Deliverable              bool            `json:"deliverable"`
	DeliveryPriceUnconfirmed bool            `json:"delivery_price_unconfirmed,omitempty"`
	Pricing                  *PriceBreakdown `json:"pricing"`
}

type FilteredCandidate struct {
	Tier         int    `json:"tier"`
	Stage        string `json:"stage"` // "domain_blacklist" | "domain_whitelist" | "ai_match_guard" | "crawl_error" | "partner_error" | "tier_disabled" | "delivery_feasibility"
	SourceDomain string `json:"source_domain"`
	SourceURL    string `json:"source_url,omitempty"`
	Title        string `json:"title,omitempty"`
	Reason       string `json:"reason"`
}

type SearchRequest struct {
	Query         string     `json:"query"`
	ScopeType     string     `json:"scope_type,omitempty"` // "global" | "country" | "zone" | "merchant"
	ScopeID       *uuid.UUID `json:"scope_id,omitempty"`
	CountryID     *uuid.UUID `json:"country_id,omitempty"`
	CountryCode   string     `json:"country_code,omitempty"`
	ZoneID        *uuid.UUID `json:"zone_id,omitempty"`
	MerchantID    *uuid.UUID `json:"merchant_id,omitempty"`
	CustomerID    *uuid.UUID `json:"customer_id,omitempty"`
	ForceAllTiers bool       `json:"force_all_tiers,omitempty"`
	ExternalOnly  bool       `json:"external_only,omitempty"`
	BypassCache   bool       `json:"bypass_cache,omitempty"`
	MaxResults    int        `json:"max_results,omitempty"`
}

type TierTimings struct {
	NormalizeMS int64 `json:"normalize_ms"`
	Tier1MS     int64 `json:"tier1_ms"`
	Tier2MS     int64 `json:"tier2_ms"`
	Tier3MS     int64 `json:"tier3_ms"`
	TotalMS     int64 `json:"total_ms"`
}

type SearchResponse struct {
	RawQuery            string              `json:"raw_query"`
	NormalizedQuery     string              `json:"normalized_query"`
	CoreProduct         string              `json:"core_product"`
	ExcludedTerms       []string            `json:"excluded_terms"`
	TargetCurrency      string              `json:"target_currency"`
	TargetCountry       string              `json:"target_country"`
	CacheHit            bool                `json:"cache_hit"`
	ResolvedScope       *ResolvedSettings   `json:"resolved_scope"`
	Tier1Results        []SourcingCandidate `json:"tier1_results"`
	Tier2Results        []SourcingCandidate `json:"tier2_results"`
	Tier3Results        []SourcingCandidate `json:"tier3_results"`
	Accepted            []SourcingCandidate `json:"accepted"`
	Filtered            []FilteredCandidate `json:"filtered"`
	UndeliverableCount  int                 `json:"undeliverable_count"`
	DeliveryUnavailable bool                `json:"delivery_unavailable"`
	Timings             TierTimings         `json:"timings"`
	SearchedAt          time.Time           `json:"searched_at"`
}
