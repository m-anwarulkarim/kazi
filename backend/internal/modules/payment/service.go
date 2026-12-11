package payment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/order"
	"github.com/kazi/delivery-platform/internal/modules/wallet"
	"github.com/kazi/delivery-platform/internal/payment/bkash"
	"github.com/kazi/delivery-platform/internal/payment/paypal"
	"github.com/kazi/delivery-platform/internal/payment/sslcommerz"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// RiderCashDepositConfirmer is the minimal surface paymentService needs from logistics to confirm
// an instant gateway cash deposit — kept narrow (rather than importing the full logistics
// package) to avoid an import cycle and match the loyalty.LoyaltyEarner/referral.ReferralApplier
// narrow-interface pattern already used elsewhere in this codebase.
type RiderCashDepositConfirmer interface {
	ConfirmCashDepositPayment(ctx context.Context, paymentRef string, paidAmount int64, gatewayTxnID, confirmedBy string) (bool, error)
}

type ExecuteBKashResult struct {
	PaymentID     string
	TrxID         string
	Amount        float64
	InvoiceNumber string
	IsTopup       bool
	OrderID       uuid.UUID
}

type ExecuteSSLResult struct {
	TranID     string
	ValID      string
	BankTranID string
	Amount     float64
	CardType   string
	IsTopup    bool
	PaymentRef string
	OrderID    uuid.UUID
}

type PaymentService interface {
	GetWallet(ctx context.Context, userID uuid.UUID) (*models.Wallet, error)
	GetTransactions(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.WalletTransaction, error)
	InitiateBKashCheckout(ctx context.Context, userID uuid.UUID, req *BKashCheckoutRequest) (map[string]interface{}, error)
	ExecuteBKashPayment(ctx context.Context, paymentID, trxID string) (*ExecuteBKashResult, error)
	SetBKashClient(cli bkash.Client)
	SetSSLClient(cli sslcommerz.Client)
	SetWalletService(ws wallet.WalletService)
	SetRiderCashDepositService(rc RiderCashDepositConfirmer)
	GetRiderCashLimit(ctx context.Context, riderID uuid.UUID) (*RiderCashLimit, error)
	RecordRiderCashDeposit(ctx context.Context, riderID uuid.UUID, amount float64) error
	GetSubscriptionPlans(ctx context.Context) ([]PlanInfoResponse, error)
	GetSubscriptionStatus(ctx context.Context, userID uuid.UUID) (*models.Subscription, error)
	Subscribe(ctx context.Context, userID uuid.UUID, req *SubscribePlanRequest) (*models.Subscription, error)
	CancelSubscription(ctx context.Context, userID uuid.UUID) error
	GetSubscriptionHistory(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Subscription, error)
	InitiateSSLCheckout(ctx context.Context, userID uuid.UUID, req *SSLCheckoutRequest) (map[string]interface{}, error)
	ExecuteSSLPayment(ctx context.Context, tranID, valID, bankTranID string) (*ExecuteSSLResult, error)
	UserOwnsRider(ctx context.Context, userID, riderID uuid.UUID) bool
}

type paymentService struct {
	repo         PaymentRepository
	db           *gorm.DB
	producer     *events.Producer
	sslStoreID   string
	sslStorePass string
	sslSandbox   bool
	sslValidate  sslValidator
	sslClient    sslcommerz.Client
	bkashClient  bkash.Client
	wallet       wallet.WalletService
	riderCash    RiderCashDepositConfirmer
	stripeCfg    *stripeConfig
	paypalClient *paypal.Client
}

func (s *paymentService) SetBKashClient(cli bkash.Client) {
	s.bkashClient = cli
}

func (s *paymentService) SetSSLClient(cli sslcommerz.Client) {
	s.sslClient = cli
}

// autoAcceptPaidOrder lets an auto-accept merchant's order move to confirmed once its online payment
// succeeded. Idempotent; errors are only logged and never fail the payment callback.
func (s *paymentService) autoAcceptPaidOrder(ctx context.Context, orderID uuid.UUID) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[payment] auto-accept panic for order %s: %v", orderID, r)
		}
	}()
	if err := order.NewOrderService(order.NewOrderRepository(s.db), s.db, s.producer).AutoAcceptIfEligible(ctx, orderID); err != nil {
		log.Printf("[payment] auto-accept after payment skipped for %s: %v", orderID, err)
	}
}

