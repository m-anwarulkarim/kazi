package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

type businessTypeFeatureFlag struct {
	ID           uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	BusinessType string    `json:"business_type"`
	FeatureKey   string    `json:"feature_key"`
	Enabled      bool      `json:"enabled"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (businessTypeFeatureFlag) TableName() string { return "business_type_feature_flags" }

type merchantFeatureOverride struct {
	ID         uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MerchantID uuid.UUID `json:"merchant_id"`
	FeatureKey string    `json:"feature_key"`
	Enabled    bool      `json:"enabled"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (merchantFeatureOverride) TableName() string { return "merchant_feature_overrides" }

func (h *AdminHandler) RegisterFeatureFlagRoutes(r chi.Router) {
	pView := middleware.RequireAdminPermission(h.service.GetDB(), h.service.GetRDB(), "platform.view")
	pEdit := middleware.RequireAdminPermission(h.service.GetDB(), h.service.GetRDB(), "platform.edit")
	r.With(pView).Get("/feature-flags", h.GetBusinessTypeFeatureFlags)
	r.With(pEdit).Put("/feature-flags", h.SetBusinessTypeFeatureFlag)
	r.With(pEdit).Put("/feature-flags/bulk", h.BulkSetBusinessTypeFeatureFlags)
	r.With(pView).Get("/feature-flags/types", h.GetAllBusinessTypeFlags)
	r.With(pView).Get("/feature-flags/services", h.GetFeatureFlagServices)
	r.With(pView).Get("/feature-flags/summary", h.GetFeatureFlagSummary)
	r.With(pView).Get("/feature-flags/merchants", h.SearchFeatureFlagMerchants)
	r.With(pEdit).Post("/feature-flags/merchants/bulk", h.BulkSetMerchantFeatureOverrides)
	r.With(pView).Get("/merchants/{id}/features", h.GetMerchantFeatureOverrides)
	r.With(pEdit).Put("/merchants/{id}/features", h.SetMerchantFeatureOverride)
	r.With(pEdit).Delete("/merchants/{id}/features", h.ResetAllMerchantFeatureOverrides)
	r.With(pEdit).Delete("/merchants/{id}/features/{featureKey}", h.DeleteMerchantFeatureOverride)
}

func (h *AdminHandler) logFeatureFlagAudit(r *http.Request, action, details string, entityID *uuid.UUID) {
	db := h.service.GetDB()
	if db == nil {
		return
	}
	uid := middleware.GetUserID(r)
	userName := "Admin"
	if uid != uuid.Nil {
		_ = db.WithContext(r.Context()).Raw(`SELECT COALESCE(full_name, 'Admin') FROM users WHERE id = ?`, uid).Scan(&userName).Error
	}
	_ = db.WithContext(r.Context()).Exec(`
		INSERT INTO activity_logs (id, user_id, user_name, user_role, action, details, entity_type, entity_id, badge, badge_color, created_at)
		VALUES (gen_random_uuid(), ?, ?, 'admin', ?, ?, 'feature_flag', ?, 'FEATURE', 'indigo', now())
	`, uid, userName, action, details, entityID).Error
}

func (h *AdminHandler) GetFeatureFlagSummary(w http.ResponseWriter, r *http.Request) {
	db := h.service.GetDB()
	ctx := r.Context()

	type countRow struct {
		BusinessType string `gorm:"column:business_type"`
		Count        int64  `gorm:"column:cnt"`
	}
	var countRows []countRow
	_ = db.WithContext(ctx).Raw(`
		SELECT COALESCE(NULLIF(business_type, ''), 'restaurant') AS business_type, COUNT(*) AS cnt
		FROM merchants
		WHERE deleted_at IS NULL
		GROUP BY 1
	`).Scan(&countRows).Error

	merchantCounts := map[string]int64{}
	for _, cr := range countRows {
		merchantCounts[cr.BusinessType] = cr.Count
	}

	type auditRow struct {
		ID        uuid.UUID `json:"id" gorm:"column:id"`
		UserName  string    `json:"user_name" gorm:"column:user_name"`
		Action    string    `json:"action" gorm:"column:action"`
		Details   string    `json:"details" gorm:"column:details"`
		CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
	}
	var recent []auditRow
	_ = db.WithContext(ctx).Raw(`
		SELECT id, COALESCE(user_name, 'Admin') AS user_name, action, COALESCE(details, '') AS details, created_at
		FROM activity_logs
		WHERE entity_type = 'feature_flag'
		ORDER BY created_at DESC
		LIMIT 15
	`).Scan(&recent).Error
	if recent == nil {
		recent = []auditRow{}
	}

	response.Success(w, http.StatusOK, "Feature flag summary", map[string]interface{}{
		"merchant_counts": merchantCounts,
		"recent_changes":  recent,
	})
}

func (h *AdminHandler) BulkSetMerchantFeatureOverrides(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MerchantIDs []string `json:"merchant_ids"`
		FeatureKey  string   `json:"feature_key"`
		Mode        string   `json:"mode"` // "on" | "off" | "default"
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	fk := strings.TrimSpace(req.FeatureKey)
	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if fk == "" || len(req.MerchantIDs) == 0 || (mode != "on" && mode != "off" && mode != "default") {
		response.Error(w, http.StatusBadRequest, "merchant_ids, feature_key, and mode (on|off|default) are required")
		return
	}

	ids := make([]uuid.UUID, 0, len(req.MerchantIDs))
	for _, raw := range req.MerchantIDs {
		if id, err := uuid.Parse(strings.TrimSpace(raw)); err == nil {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		response.Error(w, http.StatusBadRequest, "No valid merchant IDs provided")
		return
	}

	db := h.service.GetDB()
	err := db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if mode == "default" {
			return tx.Where("merchant_id IN ? AND feature_key = ?", ids, fk).Delete(&merchantFeatureOverride{}).Error
		}
		enabled := mode == "on"
		for _, mid := range ids {
			if err := tx.Exec(`
				INSERT INTO merchant_feature_overrides (merchant_id, feature_key, enabled, updated_at)
				VALUES (?, ?, ?, now())
				ON CONFLICT (merchant_id, feature_key)
				DO UPDATE SET enabled = EXCLUDED.enabled, updated_at = now()
			`, mid, fk, enabled).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to apply bulk merchant overrides")
		return
	}

	h.logFeatureFlagAudit(r, "BULK_MERCHANT_OVERRIDE",
		fmt.Sprintf("Set %s to %s for %d merchant(s)", fk, strings.ToUpper(mode), len(ids)), nil)

	response.Success(w, http.StatusOK, "Bulk merchant overrides applied", map[string]interface{}{
		"updated":     len(ids),
		"feature_key": fk,
		"mode":        mode,
	})
}

func (h *AdminHandler) GetBusinessTypeFeatureFlags(w http.ResponseWriter, r *http.Request) {
	bt := r.URL.Query().Get("business_type")
	if bt == "" {
		response.Error(w, http.StatusBadRequest, "business_type query param required")
		return
	}
	db := h.service.GetDB()
	var flags []businessTypeFeatureFlag
	if err := db.WithContext(r.Context()).Where("business_type = ?", bt).Find(&flags).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch feature flags")
		return
	}
	response.Success(w, http.StatusOK, "Feature flags retrieved", flags)
}

// featureFlagServiceRow is the Feature Management service picker's shape —
// the merged `services` JOIN `verticals` tree plus any legacy business_types
// slug that still has merchants on it, so Feature Management never drifts
// out of sync with /admin/verticals-tree.
type featureFlagServiceRow struct {
	Slug          string `json:"slug" gorm:"column:slug"`
	Name          string `json:"name" gorm:"column:name"`
	VerticalSlug  string `json:"vertical_slug" gorm:"column:vertical_slug"`
	VerticalName  string `json:"vertical_name" gorm:"column:vertical_name"`
	Icon          string `json:"icon" gorm:"column:icon"`
	MerchantCount int64  `json:"merchant_count" gorm:"column:merchant_count"`
}

func (h *AdminHandler) GetFeatureFlagServices(w http.ResponseWriter, r *http.Request) {
	db := h.service.GetDB()
	var rows []featureFlagServiceRow
	if err := db.WithContext(r.Context()).Raw(`
		SELECT s.slug AS slug, s.name AS name,
		       v.slug AS vertical_slug, v.name AS vertical_name,
		       COALESCE(s.icon, '') AS icon,
		       COALESCE(mc.cnt, 0) AS merchant_count
		FROM services s
		JOIN verticals v ON v.id = s.vertical_id
		LEFT JOIN (
			SELECT business_type, COUNT(*) AS cnt
			FROM merchants
			WHERE deleted_at IS NULL
			GROUP BY business_type
		) mc ON mc.business_type = s.slug
		WHERE s.is_active = true
		UNION
		SELECT bt.slug AS slug, bt.name AS name,
		       'legacy' AS vertical_slug, 'Legacy' AS vertical_name,
		       '' AS icon,
		       COALESCE(mc.cnt, 0) AS merchant_count
		FROM business_types bt
		JOIN (
			SELECT business_type, COUNT(*) AS cnt
			FROM merchants
			WHERE deleted_at IS NULL
			GROUP BY business_type
		) mc ON mc.business_type = bt.slug
		WHERE bt.slug NOT IN (SELECT slug FROM services)
		ORDER BY vertical_slug, slug
	`).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch services")
		return
	}
	if rows == nil {
		rows = []featureFlagServiceRow{}
	}
	response.Success(w, http.StatusOK, "Services retrieved", rows)
}

