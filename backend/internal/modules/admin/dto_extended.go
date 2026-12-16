package admin

import (
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
)

// ── Commission Rules ────────────────────────────────────────────────

type CreateCommissionRuleRequest struct {
	Name              string                   `json:"name" validate:"required,min=2,max=200"`
	RuleType          string                   `json:"rule_type" validate:"required,oneof=global country city zone merchant category product"`
	CalcType          string                   `json:"calc_type,omitempty" validate:"omitempty,oneof=percentage flat_amount tiered"`
	TierBasis         string                   `json:"tier_basis,omitempty" validate:"omitempty,oneof=amount quantity"`
	FlatAmount        int64                    `json:"flat_amount" validate:"gte=0"`
	ApplyPer          string                   `json:"apply_per,omitempty" validate:"omitempty,oneof=order item"`
	Tiers             []finance.CommissionTier `json:"tiers,omitempty"`
	CountryID         *uuid.UUID               `json:"country_id,omitempty"`
	CityName          string                   `json:"city_name,omitempty"`
	ZoneID            *uuid.UUID               `json:"zone_id,omitempty"`
	MerchantID        *uuid.UUID               `json:"merchant_id,omitempty"`
	CategoryID        *uuid.UUID               `json:"category_id,omitempty"`
	ProductID         *uuid.UUID               `json:"product_id,omitempty"`
	ProductCategoryID *uuid.UUID               `json:"product_category_id,omitempty"`
	CommissionPct     float64                  `json:"commission_pct" validate:"gte=0,lte=100"`
	ServiceFee        int64                    `json:"service_fee" validate:"gte=0"`
	MinOrder          int64                    `json:"min_order" validate:"gte=0"`
	IsActive          *bool                    `json:"is_active,omitempty"`
	Priority          int                      `json:"priority"`
	StartsAt          *time.Time               `json:"starts_at,omitempty"`
	EndsAt            *time.Time               `json:"ends_at,omitempty"`
}

type UpdateCommissionRuleRequest struct {
	Name              *string                  `json:"name,omitempty" validate:"omitempty,min=2,max=200"`
	RuleType          *string                  `json:"rule_type,omitempty" validate:"omitempty,oneof=global country city zone merchant category product"`
	CalcType          *string                  `json:"calc_type,omitempty" validate:"omitempty,oneof=percentage flat_amount tiered"`
	TierBasis         *string                  `json:"tier_basis,omitempty" validate:"omitempty,oneof=amount quantity"`
	FlatAmount        *int64                   `json:"flat_amount,omitempty" validate:"omitempty,gte=0"`
	ApplyPer          *string                  `json:"apply_per,omitempty" validate:"omitempty,oneof=order item"`
	Tiers             []finance.CommissionTier `json:"tiers,omitempty"`
	CountryID         *uuid.UUID               `json:"country_id,omitempty"`
	CityName          *string                  `json:"city_name,omitempty"`
	ZoneID            *uuid.UUID               `json:"zone_id,omitempty"`
	MerchantID        *uuid.UUID               `json:"merchant_id,omitempty"`
	CategoryID        *uuid.UUID               `json:"category_id,omitempty"`
	ProductID         *uuid.UUID               `json:"product_id,omitempty"`
	ProductCategoryID *uuid.UUID               `json:"product_category_id,omitempty"`
	CommissionPct     *float64                 `json:"commission_pct,omitempty" validate:"omitempty,gte=0,lte=100"`
	ServiceFee        *int64                   `json:"service_fee,omitempty" validate:"omitempty,gte=0"`
	MinOrder          *int64                   `json:"min_order,omitempty" validate:"omitempty,gte=0"`
	IsActive          *bool                    `json:"is_active,omitempty"`
	Priority          *int                     `json:"priority,omitempty"`
	StartsAt          *time.Time               `json:"starts_at,omitempty"`
	EndsAt            *time.Time               `json:"ends_at,omitempty"`
	ClearSchedule     bool                     `json:"clear_schedule,omitempty"`
}

type CommissionTargetZone struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	CityName string    `json:"city_name,omitempty"`
	Currency string    `json:"currency,omitempty"`
}

