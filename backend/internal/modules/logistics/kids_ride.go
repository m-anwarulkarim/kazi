package logistics

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

// Friendly codework dictionary for auto-generation
var friendlyCodewords = []string{
	"BlueDolphin", "GoldenStar", "GreenApple", "MagicRainbow", "SilverFalcon",
	"HappyPanda", "SunnyLion", "SwiftOtter", "RubyDragon", "EmeraldForest",
	"CosmicRocket", "PurpleButterfly", "BrightMoon", "OceanWave", "FlyingEagle",
	"LittleBear", "FriendlyTiger", "GentleDeer", "WiseOwl", "BraveCheetah",
}

func GenerateCodeWord() string {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(friendlyCodewords))))
	if err != nil {
		return "SafeKidsRide"
	}
	return friendlyCodewords[n.Int64()]
}

// -----------------------------------------------------------------------------
// DTOs
// -----------------------------------------------------------------------------

type CreateChildProfileRequest struct {
	FullName                string     `json:"full_name"`
	DateOfBirth             *time.Time `json:"date_of_birth,omitempty"`
	Age                     *int       `json:"age,omitempty"`
	Gender                  *string    `json:"gender,omitempty"`
	SchoolOrInstitutionName string     `json:"school_or_institution_name"`
	SchoolBranchOrCampus    *string    `json:"school_branch_or_campus,omitempty"`
	GradeOrClass            *string    `json:"grade_or_class,omitempty"`
	PhotoURL                *string    `json:"photo_url,omitempty"`
	MedicalOrAllergyNotes   *string    `json:"medical_or_allergy_notes,omitempty"`
	EmergencyContactPhone   string     `json:"emergency_contact_phone"`
	CountryCode             string     `json:"country_code"`
}

type AddAuthorizedGuardianRequest struct {
	FullName       string  `json:"full_name"`
	RoleOrRelation string  `json:"role_or_relation"`
	Phone          string  `json:"phone"`
	PhotoURL       *string `json:"photo_url,omitempty"`
	GovernmentIDNo *string `json:"government_id_no,omitempty"`
}

type CreateRecurringKidsRideRequest struct {
	ChildID           uuid.UUID  `json:"child_id"`
	DaysOfWeek        []int64    `json:"days_of_week"`
	PickupTime        string     `json:"pickup_time"`
	ReturnPickupTime  *string    `json:"return_pickup_time,omitempty"`
	PickupAddress     string     `json:"pickup_address"`
	PickupLat         float64    `json:"pickup_lat"`
	PickupLng         float64    `json:"pickup_lng"`
	DropoffAddress    string     `json:"dropoff_address"`
	DropoffLat        float64    `json:"dropoff_lat"`
	DropoffLng        float64    `json:"dropoff_lng"`
	PreferredDriverID *uuid.UUID `json:"preferred_driver_id,omitempty"`
	Currency          string     `json:"currency"`
}

type RequestKidsRideRequest struct {
	ChildID               uuid.UUID  `json:"child_id"`
	AuthorizedGuardianID  *uuid.UUID `json:"authorized_guardian_id,omitempty"`
	CustomCodeWord        *string    `json:"custom_code_word,omitempty"`
	PickupLat             float64    `json:"pickup_lat"`
	PickupLng             float64    `json:"pickup_lng"`
	PickupAddress         string     `json:"pickup_address"`
	DropoffLat            float64    `json:"dropoff_lat"`
	DropoffLng            float64    `json:"dropoff_lng"`
	DropoffAddress        string     `json:"dropoff_address"`
	CarSeatRequired       bool       `json:"car_seat_required"`
	CarSeatType           string     `json:"car_seat_type"` // infant, booster, convertible, none
	PreferredFemaleDriver bool       `json:"preferred_female_driver"`
	PreferredDriverID     *uuid.UUID `json:"preferred_driver_id,omitempty"`
	Currency              string     `json:"currency"`
}

type VerifyCodeWordRequest struct {
	CodeWord string `json:"code_word"`
	StartOTP string `json:"start_otp"`
}

