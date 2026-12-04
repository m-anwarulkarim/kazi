package admin

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type adminChangeRequest struct {
	ID              uuid.UUID   `json:"id" gorm:"column:id"`
	ApplicationID   uuid.UUID   `json:"application_id" gorm:"column:application_id"`
	UserID          uuid.UUID   `json:"user_id" gorm:"column:user_id"`
	Changes         models.JSON `json:"changes" gorm:"column:changes;type:jsonb"`
	Status          string      `json:"status" gorm:"column:status"`
	RejectionReason *string     `json:"rejection_reason,omitempty" gorm:"column:rejection_reason"`
	ReviewedAt      *time.Time  `json:"reviewed_at,omitempty" gorm:"column:reviewed_at"`
	CreatedAt       time.Time   `json:"created_at" gorm:"column:created_at"`
	BusinessName    string      `json:"business_name" gorm:"column:business_name"`
	ApplicantName   string      `json:"applicant_name" gorm:"column:applicant_name"`
	ApplicantPhone  string      `json:"applicant_phone" gorm:"column:applicant_phone"`
}

func (h *AdminHandler) RegisterChangeRequestRoutes(r chi.Router) {
	r.Get("/merchant-change-requests", h.ListMerchantChangeRequests)
	r.Post("/merchant-change-requests/{id}/approve", h.ApproveMerchantChangeRequest)
	r.Post("/merchant-change-requests/{id}/reject", h.RejectMerchantChangeRequest)
}

func (h *AdminHandler) ListMerchantChangeRequests(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	var rows []adminChangeRequest
	err := h.db().WithContext(r.Context()).Raw(`
		SELECT q.id, q.application_id, q.user_id, q.changes, q.status, q.rejection_reason, q.reviewed_at, q.created_at,
		       a.business_name, COALESCE(u.full_name, '') AS applicant_name, COALESCE(u.phone, '') AS applicant_phone
		FROM merchant_change_requests q
		JOIN merchant_onboarding_applications a ON a.id = q.application_id
		LEFT JOIN users u ON u.id = q.user_id
		WHERE q.status <> 'withdrawn' AND (? = '' OR q.status = ?)
		ORDER BY (q.status = 'pending') DESC, q.created_at DESC
		LIMIT 200`, status, status).Scan(&rows).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load change requests")
		return
	}
	response.Success(w, http.StatusOK, "Change requests", rows)
}

func (h *AdminHandler) ApproveMerchantChangeRequest(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	adminID := middleware.GetUserID(r)
	if adminID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	var cr adminChangeRequest
	res := h.db().WithContext(r.Context()).Raw(`SELECT * FROM merchant_change_requests WHERE id = ?`, id).Scan(&cr)
	if res.Error != nil || cr.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Change request not found")
		return
	}
	if cr.Status != "pending" {
		response.Error(w, http.StatusConflict, "This request was already reviewed")
		return
	}

	var changes map[string]struct {
		Old interface{} `json:"old"`
		New interface{} `json:"new"`
	}
	if err := json.Unmarshal(cr.Changes, &changes); err != nil || len(changes) == 0 {
		response.Error(w, http.StatusBadRequest, "Change request has no changes")
		return
	}
	str := func(k string) *string {
		c, ok := changes[k]
		if !ok {
			return nil
		}
		v, _ := c.New.(string)
		return &v
	}
	req := &AdminUpdateMerchantAppRequest{
		BusinessName:  str("business_name"),
		BusinessType:  str("business_type"),
		CountryCode:   str("country_code"),
		StorePhone:    str("store_phone"),
		FullAddress:   str("full_address"),
		PostalCode:    str("postal_code"),
		StateCode:     str("state_code"),
		LogoURL:       str("logo_url"),
		StorePhotoURL: str("store_photo_url"),
		TradeLicense:  str("trade_license"),
		TINNumber:     str("tin_number"),
		NIDNumber:     str("nid_number"),
		BankName:      str("bank_name"),
		BankAccount:   str("bank_account"),
		BankRouting:   str("bank_routing"),
		MFSProvider:   str("mfs_provider"),
		MFSNumber:     str("mfs_number"),
		EditReason:    "Approved merchant change request " + id.String()[:8],
	}
	if la, lo := str("latitude"), str("longitude"); la != nil && lo != nil {
		if f, e := strconv.ParseFloat(*la, 64); e == nil {
			req.Latitude = &f
		}
		if f, e := strconv.ParseFloat(*lo, 64); e == nil {
			req.Longitude = &f
		}
	}

	if _, err := h.service.UpdateMerchantApplication(r.Context(), cr.ApplicationID, adminID, req); err != nil {
		adminFail(w, "ApproveMerchantChangeRequest", err, http.StatusBadRequest)
		return
	}
	if err := h.db().WithContext(r.Context()).Exec(`
		UPDATE merchant_change_requests SET status = 'approved', reviewer_id = ?, reviewed_at = now(), updated_at = now()
		WHERE id = ? AND status = 'pending'`, adminID, id).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Changes were applied but the request could not be marked approved")
		return
	}
	response.Success(w, http.StatusOK, "Change request approved and applied", nil)
}

func (h *AdminHandler) RejectMerchantChangeRequest(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	adminID := middleware.GetUserID(r)
	if adminID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	reason := strings.TrimSpace(body.Reason)
	if reason == "" {
		response.Error(w, http.StatusBadRequest, "Please give the merchant a reason")
		return
	}
	res := h.db().WithContext(r.Context()).Exec(`
		UPDATE merchant_change_requests
		SET status = 'rejected', rejection_reason = ?, reviewer_id = ?, reviewed_at = now(), updated_at = now()
		WHERE id = ? AND status = 'pending'`, reason, adminID, id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to reject request")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Pending request not found")
		return
	}
	response.Success(w, http.StatusOK, "Change request rejected", nil)
}
