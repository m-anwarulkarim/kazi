package logistics

type UpdateLocationRequest struct {
	Latitude  float64 `json:"latitude" validate:"required"`
	Longitude float64 `json:"longitude" validate:"required"`
}

type ToggleDutyRequest struct {
	IsOnline bool `json:"is_online"`
}

type BookCourierRequest struct {
	OrderID     uint            `json:"order_id" validate:"required"`
	CourierName CourierProvider `json:"courier_name" validate:"required"` // STEADFAST, PATHAO
	CODAmount   float64         `json:"cod_amount" validate:"min=0"`
}

type VerifyHandoverRequest struct {
	OrderID uint   `json:"order_id" validate:"required"`
	PIN     string `json:"pin" validate:"required,len=4"`
}

type VerifyDeliveryRequest struct {
	OrderID uint   `json:"order_id" validate:"required"`
	OTP     string `json:"otp" validate:"required,len=4"`
}

type CourierWebhookPayload struct {
	ConsignmentID string  `json:"consignment_id"`
	TrackingCode  string  `json:"tracking_code"`
	Status        string  `json:"status"` // delivered, cancelled, in_transit
	CODAmount     float64 `json:"cod_amount"`
}
