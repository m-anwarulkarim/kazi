package payment

type TopupWalletRequest struct {
	Amount float64 `json:"amount" validate:"required,min=10"`
}

type BKashCheckoutRequest struct {
	OrderID uint    `json:"order_id" validate:"required"`
	Amount  float64 `json:"amount" validate:"required,min=1"`
}

type BKashCallbackRequest struct {
	PaymentID string `json:"paymentID"`
	Status    string `json:"status"` // Success, Failed, Cancelled
}

type RecordDepositRequest struct {
	RiderID uint    `json:"rider_id" validate:"required"`
	Amount  float64 `json:"amount" validate:"required,min=100"`
}

type SubscribeVIPRequest struct {
	Plan           VIPPlan `json:"plan" validate:"required"`
	PaymentGateway string  `json:"payment_gateway,omitempty"`
	GatewayTrxID   string  `json:"gateway_trx_id,omitempty"`
}

type VIPPlanInfo struct {
	Plan           VIPPlan `json:"plan"`
	PriceBDT       float64 `json:"price_bdt"`
	DurationDays   int     `json:"duration_days"`
	FreeDeliveries int     `json:"free_deliveries"`
}