func (s *paymentService) SetWalletService(ws wallet.WalletService) {
	s.wallet = ws
}

func (s *paymentService) SetRiderCashDepositService(rc RiderCashDepositConfirmer) {
	s.riderCash = rc
}

func NewPaymentService(repo PaymentRepository, db *gorm.DB, producer *events.Producer) PaymentService {
	return &paymentService{repo: repo, db: db, producer: producer, sslValidate: validateSSLWithGateway}
}

func NewPaymentServiceWithSSL(repo PaymentRepository, db *gorm.DB, producer *events.Producer, storeID, storePass string, sandbox bool) PaymentService {
	return &paymentService{repo: repo, db: db, producer: producer, sslStoreID: storeID, sslStorePass: storePass, sslSandbox: sandbox, sslValidate: validateSSLWithGateway}
}

func (s *paymentService) GetWallet(ctx context.Context, userID uuid.UUID) (*models.Wallet, error) {
	wallet, err := s.repo.GetWalletByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if wallet == nil {
		w := &models.Wallet{
			UserID:   userID,
			Currency: "BDT",
			Balance:  0,
			IsActive: true,
		}
		if err := s.db.WithContext(ctx).Create(w).Error; err != nil {
			return nil, err
		}
		return w, nil
	}
	return wallet, nil
}

func (s *paymentService) GetTransactions(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.WalletTransaction, error) {
	return s.repo.GetTransactionsByUserID(ctx, userID, limit, offset)
}

func (s *paymentService) resolveOrderRef(ctx context.Context, ref string) uuid.UUID {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return uuid.Nil
	}
	if parsed, err := uuid.Parse(ref); err == nil {
		return parsed
	}
	if s.db == nil {
		return uuid.Nil
	}
	var o struct {
		ID uuid.UUID
	}
	if err := s.db.WithContext(ctx).Table("orders").Where("order_number = ? OR id::text = ?", ref, ref).Select("id").First(&o).Error; err == nil && o.ID != uuid.Nil {
		return o.ID
	}
	var rt struct {
		ID uuid.UUID
	}
	if err := s.db.WithContext(ctx).Table("ride_trips").Where("id::text = ? OR id::text LIKE ?", ref, "%"+ref+"%").Select("id").First(&rt).Error; err == nil && rt.ID != uuid.Nil {
		return rt.ID
	}
	var po struct {
		ID uuid.UUID
	}
	if err := s.db.WithContext(ctx).Table("parcel_orders").Where("tracking_code = ? OR id::text = ?", ref, ref).Select("id").First(&po).Error; err == nil && po.ID != uuid.Nil {
		return po.ID
	}
	return uuid.Nil
}

func (s *paymentService) InitiateBKashCheckout(ctx context.Context, userID uuid.UUID, req *BKashCheckoutRequest) (map[string]interface{}, error) {
	if req.OrderID == uuid.Nil && req.OrderRef != "" {
		req.OrderID = s.resolveOrderRef(ctx, req.OrderRef)
	}
	amountPaisa, err := s.resolvePayable(ctx, userID, req.OrderID, true)
	if err != nil {
		return nil, err
	}
	if req.Amount > 0 && ToPaisa(req.Amount) != amountPaisa {
		return nil, ErrAmountMismatch
	}

	invoiceNum := "ORDER-" + req.OrderID.String()
	amountBDT := fmt.Sprintf("%.2f", FromPaisa(amountPaisa))

	var paymentID string
	var gatewayURL string

	if s.bkashClient != nil {
		bkResp, err := s.bkashClient.CreatePayment(ctx, &bkash.CreatePaymentRequest{
			Amount:                amountBDT,
			MerchantInvoiceNumber: invoiceNum,
			PayerReference:        userID.String(),
		})
		if err != nil {
			return nil, fmt.Errorf("bKash payment initiation failed: %w", err)
		}
		paymentID = bkResp.PaymentID
		gatewayURL = bkResp.BKashURL
	} else {
		paymentID = "BKASH-PAY-" + uuid.New().String()
		gatewayURL = fmt.Sprintf("https://checkout.sandbox.bka.sh/payment/%s", paymentID)
	}

	gatewayLog := &PaymentGatewayLog{
		OrderID:   req.OrderID,
		Gateway:   GatewayBKash,
		PaymentID: paymentID,
		Amount:    amountPaisa,
		Status:    "initiated",
		CreatedAt: time.Now().UTC(),
	}

	if err := s.repo.CreatePaymentGatewayLog(ctx, gatewayLog); err != nil {
		return nil, fmt.Errorf("failed to initialize gateway session: %w", err)
	}

	return map[string]interface{}{
		"paymentID":   paymentID,
		"orderID":     req.OrderID,
		"amount":      FromPaisa(amountPaisa),
		"gateway_url": gatewayURL,
		"bkashURL":    gatewayURL,
		"status":      "initiated",
	}, nil
}