type CommissionTargetMerchant struct {
	ID             uuid.UUID  `json:"id"`
	Name           string     `json:"name"`
	LogoURL        string     `json:"logo_url,omitempty"`
	BusinessType   string     `json:"business_type,omitempty"`
	ZoneID         *uuid.UUID `json:"zone_id,omitempty"`
	ZoneName       string     `json:"zone_name,omitempty"`
	Currency       string     `json:"currency,omitempty"`
	CommissionRate float64    `json:"commission_rate"`
}

type CommissionTargetCategory struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	NameBn       string    `json:"name_bn,omitempty"`
	IconURL      string    `json:"icon_url,omitempty"`
	VerticalSlug string    `json:"vertical_slug,omitempty"`
}

type CommissionTargetProduct struct {
	ID           uuid.UUID  `json:"id"`
	MerchantID   uuid.UUID  `json:"merchant_id"`
	MerchantName string     `json:"merchant_name,omitempty"`
	CategoryID   *uuid.UUID `json:"category_id,omitempty"`
	Name         string     `json:"name"`
	ImageURL     string     `json:"image_url,omitempty"`
	Currency     string     `json:"currency,omitempty"`
	Price        int64      `json:"price"`
}

type CommissionTargetProductCategory struct {
	ID           uuid.UUID `json:"id"`
	MerchantID   uuid.UUID `json:"merchant_id"`
	MerchantName string    `json:"merchant_name,omitempty"`
	Name         string    `json:"name"`
	IconURL      string    `json:"icon_url,omitempty"`
}

type CommissionTargetCountry struct {
	ID           uuid.UUID `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	CurrencyCode string    `json:"currency_code"`
}

type CommissionTargetCity struct {
	Name        string `json:"name"`
	CountryCode string `json:"country_code,omitempty"`
	Currency    string `json:"currency,omitempty"`
}

type CommissionTargetsResponse struct {
	Countries         []CommissionTargetCountry         `json:"countries"`
	Cities            []CommissionTargetCity            `json:"cities"`
	Zones             []CommissionTargetZone            `json:"zones"`
	Merchants         []CommissionTargetMerchant        `json:"merchants"`
	Categories        []CommissionTargetCategory        `json:"categories"`
	Products          []CommissionTargetProduct         `json:"products"`
	ProductCategories []CommissionTargetProductCategory `json:"product_categories"`
}

type SimulateCommissionItem struct {
	ProductID         *uuid.UUID `json:"product_id,omitempty"`
	ProductCategoryID *uuid.UUID `json:"product_category_id,omitempty"`
	Name              string     `json:"name,omitempty"`
	Quantity          int        `json:"quantity"`
	UnitPricePaisa    int64      `json:"unit_price_paisa"`
}

type SimulateCommissionRequest struct {
	OrderAmountPaisa int64                    `json:"order_amount_paisa"`
	MerchantID       *uuid.UUID               `json:"merchant_id,omitempty"`
	ZoneID           *uuid.UUID               `json:"zone_id,omitempty"`
	CategoryID       *uuid.UUID               `json:"category_id,omitempty"`
	Items            []SimulateCommissionItem `json:"items,omitempty"`
}

type CommissionResolution struct {
	MatchedRule           *CommissionRule                   `json:"matched_rule"`
	FallbackUsed          bool                              `json:"fallback_used"`
	FallbackSource        string                            `json:"fallback_source,omitempty"`
	OrderAmountPaisa      int64                             `json:"order_amount_paisa"`
	CommissionPct         float64                           `json:"commission_pct"`
	CommissionAmountPaisa int64                             `json:"commission_amount_paisa"`
	ServiceFeePaisa       int64                             `json:"service_fee_paisa"`
	NetToMerchantPaisa    int64                             `json:"net_to_merchant_paisa"`
	EvaluatedCount        int                               `json:"evaluated_count"`
	IsHybrid              bool                              `json:"is_hybrid"`
	WinningScope          string                            `json:"winning_scope,omitempty"`
	WinningRuleName       string                            `json:"winning_rule_name,omitempty"`
	Lines                 []finance.CommissionLineBreakdown `json:"lines,omitempty"`
}

// ── RBAC ────────────────────────────────────────────────────────────

type CreateRoleRequest struct {
	Name        string   `json:"name" validate:"required,min=2,max=50"`
	DisplayName string   `json:"display_name" validate:"required,min=2"`
	Description string   `json:"description,omitempty"`
	Permissions []string `json:"permissions" validate:"required"`
}

type UpdateRoleRequest struct {
	DisplayName string   `json:"display_name,omitempty"`
	Description string   `json:"description,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
}

