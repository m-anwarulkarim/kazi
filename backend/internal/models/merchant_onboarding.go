package models

import (
	"time"

	"github.com/google/uuid"
)

type MerchantOnboardingApplication struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	BusinessName    string     `gorm:"size:200;not null" json:"business_name"`
	BusinessType    string     `gorm:"size:30;not null;default:'restaurant'" json:"business_type"`
	TradeLicense    *string    `gorm:"size:100;column:trade_license" json:"trade_license,omitempty"`
	TINNumber       *string    `gorm:"size:100;column:tin_number" json:"tin_number,omitempty"`
	NIDNumber       *string    `gorm:"size:50;column:nid_number" json:"nid_number,omitempty"`
	BankName        *string    `gorm:"size:100;column:bank_name" json:"bank_name,omitempty"`
	BankAccount     *string    `gorm:"size:50;column:bank_account" json:"bank_account,omitempty"`
	BankRouting     *string    `gorm:"size:20;column:bank_routing" json:"bank_routing,omitempty"`
	MFSProvider     *string    `gorm:"size:20;column:mfs_provider" json:"mfs_provider,omitempty"`
	MFSNumber       *string    `gorm:"size:20;column:mfs_number" json:"mfs_number,omitempty"`
	StorePhone      *string    `gorm:"size:30;column:store_phone" json:"store_phone,omitempty"`
	FullAddress     *string    `gorm:"type:text;column:full_address" json:"full_address,omitempty"`
	Landmark        *string    `gorm:"size:255;column:landmark" json:"landmark,omitempty"`
	Latitude        *float64   `gorm:"type:double precision;column:latitude" json:"latitude,omitempty"`
	Longitude       *float64   `gorm:"type:double precision;column:longitude" json:"longitude,omitempty"`
	CountryCode     string     `gorm:"size:3;not null;default:'BD';column:country_code" json:"country_code"`
	PostalCode      *string    `gorm:"size:30;column:postal_code" json:"postal_code,omitempty"`
	StateCode       *string    `gorm:"size:50;column:state_code" json:"state_code,omitempty"`
	LogoURL         *string    `gorm:"type:text;column:logo_url" json:"logo_url,omitempty"`
	StorePhotoURL   *string    `gorm:"type:text;column:store_photo_url" json:"store_photo_url,omitempty"`
	Documents       JSON       `gorm:"type:jsonb;default:'{}'" json:"documents"`
	Metadata        JSON       `gorm:"type:jsonb;default:'{}';column:metadata" json:"metadata,omitempty"`
	Status          string     `gorm:"size:20;not null;default:'pending'" json:"status"`
	ReviewerID      *uuid.UUID `gorm:"type:uuid" json:"reviewer_id,omitempty"`
	RejectionReason *string    `gorm:"type:text" json:"rejection_reason,omitempty"`
	CorrectionNote  *string    `gorm:"type:text;column:correction_note" json:"correction_note,omitempty"`
	LastEditedBy    *uuid.UUID `gorm:"type:uuid;column:last_edited_by" json:"last_edited_by,omitempty"`
	LastEditedAt    *time.Time `gorm:"column:last_edited_at" json:"last_edited_at,omitempty"`
	ReviewedAt      *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt       time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (MerchantOnboardingApplication) TableName() string { return "merchant_onboarding_applications" }

const (
	MerchantOnboardingPending          = "pending"
	MerchantOnboardingDocsUploaded     = "documents_uploaded"
	MerchantOnboardingUnderReview      = "under_review"
	MerchantOnboardingChangesRequested = "changes_requested"
	MerchantOnboardingApproved         = "approved"
	MerchantOnboardingRejected         = "rejected"
)
