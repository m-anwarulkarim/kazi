package sslcommerz

// InitSessionRequest represents parameters sent to SSLCommerz v4 Session Initiation API.
// Endpoint: POST /gwprocess/v4/api.php
type InitSessionRequest struct {
	// Store Credentials
	StoreID   string `json:"store_id"`
	StorePass string `json:"store_passwd"`

	// Order Information
	TotalAmount     float64 `json:"total_amount"`
	Currency        string  `json:"currency"`
	TranID          string  `json:"tran_id"` // Max 30 chars
	ProductCategory string  `json:"product_category"`
	ProductName     string  `json:"product_name"`
	ProductProfile  string  `json:"product_profile"`

	// Callback URLs
	SuccessURL string `json:"success_url"`
	FailURL    string `json:"fail_url"`
	CancelURL  string `json:"cancel_url"`
	IPNURL     string `json:"ipn_url,omitempty"`

	// Customer Information
	CustomerName     string `json:"cus_name"`
	CustomerEmail    string `json:"cus_email"`
	CustomerAdd1     string `json:"cus_add1"`
	CustomerCity     string `json:"cus_city"`
	CustomerPostcode string `json:"cus_postcode"`
	CustomerCountry  string `json:"cus_country"`
	CustomerPhone    string `json:"cus_phone"`

	// Shipping (optional / digital services default "NO")
	ShippingMethod string `json:"shipping_method"`

	// Custom Reference Values (up to 255 chars)
	ValueA string `json:"value_a,omitempty"` // Used for internal PaymentRef or UserID
	ValueB string `json:"value_b,omitempty"` // Used for OrderID or IntentType
	ValueC string `json:"value_c,omitempty"`
	ValueD string `json:"value_d,omitempty"`

	// Gateway Filtering / Direct channel
	MultiCardName string `json:"multi_card_name,omitempty"` // e.g. "nagad", "bkash", "cards"
}

// InitSessionResponse represents the response from SSLCommerz v4 Session Initiation API.
type InitSessionResponse struct {
	Status             string                 `json:"status"` // SUCCESS or FAILED
	FailedReason       string                 `json:"failedreason"`
	SessionKey         string                 `json:"sessionkey"`
	GatewayPageURL     string                 `json:"GatewayPageURL"`
	RedirectGatewayURL string                 `json:"redirectGatewayURL"`
	Gateways           map[string]interface{} `json:"gw,omitempty"`
}

// ValidationResponse represents the response from SSLCommerz Order Validation API.
// Endpoint: GET /validator/api/validationserverAPI.php
type ValidationResponse struct {
	Status            string `json:"status"` // "VALID", "VALIDATED", or "INVALID_TRANSACTION"
	TranDate          string `json:"tran_date"`
	TranID            string `json:"tran_id"`
	ValID             string `json:"val_id"`
	Amount            string `json:"amount"`
	StoreAmount       string `json:"store_amount"`
	Currency          string `json:"currency"`
	BankTranID        string `json:"bank_tran_id"`
	CardType          string `json:"card_type"`
	CardNo            string `json:"card_no"`
	CardIssuer        string `json:"card_issuer"`
	CardBrand         string `json:"card_brand"`
	CardSubBrand      string `json:"card_sub_brand"`
	CardIssuerCountry string `json:"card_issuer_country"`
	CardCountryCode   string `json:"card_issuer_country_code"`
	CurrencyType      string `json:"currency_type"`
	CurrencyAmount    string `json:"currency_amount"`
	CurrencyRate      string `json:"currency_rate"`
	BaseFair          string `json:"base_fair"`
	RiskLevel         string `json:"risk_level"`
	RiskTitle         string `json:"risk_title"`
	ValueA            string `json:"value_a"`
	ValueB            string `json:"value_b"`
	ValueC            string `json:"value_c"`
	ValueD            string `json:"value_d"`
	APIConnect        string `json:"APIConnect"`
	ValidatedOn       string `json:"validated_on"`
	GWVersion         string `json:"gw_version"`
	ErrorCode         string `json:"error_code,omitempty"`
	ErrorMessage      string `json:"error_message,omitempty"`
}
