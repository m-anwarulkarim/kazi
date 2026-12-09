package admin

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// VerticalsTreeHandler serves the Super Admin "Vertical -> Service" tree used
// by /admin/services and /admin/business-types to enable/disable services
// per country, instead of a free-text allowed_countries_csv field.
type VerticalsTreeHandler struct {
	db *gorm.DB
}

func NewVerticalsTreeHandler(db *gorm.DB) *VerticalsTreeHandler {
	return &VerticalsTreeHandler{db: db}
}

func (h *VerticalsTreeHandler) RegisterAdminRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Use(middleware.RequireRole("admin", "super_admin"))

		p.Get("/verticals-tree", h.GetVerticalsTree)

		p.Post("/verticals", h.CreateVertical)
		p.Put("/verticals/{id}", h.UpdateVertical)
		p.Delete("/verticals/{id}", h.DeleteVertical)

		p.Post("/services", h.CreateService)
		p.Put("/services/{id}", h.UpdateService)
		p.Delete("/services/{id}", h.DeleteService)

		p.Put("/country-services/{serviceId}", h.UpsertCountryService)
	})
}

type serviceNode struct {
	ID         string          `json:"id"`
	VerticalID string          `json:"vertical_id"`
	Slug       string          `json:"slug"`
	Name       string          `json:"name"`
	NameBn     *string         `json:"name_bn,omitempty"`
	Icon       *string         `json:"icon,omitempty"`
	SortOrder  int             `json:"sort_order"`
	IsActive   bool            `json:"is_active"`
	Config     json.RawMessage `json:"config,omitempty"`
	// Per-country enablement — present only once a country context is resolved.
	CountryServiceID *string         `json:"country_service_id,omitempty"`
	CountryEnabled   bool            `json:"country_enabled"`
	CountrySortOrder int             `json:"country_sort_order"`
	CountryConfig    json.RawMessage `json:"country_config,omitempty"`
}

type verticalNode struct {
	ID        string          `json:"id"`
	Slug      string          `json:"slug"`
	Name      string          `json:"name"`
	NameBn    *string         `json:"name_bn,omitempty"`
	Icon      *string         `json:"icon,omitempty"`
	SortOrder int             `json:"sort_order"`
	IsActive  bool            `json:"is_active"`
	Config    json.RawMessage `json:"config,omitempty"`
	Services  []serviceNode   `json:"services"`
}

