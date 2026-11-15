package payment

import (
	"time"

	"gorm.io/gorm"
)

type TransactionType string

const (
	TxTypeCredit TransactionType = "CREDIT" // Money added
	TxTypeDebit  TransactionType = "DEBIT"  // Money deducted
)

type TransactionSource string

const (
	SourceOrderPayment  TransactionSource = "ORDER_PAYMENT"
	SourceCommissionCut TransactionSource = "COMMISSION_CUT"
	SourceRiderFee      TransactionSource = "RIDER_DELIVERY_FEE"
	SourceTip           TransactionSource = "RIDER_TIP"
	SourceRefund        TransactionSource = "REFUND"
	SourceCODDebit      TransactionSource = "COD_COLLECTED"
	SourceWalletTopup   TransactionSource = "WALLET_TOPUP"
	SourceWithdrawal    TransactionSource = "WITHDRAWAL"
)

// Wallet stores in-app digital balance for Customers, Riders, and Merchants
// Includes optimistic concurrency control (Version) to prevent double-spending
type Wallet struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"uniqueIndex;not null" json:"user_id"`
	UserRole  string         `gorm:"size:20;not null" json:"user_role"` // CUSTOMER, RIDER, MERCHANT
	Currency  string         `gorm:"size:3;default:'BDT';not null" json:"currency"`
	Balance   float64        `gorm:"type:decimal(12,2);default:0.00;not null" json:"balance"`
	Version   int64          `gorm:"default:1;not null" json:"version"` // Optimistic Locking
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// WalletTransaction provides an immutable double-entry accounting ledger
type WalletTransaction struct {
	ID            uint              `gorm:"primaryKey" json:"id"`
	WalletID      uint              `gorm:"index;not null" json:"wallet_id"`
	UserID        uint              `gorm:"index;not null" json:"user_id"`
	Amount        float64           `gorm:"type:decimal(12,2);not null" json:"amount"`
	Type          TransactionType   `gorm:"type:varchar(10);not null" json:"type"`
	Source        TransactionSource `gorm:"type:varchar(50);not null;index" json:"source"`
	ReferenceID   string            `gorm:"size:100;index" json:"reference_id,omitempty"` // Order ID or Gateway ID
	BalanceBefore float64           `gorm:"type:decimal(12,2);not null" json:"balance_before"`
	BalanceAfter  float64           `gorm:"type:decimal(12,2);not null" json:"balance_after"`
	Description   string            `gorm:"size:255" json:"description,omitempty"`
	CreatedAt     time.Time         `gorm:"index" json:"created_at"`
}

// RiderCashLimit tracks cash-on-delivery collected by riders vs debt limit threshold
type RiderCashLimit struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	RiderID       uint       `gorm:"uniqueIndex;not null" json:"rider_id"`
	CollectedCash float64    `gorm:"type:decimal(10,2);default:0.00" json:"collected_cash"` // Cash currently in pocket
	MaxCashLimit  float64    `gorm:"type:decimal(10,2);default:5000.00" json:"max_cash_limit"` // e.g. 5,000 BDT
	IsBlocked     bool       `gorm:"default:false;index" json:"is_blocked"` // Block new trips if threshold exceeded
	LastDepositAt *time.Time `json:"last_deposit_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type SettlementStatus string

const (
	SettlementPending SettlementStatus = "PENDING"
	SettlementPaid    SettlementStatus = "PAID"
	SettlementFailed  SettlementStatus = "FAILED"
)

// MerchantSettlement stores weekly or bi-weekly restaurant bank payouts
type MerchantSettlement struct {
	ID               uint             `gorm:"primaryKey" json:"id"`
	RestaurantID     uint             `gorm:"index;not null" json:"restaurant_id"`
	PeriodStart      time.Time        `gorm:"not null" json:"period_start"`
	PeriodEnd        time.Time        `gorm:"not null" json:"period_end"`
	GrossSales       float64          `gorm:"type:decimal(12,2);not null" json:"gross_sales"`
	CommissionAmount float64          `gorm:"type:decimal(12,2);not null" json:"commission_amount"`
	NetPayout        float64          `gorm:"type:decimal(12,2);not null" json:"net_payout"` // Gross - Commission
	Status           SettlementStatus `gorm:"type:varchar(20);default:'PENDING';index" json:"status"`
	BankReference    string           `gorm:"size:100" json:"bank_reference,omitempty"`
	PaidAt           *time.Time       `json:"paid_at,omitempty"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
}

// PaymentGatewayLog records raw telemetry from bKash, Nagad, SSLCommerz, and Stripe webhooks
type PaymentGatewayLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	OrderID    uint      `gorm:"index;not null" json:"order_id"`
	Gateway    string    `gorm:"size:50;not null" json:"gateway"` // BKASH, NAGAD, SSLCOMMERZ
	PaymentID  string    `gorm:"size:100;index" json:"payment_id"`
	TrxID      string    `gorm:"size:100;index" json:"trx_id,omitempty"`
	Amount     float64   `gorm:"type:decimal(12,2);not null" json:"amount"`
	Status     string    `gorm:"size:30;not null" json:"status"` // Initiated, Success, Failed, Cancelled
	RawPayload string    `gorm:"type:text" json:"-"`
	CreatedAt  time.Time `gorm:"index" json:"created_at"`
}

// ========================================================================
// VIP / Prime Subscription
// ========================================================================

type VIPPlan string

const (
	VIPPlanMonthly  VIPPlan = "MONTHLY"
	VIPPlanQuarterly VIPPlan = "QUARTERLY"
	VIPPlanYearly   VIPPlan = "YEARLY"
)

type SubscriptionStatus string

const (
	SubStatusActive    SubscriptionStatus = "ACTIVE"
	SubStatusExpired   SubscriptionStatus = "EXPIRED"
	SubStatusCancelled SubscriptionStatus = "CANCELLED"
)

// VIPSubscription manages Prime/VIP membership with auto-renewal tracking
type VIPSubscription struct {
	ID              uint               `gorm:"primaryKey" json:"id"`
	CustomerID      uint               `gorm:"index;not null" json:"customer_id"`
	Plan            VIPPlan            `gorm:"type:varchar(20);not null;index" json:"plan"`
	Status          SubscriptionStatus `gorm:"type:varchar(20);default:'ACTIVE';index" json:"status"`
	PricePaid       float64            `gorm:"type:decimal(10,2);not null" json:"price_paid"`
	Currency        string             `gorm:"size:3;default:'BDT'" json:"currency"`
	StartsAt        time.Time          `gorm:"not null" json:"starts_at"`
	ExpiresAt       time.Time          `gorm:"index;not null" json:"expires_at"`
	AutoRenew       bool               `gorm:"default:true" json:"auto_renew"`
	PaymentGateway  string             `gorm:"size:50" json:"payment_gateway,omitempty"`
	GatewayTrxID    string             `gorm:"size:100" json:"gateway_trx_id,omitempty"`
	FreeDeliveries  int                `gorm:"default:0" json:"free_deliveries"`
	UsedDeliveries  int                `gorm:"default:0" json:"used_deliveries"`
	CancelledAt     *time.Time         `json:"cancelled_at,omitempty"`
	CreatedAt       time.Time          `json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`
}
