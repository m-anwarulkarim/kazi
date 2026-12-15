package restaurant

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

// ── Onboarding (KYB) ───────────────────────────────────────────────

type MerchantAvailabilityResponse struct {
	PhoneTaken        bool   `json:"phone_taken"`
	PhoneMessage      string `json:"phone_message,omitempty"`
	TradeLicenseTaken bool   `json:"trade_license_taken"`
	TradeLicenseMsg   string `json:"trade_license_msg,omitempty"`
	NIDTaken          bool   `json:"nid_taken"`
	NIDMessage        string `json:"nid_message,omitempty"`
}

type MerchantOnboardingStatusResponse struct {
	models.MerchantOnboardingApplication
	MissingDocuments []string `json:"missing"`
}

type SubmitMerchantOnboardingRequest struct {
	BusinessName  string                 `json:"business_name" validate:"required,min=2"`
	BusinessType  string                 `json:"business_type" validate:"required,min=2,max=30"`
	StorePhone    string                 `json:"store_phone"`
	FullAddress   string                 `json:"full_address"`
	CountryCode   string                 `json:"country_code,omitempty"`
	PostalCode    string                 `json:"postal_code,omitempty"`
	StateCode     string                 `json:"state_code,omitempty"`
	Latitude      *float64               `json:"latitude"`
	Longitude     *float64               `json:"longitude"`
	TradeLicense  string                 `json:"trade_license,omitempty"`
	TINNumber     string                 `json:"tin_number,omitempty"`
	NIDNumber     string                 `json:"nid_number,omitempty"`
	BankName      string                 `json:"bank_name,omitempty"`
	BankAccount   string                 `json:"bank_account,omitempty"`
	BankRouting   string                 `json:"bank_routing,omitempty"`
	MFSProvider   string                 `json:"mfs_provider,omitempty"`
	MFSNumber     string                 `json:"mfs_number,omitempty"`
	LogoURL       string                 `json:"logo_url,omitempty"`
	StorePhotoURL string                 `json:"store_photo_url,omitempty"`
	ExtraFields   map[string]interface{} `json:"extra_fields,omitempty"`
}

type UploadMerchantDocRequest struct {
	DocType        string `json:"doc_type" validate:"required,min=2,max=64"`
	FileURL        string `json:"file_url,omitempty"`
	DocumentNumber string `json:"document_number,omitempty"`
	IssuedAt       string `json:"issued_at,omitempty"`
	ExpiresAt      string `json:"expires_at,omitempty"`
}

type ReviewMerchantOnboardingRequest struct {
	ApplicationID string `json:"application_id" validate:"required,uuid"`
	Action        string `json:"action" validate:"required,oneof=approve reject under_review request_changes"`
	Reason        string `json:"reason,omitempty"`
	Force         bool   `json:"force,omitempty"`
}

// ── Analytics ───────────────────────────────────────────────────────

type AnalyticsSummary struct {
	TodayOrders       int     `json:"today_orders"`
	TodayRevenue      int64   `json:"today_revenue"`
	TodayAvgOrder     int64   `json:"today_avg_order"`
	WeekOrders        int     `json:"week_orders"`
	WeekRevenue       int64   `json:"week_revenue"`
	MonthOrders       int     `json:"month_orders"`
	MonthRevenue      int64   `json:"month_revenue"`
	TotalOrders       int     `json:"total_orders"`
	TotalRevenue      int64   `json:"total_revenue"`
	OverallAvgOrder   int64   `json:"overall_avg_order"`
	AvgPrepTime       int     `json:"avg_prep_time"`
	RepeatCustomerPct float64 `json:"repeat_customer_pct"`
	UniqueCustomers   int     `json:"unique_customers"`
	RepeatCustomers   int     `json:"repeat_customers"`
	ActiveOrders      int     `json:"active_orders"`
	CancelledOrders   int     `json:"cancelled_orders"`
	CompletionRate    float64 `json:"completion_rate"`
	CancellationRate  float64 `json:"cancellation_rate"`
	PeriodDays        int     `json:"period_days"`
	PeriodOrders      int     `json:"period_orders"`
	PeriodRevenue     int64   `json:"period_revenue"`
	PeriodAvgOrder    int64   `json:"period_avg_order"`
	PeriodCancelled   int     `json:"period_cancelled"`
}

type TopSellingItem struct {
	ProductID   uuid.UUID `json:"product_id"`
	ProductName string    `json:"product_name"`
	Quantity    int       `json:"quantity"`
	Revenue     int64     `json:"revenue"`
}

