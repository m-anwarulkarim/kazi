// service_onboarding.go handles merchant onboarding applications, document uploads, validation, and admin review.
package restaurant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/shared/kyc"
	"github.com/kazi/delivery-platform/internal/shared/storageurl"
)

// ── Onboarding ──────────────────────────────────────────────────────

func (s *restaurantService) CheckMerchantAvailability(ctx context.Context, userID uuid.UUID, phone, tradeLicense, nid string) (*MerchantAvailabilityResponse, error) {
	resp := &MerchantAvailabilityResponse{}
	if s.db == nil {
		return resp, nil
	}

	phone = strings.TrimSpace(phone)
	if phone != "" {
		cleanPhone := normalizeBDPhone(phone)
		var normPhone, altPhone string
		if isValidBDMobile(cleanPhone) {
			normPhone = "+88" + cleanPhone
			altPhone = cleanPhone
		} else if intl, ok := normalizeInternationalPhone(phone); ok {
			normPhone = intl
			altPhone = intl
		}
		if normPhone != "" {
			var count int64
			_ = s.db.WithContext(ctx).Raw(`
				SELECT count(1) FROM (
					SELECT 1 FROM merchants WHERE (phone = ? OR phone = ?) AND user_id != ?
					UNION ALL
					SELECT 1 FROM merchant_onboarding_applications 
					WHERE (store_phone = ? OR store_phone = ?) AND user_id != ? AND status NOT IN ('rejected')
				) t
			`, normPhone, altPhone, userID, normPhone, altPhone, userID).Scan(&count).Error
			if count > 0 {
				resp.PhoneTaken = true
				resp.PhoneMessage = "This phone number is already registered to another store"
			}
		}
	}

	tradeLicense = strings.TrimSpace(tradeLicense)
	if tradeLicense != "" {
		var count int64
		_ = s.db.WithContext(ctx).Raw(`
			SELECT count(1) FROM (
				SELECT 1 FROM merchants WHERE tax_id = ? AND user_id != ?
				UNION ALL
				SELECT 1 FROM merchant_onboarding_applications 
				WHERE trade_license = ? AND user_id != ? AND status NOT IN ('rejected')
			) t
		`, tradeLicense, userID, tradeLicense, userID).Scan(&count).Error
		if count > 0 {
			resp.TradeLicenseTaken = true
			resp.TradeLicenseMsg = "This trade license is already registered"
		}
	}

	nid = strings.TrimSpace(nid)
	if nid != "" {
		var count int64
		_ = s.db.WithContext(ctx).Raw(`
			SELECT count(1) FROM (
				SELECT 1 FROM merchant_onboarding_applications WHERE nid_number = ? AND user_id != ? AND status = 'approved'
				UNION ALL
				SELECT 1 FROM driver_onboarding_applications WHERE nid_number = ? AND user_id != ? AND status = 'approved'
				UNION ALL
				SELECT 1 FROM drivers WHERE nid_number = ? AND user_id != ? AND is_verified = true
			) t
		`, nid, userID, nid, userID, nid, userID).Scan(&count).Error
		if count > 0 {
			resp.NIDTaken = true
			resp.NIDMessage = "This NID is already registered to another approved partner"
		}
	}

	return resp, nil
}

type validatedMerchantInput struct {
	normPhone   string
	address     string
	lat, lng    float64
	countryCode string
}

