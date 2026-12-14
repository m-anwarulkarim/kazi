package admin

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"

	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/localize"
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
		p.Use(middleware.RequireAdminPermission(h.db, nil, "platform.view"))

		p.Get("/verticals-tree", h.GetVerticalsTree)

		p.Get("/verticals/{id}", h.GetVertical)
		p.With(middleware.RequireAdminPermission(h.db, nil, "platform.create")).Post("/verticals", h.CreateVertical)
		p.With(middleware.RequireAdminPermission(h.db, nil, "platform.edit")).Put("/verticals/{id}", h.UpdateVertical)
		p.With(middleware.RequireAdminPermission(h.db, nil, "platform.delete")).Delete("/verticals/{id}", h.DeleteVertical)
		p.With(middleware.RequireAdminPermission(h.db, nil, "platform.edit")).Post("/verticals/{id}/restore", h.RestoreVertical)

		p.Get("/vertical-services/{id}", h.GetService)
		p.With(middleware.RequireAdminPermission(h.db, nil, "platform.create")).Post("/vertical-services", h.CreateService)
		p.With(middleware.RequireAdminPermission(h.db, nil, "platform.edit")).Put("/vertical-services/{id}", h.UpdateService)
		p.With(middleware.RequireAdminPermission(h.db, nil, "platform.delete")).Delete("/vertical-services/{id}", h.DeleteService)
		p.With(middleware.RequireAdminPermission(h.db, nil, "platform.edit")).Post("/vertical-services/{id}/restore", h.RestoreService)

		p.With(middleware.RequireAdminPermission(h.db, nil, "platform.edit")).Put("/country-services/{serviceId}", h.UpsertCountryService)

		p.Get("/zones/{zoneId}/services", h.GetZoneServices)
		p.With(middleware.RequireAdminPermission(h.db, nil, "platform.edit")).Put("/zones/{zoneId}/services/{serviceId}", h.UpsertZoneService)
	})
}

type serviceNode struct {
	ID              string          `json:"id"`
	VerticalID      string          `json:"vertical_id"`
	Slug            string          `json:"slug"`
	Name            string          `json:"name"`
	NameBn          *string         `json:"name_bn,omitempty"`
	Icon            *string         `json:"icon,omitempty"`
	SortOrder       int             `json:"sort_order"`
	IsActive        bool            `json:"is_active"`
	Status          string          `json:"status"`
	DeletedAt       *time.Time      `json:"deleted_at,omitempty"`
	Config          json.RawMessage `json:"config,omitempty"`
	Translations    json.RawMessage `json:"translations,omitempty"`
	MetaTitle       *string         `json:"meta_title,omitempty"`
	MetaDescription *string         `json:"meta_description,omitempty"`
	MetaKeywords    pq.StringArray  `json:"meta_keywords"`
	// Per-country enablement — present only once a country context is resolved.
	CountryServiceID *string         `json:"country_service_id,omitempty"`
	CountryEnabled   bool            `json:"country_enabled"`
	CountrySortOrder int             `json:"country_sort_order"`
	CountryConfig    json.RawMessage `json:"country_config,omitempty"`
	MerchantCount    int64           `json:"merchant_count"`
}

