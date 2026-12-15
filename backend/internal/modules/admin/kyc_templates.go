package admin

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/kyc"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/lib/pq"
)

type kycTemplatePayload struct {
	Code               string   `json:"code"`
	Name               string   `json:"name"`
	Description        string   `json:"description"`
	CountryID          *string  `json:"country_id"`
	Vertical           string   `json:"vertical"`
	IsRequired         bool     `json:"is_required"`
	RequiresFile       bool     `json:"requires_file"`
	RequiresNumber     bool     `json:"requires_number"`
	NumberLabel        string   `json:"number_label"`
	RequiresIssueDate  bool     `json:"requires_issue_date"`
	RequiresExpiryDate bool     `json:"requires_expiry_date"`
	AcceptedMimeTypes  []string `json:"accepted_mime_types"`
	SortOrder          int      `json:"sort_order"`
	IsActive           *bool    `json:"is_active"`
}

func parseOptionalCountryID(raw *string) (*uuid.UUID, bool) {
	if raw == nil {
		return nil, true
	}
	s := strings.TrimSpace(*raw)
	if s == "" || strings.EqualFold(s, "global") || strings.EqualFold(s, "all") {
		return nil, true
	}
	id, err := uuid.Parse(s)
	if err != nil {
		return nil, false
	}
	return &id, true
}

// ListKYCTemplates serves GET /api/v1/admin/kyc-templates
func (h *AdminHandler) ListKYCTemplates(w http.ResponseWriter, r *http.Request) {
	countryParam := strings.TrimSpace(r.URL.Query().Get("country_id"))
	verticalParam := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("vertical")))
	includeInactive := strings.EqualFold(r.URL.Query().Get("include_inactive"), "true")

	q := h.db().WithContext(r.Context()).Table("kyc_document_templates t").
		Select("t.*, COALESCE(c.code, '') AS country_code, COALESCE(c.name, '') AS country_name").
		Joins("LEFT JOIN countries c ON c.id = t.country_id")

	if !includeInactive {
		q = q.Where("t.is_active = true")
	}
	if countryParam == "global" {
		q = q.Where("t.country_id IS NULL")
	} else if countryParam != "" && countryParam != "all" {
		if cid, err := uuid.Parse(countryParam); err == nil {
			q = q.Where("t.country_id = ?", cid)
		}
	}
	if verticalParam != "" && verticalParam != "all_filter" {
		q = q.Where("LOWER(t.vertical) = ?", verticalParam)
	}

	var rows []kyc.Template
	if err := q.Order("t.country_id NULLS FIRST, t.vertical ASC, t.sort_order ASC, t.name ASC").Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load KYC templates")
		return
	}
	if rows == nil {
		rows = []kyc.Template{}
	}
	response.Success(w, http.StatusOK, "KYC document templates", rows)
}

// GetKYCTemplate serves GET /api/v1/admin/kyc-templates/{id}
func (h *AdminHandler) GetKYCTemplate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid template ID")
		return
	}
	var row kyc.Template
	res := h.db().WithContext(r.Context()).Table("kyc_document_templates t").
		Select("t.*, COALESCE(c.code, '') AS country_code, COALESCE(c.name, '') AS country_name").
		Joins("LEFT JOIN countries c ON c.id = t.country_id").
		Where("t.id = ?", id).
		Scan(&row)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "KYC template not found")
		return
	}
	response.Success(w, http.StatusOK, "KYC template", row)
}

