package models

import (
	"time"

	"github.com/google/uuid"
)

type FraudEvent struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID      *uuid.UUID `gorm:"type:uuid;index" json:"user_id,omitempty"`
	EventType   *string    `gorm:"size:30" json:"event_type,omitempty"`
	Severity    *string    `gorm:"size:10" json:"severity,omitempty"`
	Details     JSON       `gorm:"type:jsonb" json:"details,omitempty"`
	ActionTaken *string    `gorm:"size:20" json:"action_taken,omitempty"`
	ReviewedBy  *uuid.UUID `gorm:"type:uuid" json:"reviewed_by,omitempty"`
	ReviewedAt  *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt   time.Time  `gorm:"default:now()" json:"created_at"`
}

func (FraudEvent) TableName() string { return "fraud_events" }

type UserReport struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ReporterID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"reporter_id"`
	ReportedUserID  *uuid.UUID `gorm:"type:uuid;index" json:"reported_user_id,omitempty"`
	ReportedOrderID *uuid.UUID `gorm:"type:uuid" json:"reported_order_id,omitempty"`
	Reason          *string    `gorm:"size:50" json:"reason,omitempty"`
	Description     *string    `gorm:"type:text" json:"description,omitempty"`
	EvidenceURLs    StringArr  `gorm:"type:varchar(500)[];column:evidence_urls" json:"evidence_urls,omitempty"`
	Status          string     `gorm:"size:20;default:'pending'" json:"status"`
	CreatedAt       time.Time  `gorm:"default:now()" json:"created_at"`
}

func (UserReport) TableName() string { return "user_reports" }

type KYCVerification struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	DocumentType    *string    `gorm:"size:30" json:"document_type,omitempty"`
	DocumentNumber  *string    `gorm:"size:100" json:"document_number,omitempty"`
	DocumentURL     *string    `gorm:"size:500;column:document_url" json:"document_url,omitempty"`
	SelfieURL       *string    `gorm:"size:500;column:selfie_url" json:"selfie_url,omitempty"`
	Status          string     `gorm:"size:20;default:'pending'" json:"status"`
	VerifiedBy      *uuid.UUID `gorm:"type:uuid" json:"verified_by,omitempty"`
	RejectionReason *string    `gorm:"type:text" json:"rejection_reason,omitempty"`
	VerifiedAt      *time.Time `json:"verified_at,omitempty"`
	ExpiresAt       *time.Time `json:"expires_at,omitempty"`
	CreatedAt       time.Time  `gorm:"default:now()" json:"created_at"`
}

func (KYCVerification) TableName() string { return "kyc_verifications" }
