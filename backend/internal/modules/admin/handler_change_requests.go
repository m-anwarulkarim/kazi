package admin

import (
	"context"
	"encoding/json"
	"fmt"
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
}

func (h *AdminHandler) RegisterChangeRequestRoutes(r chi.Router) {
	r.Get("/merchant-change-requests", h.ListMerchantChangeRequests)
	r.Post("/merchant-change-requests/{id}/approve", h.ApproveMerchantChangeRequest)
	r.Post("/merchant-change-requests/{id}/reject", h.RejectMerchantChangeRequest)
	r.Post("/merchant-change-requests/{id}/suspend", h.SuspendMerchantChangeRequest)
}

// ListMerchantChangeRequests supports ?status=pending|approved|rejected|suspended;
// an empty/omitted status returns every request except withdrawn ones.
func (h *AdminHandler) ListMerchantChangeRequests(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	var rows []adminChangeRequest
	err := h.db().WithContext(r.Context()).Raw(`
		SELECT q.id, q.application_id, q.user_id, q.merchant_id, q.request_type, q.changes, q.status,
		       q.rejection_reason, q.reviewed_at, q.created_at,
		       COALESCE(NULLIF(a.business_name, ''), m.business_name, '') AS business_name,
		       COALESCE(u.full_name, '') AS applicant_name,
		       COALESCE(u.phone, '') AS applicant_phone
		FROM merchant_change_requests q
		LEFT JOIN merchant_onboarding_applications a ON a.id = q.application_id
		LEFT JOIN merchants m ON m.id = q.merchant_id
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

	var changes map[string]changeField
	if err := json.Unmarshal(cr.Changes, &changes); err != nil || len(changes) == 0 {
		response.Error(w, http.StatusBadRequest, "Change request has no changes")
		return
	}

	merchantID := cr.MerchantID
	if merchantID == nil {
		var mid uuid.UUID
		_ = h.db().WithContext(r.Context()).Raw(`SELECT id FROM merchants WHERE user_id = ?`, cr.UserID).Scan(&mid).Error
		if mid != uuid.Nil {
			merchantID = &mid
		}
	}

	switch cr.RequestType {
	case "services":
		if merchantID == nil {
			response.Error(w, http.StatusBadRequest, "Could not resolve the merchant for this request")
			return
		}
		slugs, _ := changeFieldStringSlice(changes, "service_ids")
		if err := h.applyServiceChange(r.Context(), *merchantID, slugs); err != nil {
			adminFail(w, "ApproveMerchantChangeRequest.services", err, http.StatusBadRequest)
			return
		}
		_ = restaurant.SyncMasterCategoriesForMerchant(r.Context(), h.db(), *merchantID)
	case "cuisines":
		if merchantID == nil {
			response.Error(w, http.StatusBadRequest, "Could not resolve the merchant for this request")
			return
		}
		cuisineIDs, _ := changeFieldStringSlice(changes, "cuisine_ids")
		if err := h.applyCuisineChange(r.Context(), *merchantID, cuisineIDs); err != nil {
			adminFail(w, "ApproveMerchantChangeRequest.cuisines", err, http.StatusBadRequest)
			return
		}
	case "scope":
		if merchantID == nil {
			response.Error(w, http.StatusBadRequest, "Could not resolve the merchant for this request")
			return
		}
		if err := h.applyScopeChange(r.Context(), *merchantID, changes); err != nil {
			adminFail(w, "ApproveMerchantChangeRequest.scope", err, http.StatusBadRequest)
			return
		}
	default:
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
	}

	if err := h.db().WithContext(r.Context()).Exec(`
		UPDATE merchant_change_requests SET status = 'approved', reviewer_id = ?, reviewed_at = now(), updated_at = now()
		WHERE id = ? AND status = 'pending'`, adminID, id).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Changes were applied but the request could not be marked approved")
		return
	}
	response.Success(w, http.StatusOK, "Change request approved and applied", nil)
}

// applyServiceChange resolves the requested service slugs/UUIDs, replaces the
// merchant's merchant_services rows (first match becomes primary), and syncs
// merchants.service_id/business_type to the new primary service.
func (h *AdminHandler) applyServiceChange(ctx context.Context, merchantID uuid.UUID, slugsOrIDs []string) error {
	if len(slugsOrIDs) == 0 {
		return fmt.Errorf("no services were provided in this request")
	}
	type svcRow struct {
		ID   uuid.UUID `gorm:"column:id"`
		Slug string    `gorm:"column:slug"`
	}
	var resolved []svcRow
	if err := h.db().WithContext(ctx).Raw(`
		SELECT id, slug FROM services WHERE slug IN (?) OR id::text IN (?)
	`, slugsOrIDs, slugsOrIDs).Scan(&resolved).Error; err != nil {
		return err
	}
	if len(resolved) == 0 {
		return fmt.Errorf("none of the requested services could be resolved")
	}
	primary := resolved[0]
	return h.db().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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
	})
}

// applyCuisineChange replaces merchant_category_map for the merchant, but only when
// it currently offers a food-related service — mirroring the guard already enforced
// on the merchant-facing restaurant.UpdateMyCuisines endpoint.
func (h *AdminHandler) applyCuisineChange(ctx context.Context, merchantID uuid.UUID, cuisineIDs []string) error {
	var foodCount int64
	_ = h.db().WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM merchant_services ms
		JOIN services s ON s.id = ms.service_id
		JOIN verticals v ON v.id = s.vertical_id
		WHERE ms.merchant_id = ? AND v.slug = 'food_delivery'
	`, merchantID).Scan(&foodCount).Error
	if foodCount == 0 {
		_ = h.db().WithContext(ctx).Raw(`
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
	return h.db().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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
	})
}

// applyScopeChange updates merchants.country_id and/or the JSONB keys under
// merchants.config (service_scope, global_shipping_enabled), following the same
// jsonb_set(COALESCE(config, '{}'::jsonb), ...) pattern used elsewhere in this
// codebase (e.g. restaurant.pharmacy_vault.go's prescription_vault_mode writes).
func (h *AdminHandler) applyScopeChange(ctx context.Context, merchantID uuid.UUID, changes map[string]changeField) error {
	return h.db().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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
			enabled := fmt.Sprint(c.New) == "true"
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
	})
}

// SuspendMerchantChangeRequest puts a pending request on hold without approving or
// rejecting it outright — e.g. while an admin verifies a document before deciding.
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
	res := h.db().WithContext(r.Context()).Exec(`
		UPDATE merchant_change_requests
		SET status = 'suspended', rejection_reason = ?, reviewer_id = ?, reviewed_at = now(), updated_at = now()
		WHERE id = ? AND status = 'pending'`, reason, adminID, id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to suspend request")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Pending request not found")
		return
	}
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
	var cr adminChangeRequest
	_ = h.db().WithContext(r.Context()).Raw(`SELECT * FROM merchant_change_requests WHERE id = ? AND status = 'pending'`, id).Scan(&cr).Error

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

	// If this change request included a COD enablement request, mark the merchant's COD status as rejected.
	if len(cr.Changes) > 0 {
		var changes map[string]changeField
		if err := json.Unmarshal(cr.Changes, &changes); err == nil {
			if _, hasCOD := changes["cod_enabled"]; hasCOD {
				merchantID := cr.MerchantID
				if merchantID == nil && cr.UserID != uuid.Nil {
					var mid uuid.UUID
					_ = h.db().WithContext(r.Context()).Raw(`SELECT id FROM merchants WHERE user_id = ?`, cr.UserID).Scan(&mid).Error
					if mid != uuid.Nil {
						merchantID = &mid
					}
				}
				if merchantID != nil && *merchantID != uuid.Nil {
					_ = h.db().WithContext(r.Context()).Exec(`
						UPDATE merchants SET cod_enabled = false, cod_status = 'rejected', updated_at = now()
						WHERE id = ?`, *merchantID).Error
				}
			}
		}
	}

	response.Success(w, http.StatusOK, "Change request rejected", nil)
}
