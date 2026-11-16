package models

import (
	"time"

	"github.com/google/uuid"
)

type LoyaltyTier struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name       string    `gorm:"size:50;not null" json:"name"`
	NameBn     *string   `gorm:"size:50" json:"name_bn,omitempty"`
	MinPoints  int       `gorm:"not null" json:"min_points"`
	Multiplier float64   `gorm:"type:numeric(3,1);default:1.0" json:"multiplier"`
	Benefits   JSON      `gorm:"type:jsonb" json:"benefits,omitempty"`
	IconURL    *string   `gorm:"size:500;column:icon_url" json:"icon_url,omitempty"`
	SortOrder  *int      `json:"sort_order,omitempty"`
}

func (LoyaltyTier) TableName() string { return "loyalty_tiers" }

type LoyaltyAccount struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID          uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex" json:"user_id"`
	TierID          *uuid.UUID `gorm:"type:uuid" json:"tier_id,omitempty"`
	TotalPoints     int        `gorm:"default:0" json:"total_points"`
	AvailablePoints int        `gorm:"default:0" json:"available_points"`
	LifetimePoints  int        `gorm:"default:0" json:"lifetime_points"`
	TierExpiresAt   *time.Time `json:"tier_expires_at,omitempty"`
	CreatedAt       time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"default:now()" json:"updated_at"`

	Tier *LoyaltyTier `gorm:"foreignKey:TierID" json:"tier,omitempty"`
}

func (LoyaltyAccount) TableName() string { return "loyalty_accounts" }

type LoyaltyTransaction struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	CreatedAt     time.Time  `gorm:"primaryKey;default:now()" json:"created_at"`
	AccountID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"account_id"`
	Type          *string    `gorm:"size:20;column:type" json:"type,omitempty"`
	Points        int        `gorm:"not null" json:"points"`
	BalanceAfter  int        `gorm:"not null" json:"balance_after"`
	ReferenceType *string    `gorm:"size:30" json:"reference_type,omitempty"`
	ReferenceID   *uuid.UUID `gorm:"type:uuid" json:"reference_id,omitempty"`
	Description   *string    `gorm:"type:text" json:"description,omitempty"`
}

func (LoyaltyTransaction) TableName() string { return "loyalty_transactions" }

type GamificationChallenge struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Title        *string    `gorm:"size:200" json:"title,omitempty"`
	TitleBn      *string    `gorm:"size:200" json:"title_bn,omitempty"`
	Description  *string    `gorm:"type:text" json:"description,omitempty"`
	Type         *string    `gorm:"size:20;column:type" json:"type,omitempty"`
	TargetAction *string    `gorm:"size:30" json:"target_action,omitempty"`
	TargetValue  *int       `json:"target_value,omitempty"`
	RewardPoints *int       `json:"reward_points,omitempty"`
	RewardType   *string    `gorm:"size:20" json:"reward_type,omitempty"`
	StartsAt     *time.Time `json:"starts_at,omitempty"`
	EndsAt       *time.Time `json:"ends_at,omitempty"`
	IsActive     bool       `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time  `gorm:"default:now()" json:"created_at"`
}

func (GamificationChallenge) TableName() string { return "gamification_challenges" }

type UserChallengeProgress struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	ChallengeID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"challenge_id"`
	CurrentValue  int        `gorm:"default:0" json:"current_value"`
	IsCompleted   bool       `gorm:"default:false" json:"is_completed"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
	RewardClaimed bool       `gorm:"default:false" json:"reward_claimed"`
	CreatedAt     time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (UserChallengeProgress) TableName() string { return "user_challenge_progress" }
