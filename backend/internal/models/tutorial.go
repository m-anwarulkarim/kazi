package models

import (
	"time"

	"github.com/google/uuid"
)

// Tutorial represents a video guide or training module for merchants, riders, or all platform users.
type Tutorial struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Title           string    `gorm:"size:255;not null" json:"title"`
	TitleBn         *string   `gorm:"size:255" json:"title_bn,omitempty"`
	Description     *string   `gorm:"type:text" json:"description,omitempty"`
	DescriptionBn   *string   `gorm:"type:text" json:"description_bn,omitempty"`
	VideoSource     string    `gorm:"size:30;not null;default:'youtube'" json:"video_source"` // 'youtube', 'vimeo', 'direct'
	VideoURL        string    `gorm:"type:text;not null" json:"video_url"`
	VideoID         *string   `gorm:"size:100" json:"video_id,omitempty"`
	ThumbnailURL    *string   `gorm:"type:text" json:"thumbnail_url,omitempty"`
	DurationSeconds int       `gorm:"default:0;not null" json:"duration_seconds"`
	Audience        string    `gorm:"size:20;not null;default:'merchant'" json:"audience"` // 'merchant', 'rider', 'all'
	Category        string    `gorm:"size:50;not null;default:'general'" json:"category"`  // 'onboarding', 'operations', 'finance', 'safety', 'features'
	Tags            StringArr `gorm:"type:text[]" json:"tags,omitempty"`
	ActionLabel     *string   `gorm:"size:100" json:"action_label,omitempty"`
	ActionLabelBn   *string   `gorm:"size:100" json:"action_label_bn,omitempty"`
	ActionURL       *string   `gorm:"size:255" json:"action_url,omitempty"`
	KeyTakeaways    StringArr `gorm:"type:text[]" json:"key_takeaways,omitempty"`
	KeyTakeawaysBn  StringArr `gorm:"type:text[]" json:"key_takeaways_bn,omitempty"`
	SortOrder       int       `gorm:"default:0;not null" json:"sort_order"`
	IsFeatured      bool      `gorm:"default:false;not null" json:"is_featured"`
	IsActive        bool      `gorm:"default:true;not null" json:"is_active"`
	ViewsCount      int       `gorm:"default:0;not null" json:"views_count"`
	Translations    JSON      `gorm:"type:jsonb;default:'{}'" json:"translations,omitempty"`
	CreatedAt       time.Time `gorm:"default:now()" json:"created_at"`
	UpdatedAt       time.Time `gorm:"default:now()" json:"updated_at"`
}

func (Tutorial) TableName() string { return "tutorials" }
