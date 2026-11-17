package scheduled

import "github.com/google/uuid"

type CreateScheduledOrderRequest struct {
	MerchantID      uuid.UUID `json:"merchant_id" validate:"required"`
	Items           any       `json:"items" validate:"required"`
	DeliveryAddress string    `json:"delivery_address" validate:"required"`
	DeliveryLat     float64   `json:"delivery_lat"`
	DeliveryLng     float64   `json:"delivery_lng"`
	ScheduleTime    string    `json:"schedule_time" validate:"required"`
	Recurrence      string    `json:"recurrence" validate:"required,oneof=once daily weekly"`
	DaysOfWeek      string    `json:"days_of_week,omitempty"`
	PaymentMethod   string    `json:"payment_method,omitempty"`
}
