package models

import (
	"time"

	"github.com/google/uuid"
)

type Role struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name        string    `gorm:"size:50;uniqueIndex;not null" json:"name"`
	Description *string   `gorm:"type:text" json:"description,omitempty"`
	Permissions StringArr `gorm:"type:varchar[];not null" json:"permissions"`
	IsSystem    bool      `gorm:"default:false" json:"is_system"`
	CreatedAt   time.Time `gorm:"default:now()" json:"created_at"`
}

func (Role) TableName() string { return "roles" }

type UserRole struct {
	UserID    uuid.UUID  `gorm:"type:uuid;primaryKey" json:"user_id"`
	RoleID    uuid.UUID  `gorm:"type:uuid;primaryKey" json:"role_id"`
	CityID    *uuid.UUID `gorm:"type:uuid" json:"city_id,omitempty"`
	GrantedBy *uuid.UUID `gorm:"type:uuid" json:"granted_by,omitempty"`
	GrantedAt time.Time  `gorm:"default:now()" json:"granted_at"`

	Role *Role `gorm:"foreignKey:RoleID" json:"role,omitempty"`
}

func (UserRole) TableName() string { return "user_roles" }

type AuditLog struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	CreatedAt    time.Time  `gorm:"primaryKey;default:now()" json:"created_at"`
	UserID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	Action       string     `gorm:"size:50;not null" json:"action"`
	ResourceType *string    `gorm:"size:30" json:"resource_type,omitempty"`
	ResourceID   *uuid.UUID `gorm:"type:uuid" json:"resource_id,omitempty"`
	OldValue     JSON       `gorm:"type:jsonb" json:"old_value,omitempty"`
	NewValue     JSON       `gorm:"type:jsonb" json:"new_value,omitempty"`
	IPAddress    *string    `gorm:"type:inet;column:ip_address" json:"ip_address,omitempty"`
	UserAgent    *string    `gorm:"type:text" json:"user_agent,omitempty"`
}

func (AuditLog) TableName() string { return "audit_logs" }
