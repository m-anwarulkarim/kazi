package models

import (
	"time"

	"github.com/google/uuid"
)

type CorporateAccount struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CompanyName   string     `gorm:"size:200;not null" json:"company_name"`
	ContactUserID *uuid.UUID `gorm:"type:uuid" json:"contact_user_id,omitempty"`
	TaxID         *string    `gorm:"size:100;column:tax_id" json:"tax_id,omitempty"`
	BillingEmail  *string    `gorm:"size:255" json:"billing_email,omitempty"`
	MonthlyBudget *int64     `json:"monthly_budget,omitempty"`
	PaymentTerms  int        `gorm:"default:30" json:"payment_terms"`
	Status        string     `gorm:"size:20;default:'active'" json:"status"`
	Config        JSON       `gorm:"type:jsonb" json:"config,omitempty"`
	CreatedAt     time.Time  `gorm:"default:now()" json:"created_at"`
}

func (CorporateAccount) TableName() string { return "corporate_accounts" }

type CorporateEmployee struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CorporateID      uuid.UUID `gorm:"type:uuid;not null;index" json:"corporate_id"`
	UserID           uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Department       *string   `gorm:"size:100" json:"department,omitempty"`
	CostCenter       *string   `gorm:"size:50" json:"cost_center,omitempty"`
	DailyAllowance   *int64    `json:"daily_allowance,omitempty"`
	MonthlyAllowance *int64    `json:"monthly_allowance,omitempty"`
	SpentThisMonth   int64     `gorm:"default:0" json:"spent_this_month"`
	IsActive         bool      `gorm:"default:true" json:"is_active"`
	CreatedAt        time.Time `gorm:"default:now()" json:"created_at"`
}

func (CorporateEmployee) TableName() string { return "corporate_employees" }
