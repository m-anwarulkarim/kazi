package logistics

import (
	"time"

	"gorm.io/gorm"
)

type VehicleType string

const (
	VehicleBike    VehicleType = "MOTORCYCLE"
	VehicleBicycle VehicleType = "BICYCLE"
	VehicleScooter VehicleType = "SCOOTER"
)

// Rider stores profiles, vehicle specifications, and operational status of delivery riders
type Rider struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	UserID        uint           `gorm:"uniqueIndex;not null" json:"user_id"`
	VehicleType   VehicleType    `gorm:"type:varchar(20);default:'MOTORCYCLE'" json:"vehicle_type"`
	VehicleNumber string         `gorm:"size:50" json:"vehicle_number,omitempty"`
	LicenseNumber string         `gorm:"size:50" json:"license_number,omitempty"`
	NIDNumber     string         `gorm:"size:50;not null" json:"nid_number"`
	IsOnline      bool           `gorm:"default:false;index" json:"is_online"` // Duty shift switch
	IsBusy        bool           `gorm:"default:false;index" json:"is_busy"`   // Currently delivering
	CurrentLat    float64        `gorm:"type:decimal(10,8)" json:"current_lat"`
	CurrentLng    float64        `gorm:"type:decimal(11,8)" json:"current_lng"`
	Rating        float64        `gorm:"type:decimal(2,1);default:5.0" json:"rating"`
	TotalTrips    int            `gorm:"default:0" json:"total_trips"`
	IsApproved    bool           `gorm:"default:false;index" json:"is_approved"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

// RiderShift records rider duty hours for payroll and analytics
type RiderShift struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	RiderID    uint       `gorm:"index;not null" json:"rider_id"`
	StartedAt  time.Time  `gorm:"not null" json:"started_at"`
	EndedAt    *time.Time `json:"ended_at,omitempty"`
	TotalHours float64    `gorm:"type:decimal(5,2);default:0.00" json:"total_hours"`
	CreatedAt  time.Time  `json:"created_at"`
}

// ParcelDelivery stores details for on-demand Point A to Point B parcels (Pandago / GrabExpress)
type ParcelDelivery struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	OrderID        uint           `gorm:"uniqueIndex;not null" json:"order_id"`
	SenderName     string         `gorm:"size:100;not null" json:"sender_name"`
	SenderPhone    string         `gorm:"size:20;not null" json:"sender_phone"`
	PickupAddress  string         `gorm:"type:text;not null" json:"pickup_address"`
	PickupLat      float64        `gorm:"type:decimal(10,8);not null" json:"pickup_lat"`
	PickupLng      float64        `gorm:"type:decimal(11,8);not null" json:"pickup_lng"`
	ReceiverName   string         `gorm:"size:100;not null" json:"receiver_name"`
	ReceiverPhone  string         `gorm:"size:20;not null" json:"receiver_phone"`
	DropoffAddress string         `gorm:"type:text;not null" json:"dropoff_address"`
	DropoffLat     float64        `gorm:"type:decimal(10,8);not null" json:"dropoff_lat"`
	DropoffLng     float64        `gorm:"type:decimal(11,8);not null" json:"dropoff_lng"`
	PackageType    string         `gorm:"size:50;not null" json:"package_type"` // Document, Parcel, Food, Fragile
	PackageWeight  float64        `gorm:"type:decimal(5,2);default:1.0" json:"package_weight"` // in kg
	DeliveryNotes  string         `gorm:"size:255" json:"delivery_notes,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

type CourierProvider string

const (
	CourierSteadfast CourierProvider = "STEADFAST"
	CourierPathao    CourierProvider = "PATHAO"
	CourierRedX      CourierProvider = "REDX"
)

// CourierConsignment stores 3rd-party logistics bookings (Steadfast, Pathao)
type CourierConsignment struct {
	ID             uint            `gorm:"primaryKey" json:"id"`
	OrderID        uint            `gorm:"uniqueIndex;not null" json:"order_id"`
	CourierName    CourierProvider `gorm:"type:varchar(30);not null;index" json:"courier_name"`
	ConsignmentID  string          `gorm:"size:100;index" json:"consignment_id"`
	TrackingCode   string          `gorm:"size:100;uniqueIndex;not null" json:"tracking_code"`
	CourierStatus  string          `gorm:"size:50;default:'PENDING';index" json:"courier_status"`
	CODAmount      float64         `gorm:"type:decimal(10,2);default:0.00" json:"cod_amount"`
	CourierCharge  float64         `gorm:"type:decimal(10,2);default:0.00" json:"courier_charge"`
	RawResponse    string          `gorm:"type:text" json:"-"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}
