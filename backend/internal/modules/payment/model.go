package payment

import (
	"time"

	"github.com/google/uuid"
)

const (
	TxTypeCredit = "credit"
	TxTypeDebit  = "debit"

	SourceOrderPayment  = "order_payment"
	SourceCommissionCut = "commission_cut"
	SourceRiderFee      = "rider_delivery_fee"
	SourceTip           = "rider_tip"
	SourceRefund        = "refund"
	SourceCODDebit      = "cod_collected"
	SourceWalletTopup   = "wallet_topup"
	SourceWithdrawal    = "withdrawal"

	SettlementPending = "pending"
	SettlementPaid    = "paid"
	SettlementFailed  = "failed"

	SubStatusActive    = "active"
	SubStatusExpired   = "expired"
	SubStatusCancelled = "cancelled"

	GatewayBKash      = "bkash"
	GatewayNagad      = "nagad"
	GatewaySSLCommerz = "sslcommerz"
)

type RiderCashLimit struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	RiderID       uuid.UUID  `gorm:"type:uuid;uniqueIndex;not null" json:"rider_id"`
	CollectedCash int64      `gorm:"default:0" json:"collected_cash"`
	MaxCashLimit  int64      `gorm:"default:500000" json:"max_cash_limit"`
	IsBlocked     bool       `gorm:"default:false;index" json:"is_blocked"`
	LastDepositAt *time.Time `json:"last_deposit_at,omitempty"`
	CreatedAt     time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (RiderCashLimit) TableName() string { return "rider_cash_limits" }

type PaymentGatewayLog struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrderID    uuid.UUID `gorm:"type:uuid;index;not null" json:"order_id"`
	Gateway    string    `gorm:"size:50;not null" json:"gateway"`
	PaymentID  string    `gorm:"size:100;index" json:"payment_id"`
	TrxID      *string   `gorm:"size:100;index" json:"trx_id,omitempty"`
	Amount     int64     `gorm:"not null" json:"amount"`
	Status     string    `gorm:"size:30;not null" json:"status"`
	RawPayload *string   `gorm:"type:text" json:"-"`
	CreatedAt  time.Time `gorm:"default:now();index" json:"created_at"`
}

func (PaymentGatewayLog) TableName() string { return "payment_gateway_logs" }

func ToPaisa(amount float64) int64  { return int64(amount * 100) }
func FromPaisa(paisa int64) float64 { return float64(paisa) / 100.0 }