type verticalNode struct {
	ID              string          `json:"id"`
	Slug            string          `json:"slug"`
	Name            string          `json:"name"`
	NameBn          *string         `json:"name_bn,omitempty"`
	Icon            *string         `json:"icon,omitempty"`
	SortOrder       int             `json:"sort_order"`
	IsActive        bool            `json:"is_active"`
	Status          string          `json:"status"`
	DeletedAt       *time.Time      `json:"deleted_at,omitempty"`
	Config          json.RawMessage `json:"config,omitempty"`
	Translations    json.RawMessage `json:"translations,omitempty"`
	MetaTitle       *string         `json:"meta_title,omitempty"`
	MetaDescription *string         `json:"meta_description,omitempty"`
	MetaKeywords    pq.StringArray  `json:"meta_keywords"`
	Services        []serviceNode   `json:"services"`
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
	includeDeleted := r.URL.Query().Get("include_deleted") == "true"
	deletedFilter := "WHERE deleted_at IS NULL"
	serviceDeletedClause := "WHERE s.deleted_at IS NULL"
	if includeDeleted {
		deletedFilter = ""
		serviceDeletedClause = ""
	}

	var verticals []struct {
		ID              string          `gorm:"column:id"`
		Slug            string          `gorm:"column:slug"`
		Name            string          `gorm:"column:name"`
		NameBn          *string         `gorm:"column:name_bn"`
		Icon            *string         `gorm:"column:icon"`
		SortOrder       int             `gorm:"column:sort_order"`
		IsActive        bool            `gorm:"column:is_active"`
		Status          string          `gorm:"column:status"`
		DeletedAt       *time.Time      `gorm:"column:deleted_at"`
		Config          json.RawMessage `gorm:"column:config"`
		Translations    json.RawMessage `gorm:"column:translations"`
		MetaTitle       *string         `gorm:"column:meta_title"`
		MetaDescription *string         `gorm:"column:meta_description"`
		MetaKeywords    pq.StringArray  `gorm:"column:meta_keywords;type:text[]"`
	}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT id, slug, name, name_bn, icon, sort_order, is_active, status, deleted_at,
		       COALESCE(config,'{}'::jsonb) AS config, COALESCE(translations,'{}'::jsonb) AS translations,
		       meta_title, meta_description, COALESCE(meta_keywords, '{}'::text[]) AS meta_keywords
		FROM verticals ` + deletedFilter + ` ORDER BY sort_order, name`).Scan(&verticals).Error; err != nil {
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
		Status           string          `gorm:"column:status"`
		DeletedAt        *time.Time      `gorm:"column:deleted_at"`
		Config           json.RawMessage `gorm:"column:config"`
		Translations     json.RawMessage `gorm:"column:translations"`
		MetaTitle        *string         `gorm:"column:meta_title"`
		MetaDescription  *string         `gorm:"column:meta_description"`
		MetaKeywords     pq.StringArray  `gorm:"column:meta_keywords;type:text[]"`
		CountryServiceID *string         `gorm:"column:country_service_id"`
		CountryEnabled   *bool           `gorm:"column:country_enabled"`
		CountrySortOrder *int            `gorm:"column:country_sort_order"`
		CountryConfig    json.RawMessage `gorm:"column:country_config"`
		MerchantCount    int64           `gorm:"column:merchant_count"`
	}
	if countryID != uuid.Nil {
		if err := h.db.WithContext(r.Context()).Raw(`
			SELECT s.id, s.vertical_id, s.slug, s.name, s.name_bn, s.icon, s.sort_order, s.is_active,
			       s.status, s.deleted_at,
			       COALESCE(s.config,'{}'::jsonb) AS config,
			       COALESCE(s.translations,'{}'::jsonb) AS translations,
			       s.meta_title, s.meta_description, COALESCE(s.meta_keywords, '{}'::text[]) AS meta_keywords,
			       cs.id AS country_service_id, cs.is_active AS country_enabled,
			       cs.sort_order AS country_sort_order, COALESCE(cs.config,'{}'::jsonb) AS country_config,
			       COALESCE(mc.merchant_count, 0) AS merchant_count
			FROM services s
			LEFT JOIN country_services cs ON cs.service_id = s.id AND cs.country_id = ?
			LEFT JOIN (
				SELECT ms.service_id, COUNT(DISTINCT m.id) AS merchant_count
				FROM merchant_services ms
				JOIN merchants m ON m.id = ms.merchant_id AND m.deleted_at IS NULL AND (m.country_id = ? OR m.country_id IS NULL)
				GROUP BY ms.service_id
			) mc ON mc.service_id = s.id
			`+serviceDeletedClause+`
			ORDER BY s.sort_order, s.name`, countryID, countryID).Scan(&services).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "could not load services")
			return
		}
	} else {
		if err := h.db.WithContext(r.Context()).Raw(`
			SELECT s.id, s.vertical_id, s.slug, s.name, s.name_bn, s.icon, s.sort_order, s.is_active,
			       s.status, s.deleted_at,
			       COALESCE(s.config,'{}'::jsonb) AS config,
			       COALESCE(s.translations,'{}'::jsonb) AS translations,
			       s.meta_title, s.meta_description, COALESCE(s.meta_keywords, '{}'::text[]) AS meta_keywords,
			       COALESCE(mc.merchant_count, 0) AS merchant_count
			FROM services s
			LEFT JOIN (
				SELECT ms.service_id, COUNT(DISTINCT m.id) AS merchant_count
				FROM merchant_services ms
				JOIN merchants m ON m.id = ms.merchant_id AND m.deleted_at IS NULL
				GROUP BY ms.service_id
			) mc ON mc.service_id = s.id
			`+serviceDeletedClause+`
			ORDER BY s.sort_order, s.name`).Scan(&services).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "could not load services")
			return
		}
	}

	byVertical := make(map[string][]serviceNode, len(verticals))
	for _, s := range services {
		kw := s.MetaKeywords
		if kw == nil {
			kw = pq.StringArray{}
		}
		node := serviceNode{
			ID: s.ID, VerticalID: s.VerticalID, Slug: s.Slug, Name: s.Name,
			NameBn: s.NameBn, Icon: s.Icon, SortOrder: s.SortOrder,
			IsActive: s.IsActive, Status: s.Status, DeletedAt: s.DeletedAt, Config: s.Config,
			Translations:     s.Translations,
			MetaTitle:        s.MetaTitle,
			MetaDescription:  s.MetaDescription,
			MetaKeywords:     kw,
			CountryServiceID: s.CountryServiceID,
			CountryConfig:    s.CountryConfig,
			MerchantCount:    s.MerchantCount,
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
		vkw := v.MetaKeywords
		if vkw == nil {
			vkw = pq.StringArray{}
		}
		svcs := byVertical[v.ID]
		if svcs == nil {
			svcs = []serviceNode{}
		}
		out = append(out, verticalNode{
			ID: v.ID, Slug: v.Slug, Name: v.Name, NameBn: v.NameBn, Icon: v.Icon,
			SortOrder: v.SortOrder, IsActive: v.IsActive, Status: v.Status, DeletedAt: v.DeletedAt, Config: v.Config,
			Translations:    v.Translations,
			MetaTitle:       v.MetaTitle,
			MetaDescription: v.MetaDescription,
			MetaKeywords:    vkw,
			Services:        svcs,
		})
	}
	response.Success(w, http.StatusOK, "Verticals tree", out)
}

func (h *VerticalsTreeHandler) GetVertical(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid vertical ID")
		return
	}
	var v struct {
		ID              string          `gorm:"column:id"`
		Slug            string          `gorm:"column:slug"`
		Name            string          `gorm:"column:name"`
		NameBn          *string         `gorm:"column:name_bn"`
		Icon            *string         `gorm:"column:icon"`
		SortOrder       int             `gorm:"column:sort_order"`
		IsActive        bool            `gorm:"column:is_active"`
		Status          string          `gorm:"column:status"`
		DeletedAt       *time.Time      `gorm:"column:deleted_at"`
		Config          json.RawMessage `gorm:"column:config"`
		Translations    json.RawMessage `gorm:"column:translations"`
		MetaTitle       *string         `gorm:"column:meta_title"`
		MetaDescription *string         `gorm:"column:meta_description"`
		MetaKeywords    pq.StringArray  `gorm:"column:meta_keywords;type:text[]"`
	}
	res := h.db.WithContext(r.Context()).Raw(`
		SELECT id, slug, name, name_bn, icon, sort_order, is_active, status, deleted_at,
		       COALESCE(config,'{}'::jsonb) AS config, COALESCE(translations,'{}'::jsonb) AS translations,
		       meta_title, meta_description, COALESCE(meta_keywords, '{}'::text[]) AS meta_keywords
		FROM verticals WHERE id = ?`, id).Scan(&v)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "could not load vertical")
		return
	}
	if res.RowsAffected == 0 || v.ID == "" {
		response.Error(w, http.StatusNotFound, "Vertical not found")
		return
	}
	if v.MetaKeywords == nil {
		v.MetaKeywords = pq.StringArray{}
	}
	response.Success(w, http.StatusOK, "Vertical", verticalNode{
		ID: v.ID, Slug: v.Slug, Name: v.Name, NameBn: v.NameBn, Icon: v.Icon,
		SortOrder: v.SortOrder, IsActive: v.IsActive, Status: v.Status, DeletedAt: v.DeletedAt,
		Config: v.Config, Translations: v.Translations,
		MetaTitle: v.MetaTitle, MetaDescription: v.MetaDescription, MetaKeywords: v.MetaKeywords,
		Services: []serviceNode{},
	})
}

func (h *VerticalsTreeHandler) GetService(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid service ID")
		return
	}
	gc := middleware.GetGeoContext(r)
	var countryID uuid.UUID
	if gc != nil && !gc.IsGlobal {
		countryID = gc.CountryID
	}
	var s struct {
		ID               string          `gorm:"column:id"`
		VerticalID       string          `gorm:"column:vertical_id"`
		Slug             string          `gorm:"column:slug"`
		Name             string          `gorm:"column:name"`
		NameBn           *string         `gorm:"column:name_bn"`
		Icon             *string         `gorm:"column:icon"`
		SortOrder        int             `gorm:"column:sort_order"`
		IsActive         bool            `gorm:"column:is_active"`
		Status           string          `gorm:"column:status"`
		DeletedAt        *time.Time      `gorm:"column:deleted_at"`
		Config           json.RawMessage `gorm:"column:config"`
		Translations     json.RawMessage `gorm:"column:translations"`
		MetaTitle        *string         `gorm:"column:meta_title"`
		MetaDescription  *string         `gorm:"column:meta_description"`
		MetaKeywords     pq.StringArray  `gorm:"column:meta_keywords;type:text[]"`
		CountryServiceID *string         `gorm:"column:country_service_id"`
		CountryEnabled   *bool           `gorm:"column:country_enabled"`
		CountrySortOrder *int            `gorm:"column:country_sort_order"`
		CountryConfig    json.RawMessage `gorm:"column:country_config"`
	}
	var res *gorm.DB
	if countryID != uuid.Nil {
		res = h.db.WithContext(r.Context()).Raw(`
			SELECT s.id, s.vertical_id, s.slug, s.name, s.name_bn, s.icon, s.sort_order, s.is_active,
			       s.status, s.deleted_at,
			       COALESCE(s.config,'{}'::jsonb) AS config,
			       COALESCE(s.translations,'{}'::jsonb) AS translations,
			       s.meta_title, s.meta_description, COALESCE(s.meta_keywords, '{}'::text[]) AS meta_keywords,
			       cs.id AS country_service_id, cs.is_active AS country_enabled,
			       cs.sort_order AS country_sort_order, COALESCE(cs.config,'{}'::jsonb) AS country_config
			FROM services s
			LEFT JOIN country_services cs ON cs.service_id = s.id AND cs.country_id = ?
			WHERE s.id = ?`, countryID, id).Scan(&s)
	} else {
		res = h.db.WithContext(r.Context()).Raw(`
			SELECT s.id, s.vertical_id, s.slug, s.name, s.name_bn, s.icon, s.sort_order, s.is_active,
			       s.status, s.deleted_at,
			       COALESCE(s.config,'{}'::jsonb) AS config,
			       COALESCE(s.translations,'{}'::jsonb) AS translations,
			       s.meta_title, s.meta_description, COALESCE(s.meta_keywords, '{}'::text[]) AS meta_keywords
			FROM services s
			WHERE s.id = ?`, id).Scan(&s)
	}
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "could not load service")
		return
	}
	if res.RowsAffected == 0 || s.ID == "" {
		response.Error(w, http.StatusNotFound, "Service not found")
		return
	}
	if s.MetaKeywords == nil {
		s.MetaKeywords = pq.StringArray{}
	}
	node := serviceNode{
		ID: s.ID, VerticalID: s.VerticalID, Slug: s.Slug, Name: s.Name,
		NameBn: s.NameBn, Icon: s.Icon, SortOrder: s.SortOrder,
		IsActive: s.IsActive, Status: s.Status, DeletedAt: s.DeletedAt, Config: s.Config,
		Translations: s.Translations,
		MetaTitle: s.MetaTitle, MetaDescription: s.MetaDescription, MetaKeywords: s.MetaKeywords,
		CountryServiceID: s.CountryServiceID, CountryConfig: s.CountryConfig,
	}
	if countryID != uuid.Nil {
		node.CountryEnabled = s.CountryEnabled != nil && *s.CountryEnabled
		if s.CountrySortOrder != nil {
			node.CountrySortOrder = *s.CountrySortOrder
		} else {
			node.CountrySortOrder = s.SortOrder
		}
	} else {
		node.CountryEnabled = s.IsActive
		node.CountrySortOrder = s.SortOrder
	}
	response.Success(w, http.StatusOK, "Service", node)
}

type verticalInput struct {
	Slug            string          `json:"slug"`
	Name            string          `json:"name"`
	NameBn          *string         `json:"name_bn"`
	Translations    json.RawMessage `json:"translations,omitempty"`
	Icon            *string         `json:"icon"`
	SortOrder       *int            `json:"sort_order"`
	IsActive        *bool           `json:"is_active"`
	Status          string          `json:"status"`
	Config          json.RawMessage `json:"config"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	MetaKeywords    *[]string       `json:"meta_keywords"`
}

