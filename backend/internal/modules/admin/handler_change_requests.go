package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/restaurant"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

var (
	errChangeReqNotFound   = errors.New("change request not found")
	errChangeReqNotPending = errors.New("this request was already reviewed")
	errChangeReqNoChanges  = errors.New("change request has no changes")
)

// changeField is the {old, new} shape stored for every changed key inside
// merchant_change_requests.changes (mirrors models.FieldChange, decoded generically
// here since values may be plain strings or JSON-encoded arrays/booleans as strings).
type changeField struct {
	Old interface{} `json:"old"`
	New interface{} `json:"new"`
}

func changeFieldStringSlice(changes map[string]changeField, key string) ([]string, bool) {
	c, ok := changes[key]
	if !ok {
		return nil, false
	}
	if arr, ok := c.New.([]interface{}); ok {
		out := make([]string, 0, len(arr))
		for _, v := range arr {
			if s := strings.TrimSpace(fmt.Sprint(v)); s != "" {
				out = append(out, s)
			}
		}
		return out, true
	}
	s, ok := c.New.(string)
	if !ok {
		return nil, false
	}
	var out []string
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil, false
	}
	return out, true
}

type adminChangeRequest struct {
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
	BusinessName    string      `json:"business_name" gorm:"column:business_name"`
	ApplicantName   string      `json:"applicant_name" gorm:"column:applicant_name"`
	ApplicantPhone  string      `json:"applicant_phone" gorm:"column:applicant_phone"`
	CountryCode     string      `json:"country_code" gorm:"column:country_code"`
}

func (h *AdminHandler) RegisterChangeRequestRoutes(r chi.Router) {
	r.With(h.requirePerm("merchants.view")).Get("/merchant-change-requests", h.ListMerchantChangeRequests)
	r.With(h.requirePerm("merchants.approve")).Post("/merchant-change-requests/{id}/approve", h.ApproveMerchantChangeRequest)
	r.With(h.requirePerm("merchants.approve")).Post("/merchant-change-requests/{id}/reject", h.RejectMerchantChangeRequest)
	r.With(h.requirePerm("merchants.edit")).Post("/merchant-change-requests/{id}/suspend", h.SuspendMerchantChangeRequest)
}

func (h *AdminHandler) notifyMerchantChangeDecision(ctx context.Context, userID uuid.UUID, reqID uuid.UUID, status, reason string) {
	if userID == uuid.Nil {
		return
	}
	title := "Store change request updated"
	body := "Your store change request has been reviewed."
	switch status {
	case "approved":
		title = "Store change request approved"
		body = "Your requested store changes have been approved and are now live."
	case "rejected":
		title = "Store change request rejected"
		body = fmt.Sprintf("Your requested store changes were rejected. Reason: %s", reason)
	case "suspended":
		title = "Store change request placed on hold"
		body = fmt.Sprintf("Your store change request is on hold for review. Note: %s", reason)
	}
	raw, _ := json.Marshal(map[string]any{
		"change_request_id": reqID.String(),
		"status":            status,
		"reason":            reason,
	})
	notif := models.Notification{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UserID:    userID,
		Type:      "MERCHANT_CHANGE",
		Title:     title,
		Body:      body,
		Data:      models.JSON(raw),
		IsRead:    false,
	}
	_ = h.db().WithContext(ctx).Create(&notif).Error
}

