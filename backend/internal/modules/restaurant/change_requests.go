package restaurant

import (
	"sync"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"gorm.io/gorm"
)

// Change requests: an APPROVED merchant may ask to change their business details at any time.
// The live store keeps running on the current details; the proposed values wait here until an admin
// approves (they are then applied through the normal admin edit path, which also audit-logs them)
// or rejects them.

const (
	changeReqPending   = "pending"
	changeReqApproved  = "approved"
	changeReqRejected  = "rejected"
	changeReqWithdrawn = "withdrawn"
)

// MerchantChangeRequest is the row returned to merchants and admins.
type MerchantChangeRequest struct {
	ID              uuid.UUID   `json:"id" gorm:"column:id"`
	ApplicationID   uuid.UUID   `json:"application_id" gorm:"column:application_id"`
	UserID          uuid.UUID   `json:"user_id" gorm:"column:user_id"`
	MerchantID      *uuid.UUID  `json:"merchant_id,omitempty" gorm:"column:merchant_id"`
	RequestType     string      `json:"request_type" gorm:"column:request_type"`
	Changes         models.JSON `json:"changes" gorm:"column:changes;type:jsonb"`
	Status          string      `json:"status" gorm:"column:status"`
	RejectionReason *string     `json:"rejection_reason,omitempty" gorm:"column:rejection_reason"`
	ReviewedAt      *time.Time  `json:"reviewed_at,omitempty" gorm:"column:reviewed_at"`
	CreatedAt       time.Time   `json:"created_at" gorm:"column:created_at"`
	UpdatedAt       time.Time   `json:"updated_at" gorm:"column:updated_at"`
}

// ServiceScopeChangeRequest lets an already-approved merchant request a change to
// which Services/Cuisines they offer, or their Service Scope / global shipping,
// without resubmitting their whole onboarding profile. A Super Admin approval
// (handler_change_requests.go, admin module) applies it to the live merchant row.
type ServiceScopeChangeRequest struct {
	ServiceIDs            []string `json:"service_ids,omitempty"`
	CuisineIDs            []string `json:"cuisine_ids,omitempty"`
	CountryCode           *string  `json:"country_code,omitempty"`
	ServiceScope          *string  `json:"service_scope,omitempty"`
	GlobalShippingEnabled *bool    `json:"global_shipping_enabled,omitempty"`
}

// EnsureChangeRequestSchema mirrors migration 000121.

var changeRequestSchemaOnce sync.Once

func EnsureChangeRequestSchema(db *gorm.DB) {
	if db == nil {
		return
	}
		changeRequestSchemaOnce.Do(func() {
for _, s := range []string{
		`CREATE TABLE IF NOT EXISTS merchant_change_requests (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			application_id UUID NOT NULL,
			user_id UUID NOT NULL,
			changes JSONB NOT NULL DEFAULT '{}'::jsonb,
			status VARCHAR(20) NOT NULL DEFAULT 'pending',
			rejection_reason TEXT,
			reviewer_id UUID,
			reviewed_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_mcr_status ON merchant_change_requests (status, created_at DESC)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_mcr_one_pending ON merchant_change_requests (application_id) WHERE status = 'pending'`,
	} {
		_ = db.Exec(s).Error
	}

	})
}


type changeRequestService interface {
	SubmitChangeRequest(ctx context.Context, userID uuid.UUID, req *SubmitMerchantOnboardingRequest) (*MerchantChangeRequest, error)
	SubmitServiceScopeChangeRequest(ctx context.Context, userID uuid.UUID, req *ServiceScopeChangeRequest) (*MerchantChangeRequest, error)
	GetMyChangeRequest(ctx context.Context, userID uuid.UUID) (*MerchantChangeRequest, error)
	WithdrawChangeRequest(ctx context.Context, userID uuid.UUID) error
}

func fmtCoord(f float64) string { return fmt.Sprintf("%.6f", f) }

