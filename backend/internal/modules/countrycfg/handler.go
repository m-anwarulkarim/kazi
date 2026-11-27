package countrycfg

import (
	"encoding/json"
	"net/http"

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
}

type countryOut struct {
	Code          string          `json:"code"`
	Name          string          `json:"name"`
	Currency      string          `json:"currency"`
	DefaultLocale string          `json:"default_locale"`
	Timezone      string          `json:"timezone"`
	Config        json.RawMessage `json:"config"`
}

func (h *Handler) ListCountries(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		Code          string `gorm:"column:code"`
		Name          string `gorm:"column:name"`
		Currency      string `gorm:"column:currency"`
		DefaultLocale string `gorm:"column:default_locale"`
		Timezone      string `gorm:"column:timezone"`
		Config        string `gorm:"column:config"`
	}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT code, name, currency, COALESCE(default_locale,'en') AS default_locale,
		       COALESCE(timezone,'UTC') AS timezone, COALESCE(config,'{}'::jsonb)::text AS config
		FROM countries WHERE is_active = true ORDER BY code`).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "could not load countries")
		return
	}
	out := make([]countryOut, 0, len(rows))
	for _, c := range rows {
		out = append(out, countryOut{c.Code, c.Name, c.Currency, c.DefaultLocale, c.Timezone, json.RawMessage(c.Config)})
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
// Response: { country_code: "BD"|"GB"|"US", source: "ip"|"fallback", ip?: string }
func (h *Handler) DetectCountry(w http.ResponseWriter, r *http.Request) {
	ip := middleware.ExtractClientIP(r)
	cc := ResolveCountry(r.Context(), ip)
	source := "ip"
	if cc == "" {
		cc = "BD"
		source = "fallback"
	}
	w.Header().Set("Cache-Control", "private, max-age=60")
	response.Success(w, http.StatusOK, "Country detected", map[string]any{
		"country_code": cc,
		"source":       source,
	})
}