// GetVerticalsTree returns every Vertical with its nested Services, each
// Service annotated with its enablement for the resolved GeoContext country
// (or global defaults only, when the request is IsGlobal / has no country
// resolved — e.g. before any country exists yet).
func (h *VerticalsTreeHandler) GetVerticalsTree(w http.ResponseWriter, r *http.Request) {
	gc := middleware.GetGeoContext(r)
	var countryID uuid.UUID
	if gc != nil && !gc.IsGlobal {
		countryID = gc.CountryID
	}

	var verticals []struct {
		ID        string          `gorm:"column:id"`
		Slug      string          `gorm:"column:slug"`
		Name      string          `gorm:"column:name"`
		NameBn    *string         `gorm:"column:name_bn"`
		Icon      *string         `gorm:"column:icon"`
		SortOrder int             `gorm:"column:sort_order"`
		IsActive  bool            `gorm:"column:is_active"`
		Config    json.RawMessage `gorm:"column:config"`
	}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT id, slug, name, name_bn, icon, sort_order, is_active, COALESCE(config,'{}'::jsonb) AS config
		FROM verticals ORDER BY sort_order, name`).Scan(&verticals).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "could not load verticals")
		return
	}

	var services []struct {
		ID               string          `gorm:"column:id"`
		VerticalID       string          `gorm:"column:vertical_id"`
		Slug             string          `gorm:"column:slug"`
		Name             string          `gorm:"column:name"`
		NameBn           *string         `gorm:"column:name_bn"`
		Icon             *string         `gorm:"column:icon"`
		SortOrder        int             `gorm:"column:sort_order"`
		IsActive         bool            `gorm:"column:is_active"`
		Config           json.RawMessage `gorm:"column:config"`
		CountryServiceID *string         `gorm:"column:country_service_id"`
		CountryEnabled   *bool           `gorm:"column:country_enabled"`
		CountrySortOrder *int            `gorm:"column:country_sort_order"`
		CountryConfig    json.RawMessage `gorm:"column:country_config"`
	}
	if countryID != uuid.Nil {
		if err := h.db.WithContext(r.Context()).Raw(`
			SELECT s.id, s.vertical_id, s.slug, s.name, s.name_bn, s.icon, s.sort_order, s.is_active,
			       COALESCE(s.config,'{}'::jsonb) AS config,
			       cs.id AS country_service_id, cs.is_active AS country_enabled,
			       cs.sort_order AS country_sort_order, COALESCE(cs.config,'{}'::jsonb) AS country_config
			FROM services s
			LEFT JOIN country_services cs ON cs.service_id = s.id AND cs.country_id = ?
			ORDER BY s.sort_order, s.name`, countryID).Scan(&services).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "could not load services")
			return
		}
	} else {
		if err := h.db.WithContext(r.Context()).Raw(`
			SELECT id, vertical_id, slug, name, name_bn, icon, sort_order, is_active,
			       COALESCE(config,'{}'::jsonb) AS config
			FROM services ORDER BY sort_order, name`).Scan(&services).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "could not load services")
			return
		}
	}

	byVertical := make(map[string][]serviceNode, len(verticals))
	for _, s := range services {
		node := serviceNode{
			ID: s.ID, VerticalID: s.VerticalID, Slug: s.Slug, Name: s.Name,
			NameBn: s.NameBn, Icon: s.Icon, SortOrder: s.SortOrder,
			IsActive: s.IsActive, Config: s.Config,
			CountryServiceID: s.CountryServiceID,
			CountryConfig:    s.CountryConfig,
		}
		if countryID != uuid.Nil {
			// No country_services row yet = not enabled for this country.
			node.CountryEnabled = s.CountryEnabled != nil && *s.CountryEnabled
			if s.CountrySortOrder != nil {
				node.CountrySortOrder = *s.CountrySortOrder
			} else {
				node.CountrySortOrder = s.SortOrder
			}
		} else {
			// Global view: show the service's own platform-level active flag.
			node.CountryEnabled = s.IsActive
			node.CountrySortOrder = s.SortOrder
		}
		byVertical[s.VerticalID] = append(byVertical[s.VerticalID], node)
	}

	out := make([]verticalNode, 0, len(verticals))
	for _, v := range verticals {
		out = append(out, verticalNode{
			ID: v.ID, Slug: v.Slug, Name: v.Name, NameBn: v.NameBn, Icon: v.Icon,
			SortOrder: v.SortOrder, IsActive: v.IsActive, Config: v.Config,
			Services: byVertical[v.ID],
		})
	}
	response.Success(w, http.StatusOK, "Verticals tree", out)
}

type verticalInput struct {
	Slug      string          `json:"slug"`
	Name      string          `json:"name"`
	NameBn    *string         `json:"name_bn"`
	Icon      *string         `json:"icon"`
	SortOrder *int            `json:"sort_order"`
	IsActive  *bool           `json:"is_active"`
	Config    json.RawMessage `json:"config"`
}

func (h *VerticalsTreeHandler) CreateVertical(w http.ResponseWriter, r *http.Request) {
	var in verticalInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	slug := strings.ToLower(strings.TrimSpace(in.Slug))
	name := strings.TrimSpace(in.Name)
	if slug == "" || name == "" {
		response.Error(w, http.StatusBadRequest, "slug and name are required")
		return
	}
	id := uuid.New()
	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}
	cfg := in.Config
	if len(cfg) == 0 {
		cfg = json.RawMessage(`{}`)
	}
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO verticals (id, slug, name, name_bn, icon, sort_order, is_active, config, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?::jsonb, now(), now())`,
		id, slug, name, in.NameBn, in.Icon, intOr(in.SortOrder, 0), active, string(cfg),
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "could not create vertical: "+err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Vertical created", map[string]any{"id": id})
}

func (h *VerticalsTreeHandler) UpdateVertical(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid vertical ID")
		return
	}
	var in verticalInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	updates := map[string]any{"updated_at": time.Now().UTC()}
	if slug := strings.ToLower(strings.TrimSpace(in.Slug)); slug != "" {
		updates["slug"] = slug
	}
	if name := strings.TrimSpace(in.Name); name != "" {
		updates["name"] = name
	}
	if in.NameBn != nil {
		updates["name_bn"] = *in.NameBn
	}
	if in.Icon != nil {
		updates["icon"] = *in.Icon
	}
	if in.SortOrder != nil {
		updates["sort_order"] = *in.SortOrder
	}
	if in.IsActive != nil {
		updates["is_active"] = *in.IsActive
	}
	if len(in.Config) > 0 {
		updates["config"] = gorm.Expr("?::jsonb", string(in.Config))
	}
	res := h.db.WithContext(r.Context()).Table("verticals").Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Vertical not found")
		return
	}
	response.Success(w, http.StatusOK, "Vertical updated", nil)
}

func (h *VerticalsTreeHandler) DeleteVertical(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid vertical ID")
		return
	}
	var serviceCount int64
	_ = h.db.WithContext(r.Context()).Table("services").Where("vertical_id = ?", id).Count(&serviceCount).Error
	if serviceCount > 0 {
		response.Error(w, http.StatusBadRequest, "This vertical still has services under it — remove or move them first")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`DELETE FROM verticals WHERE id = ?`, id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Vertical not found")
		return
	}
	response.Success(w, http.StatusOK, "Vertical deleted", nil)
}

