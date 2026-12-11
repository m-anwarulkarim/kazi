package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

var (
	countryCodePattern  = regexp.MustCompile(`^[A-Z]{2}$`)
	currencyCodePattern = regexp.MustCompile(`^[A-Z]{3}$`)
	phoneCodePattern    = regexp.MustCompile(`^\+\d{1,4}$`)
)

// validateCountryInput applies the shared format checks for country create/update
// payloads and returns a client-facing error message, or "" if everything that was
// provided is well-formed. Empty optional fields are left for the caller's own
// required-field checks (CreateCountry requires code+name; UpdateCountry is a
// partial PATCH-like update where blank fields are simply left untouched).
func validateCountryInput(in countryInput, codeRequired bool) string {
	code := strings.ToUpper(strings.TrimSpace(in.Code))
	if code != "" && !countryCodePattern.MatchString(code) {
		return "code must be exactly 2 uppercase letters (ISO-3166-1 alpha-2), e.g. BD"
	}
	if codeRequired && code == "" {
		return "code is required"
	}
	if cur := strings.ToUpper(strings.TrimSpace(in.CurrencyCode)); cur != "" && !currencyCodePattern.MatchString(cur) {
		return "currency_code must be exactly 3 uppercase letters (ISO-4217), e.g. BDT"
	}
	if phone := strings.TrimSpace(in.PhoneCode); phone != "" && !phoneCodePattern.MatchString(phone) {
		return "phone_code must look like +880 (a '+' followed by 1-4 digits)"
	}
	if len(in.TaxRules) > 0 {
		var taxRules struct {
			VatPct *float64 `json:"vat_pct"`
		}
		if err := json.Unmarshal(in.TaxRules, &taxRules); err == nil && taxRules.VatPct != nil {
			if *taxRules.VatPct < 0 || *taxRules.VatPct > 100 {
				return "tax_rules.vat_pct must be between 0 and 100"
			}
		}
	}
	if op := strings.TrimSpace(in.OperatingStatus); op != "" && op != "live" && op != "soft_launch" && op != "paused" {
		return "operating_status must be one of: live, soft_launch, paused"
	}
	if in.CurrencyDecimals != nil && *in.CurrencyDecimals != 0 && *in.CurrencyDecimals != 2 {
		return "currency_decimals must be 0 or 2"
	}
	return ""
}

// CountriesHandler serves the Super Admin "/admin/countries" CRUD endpoints —
// the single place new markets are added/edited/toggled. Every write
// invalidates the shared GeoContextMiddleware cache so the change is visible
// to the rest of the platform within the same request cycle, not after
// geoCacheTTL expires.
type CountriesHandler struct {
	db  *gorm.DB
	rdb *redis.Client
}

func NewCountriesHandler(db *gorm.DB, rdb *redis.Client) *CountriesHandler {
	return &CountriesHandler{db: db, rdb: rdb}
}

func (h *CountriesHandler) RegisterAdminRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Use(middleware.RequireRole("admin", "super_admin"))
		p.Use(middleware.RequireAdminPermission(h.db, h.rdb, "platform.view"))

		p.Get("/countries", h.ListCountries)
		p.With(middleware.RequireAdminPermission(h.db, h.rdb, "platform.create")).Post("/countries", h.CreateCountry)
		p.With(middleware.RequireAdminPermission(h.db, h.rdb, "platform.edit")).Put("/countries/{id}", h.UpdateCountry)
		p.With(middleware.RequireAdminPermission(h.db, h.rdb, "platform.edit")).Patch("/countries/{id}/toggle", h.ToggleCountry)
		p.With(middleware.RequireAdminPermission(h.db, h.rdb, "platform.delete")).Delete("/countries/{id}", h.DeleteCountry)
	})
}

