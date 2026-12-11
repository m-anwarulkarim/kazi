package admin

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/restaurant"
	"github.com/kazi/delivery-platform/internal/shared/localize"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// Built-in behaviour presets a business type can inherit (menu, KDS labels, registration fields).
var validBaseTypes = map[string]bool{
	"restaurant": true, "pharmacy": true, "grocery_mart": true, "cloud_kitchen": true,
}

var errSlugTaken = errors.New("a business type with this name already exists")

type adminBusinessType struct {
	ID               uuid.UUID   `json:"id" gorm:"column:id"`
	Slug             string      `json:"slug" gorm:"column:slug"`
	LabelEn          string      `json:"label_en" gorm:"column:label_en"`
	LabelBn          string      `json:"label_bn" gorm:"column:label_bn"`
	DescriptionEn    string      `json:"description_en" gorm:"column:description_en"`
	DescriptionBn    string      `json:"description_bn" gorm:"column:description_bn"`
	Icon             string      `json:"icon" gorm:"column:icon"`
	BaseType         string      `json:"base_type" gorm:"column:base_type"`
	SortOrder        int         `json:"sort_order" gorm:"column:sort_order"`
	IsActive         bool        `json:"is_active" gorm:"column:is_active"`
	IsSystem         bool        `json:"is_system" gorm:"column:is_system"`
	ParentID         *uuid.UUID  `json:"parent_id,omitempty" gorm:"column:parent_id"`
	AllowedCountries models.JSON `json:"allowed_countries" gorm:"column:allowed_countries"`
	AllowedCities    models.JSON `json:"allowed_cities" gorm:"column:allowed_cities"`
	DefaultMenus     models.JSON `json:"default_menus" gorm:"column:default_menus"`
	Translations     models.JSON `json:"translations,omitempty" gorm:"column:translations"`
	MerchantCount    int64       `json:"merchant_count" gorm:"column:merchant_count"`
	CreatedAt        time.Time   `json:"created_at" gorm:"column:created_at"`
}

type businessTypeInput struct {
	Slug             string          `json:"slug"`
	Label            string          `json:"label"`
	LabelEn          string          `json:"label_en"`
	LabelBn          string          `json:"label_bn"`
	Description      string          `json:"description"`
	DescriptionEn    string          `json:"description_en"`
	DescriptionBn    string          `json:"description_bn"`
	Translations     json.RawMessage `json:"translations,omitempty"`
	Icon             string          `json:"icon"`
	BaseType         string          `json:"base_type"`
	SortOrder        *int            `json:"sort_order"`
	IsActive         *bool           `json:"is_active"`
	ParentID         *string         `json:"parent_id"`
	AllowedCountries *[]string       `json:"allowed_countries"`
	AllowedCities    *[]string       `json:"allowed_cities"`
	DefaultMenus     *[]string       `json:"default_menus"`
}

type adminBusinessTypeRequest struct {
	ID              uuid.UUID  `json:"id" gorm:"column:id"`
	UserID          uuid.UUID  `json:"user_id" gorm:"column:user_id"`
	MerchantID      *uuid.UUID `json:"merchant_id" gorm:"column:merchant_id"`
	ApplicationID   *uuid.UUID `json:"application_id" gorm:"column:application_id"`
	RequestedName   string     `json:"requested_name" gorm:"column:requested_name"`
	Details         string     `json:"details" gorm:"column:details"`
	Status          string     `json:"status" gorm:"column:status"`
	ApprovedSlug    *string    `json:"approved_slug" gorm:"column:approved_slug"`
	RejectionReason *string    `json:"rejection_reason" gorm:"column:rejection_reason"`
	BusinessName    *string    `json:"business_name" gorm:"column:business_name"`
	ContactPhone    *string    `json:"contact_phone" gorm:"column:contact_phone"`
	CreatedAt       time.Time  `json:"created_at" gorm:"column:created_at"`
	ReviewedAt      *time.Time `json:"reviewed_at" gorm:"column:reviewed_at"`
}

