package admin

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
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
	r.Get("/feature-flags/types", h.GetAllBusinessTypeFlags)
	r.Get("/merchants/{id}/features", h.GetMerchantFeatureOverrides)
	r.Put("/merchants/{id}/features", h.SetMerchantFeatureOverride)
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
