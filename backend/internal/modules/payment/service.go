package payment

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/kazi/delivery-platform/internal/modules/order"
	"gorm.io/gorm"
)

type PaymentService interface {
	GetWallet(ctx context.Context, userID uint) (*Wallet, error)
	TopupWallet(ctx context.Context, userID uint, amount float64, refID string) (*Wallet, error)
	GetTransactions(ctx context.Context, userID uint, limit, offset int) ([]WalletTransaction, error)
	InitiateBKashCheckout(ctx context.Context, req *BKashCheckoutRequest) (map[string]interface{}, error)
	ExecuteBKashPayment(ctx context.Context, paymentID, trxID string) error
	GetRiderCashLimit(ctx context.Context, riderID uint) (*RiderCashLimit, error)
	RecordRiderCashDeposit(ctx context.Context, riderID uint, amount float64) error
	GetVIPPlans(ctx context.Context) []VIPPlanInfo
	GetVIPStatus(ctx context.Context, customerID uint) (*VIPSubscription, error)
	SubscribeVIP(ctx context.Context, customerID uint, req *SubscribeVIPRequest) (*VIPSubscription, error)
	CancelVIP(ctx context.Context, customerID uint) error
	GetVIPHistory(ctx context.Context, customerID uint, limit, offset int) ([]VIPSubscription, error)
}

type paymentService struct {
	repo PaymentRepository
	db   *gorm.DB
}

func NewPaymentService(repo PaymentRepository, db *gorm.DB) PaymentService {
	return &paymentService{repo: repo, db: db}
}

func (s *paymentService) GetWallet(ctx context.Context, userID uint) (*Wallet, error) {
	wallet, err := s.repo.GetWalletByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if wallet == nil {
		// First-time wallet initialization (auto-created on signup)
		w := &Wallet{
			UserID:   userID,
			UserRole: "CUSTOMER",
			Currency: "BDT",
			Balance:  0.00,
			Version:  1,
		}
		if err := s.db.WithContext(ctx).Create(w).Error; err != nil {
			return nil, err
		}
		return w, nil
	}
	return wallet, nil
}

func (s *paymentService) TopupWallet(ctx context.Context, userID uint, amount float64, refID string) (*Wallet, error) {
	return s.repo.CreditWallet(ctx, userID, amount, SourceWalletTopup, refID, "Digital wallet manual top-up")
}

func (s *paymentService) GetTransactions(ctx context.Context, userID uint, limit, offset int) ([]WalletTransaction, error) {
	return s.repo.GetTransactionsByUserID(ctx, userID, limit, offset)
}

func (s *paymentService) InitiateBKashCheckout(ctx context.Context, req *BKashCheckoutRequest) (map[string]interface{}, error) {
	var o order.Order
	if err := s.db.WithContext(ctx).First(&o, req.OrderID).Error; err != nil {
		return nil, errors.New("order not found")
	}

	paymentID := fmt.Sprintf("BKASH-PAY-%d-%04d", time.Now().Unix(), rand.Intn(10000))

	gatewayLog := &PaymentGatewayLog{
		OrderID:    req.OrderID,
		Gateway:    "BKASH",
		PaymentID:  paymentID,
		Amount:     req.Amount,
		Status:     "Initiated",
		CreatedAt:  time.Now().UTC(),
	}

	if err := s.repo.CreatePaymentGatewayLog(ctx, gatewayLog); err != nil {
		return nil, fmt.Errorf("failed to initialize gateway session: %w", err)
	}

	return map[string]interface{}{
		"paymentID":   paymentID,
		"orderID":     req.OrderID,
		"amount":      req.Amount,
		"gateway_url": fmt.Sprintf("https://checkout.sandbox.bka.sh/payment/%s", paymentID),
		"status":      "Initiated",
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

	if err := s.repo.UpdatePaymentGatewayLog(ctx, paymentID, trxID, "Success"); err != nil {
		return err
	}

	// Update order to PAID
	return s.db.WithContext(ctx).Model(&order.Order{}).Where("id = ?", gatewayLog.OrderID).
		Updates(map[string]interface{}{
			"payment_status": order.PaymentStatusPaid,
			"transaction_id": trxID,
		}).Error
}

func (s *paymentService) GetRiderCashLimit(ctx context.Context, riderID uint) (*RiderCashLimit, error) {
	return s.repo.GetRiderCashLimit(ctx, riderID)
}

func (s *paymentService) RecordRiderCashDeposit(ctx context.Context, riderID uint, amount float64) error {
	return s.repo.RecordRiderDeposit(ctx, riderID, amount)
}

var vipPlans = []VIPPlanInfo{
	{Plan: VIPPlanMonthly, PriceBDT: 199, DurationDays: 30, FreeDeliveries: 15},
	{Plan: VIPPlanQuarterly, PriceBDT: 499, DurationDays: 90, FreeDeliveries: 50},
	{Plan: VIPPlanYearly, PriceBDT: 1499, DurationDays: 365, FreeDeliveries: 200},
}

func (s *paymentService) GetVIPPlans(ctx context.Context) []VIPPlanInfo {
	return vipPlans
}

func (s *paymentService) GetVIPStatus(ctx context.Context, customerID uint) (*VIPSubscription, error) {
	return s.repo.GetActiveVIPSubscription(ctx, customerID)
}

func (s *paymentService) SubscribeVIP(ctx context.Context, customerID uint, req *SubscribeVIPRequest) (*VIPSubscription, error) {
	existing, err := s.repo.GetActiveVIPSubscription(ctx, customerID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("you already have an active VIP subscription")
	}

	var planInfo *VIPPlanInfo
	for _, p := range vipPlans {
		if p.Plan == req.Plan {
			planInfo = &p
			break
		}
	}
	if planInfo == nil {
		return nil, errors.New("invalid VIP plan")
	}

	now := time.Now().UTC()
	sub := &VIPSubscription{
		CustomerID:     customerID,
		Plan:           req.Plan,
		Status:         SubStatusActive,
		PricePaid:      planInfo.PriceBDT,
		Currency:       "BDT",
		StartsAt:       now,
		ExpiresAt:      now.AddDate(0, 0, planInfo.DurationDays),
		AutoRenew:      true,
		PaymentGateway: req.PaymentGateway,
		GatewayTrxID:   req.GatewayTrxID,
		FreeDeliveries: planInfo.FreeDeliveries,
		UsedDeliveries: 0,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.repo.CreateVIPSubscription(ctx, sub); err != nil {
		return nil, fmt.Errorf("failed to create VIP subscription: %w", err)
	}

	return sub, nil
}

func (s *paymentService) CancelVIP(ctx context.Context, customerID uint) error {
	existing, err := s.repo.GetActiveVIPSubscription(ctx, customerID)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("no active VIP subscription found")
	}
	return s.repo.CancelVIPSubscription(ctx, customerID)
}

func (s *paymentService) GetVIPHistory(ctx context.Context, customerID uint, limit, offset int) ([]VIPSubscription, error) {
	return s.repo.GetVIPSubscriptionHistory(ctx, customerID, limit, offset)
}