type PeakHourData struct {
	Hour       int `json:"hour"`
	OrderCount int `json:"order_count"`
}

type RevenueChartPoint struct {
	Date    string `json:"date"`
	Revenue int64  `json:"revenue"`
	Orders  int    `json:"orders"`
}

// ── Payouts & Commission ────────────────────────────────────────────

type MerchantPayoutAccount struct {
	DefaultMethod     string `json:"default_method,omitempty"`
	BkashNumber       string `json:"bkash_number,omitempty"`
	NagadNumber       string `json:"nagad_number,omitempty"`
	RocketNumber      string `json:"rocket_number,omitempty"`
	BankName          string `json:"bank_name,omitempty"`
	BankBranch        string `json:"bank_branch,omitempty"`
	BankAccountNumber string `json:"bank_account_number,omitempty"`
	BankAccountName   string `json:"bank_account_name,omitempty"`
	RoutingNumber     string `json:"routing_number,omitempty"`
}

type RequestPayoutRequest struct {
	Amount        int64  `json:"amount" validate:"required,min=5000"`
	Method        string `json:"method" validate:"required,oneof=bank bkash nagad rocket wallet"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name,omitempty"`
	BankName      string `json:"bank_name,omitempty"`
	SaveAccount   bool   `json:"save_account,omitempty"`

	IdempotencyKey string `json:"-"`
}

type PayoutSummary struct {
	AvailableBalance    int64                  `json:"available_balance"`
	PendingPayouts      int64                  `json:"pending_payouts"`
	PendingCount        int64                  `json:"pending_count"`
	TotalPaidOut        int64                  `json:"total_paid_out"`
	TotalFeesPaid       int64                  `json:"total_fees_paid"`
	LifetimeRevenue     int64                  `json:"lifetime_revenue"`
	LifetimeCommission  int64                  `json:"lifetime_commission"`
	LifetimeNet         int64                  `json:"lifetime_net"`
	ThisMonthRevenue    int64                  `json:"this_month_revenue"`
	ThisMonthCommission int64                  `json:"this_month_commission"`
	CommissionRate      float64                `json:"commission_rate"`
	MFSFeePercent       float64                `json:"mfs_fee_percent"`
	WalletBalance       int64                  `json:"wallet_balance"`
	MinPayout           int64                  `json:"min_payout"`
	MaxDailyPayout      int64                  `json:"max_daily_payout"`
	TodayPayouts        int64                  `json:"today_payouts"`
	SavedPayoutAccount  *MerchantPayoutAccount `json:"saved_payout_account,omitempty"`

	InstantAvailable      int64  `json:"instant_available"`
	SettledAvailable      int64  `json:"settled_available"`
	Reserve               int64  `json:"reserve"`
	ClawbackDue           int64  `json:"clawback_due"`
	UnsettledLegacyOrders int64  `json:"unsettled_legacy_orders"`
	SettlementCycle       string `json:"settlement_cycle"`
	CycleStart            string `json:"cycle_start"`
}

type MerchantCommissionEntry struct {
	ID              uuid.UUID `json:"id"`
	MerchantID      uuid.UUID `json:"merchant_id"`
	OrderID         uuid.UUID `json:"order_id"`
	OrderNumber     string    `json:"order_number"`
	OrderStatus     string    `json:"order_status"`
	PaymentMethod   string    `json:"payment_method"`
	OrderTotal      int64     `json:"order_total"`
	CommissionRate  float64   `json:"commission_rate"`
	CommissionAmt   int64     `json:"commission_amt"`
	TaxOnCommission int64     `json:"tax_on_commission"`
	NetToMerchant   int64     `json:"net_to_merchant"`
	CreatedAt       time.Time `json:"created_at"`
}

type CommissionBreakdown struct {
	OrderID        uuid.UUID `json:"order_id"`
	OrderTotal     int64     `json:"order_total"`
	CommissionRate float64   `json:"commission_rate"`
	CommissionAmt  int64     `json:"commission_amt"`
	NetToMerchant  int64     `json:"net_to_merchant"`
	CreatedAt      time.Time `json:"created_at"`
}

// ── Inventory / Stock ───────────────────────────────────────────────

type UpdateStockRequest struct {
	ProductID  uuid.UUID `json:"product_id" validate:"required"`
	ChangeQty  int       `json:"change_qty"`
	SetQty     *int      `json:"set_qty,omitempty"`     // optional: set exact stock count (>= 0)
	TrackStock *bool     `json:"track_stock,omitempty"` // optional: enable/disable stock tracking
	Reason     string    `json:"reason,omitempty" validate:"omitempty,oneof=manual restock order return expiry"`
	Notes      string    `json:"notes,omitempty"`
}

