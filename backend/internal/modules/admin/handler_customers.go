package admin

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/phone"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

type adminCustomerDetailResponse struct {
	ID             uuid.UUID            `json:"id"`
	FullName       string               `json:"full_name"`
	Phone          string               `json:"phone"`
	Email          string               `json:"email"`
	CountryCode    string               `json:"country_code"`
	Status         string               `json:"status"`
	IsActive       bool                 `json:"is_active"`
	IsVIP          bool                 `json:"is_vip"`
	NextOfKinName  string               `json:"next_of_kin_name"`
	NextOfKinPhone string               `json:"next_of_kin_phone"`
	CreatedAt      time.Time            `json:"created_at"`
	Addresses      []models.UserAddress `json:"addresses"`
}

type adminUpdateCustomerInput struct {
	FullName       *string `json:"full_name,omitempty"`
	Phone          *string `json:"phone,omitempty"`
	Email          *string `json:"email,omitempty"`
	CountryCode    *string `json:"country_code,omitempty"`
	NextOfKinName  *string `json:"next_of_kin_name,omitempty"`
	NextOfKinPhone *string `json:"next_of_kin_phone,omitempty"`
	Status         *string `json:"status,omitempty"`
	IsActive       *bool   `json:"is_active,omitempty"`
	IsVIP          *bool   `json:"is_vip,omitempty"`
}

type adminCustomerAddressInput struct {
	Label         *string  `json:"label,omitempty"`
	FullAddress   *string  `json:"full_address,omitempty"`
	Street        *string  `json:"street,omitempty"`
	Area          *string  `json:"area,omitempty"`
	City          *string  `json:"city,omitempty"`
	State         *string  `json:"state_code,omitempty"`
	PostalCode    *string  `json:"zip_code,omitempty"`
	FloorUnit     *string  `json:"floor_unit,omitempty"`
	BuildingName  *string  `json:"building_name,omitempty"`
	Landmark      *string  `json:"landmark,omitempty"`
	SafePlaceNote *string  `json:"safe_place_note,omitempty"`
	Country       *string  `json:"country,omitempty"`
	Latitude      *float64 `json:"latitude,omitempty"`
	Longitude     *float64 `json:"longitude,omitempty"`
	IsDefault     *bool    `json:"is_default,omitempty"`
}

func (h *AdminHandler) GetCustomerDetail(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid customer ID")
		return
	}

	var u models.User
	if err := h.db().WithContext(r.Context()).Where("id = ? AND deleted_at IS NULL", userID).First(&u).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Customer not found")
		return
	}

	var addresses []models.UserAddress
	_ = h.db().WithContext(r.Context()).
		Where("user_id = ? AND deleted_at IS NULL", userID).
		Order("is_default DESC, created_at DESC").
		Find(&addresses).Error

	var isVIP bool
	_ = h.db().WithContext(r.Context()).Raw(`
		SELECT COALESCE(is_vip, false) FROM user_profiles WHERE user_id = ? LIMIT 1
	`, userID).Scan(&isVIP).Error

	em := ""
	if u.Email != nil {
		em = *u.Email
	}
	nokName := ""
	if u.NextOfKinName != nil {
		nokName = *u.NextOfKinName
	}
	nokPhone := ""
	if u.NextOfKinPhone != nil {
		nokPhone = *u.NextOfKinPhone
	}

	response.Success(w, http.StatusOK, "Customer detail loaded", adminCustomerDetailResponse{
		ID:             u.ID,
		FullName:       u.FullName,
		Phone:          u.Phone,
		Email:          em,
		CountryCode:    u.CountryCode,
		Status:         u.Status,
		IsActive:       u.Status == "active",
		IsVIP:          isVIP,
		NextOfKinName:  nokName,
		NextOfKinPhone: nokPhone,
		CreatedAt:      u.CreatedAt,
		Addresses:      addresses,
	})
}