// adminCountryOut is the admin-panel shape of a country row — a superset of
// countrycfg's public countryOut (adds timestamps; still every field a client
// needs to render without its own hardcoded tables).
type adminCountryOut struct {
	ID               string          `json:"id"`
	Code             string          `json:"code"`
	Name             string          `json:"name"`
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
	IsActive         bool            `json:"is_active"`
	OperatingStatus  string          `json:"operating_status"`
	Config           json.RawMessage `json:"config,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

type countryRow struct {
	ID               string    `gorm:"column:id"`
	Code             string    `gorm:"column:code"`
	Name             string    `gorm:"column:name"`
	CurrencyCode     string    `gorm:"column:currency_code"`
	CurrencySymbol   string    `gorm:"column:currency_symbol"`
	CurrencyDecimals int       `gorm:"column:currency_decimals"`
	PhoneCode        string    `gorm:"column:phone_code"`
	DistanceUnit     string    `gorm:"column:distance_unit"`
	TaxRules         string    `gorm:"column:tax_rules"`
	DefaultLat       *float64  `gorm:"column:default_lat"`
	DefaultLng       *float64  `gorm:"column:default_lng"`
	DefaultLocale    string    `gorm:"column:default_locale"`
	Timezone         string    `gorm:"column:timezone"`
	IsActive         bool      `gorm:"column:is_active"`
	OperatingStatus  string    `gorm:"column:operating_status"`
	Config           string    `gorm:"column:config"`
	CreatedAt        time.Time `gorm:"column:created_at"`
	UpdatedAt        time.Time `gorm:"column:updated_at"`
}

func toAdminCountryOut(c countryRow) adminCountryOut {
	op := c.OperatingStatus
	if op == "" {
		op = "live"
	}
	return adminCountryOut{
		ID: c.ID, Code: c.Code, Name: c.Name,
		CurrencyCode: c.CurrencyCode, CurrencySymbol: c.CurrencySymbol,
		CurrencyDecimals: c.CurrencyDecimals,
		PhoneCode: c.PhoneCode, DistanceUnit: c.DistanceUnit,
		TaxRules:      json.RawMessage(c.TaxRules),
		DefaultLat:    c.DefaultLat,
		DefaultLng:    c.DefaultLng,
		DefaultLocale: c.DefaultLocale, Timezone: c.Timezone,
		IsActive: c.IsActive, OperatingStatus: op, Config: json.RawMessage(c.Config),
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}

const countryListQuery = `
	SELECT id, code, name,
	       COALESCE(currency_code, currency) AS currency_code,
	       COALESCE(currency_symbol, '') AS currency_symbol,
	       COALESCE(currency_decimals, 2) AS currency_decimals,
	       COALESCE(phone_code, '') AS phone_code,
	       COALESCE(distance_unit, 'km') AS distance_unit,
	       COALESCE(tax_rules, '{}'::jsonb)::text AS tax_rules,
	       default_lat, default_lng,
	       COALESCE(default_locale, 'en') AS default_locale,
	       COALESCE(timezone, 'UTC') AS timezone,
	       is_active,
	       COALESCE(operating_status, 'live') AS operating_status,
	       COALESCE(config, '{}'::jsonb)::text AS config,
	       created_at, updated_at
	FROM countries`

// ListCountries returns every country — including inactive ones, unlike the
// public /config/countries endpoint — so the admin panel can re-enable a
// paused market.
func (h *CountriesHandler) ListCountries(w http.ResponseWriter, r *http.Request) {
	var rows []countryRow
	if err := h.db.WithContext(r.Context()).Raw(countryListQuery + ` WHERE deleted_at IS NULL ORDER BY is_active DESC, name ASC`).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "could not load countries")
		return
	}
	out := make([]adminCountryOut, 0, len(rows))
	for _, c := range rows {
		out = append(out, toAdminCountryOut(c))
	}
	response.Success(w, http.StatusOK, "Countries", out)
}

type countryInput struct {
	Code             string          `json:"code"`
	Name             string          `json:"name"`
	CurrencyCode     string          `json:"currency_code"`
	CurrencySymbol   string          `json:"currency_symbol"`
	CurrencyDecimals *int            `json:"currency_decimals"`
	PhoneCode        string          `json:"phone_code"`
	DistanceUnit     string          `json:"distance_unit"`
	TaxRules         json.RawMessage `json:"tax_rules"`
	DefaultLat       *float64        `json:"default_lat"`
	DefaultLng       *float64        `json:"default_lng"`
	DefaultLocale    string          `json:"default_locale"`
	Timezone         string          `json:"timezone"`
	IsActive         *bool           `json:"is_active"`
	OperatingStatus  string          `json:"operating_status"`
	Config           json.RawMessage `json:"config"`
}

func (h *CountriesHandler) CreateCountry(w http.ResponseWriter, r *http.Request) {
	var in countryInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if msg := validateCountryInput(in, true); msg != "" {
		response.Error(w, http.StatusBadRequest, msg)
		return
	}
	code := strings.ToUpper(strings.TrimSpace(in.Code))
	name := strings.TrimSpace(in.Name)
	if name == "" {
		response.Error(w, http.StatusBadRequest, "name is required")
		return
	}
	distanceUnit := strings.TrimSpace(in.DistanceUnit)
	if distanceUnit != "miles" {
		distanceUnit = "km"
	}
	isActive := true
	if in.IsActive != nil {
		isActive = *in.IsActive
	}
	taxRules := in.TaxRules
	if len(taxRules) == 0 {
		taxRules = json.RawMessage(`{}`)
	}
	cfg := in.Config
	if len(cfg) == 0 {
		cfg = json.RawMessage(`{}`)
	}
	locale := strings.TrimSpace(in.DefaultLocale)
	if locale == "" {
		locale = "en"
	}
	tz := strings.TrimSpace(in.Timezone)
	if tz == "" {
		tz = "UTC"
	}

	opStatus := strings.TrimSpace(in.OperatingStatus)
	if opStatus == "" {
		opStatus = "live"
	}
	decimals := 2
	if in.CurrencyDecimals != nil {
		decimals = *in.CurrencyDecimals
	}

	id := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO countries (
			id, code, name, currency, currency_code, currency_symbol, currency_decimals, phone_code,
			distance_unit, tax_rules, default_lat, default_lng, default_locale,
			timezone, is_active, operating_status, config, created_at, updated_at
		) VALUES (
			?, ?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?, ?, ?, ?, ?, ?, ?::jsonb, now(), now()
		)`,
		id, code, name, strings.ToUpper(strings.TrimSpace(in.CurrencyCode)),
		strings.ToUpper(strings.TrimSpace(in.CurrencyCode)), strings.TrimSpace(in.CurrencySymbol),
		decimals, strings.TrimSpace(in.PhoneCode), distanceUnit, string(taxRules),
		in.DefaultLat, in.DefaultLng, locale, tz, isActive, opStatus, string(cfg),
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "could not create country: "+err.Error())
		return
	}

	if isActive {
		h.ensureDefaultCountryServices(r.Context(), id)
	}
	middleware.InvalidateGeoCache(r.Context(), h.rdb)

	var row countryRow
	_ = h.db.WithContext(r.Context()).Raw(countryListQuery+` WHERE id = ?`, id).Scan(&row).Error
	response.Success(w, http.StatusCreated, "Country created", toAdminCountryOut(row))
}

