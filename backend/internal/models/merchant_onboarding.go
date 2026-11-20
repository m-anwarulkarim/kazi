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
	Documents       JSON       `gorm:"type:jsonb;default:'{}'" json:"documents"`
	Status          string     `gorm:"size:20;not null;default:'pending'" json:"status"`
	ReviewerID      *uuid.UUID `gorm:"type:uuid" json:"reviewer_id,omitempty"`
	RejectionReason *string    `gorm:"type:text" json:"rejection_reason,omitempty"`
	ReviewedAt      *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt       time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (MerchantOnboardingApplication) TableName() string { return "merchant_onboarding_applications" }

const (
	MerchantOnboardingPending      = "pending"
	MerchantOnboardingDocsUploaded = "documents_uploaded"
	MerchantOnboardingUnderReview  = "under_review"
	MerchantOnboardingApproved     = "approved"
	MerchantOnboardingRejected     = "rejected"
)
