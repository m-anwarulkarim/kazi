package bkash

import "time"

// GrantTokenRequest is sent to /tokenized/checkout/token/grant
type GrantTokenRequest struct {
	AppKey    string `json:"app_key"`
	AppSecret string `json:"app_secret"`
}

// GrantTokenResponse is returned by /tokenized/checkout/token/grant
type GrantTokenResponse struct {
	StatusCode    string `json:"statusCode"`
	StatusMessage string `json:"statusMessage"`
	IDToken       string `json:"id_token"`
	TokenType     string `json:"token_type"`
	ExpiresIn     int    `json:"expires_in"` // seconds (typically 3600)
	RefreshToken  string `json:"refresh_token"`
}

// RefreshTokenRequest is sent to /tokenized/checkout/token/refresh
type RefreshTokenRequest struct {
	AppKey       string `json:"app_key"`
	AppSecret    string `json:"app_secret"`
	RefreshToken string `json:"refresh_token"`
}

// CreatePaymentRequest is sent to /tokenized/checkout/create
type CreatePaymentRequest struct {
	Mode                  string `json:"mode"`                  // "0011" for checkout with agreement or checkout only
	PayerReference        string `json:"payerReference"`        // customer identifier or phone
	CallbackURL           string `json:"callbackURL"`           // callback endpoint
	Amount                string `json:"amount"`                // e.g. "500.00"
	Currency              string `json:"currency"`              // "BDT"
	Intent                string `json:"intent"`                // "sale"
	MerchantInvoiceNumber string `json:"merchantInvoiceNumber"` // unique invoice / payment_ref
}

// CreatePaymentResponse is returned by /tokenized/checkout/create
type CreatePaymentResponse struct {
	StatusCode            string `json:"statusCode"`
	StatusMessage         string `json:"statusMessage"`
	PaymentID             string `json:"paymentID"`
	BKashURL              string `json:"bkashURL"`
	CallbackURL           string `json:"callbackURL"`
	SuccessCallbackURL    string `json:"successCallbackURL"`
	FailureCallbackURL    string `json:"failureCallbackURL"`
	CancelledCallbackURL  string `json:"cancelledCallbackURL"`
	Amount                string `json:"amount"`
	Intent                string `json:"intent"`
	Currency              string `json:"currency"`
	PaymentCreateTime     string `json:"paymentCreateTime"`
	TransactionStatus     string `json:"transactionStatus"`
	MerchantInvoiceNumber string `json:"merchantInvoiceNumber"`
}

// ExecutePaymentRequest is sent to /tokenized/checkout/execute
type ExecutePaymentRequest struct {
	PaymentID string `json:"paymentID"`
}

// ExecutePaymentResponse is returned by /tokenized/checkout/execute
type ExecutePaymentResponse struct {
	StatusCode            string `json:"statusCode"`
	StatusMessage         string `json:"statusMessage"`
	PaymentID             string `json:"paymentID"`
	PayerReference        string `json:"payerReference"`
	CustomerMsisdn        string `json:"customerMsisdn"`
	TrxID                 string `json:"trxID"`
	Amount                string `json:"amount"`
	TransactionStatus     string `json:"transactionStatus"` // "Completed"
	PaymentExecuteTime    string `json:"paymentExecuteTime"`
	Currency              string `json:"currency"`
	Intent                string `json:"intent"`
	MerchantInvoiceNumber string `json:"merchantInvoiceNumber"`
}

// QueryPaymentRequest is sent to /tokenized/checkout/payment/status
type QueryPaymentRequest struct {
	PaymentID string `json:"paymentID"`
}

// QueryPaymentResponse is returned by /tokenized/checkout/payment/status
type QueryPaymentResponse struct {
	StatusCode            string `json:"statusCode"`
	StatusMessage         string `json:"statusMessage"`
	PaymentID             string `json:"paymentID"`
	TrxID                 string `json:"trxID"`
	Amount                string `json:"amount"`
	TransactionStatus     string `json:"transactionStatus"`
	VerificationStatus    string `json:"verificationStatus"`
	PaymentExecuteTime    string `json:"paymentExecuteTime"`
	MerchantInvoiceNumber string `json:"merchantInvoiceNumber"`
}

// RefundPaymentRequest is sent to /tokenized/checkout/payment/refund
type RefundPaymentRequest struct {
	PaymentID string `json:"paymentID"`
	Amount    string `json:"amount"`
	TrxID     string `json:"trxID"`
	SKU       string `json:"sku"`
	Reason    string `json:"reason"`
}

// RefundPaymentResponse is returned by /tokenized/checkout/payment/refund
type RefundPaymentResponse struct {
	StatusCode        string `json:"statusCode"`
	StatusMessage     string `json:"statusMessage"`
	OriginalTrxID     string `json:"originalTrxID"`
	RefundTrxID       string `json:"refundTrxID"`
	TransactionStatus string `json:"transactionStatus"`
	Amount            string `json:"amount"`
	Currency          string `json:"currency"`
	CompletedTime     string `json:"completedTime"`
}

// DisburseRequest is sent to /tokenized/checkout/payment/disburse for B2C payouts.
type DisburseRequest struct {
	ReceiverMSISDN        string `json:"receiverMSISDN"`
	Amount                string `json:"amount"`                // e.g. "100.00"
	MerchantInvoiceNumber string `json:"merchantInvoiceNumber"` // unique; use the payout UUID
}

// DisburseResponse is returned by /tokenized/checkout/payment/disburse
type DisburseResponse struct {
	StatusCode            string `json:"statusCode"`
	StatusMessage         string `json:"statusMessage"`
	TrxID                 string `json:"trxID"`
	ReceiverMSISDN        string `json:"receiverMSISDN"`
	Amount                string `json:"amount"`
	TransactionStatus     string `json:"transactionStatus"` // "Completed"
	MerchantInvoiceNumber string `json:"merchantInvoiceNumber"`
	CompletedTime         string `json:"completedTime"`
}

// PaymentSession stores the internal context of a pending bKash session
type PaymentSession struct {
	PaymentID   string    `json:"payment_id"`
	PaymentRef  string    `json:"payment_ref"`
	UserID      string    `json:"user_id"`
	Type        string    `json:"type"` // "wallet_topup", "order_payment", "ride_trip"
	EntityID    string    `json:"entity_id"`
	AmountPaisa int64     `json:"amount_paisa"`
	CreatedAt   time.Time `json:"created_at"`
}
