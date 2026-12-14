package restaurant

import (
	"sync"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

func generatePharmacyCode() string {
	const chars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("PHM-%04d", time.Now().UnixNano()%10000)
	}
	for i := range b {
		b[i] = chars[int(b[i])%len(chars)]
	}
	return "PHM-" + string(b)
}

func slugifyPharmacyName(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	res := strings.Trim(b.String(), "-")
	if res == "" {
		res = "pharmacy"
	}
	return fmt.Sprintf("%s-%s", res, uuid.NewString()[:6])
}

// RegisterPharmacyMerchantRoutes mounts merchant-authenticated pharmacy endpoints under /api/v1/merchant.
func (h *RestaurantHandler) RegisterPharmacyMerchantRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler, db *gorm.DB) {
	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)
		protected.Use(RequireMerchantFeature(db, "prescription_vault"))
		protected.Post("/pharmacy/unlock-prescription", h.UnlockPrescription(db))
		protected.Put("/pharmacy/prescription-digital", h.UpdateDigitalPrescription(db))
		protected.Post("/pharmacy/view-original-log", h.LogOriginalPrescriptionView(db))
		protected.Get("/pharmacy/prescription-logs", h.ListPrescriptionLogs(db))
		protected.Get("/pharmacy/orders", h.PharmacyOrders(db))
		protected.Get("/pharmacy/vault-settings", h.VaultSettings(db))
		protected.Put("/pharmacy/vault-settings", h.UpdateVaultSettings(db))
		protected.Post("/pharmacy/vault-lock", h.LockVault())
		protected.Put("/pharmacy/sealed-bag", h.SetSealedBag(db))
	})
}

// RegisterPharmacyPublicRoutes mounts pharmacy onboarding endpoints under /api/v1/pharmacy.
func (h *RestaurantHandler) RegisterPharmacyPublicRoutes(r chi.Router, db *gorm.DB) {
	r.Post("/quick-register", h.QuickRegisterPharmacy(db))
}

type unlockPrescriptionRequest struct {
	OrderID      string `json:"order_id"`
	PharmacyCode string `json:"pharmacy_code"`
}

func (h *RestaurantHandler) UnlockPrescription(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := middleware.GetUserID(r)
		if userID == uuid.Nil {
			response.Error(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		access, err := h.service.ResolveMerchantAccess(r.Context(), userID)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		if access == nil {
			response.Error(w, http.StatusNotFound, "No merchant linked to this account")
			return
		}

		var req unlockPrescriptionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		orderID, err := uuid.Parse(strings.TrimSpace(req.OrderID))
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid order_id")
			return
		}

		var merchant models.Merchant
		if err := db.WithContext(r.Context()).First(&merchant, "id = ?", access.MerchantID).Error; err != nil {
			response.Error(w, http.StatusNotFound, "Merchant not found")
			return
		}

		ensurePharmacyCode(r.Context(), db, &merchant)

		// The code requirement depends on the store's chosen vault mode (code / session / open).
		mode := vaultModeFor(r.Context(), db, access.MerchantID)
		how := "pharmacy code"
		switch {
		case mode == vaultModeOpen:
			how = "open mode (no code)"
		case mode == vaultModeSession && h.vaultSessionActive(r.Context(), access.MerchantID, userID):
			how = "unlocked session"
		default:
			if merchant.PharmacyCode == nil || !strings.EqualFold(strings.TrimSpace(req.PharmacyCode), strings.TrimSpace(*merchant.PharmacyCode)) {
				response.Error(w, http.StatusForbidden, "Invalid pharmacy code")
				return
			}
			if mode == vaultModeSession {
				h.startVaultSession(r.Context(), access.MerchantID, userID)
			}
		}

		var ord models.Order
		if err := db.WithContext(r.Context()).
			Where("id = ? AND merchant_id = ?", orderID, access.MerchantID).
			First(&ord).Error; err != nil {
			response.Error(w, http.StatusNotFound, "Order not found")
			return
		}

		prescURL := ""
		if ord.PrescriptionURL != nil {
			prescURL = *ord.PrescriptionURL
		}

		var prescDigital string
		_ = db.WithContext(r.Context()).Raw(
			`SELECT COALESCE(metadata->>'prescription_digital', '') FROM orders WHERE id = ?`,
			orderID,
		).Scan(&prescDigital).Error

		logVaultAccess(r.Context(), db, orderID, access.MerchantID, userID, how)

		response.Success(w, http.StatusOK, "Prescription unlocked", map[string]interface{}{
			"prescription_url":   prescURL,
			"prescription_notes": prescDigital,
		})
	}
}

