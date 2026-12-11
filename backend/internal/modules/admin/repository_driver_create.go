package admin

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/logistics"
	"github.com/kazi/delivery-platform/internal/shared/phone"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func resolvePostGISZoneID(ctx context.Context, db *gorm.DB, lat, lng float64) *uuid.UUID {
	if db == nil || (lat == 0 && lng == 0) {
		return nil
	}
	var zid uuid.UUID
	err := db.WithContext(ctx).Raw(`
		SELECT id FROM zones
		WHERE is_active = true AND boundary IS NOT NULL
		  AND ST_Contains(boundary::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326))
		ORDER BY created_at ASC
		LIMIT 1
	`, lng, lat).Scan(&zid).Error
	if err == nil && zid != uuid.Nil {
		return &zid
	}
	return nil
}

func syncDriverPrimaryZone(tx *gorm.DB, driverID, zoneID uuid.UUID) {
	if tx == nil || driverID == uuid.Nil || zoneID == uuid.Nil {
		return
	}
	_ = tx.Exec(`UPDATE driver_zones SET is_primary = false WHERE driver_id = ?`, driverID).Error
	_ = tx.Exec(`
		INSERT INTO driver_zones (driver_id, zone_id, is_primary, assigned_at)
		VALUES (?, ?, true, now())
		ON CONFLICT (driver_id, zone_id) DO UPDATE SET is_primary = true, assigned_at = now()
	`, driverID, zoneID).Error
}

func mergeDriverDocuments(existing models.JSON, patch map[string]interface{}) map[string]interface{} {
	merged := map[string]interface{}{}
	if len(existing) > 0 {
		_ = json.Unmarshal(existing, &merged)
	}
	for k, rawVal := range patch {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		if rawVal == nil {
			delete(merged, key)
			continue
		}
		if s, ok := rawVal.(string); ok {
			val := strings.TrimSpace(s)
			if val == "" {
				delete(merged, key)
			} else {
				merged[key] = val
			}
			continue
		}
		merged[key] = rawVal
	}
	return merged
}

func syncDocsToAppUpdates(patch map[string]interface{}, appUpdates map[string]interface{}) {
	docColMap := map[string]string{
		"nid_front_url":     "nid_front_url",
		"nid_front":         "nid_front_url",
		"nid_back_url":      "nid_back_url",
		"nid_back":          "nid_back_url",
		"license_url":       "license_url",
		"license":           "license_url",
		"license_back_url":  "license_back_url",
		"license_back":      "license_back_url",
		"vehicle_photo_url": "vehicle_photo_url",
		"vehicle_photo":     "vehicle_photo_url",
		"selfie_url":        "selfie_url",
		"selfie":            "selfie_url",
		"avatar_url":        "avatar_url",
	}
	for k, col := range docColMap {
		if rawVal, ok := patch[k]; ok {
			if rawVal == nil {
				appUpdates[col] = nil
				continue
			}
			if s, ok := rawVal.(string); ok {
				val := strings.TrimSpace(s)
				if val == "" {
					appUpdates[col] = nil
				} else {
					appUpdates[col] = val
				}
			}
		}
	}
}

func generateSecureRiderPassword(length int) (string, error) {
	if length < 12 {
		length = 12
	}
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789!@#$%"
	out := make([]byte, length)
	maxIdx := big.NewInt(int64(len(alphabet)))
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			return "", err
		}
		out[i] = alphabet[n.Int64()]
	}
	return string(out), nil
}

func defaultMaxWeightForVehicle(vt string) float64 {
	switch strings.ToLower(strings.TrimSpace(vt)) {
	case "bicycle", "cycle":
		return 5.0
	case "ebike", "e-bike", "e_bike":
		return 10.0
	case "motorcycle", "motorbike", "scooter":
		return 15.0
	case "car":
		return 50.0
	case "van", "truck":
		return 250.0
	default:
		return 10.0
	}
}

