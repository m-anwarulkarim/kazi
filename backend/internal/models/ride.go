package models

import (
	"time"

	"github.com/google/uuid"
)

type RideTrip struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	RiderID         uuid.UUID  `gorm:"type:uuid;not null;index" json:"rider_id"`
	DriverID        *uuid.UUID `gorm:"type:uuid;index" json:"driver_id,omitempty"`
	VehicleType     string     `gorm:"size:20;not null" json:"vehicle_type"`
	PickupLocation  GeoPoint   `gorm:"type:geography(Point,4326);not null" json:"pickup_location"`
	PickupAddress   *string    `gorm:"type:text" json:"pickup_address,omitempty"`
	DropoffLocation GeoPoint   `gorm:"type:geography(Point,4326);not null" json:"dropoff_location"`
	DropoffAddress  *string    `gorm:"type:text" json:"dropoff_address,omitempty"`
	DistanceMeters  *int       `json:"distance_meters,omitempty"`
	DurationSeconds *int       `json:"duration_seconds,omitempty"`
	BaseFare        int64      `gorm:"default:0" json:"base_fare"`
	SurgeMultiplier float64    `gorm:"type:numeric(3,2);default:1.00" json:"surge_multiplier"`
	TotalFare       int64      `gorm:"default:0" json:"total_fare"`
	PaymentMethod   *string    `gorm:"size:30" json:"payment_method,omitempty"`
	PaymentID       *uuid.UUID `gorm:"type:uuid" json:"payment_id,omitempty"`
	CountryCode     string     `gorm:"size:2;default:'BD'" json:"country_code"`
	Currency        string     `gorm:"size:3;default:'BDT'" json:"currency"`
	Status          string     `gorm:"size:20;default:'requested'" json:"status"`
	RequestedAt     time.Time  `gorm:"default:now()" json:"requested_at"`
	AcceptedAt      *time.Time `json:"accepted_at,omitempty"`
	PickedUpAt      *time.Time `json:"picked_up_at,omitempty"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
	CancelledAt     *time.Time `json:"cancelled_at,omitempty"`
	CancelReason    *string    `gorm:"type:text" json:"cancel_reason,omitempty"`
	CancelledBy     *string    `gorm:"size:10" json:"cancelled_by,omitempty"`
	RatingByRider   *int16     `json:"rating_by_rider,omitempty"`
	RatingByDriver  *int16     `json:"rating_by_driver,omitempty"`
	RoutePolyline   *string    `gorm:"type:text" json:"route_polyline,omitempty"`
	OfferedDriverID  *uuid.UUID `gorm:"type:uuid" json:"offered_driver_id,omitempty"`
	OfferExpiresAt   *time.Time `json:"offer_expires_at,omitempty"`
	OfferAttempt     int        `gorm:"default:0" json:"offer_attempt"` 
	Metadata        JSON       `gorm:"type:jsonb" json:"metadata,omitempty"`
	CreatedAt       time.Time  `gorm:"default:now()" json:"created_at"`

	// Kids SafeRide fields
	IsKidsRide             *bool      `gorm:"default:false" json:"is_kids_ride,omitempty"`
	ChildID                *uuid.UUID `gorm:"type:uuid" json:"child_id,omitempty"`
	CodeWord               *string    `gorm:"size:60" json:"code_word,omitempty"`
	AuthorizedGuardianID   *uuid.UUID `gorm:"type:uuid" json:"authorized_guardian_id,omitempty"`
	DropoffPhotoURL        *string    `gorm:"type:text" json:"dropoff_photo_url,omitempty"`
	HandedOverToName       *string    `gorm:"size:120" json:"handed_over_to_name,omitempty"`
	HandedOverAt           *time.Time `json:"handed_over_at,omitempty"`
	GeofenceStatus         *string    `gorm:"size:30;default:'normal'" json:"geofence_status,omitempty"`
	CarSeatRequired        *bool      `gorm:"default:false" json:"car_seat_required,omitempty"`
	CarSeatType            *string    `gorm:"size:30;default:'none'" json:"car_seat_type,omitempty"`
	IsMaskedCallingActive  *bool      `gorm:"default:true" json:"is_masked_calling_active,omitempty"`

	Rider  *User   `gorm:"foreignKey:RiderID" json:"rider,omitempty"`
	Driver *Driver `gorm:"foreignKey:DriverID" json:"driver,omitempty"`
}

func (RideTrip) TableName() string { return "ride_trips" }

const (
	RideStatusRequested      = "requested"
	RideStatusAccepted       = "accepted"
	RideStatusDriverArriving = "driver_arriving"
	RideStatusInProgress     = "in_progress"
	RideStatusCompleted      = "completed"
	RideStatusCancelled      = "cancelled"
)

const (
	RideVehicleBike    = "bike"
	RideVehicleCar     = "car"
	RideVehicleShuttle = "shuttle"
	RideVehiclePremium = "premium"
)
