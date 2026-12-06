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
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/shared/storageurl"
	"gorm.io/gorm"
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

	fileURL, err := storageurl.Validate(req.FileURL, s.storageBase)
	if err != nil {
		if errors.Is(err, storageurl.ErrRequired) {
			return restoFixUserErrCode(http.StatusBadRequest, "file_url_required", "File is required")
		}
		return restoFixUserErrCode(http.StatusBadRequest, "invalid_file_url", "The file must be uploaded through the app")
	}

	docs := make(map[string]string)
	if app.Documents != nil {
		_ = json.Unmarshal(app.Documents, &docs)
	}
	docs[req.DocType] = fileURL
	docJSON, _ := json.Marshal(docs)

	updates := map[string]interface{}{"documents": models.JSON(docJSON)}
	// Uploading never submits the application, and replacing a document after submission must
	// not pull it back out of review: only a still-pending application becomes documents_uploaded.
	if app.Status == models.MerchantOnboardingPending {
		updates["status"] = models.MerchantOnboardingDocsUploaded
	}
	return s.repo.UpdateMerchantOnboarding(ctx, app.ID, updates)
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
	if missing := computeMerchantMissingDocs(app.Status, app.Documents); len(missing) > 0 {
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

func (s *restaurantService) GetMerchantAnalytics(ctx context.Context, merchantID uuid.UUID, days int) (*AnalyticsSummary, error) {
	if days <= 0 {
		days = 30
	}
	return s.repo.GetAnalyticsSummary(ctx, merchantID, days)
}

func (s *restaurantService) GetMerchantTopItems(ctx context.Context, merchantID uuid.UUID, days, limit int) ([]TopSellingItem, error) {
	if days <= 0 {
		days = 30
	}
	if limit <= 0 {
		limit = 10
	}
	return s.repo.GetTopSellingItems(ctx, merchantID, days, limit)
}

func (s *restaurantService) GetMerchantRevenueChart(ctx context.Context, merchantID uuid.UUID, days int) ([]RevenueChartPoint, error) {
	if days <= 0 {
		days = 30
	}
	return s.repo.GetRevenueChart(ctx, merchantID, days)
}

func (s *restaurantService) GetMerchantPeakHours(ctx context.Context, merchantID uuid.UUID, days int) ([]PeakHourData, error) {
	if days <= 0 {
		days = 30
	}
	return s.repo.GetPeakHours(ctx, merchantID, days)
}

// ── Payouts ─────────────────────────────────────────────────────────

const (
	minMerchantPayoutAmount      int64   = 5000     // 50 BDT equivalent in minor units
	maxDailyMerchantPayoutAmount int64   = 10000000 // ৳1,00,000 daily limit in paisa
	maxPendingMerchantPayouts    int64   = 5
	merchantMFSFeePercent        float64 = 1.5
)

func bstMonthAndDayBounds(nowUTC time.Time) (time.Time, time.Time) {
	dhakaLoc := time.FixedZone("Asia/Dhaka", 6*3600)
	nowLocal := nowUTC.In(dhakaLoc)
	monthStart := time.Date(nowLocal.Year(), nowLocal.Month(), 1, 0, 0, 0, 0, dhakaLoc).UTC()
	todayStart := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, dhakaLoc).UTC()
	return monthStart, todayStart
}

var bnDigits = map[rune]rune{
	'০': '0', '১': '1', '২': '2', '৩': '3', '৪': '4',
	'৫': '5', '৬': '6', '৭': '7', '৮': '8', '৯': '9',
}

func normalizeBDPhone(raw string) string {
	var sb strings.Builder
	for _, r := range raw {
		if d, ok := bnDigits[r]; ok {
			sb.WriteRune(d)
		} else {
			sb.WriteRune(r)
		}
	}
	s := strings.TrimSpace(sb.String())
	s = strings.NewReplacer(" ", "", "-", "", "\t", "", "(", "", ")", "", ".", "").Replace(s)
	s = strings.TrimPrefix(s, "+")
	if strings.HasPrefix(s, "8801") {
		s = s[2:]
	} else if strings.HasPrefix(s, "00880") {
		s = s[4:]
	}
	return s
}

func isAllDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isValidBDMobile(s string) bool {
	return len(s) == 11 && strings.HasPrefix(s, "01") && s[2] >= '3' && s[2] <= '9' && isAllDigits(s)
}

// normalizeInternationalPhone accepts any non-Bangladeshi E.164-shaped number
// (+<country code><7-14 digits>) so onboarding/contact phone fields aren't
// Bangladesh-only. Bangladeshi-specific payment accounts (bKash/Nagad/Rocket)
// deliberately keep using isValidBDMobile unchanged — those are BD-only wallets.
func normalizeInternationalPhone(raw string) (string, bool) {
	var sb strings.Builder
	for _, r := range raw {
		if d, ok := bnDigits[r]; ok {
			sb.WriteRune(d)
		} else {
			sb.WriteRune(r)
		}
	}
	s := strings.NewReplacer(" ", "", "-", "", "\t", "", "(", "", ")", "", ".", "").Replace(strings.TrimSpace(sb.String()))
	if !strings.HasPrefix(s, "+") {
		return "", false
	}
	digits := s[1:]
	if len(digits) < 8 || len(digits) > 15 || digits[0] < '1' || digits[0] > '9' || !isAllDigits(digits) {
		return "", false
	}
	return "+" + digits, true
}