func (h *AdminHandler) GetAllBusinessTypeFlags(w http.ResponseWriter, r *http.Request) {
	db := h.service.GetDB()
	var flags []businessTypeFeatureFlag
	if err := db.WithContext(r.Context()).Order("business_type, feature_key").Find(&flags).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch feature flags")
		return
	}
	response.Success(w, http.StatusOK, "All feature flags retrieved", flags)
}

func (h *AdminHandler) SetBusinessTypeFeatureFlag(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BusinessType string `json:"business_type"`
		FeatureKey   string `json:"feature_key"`
		Enabled      bool   `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.BusinessType == "" || req.FeatureKey == "" {
		response.Error(w, http.StatusBadRequest, "business_type and feature_key are required")
		return
	}

	db := h.service.GetDB()
	result := db.WithContext(r.Context()).Exec(`
		INSERT INTO business_type_feature_flags (business_type, feature_key, enabled, updated_at)
		VALUES (?, ?, ?, now())
		ON CONFLICT (business_type, feature_key)
		DO UPDATE SET enabled = EXCLUDED.enabled, updated_at = now()
	`, req.BusinessType, req.FeatureKey, req.Enabled)
	if result.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to set feature flag")
		return
	}
	h.logFeatureFlagAudit(r, "SET_TYPE_FEATURE",
		fmt.Sprintf("%s.%s -> %v", req.BusinessType, req.FeatureKey, req.Enabled), nil)
	response.Success(w, http.StatusOK, "Feature flag updated", map[string]interface{}{
		"business_type": req.BusinessType,
		"feature_key":   req.FeatureKey,
		"enabled":       req.Enabled,
	})
}

func (h *AdminHandler) BulkSetBusinessTypeFeatureFlags(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BusinessType string          `json:"business_type"`
		Flags        map[string]bool `json:"flags"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	bt := strings.TrimSpace(req.BusinessType)
	if bt == "" || len(req.Flags) == 0 {
		response.Error(w, http.StatusBadRequest, "business_type and flags are required")
		return
	}

	db := h.service.GetDB()
	err := db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		for key, enabled := range req.Flags {
			k := strings.TrimSpace(key)
			if k == "" {
				continue
			}
			if err := tx.Exec(`
				INSERT INTO business_type_feature_flags (business_type, feature_key, enabled, updated_at)
				VALUES (?, ?, ?, now())
				ON CONFLICT (business_type, feature_key)
				DO UPDATE SET enabled = EXCLUDED.enabled, updated_at = now()
			`, bt, k, enabled).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save feature flags")
		return
	}
	h.logFeatureFlagAudit(r, "BULK_TYPE_FEATURES",
		fmt.Sprintf("Updated %d feature defaults for %s", len(req.Flags), bt), nil)
	response.Success(w, http.StatusOK, "Feature flags saved", map[string]interface{}{
		"business_type": bt,
		"updated":       len(req.Flags),
	})
}