// ListMerchantChangeRequests supports ?status=pending|approved|rejected|suspended and ?request_type=,
// scoped by GeoContext country when an admin selects a specific country.
func (h *AdminHandler) ListMerchantChangeRequests(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	reqType := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("request_type")))

	query := `
		SELECT q.id, q.application_id, q.user_id, q.merchant_id, q.request_type, q.changes, q.status,
		       q.rejection_reason, q.reviewed_at, q.created_at,
		       COALESCE(NULLIF(a.business_name, ''), m.business_name, '') AS business_name,
		       COALESCE(u.full_name, '') AS applicant_name,
		       COALESCE(u.phone, '') AS applicant_phone,
		       UPPER(COALESCE(NULLIF(c.code, ''), NULLIF(a.country_code, ''), 'BD')) AS country_code
		FROM merchant_change_requests q
		LEFT JOIN merchant_onboarding_applications a ON a.id = q.application_id
		LEFT JOIN merchants m ON m.id = q.merchant_id
		LEFT JOIN countries c ON c.id = m.country_id
		LEFT JOIN users u ON u.id = q.user_id
		WHERE q.status <> 'withdrawn'
		  AND (? = '' OR q.status = ?)
	`
	args := []interface{}{status, status}

	if reqType != "" && reqType != "all" {
		if reqType == "cod" {
			query += ` AND (q.request_type IN ('cod', 'cod_enabled') OR jsonb_exists(q.changes, 'cod_enabled') OR jsonb_exists(q.changes, 'cod_status'))`
		} else {
			query += ` AND q.request_type = ?`
			args = append(args, reqType)
		}
	}

	if gc := middleware.GetGeoContext(r); gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		query += ` AND (m.country_id = ? OR UPPER(COALESCE(NULLIF(c.code, ''), NULLIF(a.country_code, ''), '')) = UPPER(?))`
		args = append(args, gc.CountryID, gc.CountryCode)
	}

	query += ` ORDER BY (q.status = 'pending') DESC, q.created_at DESC LIMIT 200`

	var rows []adminChangeRequest
	if err := h.db().WithContext(r.Context()).Raw(query, args...).Scan(&rows).Error; err != nil {
		log.Printf("[admin] ListMerchantChangeRequests error: %v", err)
		response.Error(w, http.StatusInternalServerError, "Failed to load change requests")
		return
	}
	if rows == nil {
		rows = []adminChangeRequest{}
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

	var approvedCR adminChangeRequest
	var syncMerchantID uuid.UUID
	var needsCategorySync bool
	var profileReq *AdminUpdateMerchantAppRequest

	err = h.db().WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var cr adminChangeRequest
		res := tx.Raw(`SELECT * FROM merchant_change_requests WHERE id = ? FOR UPDATE`, id).Scan(&cr)
		if res.Error != nil {
			return res.Error
		}
		if cr.ID == uuid.Nil {
			return errChangeReqNotFound
		}
		if cr.Status != "pending" {
			return errChangeReqNotPending
		}

		var changes map[string]changeField
		if err := json.Unmarshal(cr.Changes, &changes); err != nil || len(changes) == 0 {
			return errChangeReqNoChanges
		}

		merchantID := cr.MerchantID
		if merchantID == nil {
			var mid uuid.UUID
			_ = tx.Raw(`SELECT id FROM merchants WHERE user_id = ?`, cr.UserID).Scan(&mid).Error
			if mid != uuid.Nil {
				merchantID = &mid
			}
		}

		switch strings.ToLower(strings.TrimSpace(cr.RequestType)) {
		case "services":
			if merchantID == nil {
				return fmt.Errorf("could not resolve the merchant for this request")
			}
			slugs, _ := changeFieldStringSlice(changes, "service_ids")
			if err := h.applyServiceChangeTx(tx, *merchantID, slugs); err != nil {
				return err
			}
			syncMerchantID = *merchantID
			needsCategorySync = true
		case "cuisines":
			if merchantID == nil {
				return fmt.Errorf("could not resolve the merchant for this request")
			}
			cuisineIDs, _ := changeFieldStringSlice(changes, "cuisine_ids")
			if err := h.applyCuisineChangeTx(tx, *merchantID, cuisineIDs); err != nil {
				return err
			}
		case "scope", "cod", "cod_enabled":
			if merchantID == nil {
				return fmt.Errorf("could not resolve the merchant for this request")
			}
			if err := h.applyScopeChangeTx(tx, *merchantID, changes); err != nil {
				return err
			}
		default:
			// If a profile request also carried cod_enabled, apply it atomically too.
			if merchantID != nil {
				if _, hasCOD := changes["cod_enabled"]; hasCOD {
					if err := h.applyScopeChangeTx(tx, *merchantID, changes); err != nil {
						return err
					}
				}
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
			profileReq = req
		}

		upd := tx.Exec(`
			UPDATE merchant_change_requests
			SET status = 'approved', reviewer_id = ?, reviewed_at = now(), updated_at = now()
			WHERE id = ? AND status = 'pending'`, adminID, id)
		if upd.Error != nil {
			return upd.Error
		}
		if upd.RowsAffected == 0 {
			return errChangeReqNotPending
		}

		_ = writeAudit(tx, adminID, "admin.merchant_change.approve", "merchant_change_request", &id, map[string]any{
			"request_type": cr.RequestType,
			"merchant_id":  merchantID,
		})
		approvedCR = cr
		return nil
	})

	if err != nil {
		switch {
		case errors.Is(err, errChangeReqNotFound):
			response.Error(w, http.StatusNotFound, "Change request not found")
		case errors.Is(err, errChangeReqNotPending):
			response.Error(w, http.StatusConflict, "This request was already reviewed")
		case errors.Is(err, errChangeReqNoChanges):
			response.Error(w, http.StatusBadRequest, "Change request has no changes")
		default:
			adminFail(w, "ApproveMerchantChangeRequest", err, http.StatusBadRequest)
		}
		return
	}

	if profileReq != nil && approvedCR.ApplicationID != uuid.Nil {
		if _, perr := h.service.UpdateMerchantApplication(r.Context(), approvedCR.ApplicationID, adminID, profileReq); perr != nil {
			adminFail(w, "ApproveMerchantChangeRequest.profile", perr, http.StatusBadRequest)
			return
		}
	}
	if needsCategorySync && syncMerchantID != uuid.Nil {
		_ = restaurant.SyncMasterCategoriesForMerchant(r.Context(), h.db(), syncMerchantID)
	}
	h.notifyMerchantChangeDecision(r.Context(), approvedCR.UserID, id, "approved", "")

	response.Success(w, http.StatusOK, "Change request approved and applied", nil)
}