type AssignRoleRequest struct {
	UserID string `json:"user_id" validate:"required"`
	RoleID string `json:"role_id" validate:"required,uuid"`
}

// ── Approval Workflows ──────────────────────────────────────────────

type CreateApprovalRequest struct {
	RequestType       string     `json:"request_type" validate:"required,oneof=payout_release merchant_ban large_refund pricing_change"`
	ReferenceID       *uuid.UUID `json:"reference_id,omitempty"`
	ReferenceType     string     `json:"reference_type,omitempty"`
	Title             string     `json:"title" validate:"required,min=5"`
	Description       string     `json:"description,omitempty"`
	Amount            int64      `json:"amount"`
	RequiredApprovals int        `json:"required_approvals" validate:"min=1,max=5"`
}

type VoteApprovalRequest struct {
	Vote    string `json:"vote" validate:"required,oneof=approve reject"`
	Comment string `json:"comment,omitempty"`
}

// ── Surge Pricing ───────────────────────────────────────────────────

type CreateSurgeZoneRequest struct {
	ZoneID           *uuid.UUID `json:"zone_id,omitempty"`
	Name             string     `json:"name" validate:"required,min=2"`
	SurgeMultiplier  float64    `json:"surge_multiplier" validate:"required,min=1.0,max=5.0"`
	Reason           string     `json:"reason,omitempty"`
	AutoTrigger      bool       `json:"auto_trigger"`
	TriggerThreshold *int       `json:"trigger_threshold,omitempty"`
	StartsAt         *time.Time `json:"starts_at,omitempty"`
	EndsAt           *time.Time `json:"ends_at,omitempty"`
}

type UpdateSurgeZoneRequest struct {
	Name             *string    `json:"name,omitempty" validate:"omitempty,min=2,max=200"`
	ZoneID           *uuid.UUID `json:"zone_id,omitempty"`
	ClearZone        bool       `json:"clear_zone,omitempty"`
	SurgeMultiplier  *float64   `json:"surge_multiplier,omitempty" validate:"omitempty,min=1.0,max=5.0"`
	IsActive         *bool      `json:"is_active,omitempty"`
	Reason           *string    `json:"reason,omitempty"`
	AutoTrigger      *bool      `json:"auto_trigger,omitempty"`
	TriggerThreshold *int       `json:"trigger_threshold,omitempty" validate:"omitempty,min=1,max=1000"`
	StartsAt         *time.Time `json:"starts_at,omitempty"`
	EndsAt           *time.Time `json:"ends_at,omitempty"`
	ClearEndsAt      bool       `json:"clear_ends_at,omitempty"`
}

// ── Dynamic Pricing ─────────────────────────────────────────────────

type CreatePricingConfigRequest struct {
	Name            string     `json:"name" validate:"required,min=2,max=200"`
	ConfigType      string     `json:"config_type" validate:"required,oneof=delivery service_fee platform_fee parcel ride ride_bike ride_car ride_premium ride_shuttle"`
	BaseFare        int64      `json:"base_fare" validate:"min=0"`
	PerKmRate       int64      `json:"per_km_rate" validate:"min=0"`
	PerMinRate      int64      `json:"per_min_rate" validate:"min=0"`
	MinFare         int64      `json:"min_fare" validate:"min=0"`
	MaxFare         *int64     `json:"max_fare,omitempty" validate:"omitempty,min=0"`
	RainMultiplier  float64    `json:"rain_multiplier" validate:"omitempty,min=1.0,max=5.0"`
	NightMultiplier float64    `json:"night_multiplier" validate:"omitempty,min=1.0,max=5.0"`
	PeakMultiplier  float64    `json:"peak_multiplier" validate:"omitempty,min=1.0,max=5.0"`
	ZoneID          *uuid.UUID `json:"zone_id,omitempty"`
}

