package models

import (
	"time"

	"github.com/google/uuid"
)

type Payment struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	CreatedAt       time.Time  `gorm:"primaryKey;default:now()" json:"created_at"`
	OrderID         *uuid.UUID `gorm:"type:uuid;index" json:"order_id,omitempty"`
	UserID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	Amount          int64      `gorm:"not null" json:"amount"`
	Currency        string     `gorm:"size:3;default:'BDT'" json:"currency"`
	Method          string     `gorm:"size:30;not null" json:"method"`
	Gateway         *string    `gorm:"size:30" json:"gateway,omitempty"`
	GatewayTxnID    *string    `gorm:"size:200;column:gateway_txn_id" json:"gateway_txn_id,omitempty"`
	GatewayResponse JSON       `gorm:"type:jsonb" json:"-"`
	Status          string     `gorm:"size:20;default:'pending'" json:"status"`
	PaidAt          *time.Time `json:"paid_at,omitempty"`
	FailedAt        *time.Time `json:"failed_at,omitempty"`
	FailureReason   *string    `gorm:"type:text" json:"failure_reason,omitempty"`
	Metadata        JSON       `gorm:"type:jsonb" json:"metadata,omitempty"`
	UpdatedAt       time.Time  `gorm:"default:now()" json:"updated_at"`

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (Payment) TableName() string { return "payments" }

type Refund struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	PaymentID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"payment_id"`
	OrderID         *uuid.UUID `gorm:"type:uuid" json:"order_id,omitempty"`
	UserID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	Amount          int64      `gorm:"not null" json:"amount"`
	Reason          *string    `gorm:"type:text" json:"reason,omitempty"`
	Status          string     `gorm:"size:20;default:'pending'" json:"status"`
	ApprovedBy      *uuid.UUID `gorm:"type:uuid" json:"approved_by,omitempty"`
	GatewayRefundID *string    `gorm:"size:200;column:gateway_refund_id" json:"gateway_refund_id,omitempty"`
	RefundTo        *string    `gorm:"size:20" json:"refund_to,omitempty"`
	ProcessedAt     *time.Time `json:"processed_at,omitempty"`
	CreatedAt       time.Time  `gorm:"default:now()" json:"created_at"`
}

func (Refund) TableName() string { return "refunds" }

type Wallet struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;uniqueIndex" json:"user_id"`
	Balance      int64     `gorm:"default:0" json:"balance"`
	Currency     string    `gorm:"size:3;default:'BDT'" json:"currency"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	PINHash      *string   `gorm:"size:255;column:pin_hash" json:"-"`
	DailyLimit   int64     `gorm:"default:50000000" json:"daily_limit"`
	MonthlyLimit *int64    `json:"monthly_limit,omitempty"`
	CreatedAt    time.Time `gorm:"default:now()" json:"created_at"`
	UpdatedAt    time.Time `gorm:"default:now()" json:"updated_at"`

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (Wallet) TableName() string { return "wallets" }

type WalletTransaction struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	CreatedAt     time.Time  `gorm:"primaryKey;default:now()" json:"created_at"`
	WalletID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"wallet_id"`
	Type          string     `gorm:"size:20;not null;column:type" json:"type"`
	Amount        int64      `gorm:"not null" json:"amount"`
	BalanceAfter  int64      `gorm:"not null" json:"balance_after"`
	ReferenceType *string    `gorm:"size:30" json:"reference_type,omitempty"`
	ReferenceID   *uuid.UUID `gorm:"type:uuid" json:"reference_id,omitempty"`
	Description   *string    `gorm:"type:text" json:"description,omitempty"`
}

func (WalletTransaction) TableName() string { return "wallet_transactions" }

// Wallet transaction types (must match wallet_transactions.type CHECK constraint)
const (
	WalletTxCredit   = "credit"
	WalletTxDebit    = "debit"
	WalletTxRefund   = "refund"
	WalletTxCashback = "cashback"
	WalletTxBonus    = "bonus"
	WalletTxP2PIn    = "p2p_in"
	WalletTxP2POut   = "p2p_out"
	WalletTxPayout   = "payout"
	WalletTxTopup    = "topup"
)
