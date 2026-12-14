package models

import (
	"time"

	"github.com/google/uuid"
)

type Driver struct {
	ID                  uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID              uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex" json:"user_id"`
	VehicleType         *string    `gorm:"size:20" json:"vehicle_type,omitempty"`
	VehicleNumber       *string    `gorm:"size:50" json:"vehicle_number,omitempty"`
	VehicleBrand        *string    `gorm:"size:80;column:vehicle_brand" json:"vehicle_brand,omitempty"`
	VehicleModel        *string    `gorm:"size:80;column:vehicle_model" json:"vehicle_model,omitempty"`
	VehicleColor        *string    `gorm:"size:40;column:vehicle_color" json:"vehicle_color,omitempty"`
	LicenseNumber       *string    `gorm:"size:100" json:"license_number,omitempty"`
	LicenseExpiry       *time.Time `gorm:"type:date" json:"license_expiry,omitempty"`
	NIDNumber           *string    `gorm:"size:50;column:nid_number" json:"nid_number,omitempty"`
	NIDVerified         bool       `gorm:"default:false;column:nid_verified" json:"nid_verified"`
	Documents           JSON       `gorm:"type:jsonb" json:"documents,omitempty"`
	CityID              *uuid.UUID `gorm:"type:uuid" json:"city_id,omitempty"`
	ZoneID              *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	CountryID           *uuid.UUID `gorm:"type:uuid" json:"country_id,omitempty"`
	CountryCode         string     `gorm:"size:2;default:'BD'" json:"country_code"`
	Status              string     `gorm:"size:20;default:'offline'" json:"status"`
	IsVerified          bool       `gorm:"default:false" json:"is_verified"`
	RatingAvg           float64    `gorm:"type:numeric(3,2);default:0" json:"rating_avg"`
	RatingCount         int        `gorm:"default:0" json:"rating_count"`
	TotalDeliveries     int        `gorm:"default:0" json:"total_deliveries"`
	TotalEarnings       int64      `gorm:"default:0" json:"total_earnings"`
	CurrentLocation     *GeoPoint  `gorm:"type:geography(Point,4326)" json:"current_location,omitempty"`
	LastLocationUpdate  *time.Time `json:"last_location_update,omitempty"`
	BaseLat             *float64   `gorm:"column:base_lat" json:"base_lat,omitempty"`
	BaseLng             *float64   `gorm:"column:base_lng" json:"base_lng,omitempty"`
	BaseRadiusM         *int       `gorm:"column:base_radius_m" json:"base_radius_m,omitempty"`
	BaseZoneName        *string    `gorm:"column:base_zone_name" json:"base_zone_name,omitempty"`
	BaseZoneSetAt       *time.Time `gorm:"column:base_zone_set_at" json:"base_zone_set_at,omitempty"`
	AssignedLat         *float64   `gorm:"column:assigned_lat" json:"assigned_lat,omitempty"`
	AssignedLng         *float64   `gorm:"column:assigned_lng" json:"assigned_lng,omitempty"`
	AssignedLabel       *string    `gorm:"size:160;column:assigned_label" json:"assigned_label,omitempty"`
	AssignedAt          *time.Time `gorm:"column:assigned_at" json:"assigned_at,omitempty"`
	Address             *string    `gorm:"type:text;column:address" json:"address,omitempty"`
	Postcode            *string    `gorm:"size:32;column:postcode" json:"postcode,omitempty"`
	CityName            *string    `gorm:"size:100;column:city_name" json:"city_name,omitempty"`
	Landmark            *string    `gorm:"size:255;column:landmark" json:"landmark,omitempty"`
	MaxConcurrentOrders  int        `gorm:"default:1" json:"max_concurrent_orders"`
	CurrentActiveOrders  int        `gorm:"default:0" json:"current_active_orders"`
	FleetType            string     `gorm:"size:20;column:fleet_type;default:'kazi_system'" json:"fleet_type"`
	MerchantID           *uuid.UUID `gorm:"type:uuid;column:merchant_id" json:"merchant_id,omitempty"`
	MaxWeightKg          float64    `gorm:"type:numeric(6,2);column:max_weight_kg;default:10.00" json:"max_weight_kg"`
	HomeZoneID           *uuid.UUID `gorm:"type:uuid;column:home_zone_id" json:"home_zone_id,omitempty"`
	CurrentDropoffZoneID *uuid.UUID `gorm:"type:uuid;column:current_dropoff_zone_id" json:"current_dropoff_zone_id,omitempty"`
	ETAFreeAt            *time.Time `gorm:"column:eta_free_at" json:"eta_free_at,omitempty"`
	LocationMode         string     `gorm:"column:location_mode;default:live_gps" json:"location_mode"`
	IsPharmacy247       bool       `gorm:"column:is_pharmacy_24_7;default:false" json:"is_pharmacy_24_7"`
	SOSContactName      *string    `gorm:"size:100;column:sos_contact_name" json:"sos_contact_name,omitempty"`
	SOSContactPhone     *string    `gorm:"size:20;column:sos_contact_phone" json:"sos_contact_phone,omitempty"`
	BankAccount         JSON       `gorm:"type:jsonb" json:"bank_account,omitempty"`
	CreatedAt           time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt           time.Time  `gorm:"default:now()" json:"updated_at"`
	DeletedAt           *time.Time `gorm:"index" json:"-"`

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
	City *City `gorm:"foreignKey:CityID" json:"city,omitempty"`
	Zone *Zone `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
}

func (Driver) TableName() string { return "drivers" }

const (
	DriverStatusOnline    = "online"
	DriverStatusOffline   = "offline"
	DriverStatusBusy      = "busy"
	DriverStatusInactive  = "inactive"
	DriverStatusSuspended = "suspended"
)

const (
	DriverLocationModeLiveGPS     = "live_gps"
	DriverLocationModeWorkingZone = "working_zone"
)

type DriverEarning struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	PeriodDate  time.Time  `gorm:"type:date;primaryKey" json:"period_date"`
	DriverID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"driver_id"`
	OrderID     *uuid.UUID `gorm:"type:uuid" json:"order_id,omitempty"`
	Type        *string    `gorm:"size:20;column:type" json:"type,omitempty"`
	Amount      int64      `gorm:"not null" json:"amount"`
	Currency    string     `gorm:"size:3;default:'BDT'" json:"currency"`
	Description *string    `gorm:"type:text" json:"description,omitempty"`
	CreatedAt   time.Time  `gorm:"default:now()" json:"created_at"`
}

