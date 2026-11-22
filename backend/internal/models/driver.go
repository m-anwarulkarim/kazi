package models

import (
	"time"

	"github.com/google/uuid"
)

type Driver struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID             uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex" json:"user_id"`
	VehicleType        *string    `gorm:"size:20" json:"vehicle_type,omitempty"`
	VehicleNumber      *string    `gorm:"size:50" json:"vehicle_number,omitempty"`
	LicenseNumber      *string    `gorm:"size:100" json:"license_number,omitempty"`
	LicenseExpiry      *time.Time `gorm:"type:date" json:"license_expiry,omitempty"`
	NIDNumber          *string    `gorm:"size:50;column:nid_number" json:"nid_number,omitempty"`
	NIDVerified        bool       `gorm:"default:false;column:nid_verified" json:"nid_verified"`
	Documents          JSON       `gorm:"type:jsonb" json:"documents,omitempty"`
	CityID             *uuid.UUID `gorm:"type:uuid" json:"city_id,omitempty"`
	ZoneID             *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	Status             string     `gorm:"size:20;default:'offline'" json:"status"`
	IsVerified         bool       `gorm:"default:false" json:"is_verified"`
	RatingAvg          float64    `gorm:"type:numeric(3,2);default:0" json:"rating_avg"`
	RatingCount        int        `gorm:"default:0" json:"rating_count"`
	TotalDeliveries    int        `gorm:"default:0" json:"total_deliveries"`
	TotalEarnings      int64      `gorm:"default:0" json:"total_earnings"`
	CurrentLocation    *GeoPoint  `gorm:"type:geography(Point,4326)" json:"current_location,omitempty"`
	LastLocationUpdate *time.Time `json:"last_location_update,omitempty"`
	BaseLat            *float64   `gorm:"column:base_lat" json:"base_lat,omitempty"`
	BaseLng            *float64   `gorm:"column:base_lng" json:"base_lng,omitempty"`
	BaseRadiusM        *int       `gorm:"column:base_radius_m" json:"base_radius_m,omitempty"`
	BaseZoneName       *string    `gorm:"column:base_zone_name" json:"base_zone_name,omitempty"`
	BaseZoneSetAt      *time.Time `gorm:"column:base_zone_set_at" json:"base_zone_set_at,omitempty"`
	LocationMode       string     `gorm:"column:location_mode;default:live_gps" json:"location_mode"`
	SOSContactName     *string    `gorm:"size:100;column:sos_contact_name" json:"sos_contact_name,omitempty"`
	SOSContactPhone    *string    `gorm:"size:20;column:sos_contact_phone" json:"sos_contact_phone,omitempty"`
	BankAccount        JSON       `gorm:"type:jsonb" json:"bank_account,omitempty"`
	CreatedAt          time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt          time.Time  `gorm:"default:now()" json:"updated_at"`
	DeletedAt          *time.Time `gorm:"index" json:"-"`

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
	City *City `gorm:"foreignKey:CityID" json:"city,omitempty"`
	Zone *Zone `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
}

func (Driver) TableName() string { return "drivers" }

const (
	DriverStatusOnline    = "online"
	DriverStatusOffline   = "offline"
	DriverStatusBusy      = "busy"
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
