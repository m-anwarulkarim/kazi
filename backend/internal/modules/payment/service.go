package payment

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type PaymentService interface {
	GetWallet(ctx context.Context, userID uuid.UUID) (*models.Wallet, error)
	TopupWallet(ctx context.Context, userID uuid.UUID, amount float64, refID string) (*models.Wallet, error)
	GetTransactions(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.WalletTransaction, error)
	InitiateBKashCheckout(ctx context.Context, req *BKashCheckoutRequest) (map[string]interface{}, error)
	ExecuteBKashPayment(ctx context.Context, paymentID, trxID string) error
	GetRiderCashLimit(ctx context.Context, riderID uuid.UUID) (*RiderCashLimit, error)
	RecordRiderCashDeposit(ctx context.Context, riderID uuid.UUID, amount float64) error
	GetSubscriptionPlans(ctx context.Context) ([]PlanInfoResponse, error)
	GetSubscriptionStatus(ctx context.Context, userID uuid.UUID) (*models.Subscription, error)
	Subscribe(ctx context.Context, userID uuid.UUID, req *SubscribePlanRequest) (*models.Subscription, error)
	CancelSubscription(ctx context.Context, userID uuid.UUID) error
	GetSubscriptionHistory(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Subscription, error)
	InitiateSSLCheckout(ctx context.Context, req *SSLCheckoutRequest) (map[string]interface{}, error)
	ExecuteSSLPayment(ctx context.Context, tranID, valID, bankTranID string) error
}

type paymentService struct {
	repo         PaymentRepository
	db           *gorm.DB
	producer     *events.Producer
	sslStoreID   string
	sslStorePass string
	sslSandbox   bool
}

func NewPaymentService(repo PaymentRepository, db *gorm.DB, producer *events.Producer) PaymentService {
	return &paymentService{repo: repo, db: db, producer: producer}
}

