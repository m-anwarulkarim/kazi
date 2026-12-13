package logistics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"net/http"
)

// ── Onboarding ──────────────────────────────────────────────────────

func (r *logisticsRepository) CreateOnboardingApplication(ctx context.Context, app *models.DriverOnboardingApplication) error {
	return r.db.WithContext(ctx).Create(app).Error
}

func (r *logisticsRepository) GetOnboardingByUserID(ctx context.Context, userID uuid.UUID) (*models.DriverOnboardingApplication, error) {
	var app models.DriverOnboardingApplication
	err := r.db.WithContext(ctx).Preload("City").Where("user_id = ?", userID).Order("created_at DESC").First(&app).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &app, err
}

func (r *logisticsRepository) GetOnboardingByID(ctx context.Context, id uuid.UUID) (*models.DriverOnboardingApplication, error) {
	var app models.DriverOnboardingApplication
	err := r.db.WithContext(ctx).Preload("User").Preload("City").First(&app, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &app, err
}

func (r *logisticsRepository) UpdateOnboarding(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&models.DriverOnboardingApplication{}).Where("id = ?", id).Updates(updates).Error
}

func (r *logisticsRepository) ListPendingOnboardings(ctx context.Context, limit, offset int) ([]models.DriverOnboardingApplication, int64, error) {
	return r.ListOnboardingApplications(ctx, "pending_all", limit, offset)
}

func (r *logisticsRepository) ListOnboardingApplications(ctx context.Context, statusFilter string, limit, offset int) ([]models.DriverOnboardingApplication, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	q := r.db.WithContext(ctx).Model(&models.DriverOnboardingApplication{})
	// Archived applications are hidden everywhere except the pseudo status "archived".
	if statusFilter == "archived" {
		q = q.Where("archived_at IS NOT NULL")
	} else {
		q = q.Where("archived_at IS NULL")
	}
	switch statusFilter {
	case "", "all", "archived":
		// no status filter
	case "pending_all":
		q = q.Where("status IN ('pending','documents_uploaded','under_review')")
	default:
		q = q.Where("status = ?", statusFilter)
	}

	var total int64
	q.Count(&total)

	var apps []models.DriverOnboardingApplication
	err := q.Preload("User").Preload("City").
		Order("created_at DESC").Offset(offset).Limit(limit).Find(&apps).Error
	return apps, total, err
}

func (r *logisticsRepository) ListActiveCities(ctx context.Context, countryID *uuid.UUID) ([]models.City, error) {
	var cities []models.City
	q := r.db.WithContext(ctx).Where("is_active = true")
	if countryID != nil {
		q = q.Where("country_id = ?", *countryID)
	}
	err := q.Order("name ASC").Find(&cities).Error
	return cities, err
}