func (h *AdminHandler) SearchFeatureFlagMerchants(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("search"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 60 {
		limit = 24
	}
	onlyOverridden := r.URL.Query().Get("overridden") == "1"

	where := `m.deleted_at IS NULL`
	args := []interface{}{}
	if q != "" {
		like := "%" + q + "%"
		where += ` AND (m.business_name ILIKE ? OR COALESCE(m.phone, '') ILIKE ? OR COALESCE(u.phone, '') ILIKE ? OR COALESCE(m.business_type, '') ILIKE ?)`
		args = append(args, like, like, like, like)
	}
	if onlyOverridden {
		where += ` AND COALESCE(ov.override_count, 0) > 0`
	}
	args = append(args, limit)

	type row struct {
		ID            uuid.UUID `json:"id" gorm:"column:id"`
		BusinessName  string    `json:"business_name" gorm:"column:business_name"`
		BusinessType  string    `json:"business_type" gorm:"column:business_type"`
		Phone         string    `json:"phone" gorm:"column:phone"`
		LogoURL       string    `json:"logo_url" gorm:"column:logo_url"`
		Status        string    `json:"status" gorm:"column:status"`
		OverrideCount int       `json:"override_count" gorm:"column:override_count"`
	}
	var items []row
	db := h.service.GetDB()
	if err := db.WithContext(r.Context()).Raw(`
		SELECT m.id,
		       COALESCE(m.business_name, 'Unnamed Store') AS business_name,
		       COALESCE(NULLIF(m.business_type, ''), 'restaurant') AS business_type,
		       COALESCE(NULLIF(m.phone, ''), u.phone, '') AS phone,
		       COALESCE(m.logo_url, '') AS logo_url,
		       COALESCE(m.status, 'active') AS status,
		       COALESCE(ov.override_count, 0) AS override_count
		FROM merchants m
		LEFT JOIN users u ON u.id = m.user_id
		LEFT JOIN (
			SELECT merchant_id, COUNT(*) AS override_count
			FROM merchant_feature_overrides
			GROUP BY merchant_id
		) ov ON ov.merchant_id = m.id
		WHERE `+where+`
		ORDER BY COALESCE(ov.override_count, 0) DESC, m.created_at DESC
		LIMIT ?
	`, args...).Scan(&items).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to search merchants")
		return
	}
	if items == nil {
		items = []row{}
	}
	response.Success(w, http.StatusOK, "Merchants retrieved", items)
}

