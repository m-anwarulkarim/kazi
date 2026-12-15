package admin

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

// ── Commission Rules ────────────────────────────────────────────────

type CommissionRule struct {
	ID                  uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name                string      `gorm:"size:200;not null" json:"name"`
	RuleType            string      `gorm:"size:30;not null;default:'global'" json:"rule_type"`
	CalcType            string      `gorm:"size:20;not null;default:'percentage';column:calc_type" json:"calc_type"`
	TierBasis           string      `gorm:"size:16;not null;default:'amount';column:tier_basis" json:"tier_basis"`
	FlatAmount          int64       `gorm:"not null;default:0;column:flat_amount" json:"flat_amount"`
	ApplyPer            string      `gorm:"size:10;not null;default:'order';column:apply_per" json:"apply_per"`
	Tiers               models.JSON `gorm:"type:jsonb;default:'[]';column:tiers" json:"tiers"`
	CountryID           *uuid.UUID  `gorm:"type:uuid;column:country_id" json:"country_id,omitempty"`
	CountryName         string      `gorm:"->;column:country_name" json:"country_name,omitempty"`
	CountryCode         string      `gorm:"->;column:country_code" json:"country_code,omitempty"`
	CityName            string      `gorm:"size:120;column:city_name" json:"city_name,omitempty"`
	ZoneID              *uuid.UUID  `gorm:"type:uuid" json:"zone_id,omitempty"`
	ZoneName            string      `gorm:"->;column:zone_name" json:"zone_name,omitempty"`
	MerchantID          *uuid.UUID  `gorm:"type:uuid" json:"merchant_id,omitempty"`
	MerchantName        string      `gorm:"->;column:merchant_name" json:"merchant_name,omitempty"`
	MerchantLogo        string      `gorm:"->;column:merchant_logo" json:"merchant_logo,omitempty"`
	Currency            string      `gorm:"->;column:currency" json:"currency,omitempty"`
	CategoryID          *uuid.UUID  `gorm:"type:uuid" json:"category_id,omitempty"`
	CategoryName        string      `gorm:"->;column:category_name" json:"category_name,omitempty"`
	ProductID           *uuid.UUID  `gorm:"type:uuid;column:product_id" json:"product_id,omitempty"`
	ProductName         string      `gorm:"->;column:product_name" json:"product_name,omitempty"`
	ProductCategoryID   *uuid.UUID  `gorm:"type:uuid;column:product_category_id" json:"product_category_id,omitempty"`
	ProductCategoryName string      `gorm:"->;column:product_category_name" json:"product_category_name,omitempty"`
	CommissionPct       float64     `gorm:"type:numeric(5,2);not null" json:"commission_pct"`
	ServiceFee          int64       `gorm:"not null;default:0" json:"service_fee"`
	MinOrder            int64       `gorm:"not null;default:0" json:"min_order"`
	IsActive            bool        `gorm:"default:true" json:"is_active"`
	Priority            int         `gorm:"not null;default:0" json:"priority"`
	StartsAt            *time.Time  `json:"starts_at,omitempty"`
	EndsAt              *time.Time  `json:"ends_at,omitempty"`
	CreatedBy           *uuid.UUID  `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt           time.Time   `gorm:"default:now()" json:"created_at"`
	UpdatedAt           time.Time   `gorm:"default:now()" json:"updated_at"`
}

func (CommissionRule) TableName() string { return "commission_rules" }

type MerchantCommissionRequest struct {
	ID                 uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID         uuid.UUID   `gorm:"type:uuid;not null" json:"merchant_id"`
	MerchantName       string      `gorm:"->;column:merchant_name" json:"merchant_name,omitempty"`
	RequestedBy        uuid.UUID   `gorm:"type:uuid;not null" json:"requested_by"`
	RequesterName      string      `gorm:"->;column:requester_name" json:"requester_name,omitempty"`
	Scope              string      `gorm:"size:20;not null" json:"scope"` // merchant | category | product
	CategoryID         *uuid.UUID  `gorm:"type:uuid" json:"category_id,omitempty"`
	CategoryName       string      `gorm:"->;column:category_name" json:"category_name,omitempty"`
	ProductID          *uuid.UUID  `gorm:"type:uuid" json:"product_id,omitempty"`
	ProductName        string      `gorm:"->;column:product_name" json:"product_name,omitempty"`
	ProposedCalcType   string      `gorm:"size:20;not null" json:"proposed_calc_type"`
	ProposedTierBasis  string      `gorm:"size:16;not null;default:'amount';column:proposed_tier_basis" json:"proposed_tier_basis"`
	ProposedPct        *float64    `gorm:"type:numeric(5,2)" json:"proposed_pct,omitempty"`
	ProposedFlatAmount int64       `gorm:"default:0" json:"proposed_flat_amount"`
	ProposedApplyPer   string      `gorm:"size:10;default:'order'" json:"proposed_apply_per"`
	ProposedTiers      models.JSON `gorm:"type:jsonb;default:'[]'" json:"proposed_tiers"`
	Reason             string      `gorm:"type:text;not null" json:"reason"`
	Status             string      `gorm:"size:20;not null;default:'pending'" json:"status"`
	AdminNote          *string     `gorm:"type:text" json:"admin_note,omitempty"`
	ReviewedBy         *uuid.UUID  `gorm:"type:uuid" json:"reviewed_by,omitempty"`
	ReviewedAt         *time.Time  `json:"reviewed_at,omitempty"`
	AppliedRuleID      *uuid.UUID  `gorm:"type:uuid" json:"applied_rule_id,omitempty"`
	CreatedAt          time.Time   `gorm:"default:now()" json:"created_at"`
	UpdatedAt          time.Time   `gorm:"default:now()" json:"updated_at"`
}

func (MerchantCommissionRequest) TableName() string { return "merchant_commission_requests" }

// ── Admin Roles (RBAC) ─────────────────────────────────────────────

type AdminRole struct {
	ID          uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name        string      `gorm:"size:50;uniqueIndex;not null" json:"name"`
	DisplayName string      `gorm:"size:100;not null" json:"display_name"`
	Description *string     `gorm:"type:text" json:"description,omitempty"`
	Permissions models.JSON `gorm:"type:jsonb;default:'[]'" json:"permissions"`
	IsSystem    bool        `gorm:"default:false" json:"is_system"`
	CreatedAt   time.Time   `gorm:"default:now()" json:"created_at"`
	UpdatedAt   time.Time   `gorm:"default:now()" json:"updated_at"`
}

func (AdminRole) TableName() string { return "admin_roles" }

type AdminUserRole struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID     uuid.UUID  `gorm:"type:uuid;not null" json:"user_id"`
	RoleID     uuid.UUID  `gorm:"type:uuid;not null" json:"role_id"`
	AssignedBy *uuid.UUID `gorm:"type:uuid" json:"assigned_by,omitempty"`
	CreatedAt  time.Time  `gorm:"default:now()" json:"created_at"`

	User *models.User `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Role *AdminRole   `gorm:"foreignKey:RoleID" json:"role,omitempty"`
}