func (h *CountriesHandler) UpdateCountry(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid country ID")
		return
	}
	var in countryInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if msg := validateCountryInput(in, false); msg != "" {
		response.Error(w, http.StatusBadRequest, msg)
		return
	}

	updates := map[string]any{"updated_at": time.Now().UTC()}
	if code := strings.ToUpper(strings.TrimSpace(in.Code)); code != "" {
		updates["code"] = code
	}
	if name := strings.TrimSpace(in.Name); name != "" {
		updates["name"] = name
	}
	if cur := strings.ToUpper(strings.TrimSpace(in.CurrencyCode)); cur != "" {
		updates["currency_code"] = cur
		updates["currency"] = cur // legacy column kept in sync
	}
	if sym := strings.TrimSpace(in.CurrencySymbol); sym != "" {
		updates["currency_symbol"] = sym
	}
	if phone := strings.TrimSpace(in.PhoneCode); phone != "" {
		updates["phone_code"] = phone
	}
	if du := strings.TrimSpace(in.DistanceUnit); du == "km" || du == "miles" {
		updates["distance_unit"] = du
	}
	if len(in.TaxRules) > 0 {
		updates["tax_rules"] = gorm.Expr("?::jsonb", string(in.TaxRules))
	}
	if in.DefaultLat != nil {
		updates["default_lat"] = *in.DefaultLat
	}
	if in.DefaultLng != nil {
		updates["default_lng"] = *in.DefaultLng
	}
	if locale := strings.TrimSpace(in.DefaultLocale); locale != "" {
		updates["default_locale"] = locale
	}
	if tz := strings.TrimSpace(in.Timezone); tz != "" {
		updates["timezone"] = tz
	}
	if in.IsActive != nil {
		updates["is_active"] = *in.IsActive
	}
	if op := strings.TrimSpace(in.OperatingStatus); op != "" {
		updates["operating_status"] = op
	}
	if in.CurrencyDecimals != nil {
		updates["currency_decimals"] = *in.CurrencyDecimals
	}
	if len(in.Config) > 0 {
		updates["config"] = gorm.Expr("?::jsonb", string(in.Config))
	}

	res := h.db.WithContext(r.Context()).Table("countries").Where("id = ? AND deleted_at IS NULL", id).Updates(updates)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "could not update country: "+res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Country not found")
		return
	}

	var row countryRow
	_ = h.db.WithContext(r.Context()).Raw(countryListQuery+` WHERE id = ?`, id).Scan(&row).Error
	if row.IsActive {
		h.ensureDefaultCountryServices(r.Context(), id)
	}
	middleware.InvalidateGeoCache(r.Context(), h.rdb)
	response.Success(w, http.StatusOK, "Country updated", toAdminCountryOut(row))
}