type UpdatePricingConfigRequest struct {
	Name            *string    `json:"name,omitempty" validate:"omitempty,min=2,max=200"`
	ConfigType      *string    `json:"config_type,omitempty" validate:"omitempty,oneof=delivery service_fee platform_fee parcel ride ride_bike ride_car ride_premium ride_shuttle"`
	BaseFare        *int64     `json:"base_fare,omitempty" validate:"omitempty,min=0"`
	PerKmRate       *int64     `json:"per_km_rate,omitempty" validate:"omitempty,min=0"`
	PerMinRate      *int64     `json:"per_min_rate,omitempty" validate:"omitempty,min=0"`
	MinFare         *int64     `json:"min_fare,omitempty" validate:"omitempty,min=0"`
	MaxFare         *int64     `json:"max_fare,omitempty" validate:"omitempty,min=0"`
	ClearMaxFare    bool       `json:"clear_max_fare,omitempty"`
	RainMultiplier  *float64   `json:"rain_multiplier,omitempty" validate:"omitempty,min=1.0,max=5.0"`
	NightMultiplier *float64   `json:"night_multiplier,omitempty" validate:"omitempty,min=1.0,max=5.0"`
	PeakMultiplier  *float64   `json:"peak_multiplier,omitempty" validate:"omitempty,min=1.0,max=5.0"`
	ZoneID          *uuid.UUID `json:"zone_id,omitempty"`
	ClearZone       bool       `json:"clear_zone,omitempty"`
	IsActive        *bool      `json:"is_active,omitempty"`
}

// ── Refund Claims ───────────────────────────────────────────────────