// ValidateAdminCreateDriverInput checks required fields and cross-field constraints before DB writes.
func ValidateAdminCreateDriverInput(req *AdminCreateDriverInput) error {
	if req == nil {
		return errors.New("request body is required")
	}
	if strings.TrimSpace(req.FullName) == "" {
		return errors.New("full_name is required")
	}
	if strings.TrimSpace(req.Phone) == "" {
		return errors.New("phone is required")
	}
	ft := strings.ToLower(strings.TrimSpace(req.FleetType))
	if ft == "" {
		ft = logistics.FleetTypeKaziSystem
	}
	if ft != logistics.FleetTypeMerchantOwn && ft != logistics.FleetTypeKaziSystem && ft != logistics.FleetTypeThirdParty {
		return errors.New("invalid fleet_type: must be merchant_own, kazi_system, or third_party")
	}
	if ft == logistics.FleetTypeMerchantOwn {
		if strings.TrimSpace(req.MerchantID) == "" {
			return errors.New("merchant_id is required when fleet_type is merchant_own")
		}
		if _, err := uuid.Parse(strings.TrimSpace(req.MerchantID)); err != nil {
			return errors.New("invalid merchant_id UUID")
		}
	}
	if req.MaxWeightKg != nil && *req.MaxWeightKg <= 0 {
		return errors.New("max_weight_kg must be greater than 0")
	}
	if strings.TrimSpace(req.LicenseExpiry) != "" {
		if _, err := time.Parse("2006-01-02", strings.TrimSpace(req.LicenseExpiry)); err != nil {
			return errors.New("invalid license_expiry format: use YYYY-MM-DD")
		}
	}
	return nil
}

