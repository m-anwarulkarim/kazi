package models

import (
	"time"

	"github.com/google/uuid"
)

type DriverOnboardingApplication struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	FullName        string     `gorm:"size:100;not null" json:"full_name"`
	Phone           string     `gorm:"size:20;not null" json:"phone"`
	CountryCode     string     `gorm:"size:2;default:'BD'" json:"country_code"`
	CityID          *uuid.UUID `gorm:"type:uuid" json:"city_id,omitempty"`
	Address         *string    `gorm:"type:text;column:address" json:"address,omitempty"`
	Landmark        *string    `gorm:"size:255;column:landmark" json:"landmark,omitempty"`
	Postcode        *string    `gorm:"size:32;column:postcode" json:"postcode,omitempty"`
	BaseLat         *float64   `gorm:"column:base_lat" json:"base_lat,omitempty"`
	BaseLng         *float64   `gorm:"column:base_lng" json:"base_lng,omitempty"`
	BaseRadiusM     *int       `gorm:"column:base_radius_m" json:"base_radius_m,omitempty"`
	VehicleType     *string    `gorm:"size:20" json:"vehicle_type,omitempty"`
	VehicleNumber   *string    `gorm:"size:50" json:"vehicle_number,omitempty"`
	LicenseNumber   *string    `gorm:"size:100" json:"license_number,omitempty"`
	LicenseExpiry   *time.Time `gorm:"type:date" json:"license_expiry,omitempty"`
	NIDNumber       *string    `gorm:"size:50;column:nid_number" json:"nid_number,omitempty"`
	NIDFrontURL     *string    `gorm:"type:text;column:nid_front_url" json:"nid_front_url,omitempty"`
	NIDBackURL      *string    `gorm:"type:text;column:nid_back_url" json:"nid_back_url,omitempty"`
	LicenseURL      *string    `gorm:"type:text" json:"license_url,omitempty"`
	VehiclePhotoURL *string    `gorm:"type:text" json:"vehicle_photo_url,omitempty"`
	SelfieURL       *string    `gorm:"type:text" json:"selfie_url,omitempty"`
	Status          string     `gorm:"size:20;default:'pending'" json:"status"`
	RejectionReason *string    `gorm:"type:text" json:"rejection_reason,omitempty"`
	CorrectionNote  *string    `gorm:"type:text;column:correction_note" json:"correction_note,omitempty"`
	LastEditedBy    *uuid.UUID `gorm:"type:uuid;column:last_edited_by" json:"last_edited_by,omitempty"`
	LastEditedAt    *time.Time `gorm:"column:last_edited_at" json:"last_edited_at,omitempty"`
	ReviewedBy      *uuid.UUID `gorm:"type:uuid" json:"reviewed_by,omitempty"`
	ReviewedAt      *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt       time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"default:now()" json:"updated_at"`

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
	City *City `gorm:"foreignKey:CityID" json:"city,omitempty"`
}

func (DriverOnboardingApplication) TableName() string { return "driver_onboarding_applications" }

const (
	OnboardingPending           = "pending"
	OnboardingDocumentsUploaded = "documents_uploaded"
	OnboardingUnderReview       = "under_review"
	OnboardingChangesRequested  = "changes_requested"
	OnboardingApproved          = "approved"
	OnboardingRejected          = "rejected"
)
