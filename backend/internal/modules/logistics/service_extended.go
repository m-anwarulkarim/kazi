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
)

// ── Onboarding ──────────────────────────────────────────────────────

func (s *logisticsService) SubmitOnboarding(ctx context.Context, userID uuid.UUID, req *SubmitOnboardingRequest) (*models.DriverOnboardingApplication, error) {
	existing, _ := s.repo.GetOnboardingByUserID(ctx, userID)
	if existing != nil && existing.Status != models.OnboardingRejected {
		if existing.Status == models.OnboardingApproved {
			return nil, newLogisticsUserErr(http.StatusConflict, "application_approved", "Your rider application has already been approved | আপনার রাইডার আবেদন ইতিমধ্যে অনুমোদিত হয়েছে")
		}
		return nil, newLogisticsUserErr(http.StatusConflict, "application_exists", "You already have an active rider application | আপনার একটি রাইডার আবেদন ইতিমধ্যে প্রক্রিয়াধীন আছে")
	}

	existingDriver, _ := s.repo.FindDriverByUserID(ctx, userID)
	if existingDriver != nil {
		return nil, newLogisticsUserErr(http.StatusConflict, "already_driver", "You are already registered as a driver | আপনি ইতিমধ্যেই নিবন্ধিত ড্রাইভার")
	}

	vehicleType, err := validateVehicleType(req.VehicleType)
	if err != nil {
		return nil, err
	}
	vehicleNumber, err := normalizeVehicleNumber(req.VehicleNumber, vehicleType)
	if err != nil {
		return nil, err
	}
	var nidNumber string
	if strings.TrimSpace(req.NIDNumber) != "" {
		if nidNumber, err = normalizeNID(req.NIDNumber); err != nil {
			return nil, err
		}
	}
	licenseExpiry, err := parseLicenseExpiry(req.LicenseExpiry, time.Now())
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
				"Please choose an active city | অনুগ্রহ করে একটি সক্রিয় শহর নির্বাচন করুন")
		}
		cityID = &cid
	}

	var user struct {
		FullName string `gorm:"column:full_name"`
		Phone    string `gorm:"column:phone"`
		Role     string `gorm:"column:role"`
	}
	if qerr := s.db.WithContext(ctx).Table("users").Select("full_name, phone, role").Where("id = ?", userID).Scan(&user).Error; qerr != nil {
		log.Printf("[logistics] SubmitOnboarding load user %s: %v", userID, qerr)
		return nil, newLogisticsUserErr(http.StatusInternalServerError, "onboarding_failed",
			"Could not submit your application. Please try again | আবেদন জমা দেওয়া যায়নি, আবার চেষ্টা করুন")
	}
	if user.Role == "merchant" || user.Role == "admin" || user.Role == "super_admin" {
		return nil, newLogisticsUserErr(http.StatusConflict, "role_conflict", "This account is already a merchant account. A rider needs a separate account — please sign up with a different phone number | এই অ্যাকাউন্টটি আগে থেকেই মার্চেন্ট। রাইডার হতে হলে আলাদা ফোন নম্বর দিয়ে নতুন অ্যাকাউন্ট খুলুন")
	}
	if _, perr := normalizeBDMobile(user.Phone); perr != nil {
		return nil, perr
	}

	// Early NID duplicate check so the applicant gets instant feedback
	if nidNumber != "" {
		if taken, _ := s.CheckNIDTaken(ctx, userID, nidNumber); taken {
			return nil, newLogisticsUserErr(http.StatusConflict, "nid_in_use",
				"NID number is already registered to another approved partner | এই জাতীয় পরিচয়পত্র নম্বরটি ইতিমধ্যে অন্য একজন অনুমোদিত পার্টনার ব্যবহার করছেন")
		}
	}

	app := &models.DriverOnboardingApplication{
		UserID:        userID,
		FullName:      user.FullName,
		Phone:         user.Phone,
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
		return nil, newLogisticsUserErr(http.StatusNotFound, "no_application", "No onboarding application found | কোনো অনবোর্ডিং আবেদন পাওয়া যায়নি")
	}
	if app.Status == models.OnboardingApproved {
		return nil, newLogisticsUserErr(http.StatusConflict, "already_approved", "Application already approved | আবেদন ইতিমধ্যে অনুমোদিত হয়েছে")
	}
	if app.Status == models.OnboardingRejected {
		return nil, newLogisticsUserErr(http.StatusBadRequest, "application_rejected", "Rejected application cannot accept documents — please submit a new application | প্রত্যাখ্যাত আবেদনে ডকুমেন্ট আপলোড করা যাবে না — অনুগ্রহ করে নতুন আবেদন জমা দিন")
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
		return nil, newLogisticsUserErr(http.StatusBadRequest, "unsupported_doc", "unsupported doc_type | সমর্থিত নয় এমন ডকুমেন্ট টাইপ")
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
		return nil, newLogisticsUserErr(http.StatusNotFound, "no_application", "No onboarding application found | কোনো অনবোর্ডিং আবেদন পাওয়া যায়নি")
	}
	switch app.Status {
	case models.OnboardingApproved:
		return nil, newLogisticsUserErr(http.StatusConflict, "already_approved", "Application already approved | আবেদন ইতিমধ্যে অনুমোদিত হয়েছে")
	case models.OnboardingRejected:
		return nil, newLogisticsUserErr(http.StatusBadRequest, "application_rejected", "Rejected application cannot be submitted — please submit a new application | প্রত্যাখ্যাত আবেদন জমা দেওয়া যাবে না — নতুন আবেদন করুন")
	case models.OnboardingUnderReview:
		return app, nil
	}
	if missing := computeRiderMissingDocs(app); len(missing) > 0 {
		return nil, newLogisticsUserErrData(http.StatusConflict, "documents_missing",
			"Upload all required documents before submitting | জমা দেওয়ার আগে সব প্রয়োজনীয় ডকুমেন্ট আপলোড করুন",
			map[string]interface{}{"missing": missing})
	}
	if err := s.repo.UpdateOnboarding(ctx, app.ID, map[string]interface{}{
		"status":     models.OnboardingUnderReview,
		"updated_at": time.Now().UTC(),
	}); err != nil {
		log.Printf("[logistics] SubmitOnboardingForReview %s: %v", app.ID, err)
		return nil, newLogisticsUserErr(http.StatusInternalServerError, "submit_failed", "Could not submit your application. Please try again | আবেদন জমা দেওয়া যায়নি, আবার চেষ্টা করুন")
	}
	return s.repo.GetOnboardingByUserID(ctx, userID)
}

