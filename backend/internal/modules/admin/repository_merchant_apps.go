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

func (r *adminRepo) GetMerchantApplications(ctx context.Context, status, search string, limit int) ([]MerchantApplicationItem, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	q := r.db.WithContext(ctx).Table("merchant_onboarding_applications AS a").
		Select(`a.id, a.user_id,
		        COALESCE(u.full_name, '') AS applicant_name,
		        COALESCE(u.phone, '') AS applicant_phone,
		        COALESCE(u.email, '') AS applicant_email,
		        a.business_name, a.business_type,
		        a.trade_license, a.tin_number, a.nid_number,
		        a.bank_name, a.bank_account, a.bank_routing,
		        a.mfs_provider, a.mfs_number,
		        COALESCE(a.documents::text, '{}') AS documents,
		        a.status, a.reviewer_id,
		        COALESCE(rev.full_name, '') AS reviewer_name,
		        a.rejection_reason, a.reviewed_at, a.created_at, a.updated_at`).
		Joins("LEFT JOIN users u ON u.id = a.user_id").
		Joins("LEFT JOIN users rev ON rev.id = a.reviewer_id").
		Order("a.created_at DESC").
		Limit(limit)

	// The pseudo status "archived" lists only archived applications; every other view hides them.
	if strings.TrimSpace(status) == "archived" {
		q = q.Where("a.archived_at IS NOT NULL")
	} else {
		q = q.Where("a.archived_at IS NULL")
		if strings.TrimSpace(status) != "" {
			q = q.Where("a.status = ?", strings.TrimSpace(status))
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

		// 1) Mandatory documents check: trade_license, nid_front, nid_back
		docs := make(map[string]string)
		if app.Documents != nil {
			_ = json.Unmarshal(app.Documents, &docs)
		}
		var missing []string
		if strings.TrimSpace(docs["trade_license"]) == "" {
			missing = append(missing, "trade_license")
		}
		if strings.TrimSpace(docs["nid_front"]) == "" {
			missing = append(missing, "nid_front")
		}
		if strings.TrimSpace(docs["nid_back"]) == "" {
			missing = append(missing, "nid_back")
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
			_ = tx.Model(&models.MerchantOnboardingApplication{}).
				Where("nid_number = ? AND status = 'approved' AND user_id != ?", cleanNID, app.UserID).
				Count(&dupMerchantCount).Error

			var dupDriverCount int64
			_ = tx.Model(&models.Driver{}).
				Where("nid_number = ? AND is_verified = true AND user_id != ?", cleanNID, app.UserID).
				Count(&dupDriverCount).Error

			var dupDriverAppCount int64
			_ = tx.Model(&models.DriverOnboardingApplication{}).
				Where("nid_number = ? AND status = 'approved' AND user_id != ?", cleanNID, app.UserID).
				Count(&dupDriverAppCount).Error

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
			merchant := models.Merchant{
				UserID:       app.UserID,
				BusinessName: app.BusinessName,
				Slug:         fmt.Sprintf("%s-%s", app.BusinessType, uuid.New().String()[:8]),
				BusinessType: &app.BusinessType,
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
			_ = tx.Model(&existing).Updates(updates).Error
			if hasLocation {
				lat := math.Round(*app.Latitude*1e6) / 1e6
				lng := math.Round(*app.Longitude*1e6) / 1e6
				_ = tx.Exec(`UPDATE merchants SET location = ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, config = COALESCE(config, '{}'::jsonb) || '{"needs_location": false}'::jsonb WHERE id = ?`, lng, lat, existing.ID).Error
			}
		}

		// 4) Upgrade role: customer -> merchant only; never downgrade admin/super_admin; if user is already merchant keep it.
		if err := tx.Exec(`UPDATE users SET role = 'merchant', updated_at = now() WHERE id = ? AND role = 'customer'`, app.UserID).Error; err != nil {
			tx.Rollback()
			return err
		}
		var roleNow string
		if err := tx.Raw(`SELECT role FROM users WHERE id = ?`, app.UserID).Scan(&roleNow).Error; err != nil {
			tx.Rollback()
			return err
		}
		if roleNow != "merchant" && roleNow != "super_admin" && roleNow != "admin" {
			// Another role (e.g. driver) already owns this account: approving would create a store nobody can open.
			tx.Rollback()
			return newAdminUserErr(409, "role_conflict", "The applicant's account already has a different role, so approving would not give access. Ask them to apply with a separate account")
		}

		// Audit trail logging for force approval
		if isForceAudit {
			var reviewer models.User
			_ = tx.First(&reviewer, "id = ?", reviewerID).Error
			_ = tx.Exec(`
				INSERT INTO activity_logs (id, user_id, user_name, user_role, action, details, entity_type, entity_id, badge, badge_color, created_at)
				VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, ?, ?, ?, now())
			`, reviewerID, reviewer.FullName, reviewer.Role, "FORCE_APPROVE_ONBOARDING",
				fmt.Sprintf("Force approved merchant application with missing docs: %s. Reason: %s", strings.Join(missing, ", "), strings.TrimSpace(reason)),
				"merchant_onboarding", app.ID.String(), "FORCE_APPROVED", "bg-amber-100 text-amber-800 border-amber-300").Error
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