// validLifecycleStatus reports whether s is one of the three statuses the DB's
// CHECK constraint on verticals/services/country_services/zone_services allows.
func validLifecycleStatus(s string) bool {
	return s == "active" || s == "inactive" || s == "suspended"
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
	status := "active"
	if !active {
		status = "inactive"
	}
	if in.Status != "" {
		if !validLifecycleStatus(in.Status) {
			response.Error(w, http.StatusBadRequest, "status must be active, inactive, or suspended")
			return
		}
		status = in.Status
		active = status == "active"
	}
	cfg := in.Config
	if len(cfg) == 0 {
		cfg = json.RawMessage(`{}`)
	}
	explicitBn := ""
	if in.NameBn != nil {
		explicitBn = *in.NameBn
	}
	resolvedBn := localize.ResolveBnField(name, explicitBn, "", false)
	translations := localize.MergeTranslation(nil, map[string]string{"name": name}, in.Translations)
	var metaKeywords pq.StringArray
	if in.MetaKeywords != nil {
		metaKeywords = normalizeSEOKeywords(*in.MetaKeywords)
	} else {
		metaKeywords = pq.StringArray{}
	}
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO verticals (id, slug, name, name_bn, icon, sort_order, is_active, status, config, translations, meta_title, meta_description, meta_keywords, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?::jsonb, ?, ?, ?, now(), now())`,
		id, slug, name, nullIfEmptyString(resolvedBn), in.Icon, intOr(in.SortOrder, 0), active, status, string(cfg), string(translations),
		nullIfEmptyPtr(in.MetaTitle), nullIfEmptyPtr(in.MetaDescription), pq.Array(metaKeywords),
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
	var cur struct {
		NameBn       *string         `gorm:"column:name_bn"`
		Translations json.RawMessage `gorm:"column:translations"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`SELECT name_bn, COALESCE(translations, '{}'::jsonb) AS translations FROM verticals WHERE id = ? AND deleted_at IS NULL`, id).Scan(&cur).Error

	updates := map[string]any{"updated_at": time.Now().UTC()}
	if slug := strings.ToLower(strings.TrimSpace(in.Slug)); slug != "" {
		updates["slug"] = slug
	}
	name := strings.TrimSpace(in.Name)
	if name != "" {
		updates["name"] = name
	}
	if name != "" || in.NameBn != nil {
		explicitBn := ""
		if in.NameBn != nil {
			explicitBn = *in.NameBn
		}
		curBn := ""
		if cur.NameBn != nil {
			curBn = *cur.NameBn
		}
		resolvedBn := localize.ResolveBnField(name, explicitBn, curBn, true)
		updates["name_bn"] = nullIfEmptyString(resolvedBn)
	}
	if name != "" || len(in.Translations) > 0 {
		merged := localize.MergeTranslation(cur.Translations, map[string]string{"name": name}, in.Translations)
		updates["translations"] = gorm.Expr("?::jsonb", string(merged))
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
	if in.Status != "" {
		if !validLifecycleStatus(in.Status) {
			response.Error(w, http.StatusBadRequest, "status must be active, inactive, or suspended")
			return
		}
		updates["status"] = in.Status
		updates["is_active"] = in.Status == "active"
	}
	if len(in.Config) > 0 {
		updates["config"] = gorm.Expr("?::jsonb", string(in.Config))
	}
	if in.MetaTitle != nil {
		updates["meta_title"] = nullIfEmptyPtr(in.MetaTitle)
	}
	if in.MetaDescription != nil {
		updates["meta_description"] = nullIfEmptyPtr(in.MetaDescription)
	}
	if in.MetaKeywords != nil {
		updates["meta_keywords"] = pq.Array(normalizeSEOKeywords(*in.MetaKeywords))
	}
	res := h.db.WithContext(r.Context()).Table("verticals").Where("id = ? AND deleted_at IS NULL", id).Updates(updates)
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
	_ = h.db.WithContext(r.Context()).Table("services").Where("vertical_id = ? AND deleted_at IS NULL", id).Count(&serviceCount).Error
	if serviceCount > 0 {
		response.Error(w, http.StatusBadRequest, "This vertical still has services under it — remove or move them first")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE verticals SET deleted_at = now(), is_active = false, status = 'inactive', updated_at = now()
		WHERE id = ? AND deleted_at IS NULL`, id)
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

// RestoreVertical un-archives a soft-deleted vertical. Status/is_active stay at
// whatever they were set to on delete (inactive/false) — the admin re-activates
// it explicitly afterward via UpdateVertical.
func (h *VerticalsTreeHandler) RestoreVertical(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid vertical ID")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`UPDATE verticals SET deleted_at = NULL, updated_at = now() WHERE id = ? AND deleted_at IS NOT NULL`, id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Vertical not found or not deleted")
		return
	}
	response.Success(w, http.StatusOK, "Vertical restored", nil)
}

type serviceInput struct {
	VerticalID        string          `json:"vertical_id"`
	Slug              string          `json:"slug"`
	Name              string          `json:"name"`
	NameBn            *string         `json:"name_bn"`
	Translations      json.RawMessage `json:"translations,omitempty"`
	Icon              *string         `json:"icon"`
	SortOrder         *int            `json:"sort_order"`
	IsActive          *bool           `json:"is_active"`
	Status            string          `json:"status"`
	Config            json.RawMessage `json:"config"`
	MetaTitle         *string         `json:"meta_title"`
	MetaDescription   *string         `json:"meta_description"`
	MetaKeywords      *[]string       `json:"meta_keywords"`
	EnableInCountryID string          `json:"enable_in_country_id,omitempty"`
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
	status := "active"
	if !active {
		status = "inactive"
	}
	if in.Status != "" {
		if !validLifecycleStatus(in.Status) {
			response.Error(w, http.StatusBadRequest, "status must be active, inactive, or suspended")
			return
		}
		status = in.Status
		active = status == "active"
	}
	cfg := in.Config
	if len(cfg) == 0 {
		cfg = json.RawMessage(`{}`)
	}
	explicitBn := ""
	if in.NameBn != nil {
		explicitBn = *in.NameBn
	}
	resolvedBn := localize.ResolveBnField(name, explicitBn, "", false)
	translations := localize.MergeTranslation(nil, map[string]string{"name": name}, in.Translations)
	var metaKeywords pq.StringArray
	if in.MetaKeywords != nil {
		metaKeywords = normalizeSEOKeywords(*in.MetaKeywords)
	} else {
		metaKeywords = pq.StringArray{}
	}
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO services (id, vertical_id, slug, name, name_bn, icon, sort_order, is_active, status, config, translations, meta_title, meta_description, meta_keywords, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?::jsonb, ?, ?, ?, now(), now())`,
		id, verticalID, slug, name, nullIfEmptyString(resolvedBn), in.Icon, intOr(in.SortOrder, 0), active, status, string(cfg), string(translations),
		nullIfEmptyPtr(in.MetaTitle), nullIfEmptyPtr(in.MetaDescription), pq.Array(metaKeywords),
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "could not create service: "+err.Error())
		return
	}
	if cidRaw := strings.TrimSpace(in.EnableInCountryID); cidRaw != "" {
		if cid, parseErr := uuid.Parse(cidRaw); parseErr == nil && cid != uuid.Nil {
			_ = h.db.WithContext(r.Context()).Exec(`
				INSERT INTO country_services (country_id, service_id, is_active, sort_order, created_at, updated_at)
				VALUES (?, ?, true, ?, now(), now())
				ON CONFLICT (country_id, service_id) DO UPDATE SET is_active = true, updated_at = now()`,
				cid, id, intOr(in.SortOrder, 0),
			).Error
		}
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
	var cur struct {
		NameBn       *string         `gorm:"column:name_bn"`
		Translations json.RawMessage `gorm:"column:translations"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`SELECT name_bn, COALESCE(translations, '{}'::jsonb) AS translations FROM services WHERE id = ? AND deleted_at IS NULL`, id).Scan(&cur).Error

	updates := map[string]any{"updated_at": time.Now().UTC()}
	if vid := strings.TrimSpace(in.VerticalID); vid != "" {
		if parsed, err := uuid.Parse(vid); err == nil {
			updates["vertical_id"] = parsed
		}
	}
	if slug := strings.ToLower(strings.TrimSpace(in.Slug)); slug != "" {
		updates["slug"] = slug
	}
	name := strings.TrimSpace(in.Name)
	if name != "" {
		updates["name"] = name
	}
	if name != "" || in.NameBn != nil {
		explicitBn := ""
		if in.NameBn != nil {
			explicitBn = *in.NameBn
		}
		curBn := ""
		if cur.NameBn != nil {
			curBn = *cur.NameBn
		}
		resolvedBn := localize.ResolveBnField(name, explicitBn, curBn, true)
		updates["name_bn"] = nullIfEmptyString(resolvedBn)
	}
	if name != "" || len(in.Translations) > 0 {
		merged := localize.MergeTranslation(cur.Translations, map[string]string{"name": name}, in.Translations)
		updates["translations"] = gorm.Expr("?::jsonb", string(merged))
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
	if in.Status != "" {
		if !validLifecycleStatus(in.Status) {
			response.Error(w, http.StatusBadRequest, "status must be active, inactive, or suspended")
			return
		}
		updates["status"] = in.Status
		updates["is_active"] = in.Status == "active"
	}
	if len(in.Config) > 0 {
		updates["config"] = gorm.Expr("?::jsonb", string(in.Config))
	}
	if in.MetaTitle != nil {
		updates["meta_title"] = nullIfEmptyPtr(in.MetaTitle)
	}
	if in.MetaDescription != nil {
		updates["meta_description"] = nullIfEmptyPtr(in.MetaDescription)
	}
	if in.MetaKeywords != nil {
		updates["meta_keywords"] = pq.Array(normalizeSEOKeywords(*in.MetaKeywords))
	}
	res := h.db.WithContext(r.Context()).Table("services").Where("id = ? AND deleted_at IS NULL", id).Updates(updates)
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
	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE services SET deleted_at = now(), is_active = false, status = 'inactive', updated_at = now()
		WHERE id = ? AND deleted_at IS NULL`, id)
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

// RestoreService un-archives a soft-deleted service; status/is_active stay
// inactive/false until the admin explicitly re-activates it.
func (h *VerticalsTreeHandler) RestoreService(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid service ID")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`UPDATE services SET deleted_at = NULL, updated_at = now() WHERE id = ? AND deleted_at IS NOT NULL`, id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Service not found or not deleted")
		return
	}
	response.Success(w, http.StatusOK, "Service restored", nil)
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
		Status    string          `json:"status"`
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
	status := "active"
	if !active {
		status = "inactive"
	}
	if in.Status != "" {
		if !validLifecycleStatus(in.Status) {
			response.Error(w, http.StatusBadRequest, "status must be active, inactive, or suspended")
			return
		}
		status = in.Status
		active = status == "active"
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
		INSERT INTO country_services (id, country_id, service_id, is_active, status, sort_order, config, created_at, updated_at)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?::jsonb, now(), now())
		ON CONFLICT (country_id, service_id) DO UPDATE SET
			is_active = EXCLUDED.is_active,
			status = EXCLUDED.status,
			sort_order = EXCLUDED.sort_order,
			config = EXCLUDED.config,
			updated_at = now()`,
		countryID, serviceID, active, status, sortOrder, string(cfg),
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "could not save country-service: "+err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Country service saved", map[string]any{
		"country_id": countryID, "service_id": serviceID, "is_active": active, "status": status, "sort_order": sortOrder,
	})
}

func intOr(v *int, def int) int {
	if v != nil {
		return *v
	}
	return def
}

type zoneServiceOut struct {
	ServiceID       string          `json:"service_id"`
	Slug            string          `json:"slug"`
	Name            string          `json:"name"`
	Icon            *string         `json:"icon,omitempty"`
	InheritedActive bool            `json:"inherited_active"`
	ZoneServiceID   *string         `json:"zone_service_id,omitempty"`
	Status          *string         `json:"status,omitempty"`
	IsActive        *bool           `json:"is_active,omitempty"`
	Config          json.RawMessage `json:"config,omitempty"`
}

// GetZoneServices lists every service enabled for the Zone's own country
// (same enablement the public /services/tree would show), each annotated
// with its explicit zone_services override, if any — null means "inherits
// the country-level is_active".
func (h *VerticalsTreeHandler) GetZoneServices(w http.ResponseWriter, r *http.Request) {
	zoneID, err := uuid.Parse(chi.URLParam(r, "zoneId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	var countryID *string
	if err := h.db.WithContext(r.Context()).Raw(`SELECT country_id FROM zones WHERE id = ?`, zoneID).Scan(&countryID).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "could not resolve zone")
		return
	}
	if countryID == nil || *countryID == "" {
		response.Error(w, http.StatusBadRequest, "Zone has no resolved country")
		return
	}

	var rows []struct {
		ServiceID       string          `gorm:"column:service_id"`
		Slug            string          `gorm:"column:slug"`
		Name            string          `gorm:"column:name"`
		Icon            *string         `gorm:"column:icon"`
		InheritedActive bool            `gorm:"column:inherited_active"`
		ZoneServiceID   *string         `gorm:"column:zone_service_id"`
		Status          *string         `gorm:"column:status"`
		IsActive        *bool           `gorm:"column:is_active"`
		Config          json.RawMessage `gorm:"column:config"`
	}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT s.id AS service_id, s.slug, s.name, s.icon,
		       cs.is_active AS inherited_active,
		       zs.id AS zone_service_id, zs.status, zs.is_active, COALESCE(zs.config, '{}'::jsonb) AS config
		FROM services s
		JOIN country_services cs ON cs.service_id = s.id AND cs.country_id = ? AND cs.deleted_at IS NULL
		LEFT JOIN zone_services zs ON zs.service_id = s.id AND zs.zone_id = ? AND zs.deleted_at IS NULL
		WHERE s.deleted_at IS NULL AND s.status = 'active' AND cs.status = 'active'
		ORDER BY s.sort_order, s.name`, *countryID, zoneID).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "could not load zone services")
		return
	}

	out := make([]zoneServiceOut, 0, len(rows))
	for _, row := range rows {
		out = append(out, zoneServiceOut{
			ServiceID: row.ServiceID, Slug: row.Slug, Name: row.Name, Icon: row.Icon,
			InheritedActive: row.InheritedActive, ZoneServiceID: row.ZoneServiceID,
			Status: row.Status, IsActive: row.IsActive, Config: row.Config,
		})
	}
	response.Success(w, http.StatusOK, "Zone services", out)
}

