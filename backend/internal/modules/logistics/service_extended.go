package logistics

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/shared/phone"
	"gorm.io/gorm"
)

// ── Onboarding ──────────────────────────────────────────────────────

func (s *logisticsService) SubmitOnboarding(ctx context.Context, userID uuid.UUID, req *SubmitOnboardingRequest) (*models.DriverOnboardingApplication, error) {
	existing, _ := s.repo.GetOnboardingByUserID(ctx, userID)
	if existing != nil && existing.Status != models.OnboardingRejected {
		if existing.Status == models.OnboardingApproved {
			return nil, newLogisticsUserErr(http.StatusConflict, "application_approved", "Your rider application has already been approved")
		}
		return nil, newLogisticsUserErr(http.StatusConflict, "application_exists", "You already have an active rider application")
	}

	existingDriver, _ := s.repo.FindDriverByUserID(ctx, userID)
	if existingDriver != nil {
		return nil, newLogisticsUserErr(http.StatusConflict, "already_driver", "You are already registered as a driver")
	}

	vehicleType, err := validateVehicleType(req.VehicleType)
	if err != nil {
		return nil, err
	}
	vehicleNumber, err := normalizeVehicleNumber(req.VehicleNumber, vehicleType)
	if err != nil {
		return nil, err
	}
	var user struct {
		FullName    string `gorm:"column:full_name"`
		Phone       string `gorm:"column:phone"`
		Role        string `gorm:"column:role"`
		CountryCode string `gorm:"column:country_code"`
	}
	if qerr := s.db.WithContext(ctx).Table("users").Select("full_name, phone, role, COALESCE(country_code, 'BD') AS country_code").Where("id = ?", userID).Scan(&user).Error; qerr != nil {
		log.Printf("[logistics] SubmitOnboarding load user %s: %v", userID, qerr)
		return nil, newLogisticsUserErr(http.StatusInternalServerError, "onboarding_failed",
			"Could not submit your application. Please try again")
	}

	countryCode := phone.ResolveCountry(user.CountryCode, user.Phone)
	if _, perr := NormalizePhoneForCountry(user.Phone, countryCode); perr != nil {
		return nil, perr
	}

	var nidNumber string
	if strings.TrimSpace(req.NIDNumber) != "" {
		if nidNumber, err = normalizeIDForCountry(req.NIDNumber, countryCode); err != nil {
			return nil, err
		}
	}
	licenseExpiry, err := parseLicenseExpiry(req.LicenseExpiry, time.Now(), countryCode)
	if err != nil {
		return nil, err
	}

	var cityID *uuid.UUID
	if rawCity := strings.TrimSpace(req.CityID); rawCity != "" {
		cid, perr := uuid.Parse(rawCity)
		if perr != nil {
			var matched models.City
			if s.db.WithContext(ctx).Where("LOWER(name) = LOWER(?) AND is_active = true", rawCity).First(&matched).Error == nil {
				cid = matched.ID
				perr = nil
			}
		}
		if perr != nil || !s.cityIsActive(ctx, cid) {
			return nil, newLogisticsUserErr(http.StatusBadRequest, "invalid_city",
				"Please choose an active city")
		}
		cityID = &cid
	}

	// Early NID duplicate check so the applicant gets instant feedback
	if nidNumber != "" {
		if taken, _ := s.CheckNIDTaken(ctx, userID, nidNumber); taken {
			return nil, newLogisticsUserErr(http.StatusConflict, "nid_in_use",
				"NID number is already registered to another approved partner")
		}
	}

	app := &models.DriverOnboardingApplication{
		UserID:        userID,
		FullName:      user.FullName,
		Phone:         user.Phone,
		CountryCode:   countryCode,
		CityID:        cityID,
		VehicleType:   &vehicleType,
		VehicleNumber: strPtrIfNotEmpty(vehicleNumber),
		LicenseNumber: strPtrIfNotEmpty(strings.TrimSpace(req.LicenseNumber)),
		LicenseExpiry: licenseExpiry,
		NIDNumber:     strPtrIfNotEmpty(nidNumber),
		Status:        models.OnboardingPending,
	}

	if err := s.repo.CreateOnboardingApplication(ctx, app); err != nil {
		return nil, err
	}
	if s.db != nil && s.db.Migrator().HasTable("user_active_roles") {
		_ = s.db.WithContext(ctx).Exec(`
			INSERT INTO user_active_roles (user_id, role, is_active, applied_at)
			VALUES (?, 'driver', false, now())
			ON CONFLICT (user_id, role) DO NOTHING
		`, userID).Error
	}
	return s.repo.GetOnboardingByUserID(ctx, userID)
}

// CheckNIDTaken reports whether the given NID is already associated with an approved
// partner (driver or merchant) on a different user account.
func (s *logisticsService) CheckNIDTaken(ctx context.Context, userID uuid.UUID, nid string) (bool, error) {
	clean := strings.TrimSpace(nid)
	if clean == "" {
		return false, nil
	}
	var n int64
	s.db.WithContext(ctx).Table("driver_onboarding_applications").
		Where("nid_number = ? AND status = 'approved' AND user_id != ?", clean, userID).Count(&n)
	if n > 0 {
		return true, nil
	}
	s.db.WithContext(ctx).Table("drivers").
		Where("nid_number = ? AND is_verified = true AND user_id != ?", clean, userID).Count(&n)
	if n > 0 {
		return true, nil
	}
	s.db.WithContext(ctx).Table("merchant_onboarding_applications").
		Where("nid_number = ? AND status = 'approved' AND user_id != ?", clean, userID).Count(&n)
	return n > 0, nil
}

