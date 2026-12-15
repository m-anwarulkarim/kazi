package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/shared/kyc"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *adminRepo) ResolveUserIDByIdentifier(ctx context.Context, identifier string) (uuid.UUID, error) {
	idStr := identifier
	if parsed, err := uuid.Parse(idStr); err == nil {
		var u models.User
		if err := r.db.WithContext(ctx).Select("id").First(&u, "id = ?", parsed).Error; err != nil {
			return uuid.Nil, fmt.Errorf("user not found with ID %s", idStr)
		}
		return u.ID, nil
	}
	var u models.User
	cleanPhone := idStr
	if len(cleanPhone) > 3 && cleanPhone[:3] == "+88" {
		cleanPhone = cleanPhone[3:]
	}
	if err := r.db.WithContext(ctx).Select("id").
		Where("LOWER(email) = LOWER(?) OR phone = ? OR phone = ? OR phone = ?", idStr, idStr, cleanPhone, "+88"+cleanPhone).
		First(&u).Error; err != nil {
		return uuid.Nil, fmt.Errorf("user not found for %q (provide registered email, phone, or UUID)", idStr)
	}
	return u.ID, nil
}

// ── Merchant Onboarding Applications ────────────────────────────────

const merchantAppSelectCols = `a.id, m.id AS merchant_id, a.user_id,
		        COALESCE(u.full_name, '') AS applicant_name,
		        COALESCE(u.phone, '') AS applicant_phone,
		        COALESCE(u.email, '') AS applicant_email,
		        a.business_name, a.business_type,
		        a.country_code, a.store_phone, a.full_address, a.landmark, a.postal_code, a.state_code,
		        a.latitude, a.longitude,
		        COALESCE(NULLIF(BTRIM(a.logo_url), ''), m.logo_url) AS logo_url,
		        COALESCE(NULLIF(BTRIM(a.store_photo_url), ''), m.cover_image_url) AS store_photo_url,
		        a.trade_license, a.tin_number, a.nid_number,
		        a.bank_name, a.bank_account, a.bank_routing,
		        a.mfs_provider, a.mfs_number,
		        COALESCE(a.documents::text, '{}') AS documents,
		        COALESCE(a.metadata::text, '{}') AS metadata,
		        a.status, a.reviewer_id,
		        COALESCE(rev.full_name, '') AS reviewer_name,
		        a.rejection_reason, a.correction_note, a.last_edited_at, a.reviewed_at, a.created_at, a.updated_at`

const merchantAppLinkedMerchantJoin = `LEFT JOIN LATERAL (
		SELECT id, logo_url, cover_image_url
		FROM merchants
		WHERE (LOWER(BTRIM(business_name)) = LOWER(BTRIM(a.business_name)) OR user_id = a.user_id)
		  AND deleted_at IS NULL
		ORDER BY
		  (LOWER(BTRIM(business_name)) = LOWER(BTRIM(a.business_name))) DESC,
		  (user_id = a.user_id) DESC,
		  created_at DESC
		LIMIT 1
	) m ON TRUE`

func (r *adminRepo) GetMerchantApplications(ctx context.Context, status, search string, limit int) ([]MerchantApplicationItem, error) {
	models.EnsureOnboardingAuditSchema(r.db)
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	q := r.db.WithContext(ctx).Table("merchant_onboarding_applications AS a").
		Select(merchantAppSelectCols).
		Joins("LEFT JOIN users u ON u.id = a.user_id").
		Joins("LEFT JOIN users rev ON rev.id = a.reviewer_id").
		Joins(merchantAppLinkedMerchantJoin).
		Order("a.created_at DESC").
		Limit(limit)

	// The pseudo status "archived" lists only archived applications; every other view hides them.
	if strings.TrimSpace(status) == "archived" {
		q = q.Where("a.archived_at IS NOT NULL")
	} else {
		q = q.Where("a.archived_at IS NULL")
		st := strings.TrimSpace(status)
		if st == "pending_review" {
			q = q.Where("a.status IN ('pending', 'documents_uploaded', 'under_review', 'changes_requested')")
		} else if st != "" {
			q = q.Where("a.status = ?", st)
		}
	}
	if strings.TrimSpace(search) != "" {
		pat := "%" + strings.ToLower(strings.TrimSpace(search)) + "%"
		q = q.Where(`LOWER(a.business_name) LIKE ? OR LOWER(COALESCE(a.trade_license, '')) LIKE ? OR LOWER(COALESCE(a.tin_number, '')) LIKE ? OR LOWER(COALESCE(u.full_name, '')) LIKE ? OR LOWER(COALESCE(u.phone, '')) LIKE ?`,
			pat, pat, pat, pat, pat)
	}

	var apps []MerchantApplicationItem
	err := q.Scan(&apps).Error
	if apps == nil {
		apps = []MerchantApplicationItem{}
	}
	return apps, err
}