// CreateKYCTemplate serves POST /api/v1/admin/kyc-templates
func (h *AdminHandler) CreateKYCTemplate(w http.ResponseWriter, r *http.Request) {
	var in kycTemplatePayload
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	code := strings.ToLower(strings.TrimSpace(in.Code))
	name := strings.TrimSpace(in.Name)
	if !kyc.IsValidDocCode(code) {
		response.Error(w, http.StatusBadRequest, "Document code must be 2–64 lowercase letters, numbers, or underscores")
		return
	}
	if len(name) < 2 {
		response.Error(w, http.StatusBadRequest, "Template name is required")
		return
	}
	countryID, ok := parseOptionalCountryID(in.CountryID)
	if !ok {
		response.Error(w, http.StatusBadRequest, "Invalid country_id")
		return
	}
	vertical := strings.ToLower(strings.TrimSpace(in.Vertical))
	if vertical == "" {
		vertical = "all"
	}
	numberLabel := strings.TrimSpace(in.NumberLabel)
	if numberLabel == "" {
		numberLabel = "License / Registration Number"
	}
	mimes := in.AcceptedMimeTypes
	if len(mimes) == 0 {
		mimes = []string{"image/jpeg", "image/png", "application/pdf"}
	}
	isActive := true
	if in.IsActive != nil {
		isActive = *in.IsActive
	}
	sortOrder := in.SortOrder
	if sortOrder <= 0 {
		sortOrder = 100
	}

	tmpl := kyc.Template{
		Code:               code,
		Name:               name,
		Description:        strings.TrimSpace(in.Description),
		CountryID:          countryID,
		Vertical:           vertical,
		IsRequired:         in.IsRequired,
		RequiresFile:       in.RequiresFile,
		RequiresNumber:     in.RequiresNumber,
		NumberLabel:        numberLabel,
		RequiresIssueDate:  in.RequiresIssueDate,
		RequiresExpiryDate: in.RequiresExpiryDate,
		AcceptedMimeTypes:  pq.StringArray(mimes),
		SortOrder:          sortOrder,
		IsActive:           isActive,
	}
	if err := h.db().WithContext(r.Context()).Create(&tmpl).Error; err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(strings.ToLower(err.Error()), "unique") {
			response.Error(w, http.StatusConflict, "A template with this code already exists for this country & vertical")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to create KYC template")
		return
	}
	response.Success(w, http.StatusCreated, "KYC template created", tmpl)
}

// UpdateKYCTemplate serves PUT /api/v1/admin/kyc-templates/{id}
func (h *AdminHandler) UpdateKYCTemplate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid template ID")
		return
	}
	var in kycTemplatePayload
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	code := strings.ToLower(strings.TrimSpace(in.Code))
	name := strings.TrimSpace(in.Name)
	if !kyc.IsValidDocCode(code) {
		response.Error(w, http.StatusBadRequest, "Document code must be 2–64 lowercase letters, numbers, or underscores")
		return
	}
	if len(name) < 2 {
		response.Error(w, http.StatusBadRequest, "Template name is required")
		return
	}
	countryID, ok := parseOptionalCountryID(in.CountryID)
	if !ok {
		response.Error(w, http.StatusBadRequest, "Invalid country_id")
		return
	}
	vertical := strings.ToLower(strings.TrimSpace(in.Vertical))
	if vertical == "" {
		vertical = "all"
	}
	numberLabel := strings.TrimSpace(in.NumberLabel)
	if numberLabel == "" {
		numberLabel = "License / Registration Number"
	}
	mimes := in.AcceptedMimeTypes
	if len(mimes) == 0 {
		mimes = []string{"image/jpeg", "image/png", "application/pdf"}
	}
	isActive := true
	if in.IsActive != nil {
		isActive = *in.IsActive
	}
	sortOrder := in.SortOrder
	if sortOrder <= 0 {
		sortOrder = 100
	}

	res := h.db().WithContext(r.Context()).Exec(`
		UPDATE kyc_document_templates
		SET code = ?, name = ?, description = ?, country_id = ?, vertical = ?,
		    is_required = ?, requires_file = ?, requires_number = ?, number_label = ?,
		    requires_issue_date = ?, requires_expiry_date = ?, accepted_mime_types = ?,
		    sort_order = ?, is_active = ?, updated_at = now()
		WHERE id = ?
	`, code, name, strings.TrimSpace(in.Description), countryID, vertical,
		in.IsRequired, in.RequiresFile, in.RequiresNumber, numberLabel,
		in.RequiresIssueDate, in.RequiresExpiryDate, pq.StringArray(mimes),
		sortOrder, isActive, id)
	if res.Error != nil {
		if strings.Contains(strings.ToLower(res.Error.Error()), "duplicate") || strings.Contains(strings.ToLower(res.Error.Error()), "unique") {
			response.Error(w, http.StatusConflict, "Another template already uses this code for this country & vertical")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to update KYC template")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "KYC template not found")
		return
	}
	var updated kyc.Template
	_ = h.db().WithContext(r.Context()).Table("kyc_document_templates t").
		Select("t.*, COALESCE(c.code, '') AS country_code, COALESCE(c.name, '') AS country_name").
		Joins("LEFT JOIN countries c ON c.id = t.country_id").
		Where("t.id = ?", id).Scan(&updated).Error
	response.Success(w, http.StatusOK, "KYC template updated", updated)
}

