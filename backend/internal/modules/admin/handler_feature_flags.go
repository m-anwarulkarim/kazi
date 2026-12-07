package admin

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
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
	r.Get("/feature-flags", h.GetBusinessTypeFeatureFlags)
	r.Put("/feature-flags", h.SetBusinessTypeFeatureFlag)
	r.Put("/feature-flags/bulk", h.BulkSetBusinessTypeFeatureFlags)
	r.Get("/feature-flags/types", h.GetAllBusinessTypeFlags)
	r.Get("/feature-flags/merchants", h.SearchFeatureFlagMerchants)
	r.Get("/merchants/{id}/features", h.GetMerchantFeatureOverrides)
	r.Put("/merchants/{id}/features", h.SetMerchantFeatureOverride)
	r.Delete("/merchants/{id}/features", h.ResetAllMerchantFeatureOverrides)
	r.Delete("/merchants/{id}/features/{featureKey}", h.DeleteMerchantFeatureOverride)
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
		LEFT JOIN users u ON u.id = m.owner_id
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
	response.Success(w, http.StatusOK, "Merchant feature override removed", nil)
}