func (s *paymentService) ExecuteBKashPayment(ctx context.Context, paymentID, trxID string) (*ExecuteBKashResult, error) {
	var gatewayLog PaymentGatewayLog
	hasLog := false
	if err := s.db.WithContext(ctx).Where("payment_id = ?", paymentID).First(&gatewayLog).Error; err == nil {
		hasLog = true
	}
	if !hasLog {
		return nil, errors.New("unknown bKash payment session")
	}
	if gatewayLog.Status == "success" {
		existingTrx := ""
		if gatewayLog.TrxID != nil {
			existingTrx = *gatewayLog.TrxID
		}
		return &ExecuteBKashResult{
			PaymentID: paymentID,
			TrxID:     existingTrx,
			Amount:    FromPaisa(gatewayLog.Amount),
			OrderID:   gatewayLog.OrderID,
		}, nil
	}

	var invoiceNum string
	var paidAmount float64

	// If trxID is empty, execute directly with bKash API using paymentID
	if strings.TrimSpace(trxID) == "" && s.bkashClient != nil {
		bkResp, err := s.bkashClient.ExecutePayment(ctx, paymentID)
		if err != nil {
			return nil, fmt.Errorf("bKash execute failed: %w", err)
		}
		if bkResp.TransactionStatus != "" && !strings.EqualFold(strings.TrimSpace(bkResp.TransactionStatus), "Completed") {
			return nil, fmt.Errorf("bKash payment not completed: status=%s", bkResp.TransactionStatus)
		}
		trxID = bkResp.TrxID
		invoiceNum = bkResp.MerchantInvoiceNumber
		if amt, parseErr := strconv.ParseFloat(bkResp.Amount, 64); parseErr == nil {
			paidAmount = amt
		}
		if paidAmount <= 0 || int64(math.Round(paidAmount*100)) != gatewayLog.Amount {
			return nil, errors.New("bKash paid amount mismatch")
		}
	}

	if strings.TrimSpace(trxID) == "" {
		return nil, errors.New("gateway transaction id could not be obtained")
	}

	// Atomically lock gateway log row to prevent duplicate execution under concurrent callbacks.
	alreadyProcessed := false
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var locked PaymentGatewayLog
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", gatewayLog.ID).First(&locked).Error; err != nil {
			return err
		}
		if locked.Status == "success" {
			alreadyProcessed = true
			return nil
		}
		return tx.Model(&PaymentGatewayLog{}).Where("id = ?", locked.ID).Updates(map[string]interface{}{
			"trx_id": trxID,
			"status": "success",
		}).Error
	}); err != nil {
		return nil, fmt.Errorf("failed to finalize bKash log: %w", err)
	}
	if alreadyProcessed {
		return &ExecuteBKashResult{
			PaymentID: paymentID,
			TrxID:     trxID,
			Amount:    FromPaisa(gatewayLog.Amount),
			OrderID:   gatewayLog.OrderID,
		}, nil
	}
	if paidAmount == 0 {
		paidAmount = FromPaisa(gatewayLog.Amount)
	}

	// 1. Check if it's a Wallet Top-up intent
	isTopup := strings.HasPrefix(invoiceNum, "TOPUP-")
	if !isTopup && hasLog {
		var intent models.WalletTopupIntent
		if err := s.db.WithContext(ctx).Where("id = ? OR payment_ref = ?", gatewayLog.OrderID, paymentID).First(&intent).Error; err == nil {
			isTopup = true
			invoiceNum = intent.PaymentRef
		}
	}

	if isTopup {
		if s.wallet != nil && invoiceNum != "" {
			amountPaisa := int64(math.Round(paidAmount * 100))
			if amountPaisa == 0 && hasLog {
				amountPaisa = gatewayLog.Amount
			}
			_, _, _ = s.wallet.ConfirmTopup(ctx, invoiceNum, amountPaisa, trxID, "bkash-gateway")
		}
		return &ExecuteBKashResult{
			PaymentID:     paymentID,
			TrxID:         trxID,
			Amount:        paidAmount,
			InvoiceNumber: invoiceNum,
			IsTopup:       true,
		}, nil
	}

	// 1b. Rider instant cash-deposit payment (clears COD cash-in-hand debt).
	isCashDeposit := strings.HasPrefix(invoiceNum, "CASHDEP-")
	if isCashDeposit {
		if s.riderCash != nil && invoiceNum != "" {
			amountPaisa := int64(math.Round(paidAmount * 100))
			if amountPaisa == 0 && hasLog {
				amountPaisa = gatewayLog.Amount
			}
			_, _ = s.riderCash.ConfirmCashDepositPayment(ctx, invoiceNum, amountPaisa, trxID, "bkash-gateway")
		}
		return &ExecuteBKashResult{
			PaymentID:     paymentID,
			TrxID:         trxID,
			Amount:        paidAmount,
			InvoiceNumber: invoiceNum,
			IsTopup:       false,
		}, nil
	}

	// 2. Otherwise handle Order or Ride payment
	if hasLog && gatewayLog.OrderID != uuid.Nil {
		_ = s.db.WithContext(ctx).Model(&models.Order{}).
			Where("id = ? AND total_amount <= ?", gatewayLog.OrderID, gatewayLog.Amount).
			Updates(map[string]interface{}{
				"payment_status": "paid",
			}).Error
		s.autoAcceptPaidOrder(ctx, gatewayLog.OrderID)

		var ride models.RideTrip
		if err := s.db.WithContext(ctx).First(&ride, "id = ?", gatewayLog.OrderID).Error; err == nil {
			payMethod := GatewayBKash
			_ = s.db.WithContext(ctx).Model(&models.RideTrip{}).Where("id = ?", ride.ID).Updates(map[string]interface{}{
				"payment_id":     &gatewayLog.ID,
				"payment_method": &payMethod,
			})

			go func() {
				title := "Ride bKash Payment Completed"
				bodyText := fmt.Sprintf("BDT %d bKash payment completed successfully (TrxID: %s)", gatewayLog.Amount/100, trxID)
				_ = s.db.Exec(`
					INSERT INTO notifications (id, user_id, type, title, body, channel, is_read, sent_at, created_at)
					VALUES (gen_random_uuid(), ?, 'payment_success', ?, ?, 'push', false, now(), now())
				`, ride.RiderID, title, bodyText)
				if ride.DriverID != nil {
					var d models.Driver
					if err := s.db.First(&d, "id = ?", *ride.DriverID).Error; err == nil {
						_ = s.db.Exec(`
							INSERT INTO notifications (id, user_id, type, title, body, channel, is_read, sent_at, created_at)
							VALUES (gen_random_uuid(), ?, 'payment_success', ?, ?, 'push', false, now(), now())
						`, d.UserID, title, bodyText)
					}
				}
			}()
		}

		if s.producer != nil {
			_ = s.producer.Publish(ctx, events.TopicPaymentCompleted, gatewayLog.OrderID.String(), events.PaymentPayload{
				OrderID:       gatewayLog.OrderID.String(),
				Amount:        gatewayLog.Amount,
				Method:        GatewayBKash,
				TransactionID: trxID,
			})
		}

		return &ExecuteBKashResult{
			PaymentID:     paymentID,
			TrxID:         trxID,
			Amount:        paidAmount,
			InvoiceNumber: invoiceNum,
			IsTopup:       false,
			OrderID:       gatewayLog.OrderID,
		}, nil
	}

	return &ExecuteBKashResult{
		PaymentID:     paymentID,
		TrxID:         trxID,
		Amount:        paidAmount,
		InvoiceNumber: invoiceNum,
		IsTopup:       false,
	}, nil
}