// DeleteKYCTemplate serves DELETE /api/v1/admin/kyc-templates/{id}
func (h *AdminHandler) DeleteKYCTemplate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid template ID")
		return
	}
	res := h.db().WithContext(r.Context()).Exec(`DELETE FROM kyc_document_templates WHERE id = ?`, id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete KYC template")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "KYC template not found")
		return
	}
	response.Success(w, http.StatusOK, "KYC template deleted", nil)
}

// PublicResolveKYCTemplates serves GET /api/v1/kyc-templates?country_id=&country_code=&vertical=
func (h *AdminHandler) PublicResolveKYCTemplates(w http.ResponseWriter, r *http.Request) {
	var countryID *uuid.UUID
	if rawCID := strings.TrimSpace(r.URL.Query().Get("country_id")); rawCID != "" {
		if parsed, err := uuid.Parse(rawCID); err == nil {
			countryID = &parsed
		}
	}
	countryCode := strings.TrimSpace(r.URL.Query().Get("country_code"))
	if countryCode == "" {
		countryCode = strings.TrimSpace(r.Header.Get("X-Country-Code"))
	}
	verticalRaw := strings.TrimSpace(r.URL.Query().Get("vertical"))
	verticals := []string{}
	if verticalRaw != "" {
		verticals = strings.Split(verticalRaw, ",")
	}
	templates, err := kyc.ResolveRequiredKYCTemplates(r.Context(), h.db(), countryID, countryCode, verticals)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to resolve KYC templates")
		return
	}
	if templates == nil {
		templates = []kyc.Template{}
	}
	response.Success(w, http.StatusOK, "Resolved KYC templates", templates)
}

// GetStoreKYCDocuments serves GET /api/v1/admin/stores/{id}/kyc-documents
func (h *AdminHandler) GetStoreKYCDocuments(w http.ResponseWriter, r *http.Request) {
	storeID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid store ID")
		return
	}
	var docs []kyc.MerchantDocument
	if err := h.db().WithContext(r.Context()).Where("merchant_id = ?", storeID).Order("doc_code ASC").Find(&docs).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load store KYC documents")
		return
	}
	if docs == nil {
		docs = []kyc.MerchantDocument{}
	}
	response.Success(w, http.StatusOK, "Store KYC documents", docs)
}

// UpsertStoreKYCDocuments serves PUT /api/v1/admin/stores/{id}/kyc-documents
func (h *AdminHandler) UpsertStoreKYCDocuments(w http.ResponseWriter, r *http.Request) {
	storeID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid store ID")
		return
	}
	var body struct {
		Documents []kyc.DocumentInput `json:"documents"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if err := kyc.UpsertMerchantKYCDocuments(r.Context(), h.db(), &storeID, nil, body.Documents); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save store KYC documents")
		return
	}
	var docs []kyc.MerchantDocument
	_ = h.db().WithContext(r.Context()).Where("merchant_id = ?", storeID).Order("doc_code ASC").Find(&docs).Error
	response.Success(w, http.StatusOK, "Store KYC documents saved", docs)
}
