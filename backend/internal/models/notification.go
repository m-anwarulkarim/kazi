package models

import (
	"time"

	"github.com/google/uuid"
)

type Notification struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	CreatedAt time.Time  `gorm:"primaryKey;default:now()" json:"created_at"`
	UserID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	Type      string     `gorm:"size:30;not null" json:"type"`
	Title     string     `gorm:"size:200;not null" json:"title"`
	Body      string     `gorm:"type:text;not null" json:"body"`
	Data      JSON       `gorm:"type:jsonb" json:"data,omitempty"`
	Channel   *string    `gorm:"size:20" json:"channel,omitempty"`
	IsRead    bool       `gorm:"default:false" json:"is_read"`
	ReadAt    *time.Time `json:"read_at,omitempty"`
	SentAt    *time.Time `json:"sent_at,omitempty"`
}

func (Notification) TableName() string { return "notifications" }

// Notification type constants.
const (
	NotifTypeZoneReassignment = "ZONE_REASSIGNMENT"
)

type NotificationTemplate struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Slug          string    `gorm:"size:100;uniqueIndex;not null" json:"slug"`
	TitleTemplate string    `gorm:"type:text;not null" json:"title_template"`
	BodyTemplate  string    `gorm:"type:text;not null" json:"body_template"`
	Channels      StringArr `gorm:"type:varchar(20)[]" json:"channels,omitempty"`
	IsActive      bool      `gorm:"default:true" json:"is_active"`
	CreatedAt     time.Time `gorm:"default:now()" json:"created_at"`
}

func (NotificationTemplate) TableName() string { return "notification_templates" }

type NotificationPreference struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID          uuid.UUID `gorm:"type:uuid;not null;uniqueIndex" json:"user_id"`
	PushEnabled     bool      `gorm:"default:true" json:"push_enabled"`
	SMSEnabled      bool      `gorm:"default:true;column:sms_enabled" json:"sms_enabled"`
	EmailEnabled    bool      `gorm:"default:true" json:"email_enabled"`
	WhatsappEnabled bool      `gorm:"default:false" json:"whatsapp_enabled"`
	QuietHours      JSON      `gorm:"type:jsonb" json:"quiet_hours,omitempty"`
	DisabledTypes   StringArr `gorm:"type:varchar[]" json:"disabled_types,omitempty"`
	UpdatedAt       time.Time `gorm:"default:now()" json:"updated_at"`
}

func (NotificationPreference) TableName() string { return "notification_preferences" }

type PushToken struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Token     string    `gorm:"type:text;not null" json:"token"`
	Platform  *string   `gorm:"size:10" json:"platform,omitempty"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `gorm:"default:now()" json:"created_at"`
	UpdatedAt time.Time `gorm:"default:now()" json:"updated_at"`
}

func (PushToken) TableName() string { return "push_tokens" }
