package models

import (
	"time"

	"github.com/google/uuid"
)

// Vertical is a root business grouping (food_delivery, grocery_retail, ...).
// See migration 000139.
type Vertical struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Slug      string    `gorm:"size:50;uniqueIndex;not null" json:"slug"`
	Name      string    `gorm:"size:100;not null" json:"name"`
	NameBn    *string   `gorm:"size:100" json:"name_bn,omitempty"`
	Icon      *string   `gorm:"size:100" json:"icon,omitempty"`
	SortOrder int       `gorm:"default:0" json:"sort_order"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	Config       JSON      `gorm:"type:jsonb" json:"config,omitempty"`
	Translations JSON      `gorm:"type:jsonb;default:'{}'" json:"translations,omitempty"`
	CreatedAt    time.Time `gorm:"default:now()" json:"created_at"`
	UpdatedAt time.Time `gorm:"default:now()" json:"updated_at"`

	Services []Service `gorm:"foreignKey:VerticalID" json:"services,omitempty"`
}

func (Vertical) TableName() string { return "verticals" }

// Service is a child business type under a Vertical (restaurant, pharmacy, ...),
// aligned with the slugs in the legacy business_types table.
type Service struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	VerticalID uuid.UUID `gorm:"type:uuid;not null;index" json:"vertical_id"`
	Slug       string    `gorm:"size:60;uniqueIndex;not null" json:"slug"`
	Name       string    `gorm:"size:100;not null" json:"name"`
	NameBn     *string   `gorm:"size:100" json:"name_bn,omitempty"`
	Icon       *string   `gorm:"size:100" json:"icon,omitempty"`
	SortOrder  int       `gorm:"default:0" json:"sort_order"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	Config       JSON      `gorm:"type:jsonb" json:"config,omitempty"`
	Translations JSON      `gorm:"type:jsonb;default:'{}'" json:"translations,omitempty"`
	CreatedAt    time.Time `gorm:"default:now()" json:"created_at"`
	UpdatedAt    time.Time `gorm:"default:now()" json:"updated_at"`

	Vertical *Vertical `gorm:"foreignKey:VerticalID" json:"vertical,omitempty"`
}

func (Service) TableName() string { return "services" }

// CountryService enables (and configures) a Service for a given Country.
type CountryService struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CountryID uuid.UUID `gorm:"type:uuid;not null;index" json:"country_id"`
	ServiceID uuid.UUID `gorm:"type:uuid;not null;index" json:"service_id"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	SortOrder int       `gorm:"default:0" json:"sort_order"`
	// Country-specific commission, delivery rules, feature flags.
	Config    JSON      `gorm:"type:jsonb" json:"config,omitempty"`
	CreatedAt time.Time `gorm:"default:now()" json:"created_at"`
	UpdatedAt time.Time `gorm:"default:now()" json:"updated_at"`

	Country *Country `gorm:"foreignKey:CountryID" json:"country,omitempty"`
	Service *Service `gorm:"foreignKey:ServiceID" json:"service,omitempty"`
}

func (CountryService) TableName() string { return "country_services" }

// MerchantService lets a multi-service store (e.g. a Superstore) offer more than
// one Service; Merchant.ServiceID (see merchant.go) stays the single primary one.
type MerchantService struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID uuid.UUID `gorm:"type:uuid;not null;index" json:"merchant_id"`
	ServiceID  uuid.UUID `gorm:"type:uuid;not null;index" json:"service_id"`
	IsPrimary  bool      `gorm:"default:false" json:"is_primary"`
	CreatedAt  time.Time `gorm:"default:now()" json:"created_at"`

	Merchant *Merchant `gorm:"foreignKey:MerchantID" json:"merchant,omitempty"`
	Service  *Service  `gorm:"foreignKey:ServiceID" json:"service,omitempty"`
}

func (MerchantService) TableName() string { return "merchant_services" }