func (s *paymentService) GetRiderCashLimit(ctx context.Context, riderID uuid.UUID) (*RiderCashLimit, error) {
	return s.repo.GetRiderCashLimit(ctx, riderID)
}

func (s *paymentService) RecordRiderCashDeposit(ctx context.Context, riderID uuid.UUID, amount float64) error {
	return s.repo.RecordRiderDeposit(ctx, riderID, ToPaisa(amount))
}

func (s *paymentService) GetSubscriptionPlans(ctx context.Context) ([]PlanInfoResponse, error) {
	plans, err := s.repo.GetActiveSubscriptionPlans(ctx)
	if err != nil {
		return nil, err
	}
	var resp []PlanInfoResponse
	for _, p := range plans {
		info := PlanInfoResponse{
			ID:       p.ID,
			Name:     p.Name,
			NameBn:   p.NameBn,
			Benefits: p.Benefits,
		}
		if p.PriceMonthly != nil {
			info.PriceMonthlyBDT = FromPaisa(*p.PriceMonthly)
		}
		if p.PriceYearly != nil {
			info.PriceYearlyBDT = FromPaisa(*p.PriceYearly)
		}
		resp = append(resp, info)
	}
	return resp, nil
}

func (s *paymentService) GetSubscriptionStatus(ctx context.Context, userID uuid.UUID) (*models.Subscription, error) {
	return s.repo.GetActiveSubscription(ctx, userID)
}

