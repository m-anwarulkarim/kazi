package logistics

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"strings"
	"time"
)

// ── Onboarding ──────────────────────────────────────────────────────

func (s *logisticsService) SubmitOnboarding(ctx context.Context, userID uuid.UUID, req *SubmitOnboardingRequest) (*models.DriverOnboardingApplication, error) {
	existing, _ := s.repo.GetOnboardingByUserID(ctx, userID)
	if existing != nil && existing.Status != models.OnboardingRejected {
		return nil, errors.New("you already have a pending or approved application")
	}

	existingDriver, _ := s.repo.FindDriverByUserID(ctx, userID)
	if existingDriver != nil {
		return nil, errors.New("you are already registered as a driver")
	}

	var cityID *uuid.UUID
	if req.CityID != "" {
		cid, err := uuid.Parse(req.CityID)
		if err != nil {
			return nil, errors.New("invalid city_id")
		}
		cityID = &cid
	}

	var licenseExpiry *time.Time
	if strings.TrimSpace(req.LicenseExpiry) != "" {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(req.LicenseExpiry))
		if err != nil {
			return nil, errors.New("invalid license_expiry format: use YYYY-MM-DD")
		}
		licenseExpiry = &parsed
	}

	app := &models.DriverOnboardingApplication{
		UserID:        userID,
		FullName:      "",
		Phone:         "",
		CityID:        cityID,
		VehicleType:   &req.VehicleType,
		VehicleNumber: strPtrIfNotEmpty(strings.TrimSpace(req.VehicleNumber)),
		LicenseNumber: strPtrIfNotEmpty(strings.TrimSpace(req.LicenseNumber)),
		LicenseExpiry: licenseExpiry,
		NIDNumber:     strPtrIfNotEmpty(strings.TrimSpace(req.NIDNumber)),
		Status:        models.OnboardingPending,
	}

	var user struct {
		FullName string `gorm:"column:full_name"`
		Phone    string `gorm:"column:phone"`
	}
	s.db.WithContext(ctx).Table("users").Select("full_name, phone").Where("id = ?", userID).Scan(&user)
	app.FullName = user.FullName
	app.Phone = user.Phone

	if err := s.repo.CreateOnboardingApplication(ctx, app); err != nil {
		return nil, err
	}
	return s.repo.GetOnboardingByUserID(ctx, userID)
}

func (s *logisticsService) UploadOnboardingDoc(ctx context.Context, userID uuid.UUID, req *UploadOnboardingDocRequest) (*models.DriverOnboardingApplication, error) {
	app, err := s.repo.GetOnboardingByUserID(ctx, userID)
	if err != nil || app == nil {
		return nil, errors.New("no onboarding application found")
	}
	if app.Status == models.OnboardingApproved {
		return nil, errors.New("application already approved")
	}
	if app.Status == models.OnboardingRejected {
		return nil, errors.New("rejected application cannot accept documents — please submit a new application")
	}

	fileURL := strings.TrimSpace(req.FileURL)
	if fileURL == "" {
		return nil, errors.New("file_url is required")
	}

	updates := map[string]interface{}{"updated_at": time.Now().UTC()}
	switch req.DocType {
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
		return nil, errors.New("unsupported doc_type")
	}

	allUploaded := app.NIDFrontURL != nil && *app.NIDFrontURL != "" &&
		app.NIDBackURL != nil && *app.NIDBackURL != "" &&
		app.LicenseURL != nil && *app.LicenseURL != "" &&
		app.VehiclePhotoURL != nil && *app.VehiclePhotoURL != "" &&
		app.SelfieURL != nil && *app.SelfieURL != ""

	if allUploaded {
		updates["status"] = models.OnboardingUnderReview
	} else if app.Status == models.OnboardingPending {
		updates["status"] = models.OnboardingDocumentsUploaded
	}

	if err := s.repo.UpdateOnboarding(ctx, app.ID, updates); err != nil {
		return nil, err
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
		return errors.New("invalid application ID")
	}

	if req.Action == "approve" {
		return s.repo.ApproveOnboarding(ctx, appID, reviewerID)
	}

	now := time.Now().UTC()
	return s.repo.UpdateOnboarding(ctx, appID, map[string]interface{}{
		"status":           models.OnboardingRejected,
		"rejection_reason": strings.TrimSpace(req.Reason),
		"reviewed_by":      reviewerID,
		"reviewed_at":      now,
		"updated_at":       now,
	})
}
