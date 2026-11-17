package referral

import (
	"time"

	"github.com/google/uuid"
)

type Referral struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ReferrerID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"referrer_id"`
	RefereeID    *uuid.UUID `gorm:"type:uuid;index" json:"referee_id,omitempty"`
	Code         string     `gorm:"size:20;uniqueIndex;not null" json:"code"`
	Status       string     `gorm:"size:20;default:'pending'" json:"status"`
	RewardPoints int        `gorm:"default:0" json:"reward_points"`
	CreatedAt    time.Time  `gorm:"default:now()" json:"created_at"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
}

func (Referral) TableName() string { return "referrals" }