func (s *restaurantService) validateMerchantOnboardingInput(ctx context.Context, userID uuid.UUID, req *SubmitMerchantOnboardingRequest) (*validatedMerchantInput, error) {
	cleanPhone := normalizeBDPhone(req.StorePhone)
	var normPhone string
	if isValidBDMobile(cleanPhone) {
		normPhone = "+88" + cleanPhone
	} else if intl, ok := normalizeInternationalPhone(req.StorePhone); ok {
		normPhone = intl
	} else {
		return nil, restoFixUserErrCode(http.StatusBadRequest, "invalid_phone", "Enter a valid mobile number")
	}

	trimmedAddress := strings.TrimSpace(req.FullAddress)
	if trimmedAddress == "" {
		return nil, restoFixUserErrCode(http.StatusBadRequest, "address_required", "Store address is required")
	}

	if req.Latitude == nil || req.Longitude == nil {
		return nil, restoFixUserErrCode(http.StatusBadRequest, "invalid_coordinates", "Store coordinates are required")
	}
	lat := math.Round(*req.Latitude*1e6) / 1e6
	lng := math.Round(*req.Longitude*1e6) / 1e6
	if math.IsNaN(lat) || math.IsInf(lat, 0) || math.IsNaN(lng) || math.IsInf(lng, 0) ||
		lat < -90.0 || lat > 90.0 || lng < -180.0 || lng > 180.0 {
		return nil, restoFixUserErrCode(http.StatusBadRequest, "invalid_coordinates", "Coordinates must be valid Earth coordinates (lat -90 to 90, lng -180 to 180)")
	}

	if s.db != nil {
		var phoneCount int64
		_ = s.db.WithContext(ctx).Raw(`
			SELECT count(1) FROM (
				SELECT 1 FROM merchants WHERE (phone = ? OR phone = ?) AND user_id != ?
				UNION ALL
				SELECT 1 FROM merchant_onboarding_applications
				WHERE (store_phone = ? OR store_phone = ?) AND user_id != ? AND status NOT IN ('rejected')
			) t
		`, normPhone, cleanPhone, userID, normPhone, cleanPhone, userID).Scan(&phoneCount).Error
		if phoneCount > 0 {
			return nil, restoFixUserErrCode(http.StatusConflict, "phone_exists", "This store phone number is already registered to another merchant")
		}

		if trade := strings.TrimSpace(req.TradeLicense); trade != "" {
			var licenseCount int64
			_ = s.db.WithContext(ctx).Raw(`
				SELECT count(1) FROM (
					SELECT 1 FROM merchants WHERE tax_id = ? AND user_id != ?
					UNION ALL
					SELECT 1 FROM merchant_onboarding_applications
					WHERE trade_license = ? AND user_id != ? AND status NOT IN ('rejected')
				) t
			`, trade, userID, trade, userID).Scan(&licenseCount).Error
			if licenseCount > 0 {
				return nil, restoFixUserErrCode(http.StatusConflict, "trade_license_exists", "This trade license is already registered to another business")
			}
		}
	}

	return &validatedMerchantInput{
		normPhone:   normPhone,
		address:     trimmedAddress,
		lat:         lat,
		lng:         lng,
		countryCode: resolveMerchantCountryCode(req.CountryCode, normPhone),
	}, nil
}