func (r *logisticsRepository) ApproveOnboarding(ctx context.Context, appID, reviewerID uuid.UUID, force bool, reason string, nidVerified bool) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var app models.DriverOnboardingApplication
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&app, "id = ?", appID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return newLogisticsUserErr(http.StatusNotFound, "application_not_found", "Driver onboarding application not found")
			}
			return err
		}

		// Idempotent: double-approval returns nil
		if app.Status == models.OnboardingApproved {
			return nil
		}

		// 1) Mandatory documents: nid_front, nid_back, license, vehicle_photo, selfie
		var missing []string
		if app.NIDFrontURL == nil || strings.TrimSpace(*app.NIDFrontURL) == "" {
			missing = append(missing, "nid_front")
		}
		if app.NIDBackURL == nil || strings.TrimSpace(*app.NIDBackURL) == "" {
			missing = append(missing, "nid_back")
		}
		if app.LicenseURL == nil || strings.TrimSpace(*app.LicenseURL) == "" {
			missing = append(missing, "license")
		}
		if app.VehiclePhotoURL == nil || strings.TrimSpace(*app.VehiclePhotoURL) == "" {
			missing = append(missing, "vehicle_photo")
		}
		if app.SelfieURL == nil || strings.TrimSpace(*app.SelfieURL) == "" {
			missing = append(missing, "selfie")
		}

		isForceAudit := false
		if len(missing) > 0 {
			var reviewer models.User
			if err := tx.First(&reviewer, "id = ?", reviewerID).Error; err != nil {
				return newLogisticsUserErr(http.StatusUnauthorized, "unauthorized", "Reviewer user not found")
			}

			if !force {
				return newLogisticsUserErrData(http.StatusConflict, "documents_missing", "Mandatory documents are missing", map[string]interface{}{
					"missing": missing,
				})
			}

			if reviewer.Role != "super_admin" {
				return newLogisticsUserErr(http.StatusForbidden, "super_admin_required", "Only super admin can force approve missing documents")
			}

			cleanReason := strings.TrimSpace(reason)
			if cleanReason == "" {
				return newLogisticsUserErr(http.StatusBadRequest, "reason_required", "A reason is required to force approve with missing documents")
			}

			isForceAudit = true
		}

		// 6) Duplicate protection:
		// NID duplicate check against approved partners
		if app.NIDNumber != nil && strings.TrimSpace(*app.NIDNumber) != "" {
			cleanNID := strings.TrimSpace(*app.NIDNumber)

			var dupDriverCount int64
			_ = tx.Model(&models.Driver{}).
				Where("nid_number = ? AND is_verified = true AND user_id != ?", cleanNID, app.UserID).
				Count(&dupDriverCount).Error

			var dupDriverAppCount int64
			_ = tx.Model(&models.DriverOnboardingApplication{}).
				Where("nid_number = ? AND status = 'approved' AND user_id != ?", cleanNID, app.UserID).
				Count(&dupDriverAppCount).Error

			var dupMerchantCount int64
			_ = tx.Model(&models.MerchantOnboardingApplication{}).
				Where("nid_number = ? AND status = 'approved' AND user_id != ?", cleanNID, app.UserID).
				Count(&dupMerchantCount).Error

			if dupDriverCount > 0 || dupDriverAppCount > 0 || dupMerchantCount > 0 {
				return newLogisticsUserErr(http.StatusConflict, "nid_in_use", "NID number is already in use by another approved partner")
			}
		}

		// Vehicle duplicate check against verified drivers
		if app.VehicleNumber != nil && strings.TrimSpace(*app.VehicleNumber) != "" {
			cleanVehicle := strings.TrimSpace(*app.VehicleNumber)

			var dupVehicleCount int64
			_ = tx.Model(&models.Driver{}).
				Where("LOWER(TRIM(vehicle_number)) = LOWER(TRIM(?)) AND is_verified = true AND user_id != ?", cleanVehicle, app.UserID).
				Count(&dupVehicleCount).Error

			var dupVehicleAppCount int64
			_ = tx.Model(&models.DriverOnboardingApplication{}).
				Where("LOWER(TRIM(vehicle_number)) = LOWER(TRIM(?)) AND status = 'approved' AND user_id != ?", cleanVehicle, app.UserID).
				Count(&dupVehicleAppCount).Error

			if dupVehicleCount > 0 || dupVehicleAppCount > 0 {
				return newLogisticsUserErr(http.StatusConflict, "vehicle_in_use", "Vehicle number is already in use by another verified driver")
			}
		}

		now := time.Now().UTC()
		if err := tx.Model(&app).Updates(map[string]interface{}{
			"status":           models.OnboardingApproved,
			"reviewed_by":      reviewerID,
			"rejection_reason": nil,
			"reviewed_at":      now,
			"updated_at":       now,
		}).Error; err != nil {
			return err
		}

		// Bundle verified onboarding documents into drivers.documents JSONB
		docMap := buildDriverDocumentsFromApp(&app)
		docBytes, _ := json.Marshal(docMap)

		driverCountryCode := strings.ToUpper(strings.TrimSpace(app.CountryCode))
		var driverCountryIDPtr *uuid.UUID
		if app.CountryID != nil && *app.CountryID != uuid.Nil {
			driverCountryIDPtr = app.CountryID
			var cc string
			if err := tx.Raw(`SELECT code FROM countries WHERE id = ? LIMIT 1`, *app.CountryID).Scan(&cc).Error; err == nil && strings.TrimSpace(cc) != "" {
				driverCountryCode = strings.ToUpper(strings.TrimSpace(cc))
			}
		}
		if driverCountryCode == "" {
			switch {
			case strings.HasPrefix(strings.TrimSpace(app.Phone), "+44"):
				driverCountryCode = "GB"
			case strings.HasPrefix(strings.TrimSpace(app.Phone), "+1"):
				driverCountryCode = "US"
			default:
				driverCountryCode = "BD"
			}
		}
		if driverCountryIDPtr == nil {
			var countryRow struct {
				ID string `gorm:"column:id"`
			}
			if err := tx.Raw(`SELECT id::text AS id FROM countries WHERE UPPER(code) = ? LIMIT 1`, driverCountryCode).Scan(&countryRow).Error; err == nil {
				if parsed, pErr := uuid.Parse(strings.TrimSpace(countryRow.ID)); pErr == nil && parsed != uuid.Nil {
					driverCountryIDPtr = &parsed
				}
			}
		}

		// Auto-resolve zone_id via PostGIS ST_Contains when base_lat/base_lng are present
		var resolvedZoneID *uuid.UUID
		if app.BaseLat != nil && app.BaseLng != nil && (*app.BaseLat != 0 || *app.BaseLng != 0) {
			var zid uuid.UUID
			if err := tx.Raw(`
				SELECT id FROM zones
				WHERE is_active = true AND boundary IS NOT NULL
				  AND ST_Contains(boundary::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326))
				ORDER BY created_at ASC
				LIMIT 1
			`, *app.BaseLng, *app.BaseLat).Scan(&zid).Error; err == nil && zid != uuid.Nil {
				resolvedZoneID = &zid
			}
		}
		homeZoneID := app.HomeZoneID
		if homeZoneID == nil && resolvedZoneID != nil {
			homeZoneID = resolvedZoneID
		}
		if resolvedZoneID == nil && homeZoneID != nil {
			resolvedZoneID = homeZoneID
		}

		fleetType := strings.TrimSpace(app.FleetType)
		if fleetType == "" {
			fleetType = FleetTypeKaziSystem
		}
		maxWeightKg := app.MaxWeightKg
		if maxWeightKg <= 0 {
			maxWeightKg = 10.0
		}
		baseRadiusM := 5000
		if app.BaseRadiusM != nil && *app.BaseRadiusM > 0 {
			baseRadiusM = *app.BaseRadiusM
		}
		effectiveNIDVerified := nidVerified || app.NIDVerified

		// 2) Create or update live drivers row with FULL field parity
		var existing models.Driver
		var driverID uuid.UUID
		findErr := tx.Where("user_id = ?", app.UserID).First(&existing).Error
		if errors.Is(findErr, gorm.ErrRecordNotFound) {
			driver := models.Driver{
				UserID:          app.UserID,
				VehicleType:     app.VehicleType,
				VehicleNumber:   app.VehicleNumber,
				VehicleBrand:    app.VehicleBrand,
				VehicleModel:    app.VehicleModel,
				VehicleColor:    app.VehicleColor,
				LicenseNumber:   app.LicenseNumber,
				LicenseExpiry:   app.LicenseExpiry,
				NIDNumber:       app.NIDNumber,
				NIDVerified:     effectiveNIDVerified,
				Documents:       models.JSON(docBytes),
				BankAccount:     app.BankAccount,
				CityID:          app.CityID,
				CityName:        app.CityName,
				ZoneID:          resolvedZoneID,
				HomeZoneID:      homeZoneID,
				FleetType:       fleetType,
				MerchantID:      app.MerchantID,
				MaxWeightKg:     maxWeightKg,
				Address:         app.Address,
				Landmark:        app.Landmark,
				Postcode:        app.Postcode,
				BaseZoneName:    app.Address,
				BaseLat:         app.BaseLat,
				BaseLng:         app.BaseLng,
				BaseRadiusM:     &baseRadiusM,
				SOSContactName:  app.SOSContactName,
				SOSContactPhone: app.SOSContactPhone,
				CountryID:       driverCountryIDPtr,
				CountryCode:     driverCountryCode,
				Status:          models.DriverStatusOffline,
				IsVerified:      true,
			}
			if app.BaseLat != nil && app.BaseLng != nil {
				driver.BaseZoneSetAt = &now
				driver.LastLocationUpdate = &now
			}
			if err := tx.Create(&driver).Error; err != nil {
				return err
			}
			driverID = driver.ID
		} else if findErr == nil {
			driverID = existing.ID
			upd := map[string]interface{}{
				"vehicle_type":      app.VehicleType,
				"vehicle_number":    app.VehicleNumber,
				"vehicle_brand":     app.VehicleBrand,
				"vehicle_model":     app.VehicleModel,
				"vehicle_color":     app.VehicleColor,
				"license_number":    app.LicenseNumber,
				"license_expiry":    app.LicenseExpiry,
				"nid_number":        app.NIDNumber,
				"nid_verified":      effectiveNIDVerified,
				"documents":         models.JSON(docBytes),
				"city_id":           app.CityID,
				"city_name":         app.CityName,
				"zone_id":           resolvedZoneID,
				"home_zone_id":      homeZoneID,
				"fleet_type":        fleetType,
				"merchant_id":       app.MerchantID,
				"max_weight_kg":     maxWeightKg,
				"address":           app.Address,
				"landmark":          app.Landmark,
				"postcode":          app.Postcode,
				"base_lat":          app.BaseLat,
				"base_lng":          app.BaseLng,
				"base_radius_m":     baseRadiusM,
				"sos_contact_name":  app.SOSContactName,
				"sos_contact_phone": app.SOSContactPhone,
				"country_code":      driverCountryCode,
				"is_verified":       true,
				"deleted_at":        nil,
				"updated_at":        now,
			}
			if len(app.BankAccount) > 0 {
				upd["bank_account"] = app.BankAccount
			}
			if app.Address != nil && strings.TrimSpace(*app.Address) != "" {
				upd["base_zone_name"] = strings.TrimSpace(*app.Address)
			}
			if driverCountryIDPtr != nil {
				upd["country_id"] = *driverCountryIDPtr
			}
			if err := tx.Model(&existing).Updates(upd).Error; err != nil {
				return err
			}
		} else {
			return findErr
		}

		// Set PostGIS current_location if base coords exist
		if app.BaseLat != nil && app.BaseLng != nil {
			_ = tx.Exec(`
				UPDATE drivers
				SET current_location = ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography,
				    base_zone_set_at = COALESCE(base_zone_set_at, now()),
				    last_location_update = now()
				WHERE id = ?
			`, *app.BaseLng, *app.BaseLat, driverID).Error
		}

		// Sync driver_zones primary membership
		if resolvedZoneID != nil {
			_ = tx.Exec(`UPDATE driver_zones SET is_primary = false WHERE driver_id = ?`, driverID).Error
			_ = tx.Exec(`
				INSERT INTO driver_zones (driver_id, zone_id, is_primary, assigned_at)
				VALUES (?, ?, true, now())
				ON CONFLICT (driver_id, zone_id) DO UPDATE SET is_primary = true, assigned_at = now()
			`, driverID, *resolvedZoneID).Error
		}

		// Link driver_id back onto driver_onboarding_applications
		if err := tx.Model(&models.DriverOnboardingApplication{}).Where("id = ?", app.ID).Updates(map[string]interface{}{
			"driver_id":    driverID,
			"nid_verified": effectiveNIDVerified,
			"updated_at":   now,
		}).Error; err != nil {
			return err
		}

		// Sync avatar_url / email to users if present on application
		userSync := map[string]interface{}{}
		if app.AvatarURL != nil && strings.TrimSpace(*app.AvatarURL) != "" {
			userSync["avatar_url"] = strings.TrimSpace(*app.AvatarURL)
		} else if app.SelfieURL != nil && strings.TrimSpace(*app.SelfieURL) != "" {
			userSync["avatar_url"] = strings.TrimSpace(*app.SelfieURL)
		}
		if app.Email != nil && strings.TrimSpace(*app.Email) != "" {
			userSync["email"] = strings.ToLower(strings.TrimSpace(*app.Email))
		}
		if len(userSync) > 0 {
			userSync["updated_at"] = now
			_ = tx.Table("users").Where("id = ?", app.UserID).Updates(userSync).Error
		}

		// 4) Multi-role activation: preserve existing role & customer in user_active_roles,
		// activate 'driver', and upgrade users.role -> 'driver' only when currently 'customer'.
		var currentRole string
		if err := tx.Raw(`SELECT role FROM users WHERE id = ?`, app.UserID).Scan(&currentRole).Error; err != nil {
			return err
		}
		if tx.Migrator().HasTable("user_active_roles") {
			if currentRole != "" {
				if err := tx.Exec(`
					INSERT INTO user_active_roles (user_id, role, is_active, approved_at)
					VALUES (?, ?, true, now())
					ON CONFLICT (user_id, role) DO NOTHING
				`, app.UserID, currentRole).Error; err != nil {
					return err
				}
			}
			if err := tx.Exec(`
				INSERT INTO user_active_roles (user_id, role, is_active, approved_at)
				VALUES (?, 'customer', true, now())
				ON CONFLICT (user_id, role) DO UPDATE
				SET is_active = true, approved_at = COALESCE(user_active_roles.approved_at, now())
			`, app.UserID).Error; err != nil {
				return err
			}
			var approvedBy *uuid.UUID
			if reviewerID != uuid.Nil {
				approvedBy = &reviewerID
			}
			if err := tx.Exec(`
				INSERT INTO user_active_roles (user_id, role, is_active, approved_at, approved_by)
				VALUES (?, 'driver', true, now(), ?)
				ON CONFLICT (user_id, role) DO UPDATE
				SET is_active = true, approved_at = now(), approved_by = EXCLUDED.approved_by
			`, app.UserID, approvedBy).Error; err != nil {
				return err
			}
		}
		if err := tx.Exec(`
			UPDATE users
			SET role = 'driver', updated_at = now()
			WHERE id = ? AND role = 'customer'`, app.UserID).Error; err != nil {
			return err
		}

		// Audit trail logging for force approval (SAVEPOINT prevents non-critical audit failure from aborting tx)
		if isForceAudit {
			_ = tx.Exec("SAVEPOINT sp_force_approve_rider_audit").Error
			var reviewer models.User
			_ = tx.Limit(1).Find(&reviewer, "id = ?", reviewerID).Error
			if aErr := tx.Exec(`
				INSERT INTO activity_logs (id, user_id, user_name, user_role, action, details, entity_type, entity_id, badge, badge_color, created_at)
				VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, ?, ?, ?, now())
			`, reviewerID, reviewer.FullName, reviewer.Role, "FORCE_APPROVE_ONBOARDING",
				fmt.Sprintf("Force approved rider application with missing docs: %s. Reason: %s", strings.Join(missing, ", "), strings.TrimSpace(reason)),
				"driver_onboarding", app.ID.String(), "FORCE_APPROVED", "bg-amber-100 text-amber-800 border-amber-300").Error; aErr != nil {
				_ = tx.Exec("ROLLBACK TO SAVEPOINT sp_force_approve_rider_audit").Error
			}
		}

		return nil
	})
}

