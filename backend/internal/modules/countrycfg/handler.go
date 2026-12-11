package countrycfg

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

type Handler struct{ db *gorm.DB }

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

// Register mounts public, cacheable, non-secret config routes.
func (h *Handler) Register(r chi.Router) {
	r.Get("/config/countries", h.ListCountries)
	r.Get("/config/country-detect", h.DetectCountry)
	r.Get("/config/allergens", h.ListAllergens)
	r.Get("/geo/resolve", h.GetGeoResolve)
	r.Get("/geo/postcode/search", h.SearchPostcode)
	r.Get("/services/tree", h.GetServicesTree)
}

// countryOut is the public shape of a country row. Clients should use these
// fields — not their own hardcoded currency/phone/distance tables — to render
// prices, phone inputs, and map defaults for whichever country is active.
type countryOut struct {
	ID               string          `json:"id"`
	Code             string          `json:"code"`
	Name             string          `json:"name"`
	Currency         string          `json:"currency"`
	CurrencyCode     string          `json:"currency_code"`
	CurrencySymbol   string          `json:"currency_symbol"`
	CurrencyDecimals int             `json:"currency_decimals"`
	PhoneCode        string          `json:"phone_code"`
	DistanceUnit     string          `json:"distance_unit"`
	TaxRules         json.RawMessage `json:"tax_rules,omitempty"`
	DefaultLat       *float64        `json:"default_lat,omitempty"`
	DefaultLng       *float64        `json:"default_lng,omitempty"`
	DefaultLocale    string          `json:"default_locale"`
	Timezone         string          `json:"timezone"`
	OperatingStatus  string          `json:"operating_status"`
	Config           json.RawMessage `json:"config"`
}

func (h *Handler) ListCountries(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ID               string   `gorm:"column:id"`
		Code             string   `gorm:"column:code"`
		Name             string   `gorm:"column:name"`
		Currency         string   `gorm:"column:currency"`
		CurrencyCode     string   `gorm:"column:currency_code"`
		CurrencySymbol   string   `gorm:"column:currency_symbol"`
		CurrencyDecimals int      `gorm:"column:currency_decimals"`
		PhoneCode        string   `gorm:"column:phone_code"`
		DistanceUnit     string   `gorm:"column:distance_unit"`
		TaxRules         string   `gorm:"column:tax_rules"`
		DefaultLat       *float64 `gorm:"column:default_lat"`
		DefaultLng       *float64 `gorm:"column:default_lng"`
		DefaultLocale    string   `gorm:"column:default_locale"`
		Timezone         string   `gorm:"column:timezone"`
		OperatingStatus  string   `gorm:"column:operating_status"`
		Config           string   `gorm:"column:config"`
	}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT id, code, name, currency,
		       COALESCE(currency_code, currency) AS currency_code,
		       COALESCE(currency_symbol, '') AS currency_symbol,
		       COALESCE(currency_decimals, 2) AS currency_decimals,
		       COALESCE(phone_code, '') AS phone_code,
		       COALESCE(distance_unit, 'km') AS distance_unit,
		       COALESCE(tax_rules, '{}'::jsonb)::text AS tax_rules,
		       default_lat, default_lng,
		       COALESCE(default_locale,'en') AS default_locale,
		       COALESCE(timezone,'UTC') AS timezone,
		       COALESCE(operating_status,'live') AS operating_status,
		       COALESCE(config,'{}'::jsonb)::text AS config
		FROM countries WHERE is_active = true AND deleted_at IS NULL ORDER BY name ASC`).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "could not load countries")
		return
	}
	out := make([]countryOut, 0, len(rows))
	for _, c := range rows {
		out = append(out, countryOut{
			ID:   c.ID,
			Code: c.Code, Name: c.Name, Currency: c.Currency,
			CurrencyCode: c.CurrencyCode, CurrencySymbol: c.CurrencySymbol,
			CurrencyDecimals: c.CurrencyDecimals,
			PhoneCode: c.PhoneCode, DistanceUnit: c.DistanceUnit,
			TaxRules:        json.RawMessage(c.TaxRules),
			DefaultLat:      c.DefaultLat,
			DefaultLng:      c.DefaultLng,
			DefaultLocale:   c.DefaultLocale, Timezone: c.Timezone,
			OperatingStatus: c.OperatingStatus,
			Config:          json.RawMessage(c.Config),
		})
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	response.Success(w, http.StatusOK, "Countries", out)
}

func (h *Handler) ListAllergens(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		Code    string `json:"code" gorm:"column:code"`
		NameEn  string `json:"name_en" gorm:"column:name_en"`
		NameBn  string `json:"name_bn" gorm:"column:name_bn"`
		UKMajor bool   `json:"uk_major" gorm:"column:uk_major"`
	}
	if err := h.db.WithContext(r.Context()).Raw(
		`SELECT code, name_en, name_bn, uk_major FROM allergen_catalog ORDER BY sort_order, code`).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "could not load allergens")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	response.Success(w, http.StatusOK, "Allergens", rows)
}

// DetectCountry returns the best-guess country for the caller's IP.
// Response: { country_code: string, source: "ip"|"fallback", ip?: string }
// The fallback is always the DB's own default active country (lowest `code`
// among is_active=true rows) — never a hardcoded market.
func (h *Handler) DetectCountry(w http.ResponseWriter, r *http.Request) {
	ip := middleware.ExtractClientIP(r)
	cc := ResolveCountry(r.Context(), ip, h.activeCountryCodes(r.Context()))
	source := "ip"
	if cc == "" {
		cc = h.defaultActiveCountryCode(r.Context())
		source = "fallback"
	}
	w.Header().Set("Cache-Control", "private, max-age=60")
	response.Success(w, http.StatusOK, "Country detected", map[string]any{
		"country_code": cc,
		"source":       source,
	})
}

// activeCountryCodes lists the ISO codes IP geolocation may resolve to —
// i.e. every currently-active country, loaded fresh each call (cheap single
// indexed query) rather than a hardcoded {BD,GB,US} set.
func (h *Handler) activeCountryCodes(ctx context.Context) map[string]bool {
	var codes []string
	out := make(map[string]bool)
	if h.db == nil {
		return out
	}
	if err := h.db.WithContext(ctx).Table("countries").Where("is_active = true AND deleted_at IS NULL").Pluck("code", &codes).Error; err != nil {
		return out
	}
	for _, c := range codes {
		out[strings.ToUpper(c)] = true
	}
	return out
}

// defaultActiveCountryCode is the DB's own default market (lowest `code`
// among active countries), used whenever IP geolocation can't resolve one.
func (h *Handler) defaultActiveCountryCode(ctx context.Context) string {
	if h.db == nil {
		return ""
	}
	var code string
	if err := h.db.WithContext(ctx).Table("countries").
		Where("is_active = true AND deleted_at IS NULL").Order("code").Limit(1).Pluck("code", &code).Error; err != nil {
		return ""
	}
	return code
}
