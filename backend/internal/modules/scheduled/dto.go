package scheduled

import (
	"encoding/json"
	"strings"

	"github.com/google/uuid"
)

type CreateScheduledOrderRequest struct {
	MerchantID      uuid.UUID `json:"-"`
	MerchantSlug    string    `json:"-"`
	Items           any       `json:"items" validate:"required"`
	DeliveryAddress string    `json:"delivery_address" validate:"required"`
	DeliveryLat     float64   `json:"delivery_lat"`
	DeliveryLng     float64   `json:"delivery_lng"`
	ScheduleTime    string    `json:"schedule_time" validate:"required"`
	Recurrence      string    `json:"recurrence" validate:"required,oneof=once daily weekly"`
	DaysOfWeek      string    `json:"days_of_week,omitempty"`
	PaymentMethod   string    `json:"payment_method,omitempty"`
}

func (r *CreateScheduledOrderRequest) UnmarshalJSON(data []byte) error {
	type Alias CreateScheduledOrderRequest
	var aux struct {
		RawMerchantID json.RawMessage `json:"merchant_id"`
		*Alias
	}
	aux.Alias = (*Alias)(r)
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if len(aux.RawMerchantID) > 0 {
		var s string
		if err := json.Unmarshal(aux.RawMerchantID, &s); err == nil {
			s = strings.TrimSpace(s)
			if parsed, err := uuid.Parse(s); err == nil {
				r.MerchantID = parsed
			} else {
				r.MerchantSlug = s
			}
		}
	}
	return nil
}

func (r CreateScheduledOrderRequest) MarshalJSON() ([]byte, error) {
	type Alias CreateScheduledOrderRequest
	return json.Marshal(&struct {
		MerchantID string `json:"merchant_id"`
		Alias
	}{
		MerchantID: r.MerchantID.String(),
		Alias:      (Alias)(r),
	})
}