// applyServiceChangeTx resolves the requested service slugs/UUIDs, replaces the
// merchant's merchant_services rows (first match becomes primary), and syncs
// merchants.service_id/business_type to the new primary service.
func (h *AdminHandler) applyServiceChangeTx(tx *gorm.DB, merchantID uuid.UUID, slugsOrIDs []string) error {
	if len(slugsOrIDs) == 0 {
		return fmt.Errorf("no services were provided in this request")
	}
	type svcRow struct {
		ID   uuid.UUID `gorm:"column:id"`
		Slug string    `gorm:"column:slug"`
	}
	var resolved []svcRow
	if err := tx.Raw(`
		SELECT id, slug FROM services WHERE slug IN (?) OR id::text IN (?)
	`, slugsOrIDs, slugsOrIDs).Scan(&resolved).Error; err != nil {
		return err
	}
	if len(resolved) == 0 {
		return fmt.Errorf("none of the requested services could be resolved")
	}
	primary := resolved[0]
	if err := tx.Exec(`DELETE FROM merchant_services WHERE merchant_id = ?`, merchantID).Error; err != nil {
		return err
	}
	for i, s := range resolved {
		if err := tx.Exec(`INSERT INTO merchant_services (merchant_id, service_id, is_primary) VALUES (?, ?, ?)`,
			merchantID, s.ID, i == 0).Error; err != nil {
			return err
		}
	}
	return tx.Exec(`UPDATE merchants SET service_id = ?, business_type = ?, updated_at = now() WHERE id = ?`,
		primary.ID, primary.Slug, merchantID).Error
}

