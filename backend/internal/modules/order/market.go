package order

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/modules/countrycfg"
	"gorm.io/gorm"
)

// market is the country a merchant sells in: it decides currency, VAT, fees and which payment methods are allowed.
// Orders never mix markets: the whole order is priced and paid in the merchant's currency.
type market struct {
	Code                        string
	Currency                    string
	TaxInclusive                *bool    // nil => use the global admin setting (legacy primary-market behaviour)
	VATPercent                  *float64 // nil => use the global admin setting (legacy primary-market behaviour)
	TaxDefaultPct               *float64 // fallback tax rate when TaxInclusive is false and VATPercent is nil
	Methods                     []string // empty => no per-country restriction
	LocalPaymentMethods         []string
	InternationalPaymentMethods []string
	DeliveryFeeMinor            *int64 // from countries.config.delivery_fee_minor; nil => use the built-in default band
	ServiceFeeMinor             *int64
	PriorityFeeMinor            *int64
	MinOrderMinor               *int64 // from countries.config.min_order_minor; nil => use the built-in default band
	MaxTipMinor                 *int64 // from countries.config.max_tip_minor; nil => use the built-in default cap
	DistanceUnit                string // countries.distance_unit: "km" or "miles"; empty => treat as "km"
}

// distanceUnitOrDefault returns m.DistanceUnit, defaulting to "km" when unset.
func (m market) distanceUnitOrDefault() string {
	if m.DistanceUnit == "" {
		return "km"
	}
	return m.DistanceUnit
}

// milesToKm converts a mile-denominated radius into the km unit distanceKm()/deliveryRangeInfo() work in.
func milesToKm(miles float64) float64 { return miles * 1.60934 }

// defaultMarket is the last-resort fallback used only when the countries table
// itself can't be reached at all (fresh/unmigrated DB, connection outage) — a
// degrade-gracefully safety net, not a business rule that every order is
// Bangladeshi. Everywhere else, the merchant's actual country row drives Code
// and Currency (see merchantMarket below).
var defaultMarket = market{Code: "BD", Currency: "BDT"}

// ── Primary-market cache ──────────────────────────────────────────────────────
// A handful of legacy admin settings (min_order_bdt, max_cod_limit_bdt,
// priority_fee_bdt, and the per-method *_min_amount/*_max_amount keys) were
// written when BD was the only market and are still keyed that way in the
// settings table. Rather than hardcode "this market's code is BD", we resolve
// which country those settings actually apply to as "the DB's own default
// active country" (lowest `code` among is_active=true rows) — the same rule
// middleware.GeoContextMiddleware uses — so the day a new primary market is
// configured, this follows automatically instead of silently staying on BD.
const primaryMarketCacheTTL = 5 * time.Minute

var primaryMarketCache = struct {
	sync.RWMutex
	code     string
	loadedAt time.Time
}{}

func primaryMarketCode(ctx context.Context, db *gorm.DB) string {
	primaryMarketCache.RLock()
	code, loadedAt := primaryMarketCache.code, primaryMarketCache.loadedAt
	primaryMarketCache.RUnlock()
	if code != "" && time.Since(loadedAt) < primaryMarketCacheTTL {
		return code
	}
	if db == nil {
		return "BD"
	}
	var fresh string
	if err := db.WithContext(ctx).Table("countries").
		Where("is_active = true AND deleted_at IS NULL").Order("code").Limit(1).Pluck("code", &fresh).Error; err != nil || fresh == "" {
		if code != "" {
			return code // serve the stale value rather than nothing on a transient DB error
		}
		return "BD"
	}
	primaryMarketCache.Lock()
	primaryMarketCache.code, primaryMarketCache.loadedAt = fresh, time.Now()
	primaryMarketCache.Unlock()
	return fresh
}