func (h *AdminHandler) UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid customer ID")
		return
	}
	var req adminUpdateCustomerInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	var u models.User
	if err := h.db().WithContext(r.Context()).Where("id = ? AND deleted_at IS NULL", userID).First(&u).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Customer not found")
		return
	}

	updates := map[string]interface{}{"updated_at": time.Now().UTC()}
	if req.FullName != nil && strings.TrimSpace(*req.FullName) != "" {
		updates["full_name"] = strings.TrimSpace(*req.FullName)
	}
	if req.CountryCode != nil && strings.TrimSpace(*req.CountryCode) != "" {
		updates["country_code"] = strings.ToUpper(strings.TrimSpace(*req.CountryCode))
	}
	if req.Phone != nil && strings.TrimSpace(*req.Phone) != "" {
		cc := u.CountryCode
		if req.CountryCode != nil && strings.TrimSpace(*req.CountryCode) != "" {
			cc = strings.ToUpper(strings.TrimSpace(*req.CountryCode))
		}
		ph := strings.TrimSpace(*req.Phone)
		if norm, perr := phone.NormalizeE164(ph, cc); perr == nil {
			ph = norm
		}
		var dup int64
		if err := h.db().WithContext(r.Context()).Table("users").
			Where("phone = ? AND id <> ? AND deleted_at IS NULL", ph, userID).
			Count(&dup).Error; err == nil && dup > 0 {
			response.Error(w, http.StatusConflict, ErrDuplicatePhone.Error())
			return
		}
		updates["phone"] = ph
	}
	if req.Email != nil {
		em := strings.ToLower(strings.TrimSpace(*req.Email))
		if em == "" {
			updates["email"] = nil
		} else {
			var dup int64
			if err := h.db().WithContext(r.Context()).Table("users").
				Where("LOWER(email) = ? AND id <> ? AND deleted_at IS NULL", em, userID).
				Count(&dup).Error; err == nil && dup > 0 {
				response.Error(w, http.StatusConflict, ErrDuplicateEmail.Error())
				return
			}
			updates["email"] = em
		}
	}
	if req.NextOfKinName != nil {
		v := strings.TrimSpace(*req.NextOfKinName)
		if v == "" {
			updates["next_of_kin_name"] = nil
		} else {
			updates["next_of_kin_name"] = v
		}
	}
	if req.NextOfKinPhone != nil {
		v := strings.TrimSpace(*req.NextOfKinPhone)
		if v == "" {
			updates["next_of_kin_phone"] = nil
		} else {
			updates["next_of_kin_phone"] = v
		}
	}
	if req.Status != nil && strings.TrimSpace(*req.Status) != "" {
		st := strings.ToLower(strings.TrimSpace(*req.Status))
		if st == "active" || st == "suspended" || st == "inactive" || st == "banned" {
			updates["status"] = st
		}
	} else if req.IsActive != nil {
		if *req.IsActive {
			updates["status"] = "active"
		} else {
			updates["status"] = "suspended"
		}
	}

	if err := h.db().WithContext(r.Context()).Table("users").Where("id = ?", userID).Updates(updates).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update customer")
		return
	}

	if req.IsVIP != nil {
		_ = h.db().WithContext(r.Context()).Exec(`
			INSERT INTO user_profiles (user_id, is_vip, updated_at)
			VALUES (?, ?, now())
			ON CONFLICT (user_id) DO UPDATE SET is_vip = EXCLUDED.is_vip, updated_at = now()
		`, userID, *req.IsVIP).Error
	}

	actorID := middleware.GetUserID(r)
	if actorID != uuid.Nil {
		_ = writeAudit(h.db(), actorID, "admin.customer.update", "user", &userID, updates)
	}

	h.GetCustomerDetail(w, r)
}

func (h *AdminHandler) AddCustomerAddress(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid customer ID")
		return
	}
	var req adminCustomerAddressInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.FullAddress == nil || strings.TrimSpace(*req.FullAddress) == "" {
		response.Error(w, http.StatusBadRequest, "full_address is required")
		return
	}
	lat := 23.8103
	lng := 90.4125
	if req.Latitude != nil && req.Longitude != nil {
		lat, lng = *req.Latitude, *req.Longitude
	}
	isDef := req.IsDefault != nil && *req.IsDefault
	addr := models.UserAddress{
		UserID:      userID,
		FullAddress: strings.TrimSpace(*req.FullAddress),
		Location:    models.GeoPoint{Lat: lat, Lng: lng},
		Lat:         &lat,
		Lng:         &lng,
		IsDefault:   isDef,
		Country:     "BD",
	}
	if req.Label != nil && strings.TrimSpace(*req.Label) != "" {
		v := strings.TrimSpace(*req.Label)
		addr.Label = &v
	}
	if req.Street != nil {
		v := strings.TrimSpace(*req.Street)
		addr.Street = &v
	}
	if req.Area != nil {
		v := strings.TrimSpace(*req.Area)
		addr.Area = &v
	}
	if req.City != nil {
		v := strings.TrimSpace(*req.City)
		addr.City = &v
	}
	if req.State != nil {
		v := strings.TrimSpace(*req.State)
		addr.State = &v
	}
	if req.PostalCode != nil {
		v := strings.ToUpper(strings.TrimSpace(*req.PostalCode))
		addr.PostalCode = &v
	}
	if req.FloorUnit != nil {
		v := strings.TrimSpace(*req.FloorUnit)
		addr.FloorUnit = &v
	}
	if req.BuildingName != nil {
		v := strings.TrimSpace(*req.BuildingName)
		addr.BuildingName = &v
	}
	if req.Landmark != nil {
		v := strings.TrimSpace(*req.Landmark)
		addr.Landmark = &v
	}
	if req.SafePlaceNote != nil {
		v := strings.TrimSpace(*req.SafePlaceNote)
		addr.SafePlaceNote = &v
	}
	if req.Country != nil && strings.TrimSpace(*req.Country) != "" {
		addr.Country = strings.ToUpper(strings.TrimSpace(*req.Country))
	}

	err = h.db().WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if addr.IsDefault {
			if err := tx.Model(&models.UserAddress{}).
				Where("user_id = ? AND is_default = true", userID).
				Update("is_default", false).Error; err != nil {
				return err
			}
		}
		return tx.Create(&addr).Error
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to add address")
		return
	}
	response.Success(w, http.StatusCreated, "Customer address added", addr)
}