type UpdateStockResponse struct {
	ProductID     uuid.UUID `json:"product_id"`
	StockQuantity int       `json:"stock_quantity"`
	TrackStock    bool      `json:"track_stock"`
	IsAvailable   bool      `json:"is_available"`
	ChangeQty     int       `json:"change_qty"`
}

type StockAlert struct {
	ProductID    uuid.UUID `json:"product_id"`
	ProductName  string    `json:"product_name"`
	CurrentStock int       `json:"current_stock"`
	Threshold    int       `json:"threshold"`
	IsOutOfStock bool      `json:"is_out_of_stock"`
}

type InventoryItem struct {
	ID             uuid.UUID `json:"id" gorm:"column:id"`
	Name           string    `json:"name" gorm:"column:name"`
	NameBn         string    `json:"name_bn" gorm:"column:name_bn"`
	CategoryName   string    `json:"category_name" gorm:"column:category_name"`
	CategoryNameBn string    `json:"category_name_bn" gorm:"column:category_name_bn"`
	Price          int64     `json:"price" gorm:"column:price"`
	StockQuantity  int       `json:"stock_quantity" gorm:"column:stock_quantity"`
	TrackStock     bool      `json:"track_stock" gorm:"column:track_stock"`
	IsAvailable    bool      `json:"is_available" gorm:"column:is_available"`
	UpdatedAt      time.Time `json:"updated_at" gorm:"column:updated_at"`
}

type InventorySummary struct {
	TotalProducts   int `json:"total_products"`
	TrackedCount    int `json:"tracked_count"`
	LowStockCount   int `json:"low_stock_count"`
	OutOfStockCount int `json:"out_of_stock_count"`
	TotalUnits      int `json:"total_units"`
}

type InventoryOverviewResponse struct {
	Items             []InventoryItem  `json:"items"`
	Alerts            []StockAlert     `json:"alerts"`
	LowStockThreshold int              `json:"low_stock_threshold"`
	Summary           InventorySummary `json:"summary"`
}

type UpdateLowStockThresholdRequest struct {
	LowStockThreshold int `json:"low_stock_threshold" validate:"required,min=1,max=1000"`
}

type UpdateLowStockThresholdResponse struct {
	LowStockThreshold int `json:"low_stock_threshold"`
}

// ── KDS (Kitchen Display) ───────────────────────────────────────────

type KDSOrder struct {
	OrderID       uuid.UUID  `json:"order_id"`
	OrderNumber   string     `json:"order_number"`
	Status        string     `json:"status"`
	Items         []KDSItem  `json:"items"`
	PrepTimeMin   int        `json:"prep_time_min"`
	ElapsedSec    int        `json:"elapsed_sec"`
	HandoverPIN   string     `json:"handover_pin,omitempty"`
	DeliveryNotes string     `json:"delivery_notes,omitempty"`
	DriverID      *uuid.UUID `json:"driver_id,omitempty"`
	GrandTotal    float64    `json:"grand_total"`
	PaymentMethod string     `json:"payment_method,omitempty"`
	PaymentStatus string     `json:"payment_status,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`

	// OrderType is delivery | scheduled | pickup | dine_in. RequiresRider is false for pickup/dine_in.
	OrderType     string `json:"order_type"`
	RequiresRider bool   `json:"requires_rider"`
	// AutoCancelAt (RFC3339) is when a still-pending order is auto-cancelled; nil when not pending or disabled.
	AutoCancelAt *string `json:"auto_cancel_at"`

	ScheduledAt     *string `json:"scheduled_at"`
	IsUpcoming      bool    `json:"is_upcoming"`
	ConfirmedAt     *string `json:"confirmed_at"`
	PreparingAt     *string `json:"preparing_at"`
	ReadyAt         *string `json:"ready_at"`
	PrepStartedAt   *string `json:"prep_started_at"`
	AwaitingPayment bool    `json:"awaiting_payment"`

	MerchantLat     *float64 `json:"merchant_lat,omitempty"`
	MerchantLng     *float64 `json:"merchant_lng,omitempty"`
	RiderLat        *float64 `json:"rider_lat,omitempty"`
	RiderLng        *float64 `json:"rider_lng,omitempty"`
	RiderLocationAt *string  `json:"rider_location_updated_at,omitempty"`
}