func (h *AdminHandler) RegisterBusinessTypeRoutes(r chi.Router) {
	pView := middleware.RequireAdminPermission(h.service.GetDB(), h.service.GetRDB(), "merchants.view")
	pEdit := middleware.RequireAdminPermission(h.service.GetDB(), h.service.GetRDB(), "merchants.edit")
	pApprove := middleware.RequireAdminPermission(h.service.GetDB(), h.service.GetRDB(), "merchants.approve")
	r.With(pView).Get("/business-types", h.ListBusinessTypes)
	r.With(pEdit).Post("/business-types", h.CreateBusinessType)
	r.With(pEdit).Put("/business-types/{id}", h.UpdateBusinessType)
	r.With(pEdit).Delete("/business-types/{id}", h.DeleteBusinessType)
	r.With(pView).Get("/business-type-requests", h.ListBusinessTypeRequests)
	r.With(pApprove).Post("/business-type-requests/{id}/approve", h.ApproveBusinessTypeRequest)
	r.With(pApprove).Post("/business-type-requests/{id}/reject", h.RejectBusinessTypeRequest)
}

func (h *AdminHandler) ListBusinessTypes(w http.ResponseWriter, r *http.Request) {
	var rows []adminBusinessType
	err := h.db().WithContext(r.Context()).Raw(`
		SELECT bt.id, bt.slug, bt.label_en, bt.label_bn, bt.description_en, bt.description_bn,
		       bt.icon, bt.base_type, bt.sort_order, bt.is_active, bt.is_system,
		       bt.parent_id,
		       COALESCE(bt.allowed_countries, '[]'::jsonb) AS allowed_countries,
		       COALESCE(bt.allowed_cities, '[]'::jsonb) AS allowed_cities,
		       COALESCE(bt.default_menus, '[]'::jsonb) AS default_menus,
		       COALESCE(bt.translations, '{}'::jsonb) AS translations,
		       bt.created_at,
		       (SELECT COUNT(*) FROM merchants m WHERE m.business_type = bt.slug AND m.deleted_at IS NULL) AS merchant_count
		FROM business_types bt ORDER BY bt.sort_order, bt.label_en`).Scan(&rows).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load business types")
		return
	}
	response.Success(w, http.StatusOK, "Business types", rows)
}