type DropoffPhotoRequest struct {
	PhotoURL         string  `json:"photo_url"`
	HandedOverToName string  `json:"handed_over_to_name"`
	Notes            *string `json:"notes,omitempty"`
}

type DriverCareCertRequest struct {
	BackgroundCheckProvider string  `json:"background_check_provider"`
	BackgroundCheckRefNo    string  `json:"background_check_ref_no"`
	ChildcareCertified      bool    `json:"childcare_certified"`
	FirstAidCertified       bool    `json:"first_aid_certified"`
	IsCareCertified         bool    `json:"is_care_certified"`
	Notes                   *string `json:"notes,omitempty"`
}

// -----------------------------------------------------------------------------
// Child Profiles Feature Control (Admin Toggle)
// -----------------------------------------------------------------------------

const kidsChildProfilesSettingKey = "kids_rides.allow_child_profiles"

func (s *logisticsService) IsChildProfilesEnabled(ctx context.Context) bool {
	if s.db == nil {
		return true
	}
	var row struct {
		Value string `gorm:"column:value"`
	}
	err := s.db.WithContext(ctx).Raw(
		`SELECT value FROM system_settings WHERE key = ? LIMIT 1`,
		kidsChildProfilesSettingKey,
	).Scan(&row).Error
	if err != nil || strings.TrimSpace(row.Value) == "" {
		return true
	}
	v := strings.ToLower(strings.Trim(strings.TrimSpace(row.Value), `"`))
	return v != "false" && v != "0" && v != "off"
}

func (s *logisticsService) SetChildProfilesEnabled(ctx context.Context, enabled bool) error {
	val := "true"
	if !enabled {
		val = "false"
	}
	return s.db.WithContext(ctx).Exec(`
		INSERT INTO system_settings (key, value, description, updated_at)
		VALUES (?, ?, 'Allow customers to create new child profiles in Rides / School Hub', now())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()
	`, kidsChildProfilesSettingKey, val).Error
}

// -----------------------------------------------------------------------------
// Child Profiles Service
// -----------------------------------------------------------------------------

func (s *logisticsService) CreateChildProfile(ctx context.Context, parentID uuid.UUID, req CreateChildProfileRequest) (*models.ChildProfile, error) {
	if !s.IsChildProfilesEnabled(ctx) {
		return nil, newRideError(http.StatusForbidden, "CHILD_PROFILES_DISABLED", "Adding child profiles is currently disabled by administrator")
	}
	if strings.TrimSpace(req.FullName) == "" {
		return nil, newRideError(http.StatusBadRequest, "", "Child full name is required")
	}
	if strings.TrimSpace(req.SchoolOrInstitutionName) == "" {
		return nil, newRideError(http.StatusBadRequest, "", "School or institution name is required")
	}
	if strings.TrimSpace(req.EmergencyContactPhone) == "" {
		return nil, newRideError(http.StatusBadRequest, "", "Emergency contact phone is required")
	}

	country := strings.ToUpper(strings.TrimSpace(req.CountryCode))
	if country == "" {
		country = "US"
	}

	profile := models.ChildProfile{
		ID:                      uuid.New(),
		ParentID:                parentID,
		FullName:                strings.TrimSpace(req.FullName),
		DateOfBirth:             req.DateOfBirth,
		Age:                     req.Age,
		Gender:                  req.Gender,
		SchoolOrInstitutionName: strings.TrimSpace(req.SchoolOrInstitutionName),
		SchoolBranchOrCampus:    req.SchoolBranchOrCampus,
		GradeOrClass:            req.GradeOrClass,
		PhotoURL:                req.PhotoURL,
		MedicalOrAllergyNotes:   req.MedicalOrAllergyNotes,
		EmergencyContactPhone:   strings.TrimSpace(req.EmergencyContactPhone),
		CountryCode:             country,
		CreatedAt:               time.Now(),
		UpdatedAt:               time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(&profile).Error; err != nil {
		return nil, err
	}
	return &profile, nil
}

func (s *logisticsService) ListChildProfiles(ctx context.Context, parentID uuid.UUID) ([]models.ChildProfile, error) {
	var list []models.ChildProfile
	err := s.db.WithContext(ctx).
		Preload("Guardians").
		Where("parent_id = ?", parentID).
		Order("created_at DESC").
		Find(&list).Error
	return list, err
}

func (s *logisticsService) GetChildProfile(ctx context.Context, parentID, childID uuid.UUID) (*models.ChildProfile, error) {
	var profile models.ChildProfile
	err := s.db.WithContext(ctx).
		Preload("Guardians").
		Where("id = ? AND parent_id = ?", childID, parentID).
		First(&profile).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newRideError(http.StatusNotFound, "", "Child profile not found")
		}
		return nil, err
	}
	return &profile, nil
}