type KDSItem struct {
	Name      string   `json:"name"`
	Quantity  int      `json:"quantity"`
	Notes     string   `json:"notes,omitempty"`
	Addons    string   `json:"addons,omitempty"`
	AddonList []string `json:"addon_list,omitempty"`
	ImageURL  string   `json:"image_url,omitempty"`
}

type UpdatePrepTimeRequest struct {
	PrepTimeMin int `json:"prep_time_min" validate:"required,min=1,max=240"`
}

// ── Staff ───────────────────────────────────────────────────────────

type AddStaffRequest struct {
	UserID      string   `json:"user_id"`
	Email       string   `json:"email"`
	Phone       string   `json:"phone"`
	Role        string   `json:"role" validate:"required,oneof=manager cashier staff kitchen pharmacist dispense packer waiter"`
	Permissions []string `json:"permissions,omitempty"`
	Status      string   `json:"status,omitempty"`
}

type UpdateStaffRequest struct {
	Role        string   `json:"role,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	IsActive    *bool    `json:"is_active,omitempty"`
	Status      string   `json:"status,omitempty"`
}

type AcceptStaffInviteRequest struct {
	Token string `json:"token" validate:"required"`
}

// ── Promotions ──────────────────────────────────────────────────────

type CreatePromotionRequest struct {
	Title         string    `json:"title" validate:"required,min=2"`
	PromoType     string    `json:"promo_type" validate:"required,oneof=percentage flat bogo free_delivery"`
	DiscountValue int       `json:"discount_value" validate:"required,min=1"`
	MinOrder      int64     `json:"min_order,omitempty"`
	MaxDiscount   *int64    `json:"max_discount,omitempty"`
	UsageLimit    *int      `json:"usage_limit,omitempty"`
	AppliesTo     string    `json:"applies_to,omitempty"`
	StartsAt      time.Time `json:"starts_at" validate:"required"`
	EndsAt        time.Time `json:"ends_at" validate:"required"`
}

// ── Review Response ─────────────────────────────────────────────────

type ReviewResponseRequest struct {
	ResponseText string `json:"response_text" validate:"required,min=5"`
}

type ReviewWithResponse struct {
	ReviewID     uuid.UUID  `json:"review_id"`
	UserName     string     `json:"user_name"`
	Rating       float64    `json:"rating"`
	Comment      string     `json:"comment"`
	CreatedAt    time.Time  `json:"created_at"`
	ResponseText *string    `json:"response_text,omitempty"`
	RespondedAt  *time.Time `json:"responded_at,omitempty"`
}

// ── Category Management ─────────────────────────────────────────────

type UpdateCategoryRequest struct {
	ParentID        *uuid.UUID      `json:"parent_id,omitempty"`
	Name            string          `json:"name,omitempty"`
	NameBn          string          `json:"name_bn,omitempty"`
	Translations    json.RawMessage `json:"translations,omitempty"`
	Slug            string          `json:"slug,omitempty"`
	IconURL         *string         `json:"icon_url,omitempty"`
	SortOrder       *int            `json:"sort_order,omitempty"`
	IsActive        *bool           `json:"is_active,omitempty"`
	MetaTitle       *string         `json:"meta_title,omitempty"`
	MetaDescription *string         `json:"meta_description,omitempty"`
	MetaKeywords    *[]string       `json:"meta_keywords,omitempty"`
}

// ── Store Hours / Holidays ──────────────────────────────────────────

type StoreHoursEntry struct {
	Day    string `json:"day"`
	Open   string `json:"open"`
	Close  string `json:"close"`
	Slot   string `json:"slot,omitempty"`
	Is247  bool   `json:"is_24_7,omitempty"`
	Closed bool   `json:"closed,omitempty"`
}

type HolidayEntry struct {
	Date   string `json:"date"`
	Reason string `json:"reason"`
}

type UpdateStoreHoursRequest struct {
	Hours    []StoreHoursEntry `json:"hours"`
	Holidays []HolidayEntry    `json:"holidays,omitempty"`
}

// ── AI Features ─────────────────────────────────────────────────────

type AIMenuSuggestion struct {
	ProductID   uuid.UUID `json:"product_id"`
	ProductName string    `json:"product_name"`
	Suggestion  string    `json:"suggestion"`
	Type        string    `json:"type"`
}

type GenerateDescriptionRequest struct {
	ProductName string `json:"product_name" validate:"required"`
	Category    string `json:"category,omitempty"`
	Keywords    string `json:"keywords,omitempty"`
}