func marshalStringSliceJSON(list *[]string, upper bool) string {
	if list == nil {
		return "[]"
	}
	cleaned := make([]string, 0, len(*list))
	seen := make(map[string]bool, len(*list))
	for _, s := range *list {
		v := strings.TrimSpace(s)
		if v == "" {
			continue
		}
		if upper {
			v = strings.ToUpper(v)
		}
		key := strings.ToLower(v)
		if !seen[key] {
			seen[key] = true
			cleaned = append(cleaned, v)
		}
	}
	b, err := json.Marshal(cleaned)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// insertBusinessType creates the type and copies the menu/feature flags of its base preset
// so the new type starts with the same sidebar the admin already configured for that preset.
func insertBusinessType(tx *gorm.DB, in businessTypeInput) (uuid.UUID, string, error) {
	primaryLabel := strings.TrimSpace(firstNonEmpty(in.Label, in.LabelEn))
	if len([]rune(primaryLabel)) < 2 || len([]rune(primaryLabel)) > 80 {
		return uuid.Nil, "", errors.New("label must be 2-80 characters")
	}
	primaryDesc := strings.TrimSpace(firstNonEmpty(in.Description, in.DescriptionEn))
	labelBn := localize.ResolveBnField(primaryLabel, in.LabelBn, "", false)
	descBn := localize.ResolveBnField(primaryDesc, in.DescriptionBn, "", false)
	translations := localize.MergeTranslation(nil, map[string]string{
		"label":       primaryLabel,
		"description": primaryDesc,
	}, in.Translations)

	base := strings.TrimSpace(in.BaseType)
	if base == "" {
		base = "restaurant"
	}
	if !validBaseTypes[base] {
		return uuid.Nil, "", errors.New("base_type must be one of restaurant, pharmacy, grocery_mart, cloud_kitchen")
	}
	slug := restaurant.SlugifyBusinessType(firstNonEmpty(in.Slug, primaryLabel))
	if slug == "" || slug == restaurant.CustomBusinessTypeSlug {
		return uuid.Nil, "", errors.New("could not derive a valid slug; use Latin letters/digits in the slug or label")
	}
	var exists int64
	if err := tx.Table("business_types").Where("slug = ?", slug).Count(&exists).Error; err != nil {
		return uuid.Nil, "", err
	}
	if exists > 0 {
		return uuid.Nil, "", errSlugTaken
	}
	icon := firstNonEmpty(strings.TrimSpace(in.Icon), "store")
	sortOrder := 100
	if in.SortOrder != nil {
		sortOrder = *in.SortOrder
	}
	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}
	var parentID *uuid.UUID
	if in.ParentID != nil && strings.TrimSpace(*in.ParentID) != "" {
		pid, err := uuid.Parse(strings.TrimSpace(*in.ParentID))
		if err != nil {
			return uuid.Nil, "", errors.New("invalid parent_id")
		}
		parentID = &pid
	}
	allowedCountriesJSON := marshalStringSliceJSON(in.AllowedCountries, true)
	allowedCitiesJSON := marshalStringSliceJSON(in.AllowedCities, false)
	defaultMenusJSON := marshalStringSliceJSON(in.DefaultMenus, false)

	var id uuid.UUID
	err := tx.Raw(`
		INSERT INTO business_types (slug, label_en, label_bn, description_en, description_bn, icon, base_type, sort_order, is_active, parent_id, allowed_countries, allowed_cities, default_menus, translations)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?::jsonb, ?::jsonb, ?::jsonb) RETURNING id`,
		slug, primaryLabel, labelBn, primaryDesc, descBn,
		icon, base, sortOrder, active, parentID, allowedCountriesJSON, allowedCitiesJSON, defaultMenusJSON, string(translations)).Scan(&id).Error
	if err != nil {
		return uuid.Nil, "", err
	}
	err = tx.Exec(`
		INSERT INTO business_type_feature_flags (business_type, feature_key, enabled)
		SELECT ?, feature_key, enabled FROM business_type_feature_flags WHERE business_type = ?
		ON CONFLICT DO NOTHING`, slug, base).Error
	return id, slug, err
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func (h *AdminHandler) CreateBusinessType(w http.ResponseWriter, r *http.Request) {
	var in businessTypeInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	var id uuid.UUID
	var slug string
	err := h.db().WithContext(r.Context()).Transaction(func(tx *gorm.DB) (e error) {
		id, slug, e = insertBusinessType(tx, in)
		return e
	})
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, errSlugTaken) {
			status = http.StatusConflict
		}
		response.Error(w, status, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Business type created", map[string]interface{}{"id": id, "slug": slug})
}

func (h *AdminHandler) UpdateBusinessType(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	var in businessTypeInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if in.BaseType != "" && !validBaseTypes[in.BaseType] {
		response.Error(w, http.StatusBadRequest, "Invalid base_type")
		return
	}
	primaryLabel := strings.TrimSpace(firstNonEmpty(in.Label, in.LabelEn))
	primaryDesc := strings.TrimSpace(firstNonEmpty(in.Description, in.DescriptionEn))
	if l := len([]rune(primaryLabel)); primaryLabel != "" && (l < 2 || l > 80) {
		response.Error(w, http.StatusBadRequest, "label must be 2-80 characters")
		return
	}
	var cur struct {
		ID            uuid.UUID   `gorm:"column:id"`
		LabelBn       string      `gorm:"column:label_bn"`
		DescriptionBn string      `gorm:"column:description_bn"`
		Translations  models.JSON `gorm:"column:translations"`
	}
	if err := h.db().WithContext(r.Context()).Raw(`
		SELECT id, COALESCE(label_bn, '') AS label_bn, COALESCE(description_bn, '') AS description_bn,
		       COALESCE(translations, '{}'::jsonb) AS translations
		FROM business_types WHERE id = ?`, id).Scan(&cur).Error; err != nil || cur.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Business type not found")
		return
	}
	updateLabelBn := primaryLabel != "" || strings.TrimSpace(in.LabelBn) != ""
	resolvedLabelBn := cur.LabelBn
	if updateLabelBn {
		resolvedLabelBn = localize.ResolveBnField(primaryLabel, in.LabelBn, cur.LabelBn, true)
	}
	updateDescBn := primaryDesc != "" || strings.TrimSpace(in.DescriptionBn) != ""
	resolvedDescBn := cur.DescriptionBn
	if updateDescBn {
		resolvedDescBn = localize.ResolveBnField(primaryDesc, in.DescriptionBn, cur.DescriptionBn, true)
	}
	mergedTranslations := localize.MergeTranslation([]byte(cur.Translations), map[string]string{
		"label":       primaryLabel,
		"description": primaryDesc,
	}, in.Translations)

	// The slug is the stable key (merchants + feature flags reference it), so it is never changed here.
	updateParent := false
	var parentID *uuid.UUID
	if in.ParentID != nil {
		updateParent = true
		trimmed := strings.TrimSpace(*in.ParentID)
		if trimmed != "" {
			pid, pErr := uuid.Parse(trimmed)
			if pErr != nil || pid == id {
				response.Error(w, http.StatusBadRequest, "Invalid parent_id")
				return
			}
			parentID = &pid
		}
	}
	var allowedCountriesJSON *string
	if in.AllowedCountries != nil {
		s := marshalStringSliceJSON(in.AllowedCountries, true)
		allowedCountriesJSON = &s
	}
	var allowedCitiesJSON *string
	if in.AllowedCities != nil {
		s := marshalStringSliceJSON(in.AllowedCities, false)
		allowedCitiesJSON = &s
	}
	var defaultMenusJSON *string
	if in.DefaultMenus != nil {
		s := marshalStringSliceJSON(in.DefaultMenus, false)
		defaultMenusJSON = &s
	}

	res := h.db().WithContext(r.Context()).Exec(`
		UPDATE business_types SET
			label_en = COALESCE(NULLIF(?, ''), label_en),
			label_bn = CASE WHEN ? THEN ? ELSE label_bn END,
			description_en = CASE WHEN ? <> '' THEN ? ELSE description_en END,
			description_bn = CASE WHEN ? THEN ? ELSE description_bn END,
			translations = ?::jsonb,
			icon = COALESCE(NULLIF(?, ''), icon),
			base_type = COALESCE(NULLIF(?, ''), base_type),
			sort_order = COALESCE(?, sort_order),
			is_active = COALESCE(?, is_active),
			parent_id = CASE WHEN ? THEN ? ELSE parent_id END,
			allowed_countries = COALESCE(?::jsonb, allowed_countries),
			allowed_cities = COALESCE(?::jsonb, allowed_cities),
			default_menus = COALESCE(?::jsonb, default_menus),
			updated_at = now()
		WHERE id = ?`,
		primaryLabel,
		updateLabelBn, resolvedLabelBn,
		primaryDesc, primaryDesc,
		updateDescBn, resolvedDescBn,
		string(mergedTranslations),
		strings.TrimSpace(in.Icon), in.BaseType, in.SortOrder, in.IsActive,
		updateParent, parentID, allowedCountriesJSON, allowedCitiesJSON, defaultMenusJSON, id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update business type")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Business type not found")
		return
	}
	response.Success(w, http.StatusOK, "Business type updated", nil)
}

