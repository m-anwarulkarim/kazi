package models

import (
	"time"

	"github.com/google/uuid"
)

type DriverCashoutRequest struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	DriverID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"driver_id"`
	Amount         int64      `gorm:"not null" json:"amount"`
	Method         string     `gorm:"size:20;not null" json:"method"`
	AccountNumber  string     `gorm:"size:50;not null" json:"account_number"`
	AccountName    *string    `gorm:"size:100" json:"account_name,omitempty"`
	Status         string     `gorm:"size:20;default:'pending'" json:"status"`
	ReferenceID    *string    `gorm:"size:100" json:"reference_id,omitempty"`
	FailureReason  *string    `gorm:"type:text" json:"failure_reason,omitempty"`
	ProcessedAt    *time.Time `json:"processed_at,omitempty"`
	CreatedAt      time.Time  `gorm:"default:now()" json:"created_at"`
	Fee            int64      `gorm:"not null;default:0" json:"fee"`
	NetAmount      int64      `gorm:"-" json:"net_amount"`
	IdempotencyKey *string    `gorm:"size:100" json:"-"`
	Replayed       bool       `gorm:"-" json:"replayed,omitempty"`
}

func (DriverCashoutRequest) TableName() string { return "driver_cashout_requests" }

const (
	CashoutPending    = "pending"
	CashoutProcessing = "processing"
	CashoutCompleted  = "completed"
	CashoutFailed     = "failed"
	CashoutCancelled  = "cancelled"

	CashoutBkash  = "bkash"
	CashoutNagad  = "nagad"
	CashoutRocket = "rocket"
	CashoutBank   = "bank"
	CashoutWallet = "wallet"
)