func buildDriverDocumentsFromApp(app *models.DriverOnboardingApplication) map[string]string {
	docMap := map[string]string{}
	if app == nil {
		return docMap
	}
	if app.NIDFrontURL != nil && strings.TrimSpace(*app.NIDFrontURL) != "" {
		docMap["nid_front"] = strings.TrimSpace(*app.NIDFrontURL)
		docMap["nid_front_url"] = strings.TrimSpace(*app.NIDFrontURL)
	}
	if app.NIDBackURL != nil && strings.TrimSpace(*app.NIDBackURL) != "" {
		docMap["nid_back"] = strings.TrimSpace(*app.NIDBackURL)
		docMap["nid_back_url"] = strings.TrimSpace(*app.NIDBackURL)
	}
	if app.LicenseURL != nil && strings.TrimSpace(*app.LicenseURL) != "" {
		docMap["license"] = strings.TrimSpace(*app.LicenseURL)
		docMap["license_url"] = strings.TrimSpace(*app.LicenseURL)
	}
	if app.LicenseBackURL != nil && strings.TrimSpace(*app.LicenseBackURL) != "" {
		docMap["license_back"] = strings.TrimSpace(*app.LicenseBackURL)
		docMap["license_back_url"] = strings.TrimSpace(*app.LicenseBackURL)
	}
	if app.VehiclePhotoURL != nil && strings.TrimSpace(*app.VehiclePhotoURL) != "" {
		docMap["vehicle_photo"] = strings.TrimSpace(*app.VehiclePhotoURL)
		docMap["vehicle_photo_url"] = strings.TrimSpace(*app.VehiclePhotoURL)
	}
	if app.SelfieURL != nil && strings.TrimSpace(*app.SelfieURL) != "" {
		docMap["selfie"] = strings.TrimSpace(*app.SelfieURL)
		docMap["selfie_url"] = strings.TrimSpace(*app.SelfieURL)
	}
	if app.AvatarURL != nil && strings.TrimSpace(*app.AvatarURL) != "" {
		docMap["avatar_url"] = strings.TrimSpace(*app.AvatarURL)
	}
	return docMap
}

// ── SOS ─────────────────────────────────────────────────────────────

func (r *logisticsRepository) CreateSOSEvent(ctx context.Context, sos *models.DriverSOSEvent) error {
	if sos.Location == nil && (sos.Latitude != 0 || sos.Longitude != 0) {
		sos.Location = models.NewGeoPoint(sos.Latitude, sos.Longitude)
	}
	return r.db.WithContext(ctx).Create(sos).Error
}