func (h *AdminHandler) DeleteBusinessType(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	var bt adminBusinessType
	row := h.db().WithContext(r.Context()).Raw(`
		SELECT id, slug, is_system,
		       (SELECT COUNT(*) FROM merchants m WHERE m.business_type = business_types.slug AND m.deleted_at IS NULL) AS merchant_count
		FROM business_types WHERE id = ?`, id).Scan(&bt)
	if row.Error != nil || bt.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Business type not found")
		return
	}
	if bt.IsSystem {
		response.Error(w, http.StatusBadRequest, "Built-in business types cannot be deleted. Deactivate it instead.")
		return
	}
	if bt.MerchantCount > 0 {
		response.Error(w, http.StatusConflict, "Merchants are using this type. Deactivate it instead of deleting.")
		return
	}
	err = h.db().WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`DELETE FROM business_type_feature_flags WHERE business_type = ?`, bt.Slug).Error; err != nil {
			return err
		}
		return tx.Exec(`DELETE FROM business_types WHERE id = ?`, id).Error
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete business type")
		return
	}
	response.Success(w, http.StatusOK, "Business type deleted", nil)
}

func (h *AdminHandler) ListBusinessTypeRequests(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	var rows []adminBusinessTypeRequest
	err := h.db().WithContext(r.Context()).Raw(`
		SELECT q.id, q.user_id, q.merchant_id, q.application_id, q.requested_name, q.details, q.status,
		       bt.slug AS approved_slug, q.rejection_reason, q.reviewed_at, q.created_at,
		       m.business_name AS business_name, m.phone AS contact_phone
		FROM business_type_requests q
		LEFT JOIN business_types bt ON bt.id = q.business_type_id
		LEFT JOIN merchants m ON m.id = q.merchant_id
		WHERE (? = '' OR q.status = ?)
		ORDER BY (q.status = 'pending') DESC, q.created_at DESC
		LIMIT 200`, status, status).Scan(&rows).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load requests")
		return
	}
	response.Success(w, http.StatusOK, "Business type requests", rows)
}