// applyCuisineChangeTx replaces merchant_category_map for the merchant, but only when
// it currently offers a food-related service — mirroring the guard already enforced
// on the merchant-facing restaurant.UpdateMyCuisines endpoint.
func (h *AdminHandler) applyCuisineChangeTx(tx *gorm.DB, merchantID uuid.UUID, cuisineIDs []string) error {
	var foodCount int64
	_ = tx.Raw(`
		SELECT COUNT(*) FROM merchant_services ms
		JOIN services s ON s.id = ms.service_id
		JOIN verticals v ON v.id = s.vertical_id
		WHERE ms.merchant_id = ? AND v.slug = 'food_delivery'
	`, merchantID).Scan(&foodCount).Error
	if foodCount == 0 {
		_ = tx.Raw(`
			SELECT COUNT(*) FROM merchants WHERE id = ? AND business_type IN ('restaurant', 'cloud_kitchen', 'bakery', 'cafe')
		`, merchantID).Scan(&foodCount).Error
	}
	if foodCount == 0 {
		return fmt.Errorf("cuisines are only applicable to food stores")
	}

	ids := make([]uuid.UUID, 0, len(cuisineIDs))
	for _, raw := range cuisineIDs {
		if id, err := uuid.Parse(strings.TrimSpace(raw)); err == nil {
			ids = append(ids, id)
		}
	}
	if err := tx.Exec(`DELETE FROM merchant_category_map WHERE merchant_id = ?`, merchantID).Error; err != nil {
		return err
	}
	for _, cid := range ids {
		if err := tx.Exec(`INSERT INTO merchant_category_map (merchant_id, category_id) VALUES (?, ?) ON CONFLICT DO NOTHING`,
			merchantID, cid).Error; err != nil {
			return err
		}
	}
	return nil
}

// applyScopeChangeTx updates merchants.country_id, merchants.config JSONB keys, and/or COD fields atomically.
func (h *AdminHandler) applyScopeChangeTx(tx *gorm.DB, merchantID uuid.UUID, changes map[string]changeField) error {
	if c, ok := changes["country_code"]; ok {
		code := strings.ToUpper(strings.TrimSpace(fmt.Sprint(c.New)))
		if code != "" {
			var countryID uuid.UUID
			if err := tx.Raw(`SELECT id FROM countries WHERE code = ? AND deleted_at IS NULL`, code).Scan(&countryID).Error; err != nil {
				return err
			}
			if countryID == uuid.Nil {
				return fmt.Errorf("unknown country code %q", code)
			}
			if err := tx.Exec(`UPDATE merchants SET country_id = ?, updated_at = now() WHERE id = ?`,
				countryID, merchantID).Error; err != nil {
				return err
			}
		}
	}
	if c, ok := changes["service_scope"]; ok {
		scope := fmt.Sprint(c.New)
		if err := tx.Exec(`
			UPDATE merchants SET config = jsonb_set(COALESCE(config, '{}'::jsonb), '{service_scope}', to_jsonb(?::text)), updated_at = now()
			WHERE id = ?`, scope, merchantID).Error; err != nil {
			return err
		}
	}
	if c, ok := changes["global_shipping_enabled"]; ok {
		enabled := strings.EqualFold(strings.TrimSpace(fmt.Sprint(c.New)), "true")
		if err := tx.Exec(`
			UPDATE merchants SET config = jsonb_set(COALESCE(config, '{}'::jsonb), '{global_shipping_enabled}', to_jsonb(?::bool)), updated_at = now()
			WHERE id = ?`, enabled, merchantID).Error; err != nil {
			return err
		}
	}
	if c, ok := changes["cod_enabled"]; ok {
		enabled := strings.EqualFold(strings.TrimSpace(fmt.Sprint(c.New)), "true")
		codStatus := "disabled"
		if enabled {
			codStatus = "approved"
		}
		if err := tx.Exec(`
			UPDATE merchants SET cod_enabled = ?, cod_status = ?, updated_at = now()
			WHERE id = ?`, enabled, codStatus, merchantID).Error; err != nil {
			return err
		}
	}
	return nil
}