func (AdminUserRole) TableName() string { return "admin_user_roles" }

// ── Approval Workflows ──────────────────────────────────────────────

type ApprovalRequest struct {
	ID                uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	RequestType       string      `gorm:"size:50;not null" json:"request_type"`
	ReferenceID       *uuid.UUID  `gorm:"type:uuid" json:"reference_id,omitempty"`
	ReferenceType     *string     `gorm:"size:50" json:"reference_type,omitempty"`
	Title             string      `gorm:"size:300;not null" json:"title"`
	Description       *string     `gorm:"type:text" json:"description,omitempty"`
	Amount            int64       `gorm:"default:0" json:"amount"`
	CountryID         *uuid.UUID  `gorm:"type:uuid;column:country_id" json:"country_id,omitempty"`
	CurrencyCode      string      `gorm:"size:8;column:currency_code;default:'BDT'" json:"currency_code"`
	RequestedBy       uuid.UUID   `gorm:"type:uuid;not null" json:"requested_by"`
	Status            string      `gorm:"size:20;not null;default:'pending'" json:"status"`
	RequiredApprovals int         `gorm:"not null;default:2" json:"required_approvals"`
	CurrentApprovals  int         `gorm:"not null;default:0" json:"current_approvals"`
	Metadata          models.JSON `gorm:"type:jsonb;default:'{}'" json:"metadata"`
	ExpiresAt         *time.Time  `json:"expires_at,omitempty"`
	ResolvedAt        *time.Time  `json:"resolved_at,omitempty"`
	ExecutedAt        *time.Time  `gorm:"column:executed_at" json:"executed_at,omitempty"`
	ExecutionNote     *string     `gorm:"type:text;column:execution_note" json:"execution_note,omitempty"`
	CreatedAt         time.Time   `gorm:"default:now()" json:"created_at"`
	UpdatedAt         time.Time   `gorm:"default:now()" json:"updated_at"`

	Requester *models.User   `gorm:"foreignKey:RequestedBy" json:"requester,omitempty"`
	Votes     []ApprovalVote `gorm:"foreignKey:RequestID" json:"votes,omitempty"`
}

