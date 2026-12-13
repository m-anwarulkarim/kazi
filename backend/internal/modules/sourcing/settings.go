package sourcing

import (
	"context"
	"encoding/json"
	"math"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// NormalizeDomain strips schemes, www., paths, and whitespace from a URL or domain string.
func NormalizeDomain(raw string) string {
	s := strings.TrimSpace(strings.ToLower(raw))
	if s == "" {
		return ""
	}
	if strings.Contains(s, "://") {
		if u, err := url.Parse(s); err == nil && u.Hostname() != "" {
			s = strings.ToLower(u.Hostname())
		}
	}
	s = strings.TrimPrefix(s, "www.")
	if idx := strings.IndexAny(s, "/?#:"); idx >= 0 {
		s = s[:idx]
	}
	return strings.Trim(s, ". ")
}

func domainMatchesRule(host, rule string) bool {
	h := NormalizeDomain(host)
	r := NormalizeDomain(rule)
	if h == "" || r == "" {
		return false
	}
	return h == r || strings.HasSuffix(h, "."+r)
}

// CheckDomainPolicy evaluates Blacklist (always wins) and Whitelist (enforced when non-empty).
// Returns (allowed, stage, reason).
func CheckDomainPolicy(rawURLOrHost string, allowedDomains, blockedDomains []string) (bool, string, string) {
	host := NormalizeDomain(rawURLOrHost)
	if host == "" {
		return false, "domain_blacklist", "Invalid or empty domain"
	}
	for _, b := range blockedDomains {
		if domainMatchesRule(host, b) {
			return false, "domain_blacklist", "Blocked by domain blacklist (" + NormalizeDomain(b) + ")"
		}
	}
	if len(allowedDomains) > 0 {
		for _, a := range allowedDomains {
			if domainMatchesRule(host, a) {
				return true, "", ""
			}
		}
		return false, "domain_whitelist", "Domain " + host + " is not in the allowed whitelist"
	}
	return true, "", ""
}

// DefaultGlobalSettings returns safe fallback defaults if no DB row exists.
func DefaultGlobalSettings() *ResolvedSettings {
	return &ResolvedSettings{
		ScopeType:                  "global",
		ScopeLabel:                 "Global Default",
		SettingsCurrency:           "BDT",
		AllowedDomains:             []string{},
		BlockedDomains:             []string{},
		CommissionType:             "percentage",
		CommissionPct:              10.0,
		CommissionTiers:            []CommissionTier{},
		InboundShippingBuffer:      5000,
		LastMileDeliveryFee:        6000,
		CustomerAdvancePct:         30.0,
		MerchantMaxMarkupPct:       25.0,
		MerchantImportApprovalMode: "admin_review",
	}
}

type settingsScanRow struct {
	ID                         uuid.UUID  `gorm:"column:id"`
	ScopeType                  string     `gorm:"column:scope_type"`
	ScopeID                    *uuid.UUID `gorm:"column:scope_id"`
	ScopeLabel                 string     `gorm:"column:scope_label"`
	SettingsCurrency           string     `gorm:"column:settings_currency"`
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
}

func (r settingsScanRow) toResolved() *ResolvedSettings {
	var allowed, blocked []string
	var tiers []CommissionTier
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
		tiers = []CommissionTier{}
	}
	settingsCur := strings.ToUpper(strings.TrimSpace(r.SettingsCurrency))
	if settingsCur == "" {
		settingsCur = "BDT"
	}
	return &ResolvedSettings{
		ID:                         r.ID,
		ScopeType:                  r.ScopeType,
		ScopeID:                    r.ScopeID,
		ScopeLabel:                 r.ScopeLabel,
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
	}
}

