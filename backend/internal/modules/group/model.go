package group

import (
	"time"

	"github.com/google/uuid"
)

type GroupAccount struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name         string    `gorm:"size:100;not null" json:"name"`
	Type         string    `gorm:"size:20;not null" json:"type"`
	OwnerID      uuid.UUID `gorm:"type:uuid;not null;index" json:"owner_id"`
	BudgetLimit  int64     `gorm:"default:0" json:"budget_limit"`
	BillingCycle string    `gorm:"size:20;default:'monthly'" json:"billing_cycle"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time `gorm:"default:now()" json:"created_at"`
	UpdatedAt    time.Time `gorm:"default:now()" json:"updated_at"`

	Members []GroupMember `gorm:"foreignKey:GroupID" json:"members,omitempty"`
}

func (GroupAccount) TableName() string { return "group_accounts" }

type GroupMember struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	GroupID       uuid.UUID `gorm:"type:uuid;not null;index" json:"group_id"`
	UserID        uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Role          string    `gorm:"size:20;default:'member'" json:"role"`
	SpendingLimit int64     `gorm:"default:0" json:"spending_limit"`
	TotalSpent    int64     `gorm:"default:0" json:"total_spent"`
	Status        string    `gorm:"size:20;default:'active'" json:"status"`
	JoinedAt      time.Time `gorm:"default:now()" json:"joined_at"`
}

func (GroupMember) TableName() string { return "group_members" }
