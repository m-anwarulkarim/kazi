package models

import (
	"time"

	"github.com/google/uuid"
)

type APIKey struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID  *uuid.UUID `gorm:"type:uuid;index" json:"merchant_id,omitempty"`
	Name        *string    `gorm:"size:100" json:"name,omitempty"`
	KeyHash     string     `gorm:"size:255;not null" json:"-"`
	KeyPrefix   string     `gorm:"size:10;not null;index" json:"key_prefix"`
	Permissions StringArr  `gorm:"type:varchar[]" json:"permissions,omitempty"`
	RateLimit   int        `gorm:"default:1000" json:"rate_limit"`
	IsActive    bool       `gorm:"default:true" json:"is_active"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedAt   time.Time  `gorm:"default:now()" json:"created_at"`
}

func (APIKey) TableName() string { return "api_keys" }

type Webhook struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"merchant_id"`
	URL           string     `gorm:"size:500;not null;column:url" json:"url"`
	Events        StringArr  `gorm:"type:varchar[];not null" json:"events"`
	SecretHash    *string    `gorm:"size:255" json:"-"`
	IsActive      bool       `gorm:"default:true" json:"is_active"`
	LastTriggered *time.Time `json:"last_triggered,omitempty"`
	FailureCount  int        `gorm:"default:0" json:"failure_count"`
	CreatedAt     time.Time  `gorm:"default:now()" json:"created_at"`
}

func (Webhook) TableName() string { return "webhooks" }

type MiniApp struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	DeveloperID  uuid.UUID `gorm:"type:uuid;not null;index" json:"developer_id"`
	Name         string    `gorm:"size:100;not null" json:"name"`
	Slug         *string   `gorm:"size:100;uniqueIndex" json:"slug,omitempty"`
	Description  *string   `gorm:"type:text" json:"description,omitempty"`
	IconURL      *string   `gorm:"size:500;column:icon_url" json:"icon_url,omitempty"`
	AppURL       *string   `gorm:"size:500;column:app_url" json:"app_url,omitempty"`
	Permissions  StringArr `gorm:"type:varchar[]" json:"permissions,omitempty"`
	Status       string    `gorm:"size:20;default:'review'" json:"status"`
	InstallCount int       `gorm:"default:0" json:"install_count"`
	CreatedAt    time.Time `gorm:"default:now()" json:"created_at"`
}

func (MiniApp) TableName() string { return "mini_apps" }