func NewPaymentServiceWithSSL(repo PaymentRepository, db *gorm.DB, producer *events.Producer, storeID, storePass string, sandbox bool) PaymentService {
	return &paymentService{repo: repo, db: db, producer: producer, sslStoreID: storeID, sslStorePass: storePass, sslSandbox: sandbox}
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

func (s *paymentService) TopupWallet(ctx context.Context, userID uuid.UUID, amount float64, refID string) (*models.Wallet, error) {
	return s.repo.CreditWallet(ctx, userID, ToPaisa(amount), SourceWalletTopup, refID, "Digital wallet manual top-up")
}

func (s *paymentService) GetTransactions(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.WalletTransaction, error) {
	return s.repo.GetTransactionsByUserID(ctx, userID, limit, offset)
}

func (s *paymentService) InitiateBKashCheckout(ctx context.Context, req *BKashCheckoutRequest) (map[string]interface{}, error) {
	var o models.Order
	if err := s.db.WithContext(ctx).First(&o, "id = ?", req.OrderID).Error; err != nil {
		var ride models.RideTrip
		if errRide := s.db.WithContext(ctx).First(&ride, "id = ?", req.OrderID).Error; errRide != nil {
			return nil, errors.New("order or ride not found")
		}
	}

	paymentID := fmt.Sprintf("BKASH-PAY-%d-%04d", time.Now().Unix(), rand.Intn(10000))

	gatewayLog := &PaymentGatewayLog{
		OrderID:   req.OrderID,
		Gateway:   GatewayBKash,
		PaymentID: paymentID,
		Amount:    ToPaisa(req.Amount),
		Status:    "initiated",
		CreatedAt: time.Now().UTC(),
	}

	if err := s.repo.CreatePaymentGatewayLog(ctx, gatewayLog); err != nil {
		return nil, fmt.Errorf("failed to initialize gateway session: %w", err)
	}

	return map[string]interface{}{
		"paymentID":   paymentID,
		"orderID":     req.OrderID,
		"amount":      req.Amount,
		"gateway_url": fmt.Sprintf("https://checkout.sandbox.bka.sh/payment/%s", paymentID),
		"status":      "initiated",
	}, nil
}

func (s *paymentService) ExecuteBKashPayment(ctx context.Context, paymentID, trxID string) error {
	var gatewayLog PaymentGatewayLog
	if err := s.db.WithContext(ctx).Where("payment_id = ?", paymentID).First(&gatewayLog).Error; err != nil {
		return errors.New("payment session not found")
	}

	if trxID == "" {
		trxID = fmt.Sprintf("TRX-%06d", rand.Intn(1000000))
	}

	if err := s.repo.UpdatePaymentGatewayLog(ctx, paymentID, trxID, "success"); err != nil {
		return err
	}

	// Update Order if orderID belongs to an order
	_ = s.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", gatewayLog.OrderID).
		Updates(map[string]interface{}{
			"payment_status": "paid",
		}).Error

	// Update RideTrip if orderID belongs to a ride
	var ride models.RideTrip
	if err := s.db.WithContext(ctx).First(&ride, "id = ?", gatewayLog.OrderID).Error; err == nil {
		payMethod := GatewayBKash
		_ = s.db.WithContext(ctx).Model(&models.RideTrip{}).Where("id = ?", ride.ID).Updates(map[string]interface{}{
			"payment_id":     &gatewayLog.ID,
			"payment_method": &payMethod,
		})

		// Notify passenger & driver of successful bKash payment
		go func() {
			title := "রাইড বিকাশ পেমেন্ট সম্পন্ন"
			bodyText := fmt.Sprintf("৳%d বিকাশ পেমেন্ট সফলভাবে সম্পন্ন হয়েছে (TrxID: %s)", gatewayLog.Amount/100, trxID)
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

	return nil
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

func (s *paymentService) InitiateSSLCheckout(ctx context.Context, req *SSLCheckoutRequest) (map[string]interface{}, error) {
	var o models.Order
	if err := s.db.WithContext(ctx).First(&o, "id = ?", req.OrderID).Error; err != nil {
		return nil, errors.New("order not found")
	}

	tranID := fmt.Sprintf("SSL-%d-%04d", time.Now().Unix(), rand.Intn(10000))

	gatewayLog := &PaymentGatewayLog{
		OrderID:   req.OrderID,
		Gateway:   GatewaySSLCommerz,
		PaymentID: tranID,
		Amount:    ToPaisa(req.Amount),
		Status:    "initiated",
		CreatedAt: time.Now().UTC(),
	}
	if err := s.repo.CreatePaymentGatewayLog(ctx, gatewayLog); err != nil {
		return nil, fmt.Errorf("failed to initialize gateway session: %w", err)
	}

	baseURL := "https://sandbox.sslcommerz.com"
	if !s.sslSandbox {
		baseURL = "https://securepay.sslcommerz.com"
	}

	return map[string]interface{}{
		"tran_id":     tranID,
		"order_id":    req.OrderID,
		"amount":      req.Amount,
		"gateway_url": fmt.Sprintf("%s/gwprocess/v4/api.php", baseURL),
		"store_id":    s.sslStoreID,
		"status":      "initiated",
	}, nil
}

func (s *paymentService) ExecuteSSLPayment(ctx context.Context, tranID, valID, bankTranID string) error {
	var gatewayLog PaymentGatewayLog
	if err := s.db.WithContext(ctx).Where("payment_id = ?", tranID).First(&gatewayLog).Error; err != nil {
		return errors.New("payment session not found")
	}

	finalTrxID := bankTranID
	if finalTrxID == "" {
		finalTrxID = valID
	}

	if err := s.repo.UpdatePaymentGatewayLog(ctx, tranID, finalTrxID, "success"); err != nil {
		return err
	}

	if err := s.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", gatewayLog.OrderID).
		Updates(map[string]interface{}{"payment_status": "paid"}).Error; err != nil {
		return err
	}

	if s.producer != nil {
		_ = s.producer.Publish(ctx, events.TopicPaymentCompleted, gatewayLog.OrderID.String(), events.PaymentPayload{
			OrderID:       gatewayLog.OrderID.String(),
			Amount:        gatewayLog.Amount,
			Method:        GatewaySSLCommerz,
			TransactionID: finalTrxID,
		})
	}

	return nil
}

func calculatePeriodEnd(start time.Time, billingCycle string) time.Time {
	if billingCycle == "yearly" {
		return start.AddDate(1, 0, 0)
	}
	return start.AddDate(0, 1, 0)
}
