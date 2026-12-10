package models

import (
	"time"

	"github.com/google/uuid"
)

type Country struct {
	ID   uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Code string    `gorm:"size:3;uniqueIndex;not null" json:"code"`
	Name string    `gorm:"size:100;not null" json:"name"`
	// Currency is the legacy currency column; CurrencyCode is the canonical one.
	// A DB trigger (added in migration 000138) keeps the two in sync, so either
	// can be read or written safely.
	Currency       string    `gorm:"size:3;not null" json:"currency"`
	CurrencyCode   string    `gorm:"size:3;not null;column:currency_code" json:"currency_code"`
	CurrencySymbol string    `gorm:"size:10;column:currency_symbol" json:"currency_symbol"`
	PhoneCode      string    `gorm:"size:10;column:phone_code" json:"phone_code"`
	DistanceUnit   string    `gorm:"size:10;column:distance_unit;default:km" json:"distance_unit"`
	TaxRules       JSON      `gorm:"type:jsonb;column:tax_rules" json:"tax_rules,omitempty"`
	DefaultLat     *float64  `gorm:"column:default_lat" json:"default_lat,omitempty"`
	DefaultLng     *float64  `gorm:"column:default_lng" json:"default_lng,omitempty"`
	DefaultLocale  *string   `gorm:"size:10" json:"default_locale,omitempty"`
	Timezone       *string   `gorm:"size:50" json:"timezone,omitempty"`
	IsActive       bool      `gorm:"default:false" json:"is_active"`
	Config         JSON      `gorm:"type:jsonb" json:"config,omitempty"`
	CreatedAt      time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"default:now()" json:"updated_at"`
	DeletedAt      *time.Time `gorm:"index" json:"-"`

	Cities []City `gorm:"foreignKey:CountryID" json:"cities,omitempty"`
}

func (Country) TableName() string { return "countries" }

type City struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CountryID  uuid.UUID `gorm:"type:uuid;not null;index" json:"country_id"`
	Name       string    `gorm:"size:100;not null" json:"name"`
	Slug       string    `gorm:"size:100;uniqueIndex;not null" json:"slug"`
	Boundary   *GeoShape `gorm:"type:geography(Polygon,4326)" json:"-"`
	Timezone   *string   `gorm:"size:50" json:"timezone,omitempty"`
	IsActive   bool      `gorm:"default:false" json:"is_active"`
	LaunchDate *string   `gorm:"type:date" json:"launch_date,omitempty"`
	Config     JSON      `gorm:"type:jsonb" json:"config,omitempty"`
	CreatedAt  time.Time `gorm:"default:now()" json:"created_at"`

	Country *Country `gorm:"foreignKey:CountryID" json:"country,omitempty"`
	Zones   []Zone   `gorm:"foreignKey:CityID" json:"zones,omitempty"`
}

func (City) TableName() string { return "cities" }

type Zone struct {
	ID                    uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CityID                uuid.UUID  `gorm:"type:uuid;not null;index" json:"city_id"`
	CountryID             *uuid.UUID `gorm:"type:uuid" json:"country_id,omitempty"`
	Name                  string     `gorm:"size:100;not null" json:"name"`
	Type                  *string    `gorm:"size:20;column:type" json:"type,omitempty"`
	Boundary              GeoShape   `gorm:"type:geography(Polygon,4326);not null" json:"-"`
	CenterLat             *float64   `gorm:"column:center_lat" json:"center_lat,omitempty"`
	CenterLng             *float64   `gorm:"column:center_lng" json:"center_lng,omitempty"`
	RadiusKm              *float64   `gorm:"type:numeric(6,2);column:radius_km" json:"radius_km,omitempty"`
	ParentZoneID          *uuid.UUID `gorm:"type:uuid" json:"parent_zone_id,omitempty"`
	IsActive              bool       `gorm:"default:true" json:"is_active"`
	DispatchMode          string     `gorm:"size:20;default:nearest" json:"dispatch_mode"`
	DispatchRadiusKm      *float64   `gorm:"type:numeric(5,2)" json:"dispatch_radius_km,omitempty"`
	DispatchMaxCandidates *int       `json:"dispatch_max_candidates,omitempty"`
	Config                JSON       `gorm:"type:jsonb" json:"config,omitempty"`
	CreatedAt             time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt             time.Time  `gorm:"default:now()" json:"updated_at"`

	City       *City         `gorm:"foreignKey:CityID" json:"city,omitempty"`
	Country    *Country      `gorm:"foreignKey:CountryID" json:"country,omitempty"`
	ParentZone *Zone         `gorm:"foreignKey:ParentZoneID" json:"parent_zone,omitempty"`
	SubZones   []Zone        `gorm:"foreignKey:ParentZoneID" json:"sub_zones,omitempty"`
	Services   []ServiceArea `gorm:"foreignKey:ZoneID" json:"services,omitempty"`
}

func (Zone) TableName() string { return "zones" }

type ServiceArea struct {
	ID                  uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ZoneID              uuid.UUID `gorm:"type:uuid;not null;index" json:"zone_id"`
	ServiceType         *string   `gorm:"size:30" json:"service_type,omitempty"`
	IsActive            bool      `gorm:"default:true" json:"is_active"`
	MaxDeliveryRadiusKm *float64  `gorm:"type:numeric(5,2)" json:"max_delivery_radius_km,omitempty"`
	MinOrderAmount      *int64    `json:"min_order_amount,omitempty"`
	DeliveryFeeConfig   JSON      `gorm:"type:jsonb" json:"delivery_fee_config,omitempty"`
	CreatedAt           time.Time `gorm:"default:now()" json:"created_at"`
}

func (ServiceArea) TableName() string { return "service_areas" }