type quickRegisterPharmacyRequest struct {
	BusinessName      string `json:"business_name"`
	Phone             string `json:"phone"`
	Address           string `json:"address"`
	DrugLicenseNumber string `json:"drug_license_number"`
	StorePhotoURL     string `json:"store_photo_url"`
	NidPhotoURL       string `json:"nid_photo_url"`
}

func (h *RestaurantHandler) QuickRegisterPharmacy(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req quickRegisterPharmacyRequest
		ct := strings.ToLower(r.Header.Get("Content-Type"))
		if strings.HasPrefix(ct, "multipart/form-data") {
			if err := r.ParseMultipartForm(10 << 20); err != nil {
				response.Error(w, http.StatusBadRequest, "Invalid multipart form")
				return
			}
			req.BusinessName = r.FormValue("business_name")
			if strings.TrimSpace(req.BusinessName) == "" {
				req.BusinessName = r.FormValue("pharmacy_name")
			}
			req.Phone = r.FormValue("phone")
			req.Address = r.FormValue("address")
			req.DrugLicenseNumber = r.FormValue("drug_license_number")
			req.StorePhotoURL = r.FormValue("store_photo_url")
			req.NidPhotoURL = r.FormValue("nid_photo_url")
		} else {
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				response.Error(w, http.StatusBadRequest, "Invalid request body")
				return
			}
		}

		req.BusinessName = strings.TrimSpace(req.BusinessName)
		req.Phone = strings.TrimSpace(req.Phone)
		req.Address = strings.TrimSpace(req.Address)
		req.DrugLicenseNumber = strings.TrimSpace(req.DrugLicenseNumber)
		req.StorePhotoURL = strings.TrimSpace(req.StorePhotoURL)
		req.NidPhotoURL = strings.TrimSpace(req.NidPhotoURL)

		if req.BusinessName == "" || req.Phone == "" {
			response.Error(w, http.StatusBadRequest, "business_name and phone are required")
			return
		}

		userID := middleware.GetUserID(r)
		if userID == uuid.Nil {
			var existingUser models.User
			err := db.WithContext(r.Context()).Where("phone = ?", req.Phone).First(&existingUser).Error
			if err == nil {
				userID = existingUser.ID
			} else {
				newUser := models.User{
					Phone:    req.Phone,
					FullName: req.BusinessName,
					Role:     "merchant",
					Status:   "active",
				}
				if err := db.WithContext(r.Context()).Create(&newUser).Error; err != nil {
					response.Error(w, http.StatusInternalServerError, "Failed to create user")
					return
				}
				userID = newUser.ID
			}
		}

		code := generatePharmacyCode()
		bizType := "pharmacy"
		merchant := models.Merchant{
			UserID:            userID,
			BusinessName:      req.BusinessName,
			Slug:              slugifyPharmacyName(req.BusinessName),
			BusinessType:      &bizType,
			Phone:             &req.Phone,
			FullAddress:       &req.Address,
			Status:            "active",
			IsVerified:        true,
			IsInstantPharmacy: true,
			PharmacyCode:      &code,
			DrugLicenseNumber: &req.DrugLicenseNumber,
		}
		if req.StorePhotoURL != "" {
			merchant.LogoURL = &req.StorePhotoURL
		}

		if err := db.WithContext(r.Context()).Create(&merchant).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to create pharmacy merchant")
			return
		}

		response.Success(w, http.StatusCreated, "Pharmacy registered", map[string]interface{}{
			"merchant_id":   merchant.ID,
			"pharmacy_code": code,
			"status":        "active",
		})
	}
}


var prescriptionLogsOnce sync.Once

func ensurePrescriptionLogsTable(db *gorm.DB) {
	prescriptionLogsOnce.Do(func() {

	_ = db.Exec(`
		CREATE TABLE IF NOT EXISTS prescription_edit_logs (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			order_id UUID NOT NULL,
			merchant_id UUID NOT NULL,
			edited_by_user_id UUID NOT NULL,
			edited_by_name TEXT,
			action_type TEXT NOT NULL DEFAULT 'edit_digital',
			old_text TEXT,
			new_text TEXT,
			reason TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)
	`).Error

	})
}


