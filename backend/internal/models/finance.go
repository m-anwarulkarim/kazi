package models

import (
	"time"

	"github.com/google/uuid"
)

type LedgerEntry struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	PeriodDate    time.Time  `gorm:"type:date;primaryKey" json:"period_date"`
	EntityType    string     `gorm:"size:20;not null" json:"entity_type"`
	EntityID      uuid.UUID  `gorm:"type:uuid;not null" json:"entity_id"`
	Type          string     `gorm:"size:30;not null;column:type" json:"type"`
	Debit         int64      `gorm:"default:0" json:"debit"`
	Credit        int64      `gorm:"default:0" json:"credit"`
	BalanceAfter  int64      `gorm:"not null" json:"balance_after"`
	Currency      string     `gorm:"size:3;default:'BDT'" json:"currency"`
	ReferenceType *string    `gorm:"size:30" json:"reference_type,omitempty"`
	ReferenceID   *uuid.UUID `gorm:"type:uuid" json:"reference_id,omitempty"`
	Description   *string    `gorm:"type:text" json:"description,omitempty"`
	CreatedAt     time.Time  `gorm:"default:now()" json:"created_at"`
}

func (LedgerEntry) TableName() string { return "ledger_entries" }

type MerchantSettlement struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"merchant_id"`
	Amount           int64      `gorm:"not null" json:"amount"`
	CommissionAmount *int64     `json:"commission_amount,omitempty"`
	TaxAmount        *int64     `json:"tax_amount,omitempty"`
	NetAmount        int64      `gorm:"not null" json:"net_amount"`
	OrderCount       *int       `json:"order_count,omitempty"`
	PeriodStart      *time.Time `gorm:"type:date" json:"period_start,omitempty"`
	PeriodEnd        *time.Time `gorm:"type:date" json:"period_end,omitempty"`
	Status           *string    `gorm:"size:20" json:"status,omitempty"`
	BankReference    *string    `gorm:"size:100" json:"bank_reference,omitempty"`
	ProcessedAt      *time.Time `json:"processed_at,omitempty"`
	CreatedAt        time.Time  `gorm:"default:now()" json:"created_at"`
}

func (MerchantSettlement) TableName() string { return "merchant_settlements" }

type Invoice struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	InvoiceNumber string     `gorm:"size:30;uniqueIndex;not null" json:"invoice_number"`
	EntityType    *string    `gorm:"size:20" json:"entity_type,omitempty"`
	EntityID      uuid.UUID  `gorm:"type:uuid;not null" json:"entity_id"`
	Type          *string    `gorm:"size:20;column:type" json:"type,omitempty"`
	Subtotal      *int64     `json:"subtotal,omitempty"`
	TaxAmount     *int64     `json:"tax_amount,omitempty"`
	TotalAmount   *int64     `json:"total_amount,omitempty"`
	Currency      string     `gorm:"size:3;default:'BDT'" json:"currency"`
	Status        string     `gorm:"size:20;default:'draft'" json:"status"`
	IssuedAt      *time.Time `json:"issued_at,omitempty"`
	DueAt         *time.Time `json:"due_at,omitempty"`
	PaidAt        *time.Time `json:"paid_at,omitempty"`
	PDFURL        *string    `gorm:"size:500;column:pdf_url" json:"pdf_url,omitempty"`
	CreatedAt     time.Time  `gorm:"default:now()" json:"created_at"`
}

func (Invoice) TableName() string { return "invoices" }