func (DriverEarning) TableName() string { return "driver_earnings" }

type DriverPayout struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	DriverID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"driver_id"`
	Amount      int64      `gorm:"not null" json:"amount"`
	Method      *string    `gorm:"size:20" json:"method,omitempty"`
	Status      *string    `gorm:"size:20" json:"status,omitempty"`
	ReferenceID *string    `gorm:"size:100" json:"reference_id,omitempty"`
	PeriodStart *time.Time `gorm:"type:date" json:"period_start,omitempty"`
	PeriodEnd   *time.Time `gorm:"type:date" json:"period_end,omitempty"`
	ProcessedAt *time.Time `json:"processed_at,omitempty"`
	CreatedAt   time.Time  `gorm:"default:now()" json:"created_at"`
}

func (DriverPayout) TableName() string { return "driver_payouts" }

type DriverShift struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	DriverID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"driver_id"`
	ZoneID          *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	StartedAt       time.Time  `gorm:"not null" json:"started_at"`
	EndedAt         *time.Time `json:"ended_at,omitempty"`
	TotalOnlineMins *int       `json:"total_online_mins,omitempty"`
	TotalDeliveries int        `gorm:"default:0" json:"total_deliveries"`
	TotalEarned     int64      `gorm:"default:0" json:"total_earned"`
}

func (DriverShift) TableName() string { return "driver_shifts" }

// DriverZone is a many-to-many assignment of a rider to a zone they're allowed
// to work in. A rider with no rows here is unrestricted (opt-in feature).
type DriverZone struct {
	DriverID  uuid.UUID `gorm:"type:uuid;primaryKey" json:"driver_id"`
	ZoneID    uuid.UUID `gorm:"type:uuid;primaryKey" json:"zone_id"`
	CreatedAt time.Time `gorm:"default:now()" json:"created_at"`

	Zone *Zone `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
}

func (DriverZone) TableName() string { return "driver_zones" }

// DriverZoneOverride is a per-rider exception to zone restriction. ZoneID nil
// means no restriction at all while the override is active. ValidUntil nil
// means permanent until RevokedAt is set.
type DriverZoneOverride struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	DriverID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"driver_id"`
	ZoneID     *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	Reason     *string    `gorm:"type:text" json:"reason,omitempty"`
	GrantedBy  *uuid.UUID `gorm:"type:uuid" json:"granted_by,omitempty"`
	ValidUntil *time.Time `json:"valid_until,omitempty"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	CreatedAt  time.Time  `gorm:"default:now()" json:"created_at"`

	Zone *Zone `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
}

func (DriverZoneOverride) TableName() string { return "driver_zone_overrides" }

// ZoneSurgeState tracks whether a zone's rider-zone restriction is currently
// relaxed because the zone is overloaded. ActivatedBy is "system" for an
// automatic activation, or the acting admin's user ID (as text) for a manual
// declare. ExpiresAt nil means no auto-expiry.
type ZoneSurgeState struct {
	ZoneID      uuid.UUID  `gorm:"type:uuid;primaryKey" json:"zone_id"`
	IsActive    bool       `gorm:"default:false" json:"is_active"`
	ActivatedBy *string    `json:"activated_by,omitempty"`
	Reason      *string    `gorm:"type:text" json:"reason,omitempty"`
	ActivatedAt *time.Time `json:"activated_at,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	UpdatedAt   time.Time  `gorm:"default:now()" json:"updated_at"`
}

func (ZoneSurgeState) TableName() string { return "zone_surge_state" }

// DriverZoneViolation logs a rider found outside every assigned zone with no
// active override and no active surge-assist covering their position.
type DriverZoneViolation struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	DriverID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"driver_id"`
	Lat               float64    `gorm:"not null" json:"lat"`
	Lng               float64    `gorm:"not null" json:"lng"`
	NearestZoneID     *uuid.UUID `gorm:"type:uuid" json:"nearest_zone_id,omitempty"`
	DistanceKmOutside *float64   `gorm:"type:numeric(6,2)" json:"distance_km_outside,omitempty"`
	DetectedAt        time.Time  `gorm:"default:now()" json:"detected_at"`
	Reviewed          bool       `gorm:"default:false" json:"reviewed"`
	ReviewedBy        *uuid.UUID `gorm:"type:uuid" json:"reviewed_by,omitempty"`
	ReviewNote        *string    `gorm:"type:text" json:"review_note,omitempty"`
}

func (DriverZoneViolation) TableName() string { return "driver_zone_violations" }