// SuspendMerchantChangeRequest puts a pending request on hold atomically with FOR UPDATE locking.
func (h *AdminHandler) SuspendMerchantChangeRequest(w http.ResponseWriter, r *http.Request) {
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
		reason = "Suspended for further review"
	}

	var targetCR adminChangeRequest
	err = h.db().WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var cr adminChangeRequest
		if err := tx.Raw(`SELECT * FROM merchant_change_requests WHERE id = ? FOR UPDATE`, id).Scan(&cr).Error; err != nil {
			return err
		}
		if cr.ID == uuid.Nil {
			return errChangeReqNotFound
		}
		if cr.Status != "pending" {
			return errChangeReqNotPending
		}
		if err := tx.Exec(`
			UPDATE merchant_change_requests
			SET status = 'suspended', rejection_reason = ?, reviewer_id = ?, reviewed_at = now(), updated_at = now()
			WHERE id = ?`, reason, adminID, id).Error; err != nil {
			return err
		}
		_ = writeAudit(tx, adminID, "admin.merchant_change.suspend", "merchant_change_request", &id, map[string]any{
			"reason":       reason,
			"request_type": cr.RequestType,
		})
		targetCR = cr
		return nil
	})
	if err != nil {
		if errors.Is(err, errChangeReqNotFound) {
			response.Error(w, http.StatusNotFound, "Change request not found")
			return
		}
		if errors.Is(err, errChangeReqNotPending) {
			response.Error(w, http.StatusConflict, "This request was already reviewed")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to suspend request")
		return
	}
	h.notifyMerchantChangeDecision(r.Context(), targetCR.UserID, id, "suspended", reason)
	response.Success(w, http.StatusOK, "Change request suspended", nil)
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

	var targetCR adminChangeRequest
	err = h.db().WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var cr adminChangeRequest
		if err := tx.Raw(`SELECT * FROM merchant_change_requests WHERE id = ? FOR UPDATE`, id).Scan(&cr).Error; err != nil {
			return err
		}
		if cr.ID == uuid.Nil {
			return errChangeReqNotFound
		}
		if cr.Status != "pending" {
			return errChangeReqNotPending
		}

		if err := tx.Exec(`
			UPDATE merchant_change_requests
			SET status = 'rejected', rejection_reason = ?, reviewer_id = ?, reviewed_at = now(), updated_at = now()
			WHERE id = ?`, reason, adminID, id).Error; err != nil {
			return err
		}

		// If this change request included a COD enablement request, mark the merchant's COD status as rejected.
		if len(cr.Changes) > 0 {
			var changes map[string]changeField
			if uerr := json.Unmarshal(cr.Changes, &changes); uerr == nil {
				if _, hasCOD := changes["cod_enabled"]; hasCOD {
					merchantID := cr.MerchantID
					if merchantID == nil && cr.UserID != uuid.Nil {
						var mid uuid.UUID
						if err := tx.Raw(`SELECT id FROM merchants WHERE user_id = ?`, cr.UserID).Scan(&mid).Error; err != nil {
							return err
						}
						if mid != uuid.Nil {
							merchantID = &mid
						}
					}
					if merchantID != nil && *merchantID != uuid.Nil {
						if err := tx.Exec(`UPDATE merchants SET cod_status = 'rejected', cod_enabled = false, updated_at = now() WHERE id = ?`, *merchantID).Error; err != nil {
							return err
						}
					}
				}
			}
		}

		_ = writeAudit(tx, adminID, "admin.merchant_change.reject", "merchant_change_request", &id, map[string]any{
			"reason":       reason,
			"request_type": cr.RequestType,
		})
		targetCR = cr
		return nil
	})
	if err != nil {
		if errors.Is(err, errChangeReqNotFound) {
			response.Error(w, http.StatusNotFound, "Change request not found")
			return
		}
		if errors.Is(err, errChangeReqNotPending) {
			response.Error(w, http.StatusConflict, "This request was already reviewed")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to reject request")
		return
	}

	h.notifyMerchantChangeDecision(r.Context(), targetCR.UserID, id, "rejected", reason)
	response.Success(w, http.StatusOK, "Change request rejected", nil)
}
