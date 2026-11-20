package models

import (
	"time"

	"github.com/google/uuid"
)

type MerchantPayout struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"merchant_id"`
	Amount         int64      `gorm:"not null" json:"amount"`
	Fee            int64      `gorm:"not null;default:0" json:"fee"`
	NetAmount      int64      `gorm:"not null" json:"net_amount"`
	Method         string     `gorm:"size:20;not null;default:'bank'" json:"method"`
	AccountNumber  *string    `gorm:"size:50" json:"account_number,omitempty"`
	AccountName    *string    `gorm:"size:100" json:"account_name,omitempty"`
	ReferenceID    *string    `gorm:"size:100" json:"reference_id,omitempty"`
	Status         string     `gorm:"size:20;not null;default:'pending'" json:"status"`
	FailureReason  *string    `gorm:"type:text" json:"failure_reason,omitempty"`
	PeriodStart    *time.Time `json:"period_start,omitempty"`
	PeriodEnd      *time.Time `json:"period_end,omitempty"`
	SettledAt      *time.Time `json:"settled_at,omitempty"`
	CreatedAt      time.Time  `gorm:"default:now()" json:"created_at"`
	IdempotencyKey *string    `gorm:"size:100" json:"-"`
	Replayed       bool       `gorm:"-" json:"replayed,omitempty"`
}

func (MerchantPayout) TableName() string { return "merchant_payouts" }

type MerchantCommissionLedger struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID      uuid.UUID `gorm:"type:uuid;not null;index" json:"merchant_id"`
	OrderID         uuid.UUID `gorm:"type:uuid;not null;index" json:"order_id"`
	OrderTotal      int64     `gorm:"not null" json:"order_total"`
	CommissionRate  float64   `gorm:"type:numeric(5,2);not null" json:"commission_rate"`
	CommissionAmt   int64     `gorm:"not null" json:"commission_amt"`
	TaxOnCommission int64     `gorm:"not null;default:0" json:"tax_on_commission"`
	NetToMerchant   int64     `gorm:"not null" json:"net_to_merchant"`
	CreatedAt       time.Time `gorm:"default:now()" json:"created_at"`
}

func (MerchantCommissionLedger) TableName() string { return "merchant_commission_ledger" }

type MerchantTaxInvoice struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID      uuid.UUID `gorm:"type:uuid;not null;index" json:"merchant_id"`
	InvoiceNumber   string    `gorm:"size:50;uniqueIndex;not null" json:"invoice_number"`
	PeriodStart     time.Time `gorm:"not null" json:"period_start"`
	PeriodEnd       time.Time `gorm:"not null" json:"period_end"`
	TotalOrders     int       `gorm:"default:0" json:"total_orders"`
	GrossSales      int64     `gorm:"default:0" json:"gross_sales"`
	TotalCommission int64     `gorm:"default:0" json:"total_commission"`
	TotalTax        int64     `gorm:"default:0" json:"total_tax"`
	NetPayable      int64     `gorm:"default:0" json:"net_payable"`
	PDFURL          *string   `gorm:"size:500" json:"pdf_url,omitempty"`
	Status          string    `gorm:"size:20;default:'generated'" json:"status"`
	CreatedAt       time.Time `gorm:"default:now()" json:"created_at"`
}

func (MerchantTaxInvoice) TableName() string { return "merchant_tax_invoices" }

const (
	PayoutStatusPending    = "pending"
	PayoutStatusProcessing = "processing"
	PayoutStatusCompleted  = "completed"
	PayoutStatusFailed     = "failed"
	PayoutStatusRejected   = "rejected"
	PayoutStatusCancelled  = "cancelled"

	PayoutMethodBank   = "bank"
	PayoutMethodBkash  = "bkash"
	PayoutMethodNagad  = "nagad"
	PayoutMethodRocket = "rocket"
	PayoutMethodWallet = "wallet"
)