func (s *paymentService) Subscribe(ctx context.Context, userID uuid.UUID, req *SubscribePlanRequest) (*models.Subscription, error) {
	existing, err := s.repo.GetActiveSubscription(ctx, userID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("you already have an active subscription")
	}

	plan, err := s.repo.GetSubscriptionPlanByID(ctx, req.PlanID)
	if err != nil || plan == nil {
		return nil, errors.New("invalid subscription plan")
	}

	cycle := req.BillingCycle
	if cycle != "yearly" {
		cycle = "monthly"
	}

	var price int64
	if cycle == "yearly" && plan.PriceYearly != nil {
		price = *plan.PriceYearly
	} else if cycle == "monthly" && plan.PriceMonthly != nil {
		price = *plan.PriceMonthly
	}
	if price > 0 {
		if _, err := s.repo.DebitWallet(ctx, userID, price, "subscription", plan.ID.String(), "Subscription: "+plan.Name); err != nil {
			if errors.Is(err, ErrInsufficientBalance) || errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrInsufficientBalance
			}
			return nil, err
		}
	}

	now := time.Now().UTC()
	periodEnd := calculatePeriodEnd(now, cycle)
	sub := &models.Subscription{
		UserID:             userID,
		PlanID:             plan.ID,
		Status:             SubStatusActive,
		BillingCycle:       &cycle,
		CurrentPeriodStart: &now,
		CurrentPeriodEnd:   &periodEnd,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if err := s.repo.CreateSubscription(ctx, sub); err != nil {
		if price > 0 {
			_, _ = s.repo.CreditWallet(ctx, userID, price, SourceRefund, plan.ID.String(), "Subscription refund")
		}
		return nil, fmt.Errorf("failed to create subscription: %w", err)
	}

	return sub, nil
}

func (s *paymentService) CancelSubscription(ctx context.Context, userID uuid.UUID) error {
	existing, err := s.repo.GetActiveSubscription(ctx, userID)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("no active subscription found")
	}
	return s.repo.CancelSubscription(ctx, userID)
}

func (s *paymentService) GetSubscriptionHistory(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Subscription, error) {
	return s.repo.GetSubscriptionHistory(ctx, userID, limit, offset)
}