func (h *RestaurantHandler) UpdateDigitalPrescription(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := middleware.GetUserID(r)
		if userID == uuid.Nil {
			response.Error(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		access, err := h.service.ResolveMerchantAccess(r.Context(), userID)
		if err != nil || access == nil {
			response.Error(w, http.StatusForbidden, "Merchant access required")
			return
		}
		var req struct {
			OrderID     string `json:"order_id"`
			DigitalText string `json:"digital_text"`
			Reason      string `json:"reason"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid request body")
			return
		}
		orderID, err := uuid.Parse(strings.TrimSpace(req.OrderID))
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid order_id")
			return
		}
		newText := strings.TrimSpace(req.DigitalText)
		if newText == "" {
			response.Error(w, http.StatusBadRequest, "digital_text is required")
			return
		}
		ensurePrescriptionLogsTable(db)

		var oldText string
		_ = db.WithContext(r.Context()).Raw(`SELECT COALESCE(metadata->>'prescription_digital', '') FROM orders WHERE id = ? AND merchant_id = ?`, orderID, access.MerchantID).Scan(&oldText).Error

		var editorName string
		_ = db.WithContext(r.Context()).Raw(`SELECT COALESCE(NULLIF(full_name, ''), phone, 'Staff') FROM users WHERE id = ?`, userID).Scan(&editorName).Error

		patchBytes, _ := json.Marshal(map[string]interface{}{
			"prescription_digital":          newText,
			"prescription_edited_by":        editorName,
			"prescription_edited_at":        time.Now().UTC().Format(time.RFC3339),
			"prescription_last_edit_reason": strings.TrimSpace(req.Reason),
		})
		if err := db.WithContext(r.Context()).Exec(`
			UPDATE orders SET metadata = COALESCE(metadata, '{}'::jsonb) || ?::jsonb, updated_at = now()
			WHERE id = ? AND merchant_id = ?
		`, string(patchBytes), orderID, access.MerchantID).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to update digital prescription")
			return
		}

		_ = db.WithContext(r.Context()).Exec(`
			INSERT INTO prescription_edit_logs (order_id, merchant_id, edited_by_user_id, edited_by_name, action_type, old_text, new_text, reason)
			VALUES (?, ?, ?, ?, 'edit_digital', ?, ?, ?)
		`, orderID, access.MerchantID, userID, editorName, oldText, newText, strings.TrimSpace(req.Reason)).Error

		response.Success(w, http.StatusOK, "Digital prescription updated and logged", map[string]interface{}{
			"order_id":     orderID,
			"digital_text": newText,
			"edited_by":    editorName,
		})
	}
}

func (h *RestaurantHandler) LogOriginalPrescriptionView(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := middleware.GetUserID(r)
		if userID == uuid.Nil {
			response.Error(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		access, err := h.service.ResolveMerchantAccess(r.Context(), userID)
		if err != nil || access == nil {
			response.Error(w, http.StatusForbidden, "Merchant access required")
			return
		}
		var req struct {
			OrderID string `json:"order_id"`
			Reason  string `json:"reason"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		orderID, err := uuid.Parse(strings.TrimSpace(req.OrderID))
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid order_id")
			return
		}
		ensurePrescriptionLogsTable(db)
		var editorName string
		_ = db.WithContext(r.Context()).Raw(`SELECT COALESCE(NULLIF(full_name, ''), phone, 'Staff') FROM users WHERE id = ?`, userID).Scan(&editorName).Error
		_ = db.WithContext(r.Context()).Exec(`
			INSERT INTO prescription_edit_logs (order_id, merchant_id, edited_by_user_id, edited_by_name, action_type, reason)
			VALUES (?, ?, ?, ?, 'view_original_fallback', ?)
		`, orderID, access.MerchantID, userID, editorName, strings.TrimSpace(req.Reason)).Error
		response.Success(w, http.StatusOK, "Original view logged", nil)
	}
}

func (h *RestaurantHandler) ListPrescriptionLogs(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := middleware.GetUserID(r)
		if userID == uuid.Nil {
			response.Error(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		access, err := h.service.ResolveMerchantAccess(r.Context(), userID)
		if err != nil || access == nil {
			response.Error(w, http.StatusForbidden, "Merchant access required")
			return
		}
		ensurePrescriptionLogsTable(db)
		type logRow struct {
			ID           uuid.UUID `json:"id"`
			OrderID      uuid.UUID `json:"order_id"`
			EditedByName string    `json:"edited_by_name"`
			ActionType   string    `json:"action_type"`
			OldText      string    `json:"old_text"`
			NewText      string    `json:"new_text"`
			Reason       string    `json:"reason"`
			CreatedAt    time.Time `json:"created_at"`
		}
		rows := make([]logRow, 0)
		_ = db.WithContext(r.Context()).Raw(`
			SELECT id, order_id, COALESCE(edited_by_name, '') AS edited_by_name, action_type,
			       COALESCE(old_text, '') AS old_text, COALESCE(new_text, '') AS new_text,
			       COALESCE(reason, '') AS reason, created_at
			FROM prescription_edit_logs
			WHERE merchant_id = ?
			ORDER BY created_at DESC LIMIT 50
		`, access.MerchantID).Scan(&rows).Error
		response.Success(w, http.StatusOK, "Prescription logs", rows)
	}
}
