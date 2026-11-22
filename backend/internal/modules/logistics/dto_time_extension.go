package logistics

import (
	"time"
)

type ExtendOrderTimeRequest struct {
	ExtraMinutes int    `json:"extra_minutes" validate:"required,min=1,max=60"`
	Reason       string `json:"reason" validate:"required,min=5"`
}

type SetArrivalAlertRequest struct {
	Minutes int `json:"minutes" validate:"required,min=1,max=15"`
}

type AdminOverrideOrderETARequest struct {
	Action        string `json:"action" validate:"required,oneof=adjust revert"`
	NewEtaMinutes int    `json:"new_eta_minutes"`
	Notes         string `json:"notes"`
}

type OrderTimeExtensionItem struct {
	ID                 string     `json:"id"`
	OrderID            string     `json:"order_id"`
	OrderNumber        string     `json:"order_number,omitempty"`
	DriverID           string     `json:"driver_id,omitempty"`
	DriverName         string     `json:"driver_name,omitempty"`
	DriverPhone        string     `json:"driver_phone,omitempty"`
	CustomerName       string     `json:"customer_name,omitempty"`
	CustomerPhone      string     `json:"customer_phone,omitempty"`
	ExtraMinutes       int        `json:"extra_minutes"`
	Reason             string     `json:"reason"`
	Status             string     `json:"status"`
	PreviousETAMinutes *int       `json:"previous_eta_minutes,omitempty"`
	NewETAMinutes      *int       `json:"new_eta_minutes,omitempty"`
	AdminID            *string    `json:"admin_id,omitempty"`
	AdminName          *string    `json:"admin_name,omitempty"`
	AdminNotes         *string    `json:"admin_notes,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type DeliveryTimeManagementSummary struct {
	ActiveExtensionsCount int                      `json:"active_extensions_count"`
	RecentExtensions      []OrderTimeExtensionItem `json:"recent_extensions"`
}