func (s *paymentService) InitiateSSLCheckout(ctx context.Context, userID uuid.UUID, req *SSLCheckoutRequest) (map[string]interface{}, error) {
	if req.OrderID == uuid.Nil && req.OrderRef != "" {
		req.OrderID = s.resolveOrderRef(ctx, req.OrderRef)
	}
	amountPaisa, err := s.resolvePayable(ctx, userID, req.OrderID, false)
	if err != nil {
		return nil, err
	}
	if req.Amount > 0 && ToPaisa(req.Amount) != amountPaisa {
		return nil, ErrAmountMismatch
	}

	tranID := fmt.Sprintf("KZ-ORD-%d-%s", time.Now().Unix(), uuid.New().String()[:6])

	gatewayLog := &PaymentGatewayLog{
		OrderID:   req.OrderID,
		Gateway:   GatewaySSLCommerz,
		PaymentID: tranID,
		Amount:    amountPaisa,
		Status:    "initiated",
		CreatedAt: time.Now().UTC(),
	}
	if err := s.repo.CreatePaymentGatewayLog(ctx, gatewayLog); err != nil {
		return nil, fmt.Errorf("failed to initialize gateway session: %w", err)
	}

	var gatewayURL string
	if s.sslClient != nil {
		var u models.User
		_ = s.db.WithContext(ctx).First(&u, "id = ?", userID)

		name := "Customer"
		if u.FullName != "" {
			name = u.FullName
		}
		phone := "01700000000"
		if u.Phone != "" {
			phone = u.Phone
		}
		email := "customer@kaziapp.com"
		if u.Email != nil && *u.Email != "" {
			email = *u.Email
		}

		sslResp, err := s.sslClient.InitSession(ctx, &sslcommerz.InitSessionRequest{
			TotalAmount:     FromPaisa(amountPaisa),
			Currency:        "BDT",
			TranID:          tranID,
			CustomerName:    name,
			CustomerPhone:   phone,
			CustomerEmail:   email,
			ProductName:     "KAZI Order Payment",
			ProductCategory: "General",
			ProductProfile:  "general",
			ValueA:          req.OrderID.String(),
			ValueB:          userID.String(),
		})
		if err != nil {
			return nil, fmt.Errorf("SSLCommerz checkout initiation failed: %w", err)
		}
		gatewayURL = sslResp.GatewayPageURL
	} else {
		baseURL := "https://sandbox.sslcommerz.com"
		if !s.sslSandbox {
			baseURL = "https://securepay.sslcommerz.com"
		}
		gatewayURL = fmt.Sprintf("%s/gwprocess/v4/api.php", baseURL)
	}

	return map[string]interface{}{
		"tran_id":     tranID,
		"order_id":    req.OrderID,
		"amount":      FromPaisa(amountPaisa),
		"gateway_url": gatewayURL,
		"store_id":    s.sslStoreID,
		"status":      "initiated",
	}, nil
}