// merchantMarket resolves the merchant's country. Any lookup problem falls back to BD/BDT so existing
// behaviour is unchanged when the country tables are not populated.
func (s *orderService) merchantMarket(ctx context.Context, merchantID uuid.UUID) market {
	if s.db == nil || merchantID == uuid.Nil {
		return defaultMarket
	}
	var row struct {
		Code         string `gorm:"column:code"`
		Currency     string `gorm:"column:currency"`
		Config       string `gorm:"column:config"`
		DistanceUnit string `gorm:"column:distance_unit"`
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT c.code, c.currency, COALESCE(c.config, '{}'::jsonb)::text AS config,
		       COALESCE(c.distance_unit, 'km') AS distance_unit
		FROM merchants m JOIN countries c ON c.id = m.country_id
		WHERE m.id = ? LIMIT 1`, merchantID).Scan(&row).Error; err != nil || row.Code == "" {
		return defaultMarket
	}
	return marketFrom(row.Code, row.Currency, row.Config, row.DistanceUnit)
}

func marketFrom(code, currency, configJSON, distanceUnit string) market {
	m := market{
		Code:         strings.ToUpper(strings.TrimSpace(code)),
		Currency:     strings.ToUpper(strings.TrimSpace(currency)),
		DistanceUnit: strings.ToLower(strings.TrimSpace(distanceUnit)),
	}
	if m.Code == "" || m.Currency == "" {
		return defaultMarket
	}
	var cfg struct {
		PricesIncludeTax            *bool    `json:"prices_include_tax"`
		VATPercent                  *float64 `json:"vat_percent"`
		TaxDefaultPct               *float64 `json:"tax_default_pct"`
		PaymentMethods              []string `json:"payment_methods"`
		LocalPaymentMethods         []string `json:"local_payment_methods"`
		InternationalPaymentMethods []string `json:"international_payment_methods"`
		DeliveryFeeMinor            *int64   `json:"delivery_fee_minor"`
		ServiceFeeMinor             *int64   `json:"service_fee_minor"`
		PriorityFeeMinor            *int64   `json:"priority_fee_minor"`
		MinOrderMinor               *int64   `json:"min_order_minor"`
		MaxTipMinor                 *int64   `json:"max_tip_minor"`
	}
	if json.Unmarshal([]byte(configJSON), &cfg) == nil {
		m.TaxInclusive = cfg.PricesIncludeTax
		m.VATPercent = cfg.VATPercent
		m.TaxDefaultPct = cfg.TaxDefaultPct
		m.DeliveryFeeMinor = cfg.DeliveryFeeMinor
		m.ServiceFeeMinor = cfg.ServiceFeeMinor
		m.PriorityFeeMinor = cfg.PriorityFeeMinor
		m.MinOrderMinor = cfg.MinOrderMinor
		m.MaxTipMinor = cfg.MaxTipMinor
		for _, pm := range cfg.PaymentMethods {
			m.Methods = append(m.Methods, strings.ToLower(strings.TrimSpace(pm)))
		}
		for _, pm := range cfg.LocalPaymentMethods {
			m.LocalPaymentMethods = append(m.LocalPaymentMethods, strings.ToLower(strings.TrimSpace(pm)))
		}
		for _, pm := range cfg.InternationalPaymentMethods {
			m.InternationalPaymentMethods = append(m.InternationalPaymentMethods, strings.ToLower(strings.TrimSpace(pm)))
		}

		// Ensure m.Methods is a union of all allowed methods (flat, local, international)
		methodSet := make(map[string]bool)
		for _, pm := range m.Methods {
			methodSet[pm] = true
		}
		for _, pm := range m.LocalPaymentMethods {
			if !methodSet[pm] {
				m.Methods = append(m.Methods, pm)
				methodSet[pm] = true
			}
		}
		for _, pm := range m.InternationalPaymentMethods {
			if !methodSet[pm] {
				m.Methods = append(m.Methods, pm)
				methodSet[pm] = true
			}
		}
	}
	return m
}

// isPrimaryMarket reports whether m is the platform's primary market — the
// legacy admin settings (min_order_bdt, max_cod_limit_bdt, priority_fee_bdt,
// per-method min/max amounts) only ever applied to that one market and still
// use its historical naming. The primary market is resolved from the DB (the
// default active country), never hardcoded, so this follows the data instead
// of assuming Bangladesh forever.
func (m market) isPrimaryMarket(ctx context.Context, db *gorm.DB) bool {
	return m.Code == "" || m.Code == primaryMarketCode(ctx, db)
}

func (m market) taxInclusive(global bool) bool {
	if m.TaxInclusive != nil {
		return *m.TaxInclusive
	}
	return global
}

func (m market) vatPercent(global float64) float64 {
	if m.VATPercent != nil {
		return *m.VATPercent
	}
	if m.TaxDefaultPct != nil {
		return *m.TaxDefaultPct
	}
	return global
}

// legacyFeeBandsMinor is the pre-config-column fee schedule for the markets we
// already operate in, kept only as the last-resort default for a country row
// whose config hasn't been given its own delivery_fee_minor/service_fee_minor/
// priority_fee_minor yet. Once a country's config sets those keys (see
// countries.config, countries migration 000138+), that overrides this table
// entirely — new markets need no Go change at all, just config.
var legacyFeeBandsMinor = map[string][3]int64{
	"GB": {299, 99, 199},
	"US": {399, 149, 249},
}

// defaultFeesMinor returns the country's configured delivery/service/priority
// fees (countries.config.{delivery,service,priority}_fee_minor) when set,
// falling back to legacyFeeBandsMinor for a known market and a single generic
// band for anything else.
func (m market) defaultFeesMinor() (delivery int64, service int64, priority int64) {
	delivery, service, priority = 3000, 500, 2500
	if band, ok := legacyFeeBandsMinor[m.Code]; ok {
		delivery, service, priority = band[0], band[1], band[2]
	}
	if m.DeliveryFeeMinor != nil {
		delivery = *m.DeliveryFeeMinor
	}
	if m.ServiceFeeMinor != nil {
		service = *m.ServiceFeeMinor
	}
	if m.PriorityFeeMinor != nil {
		priority = *m.PriorityFeeMinor
	}
	return
}

// defaultMinOrderMinor returns the country's configured minimum order amount
// (countries.config.min_order_minor) when set. Absent that, every market
// other than the primary one keeps the pre-existing 500-minor-unit default
// (legacy GB/US behaviour); the primary market's own minimum instead comes
// from the "order-settings"/min_order_bdt admin setting at the call site in
// quote.go, matching its pre-refactor behaviour.
func (m market) defaultMinOrderMinor(ctx context.Context, db *gorm.DB) int64 {
	if m.MinOrderMinor != nil {
		return *m.MinOrderMinor
	}
	if m.isPrimaryMarket(ctx, db) {
		return 10000
	}
	return 500
}

// maxTipMinor returns the country's configured tip cap
// (countries.config.max_tip_minor) when set, or the built-in default cap —
// the DB-driven replacement for the old package-level maxTipBDT constant.
func (m market) maxTipMinor() int64 {
	if m.MaxTipMinor != nil {
		return *m.MaxTipMinor
	}
	return 500000 // 5000.00 in the market's own currency, matching the old maxTipBDT=5000.0 cap
}

func (m market) formatDisplayMinor(minor int64) string {
	if minor%100 == 0 {
		return fmt.Sprintf("%s%d", countrycfg.Symbol(m.Currency), minor/100)
	}
	return countrycfg.FormatMinor(minor, m.Currency)
}

// methodAllowed reports whether the country allows the payment method (no restriction when the list is empty).
func (m market) methodAllowed(method string) bool {
	if len(m.Methods) == 0 {
		return true
	}
	for _, x := range m.Methods {
		if x == method {
			return true
		}
	}
	return false
}

func (m market) methodError(method string) error {
	return fmt.Errorf("Payment method %q is not available in %s", method, m.Code)
}