func (r *adminRepo) GetMerchantApplicationByID(ctx context.Context, appID uuid.UUID) (*MerchantApplicationItem, error) {
	models.EnsureOnboardingAuditSchema(r.db)
	var out MerchantApplicationItem
	res := r.db.WithContext(ctx).Table("merchant_onboarding_applications AS a").
		Select(merchantAppSelectCols).
		Joins("LEFT JOIN users u ON u.id = a.user_id").
		Joins("LEFT JOIN users rev ON rev.id = a.reviewer_id").
		Joins(merchantAppLinkedMerchantJoin).
		Where("a.id = ?", appID).
		Limit(1).
		Scan(&out)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 || out.ID == uuid.Nil {
		return nil, newAdminUserErr(404, "application_not_found", "Merchant onboarding application not found")
	}
	return &out, nil
}

func adminPtrStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func adminStrPtr(s string) *string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	return &t
}

func (r *adminRepo) UpdateMerchantApplication(ctx context.Context, appID, adminID uuid.UUID, req *AdminUpdateMerchantAppRequest) (*MerchantApplicationItem, error) {
	models.EnsureOnboardingAuditSchema(r.db)

	var app models.MerchantOnboardingApplication
	if err := r.db.WithContext(ctx).First(&app, "id = ?", appID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newAdminUserErr(404, "application_not_found", "Merchant onboarding application not found")
		}
		return nil, err
	}

	now := time.Now().UTC()
	updates := map[string]interface{}{
		"last_edited_by": adminID,
		"last_edited_at": now,
		"updated_at":     now,
	}
	merchantUpdates := map[string]interface{}{}
	changes := map[string]models.FieldChange{}

	track := func(field, oldVal, newVal string) {
		if strings.TrimSpace(oldVal) != strings.TrimSpace(newVal) {
			changes[field] = models.FieldChange{Old: oldVal, New: newVal}
		}
	}

	// str applies an optional-string edit. required fields ignore blanks; others clear on "".
	str := func(in *string, field string, cur string, required bool, set func(v *string)) {
		if in == nil {
			return
		}
		v := strings.TrimSpace(*in)
		if v == "" && required {
			return
		}
		if v == strings.TrimSpace(cur) {
			return
		}
		track(field, cur, v)
		if v == "" {
			updates[field] = nil
			set(nil)
			return
		}
		updates[field] = v
		set(&v)
	}
	noop := func(*string) {}

	str(req.BusinessName, "business_name", app.BusinessName, true, func(v *string) { merchantUpdates["business_name"] = *v })
	if req.BusinessType != nil {
		if v := strings.ToLower(strings.TrimSpace(*req.BusinessType)); v != "" && v != app.BusinessType {
			if err := validateStoreBusinessType(ctx, r.db, v); err != nil {
				return nil, err
			}
			track("business_type", app.BusinessType, v)
			updates["business_type"] = v
			merchantUpdates["business_type"] = v
		}
	}
	str(req.CountryCode, "country_code", app.CountryCode, true, noop)
	str(req.StorePhone, "store_phone", adminPtrStr(app.StorePhone), true, func(v *string) {
		if v != nil {
			merchantUpdates["phone"] = *v
		}
	})
	str(req.FullAddress, "full_address", adminPtrStr(app.FullAddress), true, func(v *string) {
		if v != nil {
			merchantUpdates["full_address"] = *v
		}
	})
	str(req.Landmark, "landmark", adminPtrStr(app.Landmark), false, func(v *string) {
		if v == nil {
			merchantUpdates["landmark"] = nil
		} else {
			merchantUpdates["landmark"] = *v
		}
	})
	str(req.PostalCode, "postal_code", adminPtrStr(app.PostalCode), false, func(v *string) {
		if v == nil {
			merchantUpdates["postcode"] = nil
		} else {
			merchantUpdates["postcode"] = *v
		}
	})
	str(req.StateCode, "state_code", adminPtrStr(app.StateCode), false, noop)

	// Applicant identity updates (stored on users table) with 409 duplicate email/phone guard
	userUpdates := map[string]interface{}{}
	if app.UserID != uuid.Nil && (req.ApplicantName != nil || req.ApplicantPhone != nil || req.ApplicantEmail != nil) {
		var applicant models.User
		if err := r.db.WithContext(ctx).Select("id, full_name, phone, email").First(&applicant, "id = ?", app.UserID).Error; err == nil {
			if req.ApplicantName != nil {
				v := strings.TrimSpace(*req.ApplicantName)
				if v != "" && v != strings.TrimSpace(applicant.FullName) {
					track("applicant_name", applicant.FullName, v)
					userUpdates["full_name"] = v
				}
			}
			if req.ApplicantPhone != nil {
				v := strings.TrimSpace(*req.ApplicantPhone)
				if v != "" && v != strings.TrimSpace(applicant.Phone) {
					var dup int64
					_ = r.db.WithContext(ctx).Model(&models.User{}).Where("phone = ? AND id != ? AND deleted_at IS NULL", v, app.UserID).Count(&dup).Error
					if dup > 0 {
						return nil, newAdminUserErr(409, "phone_in_use", "Phone number is already registered to another user")
					}
					track("applicant_phone", applicant.Phone, v)
					userUpdates["phone"] = v
				}
			}
			if req.ApplicantEmail != nil {
				v := strings.TrimSpace(*req.ApplicantEmail)
				curEmail := adminPtrStr(applicant.Email)
				if !strings.EqualFold(v, strings.TrimSpace(curEmail)) {
					if v != "" {
						var dup int64
						_ = r.db.WithContext(ctx).Model(&models.User{}).Where("LOWER(email) = LOWER(?) AND id != ? AND deleted_at IS NULL", v, app.UserID).Count(&dup).Error
						if dup > 0 {
							return nil, newAdminUserErr(409, "email_in_use", "Email address is already registered to another user")
						}
						userUpdates["email"] = v
					} else {
						userUpdates["email"] = nil
					}
					track("applicant_email", curEmail, v)
				}
			}
		}
	}
	str(req.LogoURL, "logo_url", adminPtrStr(app.LogoURL), false, func(v *string) {
		if v == nil {
			merchantUpdates["logo_url"] = nil
		} else {
			merchantUpdates["logo_url"] = *v
		}
	})
	str(req.StorePhotoURL, "store_photo_url", adminPtrStr(app.StorePhotoURL), false, func(v *string) {
		if v == nil {
			merchantUpdates["cover_image_url"] = nil
		} else {
			merchantUpdates["cover_image_url"] = *v
		}
	})
	str(req.TradeLicense, "trade_license", adminPtrStr(app.TradeLicense), false, func(v *string) {
		if v == nil {
			merchantUpdates["tax_id"] = nil
		} else {
			merchantUpdates["tax_id"] = *v
		}
	})
	str(req.TINNumber, "tin_number", adminPtrStr(app.TINNumber), false, noop)
	if req.NIDNumber != nil {
		if v := strings.TrimSpace(*req.NIDNumber); v != "" && v != adminPtrStr(app.NIDNumber) {
			var dupCount int64
			_ = r.db.WithContext(ctx).Model(&models.MerchantOnboardingApplication{}).
				Where("nid_number = ? AND status = 'approved' AND user_id != ?", v, app.UserID).
				Count(&dupCount).Error
			if dupCount > 0 {
				return nil, newAdminUserErr(409, "nid_in_use", "NID number is already registered to another approved partner")
			}
		}
	}
	str(req.NIDNumber, "nid_number", adminPtrStr(app.NIDNumber), false, noop)
	str(req.BankName, "bank_name", adminPtrStr(app.BankName), false, noop)
	str(req.BankAccount, "bank_account", adminPtrStr(app.BankAccount), false, noop)
	str(req.BankRouting, "bank_routing", adminPtrStr(app.BankRouting), false, noop)
	str(req.MFSProvider, "mfs_provider", adminPtrStr(app.MFSProvider), false, noop)
	str(req.MFSNumber, "mfs_number", adminPtrStr(app.MFSNumber), false, noop)
	str(req.CorrectionNote, "correction_note", adminPtrStr(app.CorrectionNote), false, noop)

	// Coordinates move together: both must be valid to be applied.
	coordsChanged := false
	if req.Latitude != nil && req.Longitude != nil {
		lat, lng := *req.Latitude, *req.Longitude
		if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
			return nil, newAdminUserErr(400, "invalid_coordinates", "Latitude/longitude out of range")
		}
		oldLat, oldLng := 0.0, 0.0
		if app.Latitude != nil {
			oldLat = *app.Latitude
		}
		if app.Longitude != nil {
			oldLng = *app.Longitude
		}
		if lat != oldLat || lng != oldLng {
			track("latitude", fmt.Sprintf("%.6f", oldLat), fmt.Sprintf("%.6f", lat))
			track("longitude", fmt.Sprintf("%.6f", oldLng), fmt.Sprintf("%.6f", lng))
			updates["latitude"] = lat
			updates["longitude"] = lng
			coordsChanged = true
		}
	}

	if err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.MerchantOnboardingApplication{}).Where("id = ?", appID).Updates(updates).Error; err != nil {
			return err
		}
		if len(userUpdates) > 0 && app.UserID != uuid.Nil {
			userUpdates["updated_at"] = now
			if err := tx.Table("users").Where("id = ?", app.UserID).Updates(userUpdates).Error; err != nil {
				return err
			}
		}
		if app.Status == models.MerchantOnboardingApproved && len(merchantUpdates) > 0 {
			merchantUpdates["updated_at"] = now
			if err := tx.Table("merchants").Where("user_id = ? AND deleted_at IS NULL", app.UserID).Updates(merchantUpdates).Error; err != nil {
				return err
			}
		}
		if app.Status == models.MerchantOnboardingApproved && coordsChanged {
			if err := tx.Exec(`UPDATE merchants SET location = ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, updated_at = now() WHERE user_id = ? AND deleted_at IS NULL`,
				updates["longitude"], updates["latitude"], app.UserID).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	models.RecordOnboardingAudit(ctx, r.db, "merchant_app", appID, adminID, "admin", "edit", changes, strings.TrimSpace(req.EditReason))

	return r.GetMerchantApplicationByID(ctx, appID)
}