func (s *logisticsService) GetOnboardingStatus(ctx context.Context, userID uuid.UUID) (*models.DriverOnboardingApplication, error) {
	return s.repo.GetOnboardingByUserID(ctx, userID)
}

func (s *logisticsService) ListOnboardingApplications(ctx context.Context, statusFilter string, limit, offset int) ([]models.DriverOnboardingApplication, int64, error) {
	return s.repo.ListOnboardingApplications(ctx, statusFilter, limit, offset)
}

func (s *logisticsService) ListActiveCities(ctx context.Context) ([]models.City, error) {
	return s.repo.ListActiveCities(ctx)
}

func (s *logisticsService) ReviewOnboarding(ctx context.Context, reviewerID uuid.UUID, req *ReviewOnboardingRequest) error {
	appID, err := uuid.Parse(req.ApplicationID)
	if err != nil {
		return newLogisticsUserErr(http.StatusBadRequest, "invalid_application", "Invalid application ID | আবেদনের আইডি সঠিক নয়")
	}

	app, err := s.repo.GetOnboardingByID(ctx, appID)
	if err != nil || app == nil {
		return newLogisticsUserErr(http.StatusNotFound, "application_not_found", "Application not found | আবেদনটি পাওয়া যায়নি")
	}

	switch req.Action {
	case "approve":
		if app.Status == models.OnboardingApproved {
			return nil
		}
		if err := s.repo.ApproveOnboarding(ctx, appID, reviewerID, req.Force, req.Reason, req.NIDVerified); err != nil {
			return err
		}
		s.notifyRiderApplicant(ctx, app.UserID, appID, "approved", "")
		return nil

	case "under_review":
		if app.Status == models.OnboardingApproved {
			return newLogisticsUserErr(http.StatusConflict, "application_approved", "Approved application cannot be moved back to under_review | ইতিমধ্যে অনুমোদিত আবেদন রিভিউতে নেওয়া যাবে না")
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

	case "reject":
		cleanReason := strings.TrimSpace(req.Reason)
		if cleanReason == "" {
			return newLogisticsUserErr(http.StatusBadRequest, "reason_required", "Rejection reason is required | প্রত্যাখ্যানের কারণ আবশ্যক")
		}
		if app.Status == models.OnboardingApproved {
			return newLogisticsUserErr(http.StatusConflict, "application_approved", "Already approved application cannot be rejected | ইতিমধ্যে অনুমোদিত আবেদন প্রত্যাখ্যান করা যাবে না")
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
		return newLogisticsUserErr(http.StatusBadRequest, "invalid_action", "Invalid action | অনুরোধের ধরন সঠিক নয়")
	}
}

func (s *logisticsService) notifyRiderApplicant(ctx context.Context, userID, appID uuid.UUID, status, rejectionReason string) {
	if userID == uuid.Nil {
		return
	}

	var title, body string
	switch status {
	case "approved":
		title = "Application Approved | আবেদন অনুমোদিত হয়েছে"
		body = "Your rider application is approved — open the portal | আপনার আবেদন অনুমোদিত হয়েছে"
	case "rejected":
		title = "Application Update | আবেদনের তথ্য"
		body = fmt.Sprintf("Your application was rejected: %s. You may re-apply | আপনার আবেদনটি প্রত্যাখ্যাত হয়েছে: %s। আপনি আবার আবেদন করতে পারেন।", rejectionReason, rejectionReason)
	case "under_review":
		title = "Documents Under Review | নথিপত্র পর্যালোচনাধীন"
		body = "We are reviewing your documents | আমরা আপনার নথিপত্র পর্যালোচনা করছি"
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