// ResolveEffectiveSettings cascades merchant -> zone -> country -> global.
func ResolveEffectiveSettings(ctx context.Context, db *gorm.DB, merchantID, zoneID, countryID *uuid.UUID) (*ResolvedSettings, error) {
	if db == nil {
		return DefaultGlobalSettings(), nil
	}

	// If merchantID is set, derive its zone_id & country_id as cascade fallbacks.
	if merchantID != nil && *merchantID != uuid.Nil {
		var mRow struct {
			ZoneID    *uuid.UUID `gorm:"column:zone_id"`
			CountryID *uuid.UUID `gorm:"column:country_id"`
		}
		if err := db.WithContext(ctx).Raw(`SELECT zone_id, country_id FROM merchants WHERE id = ? AND deleted_at IS NULL LIMIT 1`, *merchantID).Scan(&mRow).Error; err == nil {
			if zoneID == nil && mRow.ZoneID != nil {
				zoneID = mRow.ZoneID
			}
			if countryID == nil && mRow.CountryID != nil {
				countryID = mRow.CountryID
			}
		}
	}
	// If zoneID is set and countryID is still nil, derive country_id from zone.
	if zoneID != nil && *zoneID != uuid.Nil && (countryID == nil || *countryID == uuid.Nil) {
		var zcStr string
		if err := db.WithContext(ctx).Raw(`SELECT country_id FROM zones WHERE id = ? LIMIT 1`, *zoneID).Scan(&zcStr).Error; err == nil {
			if zc, parseErr := uuid.Parse(strings.TrimSpace(zcStr)); parseErr == nil && zc != uuid.Nil {
				countryID = &zc
			}
		}
	}

	type candidateScope struct {
		scopeType string
		scopeID   *uuid.UUID
	}
	order := make([]candidateScope, 0, 4)
	if merchantID != nil && *merchantID != uuid.Nil {
		order = append(order, candidateScope{"merchant", merchantID})
	}
	if zoneID != nil && *zoneID != uuid.Nil {
		order = append(order, candidateScope{"zone", zoneID})
	}
	if countryID != nil && *countryID != uuid.Nil {
		order = append(order, candidateScope{"country", countryID})
	}
	order = append(order, candidateScope{"global", nil})

	const baseSQL = `
		SELECT
			s.id, s.scope_type, s.scope_id,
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
			s.customer_sourcing_enabled, s.merchant_import_enabled,
			s.tier2_partner_apis_enabled, s.tier3_web_search_enabled,
			s.allowed_domains, s.blocked_domains,
			s.commission_type, s.commission_fixed, s.commission_pct, s.commission_tiers,
			s.inbound_shipping_buffer, s.last_mile_delivery_fee, s.customer_advance_pct,
			s.merchant_max_markup_pct, s.merchant_import_approval_mode
		FROM sourcing_settings s
		LEFT JOIN countries c ON s.scope_type = 'country' AND s.scope_id = c.id
		LEFT JOIN zones z ON s.scope_type = 'zone' AND s.scope_id = z.id
		LEFT JOIN countries cz ON cz.id = z.country_id
		LEFT JOIN merchants m ON s.scope_type = 'merchant' AND s.scope_id = m.id
		LEFT JOIN countries cm ON cm.id = m.country_id
	`

	for _, sc := range order {
		var row settingsScanRow
		var err error
		if sc.scopeType == "global" {
			err = db.WithContext(ctx).Raw(baseSQL + ` WHERE s.scope_type = 'global' AND s.scope_id IS NULL LIMIT 1`).Scan(&row).Error
		} else {
			err = db.WithContext(ctx).Raw(baseSQL+` WHERE s.scope_type = ? AND s.scope_id = ? LIMIT 1`, sc.scopeType, *sc.scopeID).Scan(&row).Error
		}
		if err == nil && row.ID != uuid.Nil {
			return row.toResolved(), nil
		}
	}
	return DefaultGlobalSettings(), nil
}

// FXRates maps uppercase ISO currency code -> rate_from_bdt (e.g., BDT=1.0, USD=0.0084, GBP=0.0066).
type FXRates map[string]float64

// LoadFXRates loads active currency_rates from delivery_db with safe seed fallbacks.
func LoadFXRates(ctx context.Context, db *gorm.DB) FXRates {
	rates := FXRates{
		"BDT": 1.0,
		"USD": 0.0084,
		"GBP": 0.0066,
		"EUR": 0.0077,
		"AED": 0.0308,
		"SAR": 0.0315,
	}
	if db == nil {
		return rates
	}
	var rows []struct {
		Currency    string  `gorm:"column:currency"`
		RateFromBDT float64 `gorm:"column:rate_from_bdt"`
	}
	if err := db.WithContext(ctx).Raw(`SELECT UPPER(currency) AS currency, rate_from_bdt FROM currency_rates WHERE is_active = true`).Scan(&rows).Error; err == nil {
		for _, rw := range rows {
			if rw.Currency != "" && rw.RateFromBDT > 0 {
				rates[rw.Currency] = rw.RateFromBDT
			}
		}
	}
	return rates
}

// ConvertMinor converts an amount in minor units from srcCurrency to targetCurrency using rate_from_bdt.
// Returns (convertedMinor, effectiveFXRate).
func ConvertMinor(amountMinor int64, srcCurrency, targetCurrency string, rates FXRates) (int64, float64) {
	src := strings.ToUpper(strings.TrimSpace(srcCurrency))
	dst := strings.ToUpper(strings.TrimSpace(targetCurrency))
	if src == "" {
		src = dst
	}
	if dst == "" {
		dst = "BDT"
	}
	if src == dst || amountMinor <= 0 {
		return amountMinor, 1.0
	}
	srcRate := rates[src]
	dstRate := rates[dst]
	if srcRate <= 0 || dstRate <= 0 {
		return amountMinor, 1.0
	}
	// amount in BDT = amount / srcRate; amount in dst = (amount / srcRate) * dstRate
	fx := dstRate / srcRate
	converted := int64(math.Round(float64(amountMinor) * fx))
	return converted, math.Round(fx*10000) / 10000
}