func (r *adminRepo) GetMerchantApplicationUserID(ctx context.Context, appID uuid.UUID) (uuid.UUID, error) {
	var userID uuid.UUID
	err := r.db.WithContext(ctx).Raw(`SELECT user_id FROM merchant_onboarding_applications WHERE id = ?`, appID).Scan(&userID).Error
	return userID, err
}

func (r *adminRepo) ReviewMerchantApplication(ctx context.Context, appID, reviewerID uuid.UUID, action, reason string, force bool) error {
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if rec := recover(); rec != nil {
			tx.Rollback()
			panic(rec)
		}
	}()

	var app models.MerchantOnboardingApplication
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&app, "id = ?", appID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return newAdminUserErr(404, "application_not_found", "Merchant onboarding application not found")
		}
		return err
	}

	now := time.Now().UTC()
	switch action {
	case "under_review":
		if app.Status == models.MerchantOnboardingApproved {
			tx.Rollback()
			return newAdminUserErr(409, "application_approved", "Approved application cannot be moved back to under_review")
		}
		if err := tx.Model(&app).Updates(map[string]interface{}{
			"status":      models.MerchantOnboardingUnderReview,
			"reviewer_id": reviewerID,
			"updated_at":  now,
		}).Error; err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit().Error; err != nil {
			return err
		}
		r.notifyApplicant(ctx, app.UserID, appID, "under_review", "")
		return nil

	case "request_changes":
		cleanNote := strings.TrimSpace(reason)
		if cleanNote == "" {
			tx.Rollback()
			return newAdminUserErr(400, "reason_required", "Correction note is required")
		}
		if app.Status == models.MerchantOnboardingApproved {
			tx.Rollback()
			return newAdminUserErr(409, "application_approved", "Already approved application cannot be moved back for changes")
		}
		if err := tx.Model(&app).Updates(map[string]interface{}{
			"status":          models.MerchantOnboardingChangesRequested,
			"reviewer_id":     reviewerID,
			"correction_note": cleanNote,
			"updated_at":      now,
		}).Error; err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit().Error; err != nil {
			return err
		}
		models.RecordOnboardingAudit(ctx, r.db, "merchant_app", appID, reviewerID, "admin", "request_changes", nil, cleanNote)
		r.notifyApplicant(ctx, app.UserID, appID, "changes_requested", cleanNote)
		return nil

	case "reject":
		cleanReason := strings.TrimSpace(reason)
		if cleanReason == "" {
			tx.Rollback()
			return newAdminUserErr(400, "reason_required", "Rejection reason is required")
		}
		if app.Status == models.MerchantOnboardingApproved {
			tx.Rollback()
			return newAdminUserErr(409, "application_approved", "Already approved application cannot be rejected")
		}
		if err := tx.Model(&app).Updates(map[string]interface{}{
			"status":           models.MerchantOnboardingRejected,
			"reviewer_id":      reviewerID,
			"rejection_reason": cleanReason,
			"reviewed_at":      now,
			"updated_at":       now,
		}).Error; err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit().Error; err != nil {
			return err
		}
		r.notifyApplicant(ctx, app.UserID, appID, "rejected", cleanReason)
		return nil

	case "approve":
		// Idempotent: double-approval returns nil
		if app.Status == models.MerchantOnboardingApproved {
			tx.Rollback()
			return nil
		}

		// 1) Mandatory documents check resolved dynamically by Country + Vertical
		docs := make(map[string]string)
		if app.Documents != nil {
			_ = json.Unmarshal(app.Documents, &docs)
		}
		var missing []string
		templates, tmplErr := kyc.ResolveRequiredKYCTemplates(ctx, tx, nil, app.CountryCode, []string{app.BusinessType})
		if tmplErr == nil && len(templates) > 0 {
			var structured []kyc.MerchantDocument
			_ = tx.Where("application_id = ?", app.ID).Find(&structured).Error
			missing = kyc.ComputeMissingRequiredDocs(templates, docs, structured)
		} else {
			if strings.TrimSpace(docs["trade_license"]) == "" {
				missing = append(missing, "trade_license")
			}
			if strings.TrimSpace(docs["nid_front"]) == "" {
				missing = append(missing, "nid_front")
			}
			if strings.TrimSpace(docs["nid_back"]) == "" {
				missing = append(missing, "nid_back")
			}
		}

		isForceAudit := false
		if len(missing) > 0 {
			var reviewer models.User
			if err := tx.First(&reviewer, "id = ?", reviewerID).Error; err != nil {
				tx.Rollback()
				return newAdminUserErr(401, "unauthorized", "Reviewer user not found")
			}

			if !force {
				tx.Rollback()
				return newAdminUserErrData(409, "documents_missing", "Mandatory documents are missing", map[string]interface{}{
					"missing": missing,
				})
			}

			if reviewer.Role != "super_admin" {
				tx.Rollback()
				return newAdminUserErr(403, "super_admin_required", "Only super admin can force approve missing documents")
			}

			cleanReason := strings.TrimSpace(reason)
			if cleanReason == "" {
				tx.Rollback()
				return newAdminUserErr(400, "reason_required", "A reason is required to force approve with missing documents")
			}

			isForceAudit = true
		}

		// 6) Duplicate protection: reject an application whose NID number is already used by an APPROVED merchant/driver of another user (409 {"code":"nid_in_use"})
		if app.NIDNumber != nil && strings.TrimSpace(*app.NIDNumber) != "" {
			cleanNID := strings.TrimSpace(*app.NIDNumber)

			var dupMerchantCount int64
			if err := tx.Model(&models.MerchantOnboardingApplication{}).
				Where("nid_number = ? AND status = 'approved' AND user_id != ?", cleanNID, app.UserID).
				Count(&dupMerchantCount).Error; err != nil {
				tx.Rollback()
				return err
			}

			var dupDriverCount int64
			if err := tx.Model(&models.Driver{}).
				Where("nid_number = ? AND is_verified = true AND user_id != ?", cleanNID, app.UserID).
				Count(&dupDriverCount).Error; err != nil {
				tx.Rollback()
				return err
			}

			var dupDriverAppCount int64
			if err := tx.Model(&models.DriverOnboardingApplication{}).
				Where("nid_number = ? AND status = 'approved' AND user_id != ?", cleanNID, app.UserID).
				Count(&dupDriverAppCount).Error; err != nil {
				tx.Rollback()
				return err
			}

			if dupMerchantCount > 0 || dupDriverCount > 0 || dupDriverAppCount > 0 {
				tx.Rollback()
				return newAdminUserErr(409, "nid_in_use", "NID number is already in use by another approved partner")
			}
		}

		if err := tx.Model(&app).Updates(map[string]interface{}{
			"status":           models.MerchantOnboardingApproved,
			"reviewer_id":      reviewerID,
			"rejection_reason": nil,
			"reviewed_at":      now,
			"updated_at":       now,
		}).Error; err != nil {
			tx.Rollback()
			return err
		}

		var phone *string
		if app.StorePhone != nil && strings.TrimSpace(*app.StorePhone) != "" {
			p := strings.TrimSpace(*app.StorePhone)
			phone = &p
		}
		var fullAddress *string
		if app.FullAddress != nil && strings.TrimSpace(*app.FullAddress) != "" {
			a := strings.TrimSpace(*app.FullAddress)
			fullAddress = &a
		}
		var logoURL *string
		if app.LogoURL != nil && strings.TrimSpace(*app.LogoURL) != "" {
			l := strings.TrimSpace(*app.LogoURL)
			logoURL = &l
		} else if app.StorePhotoURL != nil && strings.TrimSpace(*app.StorePhotoURL) != "" {
			l := strings.TrimSpace(*app.StorePhotoURL)
			logoURL = &l
		}

		countryCode := strings.ToUpper(strings.TrimSpace(app.CountryCode))
		switch countryCode {
		case "UK", "GBR":
			countryCode = "GB"
		case "USA":
			countryCode = "US"
		}
		if (countryCode == "" || countryCode == "BD") && phone != nil {
			switch {
			case strings.HasPrefix(*phone, "+44"):
				countryCode = "GB"
			case strings.HasPrefix(*phone, "+1"):
				countryCode = "US"
			}
		}
		if countryCode == "" {
			countryCode = "BD"
		}

		var countryIDPtr *uuid.UUID
		var countryRow struct {
			ID string `gorm:"column:id"`
		}
		if err := tx.Raw(`SELECT id::text AS id FROM countries WHERE UPPER(code) = ? LIMIT 1`, countryCode).Scan(&countryRow).Error; err == nil {
			if parsed, parseErr := uuid.Parse(strings.TrimSpace(countryRow.ID)); parseErr == nil && parsed != uuid.Nil {
				countryIDPtr = &parsed
			}
		}

		configMap := make(map[string]interface{})
		var merchantLocation models.GeoPoint
		hasLocation := false
		if app.Latitude != nil && app.Longitude != nil {
			lat := math.Round(*app.Latitude*1e6) / 1e6
			lng := math.Round(*app.Longitude*1e6) / 1e6
			merchantLocation = models.GeoPoint{Lat: lat, Lng: lng}
			configMap["needs_location"] = false
			hasLocation = true
		} else {
			switch countryCode {
			case "GB":
				merchantLocation = models.GeoPoint{Lat: 51.5074, Lng: -0.1278}
			case "US":
				merchantLocation = models.GeoPoint{Lat: 40.7128, Lng: -74.0060}
			default:
				merchantLocation = models.GeoPoint{Lat: 23.8103, Lng: 90.4125}
			}
			configMap["needs_location"] = true
			log.Printf("[admin] merchant application %s approved without location; marked needs_location=true", app.ID)
		}

		configJSON, _ := json.Marshal(configMap)

		var existing models.Merchant
		errFind := tx.Where("user_id = ? AND LOWER(business_name) = LOWER(?)", app.UserID, app.BusinessName).First(&existing).Error
		if errFind != nil {
			merchantBusinessType := app.BusinessType
			if strings.EqualFold(merchantBusinessType, "grocery_mart") {
				merchantBusinessType = "grocery"
			}
			merchant := models.Merchant{
				UserID:       app.UserID,
				BusinessName: app.BusinessName,
				Slug:         fmt.Sprintf("%s-%s", merchantBusinessType, uuid.New().String()[:8]),
				BusinessType: &merchantBusinessType,
				CountryID:    countryIDPtr,
				TaxID:        app.TINNumber,
				Status:       "active",
				IsVerified:   true,
				Phone:        phone,
				FullAddress:  fullAddress,
				LogoURL:      logoURL,
				Location:     merchantLocation,
				Config:       configJSON,
			}
			if app.BankAccount != nil || app.MFSNumber != nil {
				bankJSON, _ := json.Marshal(map[string]interface{}{
					"bank_name":    app.BankName,
					"account":      app.BankAccount,
					"routing":      app.BankRouting,
					"mfs_provider": app.MFSProvider,
					"mfs_number":   app.MFSNumber,
				})
				merchant.BankAccount = bankJSON
			}
			if err := tx.Create(&merchant).Error; err != nil {
				tx.Rollback()
				return err
			}

			if hasLocation {
				lat := math.Round(*app.Latitude*1e6) / 1e6
				lng := math.Round(*app.Longitude*1e6) / 1e6
				if err := tx.Exec(`UPDATE merchants SET location = ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography WHERE id = ?`, lng, lat, merchant.ID).Error; err != nil {
					tx.Rollback()
					return err
				}
			}
		} else {
			updates := map[string]interface{}{
				"status":      "active",
				"is_verified": true,
			}
			if countryIDPtr != nil {
				updates["country_id"] = *countryIDPtr
			}
			if phone != nil {
				updates["phone"] = phone
			}
			if fullAddress != nil {
				updates["full_address"] = fullAddress
			}
			if logoURL != nil {
				updates["logo_url"] = logoURL
			}
			if err := tx.Model(&existing).Updates(updates).Error; err != nil {
				tx.Rollback()
				return err
			}
			if hasLocation {
				lat := math.Round(*app.Latitude*1e6) / 1e6
				lng := math.Round(*app.Longitude*1e6) / 1e6
				if err := tx.Exec(`UPDATE merchants SET location = ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, config = COALESCE(config, '{}'::jsonb) || '{"needs_location": false}'::jsonb WHERE id = ?`, lng, lat, existing.ID).Error; err != nil {
					tx.Rollback()
					return err
				}
			}
		}

		// 4) Multi-role activation: preserve existing role & customer in user_active_roles,
		// activate 'merchant', and upgrade users.role -> 'merchant' only when currently 'customer'.
		var currentRole string
		if err := tx.Raw(`SELECT role FROM users WHERE id = ?`, app.UserID).Scan(&currentRole).Error; err != nil {
			tx.Rollback()
			return err
		}
		if tx.Migrator().HasTable("user_active_roles") {
			if currentRole != "" {
				if err := tx.Exec(`
					INSERT INTO user_active_roles (user_id, role, is_active, approved_at)
					VALUES (?, ?, true, now())
					ON CONFLICT (user_id, role) DO NOTHING
				`, app.UserID, currentRole).Error; err != nil {
					tx.Rollback()
					return err
				}
			}
			if err := tx.Exec(`
				INSERT INTO user_active_roles (user_id, role, is_active, approved_at)
				VALUES (?, 'customer', true, now())
				ON CONFLICT (user_id, role) DO UPDATE
				SET is_active = true, approved_at = COALESCE(user_active_roles.approved_at, now())
			`, app.UserID).Error; err != nil {
				tx.Rollback()
				return err
			}
			var approvedBy *uuid.UUID
			if reviewerID != uuid.Nil {
				approvedBy = &reviewerID
			}
			if err := tx.Exec(`
				INSERT INTO user_active_roles (user_id, role, is_active, approved_at, approved_by)
				VALUES (?, 'merchant', true, now(), ?)
				ON CONFLICT (user_id, role) DO UPDATE
				SET is_active = true, approved_at = now(), approved_by = EXCLUDED.approved_by
			`, app.UserID, approvedBy).Error; err != nil {
				tx.Rollback()
				return err
			}
		}
		if err := tx.Exec(`UPDATE users SET role = 'merchant', updated_at = now() WHERE id = ? AND role = 'customer'`, app.UserID).Error; err != nil {
			tx.Rollback()
			return err
		}

		// Audit trail logging for force approval (isolated in SAVEPOINT so non-critical audit failure never aborts tx)
		if isForceAudit {
			_ = tx.Exec("SAVEPOINT sp_force_approve_audit").Error
			var reviewer models.User
			_ = tx.Limit(1).Find(&reviewer, "id = ?", reviewerID).Error
			if aErr := tx.Exec(`
				INSERT INTO activity_logs (id, user_id, user_name, user_role, action, details, entity_type, entity_id, badge, badge_color, created_at)
				VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, ?, ?, ?, now())
			`, reviewerID, reviewer.FullName, reviewer.Role, "FORCE_APPROVE_ONBOARDING",
				fmt.Sprintf("Force approved merchant application with missing docs: %s. Reason: %s", strings.Join(missing, ", "), strings.TrimSpace(reason)),
				"merchant_onboarding", app.ID.String(), "FORCE_APPROVED", "bg-amber-100 text-amber-800 border-amber-300").Error; aErr != nil {
				_ = tx.Exec("ROLLBACK TO SAVEPOINT sp_force_approve_audit").Error
			}
		}

		if err := tx.Commit().Error; err != nil {
			return err
		}
		r.notifyApplicant(ctx, app.UserID, appID, "approved", "")
		return nil

	default:
		tx.Rollback()
		return newAdminUserErr(400, "invalid_action", fmt.Sprintf("Invalid review action: %s", action))
	}
}

func (r *adminRepo) notifyApplicant(ctx context.Context, userID, appID uuid.UUID, status, rejectionReason string) {
	if userID == uuid.Nil {
		return
	}

	var title, body string
	switch status {
	case "approved":
		title = "Application Approved"
		body = "Your merchant application is approved — open the portal"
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
		Type:    "merchant_application_update",
		Title:   title,
		Body:    body,
		Data:    models.JSON(dataBytes),
		Channel: &channel,
	}

	if r.db != nil {
		svc := notification.NewNotificationService(notification.NewNotificationRepository(r.db), nil)
		if _, err := svc.SendNotification(ctx, req); err != nil {
			log.Printf("[admin] failed to send review notification: %v", err)
		}
	}
}