func (r *logisticsRepository) GetSOSEventByID(ctx context.Context, sosID uuid.UUID) (*models.DriverSOSEvent, error) {
	var sos models.DriverSOSEvent
	err := r.db.WithContext(ctx).Preload("Driver").Preload("Driver.User").First(&sos, "id = ?", sosID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &sos, err
}

func (r *logisticsRepository) GetActiveSOSByDriver(ctx context.Context, driverID uuid.UUID) (*models.DriverSOSEvent, error) {
	var sos models.DriverSOSEvent
	err := r.db.WithContext(ctx).Where("driver_id = ? AND status IN ('active','acknowledged')", driverID).
		Order("created_at DESC").First(&sos).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &sos, err
}

func (r *logisticsRepository) GetDriverSOSHistory(ctx context.Context, driverID uuid.UUID, limit int) ([]models.DriverSOSEvent, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	var events []models.DriverSOSEvent
	err := r.db.WithContext(ctx).
		Where("driver_id = ?", driverID).
		Order("created_at DESC").
		Limit(limit).
		Find(&events).Error
	return events, err
}

func (r *logisticsRepository) UpdateSOSStatus(ctx context.Context, sosID uuid.UUID, status string, acknowledgedBy *uuid.UUID) error {
	updates := map[string]interface{}{"status": status}
	now := time.Now().UTC()
	if status == models.SOSStatusAcknowledged {
		updates["acknowledged_at"] = now
		updates["acknowledged_by"] = acknowledgedBy
	}
	if status == models.SOSStatusResolved || status == models.SOSStatusFalseAlarm {
		updates["resolved_at"] = now
	}
	return r.db.WithContext(ctx).Model(&models.DriverSOSEvent{}).Where("id = ?", sosID).Updates(updates).Error
}

func (r *logisticsRepository) ListActiveSOSEvents(ctx context.Context, limit int) ([]models.DriverSOSEvent, error) {
	if limit <= 0 {
		limit = 50
	}
	var events []models.DriverSOSEvent
	err := r.db.WithContext(ctx).Preload("Driver").Preload("Driver.User").
		Where("status IN ('active','acknowledged')").
		Order("created_at DESC").Limit(limit).Find(&events).Error
	return events, err
}

// ── Incentives ──────────────────────────────────────────────────────

func (r *logisticsRepository) GetActiveIncentiveRules(ctx context.Context) ([]models.DriverIncentiveRule, error) {
	var rules []models.DriverIncentiveRule
	now := time.Now().UTC()
	err := r.db.WithContext(ctx).
		Where("is_active = true AND (starts_at IS NULL OR starts_at <= ?) AND (ends_at IS NULL OR ends_at >= ?)", now, now).
		Order("bonus_amount DESC").Find(&rules).Error
	return rules, err
}

func (r *logisticsRepository) GetDriverIncentiveProgress(ctx context.Context, driverID uuid.UUID, periodDate time.Time) ([]models.DriverIncentiveProgress, error) {
	var progress []models.DriverIncentiveProgress
	err := r.db.WithContext(ctx).Preload("Rule").
		Where("driver_id = ? AND period_date = ?", driverID, periodDate).
		Find(&progress).Error
	return progress, err
}

func (r *logisticsRepository) UpsertIncentiveProgress(ctx context.Context, driverID, ruleID uuid.UUID, periodDate time.Time, increment int, target int) error {
	isDone := increment >= target
	var completedAt *time.Time
	if isDone {
		now := time.Now().UTC()
		completedAt = &now
	}
	sql := `
		INSERT INTO driver_incentive_progress (id, driver_id, rule_id, period_date, current_value, target_value, is_completed, completed_at, created_at)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, ?, now())
		ON CONFLICT (driver_id, rule_id, period_date)
		DO UPDATE SET current_value = driver_incentive_progress.current_value + CAST(? AS int),
		              is_completed = (driver_incentive_progress.current_value + CAST(? AS int)) >= driver_incentive_progress.target_value,
		              completed_at = CASE WHEN (driver_incentive_progress.current_value + CAST(? AS int)) >= driver_incentive_progress.target_value
		                             THEN COALESCE(driver_incentive_progress.completed_at, now())
		                             ELSE driver_incentive_progress.completed_at END`
	return r.db.WithContext(ctx).Exec(sql, driverID, ruleID, periodDate, increment, target, isDone, completedAt, increment, increment, increment).Error
}

// ── Cashout & Earnings Ledger ───────────────────────────────────────

func (r *logisticsRepository) CreateCashoutRequest(ctx context.Context, req *models.DriverCashoutRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *logisticsRepository) GetCashoutSummary(ctx context.Context, driverID uuid.UUID) (*CashoutSummary, error) {
	var driver models.Driver
	if err := r.db.WithContext(ctx).Select("user_id, total_earnings, bank_account").First(&driver, "id = ?", driverID).Error; err != nil {
		return nil, err
	}

	var pendingStats struct {
		Sum   int64 `gorm:"column:sum"`
		Count int64 `gorm:"column:cnt"`
	}
	r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(amount), 0)::bigint AS sum, COUNT(*)::bigint AS cnt
		FROM driver_cashout_requests
		WHERE driver_id = ? AND status IN ('pending','processing','awaiting_second_approval')`, driverID).Scan(&pendingStats)

	var completedSum int64
	r.db.WithContext(ctx).Model(&models.DriverCashoutRequest{}).
		Where("driver_id = ? AND status = 'completed'", driverID).
		Select("COALESCE(SUM(amount), 0)::bigint").Row().Scan(&completedSum)

	_, bstDayStartUTC := bstTodayBounds(time.Now().UTC())
	var todaySum int64
	r.db.WithContext(ctx).Model(&models.DriverCashoutRequest{}).
		Where("driver_id = ? AND status IN ('pending','processing','awaiting_second_approval','completed') AND created_at >= ?", driverID, bstDayStartUTC).
		Select("COALESCE(SUM(amount), 0)::bigint").Row().Scan(&todaySum)

	var walletBalance int64
	if driver.UserID != uuid.Nil {
		_ = r.db.WithContext(ctx).Raw(`
			SELECT COALESCE(balance, 0)::bigint
			FROM wallets
			WHERE user_id = ?
			LIMIT 1`, driver.UserID).Scan(&walletBalance).Error
	}

	// Cash the rider still holds for the platform (COD / cash rides) is netted against earnings.
	cashHeld := finance.RiderCashHeld(ctx, r.db, driverID)
	bal := finance.ComputeRiderBalances(driver.TotalEarnings, pendingStats.Sum, completedSum, cashHeld)
	avail := bal.Available

	cash := buildCashStatus(cashHeld, effectiveCashLimit(ctx, r.db, driverID))

	drvCurrency := driverCurrency(ctx, r.db, driverID)
	minLimit, maxDailyLimit := cashoutLimitsForCurrency(drvCurrency)

	return &CashoutSummary{
		CashHeld:           cashHeld,
		CashNetted:         bal.CashNetted,
		DepositRequired:    bal.DepositNeeded,
		CashLimit:          cash.CashLimit,
		CashRemaining:      cash.CashRemaining,
		CashUsedPct:        cash.CashUsedPct,
		CashLevel:          cash.CashLevel,
		AvailableBalance:   avail,
		PendingCashouts:    pendingStats.Sum,
		PendingCount:       pendingStats.Count,
		TotalCashedOut:     completedSum,
		TotalEarnings:      driver.TotalEarnings,
		WalletBalance:      walletBalance,
		MinCashout:         minLimit,
		MaxDailyCashout:    maxDailyLimit,
		TodayCashedOut:     todaySum,
		SavedPayoutAccount: parseSavedPayoutAccount(driver.BankAccount),
	}, nil
}

func (r *logisticsRepository) GetDriverCashoutHistory(ctx context.Context, driverID uuid.UUID, statusFilter string, limit int) ([]models.DriverCashoutRequest, error) {
	if limit <= 0 {
		limit = 50
	} else if limit > 100 {
		limit = 100
	}
	reqs := make([]models.DriverCashoutRequest, 0)
	q := r.db.WithContext(ctx).Where("driver_id = ?", driverID)
	sf := strings.ToLower(strings.TrimSpace(statusFilter))
	if sf != "" && sf != "all" {
		q = q.Where("status = ?", sf)
	}
	err := q.Order("created_at DESC").Limit(limit).Find(&reqs).Error
	return reqs, err
}

func (r *logisticsRepository) GetDriverEarningsLedger(ctx context.Context, driverID uuid.UUID, earningType string, limit int) ([]models.DriverEarning, error) {
	if limit <= 0 {
		limit = 50
	} else if limit > 100 {
		limit = 100
	}
	entries := make([]models.DriverEarning, 0)
	q := r.db.WithContext(ctx).Where("driver_id = ?", driverID)
	et := strings.ToLower(strings.TrimSpace(earningType))
	if et != "" && et != "all" {
		q = q.Where("type = ?", et)
	}
	err := q.Order("created_at DESC").Limit(limit).Find(&entries).Error
	return entries, err
}

// ── Batch Orders ────────────────────────────────────────────────────

func (r *logisticsRepository) CreateBatchGroup(ctx context.Context, batch *models.BatchDeliveryGroup) error {
	return r.db.WithContext(ctx).Create(batch).Error
}

func (r *logisticsRepository) GetActiveBatchByDriver(ctx context.Context, driverID uuid.UUID) (*models.BatchDeliveryGroup, error) {
	var batch models.BatchDeliveryGroup
	err := r.db.WithContext(ctx).Preload("Items").Preload("Items.Order").
		Where("driver_id = ? AND status = 'active'", driverID).
		First(&batch).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &batch, err
}

func (r *logisticsRepository) UpdateBatchItemStatus(ctx context.Context, itemID uuid.UUID, status string) error {
	updates := map[string]interface{}{"status": status}
	now := time.Now().UTC()
	if status == models.BatchItemPickedUp {
		updates["picked_up_at"] = now
	} else if status == models.BatchItemDelivered {
		updates["delivered_at"] = now
	}
	return r.db.WithContext(ctx).Model(&models.BatchDeliveryItem{}).Where("id = ?", itemID).Updates(updates).Error
}

func (r *logisticsRepository) CompleteBatch(ctx context.Context, batchID uuid.UUID) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&models.BatchDeliveryGroup{}).Where("id = ?", batchID).
		Updates(map[string]interface{}{"status": models.BatchStatusCompleted, "completed_at": now}).Error
}

// ── Heatmap ─────────────────────────────────────────────────────────

func (r *logisticsRepository) GetLatestHeatmapData(ctx context.Context, cityID *uuid.UUID) ([]HeatmapPoint, error) {
	query := r.db.WithContext(ctx).Model(&models.DemandHeatmapSnapshot{}).
		Select("COALESCE(zone_id::text, '') AS zone_id, latitude AS lat, longitude AS lng, demand_score, active_orders, active_drivers, surge_multiplier").
		Where("recorded_at > ?", time.Now().UTC().Add(-30*time.Minute)).
		Order("demand_score DESC").Limit(100)

	if cityID != nil {
		query = query.Where("city_id = ?", *cityID)
	}

	var points []HeatmapPoint
	err := query.Scan(&points).Error
	return points, err
}

// GetLiveZoneHeatmap computes real-time demand across active delivery zones directly
// from PostgreSQL: active orders, online/busy drivers, and active surge_zones rules.
func (r *logisticsRepository) GetLiveZoneHeatmap(ctx context.Context, cityID *uuid.UUID) ([]HeatmapPoint, error) {
	whereCity := ""
	args := []interface{}{}
	if cityID != nil {
		whereCity = " AND z.city_id = ?"
		args = append(args, *cityID)
	}

	sql := fmt.Sprintf(`
		WITH zone_centroids AS (
			SELECT
				z.id,
				z.city_id,
				z.name,
				ST_Y(ST_Centroid(z.boundary::geometry)) AS lat,
				ST_X(ST_Centroid(z.boundary::geometry)) AS lng,
				ST_Centroid(z.boundary::geometry)::geography AS centroid_geog
			FROM zones z
			WHERE z.is_active = true
			  AND z.boundary IS NOT NULL
			  %s
		),
		zone_stats AS (
			SELECT
				zc.id AS zone_id,
				zc.name AS zone_name,
				zc.lat,
				zc.lng,
				(
					SELECT COUNT(*)::int
					FROM orders o
					LEFT JOIN merchants m ON m.id = o.merchant_id
					WHERE o.status IN ('pending', 'confirmed', 'preparing', 'ready', 'picked_up', 'on_the_way')
					  AND (
						  m.zone_id = zc.id
						  OR (
							  COALESCE(o.delivery_location, m.location) IS NOT NULL
							  AND ST_DWithin(COALESCE(o.delivery_location, m.location), zc.centroid_geog, 3500)
						  )
					  )
				) AS active_orders,
				(
					SELECT COUNT(*)::int
					FROM drivers d
					WHERE d.status IN ('online', 'busy')
					  AND d.deleted_at IS NULL
					  AND (
						  d.zone_id = zc.id
						  OR (
							  d.current_location IS NOT NULL
							  AND ST_DWithin(d.current_location, zc.centroid_geog, 3500)
						  )
					  )
				) AS active_drivers,
				COALESCE(
					(
						SELECT MAX(COALESCE(sz.surge_multiplier, sz.multiplier)::float8)
						FROM surge_zones sz
						WHERE sz.is_active = true
						  AND (sz.zone_id = zc.id OR sz.zone_id IS NULL)
						  AND (sz.starts_at IS NULL OR sz.starts_at <= now())
						  AND (sz.ends_at IS NULL OR sz.ends_at >= now())
					),
					1.0
				) AS surge_multiplier
			FROM zone_centroids zc
		)
		SELECT
			zone_id::text AS zone_id,
			zone_name,
			lat,
			lng,
			active_orders,
			active_drivers,
			surge_multiplier,
			(surge_multiplier > 1.0) AS is_surge_active,
			CASE
				WHEN active_orders = 0 AND surge_multiplier <= 1.0 THEN 0.0
				ELSE LEAST(100.0, GREATEST(5.0, (active_orders * 14.0) + ((surge_multiplier - 1.0) * 45.0) - (active_drivers * 2.5)))
			END AS demand_score
		FROM zone_stats
		ORDER BY demand_score DESC, active_orders DESC, zone_name ASC
	`, whereCity)

	var points []HeatmapPoint
	if err := r.db.WithContext(ctx).Raw(sql, args...).Scan(&points).Error; err != nil {
		return nil, err
	}
	return points, nil
}

func (r *logisticsRepository) GenerateHeatmapSnapshot(ctx context.Context) error {
	points, err := r.GetLiveZoneHeatmap(ctx, nil)
	if err != nil {
		return err
	}
	if len(points) == 0 {
		return nil
	}
	now := time.Now().UTC()
	for _, pt := range points {
		var zid *uuid.UUID
		if parsed, parseErr := uuid.Parse(pt.ZoneID); parseErr == nil {
			zid = &parsed
		}
		snap := models.DemandHeatmapSnapshot{
			ZoneID:          zid,
			Latitude:        pt.Latitude,
			Longitude:       pt.Longitude,
			DemandScore:     pt.DemandScore,
			ActiveOrders:    pt.ActiveOrders,
			ActiveDrivers:   pt.ActiveDrivers,
			SurgeMultiplier: pt.SurgeMultiplier,
			RecordedAt:      now,
		}
		_ = r.db.WithContext(ctx).Create(&snap).Error
	}
	return nil
}

// ── Shift Scheduling & Bookings ─────────────────────────────────────

type shiftTemplate struct {
	Title       string
	TitleBn     string
	StartTime   string
	EndTime     string
	BonusAmount int64
	Surge       float64
	IsPeak      bool
	Capacity    int
}

var defaultShiftTemplates = []shiftTemplate{
	{Title: "Morning Shift", TitleBn: "", StartTime: "08:00:00", EndTime: "12:00:00", BonusAmount: 15000, Surge: 1.00, IsPeak: false, Capacity: 8},
	{Title: "Lunch Peak", TitleBn: "", StartTime: "12:00:00", EndTime: "16:00:00", BonusAmount: 30000, Surge: 1.25, IsPeak: true, Capacity: 10},
	{Title: "Evening Rush", TitleBn: "", StartTime: "16:00:00", EndTime: "19:00:00", BonusAmount: 20000, Surge: 1.10, IsPeak: false, Capacity: 8},
	{Title: "Dinner Super Peak", TitleBn: "", StartTime: "19:00:00", EndTime: "23:00:00", BonusAmount: 45000, Surge: 1.40, IsPeak: true, Capacity: 12},
}

// EnsureUpcomingShiftSlots idempotently ensures real zone-linked shift slots exist in
// PostgreSQL for the given dates using active rows from the `zones` table.
func (r *logisticsRepository) EnsureUpcomingShiftSlots(ctx context.Context, dates []time.Time) error {
	if len(dates) == 0 {
		return nil
	}
	var activeZones []struct {
		ID   uuid.UUID `gorm:"column:id"`
		Name string    `gorm:"column:name"`
	}
	if err := r.db.WithContext(ctx).
		Raw(`SELECT id, name FROM zones WHERE is_active = true ORDER BY name ASC LIMIT 20`).
		Scan(&activeZones).Error; err != nil {
		return err
	}
	if len(activeZones) == 0 {
		return nil
	}

	for _, dt := range dates {
		dateStr := dt.Format("2006-01-02")
		var existingCount int64
		_ = r.db.WithContext(ctx).
			Raw(`SELECT COUNT(*)::bigint FROM rider_shift_slots WHERE shift_date = ? AND is_active = true`, dateStr).
			Scan(&existingCount).Error
		if existingCount > 0 {
			continue
		}
		for _, z := range activeZones {
			for _, tpl := range defaultShiftTemplates {
				_ = r.db.WithContext(ctx).Exec(`
					INSERT INTO rider_shift_slots (
						zone_id, zone_name, shift_date, title, title_bn,
						start_time, end_time, bonus_amount, surge_multiplier,
						is_peak, max_capacity, is_active
					)
					VALUES (?, ?, ?::date, ?, ?, ?::time, ?::time, ?, ?, ?, ?, true)
					ON CONFLICT (zone_id, shift_date, start_time, end_time) DO NOTHING`,
					z.ID, z.Name, dateStr, tpl.Title, tpl.TitleBn,
					tpl.StartTime, tpl.EndTime, tpl.BonusAmount, tpl.Surge,
					tpl.IsPeak, tpl.Capacity,
				).Error
			}
		}
	}
	return nil
}

func (r *logisticsRepository) ListShiftSlotsForDriver(ctx context.Context, driverID uuid.UUID, todayDate, tomorrowDate time.Time) ([]ShiftSlotResponse, error) {
	todayStr := todayDate.Format("2006-01-02")
	tomorrowStr := tomorrowDate.Format("2006-01-02")

	type slotRow struct {
		ID                 uuid.UUID  `gorm:"column:id"`
		ZoneID             *uuid.UUID `gorm:"column:zone_id"`
		ZoneName           string     `gorm:"column:zone_name"`
		ShiftDate          string     `gorm:"column:shift_date"`
		Title              string     `gorm:"column:title"`
		TitleBn            string     `gorm:"column:title_bn"`
		StartTime          string     `gorm:"column:start_time"`
		EndTime            string     `gorm:"column:end_time"`
		BonusAmount        int64      `gorm:"column:bonus_amount"`
		SurgeMultiplier    float64    `gorm:"column:surge_multiplier"`
		IsPeak             bool       `gorm:"column:is_peak"`
		MaxCapacity        int        `gorm:"column:max_capacity"`
		BookedCount        int        `gorm:"column:booked_count"`
		BookingID          *uuid.UUID `gorm:"column:booking_id"`
		BookingStatus      string     `gorm:"column:booking_status"`
		CancellationReason *string    `gorm:"column:cancellation_reason"`
	}

	var rows []slotRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			s.id,
			s.zone_id,
			s.zone_name,
			to_char(s.shift_date, 'YYYY-MM-DD') AS shift_date,
			s.title,
			s.title_bn,
			to_char(s.start_time, 'HH24:MI') AS start_time,
			to_char(s.end_time, 'HH24:MI') AS end_time,
			s.bonus_amount::bigint AS bonus_amount,
			GREATEST(
				s.surge_multiplier::float8,
				COALESCE(
					(
						SELECT MAX(COALESCE(sz.surge_multiplier, sz.multiplier)::float8)
						FROM surge_zones sz
						WHERE sz.is_active = true
						  AND (sz.zone_id = s.zone_id OR sz.zone_id IS NULL)
						  AND (sz.starts_at IS NULL OR sz.starts_at <= now())
						  AND (sz.ends_at IS NULL OR sz.ends_at >= now())
					),
					1.0
				)
			) AS surge_multiplier,
			s.is_peak,
			s.max_capacity::int AS max_capacity,
			COALESCE(b_all.cnt, 0)::int AS booked_count,
			b_me.id AS booking_id,
			COALESCE(b_me.status, '') AS booking_status,
			b_me.cancellation_reason
		FROM rider_shift_slots s
		LEFT JOIN (
			SELECT slot_id, COUNT(*)::int AS cnt
			FROM rider_shift_bookings
			WHERE status != 'cancelled'
			GROUP BY slot_id
		) b_all ON b_all.slot_id = s.id
		LEFT JOIN rider_shift_bookings b_me
			ON b_me.slot_id = s.id AND b_me.driver_id = ? AND b_me.status != 'cancelled'
		WHERE s.is_active = true
		  AND s.shift_date IN (?::date, ?::date)
		ORDER BY s.shift_date ASC, s.start_time ASC, s.zone_name ASC
	`, driverID, todayStr, tomorrowStr).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	out := make([]ShiftSlotResponse, 0, len(rows))
	for _, rw := range rows {
		dayKey := "today"
		if rw.ShiftDate == tomorrowStr {
			dayKey = "tomorrow"
		}
		spotsLeft := rw.MaxCapacity - rw.BookedCount
		if spotsLeft < 0 {
			spotsLeft = 0
		}
		out = append(out, ShiftSlotResponse{
			ID:                 rw.ID,
			ZoneID:             rw.ZoneID,
			ZoneName:           rw.ZoneName,
			ShiftDate:          rw.ShiftDate,
			DayKey:             dayKey,
			Title:              rw.Title,
			TitleBn:            rw.TitleBn,
			StartTime:          rw.StartTime,
			EndTime:            rw.EndTime,
			BonusAmount:        rw.BonusAmount,
			SurgeMultiplier:    rw.SurgeMultiplier,
			IsPeak:             rw.IsPeak,
			MaxCapacity:        rw.MaxCapacity,
			BookedCount:        rw.BookedCount,
			SpotsLeft:          spotsLeft,
			IsBooked:           rw.BookingID != nil && *rw.BookingID != uuid.Nil,
			BookingID:          rw.BookingID,
			BookingStatus:      rw.BookingStatus,
			CancellationReason: rw.CancellationReason,
		})
	}
	return out, nil
}