func (s *logisticsService) DeleteChildProfile(ctx context.Context, parentID, childID uuid.UUID) error {
	res := s.db.WithContext(ctx).Where("id = ? AND parent_id = ?", childID, parentID).Delete(&models.ChildProfile{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return newRideError(http.StatusNotFound, "", "Child profile not found")
	}
	return nil
}

// -----------------------------------------------------------------------------
// Authorized Guardians Service
// -----------------------------------------------------------------------------

func (s *logisticsService) AddAuthorizedGuardian(ctx context.Context, parentID, childID uuid.UUID, req AddAuthorizedGuardianRequest) (*models.AuthorizedGuardian, error) {
	// Verify child belongs to parent
	var child models.ChildProfile
	if err := s.db.WithContext(ctx).Where("id = ? AND parent_id = ?", childID, parentID).First(&child).Error; err != nil {
		return nil, newRideError(http.StatusNotFound, "", "Child profile not found")
	}

	if strings.TrimSpace(req.FullName) == "" {
		return nil, newRideError(http.StatusBadRequest, "", "Guardian name is required")
	}
	if strings.TrimSpace(req.Phone) == "" {
		return nil, newRideError(http.StatusBadRequest, "", "Guardian phone number is required")
	}

	g := models.AuthorizedGuardian{
		ID:             uuid.New(),
		ChildID:        childID,
		FullName:       strings.TrimSpace(req.FullName),
		RoleOrRelation: strings.TrimSpace(req.RoleOrRelation),
		Phone:          strings.TrimSpace(req.Phone),
		PhotoURL:       req.PhotoURL,
		GovernmentIDNo: req.GovernmentIDNo,
		IsActive:       true,
		CreatedAt:      time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(&g).Error; err != nil {
		return nil, err
	}
	return &g, nil
}

func (s *logisticsService) DeleteAuthorizedGuardian(ctx context.Context, parentID, guardianID uuid.UUID) error {
	// Delete only if child belongs to parent
	var g models.AuthorizedGuardian
	if err := s.db.WithContext(ctx).
		Joins("JOIN child_profiles ON child_profiles.id = authorized_guardians.child_id").
		Where("authorized_guardians.id = ? AND child_profiles.parent_id = ?", guardianID, parentID).
		First(&g).Error; err != nil {
		return newRideError(http.StatusNotFound, "", "Guardian not found")
	}

	return s.db.WithContext(ctx).Delete(&g).Error
}

// -----------------------------------------------------------------------------
// Recurring Kids Rides Service
// -----------------------------------------------------------------------------

func (s *logisticsService) CreateRecurringKidsRide(ctx context.Context, parentID uuid.UUID, req CreateRecurringKidsRideRequest) (*models.RecurringKidsRide, error) {
	// Verify child belongs to parent
	var child models.ChildProfile
	if err := s.db.WithContext(ctx).Where("id = ? AND parent_id = ?", req.ChildID, parentID).First(&child).Error; err != nil {
		return nil, newRideError(http.StatusNotFound, "", "Child profile not found")
	}

	if len(req.DaysOfWeek) == 0 {
		return nil, newRideError(http.StatusBadRequest, "", "At least one day of week is required")
	}
	if strings.TrimSpace(req.PickupTime) == "" {
		return nil, newRideError(http.StatusBadRequest, "", "Pickup time is required")
	}

	rec := models.RecurringKidsRide{
		ID:                uuid.New(),
		ParentID:          parentID,
		ChildID:           req.ChildID,
		DaysOfWeek:        req.DaysOfWeek,
		PickupTime:        req.PickupTime,
		ReturnPickupTime:  req.ReturnPickupTime,
		PickupAddress:     req.PickupAddress,
		PickupLat:         req.PickupLat,
		PickupLng:         req.PickupLng,
		DropoffAddress:    req.DropoffAddress,
		DropoffLat:        req.DropoffLat,
		DropoffLng:        req.DropoffLng,
		PreferredDriverID: req.PreferredDriverID,
		Currency:          req.Currency,
		IsActive:          true,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}
	if rec.Currency == "" {
		rec.Currency = "USD"
	}

	if err := s.db.WithContext(ctx).Create(&rec).Error; err != nil {
		return nil, err
	}
	return &rec, nil
}

func (s *logisticsService) ListRecurringKidsRides(ctx context.Context, parentID uuid.UUID) ([]models.RecurringKidsRide, error) {
	var list []models.RecurringKidsRide
	err := s.db.WithContext(ctx).
		Preload("Child").
		Preload("PreferredDriver").
		Where("parent_id = ?", parentID).
		Order("created_at DESC").
		Find(&list).Error
	return list, err
}

func (s *logisticsService) ToggleRecurringKidsRide(ctx context.Context, parentID, scheduleID uuid.UUID, active bool) error {
	res := s.db.WithContext(ctx).
		Model(&models.RecurringKidsRide{}).
		Where("id = ? AND parent_id = ?", scheduleID, parentID).
		Update("is_active", active)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return newRideError(http.StatusNotFound, "", "Schedule not found")
	}
	return nil
}

// -----------------------------------------------------------------------------
// Kids Ride Request Flow
// -----------------------------------------------------------------------------

func (s *logisticsService) RequestKidsRide(ctx context.Context, parentID uuid.UUID, req RequestKidsRideRequest) (*models.RideTrip, error) {
	// Verify child
	var child models.ChildProfile
	if err := s.db.WithContext(ctx).Where("id = ? AND parent_id = ?", req.ChildID, parentID).First(&child).Error; err != nil {
		return nil, newRideError(http.StatusNotFound, "", "Child profile not found")
	}

	// Verify authorized guardian if supplied
	if req.AuthorizedGuardianID != nil {
		var g models.AuthorizedGuardian
		if err := s.db.WithContext(ctx).Where("id = ? AND child_id = ?", *req.AuthorizedGuardianID, child.ID).First(&g).Error; err != nil {
			return nil, newRideError(http.StatusNotFound, "", "Authorized guardian not found")
		}
	}

	// Resolve code word
	codeWord := GenerateCodeWord()
	if req.CustomCodeWord != nil && strings.TrimSpace(*req.CustomCodeWord) != "" {
		codeWord = strings.TrimSpace(*req.CustomCodeWord)
	}

	isKids := true
	carSeatReq := req.CarSeatRequired
	carSeatType := req.CarSeatType
	if carSeatType == "" {
		carSeatType = "none"
	}
	geofenceNormal := "normal"
	maskedCalling := true

	currency := req.Currency
	if currency == "" {
		currency = "USD"
	}

	trip := models.RideTrip{
		ID:                    uuid.New(),
		RiderID:               parentID,
		VehicleType:           "car",
		PickupLocation:        models.GeoPoint{Lat: req.PickupLat, Lng: req.PickupLng},
		PickupAddress:         &req.PickupAddress,
		DropoffLocation:       models.GeoPoint{Lat: req.DropoffLat, Lng: req.DropoffLng},
		DropoffAddress:        &req.DropoffAddress,
		Currency:              currency,
		Status:                models.RideStatusRequested,
		RequestedAt:           time.Now(),
		CreatedAt:             time.Now(),
		IsKidsRide:            &isKids,
		ChildID:               &child.ID,
		CodeWord:              &codeWord,
		AuthorizedGuardianID:  req.AuthorizedGuardianID,
		GeofenceStatus:        &geofenceNormal,
		CarSeatRequired:       &carSeatReq,
		CarSeatType:           &carSeatType,
		IsMaskedCallingActive: &maskedCalling,
	}

	if err := s.db.WithContext(ctx).Create(&trip).Error; err != nil {
		return nil, err
	}

	// Load with child details
	_ = s.db.WithContext(ctx).Preload("Rider").First(&trip, trip.ID)
	return &trip, nil
}

// -----------------------------------------------------------------------------
// Driver Handover & Drop-off Verification
// -----------------------------------------------------------------------------

func (s *logisticsService) DriverVerifyCodeWord(ctx context.Context, driverID, rideID uuid.UUID, codeWord, startOTP string) error {
	var trip models.RideTrip
	if err := s.db.WithContext(ctx).Where("id = ? AND driver_id = ?", rideID, driverID).First(&trip).Error; err != nil {
		return newRideError(http.StatusNotFound, "", "Ride not found or not assigned to you")
	}

	if trip.IsKidsRide == nil || !*trip.IsKidsRide {
		return newRideError(http.StatusBadRequest, "", "This is not a Kids SafeRide")
	}

	if trip.CodeWord == nil || !strings.EqualFold(strings.TrimSpace(*trip.CodeWord), strings.TrimSpace(codeWord)) {
		return newRideError(http.StatusBadRequest, "", "Code-word does not match! Do not board child.")
	}

	// Update ride to in_progress
	now := time.Now()
	return s.db.WithContext(ctx).Model(&trip).Updates(map[string]interface{}{
		"status":       models.RideStatusInProgress,
		"picked_up_at": &now,
	}).Error
}

func (s *logisticsService) DriverUploadDropoffPhoto(ctx context.Context, driverID, rideID uuid.UUID, req DropoffPhotoRequest) (*models.RideTrip, error) {
	if strings.TrimSpace(req.PhotoURL) == "" {
		return nil, newRideError(http.StatusBadRequest, "", "Drop-off photo proof is required")
	}
	if strings.TrimSpace(req.HandedOverToName) == "" {
		return nil, newRideError(http.StatusBadRequest, "", "Name of authorized receiver is required")
	}

	var trip models.RideTrip
	if err := s.db.WithContext(ctx).Where("id = ? AND driver_id = ?", rideID, driverID).First(&trip).Error; err != nil {
		return nil, newRideError(http.StatusNotFound, "", "Ride not found or not assigned to you")
	}

	now := time.Now()
	handedName := strings.TrimSpace(req.HandedOverToName)
	photo := strings.TrimSpace(req.PhotoURL)

	updates := map[string]interface{}{
		"status":              models.RideStatusCompleted,
		"completed_at":        &now,
		"handed_over_at":      &now,
		"dropoff_photo_url":   photo,
		"handed_over_to_name": handedName,
	}

	if err := s.db.WithContext(ctx).Model(&trip).Updates(updates).Error; err != nil {
		return nil, err
	}

	// Increment driver care certification total rides
	_ = s.db.WithContext(ctx).Exec(`
		UPDATE driver_care_certifications
		SET total_kids_rides = total_kids_rides + 1, updated_at = now()
		WHERE driver_id = ?
	`, driverID)

	_ = s.db.WithContext(ctx).First(&trip, trip.ID)
	return &trip, nil
}

// -----------------------------------------------------------------------------
// Admin Live Mission Control & Driver Vetting
// -----------------------------------------------------------------------------

type KidsRideLiveMonitorItem struct {
	RideID           uuid.UUID  `json:"ride_id"`
	Status           string     `json:"status"`
	CodeWord         string     `json:"code_word"`
	GeofenceStatus   string     `json:"geofence_status"`
	ParentName       string     `json:"parent_name"`
	ParentPhone      string     `json:"parent_phone"`
	ChildName        string     `json:"child_name"`
	SchoolName       string     `json:"school_name"`
	SchoolBranch     string     `json:"school_branch"`
	DriverName       string     `json:"driver_name"`
	DriverPhone      string     `json:"driver_phone"`
	PickupAddress    string     `json:"pickup_address"`
	DropoffAddress   string     `json:"dropoff_address"`
	DropoffPhotoURL  *string    `json:"dropoff_photo_url,omitempty"`
	HandedOverToName *string    `json:"handed_over_to_name,omitempty"`
	HandedOverAt     *time.Time `json:"handed_over_at,omitempty"`
	RequestedAt      time.Time  `json:"requested_at"`
	PickedUpAt       *time.Time `json:"picked_up_at,omitempty"`
	CompletedAt      *time.Time `json:"completed_at,omitempty"`
}

func (s *logisticsService) AdminListKidsRidesLive(ctx context.Context) ([]KidsRideLiveMonitorItem, error) {
	var items []KidsRideLiveMonitorItem
	err := s.db.WithContext(ctx).Raw(`
		SELECT 
			r.id AS ride_id,
			r.status,
			COALESCE(r.code_word, '') AS code_word,
			COALESCE(r.geofence_status, 'normal') AS geofence_status,
			COALESCE(u.full_name, 'Parent') AS parent_name,
			COALESCE(u.phone, '') AS parent_phone,
			COALESCE(c.full_name, 'Child') AS child_name,
			COALESCE(c.school_or_institution_name, '') AS school_name,
			COALESCE(c.school_branch_or_campus, '') AS school_branch,
			COALESCE(du.full_name, 'Unassigned') AS driver_name,
			COALESCE(du.phone, '') AS driver_phone,
			COALESCE(r.pickup_address, '') AS pickup_address,
			COALESCE(r.dropoff_address, '') AS dropoff_address,
			r.dropoff_photo_url,
			r.handed_over_to_name,
			r.handed_over_at,
			r.requested_at,
			r.picked_up_at,
			r.completed_at
		FROM ride_trips r
		JOIN users u ON u.id = r.rider_id
		LEFT JOIN child_profiles c ON c.id = r.child_id
		LEFT JOIN drivers d ON d.id = r.driver_id
		LEFT JOIN users du ON du.id = d.user_id
		WHERE r.is_kids_ride = TRUE
		ORDER BY r.created_at DESC
		LIMIT 100
	`).Scan(&items).Error
	return items, err
}

func (s *logisticsService) AdminCertifyDriver(ctx context.Context, adminID, driverID uuid.UUID, req DriverCareCertRequest) (*models.DriverCareCertification, error) {
	var cert models.DriverCareCertification
	now := time.Now()

	err := s.db.WithContext(ctx).Where("driver_id = ?", driverID).First(&cert).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			cert = models.DriverCareCertification{
				ID:                      uuid.New(),
				DriverID:                driverID,
				BackgroundCheckProvider: &req.BackgroundCheckProvider,
				BackgroundCheckRefNo:    &req.BackgroundCheckRefNo,
				ChildcareCertified:      req.ChildcareCertified,
				FirstAidCertified:       req.FirstAidCertified,
				IsCareCertified:         req.IsCareCertified,
				VerifiedByAdminID:       &adminID,
				VerifiedAt:              &now,
				Notes:                   req.Notes,
				CreatedAt:               now,
				UpdatedAt:               now,
			}
			if err := s.db.WithContext(ctx).Create(&cert).Error; err != nil {
				return nil, err
			}
			return &cert, nil
		}
		return nil, err
	}

	// Update
	cert.BackgroundCheckProvider = &req.BackgroundCheckProvider
	cert.BackgroundCheckRefNo = &req.BackgroundCheckRefNo
	cert.ChildcareCertified = req.ChildcareCertified
	cert.FirstAidCertified = req.FirstAidCertified
	cert.IsCareCertified = req.IsCareCertified
	cert.VerifiedByAdminID = &adminID
	cert.VerifiedAt = &now
	cert.Notes = req.Notes
	cert.UpdatedAt = now

	if err := s.db.WithContext(ctx).Save(&cert).Error; err != nil {
		return nil, err
	}
	return &cert, nil
}
