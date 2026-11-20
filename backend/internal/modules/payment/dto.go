package payment

import (
	"encoding/json"
	"strings"

	"github.com/google/uuid"
)

type TopupWalletRequest struct {
	Amount float64 `json:"amount" validate:"required,min=10,max=50000"`
	Method string  `json:"method" validate:"required"`
}

type BKashCheckoutRequest struct {
	OrderID  uuid.UUID `json:"-"`
	OrderRef string    `json:"-"`
	Amount   float64   `json:"amount" validate:"required,min=1"`
}

func (b *BKashCheckoutRequest) UnmarshalJSON(data []byte) error {
	type Alias BKashCheckoutRequest
	var aux struct {
		RawOrderID json.RawMessage `json:"order_id"`
		*Alias
	}
	aux.Alias = (*Alias)(b)
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if len(aux.RawOrderID) > 0 {
		var s string
		if err := json.Unmarshal(aux.RawOrderID, &s); err == nil {
			s = strings.TrimSpace(s)
			if parsed, err := uuid.Parse(s); err == nil {
				b.OrderID = parsed
			} else {
				b.OrderRef = s
			}
		}
	}
	return nil
}

func (b BKashCheckoutRequest) MarshalJSON() ([]byte, error) {
	type Alias BKashCheckoutRequest
	idStr := b.OrderID.String()
	if b.OrderID == uuid.Nil && b.OrderRef != "" {
		idStr = b.OrderRef
	}
	return json.Marshal(&struct {
		OrderID string `json:"order_id"`
		Alias
	}{
		OrderID: idStr,
		Alias:   (Alias)(b),
	})
}

type BKashCallbackRequest struct {
	PaymentID string `json:"paymentID"`
	TrxID     string `json:"trxID"`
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
	OrderID  uuid.UUID `json:"-"`
	OrderRef string    `json:"-"`
	Amount   float64   `json:"amount" validate:"required,min=1"`
}

func (s *SSLCheckoutRequest) UnmarshalJSON(data []byte) error {
	type Alias SSLCheckoutRequest
	var aux struct {
		RawOrderID json.RawMessage `json:"order_id"`
		*Alias
	}
	aux.Alias = (*Alias)(s)
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if len(aux.RawOrderID) > 0 {
		var str string
		if err := json.Unmarshal(aux.RawOrderID, &str); err == nil {
			str = strings.TrimSpace(str)
			if parsed, err := uuid.Parse(str); err == nil {
				s.OrderID = parsed
			} else {
				s.OrderRef = str
			}
		}
	}
	return nil
}

func (s SSLCheckoutRequest) MarshalJSON() ([]byte, error) {
	type Alias SSLCheckoutRequest
	idStr := s.OrderID.String()
	if s.OrderID == uuid.Nil && s.OrderRef != "" {
		idStr = s.OrderRef
	}
	return json.Marshal(&struct {
		OrderID string `json:"order_id"`
		Alias
	}{
		OrderID: idStr,
		Alias:   (Alias)(s),
	})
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

type WalletTopupCallbackRequest struct {
	PaymentRef   string `json:"payment_ref"`
	Amount       int64  `json:"amount"` // paisa
	GatewayTxnID string `json:"gateway_txn_id"`
	Status       string `json:"status"`
}