type approveBusinessTypeRequest struct {
	businessTypeInput
	// ExistingSlug maps the request onto a type that already exists instead of creating a new one.
	ExistingSlug string `json:"existing_slug"`
}

func (h *AdminHandler) ApproveBusinessTypeRequest(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	reviewerID := middleware.GetUserID(r)
	if reviewerID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	var in approveBusinessTypeRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	var slug string
	err = h.db().WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var req adminBusinessTypeRequest
		if err := tx.Raw(`SELECT id, merchant_id, application_id, requested_name, status
			FROM business_type_requests WHERE id = ? FOR UPDATE`, id).Scan(&req).Error; err != nil {
			return err
		}
		if req.ID == uuid.Nil {
			return gorm.ErrRecordNotFound
		}
		if req.Status != "pending" {
			return errors.New("this request was already reviewed")
		}

		var typeID uuid.UUID
		if ex := strings.ToLower(strings.TrimSpace(in.ExistingSlug)); ex != "" {
			if err := tx.Raw(`SELECT id, slug FROM business_types WHERE slug = ? AND is_active = true`, ex).Row().Scan(&typeID, &slug); err != nil {
				return errors.New("selected existing business type was not found or is inactive")
			}
		} else {
			in.LabelEn = firstNonEmpty(in.Label, in.LabelEn, req.RequestedName)
			newID, newSlug, err := insertBusinessType(tx, in.businessTypeInput)
			if err != nil {
				return err
			}
			typeID, slug = newID, newSlug
		}

		if req.MerchantID != nil {
			if err := tx.Exec(`UPDATE merchants SET business_type = ?, updated_at = now() WHERE id = ?`, slug, *req.MerchantID).Error; err != nil {
				return err
			}
		}
		if req.ApplicationID != nil {
			if err := tx.Exec(`UPDATE merchant_onboarding_applications SET business_type = ?, updated_at = now() WHERE id = ?`, slug, *req.ApplicationID).Error; err != nil {
				return err
			}
		}
		return tx.Exec(`UPDATE business_type_requests
			SET status = 'approved', business_type_id = ?, reviewer_id = ?, reviewed_at = now() WHERE id = ?`,
			typeID, reviewerID, id).Error
	})
	if err != nil {
		status := http.StatusBadRequest
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			status = http.StatusNotFound
		case errors.Is(err, errSlugTaken):
			status = http.StatusConflict
		}
		response.Error(w, status, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Request approved", map[string]string{"slug": slug})
}

func (h *AdminHandler) RejectBusinessTypeRequest(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	reviewerID := middleware.GetUserID(r)
	if reviewerID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	res := h.db().WithContext(r.Context()).Exec(`
		UPDATE business_type_requests
		SET status = 'rejected', rejection_reason = NULLIF(?, ''), reviewer_id = ?, reviewed_at = now()
		WHERE id = ? AND status = 'pending'`, strings.TrimSpace(body.Reason), reviewerID, id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to reject request")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Pending request not found")
		return
	}
	response.Success(w, http.StatusOK, "Request rejected", nil)
}