func (r *logisticsRepository) BookShiftSlot(ctx context.Context, driverID, slotID uuid.UUID) (*ShiftSlotResponse, error) {
	var result *ShiftSlotResponse
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var slot struct {
			ID              uuid.UUID  `gorm:"column:id"`
			ZoneID          *uuid.UUID `gorm:"column:zone_id"`
			ZoneName        string     `gorm:"column:zone_name"`
			ShiftDate       string     `gorm:"column:shift_date"`
			Title           string     `gorm:"column:title"`
			TitleBn         string     `gorm:"column:title_bn"`
			StartTime       string     `gorm:"column:start_time"`
			EndTime         string     `gorm:"column:end_time"`
			BonusAmount     int64      `gorm:"column:bonus_amount"`
			SurgeMultiplier float64    `gorm:"column:surge_multiplier"`
			IsPeak          bool       `gorm:"column:is_peak"`
			MaxCapacity     int        `gorm:"column:max_capacity"`
			IsActive        bool       `gorm:"column:is_active"`
		}
		if err := tx.Raw(`
			SELECT
				id, zone_id, zone_name,
				to_char(shift_date, 'YYYY-MM-DD') AS shift_date,
				title, title_bn,
				to_char(start_time, 'HH24:MI') AS start_time,
				to_char(end_time, 'HH24:MI') AS end_time,
				bonus_amount::bigint AS bonus_amount,
				surge_multiplier::float8 AS surge_multiplier,
				is_peak, max_capacity::int AS max_capacity, is_active
			FROM rider_shift_slots
			WHERE id = ?
			FOR UPDATE`, slotID).Scan(&slot).Error; err != nil || slot.ID == uuid.Nil {
			return errors.New("shift slot not found")
		}
		if !slot.IsActive {
			return errors.New("shift slot is no longer active")
		}

		// Prevent duplicate active booking on same slot
		var dupCnt int64
		if err := tx.Raw(`SELECT COUNT(*)::bigint FROM rider_shift_bookings WHERE slot_id = ? AND driver_id = ? AND status != 'cancelled'`, slotID, driverID).Scan(&dupCnt).Error; err != nil {
			return err
		}
		if dupCnt > 0 {
			return errors.New("you have already booked this shift")
		}

		// Prevent overlapping shift bookings on the same day
		var overlapCnt int64
		if err := tx.Raw(`
			SELECT COUNT(*)::bigint
			FROM rider_shift_bookings b
			JOIN rider_shift_slots s ON s.id = b.slot_id
			WHERE b.driver_id = ?
			  AND b.status != 'cancelled'
			  AND s.shift_date = ?::date
			  AND s.start_time < ?::time
			  AND s.end_time > ?::time`,
			driverID, slot.ShiftDate, slot.EndTime, slot.StartTime,
		).Scan(&overlapCnt).Error; err != nil {
			return err
		}
		if overlapCnt > 0 {
			return errors.New("you already have another shift booked during this time window")
		}

		// Atomic capacity check
		var bookedCnt int
		if err := tx.Raw(`SELECT COUNT(*)::int FROM rider_shift_bookings WHERE slot_id = ? AND status != 'cancelled'`, slotID).Scan(&bookedCnt).Error; err != nil {
			return err
		}
		if bookedCnt >= slot.MaxCapacity {
			return errors.New("this shift slot is full")
		}

		bookingID := uuid.New()
		if err := tx.Exec(`
			INSERT INTO rider_shift_bookings (id, slot_id, driver_id, status, booked_at)
			VALUES (?, ?, ?, 'booked', now())`, bookingID, slotID, driverID).Error; err != nil {
			return err
		}

		newBooked := bookedCnt + 1
		spotsLeft := slot.MaxCapacity - newBooked
		if spotsLeft < 0 {
			spotsLeft = 0
		}
		bstToday := time.Now().UTC().Add(6 * time.Hour).Format("2006-01-02")
		dayKey := "tomorrow"
		if slot.ShiftDate == bstToday {
			dayKey = "today"
		}
		result = &ShiftSlotResponse{
			ID:              slot.ID,
			ZoneID:          slot.ZoneID,
			ZoneName:        slot.ZoneName,
			ShiftDate:       slot.ShiftDate,
			DayKey:          dayKey,
			Title:           slot.Title,
			TitleBn:         slot.TitleBn,
			StartTime:       slot.StartTime,
			EndTime:         slot.EndTime,
			BonusAmount:     slot.BonusAmount,
			SurgeMultiplier: slot.SurgeMultiplier,
			IsPeak:          slot.IsPeak,
			MaxCapacity:     slot.MaxCapacity,
			BookedCount:     newBooked,
			SpotsLeft:       spotsLeft,
			IsBooked:        true,
			BookingID:       &bookingID,
			BookingStatus:   "booked",
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *logisticsRepository) RequestShiftCancellation(ctx context.Context, driverID, slotID uuid.UUID, reason string) error {
	var currentStatus string
	err := r.db.WithContext(ctx).Raw(`
		SELECT status FROM rider_shift_bookings
		WHERE slot_id = ? AND driver_id = ? AND status != 'cancelled'
		ORDER BY booked_at DESC LIMIT 1`, slotID, driverID).Scan(&currentStatus).Error
	if err != nil || currentStatus == "" {
		return errors.New("no active shift booking found to cancel")
	}
	if currentStatus == "cancellation_requested" {
		return errors.New("a cancellation request is already submitted and pending admin approval")
	}

	cleanReason := strings.TrimSpace(reason)
	if cleanReason == "" {
		cleanReason = "Rider requested shift cancellation"
	}

	res := r.db.WithContext(ctx).Exec(`
		UPDATE rider_shift_bookings
		SET status = 'cancellation_requested',
		    cancellation_reason = ?,
		    cancellation_requested_at = now()
		WHERE slot_id = ? AND driver_id = ? AND status != 'cancelled'`,
		cleanReason, slotID, driverID,
	)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("could not update shift booking status")
	}
	return nil
}

