package restaurant

import (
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
		protected.Post("/pharmacy/unlock-prescription", h.UnlockPrescription(db))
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

		if (merchant.PharmacyCode == nil || strings.TrimSpace(*merchant.PharmacyCode) == "") &&
			merchant.BusinessType != nil && strings.EqualFold(*merchant.BusinessType, "pharmacy") {
			code := generatePharmacyCode()
			merchant.PharmacyCode = &code
			_ = db.WithContext(r.Context()).Model(&merchant).Update("pharmacy_code", code).Error
		}

		if merchant.PharmacyCode == nil || !strings.EqualFold(strings.TrimSpace(req.PharmacyCode), strings.TrimSpace(*merchant.PharmacyCode)) {
			response.Error(w, http.StatusForbidden, "Invalid pharmacy code")
			return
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

		response.Success(w, http.StatusOK, "Prescription unlocked", map[string]interface{}{
			"prescription_url": prescURL,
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
