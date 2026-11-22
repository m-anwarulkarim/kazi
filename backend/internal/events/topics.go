package events

const (
	TopicOrderPlaced        = "order.placed"
	TopicOrderStatusChanged = "order.status_changed"
	TopicOrderCancelled     = "order.cancelled"
	TopicOrderEtaUpdated    = "order.eta_updated"
	TopicOrderArrivalAlert  = "order.arrival_alert"

	TopicPaymentCompleted = "payment.completed"
	TopicPaymentFailed    = "payment.failed"
	TopicWalletCredited   = "wallet.credited"
	TopicWalletDebited    = "wallet.debited"

	TopicDriverAssigned        = "driver.assigned"
	TopicDriverLocationUpdated = "driver.location_updated"
	TopicDriverSOSTriggered    = "driver.sos_triggered"
	TopicDriverOnboarded       = "driver.onboarded"
	TopicRideRequested         = "ride.requested"
	TopicRideStatusChanged     = "ride.status_changed"

	TopicUserRegistered = "user.registered"
	TopicUserVerified   = "user.verified"

	TopicMenuUpdated     = "menu.updated"
	TopicMerchantUpdated = "merchant.updated"

	TopicNotificationSend = "notification.send"
)

type Event struct {
	Topic     string      `json:"topic"`
	Key       string      `json:"key"`
	Payload   interface{} `json:"payload"`
	Timestamp int64       `json:"timestamp"`
}

type OrderPlacedPayload struct {
	OrderID    string  `json:"order_id"`
	UserID     string  `json:"user_id"`
	MerchantID string  `json:"merchant_id"`
	Total      int64   `json:"total"`
	Address    string  `json:"address"`
	Lat        float64 `json:"lat"`
	Lng        float64 `json:"lng"`
}

type OrderStatusPayload struct {
	OrderID    string `json:"order_id"`
	OldStatus  string `json:"old_status"`
	NewStatus  string `json:"new_status"`
	DriverID   string `json:"driver_id,omitempty"`
	MerchantID string `json:"merchant_id,omitempty"`
}

type PaymentPayload struct {
	OrderID       string `json:"order_id"`
	UserID        string `json:"user_id"`
	Amount        int64  `json:"amount"`
	Method        string `json:"method"`
	TransactionID string `json:"transaction_id"`
}

type DriverLocationPayload struct {
	DriverID string  `json:"driver_id"`
	OrderID  string  `json:"order_id,omitempty"`
	Lat      float64 `json:"lat"`
	Lng      float64 `json:"lng"`
}

type NotificationPayload struct {
	UserID  string `json:"user_id"`
	Title   string `json:"title"`
	Message string `json:"message"`
	Type    string `json:"type"`
	Channel string `json:"channel"`
}

type SearchSyncPayload struct {
	EntityType string `json:"entity_type"`
	EntityID   string `json:"entity_id"`
	Action     string `json:"action"`
}

type SOSPayload struct {
	DriverID string  `json:"driver_id"`
	SOSID    string  `json:"sos_id"`
	SOSType  string  `json:"sos_type"`
	Lat      float64 `json:"lat"`
	Lng      float64 `json:"lng"`
}

type RidePayload struct {
	RideID     string `json:"ride_id"`
	RiderID    string `json:"rider_id"`
	DriverID   string `json:"driver_id,omitempty"`
	Status     string `json:"status"`
	FareAmount int64  `json:"fare_amount,omitempty"`
}

type OrderEtaUpdatedPayload struct {
	OrderID       string `json:"order_id"`
	UserID        string `json:"user_id"`
	DriverID      string `json:"driver_id,omitempty"`
	ExtraMinutes  int    `json:"extra_minutes"`
	NewEtaMinutes int    `json:"new_eta_minutes"`
	Reason        string `json:"reason"`
	UpdatedBy     string `json:"updated_by"`
}

type OrderArrivalAlertPayload struct {
	OrderID  string `json:"order_id"`
	UserID   string `json:"user_id"`
	DriverID string `json:"driver_id"`
	Minutes  int    `json:"minutes"`
}
