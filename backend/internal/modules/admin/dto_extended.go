package admin

import (
	"time"

	"github.com/google/uuid"
)

// ── Commission Rules ────────────────────────────────────────────────

type CreateCommissionRuleRequest struct {
	Name          string     `json:"name" validate:"required,min=2"`
	RuleType      string     `json:"rule_type" validate:"required,oneof=global zone merchant category"`
	ZoneID        *uuid.UUID `json:"zone_id,omitempty"`
	MerchantID    *uuid.UUID `json:"merchant_id,omitempty"`
	CategoryID    *uuid.UUID `json:"category_id,omitempty"`
	CommissionPct float64    `json:"commission_pct" validate:"required,min=0,max=100"`
	ServiceFee    int64      `json:"service_fee"`
	MinOrder      int64      `json:"min_order"`
	Priority      int        `json:"priority"`
	StartsAt      *time.Time `json:"starts_at,omitempty"`
	EndsAt        *time.Time `json:"ends_at,omitempty"`
}

type UpdateCommissionRuleRequest struct {
	Name          string  `json:"name,omitempty"`
	CommissionPct *float64 `json:"commission_pct,omitempty"`
	ServiceFee    *int64  `json:"service_fee,omitempty"`
	IsActive      *bool   `json:"is_active,omitempty"`
	Priority      *int    `json:"priority,omitempty"`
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
	SurgeMultiplier *float64 `json:"surge_multiplier,omitempty"`
	IsActive        *bool    `json:"is_active,omitempty"`
	Reason          string   `json:"reason,omitempty"`
}

// ── Dynamic Pricing ─────────────────────────────────────────────────

type CreatePricingConfigRequest struct {
	Name            string     `json:"name" validate:"required,min=2"`
	ConfigType      string     `json:"config_type" validate:"required,oneof=delivery service_fee platform_fee"`
	BaseFare        int64      `json:"base_fare" validate:"required,min=0"`
	PerKmRate       int64      `json:"per_km_rate" validate:"min=0"`
	PerMinRate      int64      `json:"per_min_rate" validate:"min=0"`
	MinFare         int64      `json:"min_fare" validate:"min=0"`
	MaxFare         *int64     `json:"max_fare,omitempty"`
	RainMultiplier  float64    `json:"rain_multiplier" validate:"min=1.0,max=5.0"`
	NightMultiplier float64    `json:"night_multiplier" validate:"min=1.0,max=5.0"`
	PeakMultiplier  float64    `json:"peak_multiplier" validate:"min=1.0,max=5.0"`
	ZoneID          *uuid.UUID `json:"zone_id,omitempty"`
}

// ── Refund Claims ───────────────────────────────────────────────────

type ReviewRefundRequest struct {
	Status      string `json:"status" validate:"required,oneof=approved rejected"`
	ReviewNotes string `json:"review_notes,omitempty"`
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

// ── Banners ─────────────────────────────────────────────────────────

type CreateBannerRequest struct {
	Title          string     `json:"title" validate:"required,min=2"`
	ImageURL       string     `json:"image_url" validate:"required,url"`
	LinkURL        string     `json:"link_url,omitempty"`
	LinkType       string     `json:"link_type,omitempty"`
	LinkRef        string     `json:"link_ref,omitempty"`
	Position       string     `json:"position" validate:"required,oneof=home_top home_middle category merchant"`
	SortOrder      int        `json:"sort_order"`
	TargetAudience string     `json:"target_audience,omitempty"`
	StartsAt       *time.Time `json:"starts_at,omitempty"`
	EndsAt         *time.Time `json:"ends_at,omitempty"`
}

type UpdateBannerRequest struct {
	Title     string `json:"title,omitempty"`
	IsActive  *bool  `json:"is_active,omitempty"`
	SortOrder *int   `json:"sort_order,omitempty"`
}

// ── Campaigns ───────────────────────────────────────────────────────

type CreateCampaignRequest struct {
	Name           string     `json:"name" validate:"required,min=2"`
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
	TargetAudience string     `json:"target_audience,omitempty"`
	StartsAt       *time.Time `json:"starts_at,omitempty"`
	EndsAt         *time.Time `json:"ends_at,omitempty"`
}

type UpdateCampaignRequest struct {
	IsActive *bool  `json:"is_active,omitempty"`
	Budget   *int64 `json:"budget,omitempty"`
}

// ── Profitability ───────────────────────────────────────────────────

type ProfitabilitySummary struct {
	TotalGMV            int64   `json:"total_gmv"`
	TotalCommission     int64   `json:"total_commission"`
	TotalDeliveryFees   int64   `json:"total_delivery_fees"`
	TotalPayouts        int64   `json:"total_payouts"`
	TotalRefunds        int64   `json:"total_refunds"`
	NetRevenue          int64   `json:"net_revenue"`
	AvgOrderValue       int64   `json:"avg_order_value"`
	OrderCount          int     `json:"order_count"`
	ContributionMargin  float64 `json:"contribution_margin_pct"`
}