func (h *AdminHandler) ResetAllMerchantFeatureOverrides(w http.ResponseWriter, r *http.Request) {
	merchantID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant ID")
		return
	}
	db := h.service.GetDB()
	if err := db.WithContext(r.Context()).
		Where("merchant_id = ?", merchantID).
		Delete(&merchantFeatureOverride{}).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to reset merchant overrides")
		return
	}
	h.logFeatureFlagAudit(r, "RESET_MERCHANT_OVERRIDES",
		fmt.Sprintf("Reset all feature overrides for merchant %s", merchantID.String()[:8]), &merchantID)
	response.Success(w, http.StatusOK, "All merchant overrides reset to business-type defaults", nil)
}

func (h *AdminHandler) GetMerchantFeatureOverrides(w http.ResponseWriter, r *http.Request) {
	merchantID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant ID")
		return
	}
	db := h.service.GetDB()
	var overrides []merchantFeatureOverride
	if err := db.WithContext(r.Context()).Where("merchant_id = ?", merchantID).Find(&overrides).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch merchant overrides")
		return
	}
	response.Success(w, http.StatusOK, "Merchant feature overrides retrieved", overrides)
}

func (h *AdminHandler) SetMerchantFeatureOverride(w http.ResponseWriter, r *http.Request) {
	merchantID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant ID")
		return
	}
	var req struct {
		FeatureKey string `json:"feature_key"`
		Enabled    bool   `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.FeatureKey == "" {
		response.Error(w, http.StatusBadRequest, "feature_key is required")
		return
	}

	db := h.service.GetDB()
	result := db.WithContext(r.Context()).Exec(`
		INSERT INTO merchant_feature_overrides (merchant_id, feature_key, enabled, updated_at)
		VALUES (?, ?, ?, now())
		ON CONFLICT (merchant_id, feature_key)
		DO UPDATE SET enabled = EXCLUDED.enabled, updated_at = now()
	`, merchantID, req.FeatureKey, req.Enabled)
	if result.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to set merchant override")
		return
	}
	h.logFeatureFlagAudit(r, "SET_MERCHANT_OVERRIDE",
		fmt.Sprintf("Merchant %s: %s -> %v", merchantID.String()[:8], req.FeatureKey, req.Enabled), &merchantID)
	response.Success(w, http.StatusOK, "Merchant feature override updated", map[string]interface{}{
		"merchant_id": merchantID,
		"feature_key": req.FeatureKey,
		"enabled":     req.Enabled,
	})
}

func (h *AdminHandler) DeleteMerchantFeatureOverride(w http.ResponseWriter, r *http.Request) {
	merchantID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant ID")
		return
	}
	featureKey := chi.URLParam(r, "featureKey")
	if featureKey == "" {
		response.Error(w, http.StatusBadRequest, "featureKey is required")
		return
	}

	db := h.service.GetDB()
	result := db.WithContext(r.Context()).
		Where("merchant_id = ? AND feature_key = ?", merchantID, featureKey).
		Delete(&merchantFeatureOverride{})
	if result.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete merchant override")
		return
	}
	h.logFeatureFlagAudit(r, "REMOVE_MERCHANT_OVERRIDE",
		fmt.Sprintf("Merchant %s: restored %s to default", merchantID.String()[:8], featureKey), &merchantID)
	response.Success(w, http.StatusOK, "Merchant feature override removed", nil)
}