func (ApprovalRequest) TableName() string { return "approval_requests" }

type ApprovalVote struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	RequestID uuid.UUID `gorm:"type:uuid;not null" json:"request_id"`
	VoterID   uuid.UUID `gorm:"type:uuid;not null" json:"voter_id"`
	Vote      string    `gorm:"size:10;not null" json:"vote"`
	Comment   *string   `gorm:"type:text" json:"comment,omitempty"`
	CreatedAt time.Time `gorm:"default:now()" json:"created_at"`

	Voter *models.User `gorm:"foreignKey:VoterID" json:"voter,omitempty"`
}

func (ApprovalVote) TableName() string { return "approval_votes" }

// ── Surge Pricing ───────────────────────────────────────────────────

type SurgeZone struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ZoneID           *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	ZoneName         string     `gorm:"->;column:zone_name" json:"zone_name,omitempty"`
	Name             string     `gorm:"size:200;not null" json:"name"`
	Multiplier       float64    `gorm:"type:numeric(3,1);not null;default:1.0" json:"multiplier"`
	SurgeMultiplier  float64    `gorm:"type:numeric(4,2);not null;default:1.00" json:"surge_multiplier"`
	Reason           *string    `gorm:"size:200" json:"reason,omitempty"`
	IsActive         bool       `gorm:"default:false" json:"is_active"`
	AutoTrigger      bool       `gorm:"default:false" json:"auto_trigger"`
	TriggerThreshold *int       `json:"trigger_threshold,omitempty"`
	StartsAt         *time.Time `json:"starts_at,omitempty"`
	EndsAt           *time.Time `json:"ends_at,omitempty"`
	CreatedBy        *uuid.UUID `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt        time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (SurgeZone) TableName() string { return "surge_zones" }

// ── Dynamic Pricing Config ──────────────────────────────────────────

type PricingConfig struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name            string     `gorm:"size:200;not null" json:"name"`
	ConfigType      string     `gorm:"size:30;not null;default:'delivery'" json:"config_type"`
	BaseFare        int64      `gorm:"not null;default:3000" json:"base_fare"`
	PerKmRate       int64      `gorm:"not null;default:500" json:"per_km_rate"`
	PerMinRate      int64      `gorm:"not null;default:200" json:"per_min_rate"`
	MinFare         int64      `gorm:"not null;default:2000" json:"min_fare"`
	MaxFare         *int64     `json:"max_fare,omitempty"`
	RainMultiplier  float64    `gorm:"type:numeric(4,2);not null;default:1.20" json:"rain_multiplier"`
	NightMultiplier float64    `gorm:"type:numeric(4,2);not null;default:1.15" json:"night_multiplier"`
	PeakMultiplier  float64    `gorm:"type:numeric(4,2);not null;default:1.30" json:"peak_multiplier"`
	ZoneID          *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	ZoneName        string     `gorm:"->;column:zone_name" json:"zone_name,omitempty"`
	IsActive        bool       `gorm:"default:true" json:"is_active"`
	CreatedBy       *uuid.UUID `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt       time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (PricingConfig) TableName() string { return "pricing_configs" }