func resolveMerchantCountryCode(reqCountry, normPhone string) string {
	c := strings.ToUpper(strings.TrimSpace(reqCountry))
	switch c {
	case "UK", "GBR":
		return "GB"
	case "USA":
		return "US"
	case "BGD":
		return "BD"
	case "BD", "GB", "US":
		return c
	}
	switch {
	case strings.HasPrefix(normPhone, "+44"):
		return "GB"
	case strings.HasPrefix(normPhone, "+1"):
		return "US"
	default:
		return "BD"
	}
}

func isValidRocket(s string) bool {
	return (len(s) == 11 || len(s) == 12) && strings.HasPrefix(s, "01") && s[2] >= '3' && s[2] <= '9' && isAllDigits(s)
}

func strPtrIfNotEmpty(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	v := strings.TrimSpace(s)
	return &v
}

func parseSavedMerchantPayoutAccount(raw models.JSON) *MerchantPayoutAccount {
	if len(raw) == 0 {
		return nil
	}
	var acc MerchantPayoutAccount
	if err := json.Unmarshal([]byte(raw), &acc); err != nil {
		return nil
	}
	// Backfill from legacy onboarding bank_account keys if present
	if acc.BankAccountNumber == "" || (acc.BkashNumber == "" && acc.NagadNumber == "" && acc.RocketNumber == "") {
		var legacy struct {
			Account     string `json:"account"`
			Routing     string `json:"routing"`
			MFSProvider string `json:"mfs_provider"`
			MFSNumber   string `json:"mfs_number"`
		}
		if err := json.Unmarshal([]byte(raw), &legacy); err == nil {
			if acc.BankAccountNumber == "" && strings.TrimSpace(legacy.Account) != "" {
				acc.BankAccountNumber = strings.TrimSpace(legacy.Account)
			}
			if acc.RoutingNumber == "" && strings.TrimSpace(legacy.Routing) != "" {
				acc.RoutingNumber = strings.TrimSpace(legacy.Routing)
			}
			if num := normalizeBDPhone(legacy.MFSNumber); num != "" {
				switch strings.ToLower(strings.TrimSpace(legacy.MFSProvider)) {
				case "bkash":
					if acc.BkashNumber == "" {
						acc.BkashNumber = num
					}
				case "nagad":
					if acc.NagadNumber == "" {
						acc.NagadNumber = num
					}
				case "rocket":
					if acc.RocketNumber == "" {
						acc.RocketNumber = num
					}
				}
			}
		}
	}

	if acc.DefaultMethod == "" &&
		acc.BkashNumber == "" &&
		acc.NagadNumber == "" &&
		acc.RocketNumber == "" &&
		acc.BankName == "" &&
		acc.BankBranch == "" &&
		acc.BankAccountNumber == "" &&
		acc.BankAccountName == "" &&
		acc.RoutingNumber == "" {
		return nil
	}
	return &acc
}