// cityIsActive reports whether the city exists and is open for service.
func (s *logisticsService) cityIsActive(ctx context.Context, id uuid.UUID) bool {
	var n int64
	if err := s.db.WithContext(ctx).Table("cities").Where("id = ? AND is_active = true", id).Count(&n).Error; err != nil {
		log.Printf("[logistics] cityIsActive %s: %v", id, err)
		return false
	}
	return n > 0
}

func (s *logisticsService) UploadOnboardingDoc(ctx context.Context, userID uuid.UUID, req *UploadOnboardingDocRequest) (*models.DriverOnboardingApplication, error) {
	app, err := s.repo.GetOnboardingByUserID(ctx, userID)
	if err != nil || app == nil {
		return nil, newLogisticsUserErr(http.StatusNotFound, "no_application", "No onboarding application found")
	}
	if app.Status == models.OnboardingApproved {
		return nil, newLogisticsUserErr(http.StatusConflict, "already_approved", "Application already approved")
	}
	if app.Status == models.OnboardingRejected {
		return nil, newLogisticsUserErr(http.StatusBadRequest, "application_rejected", "Rejected application cannot accept documents — please submit a new application")
	}

	docType, err := validateDocType(req.DocType)
	if err != nil {
		return nil, err
	}
	fileURL, err := validateFileURL(req.FileURL, s.storageBase)
	if err != nil {
		return nil, err
	}

	updates := map[string]interface{}{"updated_at": time.Now().UTC()}
	switch docType {
	case "nid_front":
		updates["nid_front_url"] = fileURL
		app.NIDFrontURL = &fileURL
	case "nid_back":
		updates["nid_back_url"] = fileURL
		app.NIDBackURL = &fileURL
	case "license":
		updates["license_url"] = fileURL
		app.LicenseURL = &fileURL
	case "vehicle_photo":
		updates["vehicle_photo_url"] = fileURL
		app.VehiclePhotoURL = &fileURL
	case "selfie":
		updates["selfie_url"] = fileURL
		app.SelfieURL = &fileURL
	default:
		return nil, newLogisticsUserErr(http.StatusBadRequest, "unsupported_doc", "unsupported doc_type")
	}

	// Uploading never submits the application: the applicant presses "Submit for review"
	// (SubmitOnboardingForReview). Replacing a document after submission keeps the status.
	if app.Status == models.OnboardingPending {
		updates["status"] = models.OnboardingDocumentsUploaded
	}

	if err := s.repo.UpdateOnboarding(ctx, app.ID, updates); err != nil {
		return nil, err
	}
	return s.repo.GetOnboardingByUserID(ctx, userID)
}

// SubmitOnboardingForReview moves a complete application to under_review.
// It is idempotent and refuses an application that still misses mandatory documents.
func (s *logisticsService) SubmitOnboardingForReview(ctx context.Context, userID uuid.UUID) (*models.DriverOnboardingApplication, error) {
	app, err := s.repo.GetOnboardingByUserID(ctx, userID)
	if err != nil || app == nil {
		return nil, newLogisticsUserErr(http.StatusNotFound, "no_application", "No onboarding application found")
	}
	switch app.Status {
	case models.OnboardingApproved:
		return nil, newLogisticsUserErr(http.StatusConflict, "already_approved", "Application already approved")
	case models.OnboardingRejected:
		return nil, newLogisticsUserErr(http.StatusBadRequest, "application_rejected", "Rejected application cannot be submitted — please submit a new application")
	case models.OnboardingUnderReview:
		return app, nil
	}
	if missing := computeRiderMissingDocs(app); len(missing) > 0 {
		return nil, newLogisticsUserErrData(http.StatusConflict, "documents_missing",
			"Upload all required documents before submitting",
			map[string]interface{}{"missing": missing})
	}
	if err := s.repo.UpdateOnboarding(ctx, app.ID, map[string]interface{}{
		"status":          models.OnboardingUnderReview,
		"correction_note": nil,
		"updated_at":      time.Now().UTC(),
	}); err != nil {
		log.Printf("[logistics] SubmitOnboardingForReview %s: %v", app.ID, err)
		return nil, newLogisticsUserErr(http.StatusInternalServerError, "submit_failed", "Could not submit your application. Please try again")
	}
	return s.repo.GetOnboardingByUserID(ctx, userID)
}

func riderPtrStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func (s *logisticsService) resolveRiderCityID(ctx context.Context, rawCity string) (*uuid.UUID, error) {
	rawCity = strings.TrimSpace(rawCity)
	if rawCity == "" {
		return nil, nil
	}
	cid, perr := uuid.Parse(rawCity)
	if perr != nil {
		var matched models.City
		if s.db != nil && s.db.WithContext(ctx).Where("LOWER(name) = LOWER(?) AND is_active = true", rawCity).First(&matched).Error == nil {
			cid = matched.ID
			perr = nil
		}
	}
	if perr != nil || !s.cityIsActive(ctx, cid) {
		return nil, newLogisticsUserErr(http.StatusBadRequest, "invalid_city", "Please choose an active city")
	}
	return &cid, nil
}

// UpdateOnboarding allows a rider applicant to edit their onboarding details
// before approval (pending, documents_uploaded, under_review, changes_requested, or rejected).
func (s *logisticsService) UpdateOnboarding(ctx context.Context, userID uuid.UUID, req *SubmitOnboardingRequest) (*models.DriverOnboardingApplication, error) {
	models.EnsureOnboardingAuditSchema(s.db)

	app, err := s.repo.GetOnboardingByUserID(ctx, userID)
	if err != nil || app == nil {
		return nil, newLogisticsUserErr(http.StatusNotFound, "no_application", "No rider onboarding application found")
	}
	if app.Status == models.OnboardingApproved {
		return nil, newLogisticsUserErr(http.StatusConflict, "application_approved", "Approved rider application cannot be edited here — use Rider Profile")
	}

	vehicleType, err := validateVehicleType(req.VehicleType)
	if err != nil {
		return nil, err
	}
	vehicleNumber, err := normalizeVehicleNumber(req.VehicleNumber, vehicleType)
	if err != nil {
		return nil, err
	}
	countryCode := app.CountryCode
	if countryCode == "" {
		countryCode = "BD"
	}

	var nidNumber string
	if strings.TrimSpace(req.NIDNumber) != "" {
		if nidNumber, err = normalizeIDForCountry(req.NIDNumber, countryCode); err != nil {
			return nil, err
		}
		if taken, _ := s.CheckNIDTaken(ctx, userID, nidNumber); taken {
			return nil, newLogisticsUserErr(http.StatusConflict, "nid_in_use",
				"NID number is already registered to another approved partner")
		}
	}
	licenseExpiry, err := parseLicenseExpiry(req.LicenseExpiry, time.Now(), countryCode)
	if err != nil {
		return nil, err
	}
	cityID, err := s.resolveRiderCityID(ctx, req.CityID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	changes := map[string]models.FieldChange{}
	track := func(field, oldVal, newVal string) {
		if strings.TrimSpace(oldVal) != strings.TrimSpace(newVal) {
			changes[field] = models.FieldChange{Old: oldVal, New: newVal}
		}
	}
	track("vehicle_type", riderPtrStr(app.VehicleType), vehicleType)
	track("vehicle_number", riderPtrStr(app.VehicleNumber), vehicleNumber)
	track("license_number", riderPtrStr(app.LicenseNumber), strings.TrimSpace(req.LicenseNumber))
	track("nid_number", riderPtrStr(app.NIDNumber), nidNumber)
	oldCity := ""
	if app.CityID != nil {
		oldCity = app.CityID.String()
	}
	newCity := ""
	if cityID != nil {
		newCity = cityID.String()
	}
	track("city_id", oldCity, newCity)

	updates := map[string]interface{}{
		"vehicle_type":   vehicleType,
		"last_edited_by": userID,
		"last_edited_at": now,
		"updated_at":     now,
	}
	if strings.TrimSpace(req.CityID) != "" {
		updates["city_id"] = cityID
	}
	if strings.TrimSpace(req.VehicleNumber) != "" {
		updates["vehicle_number"] = strPtrIfNotEmpty(vehicleNumber)
	}
	if strings.TrimSpace(req.LicenseNumber) != "" {
		updates["license_number"] = strPtrIfNotEmpty(strings.TrimSpace(req.LicenseNumber))
	}
	if strings.TrimSpace(req.LicenseExpiry) != "" {
		updates["license_expiry"] = licenseExpiry
	}
	if strings.TrimSpace(req.NIDNumber) != "" {
		updates["nid_number"] = strPtrIfNotEmpty(nidNumber)
	}

	action := "edit"
	if app.Status == models.OnboardingRejected || app.Status == models.OnboardingChangesRequested {
		action = "resubmit"
		updates["correction_note"] = nil
		updates["rejection_reason"] = nil
		// Re-check docs using an updated temporary copy
		tmp := *app
		tmp.VehicleType = &vehicleType
		if len(computeRiderMissingDocs(&tmp)) == 0 {
			updates["status"] = models.OnboardingUnderReview
		} else {
			updates["status"] = models.OnboardingDocumentsUploaded
		}
	}

	if err := s.repo.UpdateOnboarding(ctx, app.ID, updates); err != nil {
		return nil, err
	}
	models.RecordOnboardingAudit(ctx, s.db, "rider_app", app.ID, userID, "applicant", action, changes, "")
	return s.repo.GetOnboardingByUserID(ctx, userID)
}

func (s *logisticsService) GetOnboardingAuditLogs(ctx context.Context, userID uuid.UUID) ([]models.OnboardingAuditLog, error) {
	app, err := s.repo.GetOnboardingByUserID(ctx, userID)
	if err != nil || app == nil {
		return []models.OnboardingAuditLog{}, nil
	}
	return models.ListOnboardingAuditLogs(ctx, s.db, "rider_app", app.ID)
}

func (s *logisticsService) GetOnboardingAuditLogsByAppID(ctx context.Context, appID uuid.UUID) ([]models.OnboardingAuditLog, error) {
	return models.ListOnboardingAuditLogs(ctx, s.db, "rider_app", appID)
}

// AdminUpdateOnboardingApplication lets an admin edit any rider application field
func (s *logisticsService) GetOnboardingApplicationByID(ctx context.Context, appID uuid.UUID) (*models.DriverOnboardingApplication, error) {
	return s.repo.GetOnboardingByID(ctx, appID)
}

// AdminUpdateOnboardingApplication updates fields on a rider onboarding application (true partial PATCH),
// records an audit entry, and syncs changes to the live drivers & users tables if already approved.
func (s *logisticsService) AdminUpdateOnboardingApplication(ctx context.Context, appID, adminID uuid.UUID, req *AdminUpdateRiderAppRequest) (*models.DriverOnboardingApplication, error) {
	models.EnsureOnboardingAuditSchema(s.db)

	app, err := s.repo.GetOnboardingByID(ctx, appID)
	if err != nil || app == nil {
		return nil, newLogisticsUserErr(http.StatusNotFound, "application_not_found", "Rider application not found")
	}

	countryCode := app.CountryCode
	if countryCode == "" {
		countryCode = "BD"
	}

	now := time.Now().UTC()
	updates := map[string]interface{}{
		"last_edited_by": adminID,
		"last_edited_at": now,
		"updated_at":     now,
	}
	driverUpdates := map[string]interface{}{}
	userUpdates := map[string]interface{}{}
	changes := map[string]models.FieldChange{}

	track := func(field, oldVal, newVal string) {
		if strings.TrimSpace(oldVal) != strings.TrimSpace(newVal) {
			changes[field] = models.FieldChange{Old: oldVal, New: newVal}
		}
	}

	if req.FullName != nil {
		if fn := strings.TrimSpace(*req.FullName); fn != "" && fn != app.FullName {
			track("full_name", app.FullName, fn)
			updates["full_name"] = fn
			userUpdates["full_name"] = fn
		}
	}
	if req.CountryID != nil && strings.TrimSpace(*req.CountryID) != "" {
		cid, perr := uuid.Parse(strings.TrimSpace(*req.CountryID))
		if perr != nil {
			return nil, newLogisticsUserErr(http.StatusBadRequest, "invalid_country", "Invalid country_id UUID")
		}
		var cc string
		if err := s.db.WithContext(ctx).Table("countries").Select("code").Where("id = ? AND deleted_at IS NULL", cid).Scan(&cc).Error; err == nil && strings.TrimSpace(cc) != "" {
			cc = strings.ToUpper(strings.TrimSpace(cc))
			countryCode = cc
			updates["country_id"] = cid
			updates["country_code"] = cc
			driverUpdates["country_id"] = cid
			driverUpdates["country_code"] = cc
			userUpdates["country_code"] = cc
		}
	} else if req.CountryCode != nil && strings.TrimSpace(*req.CountryCode) != "" {
		cc := strings.ToUpper(strings.TrimSpace(*req.CountryCode))
		countryCode = cc
		updates["country_code"] = cc
		driverUpdates["country_code"] = cc
		userUpdates["country_code"] = cc
		var cid uuid.UUID
		if err := s.db.WithContext(ctx).Table("countries").Select("id").Where("UPPER(code) = ? AND deleted_at IS NULL", cc).Scan(&cid).Error; err == nil && cid != uuid.Nil {
			updates["country_id"] = cid
			driverUpdates["country_id"] = cid
		}
	}
	if req.Phone != nil {
		if ph := strings.TrimSpace(*req.Phone); ph != "" && ph != app.Phone {
			norm, perr := NormalizePhoneForCountry(ph, countryCode)
			if perr != nil {
				return nil, perr
			}
			var dup int64
			if err := s.db.WithContext(ctx).Table("users").
				Where("phone = ? AND id <> ? AND deleted_at IS NULL", norm, app.UserID).
				Count(&dup).Error; err != nil {
				return nil, err
			}
			if dup > 0 {
				return nil, newLogisticsUserErr(http.StatusConflict, "phone_in_use", "Phone number is already in use by another account")
			}
			track("phone", app.Phone, norm)
			updates["phone"] = norm
			userUpdates["phone"] = norm
		}
	}
	if req.Email != nil {
		em := strings.ToLower(strings.TrimSpace(*req.Email))
		if em != "" && em != riderPtrStr(app.Email) {
			var dup int64
			if err := s.db.WithContext(ctx).Table("users").
				Where("LOWER(email) = ? AND id <> ? AND deleted_at IS NULL", em, app.UserID).
				Count(&dup).Error; err != nil {
				return nil, err
			}
			if dup > 0 {
				return nil, newLogisticsUserErr(http.StatusConflict, "email_in_use", "Email address is already in use by another account")
			}
			track("email", riderPtrStr(app.Email), em)
			updates["email"] = em
			userUpdates["email"] = em
		}
	}

	vt := riderPtrStr(app.VehicleType)
	if req.VehicleType != nil && strings.TrimSpace(*req.VehicleType) != "" {
		validatedVT, verr := validateVehicleType(*req.VehicleType)
		if verr != nil {
			return nil, verr
		}
		if validatedVT != vt {
			track("vehicle_type", vt, validatedVT)
			updates["vehicle_type"] = validatedVT
			driverUpdates["vehicle_type"] = validatedVT
			vt = validatedVT
		}
	}
	if req.VehicleNumber != nil {
		trimmedVN := strings.TrimSpace(*req.VehicleNumber)
		if trimmedVN != riderPtrStr(app.VehicleNumber) {
			vn, verr := normalizeVehicleNumber(trimmedVN, vt)
			if verr != nil {
				return nil, verr
			}
			if vn != "" {
				var dup int64
				_ = s.db.WithContext(ctx).Table("drivers").
					Where("LOWER(TRIM(vehicle_number)) = LOWER(?) AND user_id <> ? AND deleted_at IS NULL", vn, app.UserID).
					Count(&dup).Error
				if dup > 0 {
					return nil, newLogisticsUserErr(http.StatusConflict, "vehicle_in_use", "Vehicle number is already registered to another rider")
				}
			}
			track("vehicle_number", riderPtrStr(app.VehicleNumber), vn)
			updates["vehicle_number"] = strPtrIfNotEmpty(vn)
			driverUpdates["vehicle_number"] = strPtrIfNotEmpty(vn)
		}
	}
	if req.VehicleBrand != nil {
		v := strings.TrimSpace(*req.VehicleBrand)
		updates["vehicle_brand"] = strPtrIfNotEmpty(v)
		driverUpdates["vehicle_brand"] = strPtrIfNotEmpty(v)
	}
	if req.VehicleModel != nil {
		v := strings.TrimSpace(*req.VehicleModel)
		updates["vehicle_model"] = strPtrIfNotEmpty(v)
		driverUpdates["vehicle_model"] = strPtrIfNotEmpty(v)
	}
	if req.VehicleColor != nil {
		v := strings.TrimSpace(*req.VehicleColor)
		updates["vehicle_color"] = strPtrIfNotEmpty(v)
		driverUpdates["vehicle_color"] = strPtrIfNotEmpty(v)
	}
	if req.LicenseNumber != nil {
		ln := strings.TrimSpace(*req.LicenseNumber)
		if ln != riderPtrStr(app.LicenseNumber) {
			if ln != "" {
				var dup int64
				_ = s.db.WithContext(ctx).Table("drivers").
					Where("LOWER(TRIM(license_number)) = LOWER(?) AND user_id <> ? AND deleted_at IS NULL", ln, app.UserID).
					Count(&dup).Error
				if dup > 0 {
					return nil, newLogisticsUserErr(http.StatusConflict, "license_in_use", "Driving license number is already registered to another rider")
				}
			}
			track("license_number", riderPtrStr(app.LicenseNumber), ln)
			updates["license_number"] = strPtrIfNotEmpty(ln)
			driverUpdates["license_number"] = strPtrIfNotEmpty(ln)
		}
	}
	if req.LicenseExpiry != nil {
		le := strings.TrimSpace(*req.LicenseExpiry)
		oldExp := ""
		if app.LicenseExpiry != nil {
			oldExp = app.LicenseExpiry.Format("2006-01-02")
		}
		if le == "" {
			if oldExp != "" {
				track("license_expiry", oldExp, "")
				updates["license_expiry"] = nil
				driverUpdates["license_expiry"] = nil
			}
		} else if le != oldExp {
			exp, perr := parseLicenseExpiry(le, time.Now(), countryCode)
			if perr != nil {
				return nil, perr
			}
			track("license_expiry", oldExp, le)
			updates["license_expiry"] = exp
			driverUpdates["license_expiry"] = exp
		}
	}
	if req.NIDNumber != nil {
		rawNID := strings.TrimSpace(*req.NIDNumber)
		if rawNID != "" && rawNID != riderPtrStr(app.NIDNumber) {
			nid, nerr := normalizeIDForCountry(rawNID, countryCode)
			if nerr != nil {
				return nil, nerr
			}
			if taken, _ := s.CheckNIDTaken(ctx, app.UserID, nid); taken {
				return nil, newLogisticsUserErr(http.StatusConflict, "nid_in_use", "NID number is already registered to another approved partner")
			}
			track("nid_number", riderPtrStr(app.NIDNumber), nid)
			updates["nid_number"] = nid
			driverUpdates["nid_number"] = nid
		}
	}
	if req.CityID != nil && strings.TrimSpace(*req.CityID) != "" {
		cid, cerr := s.resolveRiderCityID(ctx, *req.CityID)
		if cerr != nil {
			return nil, cerr
		}
		oldCity := ""
		if app.CityID != nil {
			oldCity = app.CityID.String()
		}
		if cid != nil && cid.String() != oldCity {
			track("city_id", oldCity, cid.String())
			updates["city_id"] = cid
			driverUpdates["city_id"] = cid
		}
	}
	if req.Address != nil {
		addr := strings.TrimSpace(*req.Address)
		if addr != riderPtrStr(app.Address) {
			track("address", riderPtrStr(app.Address), addr)
			updates["address"] = strPtrIfNotEmpty(addr)
			driverUpdates["address"] = addr
			if addr != "" {
				driverUpdates["base_zone_name"] = addr
			}
		}
	}
	if req.Landmark != nil {
		lm := strings.TrimSpace(*req.Landmark)
		if lm != riderPtrStr(app.Landmark) {
			track("landmark", riderPtrStr(app.Landmark), lm)
			updates["landmark"] = strPtrIfNotEmpty(lm)
			driverUpdates["landmark"] = strPtrIfNotEmpty(lm)
		}
	}
	if req.Postcode != nil {
		pc := strings.TrimSpace(strings.ToUpper(*req.Postcode))
		if pc != riderPtrStr(app.Postcode) {
			track("postcode", riderPtrStr(app.Postcode), pc)
			updates["postcode"] = strPtrIfNotEmpty(pc)
			driverUpdates["postcode"] = pc
		}
	}
	var autoZoneID *uuid.UUID
	if req.BaseLat != nil && req.BaseLng != nil {
		updates["base_lat"] = *req.BaseLat
		updates["base_lng"] = *req.BaseLng
		driverUpdates["base_lat"] = *req.BaseLat
		driverUpdates["base_lng"] = *req.BaseLng
		driverUpdates["base_zone_set_at"] = now
		driverUpdates["current_location"] = gorm.Expr("ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography", *req.BaseLng, *req.BaseLat)
		driverUpdates["last_location_update"] = now
		var zid uuid.UUID
		if err := s.db.WithContext(ctx).Raw(`
			SELECT id FROM zones
			WHERE is_active = true AND boundary IS NOT NULL
			  AND ST_Contains(boundary::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326))
			ORDER BY created_at ASC LIMIT 1
		`, *req.BaseLng, *req.BaseLat).Scan(&zid).Error; err == nil && zid != uuid.Nil {
			autoZoneID = &zid
			driverUpdates["zone_id"] = zid
			if req.HomeZoneID == nil && app.HomeZoneID == nil {
				updates["home_zone_id"] = zid
				driverUpdates["home_zone_id"] = zid
			}
		}
	}
	if req.BaseRadiusM != nil && *req.BaseRadiusM > 0 {
		updates["base_radius_m"] = *req.BaseRadiusM
		driverUpdates["base_radius_m"] = *req.BaseRadiusM
	}
	if req.CityName != nil {
		cn := strings.TrimSpace(*req.CityName)
		updates["city_name"] = strPtrIfNotEmpty(cn)
		driverUpdates["city_name"] = strPtrIfNotEmpty(cn)
	}
	if req.HomeZoneID != nil {
		hz := strings.TrimSpace(*req.HomeZoneID)
		if hz == "" {
			updates["home_zone_id"] = nil
			driverUpdates["home_zone_id"] = nil
		} else if hzid, perr := uuid.Parse(hz); perr == nil {
			updates["home_zone_id"] = hzid
			driverUpdates["home_zone_id"] = hzid
			if autoZoneID == nil {
				autoZoneID = &hzid
			}
		} else {
			return nil, newLogisticsUserErr(http.StatusBadRequest, "invalid_home_zone", "Invalid home_zone_id UUID")
		}
	}
	if req.FleetType != nil && strings.TrimSpace(*req.FleetType) != "" {
		ft := strings.ToLower(strings.TrimSpace(*req.FleetType))
		if ft != FleetTypeMerchantOwn && ft != FleetTypeKaziSystem && ft != FleetTypeThirdParty {
			return nil, newLogisticsUserErr(http.StatusBadRequest, "invalid_fleet_type", "fleet_type must be merchant_own, kazi_system, or third_party")
		}
		updates["fleet_type"] = ft
		driverUpdates["fleet_type"] = ft
	}
	if req.MerchantID != nil {
		ms := strings.TrimSpace(*req.MerchantID)
		if ms == "" {
			updates["merchant_id"] = nil
			driverUpdates["merchant_id"] = nil
		} else if mid, perr := uuid.Parse(ms); perr == nil {
			updates["merchant_id"] = mid
			driverUpdates["merchant_id"] = mid
		} else {
			return nil, newLogisticsUserErr(http.StatusBadRequest, "invalid_merchant", "Invalid merchant_id UUID")
		}
	}
	if req.MaxWeightKg != nil {
		if *req.MaxWeightKg <= 0 {
			return nil, newLogisticsUserErr(http.StatusBadRequest, "invalid_weight", "max_weight_kg must be greater than 0")
		}
		updates["max_weight_kg"] = *req.MaxWeightKg
		driverUpdates["max_weight_kg"] = *req.MaxWeightKg
	}
	if req.NIDVerified != nil {
		updates["nid_verified"] = *req.NIDVerified
		driverUpdates["nid_verified"] = *req.NIDVerified
	}
	if req.SOSContactName != nil {
		v := strings.TrimSpace(*req.SOSContactName)
		updates["sos_contact_name"] = strPtrIfNotEmpty(v)
		driverUpdates["sos_contact_name"] = strPtrIfNotEmpty(v)
	}
	if req.SOSContactPhone != nil {
		v := strings.TrimSpace(*req.SOSContactPhone)
		updates["sos_contact_phone"] = strPtrIfNotEmpty(v)
		driverUpdates["sos_contact_phone"] = strPtrIfNotEmpty(v)
	}
	if req.BankAccount != nil {
		if raw, merr := json.Marshal(req.BankAccount); merr == nil {
			updates["bank_account"] = gorm.Expr("?::jsonb", string(raw))
			driverUpdates["bank_account"] = gorm.Expr("?::jsonb", string(raw))
		}
	}
	docsTouched := false
	if req.AvatarURL != nil {
		v := strings.TrimSpace(*req.AvatarURL)
		updates["avatar_url"] = strPtrIfNotEmpty(v)
		userUpdates["avatar_url"] = strPtrIfNotEmpty(v)
		docsTouched = true
	}
	if req.NIDFrontURL != nil {
		updates["nid_front_url"] = strPtrIfNotEmpty(strings.TrimSpace(*req.NIDFrontURL))
		docsTouched = true
	}
	if req.NIDBackURL != nil {
		updates["nid_back_url"] = strPtrIfNotEmpty(strings.TrimSpace(*req.NIDBackURL))
		docsTouched = true
	}
	if req.LicenseURL != nil {
		updates["license_url"] = strPtrIfNotEmpty(strings.TrimSpace(*req.LicenseURL))
		docsTouched = true
	}
	if req.LicenseBackURL != nil {
		updates["license_back_url"] = strPtrIfNotEmpty(strings.TrimSpace(*req.LicenseBackURL))
		docsTouched = true
	}
	if req.VehiclePhotoURL != nil {
		updates["vehicle_photo_url"] = strPtrIfNotEmpty(strings.TrimSpace(*req.VehiclePhotoURL))
		docsTouched = true
	}
	if req.SelfieURL != nil {
		updates["selfie_url"] = strPtrIfNotEmpty(strings.TrimSpace(*req.SelfieURL))
		docsTouched = true
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.DriverOnboardingApplication{}).Where("id = ?", appID).Updates(updates).Error; err != nil {
			return err
		}
		if app.Status == models.OnboardingApproved && app.UserID != uuid.Nil {
			if docsTouched {
				var refreshed models.DriverOnboardingApplication
				if err := tx.Where("id = ?", appID).First(&refreshed).Error; err == nil {
					if rawDocs, merr := json.Marshal(buildDriverDocumentsFromApp(&refreshed)); merr == nil {
						driverUpdates["documents"] = gorm.Expr("?::jsonb", string(rawDocs))
					}
				}
			}
			if len(driverUpdates) > 0 {
				driverUpdates["updated_at"] = now
				if err := tx.Table("drivers").Where("user_id = ?", app.UserID).Updates(driverUpdates).Error; err != nil {
					return err
				}
			}
			if autoZoneID != nil {
				var drvID uuid.UUID
				if err := tx.Raw(`SELECT id FROM drivers WHERE user_id = ? AND deleted_at IS NULL LIMIT 1`, app.UserID).Scan(&drvID).Error; err == nil && drvID != uuid.Nil {
					_ = tx.Exec(`UPDATE driver_zones SET is_primary = false WHERE driver_id = ?`, drvID).Error
					_ = tx.Exec(`
						INSERT INTO driver_zones (driver_id, zone_id, is_primary, assigned_at)
						VALUES (?, ?, true, now())
						ON CONFLICT (driver_id, zone_id) DO UPDATE SET is_primary = true, assigned_at = now()
					`, drvID, *autoZoneID).Error
				}
			}
			if len(userUpdates) > 0 {
				userUpdates["updated_at"] = now
				if err := tx.Table("users").Where("id = ?", app.UserID).Updates(userUpdates).Error; err != nil {
					return err
				}
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	editReason := ""
	if req.EditReason != nil {
		editReason = strings.TrimSpace(*req.EditReason)
	}
	models.RecordOnboardingAudit(ctx, s.db, "rider_app", appID, adminID, "admin", "edit", changes, editReason)
	return s.repo.GetOnboardingByID(ctx, appID)
}

func (s *logisticsService) GetOnboardingStatus(ctx context.Context, userID uuid.UUID) (*models.DriverOnboardingApplication, error) {
	return s.repo.GetOnboardingByUserID(ctx, userID)
}

func (s *logisticsService) ListOnboardingApplications(ctx context.Context, statusFilter string, limit, offset int) ([]models.DriverOnboardingApplication, int64, error) {
	return s.repo.ListOnboardingApplications(ctx, statusFilter, limit, offset)
}

func (s *logisticsService) ListActiveCities(ctx context.Context, countryID *uuid.UUID) ([]models.City, error) {
	return s.repo.ListActiveCities(ctx, countryID)
}

func (s *logisticsService) ReviewOnboarding(ctx context.Context, reviewerID uuid.UUID, req *ReviewOnboardingRequest) error {
	appID, err := uuid.Parse(req.ApplicationID)
	if err != nil {
		return newLogisticsUserErr(http.StatusBadRequest, "invalid_application", "Invalid application ID")
	}

	app, err := s.repo.GetOnboardingByID(ctx, appID)
	if err != nil || app == nil {
		return newLogisticsUserErr(http.StatusNotFound, "application_not_found", "Application not found")
	}

	switch req.Action {
	case "approve":
		if app.Status == models.OnboardingApproved {
			return nil
		}
		if err := s.repo.ApproveOnboarding(ctx, appID, reviewerID, req.Force, req.Reason, req.NIDVerified); err != nil {
			return err
		}
		if s.rdb != nil && app.UserID != uuid.Nil {
			_ = s.rdb.Del(ctx, "auth:profile:"+app.UserID.String()).Err()
		}
		s.notifyRiderApplicant(ctx, app.UserID, appID, "approved", "")
		if s.referral != nil {
			if err := s.referral.QualifyReferral(ctx, app.UserID, "driver"); err != nil {
				log.Printf("[logistics] referral qualification failed for driver %s: %v", app.UserID, err)
			}
		}
		return nil

	case "under_review":
		if app.Status == models.OnboardingApproved {
			return newLogisticsUserErr(http.StatusConflict, "application_approved", "Approved application cannot be moved back to under_review")
		}
		now := time.Now().UTC()
		if err := s.repo.UpdateOnboarding(ctx, appID, map[string]interface{}{
			"status":      models.OnboardingUnderReview,
			"reviewed_by": reviewerID,
			"updated_at":  now,
		}); err != nil {
			return err
		}
		s.notifyRiderApplicant(ctx, app.UserID, appID, "under_review", "")
		return nil

	case "request_changes":
		cleanNote := strings.TrimSpace(req.Reason)
		if cleanNote == "" {
			return newLogisticsUserErr(http.StatusBadRequest, "reason_required", "Correction note is required")
		}
		if app.Status == models.OnboardingApproved {
			return newLogisticsUserErr(http.StatusConflict, "application_approved", "Already approved application cannot be moved back for changes")
		}
		now := time.Now().UTC()
		if err := s.repo.UpdateOnboarding(ctx, appID, map[string]interface{}{
			"status":          models.OnboardingChangesRequested,
			"correction_note": cleanNote,
			"reviewed_by":     reviewerID,
			"updated_at":      now,
		}); err != nil {
			return err
		}
		models.RecordOnboardingAudit(ctx, s.db, "rider_app", appID, reviewerID, "admin", "request_changes", nil, cleanNote)
		s.notifyRiderApplicant(ctx, app.UserID, appID, "changes_requested", cleanNote)
		return nil

	case "reject":
		cleanReason := strings.TrimSpace(req.Reason)
		if cleanReason == "" {
			return newLogisticsUserErr(http.StatusBadRequest, "reason_required", "Rejection reason is required")
		}
		if app.Status == models.OnboardingApproved {
			return newLogisticsUserErr(http.StatusConflict, "application_approved", "Already approved application cannot be rejected")
		}
		now := time.Now().UTC()
		if err := s.repo.UpdateOnboarding(ctx, appID, map[string]interface{}{
			"status":           models.OnboardingRejected,
			"rejection_reason": cleanReason,
			"reviewed_by":      reviewerID,
			"reviewed_at":      now,
			"updated_at":       now,
		}); err != nil {
			return err
		}
		s.notifyRiderApplicant(ctx, app.UserID, appID, "rejected", cleanReason)
		return nil

	default:
		return newLogisticsUserErr(http.StatusBadRequest, "invalid_action", "Invalid action")
	}
}

func (s *logisticsService) notifyRiderApplicant(ctx context.Context, userID, appID uuid.UUID, status, rejectionReason string) {
	if userID == uuid.Nil {
		return
	}

	var title, body string
	switch status {
	case "approved":
		title = "Application Approved"
		body = "Your rider application is approved — open the portal"
	case "rejected":
		title = "Application Update"
		body = fmt.Sprintf("Your application was rejected: %s. You may re-apply", rejectionReason)
	case "under_review":
		title = "Documents Under Review"
		body = "We are reviewing your documents"
	case "changes_requested":
		title = "Action Needed: Update Application"
		body = fmt.Sprintf("Admin requested corrections: %s", rejectionReason)
	default:
		return
	}

	dataBytes, _ := json.Marshal(map[string]interface{}{
		"application_id": appID.String(),
		"status":         status,
	})

	channel := "in_app"
	req := &notification.CreateNotificationRequest{
		UserID:  userID,
		Type:    "rider_application_update",
		Title:   title,
		Body:    body,
		Data:    models.JSON(dataBytes),
		Channel: &channel,
	}

	if s.notifSvc != nil {
		if _, err := s.notifSvc.SendNotification(ctx, req); err != nil {
			log.Printf("[logistics] failed to send review notification: %v", err)
		}
		return
	}

	if s.db != nil {
		fallbackSvc := notification.NewNotificationService(notification.NewNotificationRepository(s.db), s.rdb)
		if _, err := fallbackSvc.SendNotification(ctx, req); err != nil {
			log.Printf("[logistics] fallback failed to send review notification: %v", err)
		}
	}
}
