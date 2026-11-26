package referral

import (
	"time"

	"github.com/google/uuid"
)

type Referral struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ReferrerID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"referrer_id"`
	RefereeID        *uuid.UUID `gorm:"type:uuid;index" json:"referee_id,omitempty"`
	Code             string     `gorm:"size:20;uniqueIndex;not null" json:"code"`
	Status           string     `gorm:"size:20;default:'pending'" json:"status"`
	RewardPoints     int        `gorm:"default:0" json:"reward_points"`
	CreatedAt        time.Time  `gorm:"default:now()" json:"created_at"`
	CompletedAt      *time.Time `json:"completed_at,omitempty"`
	ReferrerRole     *string    `gorm:"column:referrer_role;size:20" json:"referrer_role,omitempty"`
	ReferredRole     *string    `gorm:"column:referred_role;size:20" json:"referred_role,omitempty"`
	RewardType       *string    `gorm:"column:reward_type;size:20" json:"reward_type,omitempty"`
	RewardAmount     *int64     `gorm:"column:reward_amount" json:"reward_amount,omitempty"`
	PayoutStatus     string     `gorm:"column:payout_status;size:20;default:'n/a'" json:"payout_status"`
	RefereePhoneHash *string    `gorm:"column:referee_phone_hash;size:64" json:"-"`
	PayoutReference  *string    `gorm:"column:payout_reference;size:100" json:"payout_reference,omitempty"`
	PayoutNotes      *string    `gorm:"column:payout_notes" json:"payout_notes,omitempty"`
	PaidBy           *uuid.UUID `gorm:"column:paid_by;type:uuid" json:"paid_by,omitempty"`
}

func (Referral) TableName() string { return "referrals" }

// AdminListFilter parameters for filtering and searching referrals in admin panel.
type AdminListFilter struct {
	Status       string
	PayoutStatus string
	Search       string
	ReferrerRole string
	ReferredRole string
	Limit        int
	Offset       int
}

// ReferralAnalytics provides aggregated metrics for the referral dashboard.
type ReferralAnalytics struct {
	TotalInvites          int64   `json:"total_invites"`
	TotalConversions      int64   `json:"total_conversions"`
	ConversionRate        float64 `json:"conversion_rate"`
	TotalPointsAwarded    int64   `json:"total_points_awarded"`
	TotalCashAwardedPaisa int64   `json:"total_cash_awarded_paisa"`
	PendingPayoutsCount   int64   `json:"pending_payouts_count"`
	PendingPayoutsPaisa   int64   `json:"pending_payouts_paisa"`
	PaidPayoutsCount      int64   `json:"paid_payouts_count"`
	PaidPayoutsPaisa      int64   `json:"paid_payouts_paisa"`
}

// ReferralRewardRule is an admin-configurable reward tier keyed by (referrer_role, referred_role).
// referrer_role may be the literal role string or "any" (a wildcard matched only when no
// exact-role-pair rule exists — see referralService.matchRewardRule).
type ReferralRewardRule struct {
	ID                uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ReferrerRole      string    `gorm:"column:referrer_role;size:20;not null" json:"referrer_role"`
	ReferredRole      string    `gorm:"column:referred_role;size:20;not null" json:"referred_role"`
	RewardType        string    `gorm:"column:reward_type;size:20;not null" json:"reward_type"`
	RewardAmount      int64     `gorm:"column:reward_amount;not null" json:"reward_amount"`
	QualificationType string    `gorm:"column:qualification_type;size:30;not null" json:"qualification_type"`
	IsActive          bool      `gorm:"column:is_active;default:true" json:"is_active"`
	CreatedAt         time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt         time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (ReferralRewardRule) TableName() string { return "referral_reward_rules" }