func (s *restaurantService) RequestPayout(ctx context.Context, merchantID uuid.UUID, req *RequestPayoutRequest) (*models.MerchantPayout, error) {
	if req == nil {
		return nil, restoFixUserErr("Invalid payout request")
	}

	var payout *models.MerchantPayout
	var merchantUserID uuid.UUID
	replay := false
	var idemPtr *string
	if k := strings.TrimSpace(req.IdempotencyKey); k != "" {
		if len(k) > 100 {
			k = k[:100]
		}
		idemPtr = &k
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Lock the merchant row to prevent concurrent double-spend
		var merchant struct {
			ID           uuid.UUID   `gorm:"column:id"`
			UserID       uuid.UUID   `gorm:"column:user_id"`
			BusinessName string      `gorm:"column:business_name"`
			Status       string      `gorm:"column:status"`
			BankAccount  models.JSON `gorm:"column:bank_account"`
		}
		if err := tx.Raw(`
			SELECT id, user_id, business_name, status, bank_account
			FROM merchants
			WHERE id = ?
			FOR UPDATE`, merchantID).Scan(&merchant).Error; err != nil {
			return err
		}
		if merchant.ID == uuid.Nil {
			return restoFixUserErr("Merchant profile not found")
		}
		merchantUserID = merchant.UserID

		if idemPtr != nil {
			var prior models.MerchantPayout
			if err := tx.Where("merchant_id = ? AND idempotency_key = ?", merchantID, *idemPtr).Limit(1).Find(&prior).Error; err != nil {
				return err
			}
			if prior.ID != uuid.Nil {
				prior.Replayed = true
				payout = &prior
				replay = true
				return nil
			}
		}

		// 2. Reject suspended or closed stores
		if merchant.Status == StoreStatusSuspended || merchant.Status == StoreStatusClosed {
			return restoFixUserErr("Payouts cannot be requested while your store is suspended or closed")
		}

		// 3. Minimum payout check
		if req.Amount < minMerchantPayoutAmount {
			return restoFixUserErr("Minimum payout is ৳50 | সর্বনিম্ন পেআউট ৳৫০")
		}

		// 4. Method & per-method account validation
		method := strings.ToLower(strings.TrimSpace(req.Method))
		var acctNum string
		var acctName string
		rawBankName := strings.TrimSpace(req.BankName)
		rawAcctName := strings.TrimSpace(req.AccountName)

		switch method {
		case models.PayoutMethodBkash, models.PayoutMethodNagad:
			acctNum = normalizeBDPhone(req.AccountNumber)
			if !isValidBDMobile(acctNum) {
				return restoFixUserErr("Enter a valid 11-digit Bangladeshi mobile number (e.g. 017XXXXXXXX)")
			}
			acctName = rawAcctName

		case models.PayoutMethodRocket:
			acctNum = normalizeBDPhone(req.AccountNumber)
			if !isValidRocket(acctNum) {
				return restoFixUserErr("Enter a valid 11 or 12 digit Rocket number")
			}
			acctName = rawAcctName

		case models.PayoutMethodBank:
			acctNum = strings.TrimSpace(req.AccountNumber)
			if len(acctNum) < 6 {
				return restoFixUserErr("Enter a valid bank account number (at least 6 characters)")
			}
			if rawAcctName == "" {
				return restoFixUserErr("Account holder name is required for bank payouts")
			}
			acctName = rawAcctName
			if rawBankName != "" && !strings.Contains(strings.ToLower(acctName), strings.ToLower(rawBankName)) {
				acctName = fmt.Sprintf("%s (%s)", acctName, rawBankName)
			}

		case models.PayoutMethodWallet:
			var userInfo struct {
				Phone    string `gorm:"column:phone"`
				FullName string `gorm:"column:full_name"`
			}
			_ = tx.Raw(`SELECT COALESCE(phone, '') AS phone, COALESCE(full_name, '') AS full_name FROM users WHERE id = ?`, merchant.UserID).Scan(&userInfo).Error
			acctNum = strings.TrimSpace(req.AccountNumber)
			if acctNum == "" {
				acctNum = strings.TrimSpace(userInfo.Phone)
			}
			if acctNum == "" {
				acctNum = "KAZI-WALLET"
			}
			acctName = rawAcctName
			if acctName == "" {
				acctName = strings.TrimSpace(userInfo.FullName)
			}
			if acctName == "" {
				acctName = strings.TrimSpace(merchant.BusinessName)
			}

		default:
			return restoFixUserErr("Invalid payout method")
		}

		cfg := finance.LoadConfig(ctx, s.db)
		if pe := finance.CheckPayoutAccount(ctx, s.db, finance.KindMerchant, merchantID, method, acctNum, cfg, time.Now().UTC()); pe != nil {
			return pe
		}

		// 5. Pending/today payouts inside the locked transaction; balances come from the settlement ledger
		var pendingStats struct {
			Sum   int64 `gorm:"column:sum"`
			Count int64 `gorm:"column:cnt"`
		}
		if err := tx.Raw(`
			SELECT COALESCE(SUM(amount), 0)::bigint AS sum, COUNT(*)::bigint AS cnt
			FROM merchant_payouts
			WHERE merchant_id = ? AND status IN ('pending', 'processing', 'awaiting_second_approval')`, merchantID).Scan(&pendingStats).Error; err != nil {
			return err
		}

		now := time.Now().UTC()
		_, todayStartUTC := bstMonthAndDayBounds(now)
		var todayAmount int64
		if err := tx.Raw(`
			SELECT COALESCE(SUM(amount), 0)::bigint
			FROM merchant_payouts
			WHERE merchant_id = ? AND status IN ('pending', 'processing', 'awaiting_second_approval', 'completed') AND created_at >= ?`,
			merchantID, todayStartUTC).Scan(&todayAmount).Error; err != nil {
			return err
		}

		bals, bErr := finance.GetMerchantBalances(ctx, tx, merchantID, cfg, now)
		if bErr != nil {
			return bErr
		}

		// 6. Enforce balance, max pending count, and daily limit
		if block := finance.MerchantWithdrawalBlock(bals, req.Amount, method == models.PayoutMethodWallet); block != nil {
			return block
		}
		if method != models.PayoutMethodWallet && pendingStats.Count >= maxPendingMerchantPayouts {
			return restoFixUserErr("You can have at most 5 pending payout requests at a time")
		}
		if todayAmount+req.Amount > maxDailyMerchantPayoutAmount {
			return restoFixUserErr("The daily payout limit of ৳1,00,000 would be exceeded | দৈনিক সর্বোচ্চ ৳১,০০,০০০ পেআউট সীমা অতিক্রম করেছে")
		}

		// 7. Fee calculation: 0 for bank & wallet, 1.5% rounded for MFS (bKash, Nagad, Rocket)
		fee := int64(0)
		if method == models.PayoutMethodBkash || method == models.PayoutMethodNagad || method == models.PayoutMethodRocket {
			fee = int64(math.Round(float64(req.Amount) * (merchantMFSFeePercent / 100.0)))
		}

		// 8/9. Instant KAZI Wallet credit OR pending MFS/Bank payout
		if method == models.PayoutMethodWallet {
			var w models.Wallet
			if err := tx.Raw(`
				SELECT id, user_id, balance, currency, is_active, daily_limit, created_at, updated_at
				FROM wallets
				WHERE user_id = ?
				FOR UPDATE`, merchant.UserID).Scan(&w).Error; err != nil {
				return err
			}
			if w.ID == uuid.Nil {
				if err := tx.Exec(`
					INSERT INTO wallets (id, user_id, balance, currency, is_active, daily_limit, created_at, updated_at)
					VALUES (?, ?, 0, 'BDT', true, 50000000, ?, ?)
					ON CONFLICT (user_id) DO NOTHING`,
					uuid.New(), merchant.UserID, now, now,
				).Error; err != nil {
					return err
				}
				if err := tx.Raw(`
					SELECT id, user_id, balance, currency, is_active, daily_limit, created_at, updated_at
					FROM wallets
					WHERE user_id = ?
					FOR UPDATE`, merchant.UserID).Scan(&w).Error; err != nil {
					return err
				}
			}

			newBalance := w.Balance + req.Amount
			if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = ? WHERE id = ?`, newBalance, now, w.ID).Error; err != nil {
				return err
			}

			payoutID := uuid.New()
			refID := "KZW-" + strings.ToUpper(payoutID.String()[:8])
			payout = &models.MerchantPayout{
				ID:             payoutID,
				MerchantID:     merchantID,
				Amount:         req.Amount,
				Fee:            0,
				NetAmount:      req.Amount,
				Method:         method,
				AccountNumber:  strPtrIfNotEmpty(acctNum),
				AccountName:    strPtrIfNotEmpty(acctName),
				ReferenceID:    &refID,
				Status:         models.PayoutStatusCompleted,
				IdempotencyKey: idemPtr,
				SettledAt:      &now,
				CreatedAt:      now,
			}
			if err := tx.Create(payout).Error; err != nil {
				return err
			}

			refType := "merchant_payout"
			txDesc := "মার্চেন্ট পেআউট থেকে কাজী ওয়ালেটে ইনস্ট্যান্ট ট্রান্সফার"
			wtx := models.WalletTransaction{
				ID:            uuid.New(),
				WalletID:      w.ID,
				Type:          models.WalletTxPayout,
				Amount:        req.Amount,
				BalanceAfter:  newBalance,
				ReferenceType: &refType,
				ReferenceID:   &payout.ID,
				Description:   &txDesc,
				CreatedAt:     now,
			}
			if err := tx.Create(&wtx).Error; err != nil {
				return err
			}
		} else {
			payout = &models.MerchantPayout{
				ID:             uuid.New(),
				MerchantID:     merchantID,
				Amount:         req.Amount,
				Fee:            fee,
				NetAmount:      req.Amount - fee,
				Method:         method,
				AccountNumber:  strPtrIfNotEmpty(acctNum),
				AccountName:    strPtrIfNotEmpty(acctName),
				Status:         models.PayoutStatusPending,
				IdempotencyKey: idemPtr,
				CreatedAt:      now,
			}
			if err := tx.Create(payout).Error; err != nil {
				return err
			}
		}

		if err := finance.PostPayoutHold(ctx, tx, finance.KindMerchant, merchantID, payout.ID, payout.Amount); err != nil {
			return err
		}
		if payout.Status == models.PayoutStatusCompleted {
			if err := finance.PostPayoutComplete(ctx, tx, finance.KindMerchant, merchantID, payout.ID, payout.Amount, payout.Fee); err != nil {
				return err
			}
		}

		// 10. Save/merge payout account into merchants.bank_account JSONB if requested
		if req.SaveAccount && method != models.PayoutMethodWallet {
			saved := MerchantPayoutAccount{}
			if existing := parseSavedMerchantPayoutAccount(merchant.BankAccount); existing != nil {
				saved = *existing
			}
			saved.DefaultMethod = method
			switch method {
			case models.PayoutMethodBkash:
				saved.BkashNumber = acctNum
			case models.PayoutMethodNagad:
				saved.NagadNumber = acctNum
			case models.PayoutMethodRocket:
				saved.RocketNumber = acctNum
			case models.PayoutMethodBank:
				saved.BankAccountNumber = acctNum
				saved.BankAccountName = rawAcctName
				if rawBankName != "" {
					saved.BankName = rawBankName
				}
			}
			if b, mErr := json.Marshal(saved); mErr == nil {
				_ = tx.Exec(`UPDATE merchants SET bank_account = ?::jsonb, updated_at = ? WHERE id = ?`, string(b), now, merchantID).Error
			}
		}

		return nil
	})
	if err != nil {
		if idemPtr != nil && strings.Contains(err.Error(), "uq_merchant_payout_idem") {
			var prior models.MerchantPayout
			if fErr := s.db.WithContext(ctx).Where("merchant_id = ? AND idempotency_key = ?", merchantID, *idemPtr).Limit(1).Find(&prior).Error; fErr == nil && prior.ID != uuid.Nil {
				prior.Replayed = true
				return &prior, nil
			}
		}
		return nil, err
	}

	// Best-effort post-commit merchant notification
	if merchantUserID != uuid.Nil && payout != nil && s.db != nil && !replay {
		notifType := "payout_requested"
		title := "পেআউট অনুরোধ গৃহীত হয়েছে"
		body := fmt.Sprintf("আপনার ৳%.2f (%s) পেআউট অনুরোধ জমা হয়েছে। অনুমোদনের পর আপনার অ্যাকাউন্টে পাঠানো হবে।",
			float64(payout.Amount)/100.0, strings.ToUpper(payout.Method))
		refStr := ""
		if payout.ReferenceID != nil {
			refStr = *payout.ReferenceID
		}
		if payout.Status == models.PayoutStatusCompleted {
			notifType = "payout_completed"
			title = "ওয়ালেটে টাকা জমা হয়েছে"
			body = fmt.Sprintf("আপনার ৳%.2f মার্চেন্ট আয় কাজী ওয়ালেটে তাৎক্ষণিকভাবে জমা হয়েছে। রেফারেন্স: %s",
				float64(payout.Amount)/100.0, refStr)
		}
		dataBytes, _ := json.Marshal(map[string]interface{}{
			"payout_id":    payout.ID.String(),
			"merchant_id":  merchantID.String(),
			"amount":       payout.Amount,
			"net_amount":   payout.NetAmount,
			"fee":          payout.Fee,
			"method":       payout.Method,
			"status":       payout.Status,
			"reference_id": refStr,
		})
		_ = s.db.WithContext(ctx).Exec(`
			INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, sent_at, created_at)
			VALUES (gen_random_uuid(), ?, ?, ?, ?, ?::jsonb, 'in_app', false, now(), now())`,
			merchantUserID, notifType, title, body, string(dataBytes),
		).Error
	}

	return payout, nil
}

func (s *restaurantService) CancelPayout(ctx context.Context, merchantID, payoutID uuid.UUID) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row struct {
			ID     uuid.UUID `gorm:"column:id"`
			Status string    `gorm:"column:status"`
		}
		if err := tx.Raw(`
			SELECT id, status
			FROM merchant_payouts
			WHERE id = ? AND merchant_id = ?
			FOR UPDATE`, payoutID, merchantID).Scan(&row).Error; err != nil {
			return err
		}
		if row.ID == uuid.Nil {
			return restoFixUserErr("Payout request not found")
		}
		if row.Status != models.PayoutStatusPending {
			return restoFixUserErr("Only pending payout requests can be cancelled")
		}
		now := time.Now().UTC()
		if err := tx.Exec(`
			UPDATE merchant_payouts
			SET status = ?, failure_reason = ?, settled_at = ?
			WHERE id = ? AND merchant_id = ? AND status = ?`,
			models.PayoutStatusCancelled, "মার্চেন্ট নিজে বাতিল করেছেন", now, payoutID, merchantID, models.PayoutStatusPending,
		).Error; err != nil {
			return err
		}
		return finance.PostPayoutRelease(ctx, tx, finance.KindMerchant, merchantID, payoutID, "cancelled by merchant")
	})
}

func (s *restaurantService) GetMerchantStatement(ctx context.Context, merchantID uuid.UUID, from, to time.Time) (*finance.MerchantStatement, error) {
	return finance.GetMerchantStatement(ctx, s.db, merchantID, from, to)
}

func (s *restaurantService) GetMerchantPayoutSummary(ctx context.Context, merchantID uuid.UUID) (*PayoutSummary, error) {
	return s.repo.GetPayoutSummary(ctx, merchantID)
}

func (s *restaurantService) GetMerchantPayoutHistory(ctx context.Context, merchantID uuid.UUID, statusFilter string, limit int) ([]models.MerchantPayout, error) {
	return s.repo.GetMerchantPayoutHistory(ctx, merchantID, statusFilter, limit)
}

func (s *restaurantService) GetMerchantCommissionHistory(ctx context.Context, merchantID uuid.UUID, limit int) ([]MerchantCommissionEntry, error) {
	return s.repo.GetCommissionHistory(ctx, merchantID, limit)
}

func (s *restaurantService) GetPayoutAccounts(ctx context.Context, merchantID uuid.UUID) (*MerchantPayoutAccount, error) {
	var m struct {
		BankAccount models.JSON `gorm:"column:bank_account"`
	}
	if err := s.db.WithContext(ctx).Raw(`SELECT bank_account FROM merchants WHERE id = ?`, merchantID).Scan(&m).Error; err != nil {
		return nil, err
	}
	acc := parseSavedMerchantPayoutAccount(m.BankAccount)
	if acc == nil {
		return &MerchantPayoutAccount{}, nil
	}
	return acc, nil
}

func (s *restaurantService) UpdatePayoutAccounts(ctx context.Context, merchantID uuid.UUID, req *MerchantPayoutAccount) (*MerchantPayoutAccount, error) {
	if req == nil {
		return nil, restoFixUserErr("Invalid payout account details")
	}

	cleaned := MerchantPayoutAccount{
		DefaultMethod:     strings.ToLower(strings.TrimSpace(req.DefaultMethod)),
		BankName:          strings.TrimSpace(req.BankName),
		BankBranch:        strings.TrimSpace(req.BankBranch),
		BankAccountNumber: strings.TrimSpace(req.BankAccountNumber),
		BankAccountName:   strings.TrimSpace(req.BankAccountName),
		RoutingNumber:     strings.TrimSpace(req.RoutingNumber),
	}

	if cleaned.DefaultMethod != "" {
		switch cleaned.DefaultMethod {
		case models.PayoutMethodBkash, models.PayoutMethodNagad, models.PayoutMethodRocket, models.PayoutMethodBank, models.PayoutMethodWallet:
		default:
			return nil, restoFixUserErr("Invalid default payout method")
		}
	}

	if strings.TrimSpace(req.BkashNumber) != "" {
		n := normalizeBDPhone(req.BkashNumber)
		if !isValidBDMobile(n) {
			return nil, restoFixUserErr("Enter a valid 11-digit bKash number (e.g. 017XXXXXXXX)")
		}
		cleaned.BkashNumber = n
	}

	if strings.TrimSpace(req.NagadNumber) != "" {
		n := normalizeBDPhone(req.NagadNumber)
		if !isValidBDMobile(n) {
			return nil, restoFixUserErr("Enter a valid 11-digit Nagad number (e.g. 017XXXXXXXX)")
		}
		cleaned.NagadNumber = n
	}

	if strings.TrimSpace(req.RocketNumber) != "" {
		n := normalizeBDPhone(req.RocketNumber)
		if !isValidRocket(n) {
			return nil, restoFixUserErr("Enter a valid 11 or 12 digit Rocket number")
		}
		cleaned.RocketNumber = n
	}

	if cleaned.BankAccountNumber != "" && len(cleaned.BankAccountNumber) < 6 {
		return nil, restoFixUserErr("Enter a valid bank account number (at least 6 characters)")
	}

	b, err := json.Marshal(cleaned)
	if err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Exec(`
		UPDATE merchants
		SET bank_account = ?::jsonb, updated_at = now()
		WHERE id = ?`, string(b), merchantID).Error; err != nil {
		return nil, err
	}
	return &cleaned, nil
}

// ── Inventory ───────────────────────────────────────────────────────

func (s *restaurantService) UpdateStock(ctx context.Context, merchantID uuid.UUID, req *UpdateStockRequest) (*UpdateStockResponse, error) {
	res, err := s.repo.UpdateProductStockAtomic(ctx, merchantID, req)
	if err != nil {
		return nil, err
	}
	s.invalidateMenuCache(ctx, merchantID)
	return res, nil
}

func (s *restaurantService) GetStockAlerts(ctx context.Context, merchantID uuid.UUID) ([]StockAlert, error) {
	return s.repo.GetStockAlerts(ctx, merchantID)
}

func (s *restaurantService) GetStockLogs(ctx context.Context, merchantID, productID uuid.UUID, limit int) ([]models.MerchantStockLog, error) {
	return s.repo.GetStockLogs(ctx, merchantID, productID, limit)
}

func (s *restaurantService) GetInventoryItems(ctx context.Context, merchantID uuid.UUID) (*InventoryOverviewResponse, error) {
	return s.repo.GetInventoryOverview(ctx, merchantID)
}

func (s *restaurantService) UpdateLowStockThreshold(ctx context.Context, merchantID uuid.UUID, threshold int) error {
	if threshold < 1 || threshold > 1000 {
		return fmt.Errorf("%w: low_stock_threshold must be between 1 and 1000", ErrInvalidStockRequest)
	}
	return s.repo.UpdateLowStockThreshold(ctx, merchantID, threshold)
}

// ── KDS ─────────────────────────────────────────────────────────────

func (s *restaurantService) GetKDSOrders(ctx context.Context, merchantID uuid.UUID) ([]KDSOrder, error) {
	return s.repo.GetKDSOrders(ctx, merchantID)
}

func (s *restaurantService) UpdateOrderPrepTime(ctx context.Context, merchantID, orderID uuid.UUID, prepMin int) error {
	if prepMin < 1 || prepMin > 240 {
		return restoFixUserErrCode(http.StatusBadRequest, "invalid_prep_time", "Prep time must be between 1 and 240 minutes")
	}
	res := s.db.WithContext(ctx).Exec(
		`UPDATE orders SET estimated_prep_time = ?, updated_at = now()
		 WHERE id = ? AND merchant_id = ? AND status NOT IN ('delivered', 'cancelled', 'refunded')`,
		prepMin, orderID, merchantID,
	)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return restoFixUserErr("Order not found for this restaurant, or it is already finished")
	}
	return nil
}

// ── Staff ───────────────────────────────────────────────────────────

func (s *restaurantService) AddStaff(ctx context.Context, merchantID uuid.UUID, req *AddStaffRequest) (*models.MerchantStaff, error) {
	identifier := strings.TrimSpace(req.UserID)
	var uid uuid.UUID

	if parsed, err := uuid.Parse(identifier); err == nil {
		var u models.User
		if err := s.db.WithContext(ctx).Select("id").First(&u, "id = ?", parsed).Error; err != nil {
			return nil, restoFixUserErrCode(http.StatusNotFound, "user_not_found", "User not found")
		}
		uid = u.ID
	} else {
		var u models.User
		// Allow lookup by email or phone number (with or without +88 prefix)
		cleanPhone := strings.TrimPrefix(identifier, "+88")
		if err := s.db.WithContext(ctx).Select("id").
			Where("LOWER(email) = LOWER(?) OR phone = ? OR phone = ? OR phone = ?", identifier, identifier, cleanPhone, "+88"+cleanPhone).
			First(&u).Error; err != nil {
			return nil, restoFixUserErrCode(http.StatusNotFound, "user_not_found", "No user found. Use a registered phone, email or user ID")
		}
		uid = u.ID
	}

	permsJSON, _ := json.Marshal(req.Permissions)
	staff := &models.MerchantStaff{
		MerchantID:  merchantID,
		UserID:      uid,
		Role:        req.Role,
		Permissions: permsJSON,
		IsActive:    true,
	}
	if err := s.repo.AddStaff(ctx, staff); err != nil {
		return nil, err
	}
	return staff, nil
}

func (s *restaurantService) GetStaff(ctx context.Context, merchantID uuid.UUID) ([]models.MerchantStaff, error) {
	return s.repo.GetStaffByMerchant(ctx, merchantID)
}

func (s *restaurantService) UpdateStaffMember(ctx context.Context, staffID uuid.UUID, req *UpdateStaffRequest) error {
	updates := make(map[string]interface{})
	if req.Role != "" {
		updates["role"] = req.Role
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.Permissions != nil {
		permsJSON, _ := json.Marshal(req.Permissions)
		updates["permissions"] = permsJSON
	}
	if len(updates) == 0 {
		return nil
	}
	return s.repo.UpdateStaff(ctx, staffID, updates)
}

func (s *restaurantService) RemoveStaff(ctx context.Context, staffID uuid.UUID) error {
	return s.repo.RemoveStaff(ctx, staffID)
}

// ── Promotions ──────────────────────────────────────────────────────

func (s *restaurantService) CreatePromotion(ctx context.Context, merchantID uuid.UUID, req *CreatePromotionRequest) (*models.MerchantPromotion, error) {
	promo := &models.MerchantPromotion{
		MerchantID:    merchantID,
		Title:         req.Title,
		PromoType:     req.PromoType,
		DiscountValue: req.DiscountValue,
		MinOrder:      req.MinOrder,
		MaxDiscount:   req.MaxDiscount,
		UsageLimit:    req.UsageLimit,
		AppliesTo:     req.AppliesTo,
		StartsAt:      req.StartsAt,
		EndsAt:        req.EndsAt,
		IsActive:      true,
	}
	if promo.AppliesTo == "" {
		promo.AppliesTo = "all"
	}
	if err := s.repo.CreatePromotion(ctx, promo); err != nil {
		return nil, err
	}
	return promo, nil
}

func (s *restaurantService) GetPromotions(ctx context.Context, merchantID uuid.UUID) ([]models.MerchantPromotion, error) {
	return s.repo.GetPromotionsByMerchant(ctx, merchantID)
}

func (s *restaurantService) GetPromotion(ctx context.Context, merchantID, promoID uuid.UUID) (*models.MerchantPromotion, error) {
	return s.repo.GetPromotionByID(ctx, merchantID, promoID)
}

func (s *restaurantService) UpdatePromotion(ctx context.Context, merchantID, promoID uuid.UUID, req *CreatePromotionRequest) (*models.MerchantPromotion, error) {
	updates := map[string]interface{}{
		"title":          req.Title,
		"promo_type":     req.PromoType,
		"discount_value": req.DiscountValue,
		"min_order":      req.MinOrder,
		"max_discount":   req.MaxDiscount,
		"usage_limit":    req.UsageLimit,
		"applies_to":     req.AppliesTo,
		"starts_at":      req.StartsAt,
		"ends_at":        req.EndsAt,
	}
	if req.AppliesTo == "" {
		updates["applies_to"] = "all"
	}
	if err := s.repo.UpdatePromotion(ctx, promoID, updates); err != nil {
		return nil, err
	}
	return s.repo.GetPromotionByID(ctx, merchantID, promoID)
}

func (s *restaurantService) TogglePromotion(ctx context.Context, promoID uuid.UUID, active bool) error {
	return s.repo.UpdatePromotion(ctx, promoID, map[string]interface{}{"is_active": active})
}

func (s *restaurantService) DeletePromotion(ctx context.Context, promoID uuid.UUID) error {
	return s.repo.DeletePromotion(ctx, promoID)
}

// ── Reviews ─────────────────────────────────────────────────────────

func (s *restaurantService) GetMerchantReviews(ctx context.Context, merchantID uuid.UUID, limit, offset int) ([]ReviewWithResponse, error) {
	return s.repo.GetMerchantReviews(ctx, merchantID, limit, offset)
}

func (s *restaurantService) RespondToReview(ctx context.Context, merchantID, reviewID uuid.UUID, text string) error {
	resp := &models.MerchantReviewResponse{
		ReviewID:     reviewID,
		MerchantID:   merchantID,
		ResponseText: text,
	}
	err := s.repo.CreateReviewResponse(ctx, resp)
	if err != nil {
		return s.repo.UpdateReviewResponse(ctx, reviewID, text)
	}
	return nil
}

// ── Categories ──────────────────────────────────────────────────────

func (s *restaurantService) CreateMerchantCategory(ctx context.Context, merchantID uuid.UUID, req *CreateCategoryRequest) (*models.ProductCategory, error) {
	pol := resolveEffectiveMerchantCategoryPolicy(ctx, s.db, merchantID)
	if pol.EffectiveMode == "read_only" {
		return nil, restoFixUserErrCode(http.StatusForbidden, "category_read_only", "অ্যাডমিন পলিসি অনুযায়ী এই স্টোরে নতুন ক্যাটাগরি তৈরি করা বন্ধ রয়েছে। বিদ্যমান ক্যাটাগরিতে ডিশ যোগ করুন।")
	}
	isRoot := req.ParentID == nil || *req.ParentID == uuid.Nil
	if isRoot && !pol.CanCreateRoot {
		return nil, restoFixUserErrCode(http.StatusForbidden, "root_category_restricted", "রুট ক্যাটাগরি শুধুমাত্র অ্যাডমিন তৈরি করতে পারবেন। অনুগ্রহ করে একটি প্যারেন্ট রুট ক্যাটাগরি সিলেক্ট করে তার আন্ডারে সাব-ক্যাটাগরি তৈরি করুন।")
	}
	if !isRoot {
		if err := s.repo.ValidateCategoryOwnership(ctx, merchantID, *req.ParentID); err != nil {
			return nil, restoFixUserErrCode(http.StatusBadRequest, "invalid_parent", "নির্বাচিত প্যারেন্ট ক্যাটাগরিটি সঠিক নয়")
		}
	}
	slugBase := strings.TrimSpace(req.Slug)
	if slugBase == "" {
		slugBase = req.Name
	}
	slug := s.repo.EnsureUniqueCategorySlug(ctx, merchantID, slugBase, nil)

	cat := &models.ProductCategory{
		MerchantID:    merchantID,
		Name:          strings.TrimSpace(req.Name),
		SortOrder:     req.SortOrder,
		Slug:          &slug,
		IsActive:      true,
		CreatedByRole: "merchant",
	}
	if strings.TrimSpace(req.NameBn) != "" {
		nb := strings.TrimSpace(req.NameBn)
		cat.NameBn = &nb
	}
	if strings.TrimSpace(req.IconURL) != "" && pol.AllowIconUpload {
		ic := strings.TrimSpace(req.IconURL)
		cat.IconURL = &ic
	}
	if !isRoot {
		cat.ParentID = req.ParentID
	}
	if err := s.repo.CreateCategory(ctx, cat); err != nil {
		return nil, err
	}
	s.invalidateMenuCache(ctx, merchantID)
	return cat, nil
}

func (s *restaurantService) UpdateMerchantCategory(ctx context.Context, merchantID, catID uuid.UUID, req *UpdateCategoryRequest) error {
	pol := resolveEffectiveMerchantCategoryPolicy(ctx, s.db, merchantID)
	if pol.EffectiveMode == "read_only" {
		return restoFixUserErrCode(http.StatusForbidden, "category_read_only", "অ্যাডমিন পলিসি অনুযায়ী ক্যাটাগরি এডিট করা বর্তমানে বন্ধ রয়েছে।")
	}

	var existing models.ProductCategory
	if err := s.db.WithContext(ctx).Where("id = ? AND merchant_id = ?", catID, merchantID).First(&existing).Error; err != nil {
		return restoFixUserErrCode(http.StatusNotFound, "category_not_found", "ক্যাটাগরিটি পাওয়া যায়নি")
	}
	if isCategoryProtectedFromMerchant(&existing, pol) {
		return restoFixUserErrCode(http.StatusForbidden, "category_locked", "এই রুট ক্যাটাগরিটি অ্যাডমিন দ্বারা সুরক্ষিত — এটি এডিট করা যাবে না। তবে এর আন্ডারে আপনি সাব-ক্যাটাগরি যোগ করতে পারবেন।")
	}

	updates := make(map[string]interface{})
	if strings.TrimSpace(req.Name) != "" {
		updates["name"] = strings.TrimSpace(req.Name)
	}
	if req.NameBn != "" {
		updates["name_bn"] = strings.TrimSpace(req.NameBn)
	}
	if strings.TrimSpace(req.Slug) != "" {
		slug := s.repo.EnsureUniqueCategorySlug(ctx, merchantID, req.Slug, &catID)
		updates["slug"] = slug
	}
	if req.IconURL != nil && pol.AllowIconUpload {
		if strings.TrimSpace(*req.IconURL) == "" {
			updates["icon_url"] = nil
		} else {
			updates["icon_url"] = strings.TrimSpace(*req.IconURL)
		}
	}
	if req.ParentID != nil {
		if *req.ParentID == uuid.Nil {
			if !pol.CanCreateRoot {
				return restoFixUserErrCode(http.StatusForbidden, "root_category_restricted", "সাব-ক্যাটাগরিকে রুট লেভেলে নেওয়া যাবে না — একটি প্যারেন্ট ক্যাটাগরি নির্বাচন করুন।")
			}
			updates["parent_id"] = nil
		} else {
			if err := s.repo.ValidateCategoryOwnership(ctx, merchantID, *req.ParentID); err != nil {
				return restoFixUserErrCode(http.StatusBadRequest, "invalid_parent", "নির্বাচিত প্যারেন্ট ক্যাটাগরিটি সঠিক নয়")
			}
			if err := s.repo.CheckCircularRef(ctx, catID, *req.ParentID); err != nil {
				return restoFixUserErrCode(http.StatusBadRequest, "circular_parent", "একটি ক্যাটাগরিকে তার নিজের সাব-ক্যাটাগরির নিচে রাখা যাবে না")
			}
			updates["parent_id"] = *req.ParentID
		}
	}
	if req.SortOrder != nil {
		updates["sort_order"] = *req.SortOrder
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if len(updates) == 0 {
		return nil
	}
	if err := s.repo.UpdateCategory(ctx, merchantID, catID, updates); err != nil {
		return err
	}
	s.invalidateMenuCache(ctx, merchantID)
	return nil
}

func (s *restaurantService) DeleteMerchantCategory(ctx context.Context, merchantID, catID uuid.UUID) error {
	pol := resolveEffectiveMerchantCategoryPolicy(ctx, s.db, merchantID)
	if pol.EffectiveMode == "read_only" {
		return restoFixUserErrCode(http.StatusForbidden, "category_read_only", "অ্যাডমিন পলিসি অনুযায়ী ক্যাটাগরি মুছে ফেলা বন্ধ রয়েছে।")
	}
	var existing models.ProductCategory
	if err := s.db.WithContext(ctx).Where("id = ? AND merchant_id = ?", catID, merchantID).First(&existing).Error; err != nil {
		return restoFixUserErrCode(http.StatusNotFound, "category_not_found", "ক্যাটাগরিটি পাওয়া যায়নি")
	}
	if isCategoryProtectedFromMerchant(&existing, pol) {
		return restoFixUserErrCode(http.StatusForbidden, "category_locked", "অ্যাডমিন দ্বারা নির্ধারিত বা লক করা রুট ক্যাটাগরি মুছে ফেলা যাবে না।")
	}
	if err := s.repo.DeleteCategoryTree(ctx, merchantID, catID); err != nil {
		return err
	}
	s.invalidateMenuCache(ctx, merchantID)
	return nil
}

func (s *restaurantService) GetCategoryTree(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error) {
	return s.repo.GetCategoryTree(ctx, merchantID)
}

// ── Store Hours ─────────────────────────────────────────────────────

func (s *restaurantService) UpdateStoreHours(ctx context.Context, merchantID uuid.UUID, req *UpdateStoreHoursRequest) error {
	hoursJSON, _ := json.Marshal(req.Hours)
	updates := map[string]interface{}{
		"operating_hours": hoursJSON,
		"updated_at":      time.Now().UTC(),
	}
	if req.Holidays != nil {
		holidaysJSON, _ := json.Marshal(req.Holidays)
		updates["holidays"] = holidaysJSON
	}
	return s.db.WithContext(ctx).Model(&models.Merchant{}).Where("id = ?", merchantID).Updates(updates).Error
}

// ── Auto-accept ─────────────────────────────────────────────────────

func (s *restaurantService) UpdateMerchantSettings(ctx context.Context, merchantID uuid.UUID, settings map[string]interface{}) error {
	settings["updated_at"] = time.Now().UTC()
	return s.db.WithContext(ctx).Model(&models.Merchant{}).Where("id = ?", merchantID).Updates(settings).Error
}