// ── Refund Claims ───────────────────────────────────────────────────

type RefundClaim struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SupportTicketID uuid.UUID  `gorm:"type:uuid;not null" json:"support_ticket_id"`
	OrderID         uuid.UUID  `gorm:"type:uuid;not null" json:"order_id"`
	UserID          uuid.UUID  `gorm:"type:uuid;not null" json:"user_id"`
	Amount          int64      `gorm:"column:requested_amount;not null" json:"amount"`
	ApprovedAmount  int64      `gorm:"column:approved_amount;default:0" json:"approved_amount"`
	Reason          string     `gorm:"type:text" json:"reason"`
	Status          string     `gorm:"size:30;not null;default:'pending'" json:"status"`
	RefundMethod    string     `gorm:"size:30;default:'wallet'" json:"refund_method"`
	ReviewNotes     *string    `gorm:"type:text" json:"review_notes,omitempty"`
	ReviewedBy      *uuid.UUID `gorm:"column:approved_by_id;type:uuid" json:"reviewed_by,omitempty"`
	RefundedAt      *time.Time `gorm:"column:credited_at" json:"refunded_at,omitempty"`
	CreatedAt       time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"default:now()" json:"updated_at"`

	User *models.User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (RefundClaim) TableName() string { return "refund_claims" }

// ── Support Tickets ─────────────────────────────────────────────────

type SupportTicket struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TicketNumber string     `gorm:"size:20;uniqueIndex;not null" json:"ticket_number"`
	UserID       uuid.UUID  `gorm:"type:uuid;not null" json:"user_id"`
	OrderID      *uuid.UUID `gorm:"type:uuid" json:"order_id,omitempty"`
	Category     string     `gorm:"size:50;not null;default:'general'" json:"category"`
	Subject      string     `gorm:"size:300;not null" json:"subject"`
	Description  string     `gorm:"type:text;not null" json:"description"`
	Priority     string     `gorm:"size:20;not null;default:'medium'" json:"priority"`
	Status       string     `gorm:"size:20;not null;default:'open'" json:"status"`
	AssignedTo   *uuid.UUID `gorm:"type:uuid" json:"assigned_to,omitempty"`
	ResolvedAt   *time.Time `json:"resolved_at,omitempty"`
	CreatedAt    time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"default:now()" json:"updated_at"`

	User     *models.User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Messages []SupportTicketMessage `gorm:"foreignKey:TicketID" json:"messages,omitempty"`
}

func (SupportTicket) TableName() string { return "support_tickets" }

type SupportTicketMessage struct {
	ID          uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TicketID    uuid.UUID   `gorm:"type:uuid;not null" json:"ticket_id"`
	SenderID    uuid.UUID   `gorm:"type:uuid;not null" json:"sender_id"`
	IsAdmin     bool        `gorm:"not null;default:false" json:"is_admin"`
	Message     string      `gorm:"type:text;not null" json:"message"`
	Attachments models.JSON `gorm:"type:jsonb;default:'[]'" json:"attachments"`
	CreatedAt   time.Time   `gorm:"default:now()" json:"created_at"`

	Sender *models.User `gorm:"foreignKey:SenderID" json:"sender,omitempty"`
}

func (SupportTicketMessage) TableName() string { return "support_ticket_messages" }

// ── Campaigns ───────────────────────────────────────────────────────

