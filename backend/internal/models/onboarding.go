package models

import (
	"time"

	"github.com/google/uuid"
)

type DriverOnboardingApplication struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	DriverID        *uuid.UUID `gorm:"type:uuid;column:driver_id" json:"driver_id,omitempty"`
	FullName        string     `gorm:"size:100;not null" json:"full_name"`
	Phone           string     `gorm:"size:20;not null" json:"phone"`
	Email           *string    `gorm:"size:255;column:email" json:"email,omitempty"`
	CountryID       *uuid.UUID `gorm:"type:uuid;column:country_id" json:"country_id,omitempty"`
	CountryCode     string     `gorm:"size:2;default:'BD'" json:"country_code"`
	CityID          *uuid.UUID `gorm:"type:uuid" json:"city_id,omitempty"`
	CityName        *string    `gorm:"size:100;column:city_name" json:"city_name,omitempty"`
	HomeZoneID      *uuid.UUID `gorm:"type:uuid;column:home_zone_id" json:"home_zone_id,omitempty"`
	Address         *string    `gorm:"type:text;column:address" json:"address,omitempty"`
	Landmark        *string    `gorm:"size:255;column:landmark" json:"landmark,omitempty"`
	Postcode        *string    `gorm:"size:32;column:postcode" json:"postcode,omitempty"`
	BaseLat         *float64   `gorm:"column:base_lat" json:"base_lat,omitempty"`
	BaseLng         *float64   `gorm:"column:base_lng" json:"base_lng,omitempty"`
	BaseRadiusM     *int       `gorm:"column:base_radius_m" json:"base_radius_m,omitempty"`
	FleetType       string     `gorm:"size:20;not null;default:'kazi_system';column:fleet_type" json:"fleet_type"`
	MerchantID      *uuid.UUID `gorm:"type:uuid;column:merchant_id" json:"merchant_id,omitempty"`
	MaxWeightKg     float64    `gorm:"type:numeric(6,2);not null;default:10.00;column:max_weight_kg" json:"max_weight_kg"`
	VehicleType     *string    `gorm:"size:20" json:"vehicle_type,omitempty"`
	VehicleNumber   *string    `gorm:"size:50" json:"vehicle_number,omitempty"`
	VehicleBrand    *string    `gorm:"size:80;column:vehicle_brand" json:"vehicle_brand,omitempty"`
	VehicleModel    *string    `gorm:"size:80;column:vehicle_model" json:"vehicle_model,omitempty"`
	VehicleColor    *string    `gorm:"size:40;column:vehicle_color" json:"vehicle_color,omitempty"`
	LicenseNumber   *string    `gorm:"size:100" json:"license_number,omitempty"`
	LicenseExpiry   *time.Time `gorm:"type:date" json:"license_expiry,omitempty"`
	NIDNumber       *string    `gorm:"size:50;column:nid_number" json:"nid_number,omitempty"`
	NIDVerified     bool       `gorm:"not null;default:false;column:nid_verified" json:"nid_verified"`
	NIDFrontURL     *string    `gorm:"type:text;column:nid_front_url" json:"nid_front_url,omitempty"`
	NIDBackURL      *string    `gorm:"type:text;column:nid_back_url" json:"nid_back_url,omitempty"`
	LicenseURL      *string    `gorm:"type:text" json:"license_url,omitempty"`
	LicenseBackURL  *string    `gorm:"type:text;column:license_back_url" json:"license_back_url,omitempty"`
	VehiclePhotoURL *string    `gorm:"type:text" json:"vehicle_photo_url,omitempty"`
	SelfieURL       *string    `gorm:"type:text" json:"selfie_url,omitempty"`
	AvatarURL       *string    `gorm:"type:text;column:avatar_url" json:"avatar_url,omitempty"`
	SOSContactName  *string    `gorm:"size:100;column:sos_contact_name" json:"sos_contact_name,omitempty"`
	SOSContactPhone *string    `gorm:"size:30;column:sos_contact_phone" json:"sos_contact_phone,omitempty"`
	BankAccount     JSON       `gorm:"type:jsonb;default:'{}';column:bank_account" json:"bank_account,omitempty"`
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