type serviceInput struct {
	VerticalID string          `json:"vertical_id"`
	Slug       string          `json:"slug"`
	Name       string          `json:"name"`
	NameBn     *string         `json:"name_bn"`
	Icon       *string         `json:"icon"`
	SortOrder  *int            `json:"sort_order"`
	IsActive   *bool           `json:"is_active"`
	Config     json.RawMessage `json:"config"`
}

func (h *VerticalsTreeHandler) CreateService(w http.ResponseWriter, r *http.Request) {
	var in serviceInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	verticalID, err := uuid.Parse(strings.TrimSpace(in.VerticalID))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "vertical_id is required")
		return
	}
	slug := strings.ToLower(strings.TrimSpace(in.Slug))
	name := strings.TrimSpace(in.Name)
	if slug == "" || name == "" {
		response.Error(w, http.StatusBadRequest, "slug and name are required")
		return
	}
	id := uuid.New()
	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}
	cfg := in.Config
	if len(cfg) == 0 {
		cfg = json.RawMessage(`{}`)
	}
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO services (id, vertical_id, slug, name, name_bn, icon, sort_order, is_active, config, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, now(), now())`,
		id, verticalID, slug, name, in.NameBn, in.Icon, intOr(in.SortOrder, 0), active, string(cfg),
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "could not create service: "+err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Service created", map[string]any{"id": id})
}

func (h *VerticalsTreeHandler) UpdateService(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid service ID")
		return
	}
	var in serviceInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	updates := map[string]any{"updated_at": time.Now().UTC()}
	if vid := strings.TrimSpace(in.VerticalID); vid != "" {
		if parsed, err := uuid.Parse(vid); err == nil {
			updates["vertical_id"] = parsed
		}
	}
	if slug := strings.ToLower(strings.TrimSpace(in.Slug)); slug != "" {
		updates["slug"] = slug
	}
	if name := strings.TrimSpace(in.Name); name != "" {
		updates["name"] = name
	}
	if in.NameBn != nil {
		updates["name_bn"] = *in.NameBn
	}
	if in.Icon != nil {
		updates["icon"] = *in.Icon
	}
	if in.SortOrder != nil {
		updates["sort_order"] = *in.SortOrder
	}
	if in.IsActive != nil {
		updates["is_active"] = *in.IsActive
	}
	if len(in.Config) > 0 {
		updates["config"] = gorm.Expr("?::jsonb", string(in.Config))
	}
	res := h.db.WithContext(r.Context()).Table("services").Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Service not found")
		return
	}
	response.Success(w, http.StatusOK, "Service updated", nil)
}

func (h *VerticalsTreeHandler) DeleteService(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid service ID")
		return
	}
	var merchantCount int64
	_ = h.db.WithContext(r.Context()).Table("merchant_services").Where("service_id = ?", id).Count(&merchantCount).Error
	if merchantCount > 0 {
		response.Error(w, http.StatusBadRequest, "Stores are still using this service — reassign them first")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`DELETE FROM services WHERE id = ?`, id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Service not found")
		return
	}
	response.Success(w, http.StatusOK, "Service deleted", nil)
}

// UpsertCountryService enables/configures one Service for one Country —
// toggle, sort order, and the per-country/per-service config blob (onboarding
// field visibility, default merchant menus, etc).
func (h *VerticalsTreeHandler) UpsertCountryService(w http.ResponseWriter, r *http.Request) {
	serviceID, err := uuid.Parse(chi.URLParam(r, "serviceId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid service ID")
		return
	}
	var in struct {
		CountryID string          `json:"country_id"`
		IsActive  *bool           `json:"is_active"`
		SortOrder *int            `json:"sort_order"`
		Config    json.RawMessage `json:"config"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	countryID, err := uuid.Parse(strings.TrimSpace(in.CountryID))
	if err != nil {
		// Fall back to the request's resolved GeoContext country when the
		// caller didn't pass one explicitly (e.g. admin UI scoped by the
		// topbar country switcher via X-Country-ID header).
		if gc := middleware.GetGeoContext(r); gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
			countryID = gc.CountryID
		} else {
			response.Error(w, http.StatusBadRequest, "country_id is required")
			return
		}
	}

	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}
	sortOrder := 0
	if in.SortOrder != nil {
		sortOrder = *in.SortOrder
	}
	cfg := in.Config
	if len(cfg) == 0 {
		cfg = json.RawMessage(`{}`)
	}

	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO country_services (id, country_id, service_id, is_active, sort_order, config, created_at, updated_at)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, ?::jsonb, now(), now())
		ON CONFLICT (country_id, service_id) DO UPDATE SET
			is_active = EXCLUDED.is_active,
			sort_order = EXCLUDED.sort_order,
			config = EXCLUDED.config,
			updated_at = now()`,
		countryID, serviceID, active, sortOrder, string(cfg),
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "could not save country-service: "+err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Country service saved", map[string]any{
		"country_id": countryID, "service_id": serviceID, "is_active": active, "sort_order": sortOrder,
	})
}

func intOr(v *int, def int) int {
	if v != nil {
		return *v
	}
	return def
}