// ExecuteSSLPayment never trusts the browser/IPN fields: the payment is re-validated
// server-to-server with SSLCommerz and the paid amount must equal the session amount.
func (s *paymentService) ExecuteSSLPayment(ctx context.Context, tranID, valID, bankTranID string) (*ExecuteSSLResult, error) {
	var gatewayLog PaymentGatewayLog
	if err := s.db.WithContext(ctx).Where("payment_id = ?", tranID).First(&gatewayLog).Error; err != nil {
		return nil, errors.New("payment session not found")
	}
	if gatewayLog.Gateway != GatewaySSLCommerz {
		return nil, errors.New("payment session not found")
	}
	if gatewayLog.Status == "success" {
		trx := valID
		if gatewayLog.TrxID != nil && *gatewayLog.TrxID != "" {
			trx = *gatewayLog.TrxID
		}
		return &ExecuteSSLResult{
			TranID:     tranID,
			ValID:      trx,
			BankTranID: trx,
			Amount:     FromPaisa(gatewayLog.Amount),
			OrderID:    gatewayLog.OrderID,
			IsTopup:    strings.HasPrefix(tranID, "KZ-TOP-"),
		}, nil
	}

	if strings.TrimSpace(valID) == "" {
		return nil, errors.New("validation id is required")
	}

	var status, respTranID, currencyType, respAmount, finalBankTran, cardType, valueA string

	if s.sslClient != nil {
		valResp, err := s.sslClient.ValidatePayment(ctx, valID)
		if err != nil {
			return nil, fmt.Errorf("gateway validation failed: %w", err)
		}
		status = valResp.Status
		respTranID = valResp.TranID
		currencyType = valResp.CurrencyType
		if currencyType == "" {
			currencyType = valResp.Currency
		}
		respAmount = valResp.Amount
		finalBankTran = valResp.BankTranID
		cardType = valResp.CardType
		valueA = valResp.ValueA
	} else if s.sslValidate != nil && s.sslStoreID != "" && s.sslStorePass != "" {
		baseURL := "https://sandbox.sslcommerz.com"
		if !s.sslSandbox {
			baseURL = "https://securepay.sslcommerz.com"
		}
		v, err := s.sslValidate(ctx, baseURL, s.sslStoreID, s.sslStorePass, valID)
		if err != nil {
			return nil, fmt.Errorf("gateway validation failed: %w", err)
		}
		status = v.Status
		respTranID = v.TranID
		currencyType = v.CurrencyType
		respAmount = v.Amount
		finalBankTran = v.BankTranID
	} else {
		return nil, ErrGatewayNotConfigured
	}

	if status != "VALID" && status != "VALIDATED" {
		return nil, errors.New("payment is not valid")
	}
	if respTranID != tranID {
		return nil, errors.New("transaction id mismatch")
	}
	if currencyType != "" && !strings.EqualFold(currencyType, "BDT") {
		return nil, errors.New("unsupported currency")
	}
	paidAmount, perr := strconv.ParseFloat(strings.TrimSpace(respAmount), 64)
	if perr != nil || int64(math.Round(paidAmount*100)) != gatewayLog.Amount {
		return nil, ErrAmountMismatch
	}

	finalTrxID := finalBankTran
	if finalTrxID == "" {
		finalTrxID = bankTranID
	}
	if finalTrxID == "" {
		finalTrxID = valID
	}

	if err := s.repo.UpdatePaymentGatewayLog(ctx, tranID, finalTrxID, "success"); err != nil {
		return nil, err
	}

	// Determine if this is a Wallet Top-up
	isTopup := strings.HasPrefix(tranID, "KZ-TOP-") || strings.HasPrefix(valueA, "TOPUP-")
	if !isTopup {
		var intent models.WalletTopupIntent
		if err := s.db.WithContext(ctx).First(&intent, "id = ?", gatewayLog.OrderID).Error; err == nil {
			isTopup = true
			if valueA == "" {
				valueA = intent.PaymentRef
			}
		}
	}

	if isTopup {
		if s.wallet != nil && valueA != "" {
			_, _, _ = s.wallet.ConfirmTopup(ctx, valueA, gatewayLog.Amount, finalTrxID, "sslcommerz-gateway")
		}
		return &ExecuteSSLResult{
			TranID:     tranID,
			ValID:      valID,
			BankTranID: finalTrxID,
			Amount:     paidAmount,
			CardType:   cardType,
			IsTopup:    true,
			PaymentRef: valueA,
		}, nil
	}

	// Rider instant cash-deposit payment (clears COD cash-in-hand debt).
	isCashDeposit := strings.HasPrefix(tranID, "KZ-CASHDEP-") || strings.HasPrefix(valueA, "CASHDEP-")
	if isCashDeposit {
		if s.riderCash != nil && valueA != "" {
			_, _ = s.riderCash.ConfirmCashDepositPayment(ctx, valueA, gatewayLog.Amount, finalTrxID, "sslcommerz-gateway")
		}
		return &ExecuteSSLResult{
			TranID:     tranID,
			ValID:      valID,
			BankTranID: finalTrxID,
			Amount:     paidAmount,
			CardType:   cardType,
			IsTopup:    false,
			PaymentRef: valueA,
		}, nil
	}

	// Otherwise Order / Ride
	if gatewayLog.OrderID != uuid.Nil {
		_ = s.db.WithContext(ctx).Model(&models.Order{}).
			Where("id = ? AND total_amount <= ?", gatewayLog.OrderID, gatewayLog.Amount).
			Updates(map[string]interface{}{"payment_status": "paid"}).Error
		s.autoAcceptPaidOrder(ctx, gatewayLog.OrderID)

		var ride models.RideTrip
		if err := s.db.WithContext(ctx).First(&ride, "id = ?", gatewayLog.OrderID).Error; err == nil {
			payMethod := GatewaySSLCommerz
			_ = s.db.WithContext(ctx).Model(&models.RideTrip{}).Where("id = ?", ride.ID).Updates(map[string]interface{}{
				"payment_id":     &gatewayLog.ID,
				"payment_method": &payMethod,
			})
			go func() {
				title := "Card / SSL Payment Completed"
				bodyText := fmt.Sprintf("BDT %d card payment completed successfully (TrxID: %s)", gatewayLog.Amount/100, finalTrxID)
				_ = s.db.Exec(`
					INSERT INTO notifications (id, user_id, type, title, body, channel, is_read, sent_at, created_at)
					VALUES (gen_random_uuid(), ?, 'payment_success', ?, ?, 'push', false, now(), now())
				`, ride.RiderID, title, bodyText)
			}()
		}

		if s.producer != nil {
			_ = s.producer.Publish(ctx, events.TopicPaymentCompleted, gatewayLog.OrderID.String(), events.PaymentPayload{
				OrderID:       gatewayLog.OrderID.String(),
				Amount:        gatewayLog.Amount,
				Method:        GatewaySSLCommerz,
				TransactionID: finalTrxID,
			})
		}

		return &ExecuteSSLResult{
			TranID:     tranID,
			ValID:      valID,
			BankTranID: finalTrxID,
			Amount:     paidAmount,
			CardType:   cardType,
			IsTopup:    false,
			OrderID:    gatewayLog.OrderID,
		}, nil
	}

	return &ExecuteSSLResult{
		TranID:     tranID,
		ValID:      valID,
		BankTranID: finalTrxID,
		Amount:     paidAmount,
		CardType:   cardType,
		IsTopup:    false,
	}, nil
}