// UpsertZoneService sets (or clears back to inherited, when status/is_active
// are omitted and no row exists yet) a Zone-specific override for one Service.
func (h *VerticalsTreeHandler) UpsertZoneService(w http.ResponseWriter, r *http.Request) {
	zoneID, err := uuid.Parse(chi.URLParam(r, "zoneId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid zone ID")
		return
	}
	serviceID, err := uuid.Parse(chi.URLParam(r, "serviceId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid service ID")
		return
	}
	var in struct {
		IsActive *bool           `json:"is_active"`
		Status   string          `json:"status"`
		Config   json.RawMessage `json:"config"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}
	status := "active"
	if !active {
		status = "inactive"
	}
	if in.Status != "" {
		if !validLifecycleStatus(in.Status) {
			response.Error(w, http.StatusBadRequest, "status must be active, inactive, or suspended")
			return
		}
		status = in.Status
		active = status == "active"
	}
	cfg := in.Config
	if len(cfg) == 0 {
		cfg = json.RawMessage(`{}`)
	}

	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO zone_services (id, zone_id, service_id, is_active, status, config, created_at, updated_at)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, ?::jsonb, now(), now())
		ON CONFLICT (zone_id, service_id) DO UPDATE SET
			is_active = EXCLUDED.is_active,
			status = EXCLUDED.status,
			config = EXCLUDED.config,
			deleted_at = NULL,
			updated_at = now()`,
		zoneID, serviceID, active, status, string(cfg),
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "could not save zone service: "+err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Zone service saved", map[string]any{
		"zone_id": zoneID, "service_id": serviceID, "is_active": active, "status": status,
	})
}

func nullIfEmptyPtr(p *string) any {
	if p == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*p)
	if trimmed == "" {
		return nil
	}
	return trimmed
}
