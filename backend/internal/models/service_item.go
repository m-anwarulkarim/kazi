package models

import (
	"time"

	"github.com/google/uuid"
)

// ServiceItem represents a managed service entry that appears on the homepage grid,
// the navbar mega-menu, and optionally the Global section.
// Admin can CRUD these, reorder via sort_order, toggle active/global.
type ServiceItem struct {
	ID               uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Slug             string     `gorm:"size:60;uniqueIndex;not null" json:"slug"`         // e.g. "food", "rides", "turbo-mart"
	Title            string     `gorm:"size:120;not null" json:"title"`                   // English title
	TitleBn          string     `gorm:"size:120" json:"title_bn"`                         // Bengali title
	Subtitle         string     `gorm:"size:255" json:"subtitle"`                         // English subtitle
	SubtitleBn       string     `gorm:"size:255" json:"subtitle_bn"`                      // Bengali subtitle
	Icon             string     `gorm:"size:60;not null" json:"icon"`                     // lucide icon name e.g. "UtensilsCrossed"
	Href             string     `gorm:"size:200;not null" json:"href"`                    // route path e.g. "/food"
	HrefGlobal       string     `gorm:"size:200" json:"href_global"`                      // global route e.g. "/food?mode=global"
	Badge            string     `gorm:"size:30" json:"badge"`                             // e.g. "Popular", "15 min"
	BadgeBn          string     `gorm:"size:30" json:"badge_bn"`                          // Bengali badge
	Accent           string     `gorm:"size:255" json:"accent"`                           // tailwind accent classes
	AccentGlobal     string     `gorm:"size:255" json:"accent_global"`                    // accent for global card
	ImageURL         string     `gorm:"type:text" json:"image_url"`                       // optional card/hero image URL
	SortOrder        int        `gorm:"default:0;index" json:"sort_order"`                // drag-reorder
	IsActive         bool       `gorm:"default:true;index" json:"is_active"`              // show/hide
	IsGlobal         bool       `gorm:"default:false;index" json:"is_global"`             // appears in Global section
	GlobalDesc       string     `gorm:"size:255" json:"global_desc"`                      // extra description for global
	GlobalDescBn     string     `gorm:"size:255" json:"global_desc_bn"`                   // Bengali global description
	Section          string     `gorm:"size:30;default:'local'" json:"section"`           // "local", "global", "both"
	ParentID         *uuid.UUID `gorm:"type:uuid;index" json:"parent_id,omitempty"`       // optional parent service item
	AllowedCountries JSON       `gorm:"type:jsonb;default:'[]'" json:"allowed_countries"` // e.g. ["BD","GB"]
	AllowedCities    JSON       `gorm:"type:jsonb;default:'[]'" json:"allowed_cities"`    // e.g. ["Dhaka","London"]
	Translations     JSON       `gorm:"type:jsonb;default:'{}'" json:"translations,omitempty"`
	CreatedAt        time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (ServiceItem) TableName() string { return "service_items" }