var (
	ErrAmountMismatch       = errors.New("Amount does not match the order total")
	ErrGatewayNotConfigured = errors.New("Payment gateway is not configured")
	ErrPayableNotFound      = errors.New("Order or ride not found")
	ErrAlreadyPaid          = errors.New("This order is already paid")
)

// resolvePayable returns the server-side amount (paisa) the caller must pay. The
// client-supplied amount is never trusted, and callers can only pay their own order/ride.
func (s *paymentService) resolvePayable(ctx context.Context, userID, id uuid.UUID, allowRide bool) (int64, error) {
	var o models.Order
	if err := s.db.WithContext(ctx).First(&o, "id = ?", id).Error; err == nil {
		if o.UserID != userID {
			return 0, ErrPayableNotFound
		}
		if o.PaymentStatus == "paid" {
			return 0, ErrAlreadyPaid
		}
		if o.TotalAmount <= 0 {
			return 0, ErrPayableNotFound
		}
		return o.TotalAmount, nil
	}
	if allowRide {
		var ride models.RideTrip
		if err := s.db.WithContext(ctx).First(&ride, "id = ?", id).Error; err == nil {
			if ride.RiderID != userID || ride.TotalFare <= 0 {
				return 0, ErrPayableNotFound
			}
			return ride.TotalFare, nil
		}
	}
	return 0, ErrPayableNotFound
}

// UserOwnsRider reports whether riderID refers to the caller's own driver profile or user id.
func (s *paymentService) UserOwnsRider(ctx context.Context, userID, riderID uuid.UUID) bool {
	if userID == riderID {
		return true
	}
	var n int64
	if err := s.db.WithContext(ctx).Table("drivers").
		Where("id = ? AND user_id = ?", riderID, userID).Count(&n).Error; err != nil {
		return false
	}
	return n > 0
}

type sslValidator func(ctx context.Context, baseURL, storeID, storePass, valID string) (*sslValidation, error)

type sslValidation struct {
	Status       string `json:"status"`
	TranID       string `json:"tran_id"`
	Amount       string `json:"amount"`
	CurrencyType string `json:"currency_type"`
	BankTranID   string `json:"bank_tran_id"`
}

func validateSSLWithGateway(ctx context.Context, baseURL, storeID, storePass, valID string) (*sslValidation, error) {
	q := url.Values{}
	q.Set("val_id", valID)
	q.Set("store_id", storeID)
	q.Set("store_passwd", storePass)
	q.Set("format", "json")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/validator/api/validationserverAPI.php?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("validator returned %d", resp.StatusCode)
	}
	var out sslValidation
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}

func calculatePeriodEnd(start time.Time, billingCycle string) time.Time {
	if billingCycle == "yearly" {
		return start.AddDate(1, 0, 0)
	}
	return start.AddDate(0, 1, 0)
}
