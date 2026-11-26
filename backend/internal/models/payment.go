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
	WalletTxCredit     = "credit"
	WalletTxDebit      = "debit"
	WalletTxRefund     = "refund"
	WalletTxCashback   = "cashback"
	WalletTxBonus      = "bonus"
	WalletTxP2PIn      = "p2p_in"
	WalletTxP2POut     = "p2p_out"
	WalletTxPayout     = "payout"
	WalletTxTopup      = "topup"
	WalletTxSavingsIn  = "savings_in"
	WalletTxSavingsOut = "savings_out"
	WalletTxGroupSplit = "group_split"
)

type WalletAutoTopupRule struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	WalletID      uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex:idx_auto_topup_wallet" json:"wallet_id"`
	IsEnabled     bool       `gorm:"default:true" json:"is_enabled"`
	MinBalance    int64      `gorm:"not null" json:"min_balance"`
	TopupAmount   int64      `gorm:"not null" json:"topup_amount"`
	SourceMethod  string     `gorm:"size:30;not null" json:"source_method"`
	SourceToken   *string    `gorm:"size:500" json:"-"`
	MaxPerDay     int        `gorm:"default:3" json:"max_per_day"`
	TodayCount    int        `gorm:"default:0" json:"today_count"`
	LastTriggered *time.Time `json:"last_triggered,omitempty"`
	CreatedAt     time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"default:now()" json:"updated_at"`

	Wallet *Wallet `gorm:"foreignKey:WalletID" json:"wallet,omitempty"`
}

func (WalletAutoTopupRule) TableName() string { return "wallet_auto_topup_rules" }

type WalletSavingsPocket struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	WalletID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"wallet_id"`
	Name       string     `gorm:"size:100;not null" json:"name"`
	GoalAmount *int64     `json:"goal_amount,omitempty"`
	Balance    int64      `gorm:"default:0" json:"balance"`
	Emoji      *string    `gorm:"size:10" json:"emoji,omitempty"`
	IsLocked   bool       `gorm:"default:false" json:"is_locked"`
	TargetDate *time.Time `json:"target_date,omitempty"`
	CreatedAt  time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"default:now()" json:"updated_at"`

	Wallet *Wallet `gorm:"foreignKey:WalletID" json:"wallet,omitempty"`
}

func (WalletSavingsPocket) TableName() string { return "wallet_savings_pockets" }

type GroupExpense struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CreatorID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"creator_id"`
	Title       string     `gorm:"size:200;not null" json:"title"`
	TotalAmount int64      `gorm:"not null" json:"total_amount"`
	Currency    string     `gorm:"size:3;default:'BDT'" json:"currency"`
	SplitType   string     `gorm:"size:20;default:'equal'" json:"split_type"`
	OrderID     *uuid.UUID `gorm:"type:uuid" json:"order_id,omitempty"`
	Status      string     `gorm:"size:20;default:'pending'" json:"status"`
	SettledAt   *time.Time `json:"settled_at,omitempty"`
	CreatedAt   time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"default:now()" json:"updated_at"`

	Members []GroupExpenseMember `gorm:"foreignKey:GroupExpenseID" json:"members,omitempty"`
}

func (GroupExpense) TableName() string { return "group_expenses" }

type GroupExpenseMember struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	GroupExpenseID uuid.UUID  `gorm:"type:uuid;not null;index;uniqueIndex:idx_gem_unique" json:"group_expense_id"`
	UserID         uuid.UUID  `gorm:"type:uuid;not null;index;uniqueIndex:idx_gem_unique" json:"user_id"`
	ShareAmount    int64      `gorm:"not null" json:"share_amount"`
	PaidAmount     int64      `gorm:"default:0" json:"paid_amount"`
	Status         string     `gorm:"size:20;default:'pending'" json:"status"`
	PaidAt         *time.Time `json:"paid_at,omitempty"`
	CreatedAt      time.Time  `gorm:"default:now()" json:"created_at"`

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (GroupExpenseMember) TableName() string { return "group_expense_members" }

// WalletTopupIntent is a pending request to add money to a wallet. The wallet is
// credited only when the intent is confirmed by a verified payment signal.
type WalletTopupIntent struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	Amount        int64      `gorm:"not null" json:"amount"`
	Method        string     `gorm:"size:30;not null" json:"method"`
	Status        string     `gorm:"size:20;not null;default:'pending'" json:"status"`
	PaymentRef    string     `gorm:"size:100;not null;uniqueIndex" json:"payment_ref"`
	GatewayTxnID  *string    `gorm:"size:100" json:"gateway_txn_id,omitempty"`
	ConfirmedBy   *string    `gorm:"size:60" json:"confirmed_by,omitempty"`
	FailureReason *string    `gorm:"type:text" json:"failure_reason,omitempty"`
	GatewayURL    string     `gorm:"-" json:"gateway_url,omitempty"`
	PaymentID     string     `gorm:"-" json:"payment_id,omitempty"`
	CreatedAt     time.Time  `gorm:"default:now()" json:"created_at"`
	ExpiresAt     time.Time  `json:"expires_at"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
}

func (WalletTopupIntent) TableName() string { return "wallet_topup_intents" }

// RiderCashDepositIntent is a pending request to clear a rider's COD cash-in-hand debt by paying
// it directly via bKash/SSLCommerz. Parallel to WalletTopupIntent in shape and lifecycle; the
// rider's cash liability is reduced only once the intent is confirmed by a verified payment signal
// (see internal/modules/logistics.ConfirmCashDepositPayment), never by this intent alone.
type RiderCashDepositIntent struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	DriverID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"driver_id"`
	Amount        int64      `gorm:"not null" json:"amount"`
	Method        string     `gorm:"size:30;not null" json:"method"`
	Status        string     `gorm:"size:20;not null;default:'pending'" json:"status"`
	PaymentRef    string     `gorm:"size:100;not null;uniqueIndex" json:"payment_ref"`
	GatewayTxnID  *string    `gorm:"size:100" json:"gateway_txn_id,omitempty"`
	ConfirmedBy   *string    `gorm:"size:60" json:"confirmed_by,omitempty"`
	FailureReason *string    `gorm:"type:text" json:"failure_reason,omitempty"`
	GatewayURL    string     `gorm:"-" json:"gateway_url,omitempty"`
	PaymentID     string     `gorm:"-" json:"payment_id,omitempty"`
	CreatedAt     time.Time  `gorm:"default:now()" json:"created_at"`
	ExpiresAt     time.Time  `json:"expires_at"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
}

func (RiderCashDepositIntent) TableName() string { return "rider_cash_deposit_intents" }

const (
	CashDepositIntentStatusPending   = "pending"
	CashDepositIntentStatusCompleted = "completed"
	CashDepositIntentStatusFailed    = "failed"
	CashDepositIntentStatusCancelled = "cancelled"
)

const (
	TopupStatusPending   = "pending"
	TopupStatusCompleted = "completed"
	TopupStatusFailed    = "failed"
	TopupStatusCancelled = "cancelled"
)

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