func (h *AdminHandler) UpdateCustomerAddress(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid customer ID")
		return
	}
	addressID, err := uuid.Parse(chi.URLParam(r, "addressId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid address ID")
		return
	}
	var req adminCustomerAddressInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	var addr models.UserAddress
	err = h.db().WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ? AND user_id = ? AND deleted_at IS NULL", addressID, userID).First(&addr).Error; err != nil {
			return err
		}
		if req.Label != nil {
			v := strings.TrimSpace(*req.Label)
			addr.Label = &v
		}
		if req.FullAddress != nil && strings.TrimSpace(*req.FullAddress) != "" {
			addr.FullAddress = strings.TrimSpace(*req.FullAddress)
		}
		if req.Street != nil {
			v := strings.TrimSpace(*req.Street)
			addr.Street = &v
		}
		if req.Area != nil {
			v := strings.TrimSpace(*req.Area)
			addr.Area = &v
		}
		if req.City != nil {
			v := strings.TrimSpace(*req.City)
			addr.City = &v
		}
		if req.State != nil {
			v := strings.TrimSpace(*req.State)
			addr.State = &v
		}
		if req.PostalCode != nil {
			v := strings.ToUpper(strings.TrimSpace(*req.PostalCode))
			addr.PostalCode = &v
		}
		if req.FloorUnit != nil {
			v := strings.TrimSpace(*req.FloorUnit)
			addr.FloorUnit = &v
		}
		if req.BuildingName != nil {
			v := strings.TrimSpace(*req.BuildingName)
			addr.BuildingName = &v
		}
		if req.Landmark != nil {
			v := strings.TrimSpace(*req.Landmark)
			addr.Landmark = &v
		}
		if req.SafePlaceNote != nil {
			v := strings.TrimSpace(*req.SafePlaceNote)
			addr.SafePlaceNote = &v
		}
		if req.Country != nil && strings.TrimSpace(*req.Country) != "" {
			addr.Country = strings.ToUpper(strings.TrimSpace(*req.Country))
		}
		if req.Latitude != nil && req.Longitude != nil {
			la, lo := *req.Latitude, *req.Longitude
			addr.Location = models.GeoPoint{Lat: la, Lng: lo}
			addr.Lat = &la
			addr.Lng = &lo
		}
		if req.IsDefault != nil {
			addr.IsDefault = *req.IsDefault
			if addr.IsDefault {
				if err := tx.Model(&models.UserAddress{}).
					Where("user_id = ? AND id <> ? AND is_default = true", userID, addressID).
					Update("is_default", false).Error; err != nil {
					return err
				}
			}
		}
		addr.UpdatedAt = time.Now().UTC()
		return tx.Save(&addr).Error
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			response.Error(w, http.StatusNotFound, "Address not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to update address")
		return
	}
	response.Success(w, http.StatusOK, "Customer address updated", addr)
}

func (h *AdminHandler) DeleteCustomerAddress(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid customer ID")
		return
	}
	addressID, err := uuid.Parse(chi.URLParam(r, "addressId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid address ID")
		return
	}
	res := h.db().WithContext(r.Context()).Where("id = ? AND user_id = ?", addressID, userID).Delete(&models.UserAddress{})
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete address")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Address not found")
		return
	}
	response.Success(w, http.StatusOK, "Customer address deleted", nil)
}
