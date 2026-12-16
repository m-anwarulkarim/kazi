package restaurant

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/kyc"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// computeDynamicMerchantMissingDocs resolves country+vertical required templates and returns missing codes.
// Falls back to legacy BD defaults only when no active templates exist for the scope.
func computeDynamicMerchantMissingDocs(ctx context.Context, db *gorm.DB, app *models.MerchantOnboardingApplication) []string {
	if app == nil || app.Status == models.MerchantOnboardingApproved {
		return []string{}
	}
	docs := make(map[string]string)
	if app.Documents != nil {
		_ = json.Unmarshal(app.Documents, &docs)
	}
	if db != nil {
		templates, err := kyc.ResolveRequiredKYCTemplates(ctx, db, nil, app.CountryCode, []string{app.BusinessType})
		if err == nil && len(templates) > 0 {
			var structured []kyc.MerchantDocument
			_ = db.WithContext(ctx).Where("application_id = ?", app.ID).Find(&structured).Error
			return kyc.ComputeMissingRequiredDocs(templates, docs, structured)
		}
	}
	return computeMerchantMissingDocs(app.Status, app.Documents)
}

func (h *RestaurantHandler) resolveUserMerchant(ctx context.Context, userID uuid.UUID) (*models.Merchant, error) {
	db := h.service.GetDB()
	var m models.Merchant
	if mid, ok := middleware.GetManagedMerchantID(ctx); ok {
		if err := db.WithContext(ctx).
			Preload("ExtraServices.Service").
			Where("id = ? AND deleted_at IS NULL", mid).
			First(&m).Error; err != nil {
			return nil, err
		}
		return &m, nil
	}
	if err := db.WithContext(ctx).
		Preload("ExtraServices.Service").
		Where("user_id = ? OR id IN (SELECT merchant_id FROM merchant_staff WHERE user_id = ? AND status = 'active')", userID, userID).
		Order("created_at ASC").
		First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

// GetMyKYCDocuments serves GET /api/v1/restaurants/my/kyc-documents
func (h *RestaurantHandler) GetMyKYCDocuments(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	merchant, err := h.resolveUserMerchant(r.Context(), userID)
	if err != nil || merchant == nil {
		response.Error(w, http.StatusNotFound, "Store not found")
		return
	}
	db := h.service.GetDB()
	var docs []kyc.MerchantDocument
	if err := db.WithContext(r.Context()).Where("merchant_id = ?", merchant.ID).Order("doc_code ASC").Find(&docs).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load KYC documents")
		return
	}
	if docs == nil {
		docs = []kyc.MerchantDocument{}
	}
	verticals := []string{}
	if merchant.BusinessType != nil && strings.TrimSpace(*merchant.BusinessType) != "" {
		verticals = append(verticals, *merchant.BusinessType)
	}
	for _, es := range merchant.ExtraServices {
		if es.Service != nil && strings.TrimSpace(es.Service.Slug) != "" {
			verticals = append(verticals, es.Service.Slug)
		}
	}
	templates, _ := kyc.ResolveRequiredKYCTemplates(r.Context(), db, merchant.CountryID, "", verticals)
	if templates == nil {
		templates = []kyc.Template{}
	}
	response.Success(w, http.StatusOK, "Merchant KYC documents", map[string]interface{}{
		"merchant_id": merchant.ID,
		"country_id":  merchant.CountryID,
		"templates":   templates,
		"documents":   docs,
	})
}

// UpsertMyKYCDocuments serves PUT /api/v1/restaurants/my/kyc-documents
func (h *RestaurantHandler) UpsertMyKYCDocuments(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	merchant, err := h.resolveUserMerchant(r.Context(), userID)
	if err != nil || merchant == nil {
		response.Error(w, http.StatusNotFound, "Store not found")
		return
	}
	var body struct {
		Documents []kyc.DocumentInput `json:"documents"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	// Merchants cannot self-approve documents
	for i := range body.Documents {
		body.Documents[i].Status = "pending"
	}
	db := h.service.GetDB()
	if err := kyc.UpsertMerchantKYCDocuments(r.Context(), db, &merchant.ID, nil, body.Documents); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save KYC documents")
		return
	}
	var docs []kyc.MerchantDocument
	_ = db.WithContext(r.Context()).Where("merchant_id = ?", merchant.ID).Order("doc_code ASC").Find(&docs).Error
	response.Success(w, http.StatusOK, "KYC documents saved", docs)
}
