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

// Banner is a homepage/category promotional banner (table created in migration
// 000031; this is its first GORM model).
type Banner struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Title          string     `gorm:"size:200;not null" json:"title"`
	ImageURL       string     `gorm:"size:500;not null;column:image_url" json:"image_url"`
	LinkURL        *string    `gorm:"size:500;column:link_url" json:"link_url,omitempty"`
	LinkType       string     `gorm:"size:30;default:'url';column:link_type" json:"link_type"`
	LinkRef        *string    `gorm:"size:200;column:link_ref" json:"link_ref,omitempty"`
	Position       string     `gorm:"size:30;not null;default:'home_top'" json:"position"`
	SortOrder      int        `gorm:"default:0" json:"sort_order"`
	IsActive       bool       `gorm:"default:true" json:"is_active"`
	StartsAt       *time.Time `json:"starts_at,omitempty"`
	EndsAt         *time.Time `json:"ends_at,omitempty"`
	TargetAudience string     `gorm:"size:30;default:'all';column:target_audience" json:"target_audience"`
	Impressions    int        `gorm:"default:0" json:"impressions"`
	Clicks         int        `gorm:"default:0" json:"clicks"`
	CreatedBy      *uuid.UUID `gorm:"type:uuid" json:"created_by,omitempty"`
	CreatedAt      time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"default:now()" json:"updated_at"`

	// Geo/catalog scoping (migration 000141).
	CountryID  *uuid.UUID `gorm:"type:uuid" json:"country_id,omitempty"`
	ZoneID     *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	VerticalID *uuid.UUID `gorm:"type:uuid" json:"vertical_id,omitempty"`
	ServiceID  *uuid.UUID `gorm:"type:uuid" json:"service_id,omitempty"`

	Country  *Country  `gorm:"foreignKey:CountryID" json:"country,omitempty"`
	Zone     *Zone     `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
	Vertical *Vertical `gorm:"foreignKey:VerticalID" json:"vertical,omitempty"`
	Service  *Service  `gorm:"foreignKey:ServiceID" json:"service,omitempty"`
}

func (Banner) TableName() string { return "banners" }
