package payment

import "github.com/google/uuid"

type TopupWalletRequest struct {
	Amount float64 `json:"amount" validate:"required,min=10"`
}

type BKashCheckoutRequest struct {
	OrderID uuid.UUID `json:"order_id" validate:"required"`
	Amount  float64   `json:"amount" validate:"required,min=1"`
}

type BKashCallbackRequest struct {
	PaymentID string `json:"paymentID"`
	Status    string `json:"status"`
}

type RecordDepositRequest struct {
	RiderID uuid.UUID `json:"rider_id" validate:"required"`
	Amount  float64   `json:"amount" validate:"required,min=100"`
}

type SubscribePlanRequest struct {
	PlanID         uuid.UUID `json:"plan_id" validate:"required"`
	BillingCycle   string    `json:"billing_cycle,omitempty"` // monthly | yearly
	PaymentGateway string    `json:"payment_gateway,omitempty"`
	GatewayTrxID   string    `json:"gateway_trx_id,omitempty"`
}

type SSLCheckoutRequest struct {
	OrderID uuid.UUID `json:"order_id" validate:"required"`
	Amount  float64   `json:"amount" validate:"required,min=1"`
}

type SSLCallbackRequest struct {
	TranID     string `json:"tran_id" form:"tran_id"`
	ValID      string `json:"val_id" form:"val_id"`
	Amount     string `json:"amount" form:"amount"`
	Status     string `json:"status" form:"status"`
	BankTranID string `json:"bank_tran_id" form:"bank_tran_id"`
}

type PlanInfoResponse struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	NameBn          *string   `json:"name_bn,omitempty"`
	PriceMonthlyBDT float64   `json:"price_monthly_bdt"`
	PriceYearlyBDT  float64   `json:"price_yearly_bdt"`
	Benefits        any       `json:"benefits,omitempty"`
}
