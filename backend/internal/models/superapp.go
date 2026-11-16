package models

import (
	"time"

	"github.com/google/uuid"
)

type P2PTransfer struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SenderID   uuid.UUID `gorm:"type:uuid;not null;index" json:"sender_id"`
	ReceiverID uuid.UUID `gorm:"type:uuid;not null;index" json:"receiver_id"`
	Amount     int64     `gorm:"not null" json:"amount"`
	Currency   string    `gorm:"size:3;default:'BDT'" json:"currency"`
	Note       *string   `gorm:"type:text" json:"note,omitempty"`
	Status     *string   `gorm:"size:20" json:"status,omitempty"`
	CreatedAt  time.Time `gorm:"default:now()" json:"created_at"`
}

func (P2PTransfer) TableName() string { return "p2p_transfers" }

type CharityDonation struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	OrderID     *uuid.UUID `gorm:"type:uuid" json:"order_id,omitempty"`
	CharityName *string    `gorm:"size:200" json:"charity_name,omitempty"`
	Amount      int64      `gorm:"not null" json:"amount"`
	Type        *string    `gorm:"size:20;column:type" json:"type,omitempty"`
	CreatedAt   time.Time  `gorm:"default:now()" json:"created_at"`
}

func (CharityDonation) TableName() string { return "charity_donations" }

type TravelBooking struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	BookingType *string    `gorm:"size:20" json:"booking_type,omitempty"`
	Provider    *string    `gorm:"size:100" json:"provider,omitempty"`
	ProviderRef *string    `gorm:"size:200" json:"provider_ref,omitempty"`
	Details     JSON       `gorm:"type:jsonb" json:"details,omitempty"`
	Amount      *int64     `json:"amount,omitempty"`
	Status      *string    `gorm:"size:20" json:"status,omitempty"`
	BookedAt    *time.Time `json:"booked_at,omitempty"`
	CreatedAt   time.Time  `gorm:"default:now()" json:"created_at"`
}

func (TravelBooking) TableName() string { return "travel_bookings" }

type HomeServiceBooking struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	ServiceType  *string    `gorm:"size:30" json:"service_type,omitempty"`
	ProviderID   *uuid.UUID `gorm:"type:uuid" json:"provider_id,omitempty"`
	AddressID    *uuid.UUID `gorm:"type:uuid" json:"address_id,omitempty"`
	ScheduledAt  time.Time  `gorm:"not null" json:"scheduled_at"`
	DurationMins *int       `json:"duration_mins,omitempty"`
	Amount       *int64     `json:"amount,omitempty"`
	Status       *string    `gorm:"size:20" json:"status,omitempty"`
	Rating       *float64   `gorm:"type:numeric(2,1)" json:"rating,omitempty"`
	CreatedAt    time.Time  `gorm:"default:now()" json:"created_at"`
}

func (HomeServiceBooking) TableName() string { return "home_service_bookings" }

type TelehealthSession struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	PatientID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"patient_id"`
	DoctorID           uuid.UUID  `gorm:"type:uuid;not null;index" json:"doctor_id"`
	Type               *string    `gorm:"size:20;column:type" json:"type,omitempty"`
	Symptoms           *string    `gorm:"type:text" json:"symptoms,omitempty"`
	Diagnosis          *string    `gorm:"type:text" json:"diagnosis,omitempty"`
	Prescription       JSON       `gorm:"type:jsonb" json:"prescription,omitempty"`
	PrescriptionPDFURL *string    `gorm:"size:500;column:prescription_pdf_url" json:"prescription_pdf_url,omitempty"`
	ScheduledAt        *time.Time `json:"scheduled_at,omitempty"`
	StartedAt          *time.Time `json:"started_at,omitempty"`
	EndedAt            *time.Time `json:"ended_at,omitempty"`
	DurationMins       *int       `json:"duration_mins,omitempty"`
	Amount             *int64     `json:"amount,omitempty"`
	Status             *string    `gorm:"size:20" json:"status,omitempty"`
	CreatedAt          time.Time  `gorm:"default:now()" json:"created_at"`
}

func (TelehealthSession) TableName() string { return "telehealth_sessions" }

type EventTicket struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	EventName   *string    `gorm:"size:200" json:"event_name,omitempty"`
	EventType   *string    `gorm:"size:20" json:"event_type,omitempty"`
	Venue       *string    `gorm:"size:200" json:"venue,omitempty"`
	EventDate   *time.Time `json:"event_date,omitempty"`
	SeatInfo    JSON       `gorm:"type:jsonb" json:"seat_info,omitempty"`
	Quantity    int        `gorm:"default:1" json:"quantity"`
	Amount      *int64     `json:"amount,omitempty"`
	TicketCode  *string    `gorm:"size:50;uniqueIndex" json:"ticket_code,omitempty"`
	Status      *string    `gorm:"size:20" json:"status,omitempty"`
	Provider    *string    `gorm:"size:100" json:"provider,omitempty"`
	ProviderRef *string    `gorm:"size:200" json:"provider_ref,omitempty"`
	CreatedAt   time.Time  `gorm:"default:now()" json:"created_at"`
}

func (EventTicket) TableName() string { return "event_tickets" }

type TransportTicket struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	Type        *string    `gorm:"size:20;column:type" json:"type,omitempty"`
	Route       *string    `gorm:"size:200" json:"route,omitempty"`
	FromStation *string    `gorm:"size:100" json:"from_station,omitempty"`
	ToStation   *string    `gorm:"size:100" json:"to_station,omitempty"`
	DepartureAt *time.Time `json:"departure_at,omitempty"`
	SeatInfo    *string    `gorm:"size:50" json:"seat_info,omitempty"`
	Amount      *int64     `json:"amount,omitempty"`
	TicketCode  *string    `gorm:"size:50;uniqueIndex" json:"ticket_code,omitempty"`
	Status      *string    `gorm:"size:20" json:"status,omitempty"`
	CreatedAt   time.Time  `gorm:"default:now()" json:"created_at"`
}

func (TransportTicket) TableName() string { return "transport_tickets" }

type FreshMarketOrder struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID            uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	ShopperID         *uuid.UUID `gorm:"type:uuid" json:"shopper_id,omitempty"`
	MarketName        *string    `gorm:"size:200" json:"market_name,omitempty"`
	Items             JSON       `gorm:"type:jsonb" json:"items,omitempty"`
	EstimatedTotal    *int64     `json:"estimated_total,omitempty"`
	ActualTotal       *int64     `json:"actual_total,omitempty"`
	Status            *string    `gorm:"size:20" json:"status,omitempty"`
	DeliveryAddressID *uuid.UUID `gorm:"type:uuid" json:"delivery_address_id,omitempty"`
	CreatedAt         time.Time  `gorm:"default:now()" json:"created_at"`
}

func (FreshMarketOrder) TableName() string { return "fresh_market_orders" }

type MiniGameScore struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	GameSlug     string    `gorm:"size:50;not null;index" json:"game_slug"`
	Score        int       `gorm:"not null" json:"score"`
	RewardPoints int       `gorm:"default:0" json:"reward_points"`
	PlayedAt     time.Time `gorm:"default:now()" json:"played_at"`
}

func (MiniGameScore) TableName() string { return "mini_game_scores" }