type UnifiedRefundItem struct {
	ID              uuid.UUID  `json:"id"`
	Source          string     `json:"source"`        // "refund" or "refund_claim"
	RefundNumber    string     `json:"refund_number"` // e.g. "RF-XXXXXXXX" or "RC-XXXXXXXX"
	OrderID         *uuid.UUID `json:"order_id,omitempty"`
	OrderNumber     string     `json:"order_number"`
	OrderTotal      int64      `json:"order_total"` // paisa
	PaymentMethod   string     `json:"payment_method,omitempty"`
	SupportTicketID *uuid.UUID `json:"support_ticket_id,omitempty"`
	UserID          uuid.UUID  `json:"user_id"`
	CustomerName    string     `json:"customer_name"`
	CustomerPhone   string     `json:"customer_phone"`
	CustomerEmail   string     `json:"customer_email,omitempty"`
	Amount          int64      `json:"amount"`          // requested amount in paisa
	ApprovedAmount  int64      `json:"approved_amount"` // paisa
	Reason          string     `json:"reason"`
	Status          string     `json:"status"`        // "pending", "approved", "completed", "rejected"
	RefundMethod    string     `json:"refund_method"` // "wallet" or "original"
	ReviewNotes     string     `json:"review_notes,omitempty"`
	ReviewedBy      *uuid.UUID `json:"reviewed_by,omitempty"`
	ReviewerName    string     `json:"reviewer_name,omitempty"`
	ProcessedAt     *time.Time `json:"processed_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

type RefundStats struct {
	Total              int64 `json:"total"`
	Pending            int64 `json:"pending"`
	Approved           int64 `json:"approved"`
	Completed          int64 `json:"completed"`
	Rejected           int64 `json:"rejected"`
	TotalRefundedPaisa int64 `json:"total_refunded_paisa"`
	PendingAmountPaisa int64 `json:"pending_amount_paisa"`
}

type RefundListResponse struct {
	Refunds []UnifiedRefundItem `json:"refunds"`
	Total   int64               `json:"total"`
	Stats   RefundStats         `json:"stats"`
}

type RefundListQuery struct {
	Status string
	Search string
	Source string
	Limit  int
}

type ReviewRefundRequest struct {
	Status         string `json:"status" validate:"required,oneof=approved rejected"`
	ApprovedAmount *int64 `json:"approved_amount,omitempty"` // paisa; defaults to requested amount
	ReviewNotes    string `json:"review_notes,omitempty"`
	Source         string `json:"source,omitempty"` // optional hint: "refund" or "refund_claim"
}

type ReviewRefundResponse struct {
	ID             uuid.UUID          `json:"id"`
	Source         string             `json:"source"`
	Status         string             `json:"status"`
	ApprovedAmount int64              `json:"approved_amount"`
	WalletCredited bool               `json:"wallet_credited"`
	WalletBalance  *int64             `json:"wallet_balance,omitempty"`
	ReviewNotes    string             `json:"review_notes,omitempty"`
	Refund         *UnifiedRefundItem `json:"refund,omitempty"`
}

// ── Support Tickets ─────────────────────────────────────────────────

type UpdateTicketRequest struct {
	Status     string     `json:"status,omitempty"`
	Priority   string     `json:"priority,omitempty"`
	AssignedTo *uuid.UUID `json:"assigned_to,omitempty"`
}

type TicketReplyRequest struct {
	Message string `json:"message" validate:"required,min=1"`
}

// ── Campaigns ───────────────────────────────────────────────────────

type CreateCampaignRequest struct {
	Name           string     `json:"name" validate:"required,min=2"`
	TitleBn        string     `json:"title_bn,omitempty"`
	CampaignType   string     `json:"campaign_type,omitempty"`
	Type           string     `json:"type,omitempty"`
	Description    string     `json:"description,omitempty"`
	DiscountType   string     `json:"discount_type,omitempty"`
	DiscountValue  int        `json:"discount_value" validate:"min=0"`
	MinOrder       int64      `json:"min_order"`
	MaxDiscount    *int64     `json:"max_discount,omitempty"`
	Budget         int64      `json:"budget"`
	UsageLimit     *int       `json:"usage_limit,omitempty"`
	CouponCode     string     `json:"coupon_code,omitempty"`
	Code           string     `json:"code,omitempty"`
	ApplicableTo   string     `json:"applicable_to,omitempty"`
	TargetAudience string     `json:"target_audience,omitempty"`
	StartsAt       *time.Time `json:"starts_at,omitempty"`
	EndsAt         *time.Time `json:"ends_at,omitempty"`
}

type UpdateCampaignRequest struct {
	Name           *string    `json:"name,omitempty"`
	TitleBn        *string    `json:"title_bn,omitempty"`
	Description    *string    `json:"description,omitempty"`
	CampaignType   *string    `json:"campaign_type,omitempty"`
	DiscountType   *string    `json:"discount_type,omitempty"`
	DiscountValue  *int       `json:"discount_value,omitempty"`
	MinOrder       *int64     `json:"min_order,omitempty"`
	MaxDiscount    *int64     `json:"max_discount,omitempty"`
	Budget         *int64     `json:"budget,omitempty"`
	UsageLimit     *int       `json:"usage_limit,omitempty"`
	CouponCode     *string    `json:"coupon_code,omitempty"`
	ApplicableTo   *string    `json:"applicable_to,omitempty"`
	TargetAudience *string    `json:"target_audience,omitempty"`
	StartsAt       *time.Time `json:"starts_at,omitempty"`
	EndsAt         *time.Time `json:"ends_at,omitempty"`
	IsActive       *bool      `json:"is_active,omitempty"`
}

// ── Profitability ───────────────────────────────────────────────────

type ProfitabilityDayPoint struct {
	Date       string `json:"date"`
	GMV        int64  `json:"gmv"`
	NetRevenue int64  `json:"net_revenue"`
	Orders     int64  `json:"orders"`
}

type ProfitabilitySummary struct {
	TotalGMV             int64                   `json:"total_gmv"`
	TotalCommission      int64                   `json:"total_commission"`
	TotalServiceFees     int64                   `json:"total_service_fees"`
	TotalDeliveryFees    int64                   `json:"total_delivery_fees"`
	TotalDiscounts       int64                   `json:"total_discounts"`
	TotalPayouts         int64                   `json:"total_payouts"`
	PendingPayouts       int64                   `json:"pending_payouts"`
	MerchantGrossPayable int64                   `json:"merchant_gross_payable"`
	TotalRefunds         int64                   `json:"total_refunds"`
	NetRevenue           int64                   `json:"net_revenue"`
	AvgOrderValue        int64                   `json:"avg_order_value"`
	OrderCount           int                     `json:"order_count"`
	ContributionMargin   float64                 `json:"contribution_margin_pct"`
	DailyTrend           []ProfitabilityDayPoint `json:"daily_trend"`
}

// ── Merchant Onboarding Applications ────────────────────────────────

type MerchantApplicationItem struct {
	ID              uuid.UUID  `json:"id"`
	MerchantID      *uuid.UUID `json:"merchant_id,omitempty"`
	UserID          uuid.UUID  `json:"user_id"`
	ApplicantName   string     `json:"applicant_name"`
	ApplicantPhone  string     `json:"applicant_phone"`
	ApplicantEmail  string     `json:"applicant_email"`
	BusinessName    string     `json:"business_name"`
	BusinessType    string     `json:"business_type"`
	CountryCode     string     `json:"country_code"`
	StorePhone      *string    `json:"store_phone,omitempty"`
	FullAddress     *string    `json:"full_address,omitempty"`
	Landmark        *string    `json:"landmark,omitempty"`
	PostalCode      *string    `json:"postal_code,omitempty"`
	StateCode       *string    `json:"state_code,omitempty"`
	Latitude        *float64   `json:"latitude,omitempty"`
	Longitude       *float64   `json:"longitude,omitempty"`
	LogoURL         *string    `json:"logo_url,omitempty"`
	StorePhotoURL   *string    `json:"store_photo_url,omitempty"`
	TradeLicense    *string    `json:"trade_license,omitempty"`
	TINNumber       *string    `json:"tin_number,omitempty"`
	NIDNumber       *string    `json:"nid_number,omitempty"`
	BankName        *string    `json:"bank_name,omitempty"`
	BankAccount     *string    `json:"bank_account,omitempty"`
	BankRouting     *string    `json:"bank_routing,omitempty"`
	MFSProvider     *string    `json:"mfs_provider,omitempty"`
	MFSNumber       *string    `json:"mfs_number,omitempty"`
	Documents       string     `json:"documents"`
	Metadata        string     `json:"metadata,omitempty"`
	Status          string     `json:"status"`
	ReviewerID      *uuid.UUID `json:"reviewer_id,omitempty"`
	ReviewerName    string     `json:"reviewer_name,omitempty"`
	RejectionReason *string    `json:"rejection_reason,omitempty"`
	CorrectionNote  *string    `json:"correction_note,omitempty"`
	LastEditedAt    *time.Time `json:"last_edited_at,omitempty"`
	ReviewedAt      *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type ReviewMerchantApplicationRequest struct {
	Action                 string `json:"action" validate:"required,oneof=approve reject under_review request_changes"`
	Reason                 string `json:"reason,omitempty"`
	Force                  bool   `json:"force,omitempty"`
	PublishWithPendingDocs bool   `json:"publish_with_pending_docs,omitempty"`
	PendingDocsFollowup    bool   `json:"pending_docs_followup,omitempty"`
}

// AdminUpdateMerchantAppRequest lets an admin edit every field of an application.
// nil = leave unchanged; "" (or a null coordinate) = clear the value, except the required
// fields (business name / type / phone / address), which ignore blanks.
type AdminUpdateMerchantAppRequest struct {
	ApplicantName  *string  `json:"applicant_name,omitempty"`
	ApplicantPhone *string  `json:"applicant_phone,omitempty"`
	ApplicantEmail *string  `json:"applicant_email,omitempty"`
	BusinessName   *string  `json:"business_name,omitempty"`
	BusinessType   *string  `json:"business_type,omitempty"`
	CountryCode    *string  `json:"country_code,omitempty"`
	StorePhone     *string  `json:"store_phone,omitempty"`
	FullAddress    *string  `json:"full_address,omitempty"`
	Landmark       *string  `json:"landmark,omitempty"`
	PostalCode     *string  `json:"postal_code,omitempty"`
	StateCode      *string  `json:"state_code,omitempty"`
	Latitude       *float64 `json:"latitude,omitempty"`
	Longitude      *float64 `json:"longitude,omitempty"`
	LogoURL        *string  `json:"logo_url,omitempty"`
	StorePhotoURL  *string  `json:"store_photo_url,omitempty"`
	TradeLicense   *string  `json:"trade_license,omitempty"`
	TINNumber      *string  `json:"tin_number,omitempty"`
	NIDNumber      *string  `json:"nid_number,omitempty"`
	BankName       *string  `json:"bank_name,omitempty"`
	BankAccount    *string  `json:"bank_account,omitempty"`
	BankRouting    *string  `json:"bank_routing,omitempty"`
	MFSProvider    *string  `json:"mfs_provider,omitempty"`
	MFSNumber      *string  `json:"mfs_number,omitempty"`
	CorrectionNote *string  `json:"correction_note,omitempty"`
	EditReason     string   `json:"edit_reason,omitempty"`
}

// ── Ads Manager (3-Level Meta Structure) ───────────────────────────

type CreateAdCampaignRequest struct {
	MerchantID   *uuid.UUID   `json:"merchant_id,omitempty"`
	CountryID    *uuid.UUID   `json:"country_id,omitempty"`
	CurrencyCode string       `json:"currency_code,omitempty"`
	ServiceSlug  *string      `json:"service_slug,omitempty"`
	Name         string       `json:"name" validate:"required,min=2,max=200"`
	Objective   string       `json:"objective" validate:"required,oneof=awareness traffic conversion"`
	BuyingType  string       `json:"buying_type" validate:"omitempty,oneof=auction fixed"`
	BudgetType  string       `json:"budget_type" validate:"omitempty,oneof=adset campaign"`
	BudgetTotal *int64       `json:"budget_total,omitempty"`
	BudgetDaily *int64       `json:"budget_daily,omitempty"`
	Targeting   *models.JSON `json:"targeting,omitempty"`
	Status      string       `json:"status" validate:"omitempty,oneof=active paused draft"`
	StartsAt    *time.Time   `json:"starts_at,omitempty"`
	EndsAt      *time.Time   `json:"ends_at,omitempty"`
}

type UpdateAdCampaignRequest struct {
	MerchantID   *uuid.UUID   `json:"merchant_id,omitempty"`
	CountryID    *uuid.UUID   `json:"country_id,omitempty"`
	CurrencyCode *string      `json:"currency_code,omitempty"`
	ServiceSlug  *string      `json:"service_slug,omitempty"`
	Name         *string      `json:"name,omitempty" validate:"omitempty,min=2,max=200"`
	Objective   *string      `json:"objective,omitempty" validate:"omitempty,oneof=awareness traffic conversion"`
	BuyingType  *string      `json:"buying_type,omitempty" validate:"omitempty,oneof=auction fixed"`
	BudgetType  *string      `json:"budget_type,omitempty" validate:"omitempty,oneof=adset campaign"`
	Status      *string      `json:"status,omitempty" validate:"omitempty,oneof=active paused draft archived completed"`
	BudgetTotal *int64       `json:"budget_total,omitempty"`
	BudgetDaily *int64       `json:"budget_daily,omitempty"`
	Targeting   *models.JSON `json:"targeting,omitempty"`
	StartsAt    *time.Time   `json:"starts_at,omitempty"`
	EndsAt      *time.Time   `json:"ends_at,omitempty"`
}

type CreateAdSetRequest struct {
	CampaignID   uuid.UUID   `json:"campaign_id" validate:"required"`
	MerchantID   *uuid.UUID  `json:"merchant_id,omitempty"`
	CountryID    *uuid.UUID  `json:"country_id,omitempty"`
	CurrencyCode string      `json:"currency_code,omitempty"`
	ServiceSlug  *string     `json:"service_slug,omitempty"`
	Name         string      `json:"name" validate:"required,min=2,max=255"`
	Status       string      `json:"status" validate:"omitempty,oneof=active paused draft"`
	BidModel     string      `json:"bid_model" validate:"required,oneof=cpc cpm cpa"`
	BidAmount    int64       `json:"bid_amount" validate:"gte=1"`
	BudgetType   string      `json:"budget_type" validate:"required,oneof=daily lifetime"`
	Budget       int64       `json:"budget" validate:"gte=1"`
	Placements   models.JSON `json:"placements"`
	AudienceType string      `json:"audience_type" validate:"required,oneof=core behavioral retargeting lookalike"`
	Targeting    models.JSON `json:"targeting"`
	StartsAt     *time.Time  `json:"starts_at,omitempty"`
	EndsAt       *time.Time  `json:"ends_at,omitempty"`
}

type UpdateAdSetRequest struct {
	CountryID    *uuid.UUID   `json:"country_id,omitempty"`
	CurrencyCode *string      `json:"currency_code,omitempty"`
	ServiceSlug  *string      `json:"service_slug,omitempty"`
	Name         *string      `json:"name,omitempty" validate:"omitempty,min=2,max=255"`
	Status       *string      `json:"status,omitempty" validate:"omitempty,oneof=active paused draft archived"`
	BidModel     *string      `json:"bid_model,omitempty" validate:"omitempty,oneof=cpc cpm cpa"`
	BidAmount    *int64       `json:"bid_amount,omitempty" validate:"omitempty,gte=1"`
	BudgetType   *string      `json:"budget_type,omitempty" validate:"omitempty,oneof=daily lifetime"`
	Budget       *int64       `json:"budget,omitempty" validate:"omitempty,gte=1"`
	Placements   *models.JSON `json:"placements,omitempty"`
	AudienceType *string      `json:"audience_type,omitempty" validate:"omitempty,oneof=core behavioral retargeting lookalike"`
	Targeting    *models.JSON `json:"targeting,omitempty"`
	StartsAt     *time.Time   `json:"starts_at,omitempty"`
	EndsAt       *time.Time   `json:"ends_at,omitempty"`
}

type CreateAdRequest struct {
	CampaignID    uuid.UUID   `json:"campaign_id" validate:"required"`
	AdSetID       uuid.UUID   `json:"ad_set_id" validate:"required"`
	MerchantID    *uuid.UUID  `json:"merchant_id,omitempty"`
	Name          string      `json:"name" validate:"required,min=2,max=255"`
	Status        string      `json:"status" validate:"omitempty,oneof=active paused draft"`
	Format        string      `json:"format" validate:"required,oneof=single_image carousel text_banner video"`
	Headline      *string     `json:"headline,omitempty"`
	Body          *string     `json:"body,omitempty"`
	MediaURL      *string     `json:"media_url,omitempty"`
	CarouselCards models.JSON `json:"carousel_cards,omitempty"`
	CTAText       *string     `json:"cta_text,omitempty"`
	CTALink       *string     `json:"cta_link,omitempty"`
	StylePreset   *string     `json:"style_preset,omitempty"`
}

type UpdateAdRequest struct {
	Name          *string      `json:"name,omitempty" validate:"omitempty,min=2,max=255"`
	Status        *string      `json:"status,omitempty" validate:"omitempty,oneof=active paused draft archived"`
	Format        *string      `json:"format,omitempty" validate:"omitempty,oneof=single_image carousel text_banner video"`
	Headline      *string      `json:"headline,omitempty"`
	Body          *string      `json:"body,omitempty"`
	MediaURL      *string      `json:"media_url,omitempty"`
	CarouselCards *models.JSON `json:"carousel_cards,omitempty"`
	CTAText       *string      `json:"cta_text,omitempty"`
	CTALink       *string      `json:"cta_link,omitempty"`
	StylePreset   *string      `json:"style_preset,omitempty"`
}