func (r *logisticsRepository) CancelShiftBooking(ctx context.Context, driverID, slotID uuid.UUID) error {
	res := r.db.WithContext(ctx).Exec(`
		UPDATE rider_shift_bookings
		SET status = 'cancelled', cancelled_at = now()
		WHERE slot_id = ? AND driver_id = ? AND status != 'cancelled'`,
		slotID, driverID,
	)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("no active booking found for this shift")
	}
	return nil
}

func (r *logisticsRepository) ListShiftCancellationsForAdmin(ctx context.Context, statusFilter string) ([]AdminShiftCancellationItem, error) {
	var rows []struct {
		BookingID               uuid.UUID  `gorm:"column:booking_id"`
		SlotID                  uuid.UUID  `gorm:"column:slot_id"`
		DriverID                uuid.UUID  `gorm:"column:driver_id"`
		DriverName              string     `gorm:"column:driver_name"`
		DriverPhone             string     `gorm:"column:driver_phone"`
		DriverAvatar            string     `gorm:"column:driver_avatar"`
		VehicleType             string     `gorm:"column:vehicle_type"`
		ShiftTitle              string     `gorm:"column:shift_title"`
		ShiftTitleBn            string     `gorm:"column:shift_title_bn"`
		ShiftDate               string     `gorm:"column:shift_date"`
		StartTime               string     `gorm:"column:start_time"`
		EndTime                 string     `gorm:"column:end_time"`
		ZoneName                string     `gorm:"column:zone_name"`
		BonusAmount             int64      `gorm:"column:bonus_amount"`
		Status                  string     `gorm:"column:status"`
		CancellationReason      string     `gorm:"column:cancellation_reason"`
		CancellationRequestedAt *time.Time `gorm:"column:cancellation_requested_at"`
		CancellationReviewedAt  *time.Time `gorm:"column:cancellation_reviewed_at"`
		CancellationAdminNotes  string     `gorm:"column:cancellation_admin_notes"`
	}

	query := `
		SELECT
			b.id AS booking_id,
			b.slot_id,
			b.driver_id,
			COALESCE(u.full_name, 'Driver') AS driver_name,
			COALESCE(u.phone, '') AS driver_phone,
			COALESCE(u.avatar_url, '') AS driver_avatar,
			COALESCE(d.vehicle_type, 'bike') AS vehicle_type,
			s.title AS shift_title,
			s.title_bn AS shift_title_bn,
			to_char(s.shift_date, 'YYYY-MM-DD') AS shift_date,
			to_char(s.start_time, 'HH24:MI') AS start_time,
			to_char(s.end_time, 'HH24:MI') AS end_time,
			s.zone_name,
			s.bonus_amount::bigint AS bonus_amount,
			b.status,
			COALESCE(b.cancellation_reason, '') AS cancellation_reason,
			b.cancellation_requested_at,
			b.cancellation_reviewed_at,
			COALESCE(b.cancellation_admin_notes, '') AS cancellation_admin_notes
		FROM rider_shift_bookings b
		JOIN rider_shift_slots s ON s.id = b.slot_id
		JOIN drivers d ON d.id = b.driver_id
		JOIN users u ON u.id = d.user_id
		WHERE b.cancellation_requested_at IS NOT NULL `

	var args []interface{}
	if statusFilter != "" && statusFilter != "all" {
		query += " AND b.status = ? "
		args = append(args, statusFilter)
	}

	query += ` ORDER BY 
		CASE WHEN b.status = 'cancellation_requested' THEN 0 ELSE 1 END,
		b.cancellation_requested_at DESC`

	if err := r.db.WithContext(ctx).Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}

	out := make([]AdminShiftCancellationItem, 0, len(rows))
	for _, rw := range rows {
		out = append(out, AdminShiftCancellationItem{
			BookingID:               rw.BookingID,
			SlotID:                  rw.SlotID,
			DriverID:                rw.DriverID,
			DriverName:              rw.DriverName,
			DriverPhone:             rw.DriverPhone,
			DriverAvatar:            rw.DriverAvatar,
			VehicleType:             rw.VehicleType,
			ShiftTitle:              rw.ShiftTitle,
			ShiftTitleBn:            rw.ShiftTitleBn,
			ShiftDate:               rw.ShiftDate,
			StartTime:               rw.StartTime,
			EndTime:                 rw.EndTime,
			ZoneName:                rw.ZoneName,
			BonusAmount:             rw.BonusAmount,
			Status:                  rw.Status,
			CancellationReason:      rw.CancellationReason,
			CancellationRequestedAt: rw.CancellationRequestedAt,
			CancellationReviewedAt:  rw.CancellationReviewedAt,
			CancellationAdminNotes:  rw.CancellationAdminNotes,
		})
	}
	return out, nil
}