func (s *restaurantService) SubmitMerchantOnboarding(ctx context.Context, userID uuid.UUID, req *SubmitMerchantOnboardingRequest) (*models.MerchantOnboardingApplication, error) {
	models.EnsureOnboardingAuditSchema(s.db)
	if existing, err := s.repo.GetMerchantOnboardingByUserID(ctx, userID); err == nil && existing != nil {
		if existing.Status == models.MerchantOnboardingPending ||
			existing.Status == models.MerchantOnboardingDocsUploaded ||
			existing.Status == models.MerchantOnboardingUnderReview ||
			existing.Status == models.MerchantOnboardingChangesRequested {
			return nil, restoFixUserErrCode(http.StatusConflict, "application_exists", "You already have an active merchant application")
		}
		if existing.Status == models.MerchantOnboardingApproved {
			return nil, restoFixUserErrCode(http.StatusConflict, "application_approved", "Your merchant application has already been approved")
		}
	}

	v, err := s.validateMerchantOnboardingInput(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	app := &models.MerchantOnboardingApplication{
		UserID:       userID,
		BusinessName: req.BusinessName,
		BusinessType: req.BusinessType,
		CountryCode:  v.countryCode,
		StorePhone:   &v.normPhone,
		FullAddress:  &v.address,
		PostalCode:   strPtrIfNotEmpty(req.PostalCode),
		StateCode:    strPtrIfNotEmpty(req.StateCode),
		Latitude:     &v.lat,
		Longitude:    &v.lng,
		Status:       models.MerchantOnboardingPending,
	}
	if req.TradeLicense != "" {
		app.TradeLicense = &req.TradeLicense
	}
	if req.TINNumber != "" {
		app.TINNumber = &req.TINNumber
	}
	if req.NIDNumber != "" {
		app.NIDNumber = &req.NIDNumber
	}
	if req.BankName != "" {
		app.BankName = &req.BankName
	}
	if req.BankAccount != "" {
		app.BankAccount = &req.BankAccount
	}
	if req.BankRouting != "" {
		app.BankRouting = &req.BankRouting
	}
	if len(req.ExtraFields) > 0 {
		if metaBytes, mErr := json.Marshal(req.ExtraFields); mErr == nil {
			app.Metadata = models.JSON(metaBytes)
		}
	}
	if req.MFSProvider != "" {
		app.MFSProvider = &req.MFSProvider
	}
	if req.MFSNumber != "" {
		app.MFSNumber = &req.MFSNumber
	}
	if req.LogoURL != "" {
		app.LogoURL = &req.LogoURL
	}
	if req.StorePhotoURL != "" {
		app.StorePhotoURL = &req.StorePhotoURL
	}

	if err := s.repo.CreateMerchantOnboarding(ctx, app); err != nil {
		return nil, err
	}
	if s.db != nil && s.db.Migrator().HasTable("user_active_roles") {
		_ = s.db.WithContext(ctx).Exec(`
			INSERT INTO user_active_roles (user_id, role, is_active, applied_at)
			VALUES (?, 'merchant', false, now())
			ON CONFLICT (user_id, role) DO NOTHING
		`, userID).Error
	}
	return app, nil
}

func ptrStrVal(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// UpdateMerchantOnboarding allows an applicant to edit their merchant application
// before approval (pending, documents_uploaded, under_review, changes_requested, or rejected).
func (s *restaurantService) UpdateMerchantOnboarding(ctx context.Context, userID uuid.UUID, req *SubmitMerchantOnboardingRequest) (*models.MerchantOnboardingApplication, error) {
	models.EnsureOnboardingAuditSchema(s.db)

	app, err := s.repo.GetMerchantOnboardingByUserID(ctx, userID)
	if err != nil || app == nil {
		return nil, restoFixUserErrCode(http.StatusNotFound, "no_application", "No merchant application found to update")
	}
	if app.Status == models.MerchantOnboardingApproved {
		return nil, restoFixUserErrCode(http.StatusConflict, "application_approved", "Approved applications cannot be edited here — use Store Settings")
	}

	v, err := s.validateMerchantOnboardingInput(ctx, userID, req)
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
	track("business_name", app.BusinessName, req.BusinessName)
	track("business_type", app.BusinessType, req.BusinessType)
	track("store_phone", ptrStrVal(app.StorePhone), v.normPhone)
	track("full_address", ptrStrVal(app.FullAddress), v.address)
	track("trade_license", ptrStrVal(app.TradeLicense), req.TradeLicense)
	track("tin_number", ptrStrVal(app.TINNumber), req.TINNumber)
	track("nid_number", ptrStrVal(app.NIDNumber), req.NIDNumber)
	track("bank_name", ptrStrVal(app.BankName), req.BankName)
	track("bank_account", ptrStrVal(app.BankAccount), req.BankAccount)
	track("bank_routing", ptrStrVal(app.BankRouting), req.BankRouting)
	track("mfs_provider", ptrStrVal(app.MFSProvider), req.MFSProvider)
	track("mfs_number", ptrStrVal(app.MFSNumber), req.MFSNumber)

	updates := map[string]interface{}{
		"business_name":  strings.TrimSpace(req.BusinessName),
		"business_type":  req.BusinessType,
		"country_code":   v.countryCode,
		"store_phone":    v.normPhone,
		"full_address":   v.address,
		"postal_code":    strPtrIfNotEmpty(req.PostalCode),
		"state_code":     strPtrIfNotEmpty(req.StateCode),
		"latitude":       v.lat,
		"longitude":      v.lng,
		"trade_license":  strPtrIfNotEmpty(req.TradeLicense),
		"tin_number":     strPtrIfNotEmpty(req.TINNumber),
		"nid_number":     strPtrIfNotEmpty(req.NIDNumber),
		"bank_name":      strPtrIfNotEmpty(req.BankName),
		"bank_account":   strPtrIfNotEmpty(req.BankAccount),
		"bank_routing":   strPtrIfNotEmpty(req.BankRouting),
		"mfs_provider":   strPtrIfNotEmpty(req.MFSProvider),
		"mfs_number":     strPtrIfNotEmpty(req.MFSNumber),
		"last_edited_by": userID,
		"last_edited_at": now,
		"updated_at":     now,
	}
	if req.LogoURL != "" {
		updates["logo_url"] = req.LogoURL
	}
	if req.StorePhotoURL != "" {
		updates["store_photo_url"] = req.StorePhotoURL
	}

	action := "edit"
	if app.Status == models.MerchantOnboardingRejected || app.Status == models.MerchantOnboardingChangesRequested {
		action = "resubmit"
		updates["correction_note"] = nil
		updates["rejection_reason"] = nil
		missing := computeMerchantMissingDocs(app.Status, app.Documents)
		if len(missing) == 0 {
			updates["status"] = models.MerchantOnboardingUnderReview
		} else {
			updates["status"] = models.MerchantOnboardingDocsUploaded
		}
	}

	if err := s.repo.UpdateMerchantOnboarding(ctx, app.ID, updates); err != nil {
		return nil, err
	}
	models.RecordOnboardingAudit(ctx, s.db, "merchant_app", app.ID, userID, "applicant", action, changes, "")
	return s.repo.GetMerchantOnboardingByUserID(ctx, userID)
}

func (s *restaurantService) GetMyOnboardingAuditLogs(ctx context.Context, userID uuid.UUID) ([]models.OnboardingAuditLog, error) {
	app, err := s.repo.GetMerchantOnboardingByUserID(ctx, userID)
	if err != nil || app == nil {
		return []models.OnboardingAuditLog{}, nil
	}
	return models.ListOnboardingAuditLogs(ctx, s.db, "merchant_app", app.ID)
}

func (s *restaurantService) UploadMerchantDoc(ctx context.Context, userID uuid.UUID, req *UploadMerchantDocRequest) error {
	app, err := s.repo.GetMerchantOnboardingByUserID(ctx, userID)
	if err != nil || app == nil {
		return restoFixUserErrCode(http.StatusNotFound, "no_application", "No pending application found")
	}
	if app.Status == models.MerchantOnboardingApproved {
		return restoFixUserErrCode(http.StatusConflict, "already_approved", "Application already approved")
	}
	if app.Status == models.MerchantOnboardingRejected {
		return restoFixUserErrCode(http.StatusBadRequest, "application_rejected", "Rejected application cannot accept documents — please submit a new application")
	}

	docCode := strings.ToLower(strings.TrimSpace(req.DocType))
	if !kyc.IsValidDocCode(docCode) {
		return restoFixUserErrCode(http.StatusBadRequest, "invalid_doc_type", "Invalid document type code")
	}

	var fileURL string
	if strings.TrimSpace(req.FileURL) != "" {
		validatedURL, vErr := storageurl.Validate(req.FileURL, s.storageBase)
		if vErr != nil {
			if errors.Is(vErr, storageurl.ErrRequired) {
				return restoFixUserErrCode(http.StatusBadRequest, "file_url_required", "File is required")
			}
			return restoFixUserErrCode(http.StatusBadRequest, "invalid_file_url", "The file must be uploaded through the app")
		}
		fileURL = validatedURL
	} else if strings.TrimSpace(req.DocumentNumber) == "" {
		return restoFixUserErrCode(http.StatusBadRequest, "file_url_required", "File or document number is required")
	}

	docs := make(map[string]string)
	if app.Documents != nil {
		_ = json.Unmarshal(app.Documents, &docs)
	}
	if fileURL != "" {
		docs[docCode] = fileURL
	}
	docJSON, _ := json.Marshal(docs)

	updates := map[string]interface{}{"documents": models.JSON(docJSON)}
	// Uploading never submits the application, and replacing a document after submission must
	// not pull it back out of review: only a still-pending application becomes documents_uploaded.
	if app.Status == models.MerchantOnboardingPending {
		updates["status"] = models.MerchantOnboardingDocsUploaded
	}
	if err := s.repo.UpdateMerchantOnboarding(ctx, app.ID, updates); err != nil {
		return err
	}
	// Persist structured KYC metadata (document_number, issued_at, expires_at) in merchant_kyc_documents
	if s.db != nil {
		_ = kyc.UpsertMerchantKYCDocuments(ctx, s.db, nil, &app.ID, []kyc.DocumentInput{{
			DocCode:        docCode,
			FileURL:        fileURL,
			DocumentNumber: strings.TrimSpace(req.DocumentNumber),
			IssuedAt:       strings.TrimSpace(req.IssuedAt),
			ExpiresAt:      strings.TrimSpace(req.ExpiresAt),
			Status:         "pending",
		}})
	}
	return nil
}

// SubmitMerchantOnboardingForReview moves a complete application to under_review.
// It is idempotent and refuses an application that still misses mandatory documents.
func (s *restaurantService) SubmitMerchantOnboardingForReview(ctx context.Context, userID uuid.UUID) (*models.MerchantOnboardingApplication, error) {
	app, err := s.repo.GetMerchantOnboardingByUserID(ctx, userID)
	if err != nil || app == nil {
		return nil, restoFixUserErrCode(http.StatusNotFound, "no_application", "No pending application found")
	}
	switch app.Status {
	case models.MerchantOnboardingApproved:
		return nil, restoFixUserErrCode(http.StatusConflict, "already_approved", "Application already approved")
	case models.MerchantOnboardingRejected:
		return nil, restoFixUserErrCode(http.StatusBadRequest, "application_rejected", "Rejected application cannot be submitted — please submit a new application")
	case models.MerchantOnboardingUnderReview:
		return app, nil
	}
	if missing := computeDynamicMerchantMissingDocs(ctx, s.db, app); len(missing) > 0 {
		return nil, restoFixUserErrData(http.StatusConflict, "documents_missing",
			"Upload all required documents before submitting",
			map[string]interface{}{"missing": missing})
	}
	if err := s.repo.UpdateMerchantOnboarding(ctx, app.ID, map[string]interface{}{
		"status":          models.MerchantOnboardingUnderReview,
		"correction_note": nil,
		"updated_at":      time.Now().UTC(),
	}); err != nil {
		log.Printf("[restaurant] SubmitMerchantOnboardingForReview %s: %v", app.ID, err)
		return nil, restoFixUserErrCode(http.StatusInternalServerError, "submit_failed", "Could not submit your application. Please try again")
	}
	return s.repo.GetMerchantOnboardingByUserID(ctx, userID)
}

func (s *restaurantService) GetMyOnboardingStatus(ctx context.Context, userID uuid.UUID) (*models.MerchantOnboardingApplication, error) {
	return s.repo.GetMerchantOnboardingByUserID(ctx, userID)
}

func (s *restaurantService) ReviewMerchantOnboarding(ctx context.Context, reviewerID uuid.UUID, req *ReviewMerchantOnboardingRequest) error {
	appID, err := uuid.Parse(req.ApplicationID)
	if err != nil {
		return restoFixUserErrCode(http.StatusBadRequest, "invalid_application", "Invalid application ID")
	}

	app, err := s.repo.GetMerchantOnboardingByID(ctx, appID)
	if err != nil || app == nil {
		return restoFixUserErrCode(http.StatusNotFound, "application_not_found", "Application not found")
	}

	switch req.Action {
	case "approve":
		if app.Status == models.MerchantOnboardingApproved {
			return nil
		}
		if err := s.repo.ApproveMerchantOnboarding(ctx, appID, reviewerID, req.Force, req.Reason); err != nil {
			return err
		}
		if app.UserID != uuid.Nil {
			var approvedMerchantID uuid.UUID
			_ = s.db.WithContext(ctx).Raw(`SELECT id FROM merchants WHERE user_id = ? AND deleted_at IS NULL ORDER BY created_at DESC LIMIT 1`, app.UserID).Scan(&approvedMerchantID).Error
			if approvedMerchantID != uuid.Nil {
				_ = SyncMasterCategoriesForMerchant(ctx, s.db, approvedMerchantID)
			}
		}
		if s.rdb != nil && app.UserID != uuid.Nil {
			_ = s.rdb.Del(ctx, "auth:profile:"+app.UserID.String()).Err()
		}
		s.notifyMerchantApplicant(ctx, app.UserID, appID, "approved", "")
		if s.referral != nil {
			if err := s.referral.QualifyReferral(ctx, app.UserID, "merchant"); err != nil {
				log.Printf("[restaurant] referral qualification failed for merchant %s: %v", app.UserID, err)
			}
		}
		return nil

	case "under_review":
		if app.Status == models.MerchantOnboardingApproved {
			return restoFixUserErrCode(http.StatusConflict, "application_approved", "Approved application cannot be moved back to under_review")
		}
		now := time.Now().UTC()
		if err := s.repo.UpdateMerchantOnboarding(ctx, appID, map[string]interface{}{
			"status":      models.MerchantOnboardingUnderReview,
			"reviewer_id": reviewerID,
			"updated_at":  now,
		}); err != nil {
			return err
		}
		s.notifyMerchantApplicant(ctx, app.UserID, appID, "under_review", "")
		return nil

	case "request_changes":
		cleanNote := strings.TrimSpace(req.Reason)
		if cleanNote == "" {
			return restoFixUserErrCode(http.StatusBadRequest, "reason_required", "Correction note is required")
		}
		if app.Status == models.MerchantOnboardingApproved {
			return restoFixUserErrCode(http.StatusConflict, "application_approved", "Already approved application cannot be moved back for changes")
		}
		now := time.Now().UTC()
		if err := s.repo.UpdateMerchantOnboarding(ctx, appID, map[string]interface{}{
			"status":          models.MerchantOnboardingChangesRequested,
			"reviewer_id":     reviewerID,
			"correction_note": cleanNote,
			"updated_at":      now,
		}); err != nil {
			return err
		}
		models.RecordOnboardingAudit(ctx, s.db, "merchant_app", appID, reviewerID, "admin", "request_changes", nil, cleanNote)
		s.notifyMerchantApplicant(ctx, app.UserID, appID, "changes_requested", cleanNote)
		return nil

	case "reject":
		cleanReason := strings.TrimSpace(req.Reason)
		if cleanReason == "" {
			return restoFixUserErrCode(http.StatusBadRequest, "reason_required", "Rejection reason is required")
		}
		if app.Status == models.MerchantOnboardingApproved {
			return restoFixUserErrCode(http.StatusConflict, "application_approved", "Already approved application cannot be rejected")
		}
		now := time.Now().UTC()
		if err := s.repo.UpdateMerchantOnboarding(ctx, appID, map[string]interface{}{
			"status":           models.MerchantOnboardingRejected,
			"reviewer_id":      reviewerID,
			"rejection_reason": cleanReason,
			"reviewed_at":      now,
			"updated_at":       now,
		}); err != nil {
			return err
		}
		s.notifyMerchantApplicant(ctx, app.UserID, appID, "rejected", cleanReason)
		return nil

	default:
		return restoFixUserErrCode(http.StatusBadRequest, "invalid_action", "Invalid action")
	}
}

func (s *restaurantService) notifyMerchantApplicant(ctx context.Context, userID, appID uuid.UUID, status, rejectionReason string) {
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

	if s.notifSvc != nil {
		if _, err := s.notifSvc.SendNotification(ctx, req); err != nil {
			log.Printf("[restaurant] failed to send review notification: %v", err)
		}
		return
	}

	if s.db != nil {
		fallbackSvc := notification.NewNotificationService(notification.NewNotificationRepository(s.db), s.rdb)
		if _, err := fallbackSvc.SendNotification(ctx, req); err != nil {
			log.Printf("[restaurant] fallback failed to send review notification: %v", err)
		}
	}
}

// ── Analytics ───────────────────────────────────────────────────────