func (r *adminRepo) CreateDriver(ctx context.Context, req *AdminCreateDriverInput) (*AdminCreateDriverResult, error) {
	if err := ValidateAdminCreateDriverInput(req); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	fullName := strings.TrimSpace(req.FullName)

	// Resolve country_id & country_code
	var countryID *uuid.UUID
	countryCode := ""
	if strings.TrimSpace(req.CountryID) != "" {
		cid, err := uuid.Parse(strings.TrimSpace(req.CountryID))
		if err != nil {
			return nil, errors.New("invalid country_id UUID")
		}
		var cc string
		if err := r.db.WithContext(ctx).Table("countries").Select("code").Where("id = ? AND deleted_at IS NULL", cid).Scan(&cc).Error; err != nil || strings.TrimSpace(cc) == "" {
			return nil, errors.New("country not found")
		}
		countryID = &cid
		countryCode = strings.ToUpper(strings.TrimSpace(cc))
	} else if strings.TrimSpace(req.CountryCode) != "" {
		cc := strings.ToUpper(strings.TrimSpace(req.CountryCode))
		countryCode = cc
		var cid uuid.UUID
		if err := r.db.WithContext(ctx).Table("countries").Select("id").Where("UPPER(code) = ? AND deleted_at IS NULL", cc).Scan(&cid).Error; err == nil && cid != uuid.Nil {
			countryID = &cid
		}
	}

	normalizedPhone := strings.TrimSpace(req.Phone)
	if norm, perr := phone.NormalizeE164(normalizedPhone, countryCode); perr == nil {
		normalizedPhone = norm
	}

	var emailPtr *string
	if strings.TrimSpace(req.Email) != "" {
		em := strings.ToLower(strings.TrimSpace(req.Email))
		emailPtr = &em
	}

	fleetType := strings.ToLower(strings.TrimSpace(req.FleetType))
	if fleetType == "" {
		fleetType = logistics.FleetTypeKaziSystem
	}
	vehicleType := strings.TrimSpace(req.VehicleType)
	if vehicleType == "" {
		vehicleType = "motorcycle"
	}
	maxWeight := defaultMaxWeightForVehicle(vehicleType)
	if req.MaxWeightKg != nil && *req.MaxWeightKg > 0 {
		maxWeight = *req.MaxWeightKg
	}
	status := "offline"
	if strings.TrimSpace(req.Status) != "" {
		st := strings.ToLower(strings.TrimSpace(req.Status))
		if st == "active" {
			st = "online"
		}
		if st != "online" && st != "offline" && st != "busy" && st != "inactive" && st != "suspended" {
			return nil, errors.New("status must be online, offline, busy, active, inactive or suspended")
		}
		status = st
	}
	isVerified := true
	if req.IsVerified != nil {
		isVerified = *req.IsVerified
	}
	if status == "online" {
		isVerified = true
	}

	var merchantID *uuid.UUID
	if strings.TrimSpace(req.MerchantID) != "" {
		mid, err := uuid.Parse(strings.TrimSpace(req.MerchantID))
		if err != nil {
			return nil, errors.New("invalid merchant_id UUID")
		}
		merchantID = &mid
	}
	var cityID *uuid.UUID
	if strings.TrimSpace(req.CityID) != "" {
		cid, err := uuid.Parse(strings.TrimSpace(req.CityID))
		if err != nil {
			return nil, errors.New("invalid city_id UUID")
		}
		cityID = &cid
	}
	var zoneID *uuid.UUID
	if strings.TrimSpace(req.ZoneID) != "" {
		zid, err := uuid.Parse(strings.TrimSpace(req.ZoneID))
		if err != nil {
			return nil, errors.New("invalid zone_id UUID")
		}
		zoneID = &zid
	}
	var homeZoneID *uuid.UUID
	if strings.TrimSpace(req.HomeZoneID) != "" {
		hzid, err := uuid.Parse(strings.TrimSpace(req.HomeZoneID))
		if err != nil {
			return nil, errors.New("invalid home_zone_id UUID")
		}
		homeZoneID = &hzid
	}
	if zoneID == nil && req.BaseLat != nil && req.BaseLng != nil {
		zoneID = resolvePostGISZoneID(ctx, r.db, *req.BaseLat, *req.BaseLng)
	}
	if homeZoneID == nil && zoneID != nil {
		homeZoneID = zoneID
	}

	var licenseExpiry *time.Time
	if strings.TrimSpace(req.LicenseExpiry) != "" {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(req.LicenseExpiry))
		if err != nil {
			return nil, errors.New("invalid license_expiry format: use YYYY-MM-DD")
		}
		licenseExpiry = &parsed
	}

	rawPassword := ""
	tempPassword := ""
	if strings.TrimSpace(req.Password) != "" {
		rawPassword = strings.TrimSpace(req.Password)
	} else {
		gen, err := generateSecureRiderPassword(14)
		if err != nil {
			return nil, fmt.Errorf("failed to generate password: %w", err)
		}
		rawPassword = gen
		tempPassword = gen
	}
	pwHash, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	var createdDriverID uuid.UUID

	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var dup int64
		if err := tx.Table("users").Where("phone = ? AND deleted_at IS NULL", normalizedPhone).Count(&dup).Error; err != nil {
			return err
		}
		if dup > 0 {
			return ErrDuplicatePhone
		}
		if emailPtr != nil {
			if err := tx.Table("users").Where("LOWER(email) = ? AND deleted_at IS NULL", *emailPtr).Count(&dup).Error; err != nil {
				return err
			}
			if dup > 0 {
				return ErrDuplicateEmail
			}
		}
		if strings.TrimSpace(req.NIDNumber) != "" {
			if err := tx.Table("drivers").Where("LOWER(TRIM(nid_number)) = LOWER(?) AND deleted_at IS NULL", strings.TrimSpace(req.NIDNumber)).Count(&dup).Error; err != nil {
				return err
			}
			if dup > 0 {
				return ErrDuplicateNID
			}
		}
		if strings.TrimSpace(req.LicenseNumber) != "" {
			if err := tx.Table("drivers").Where("LOWER(TRIM(license_number)) = LOWER(?) AND deleted_at IS NULL", strings.TrimSpace(req.LicenseNumber)).Count(&dup).Error; err != nil {
				return err
			}
			if dup > 0 {
				return ErrDuplicateLicense
			}
		}
		if strings.TrimSpace(req.VehicleNumber) != "" {
			if err := tx.Table("drivers").Where("LOWER(TRIM(vehicle_number)) = LOWER(?) AND deleted_at IS NULL", strings.TrimSpace(req.VehicleNumber)).Count(&dup).Error; err != nil {
				return err
			}
			if dup > 0 {
				return ErrDuplicateVehicle
			}
		}

		hashStr := string(pwHash)
		var avatarPtr *string
		if strings.TrimSpace(req.AvatarURL) != "" {
			av := strings.TrimSpace(req.AvatarURL)
			avatarPtr = &av
		}
		user := models.User{
			ID:            uuid.New(),
			Phone:         normalizedPhone,
			Email:         emailPtr,
			PasswordHash:  hashStr,
			FullName:      fullName,
			AvatarURL:     avatarPtr,
			Role:          "driver",
			Status:        "active",
			PhoneVerified: true,
			CountryCode:   countryCode,
			CountryID:     countryID,
			ZoneID:        zoneID,
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}

		_ = tx.Exec(`
			INSERT INTO user_active_roles (user_id, role, is_active, approved_at, created_at)
			VALUES (?, 'driver', true, now(), now())
			ON CONFLICT (user_id, role) DO UPDATE SET is_active = true, approved_at = COALESCE(user_active_roles.approved_at, now())
		`, user.ID).Error

		var docsJSON models.JSON
		if len(req.Documents) > 0 {
			cleaned := mergeDriverDocuments(nil, req.Documents)
			if raw, merr := json.Marshal(cleaned); merr == nil {
				docsJSON = models.JSON(raw)
			}
		}
		var bankJSON models.JSON
		if req.BankAccount != nil {
			if raw, merr := json.Marshal(req.BankAccount); merr == nil {
				bankJSON = models.JSON(raw)
			}
		}

		baseRadius := 5000
		if req.BaseRadiusM != nil && *req.BaseRadiusM > 0 {
			baseRadius = *req.BaseRadiusM
		}

		vtPtr := trimStrPtrVal(vehicleType)
		addrPtr := trimStrPtrVal(req.Address)
		drv := models.Driver{
			ID:                  uuid.New(),
			UserID:              user.ID,
			CountryID:           countryID,
			CountryCode:         countryCode,
			CityID:              cityID,
			CityName:            trimStrPtrVal(req.CityName),
			ZoneID:              zoneID,
			HomeZoneID:          homeZoneID,
			FleetType:           fleetType,
			MerchantID:          merchantID,
			MaxWeightKg:         maxWeight,
			MaxConcurrentOrders: 2,
			VehicleType:         vtPtr,
			VehicleNumber:       trimStrPtrVal(req.VehicleNumber),
			VehicleBrand:        trimStrPtrVal(req.VehicleBrand),
			VehicleModel:        trimStrPtrVal(req.VehicleModel),
			VehicleColor:        trimStrPtrVal(req.VehicleColor),
			LicenseNumber:       trimStrPtrVal(req.LicenseNumber),
			LicenseExpiry:       licenseExpiry,
			NIDNumber:           trimStrPtrVal(req.NIDNumber),
			NIDVerified:         req.NIDVerified,
			Address:             addrPtr,
			Landmark:            trimStrPtrVal(req.Landmark),
			Postcode:            upperTrimStrPtrVal(req.Postcode),
			BaseZoneName:        addrPtr,
			BaseLat:             req.BaseLat,
			BaseLng:             req.BaseLng,
			BaseRadiusM:         &baseRadius,
			SOSContactName:      trimStrPtrVal(req.SOSContactName),
			SOSContactPhone:     trimStrPtrVal(req.SOSContactPhone),
			Documents:           docsJSON,
			BankAccount:         bankJSON,
			Status:              status,
			IsVerified:          isVerified,
			CreatedAt:           now,
			UpdatedAt:           now,
		}
		if req.BaseLat != nil && req.BaseLng != nil {
			drv.BaseZoneSetAt = &now
			drv.LastLocationUpdate = &now
		}
		if err := tx.Create(&drv).Error; err != nil {
			return err
		}
		if req.BaseLat != nil && req.BaseLng != nil {
			if err := tx.Exec(`
				UPDATE drivers
				SET current_location = ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, updated_at = now()
				WHERE id = ?
			`, *req.BaseLng, *req.BaseLat, drv.ID).Error; err != nil {
				return err
			}
		}
		if zoneID != nil {
			syncDriverPrimaryZone(tx, drv.ID, *zoneID)
		}
		createdDriverID = drv.ID
		return nil
	})
	if err != nil {
		return nil, err
	}

	drv, err := r.GetDriverByID(ctx, createdDriverID)
	if err != nil {
		return nil, err
	}
	return &AdminCreateDriverResult{
		Driver:            drv,
		TemporaryPassword: tempPassword,
	}, nil
}

func trimStrPtrVal(s string) *string {
	v := strings.TrimSpace(s)
	if v == "" {
		return nil
	}
	return &v
}

func upperTrimStrPtrVal(s string) *string {
	v := strings.ToUpper(strings.TrimSpace(s))
	if v == "" {
		return nil
	}
	return &v
}