type Campaign struct {
	ID             uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name           string      `gorm:"size:200;not null" json:"name"`
	CampaignType   string      `gorm:"size:30;not null;default:'discount'" json:"campaign_type"`
	Description    *string     `gorm:"type:text" json:"description,omitempty"`
	DiscountType   string      `gorm:"size:20;default:'percentage'" json:"discount_type"`
	DiscountValue  int         `gorm:"not null;default:0" json:"discount_value"`
	MinOrder       int64       `gorm:"not null;default:0" json:"min_order"`
	MaxDiscount    *int64      `json:"max_discount,omitempty"`
	Budget         int64       `gorm:"default:0" json:"budget"`
	Spent          int64       `gorm:"not null;default:0" json:"spent"`
	UsageLimit     *int        `json:"usage_limit,omitempty"`
	UsedCount      int         `gorm:"not null;default:0" json:"used_count"`
	CouponCode     *string     `gorm:"size:50" json:"coupon_code,omitempty"`
	TargetAudience string      `gorm:"size:30;default:'all'" json:"target_audience"`
	ZoneIDs        models.JSON `gorm:"type:jsonb;default:'[]'" json:"zone_ids"`
	MerchantIDs    models.JSON `gorm:"type:jsonb;default:'[]'" json:"merchant_ids"`
	IsActive       bool        `gorm:"default:true" json:"is_active"`
	StartsAt       time.Time   `gorm:"not null" json:"starts_at"`
	EndsAt         time.Time   `gorm:"not null" json:"ends_at"`
	CreatedBy      *uuid.UUID  `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt      time.Time   `gorm:"default:now()" json:"created_at"`
	UpdatedAt      time.Time   `gorm:"default:now()" json:"updated_at"`

	// Geo/catalog scoping (migration 000141). Distinct from the pre-existing
	// ZoneIDs JSONB array above, which targets multiple zones; these are the
	// campaign's single primary country/zone/vertical/service, used for indexed
	// filtering and reporting.
	CountryID  *uuid.UUID `gorm:"type:uuid" json:"country_id,omitempty"`
	ZoneID     *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	VerticalID *uuid.UUID `gorm:"type:uuid" json:"vertical_id,omitempty"`
	ServiceID  *uuid.UUID `gorm:"type:uuid" json:"service_id,omitempty"`

	Country  *models.Country  `gorm:"foreignKey:CountryID" json:"country,omitempty"`
	Zone     *models.Zone     `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
	Vertical *models.Vertical `gorm:"foreignKey:VerticalID" json:"vertical,omitempty"`
	Service  *models.Service  `gorm:"foreignKey:ServiceID" json:"service,omitempty"`
}

func (Campaign) TableName() string { return "campaigns" }

// ── Anomaly Alerts ──────────────────────────────────────────────────

type AnomalyAlert struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	AlertType      string     `gorm:"size:50;not null" json:"alert_type"`
	Severity       string     `gorm:"size:20;not null;default:'warning'" json:"severity"`
	Title          string     `gorm:"size:300;not null" json:"title"`
	Description    *string    `gorm:"type:text" json:"description,omitempty"`
	MetricName     *string    `gorm:"size:100" json:"metric_name,omitempty"`
	ExpectedValue  *float64   `gorm:"type:numeric(12,2)" json:"expected_value,omitempty"`
	ActualValue    *float64   `gorm:"type:numeric(12,2)" json:"actual_value,omitempty"`
	ZoneID         *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	IsAcknowledged bool       `gorm:"default:false" json:"is_acknowledged"`
	AcknowledgedBy *uuid.UUID `gorm:"type:uuid" json:"acknowledged_by,omitempty"`
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
	CreatedAt      time.Time  `gorm:"default:now()" json:"created_at"`
	// Status and Metadata are written by the order/dispatch services (migration 000221).
	Status   string          `gorm:"size:20;default:'open'" json:"status"`
	Metadata json.RawMessage `gorm:"type:jsonb" json:"metadata,omitempty"`
}

func (AnomalyAlert) TableName() string { return "anomaly_alerts" }

// AnomalyAlertQuery filters the alert list; the zero value returns the newest alerts of any kind.
type AnomalyAlertQuery struct {
	Acknowledged *bool
	AlertType    string
	Limit        int
}