func (r *logisticsRepository) ReviewShiftCancellation(ctx context.Context, bookingID, adminUserID uuid.UUID, approve bool, notes string) (*AdminShiftCancellationItem, error) {
	newStatus := "cancelled"
	if !approve {
		newStatus = "cancellation_rejected"
	}

	res := r.db.WithContext(ctx).Exec(`
		UPDATE rider_shift_bookings
		SET status = ?,
		    cancelled_at = CASE WHEN ? = 'cancelled' THEN now() ELSE NULL END,
		    cancellation_reviewed_at = now(),
		    cancellation_reviewed_by = ?,
		    cancellation_admin_notes = ?
		WHERE id = ? AND status = 'cancellation_requested'`,
		newStatus, newStatus, adminUserID, notes, bookingID,
	)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, errors.New("booking not found or not in pending cancellation state")
	}

	items, err := r.ListShiftCancellationsForAdmin(ctx, "")
	if err != nil {
		return nil, nil
	}
	for _, itm := range items {
		if itm.BookingID == bookingID {
			return &itm, nil
		}
	}
	return nil, nil
}

func (r *logisticsRepository) GetAdminShiftsOverview(ctx context.Context) (*AdminShiftsOverviewResponse, error) {
	now := time.Now().UTC().Add(6 * time.Hour) // BST
	today := now
	tomorrow := now.AddDate(0, 0, 1)

	_ = r.EnsureUpcomingShiftSlots(ctx, []time.Time{today, tomorrow})

	slots, _ := r.ListShiftSlotsForDriver(ctx, uuid.Nil, today, tomorrow)
	if slots == nil {
		slots = []ShiftSlotResponse{}
	}

	pendingItems, _ := r.ListShiftCancellationsForAdmin(ctx, "cancellation_requested")
	if pendingItems == nil {
		pendingItems = []AdminShiftCancellationItem{}
	}

	var activeBookingsCnt int64
	_ = r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)::bigint
		FROM rider_shift_bookings b
		JOIN rider_shift_slots s ON s.id = b.slot_id
		WHERE b.status != 'cancelled' AND s.shift_date >= ?::date`,
		today.Format("2006-01-02")).Scan(&activeBookingsCnt).Error

	return &AdminShiftsOverviewResponse{
		TotalSlots:           len(slots),
		ActiveBookings:       int(activeBookingsCnt),
		PendingCancellations: len(pendingItems),
		Slots:                slots,
		PendingRequests:      pendingItems,
	}, nil
}

// ── Smart Dispatch ──────────────────────────────────────────────────

func (r *logisticsRepository) FindSmartDispatchCandidates(ctx context.Context, lat, lng float64, radiusKm float64, limit int) ([]SmartDispatchCandidate, error) {
	if limit <= 0 {
		limit = 5
	}
	if radiusKm <= 0 {
		radiusKm = 5.0
	}

	query := fmt.Sprintf(`
		SELECT
			d.id as driver_id,
			ST_Distance(d.current_location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography) / 1000.0 AS distance_km,
			d.rating_avg,
			d.total_deliveries,
			(
				(1.0 - LEAST(ST_Distance(d.current_location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography) / 1000.0 / %.1f, 1.0)) * 40 +
				d.rating_avg * 8 +
				LEAST(d.total_deliveries::float / 100.0, 1.0) * 12
			) AS score
		FROM drivers d
		WHERE d.status = 'online'
		  AND d.is_verified = true
		  AND d.deleted_at IS NULL
		  AND d.current_location IS NOT NULL
		  AND ST_DWithin(d.current_location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, $3)
		ORDER BY score DESC
		LIMIT $4`, radiusKm)

	var candidates []SmartDispatchCandidate
	err := r.db.WithContext(ctx).Raw(query, lng, lat, radiusKm*1000, limit).Scan(&candidates).Error
	return candidates, err
}

// ── Ride-hailing ────────────────────────────────────────────────────

func (r *logisticsRepository) CreateRideTrip(ctx context.Context, ride *models.RideTrip) error {
	return r.db.WithContext(ctx).Create(ride).Error
}

func (r *logisticsRepository) GetRideTripByID(ctx context.Context, id uuid.UUID) (*models.RideTrip, error) {
	var ride models.RideTrip
	err := r.db.WithContext(ctx).
		Preload("Rider").
		Preload("Driver").
		Preload("Driver.User").
		First(&ride, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &ride, err
}

func (r *logisticsRepository) UpdateRideTrip(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&models.RideTrip{}).Where("id = ?", id).Updates(updates).Error
}

// AcceptRideAtomic prevents double-accept race conditions when two drivers click Accept simultaneously.
func (r *logisticsRepository) AcceptRideAtomic(ctx context.Context, rideID, driverID uuid.UUID) (bool, error) {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).
		Model(&models.RideTrip{}).
		Where("id = ? AND status = ? AND driver_id IS NULL", rideID, models.RideStatusRequested).
		Updates(map[string]interface{}{
			"driver_id":   driverID,
			"status":      models.RideStatusAccepted,
			"accepted_at": now,
		})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected == 1, nil
}

func (r *logisticsRepository) ListAvailableRides(ctx context.Context, limit int) ([]models.RideTrip, error) {
	if limit <= 0 || limit > 50 {
		limit = 25
	}
	var rides []models.RideTrip
	err := r.db.WithContext(ctx).
		Preload("Rider").
		Where("status = ? AND driver_id IS NULL", models.RideStatusRequested).
		Order("requested_at DESC").
		Limit(limit).
		Find(&rides).Error
	return rides, err
}

func (r *logisticsRepository) GetActiveRideByRider(ctx context.Context, riderID uuid.UUID) (*models.RideTrip, error) {
	var ride models.RideTrip
	err := r.db.WithContext(ctx).
		Preload("Rider").
		Preload("Driver").
		Preload("Driver.User").
		Where("rider_id = ? AND status NOT IN ('completed','cancelled')", riderID).
		Order("created_at DESC").First(&ride).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &ride, err
}

func (r *logisticsRepository) GetActiveRideByDriver(ctx context.Context, driverID uuid.UUID) (*models.RideTrip, error) {
	var ride models.RideTrip
	err := r.db.WithContext(ctx).
		Preload("Rider").
		Preload("Driver").
		Preload("Driver.User").
		Where("driver_id = ? AND status NOT IN ('completed','cancelled')", driverID).
		Order("created_at DESC").First(&ride).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &ride, err
}

func (r *logisticsRepository) GetRiderTrips(ctx context.Context, riderID uuid.UUID, limit, offset int) ([]models.RideTrip, error) {
	if limit <= 0 {
		limit = 20
	}
	var trips []models.RideTrip
	err := r.db.WithContext(ctx).
		Preload("Rider").
		Preload("Driver").
		Preload("Driver.User").
		Where("rider_id = ? AND archived_at IS NULL", riderID).
		Order("created_at DESC").Offset(offset).Limit(limit).Find(&trips).Error
	return trips, err
}

func (r *logisticsRepository) GetDriverTrips(ctx context.Context, driverID uuid.UUID, limit, offset int) ([]models.RideTrip, error) {
	if limit <= 0 {
		limit = 20
	}
	var trips []models.RideTrip
	err := r.db.WithContext(ctx).
		Preload("Rider").
		Preload("Driver").
		Preload("Driver.User").
		Where("driver_id = ? AND archived_at IS NULL", driverID).
		Order("created_at DESC").Offset(offset).Limit(limit).Find(&trips).Error
	return trips, err
}
