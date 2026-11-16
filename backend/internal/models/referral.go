package models

import (
	"time"

	"github.com/google/uuid"
)

type ReferralCode struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID         uuid.UUID `gorm:"type:uuid;not null;uniqueIndex" json:"user_id"`
	Code           string    `gorm:"size:20;uniqueIndex;not null" json:"code"`
	TotalReferrals int       `gorm:"default:0" json:"total_referrals"`
	TotalEarned    int64     `gorm:"default:0" json:"total_earned"`
	CreatedAt      time.Time `gorm:"default:now()" json:"created_at"`
}

func (ReferralCode) TableName() string { return "referral_codes" }

type Referral struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ReferrerID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"referrer_id"`
	ReferredID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"referred_id"`
	Code           string     `gorm:"size:20;not null" json:"code"`
	ReferrerReward *int64     `json:"referrer_reward,omitempty"`
	ReferredReward *int64     `json:"referred_reward,omitempty"`
	Status         string     `gorm:"size:20;default:'pending'" json:"status"`
	QualifiedAt    *time.Time `json:"qualified_at,omitempty"`
	CreatedAt      time.Time  `gorm:"default:now()" json:"created_at"`
}

func (Referral) TableName() string { return "referrals" }

type CreatorStorefront struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID         uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Name           *string   `gorm:"size:100" json:"name,omitempty"`
	Slug           *string   `gorm:"size:100;uniqueIndex" json:"slug,omitempty"`
	Bio            *string   `gorm:"type:text" json:"bio,omitempty"`
	AvatarURL      *string   `gorm:"size:500;column:avatar_url" json:"avatar_url,omitempty"`
	FollowerCount  int       `gorm:"default:0" json:"follower_count"`
	CommissionRate *float64  `gorm:"type:numeric(5,2)" json:"commission_rate,omitempty"`
	TotalEarned    int64     `gorm:"default:0" json:"total_earned"`
	IsActive       bool      `gorm:"default:true" json:"is_active"`
	CreatedAt      time.Time `gorm:"default:now()" json:"created_at"`
}

func (CreatorStorefront) TableName() string { return "creator_storefronts" }