// ToggleCountry flips is_active. Deactivating a country does not touch its
// zones, services, or merchants — it only removes it from the public
// /config/countries list (and therefore the storefront country switcher) and
// from GeoContextMiddleware's active-country fallback chain.
func (h *CountriesHandler) ToggleCountry(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid country ID")
		return
	}
	var body struct {
		IsActive *bool `json:"is_active"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	var res *gorm.DB
	if body.IsActive != nil {
		res = h.db.WithContext(r.Context()).Table("countries").Where("id = ? AND deleted_at IS NULL", id).
			Updates(map[string]any{"is_active": *body.IsActive, "updated_at": time.Now().UTC()})
	} else {
		res = h.db.WithContext(r.Context()).Exec(
			`UPDATE countries SET is_active = NOT is_active, updated_at = now() WHERE id = ? AND deleted_at IS NULL`, id)
	}
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Country not found")
		return
	}

	var row countryRow
	_ = h.db.WithContext(r.Context()).Raw(countryListQuery+` WHERE id = ?`, id).Scan(&row).Error
	if row.IsActive {
		h.ensureDefaultCountryServices(r.Context(), id)
	}
	middleware.InvalidateGeoCache(r.Context(), h.rdb)
	response.Success(w, http.StatusOK, "Country toggled", toAdminCountryOut(row))
}

func (h *CountriesHandler) DeleteCountry(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid country ID")
		return
	}

	var target struct {
		ID       uuid.UUID `gorm:"column:id"`
		Code     string    `gorm:"column:code"`
		Name     string    `gorm:"column:name"`
		IsActive bool      `gorm:"column:is_active"`
	}
	res := h.db.WithContext(r.Context()).Raw(
		`SELECT id, code, name, is_active FROM countries WHERE id = ? AND deleted_at IS NULL`, id,
	).Scan(&target)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to look up country")
		return
	}
	if res.RowsAffected == 0 || target.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Country not found")
		return
	}

	if target.IsActive {
		var activeCount int64
		if err := h.db.WithContext(r.Context()).Raw(
			`SELECT COUNT(*) FROM countries WHERE is_active = true AND deleted_at IS NULL`,
		).Scan(&activeCount).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to verify active countries")
			return
		}
		if activeCount <= 1 {
			response.Error(w, http.StatusConflict, "Cannot delete the last active country")
			return
		}
	}

	var merchantCount, orderCount int64
	_ = h.db.WithContext(r.Context()).Raw(
		`SELECT COUNT(*) FROM merchants WHERE country_id = ? AND deleted_at IS NULL AND status <> 'closed'`, id,
	).Scan(&merchantCount).Error
	_ = h.db.WithContext(r.Context()).Raw(
		`SELECT COUNT(*) FROM orders WHERE country_id = ? AND status NOT IN ('cancelled', 'refunded')`, id,
	).Scan(&orderCount).Error

	if merchantCount > 0 || orderCount > 0 {
		force := strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("force")), "true")
		isSuperAdmin := middleware.GetUserRole(r) == "super_admin"
		if !(force && isSuperAdmin) {
			response.Error(w, http.StatusConflict, "Country has active merchants or orders; pass force=true as super_admin to archive")
			return
		}
	}

	delRes := h.db.WithContext(r.Context()).Exec(
		`UPDATE countries SET deleted_at = now(), is_active = false, updated_at = now() WHERE id = ? AND deleted_at IS NULL`, id,
	)
	if delRes.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete country: "+delRes.Error.Error())
		return
	}
	if delRes.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Country not found")
		return
	}

	middleware.InvalidateGeoCache(r.Context(), h.rdb)
	response.Success(w, http.StatusOK, "Country archived successfully", map[string]any{
		"id":   id,
		"code": target.Code,
		"name": target.Name,
	})
}

// ensureDefaultCountryServices auto-provisions default country_services rows
// from active services the first time a market is activated, so /admin/verticals-tree,
// /api/v1/services/tree, and /api/v1/geo/resolve work immediately without manual seeding.
func (h *CountriesHandler) ensureDefaultCountryServices(ctx context.Context, countryID uuid.UUID) {
	var existing int64
	if err := h.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM country_services WHERE country_id = ?`, countryID).Scan(&existing).Error; err != nil || existing > 0 {
		return
	}
	_ = h.db.WithContext(ctx).Exec(`
		INSERT INTO country_services (id, country_id, service_id, is_active, status, sort_order, config, created_at, updated_at)
		SELECT gen_random_uuid(), ?, s.id, true, 'active', s.sort_order, '{}'::jsonb, now(), now()
		FROM services s
		WHERE s.deleted_at IS NULL AND s.is_active = true
		ON CONFLICT (country_id, service_id) DO NOTHING`, countryID).Error
}