// SubmitChangeRequest validates the proposed details like a normal edit, stores only the fields that
// actually differ, and replaces any earlier pending request of the same application.
func (s *restaurantService) SubmitChangeRequest(ctx context.Context, userID uuid.UUID, req *SubmitMerchantOnboardingRequest) (*MerchantChangeRequest, error) {
	app, err := s.repo.GetMerchantOnboardingByUserID(ctx, userID)
	if err != nil || app == nil {
		return nil, restoFixUserErrCode(http.StatusNotFound, "no_application", "No merchant application found")
	}
	if app.Status != models.MerchantOnboardingApproved {
		return nil, restoFixUserErrCode(http.StatusConflict, "not_approved", "Your application is not approved yet — edit it directly instead")
	}
	v, err := s.validateMerchantOnboardingInput(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	changes := map[string]models.FieldChange{}
	diff := func(field, oldVal, newVal string) {
		if strings.TrimSpace(oldVal) != strings.TrimSpace(newVal) {
			changes[field] = models.FieldChange{Old: strings.TrimSpace(oldVal), New: strings.TrimSpace(newVal)}
		}
	}
	diff("business_name", app.BusinessName, req.BusinessName)
	diff("country_code", app.CountryCode, v.countryCode)
	diff("store_phone", ptrStrVal(app.StorePhone), v.normPhone)
	diff("full_address", ptrStrVal(app.FullAddress), v.address)
	diff("postal_code", ptrStrVal(app.PostalCode), req.PostalCode)
	diff("state_code", ptrStrVal(app.StateCode), req.StateCode)
	if app.Latitude == nil || app.Longitude == nil || fmtCoord(*app.Latitude) != fmtCoord(v.lat) || fmtCoord(*app.Longitude) != fmtCoord(v.lng) {
		oldLat, oldLng := "", ""
		if app.Latitude != nil && app.Longitude != nil {
			oldLat, oldLng = fmtCoord(*app.Latitude), fmtCoord(*app.Longitude)
		}
		diff("latitude", oldLat, fmtCoord(v.lat))
		diff("longitude", oldLng, fmtCoord(v.lng))
	}
	if req.LogoURL != "" {
		diff("logo_url", ptrStrVal(app.LogoURL), req.LogoURL)
	}
	if req.StorePhotoURL != "" {
		diff("store_photo_url", ptrStrVal(app.StorePhotoURL), req.StorePhotoURL)
	}
	diff("trade_license", ptrStrVal(app.TradeLicense), req.TradeLicense)
	diff("tin_number", ptrStrVal(app.TINNumber), req.TINNumber)
	diff("nid_number", ptrStrVal(app.NIDNumber), req.NIDNumber)
	diff("bank_name", ptrStrVal(app.BankName), req.BankName)
	diff("bank_account", ptrStrVal(app.BankAccount), req.BankAccount)
	diff("bank_routing", ptrStrVal(app.BankRouting), req.BankRouting)
	diff("mfs_provider", ptrStrVal(app.MFSProvider), req.MFSProvider)
	diff("mfs_number", ptrStrVal(app.MFSNumber), req.MFSNumber)
	// The business type is chosen from the admin-managed list; changing it is a change request too.
	if bt := strings.ToLower(strings.TrimSpace(req.BusinessType)); bt != "" {
		diff("business_type", app.BusinessType, bt)
	}

	if len(changes) == 0 {
		return nil, restoFixUserErrCode(http.StatusBadRequest, "no_changes", "You haven't changed anything")
	}
	raw, _ := json.Marshal(changes)

	var merchantID *uuid.UUID
	if m, mErr := s.repo.FindByUserID(ctx, userID); mErr == nil && m != nil {
		merchantID = &m.ID
	}

	var out MerchantChangeRequest
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`UPDATE merchant_change_requests SET changes = ?::jsonb, merchant_id = ?, request_type = 'profile', updated_at = now()
			WHERE application_id = ? AND status = 'pending'`, string(raw), merchantID, app.ID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			if err := tx.Exec(`INSERT INTO merchant_change_requests (application_id, user_id, merchant_id, request_type, changes)
				VALUES (?, ?, ?, 'profile', ?::jsonb)`,
				app.ID, userID, merchantID, string(raw)).Error; err != nil {
				return err
			}
		}
		return tx.Raw(`SELECT * FROM merchant_change_requests WHERE application_id = ? AND status = 'pending'`, app.ID).Scan(&out).Error
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// SubmitServiceScopeChangeRequest diffs the requested Services/Cuisines/Scope against
// the merchant's current live values and stores only what actually changed. The live
// merchants/merchant_services/merchant_category_map rows are left untouched until an
// admin approves (see admin.ApproveMerchantChangeRequest).
func (s *restaurantService) SubmitServiceScopeChangeRequest(ctx context.Context, userID uuid.UUID, req *ServiceScopeChangeRequest) (*MerchantChangeRequest, error) {
	merchant, err := s.GetMyRestaurant(ctx, userID)
	if err != nil || merchant == nil {
		return nil, restoFixUserErrCode(http.StatusForbidden, "merchant_not_found", restoFixMsgMerchantNotFound)
	}
	app, err := s.repo.GetMerchantOnboardingByUserID(ctx, userID)
	if err != nil || app == nil {
		return nil, restoFixUserErrCode(http.StatusNotFound, "no_application", "No merchant application found")
	}
	if app.Status != models.MerchantOnboardingApproved {
		return nil, restoFixUserErrCode(http.StatusConflict, "not_approved", "Your application is not approved yet")
	}

	changes := map[string]models.FieldChange{}
	requestType := ""
	setType := func(t string) {
		if requestType == "" {
			requestType = t
		}
	}

	if len(req.ServiceIDs) > 0 {
		var current []string
		_ = s.db.WithContext(ctx).Raw(`
			SELECT s.slug FROM merchant_services ms JOIN services s ON s.id = ms.service_id
			WHERE ms.merchant_id = ? ORDER BY ms.is_primary DESC, s.slug`, merchant.ID).Scan(&current).Error
		oldJSON, _ := json.Marshal(current)
		newJSON, _ := json.Marshal(req.ServiceIDs)
		if string(oldJSON) != string(newJSON) {
			changes["service_ids"] = models.FieldChange{Old: string(oldJSON), New: string(newJSON)}
			// service_ids takes precedence as the request_type when several categories
			// change together — approving a service change already resyncs cuisines/scope-
			// adjacent state, so it is the most consequential category to surface to admins.
			requestType = "services"
		}
	}

	if len(req.CuisineIDs) > 0 {
		var current []string
		_ = s.db.WithContext(ctx).Raw(`
			SELECT category_id::text FROM merchant_category_map WHERE merchant_id = ? ORDER BY category_id`, merchant.ID).Scan(&current).Error
		oldJSON, _ := json.Marshal(current)
		newJSON, _ := json.Marshal(req.CuisineIDs)
		if string(oldJSON) != string(newJSON) {
			changes["cuisine_ids"] = models.FieldChange{Old: string(oldJSON), New: string(newJSON)}
			setType("cuisines")
		}
	}

	var cfg map[string]interface{}
	if len(merchant.Config) > 0 {
		_ = json.Unmarshal(merchant.Config, &cfg)
	}
	if cfg == nil {
		cfg = map[string]interface{}{}
	}

	if req.CountryCode != nil {
		var oldCode string
		if merchant.CountryID != nil {
			_ = s.db.WithContext(ctx).Raw(`SELECT code FROM countries WHERE id = ?`, *merchant.CountryID).Scan(&oldCode).Error
		}
		newCode := strings.ToUpper(strings.TrimSpace(*req.CountryCode))
		if oldCode != newCode {
			changes["country_code"] = models.FieldChange{Old: oldCode, New: newCode}
			setType("scope")
		}
	}
	if req.ServiceScope != nil {
		oldScope, _ := cfg["service_scope"].(string)
		newScope := strings.ToLower(strings.TrimSpace(*req.ServiceScope))
		if oldScope != newScope {
			changes["service_scope"] = models.FieldChange{Old: oldScope, New: newScope}
			setType("scope")
		}
	}
	if req.GlobalShippingEnabled != nil {
		oldVal := false
		if v, ok := cfg["global_shipping_enabled"].(bool); ok {
			oldVal = v
		}
		newVal := *req.GlobalShippingEnabled
		if oldVal != newVal {
			changes["global_shipping_enabled"] = models.FieldChange{Old: fmt.Sprintf("%v", oldVal), New: fmt.Sprintf("%v", newVal)}
			setType("scope")
		}
	}

	if len(changes) == 0 {
		return nil, restoFixUserErrCode(http.StatusBadRequest, "no_changes", "You haven't changed anything")
	}
	raw, _ := json.Marshal(changes)

	var out MerchantChangeRequest
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`UPDATE merchant_change_requests SET changes = ?::jsonb, merchant_id = ?, request_type = ?, updated_at = now()
			WHERE application_id = ? AND status = 'pending'`, string(raw), merchant.ID, requestType, app.ID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			if err := tx.Exec(`INSERT INTO merchant_change_requests (application_id, user_id, merchant_id, request_type, changes)
				VALUES (?, ?, ?, ?, ?::jsonb)`,
				app.ID, userID, merchant.ID, requestType, string(raw)).Error; err != nil {
				return err
			}
		}
		return tx.Raw(`SELECT * FROM merchant_change_requests WHERE application_id = ? AND status = 'pending'`, app.ID).Scan(&out).Error
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetMyChangeRequest returns the pending request, else the most recent decided one (so the merchant
// can see "rejected: reason"), else nil.
func (s *restaurantService) GetMyChangeRequest(ctx context.Context, userID uuid.UUID) (*MerchantChangeRequest, error) {
	var out MerchantChangeRequest
	res := s.db.WithContext(ctx).Raw(`
		SELECT * FROM merchant_change_requests WHERE user_id = ? AND status <> 'withdrawn'
		ORDER BY (status = 'pending') DESC, created_at DESC LIMIT 1`, userID).Scan(&out)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 || out.ID == uuid.Nil {
		return nil, nil
	}
	return &out, nil
}

func (s *restaurantService) WithdrawChangeRequest(ctx context.Context, userID uuid.UUID) error {
	res := s.db.WithContext(ctx).Exec(`UPDATE merchant_change_requests SET status = 'withdrawn', updated_at = now()
		WHERE user_id = ? AND status = 'pending'`, userID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return restoFixUserErrCode(http.StatusNotFound, "no_pending_request", "No pending change request")
	}
	return nil
}

func (h *RestaurantHandler) changeReqSvc(w http.ResponseWriter) (changeRequestService, bool) {
	svc, ok := h.service.(changeRequestService)
	if !ok {
		response.Error(w, http.StatusNotImplemented, "Change requests are not available")
	}
	return svc, ok
}

func (h *RestaurantHandler) SubmitChangeRequest(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	svc, ok := h.changeReqSvc(w)
	if !ok {
		return
	}
	var req SubmitMerchantOnboardingRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.BusinessType == "grocery" {
		req.BusinessType = "grocery_mart"
	}
	cr, err := svc.SubmitChangeRequest(r.Context(), userID, &req)
	if err != nil {
		restoFixFail(w, "SubmitChangeRequest", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusCreated, "Change request sent for admin approval", cr)
}

func (h *RestaurantHandler) SubmitServiceScopeChangeRequest(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	svc, ok := h.changeReqSvc(w)
	if !ok {
		return
	}
	var req ServiceScopeChangeRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	cr, err := svc.SubmitServiceScopeChangeRequest(r.Context(), userID, &req)
	if err != nil {
		restoFixFail(w, "SubmitServiceScopeChangeRequest", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusCreated, "Change request sent for admin approval", cr)
}

func (h *RestaurantHandler) GetMyChangeRequest(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	svc, ok := h.changeReqSvc(w)
	if !ok {
		return
	}
	cr, err := svc.GetMyChangeRequest(r.Context(), userID)
	if err != nil {
		restoFixFail(w, "GetMyChangeRequest", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Change request", cr)
}

func (h *RestaurantHandler) WithdrawChangeRequest(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	svc, ok := h.changeReqSvc(w)
	if !ok {
		return
	}
	if err := svc.WithdrawChangeRequest(r.Context(), userID); err != nil {
		restoFixFail(w, "WithdrawChangeRequest", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Change request withdrawn", nil)
}
