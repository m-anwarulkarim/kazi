package wallet

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/payment/bkash"
	"github.com/kazi/delivery-platform/internal/payment/sslcommerz"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	MinTopupPaisa        int64 = 1000
	MaxTopupPaisa        int64 = 5_000_000
	maxPendingTopups           = 5
	topupIntentTTL             = 24 * time.Hour
	topupRefPrefix             = "TOPUP-"
	topupConfirmedByDev        = "dev-autoconfirm"
	topupConfirmedByHook       = "gateway-webhook"
)

var (
	ErrInvalidTopupMethod   = errors.New("Unsupported payment method")
	ErrTopupAmountRange     = errors.New("টপ-আপের পরিমাণ ৳১০ থেকে ৳৫০,০০০ এর মধ্যে হতে হবে | Top-up amount must be between ৳10 and ৳50,000")
	ErrTooManyPendingTopups = errors.New("Too many pending top-ups, complete them first")
	ErrTopupNotFound        = errors.New("Top-up request not found")
	ErrTopupAmountMismatch  = errors.New("Paid amount does not match the top-up request")
	ErrTopupNotPending      = errors.New("This top-up is no longer pending")
	ErrDuplicateGatewayTxn  = errors.New("This transaction id was already used")
	ErrTopupInvalidInput    = errors.New("payment reference and gateway transaction id are required")
)

var allowedTopupMethods = map[string]bool{
	"bkash": true, "nagad": true, "rocket": true, "card": true, "sslcommerz": true, "stripe": true, "apple_pay": true, "google_pay": true, "bank": true,
}

// Topup records a PENDING top-up intent. It never credits the wallet by itself:
// the balance changes only through ConfirmTopup (verified webhook, admin approval,
// or the explicitly enabled, non-production dev auto-confirm switch).
func (s *walletService) Topup(ctx context.Context, userID uuid.UUID, req *TopupRequest) (*models.WalletTopupIntent, error) {
	method := strings.ToLower(strings.TrimSpace(req.Method))
	if !allowedTopupMethods[method] {
		return nil, ErrInvalidTopupMethod
	}
	if req.Amount < MinTopupPaisa || req.Amount > MaxTopupPaisa {
		return nil, ErrTopupAmountRange
	}

	if _, err := s.GetOrCreateWallet(ctx, userID); err != nil {
		return nil, err
	}

	var pending int64
	if err := s.db.WithContext(ctx).Model(&models.WalletTopupIntent{}).
		Where("user_id = ? AND status = ? AND expires_at > ?", userID, models.TopupStatusPending, time.Now()).
		Count(&pending).Error; err != nil {
		return nil, err
	}
	if pending >= maxPendingTopups {
		return nil, ErrTooManyPendingTopups
	}

	now := time.Now().UTC()
	intent := &models.WalletTopupIntent{
		ID:         uuid.New(),
		UserID:     userID,
		Amount:     req.Amount,
		Method:     method,
		Status:     models.TopupStatusPending,
		PaymentRef: topupRefPrefix + uuid.New().String(),
		CreatedAt:  now,
		ExpiresAt:  now.Add(topupIntentTTL),
	}
	if err := s.db.WithContext(ctx).Create(intent).Error; err != nil {
		return nil, err
	}

	if method == "bkash" && s.bkashClient != nil {
		amountBDT := fmt.Sprintf("%.2f", float64(intent.Amount)/100.0)
		bkashResp, err := s.bkashClient.CreatePayment(ctx, &bkash.CreatePaymentRequest{
			Amount:                amountBDT,
			MerchantInvoiceNumber: intent.PaymentRef,
			PayerReference:        userID.String(),
		})
		if err != nil {
			return nil, fmt.Errorf("bKash payment initiation failed: %w", err)
		}
		intent.GatewayURL = bkashResp.BKashURL
		intent.PaymentID = bkashResp.PaymentID
	}

	if (method == "card" || method == "sslcommerz" || method == "nagad") && s.sslClient != nil {
		amountBDT := float64(intent.Amount) / 100.0
		// Unique transaction ID under 30 chars for SSLCommerz
		tranID := fmt.Sprintf("KZ-TOP-%d-%s", time.Now().Unix(), uuid.New().String()[:6])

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

		multiCard := ""
		if method == "nagad" {
			multiCard = "nagad"
		}

		sslResp, err := s.sslClient.InitSession(ctx, &sslcommerz.InitSessionRequest{
			TotalAmount:     amountBDT,
			Currency:        "BDT",
			TranID:          tranID,
			MultiCardName:   multiCard,
			CustomerName:    name,
			CustomerPhone:   phone,
			CustomerEmail:   email,
			ProductName:     "KAZI Wallet Topup",
			ProductCategory: "Wallet",
			ProductProfile:  "general",
			ValueA:          intent.PaymentRef,
			ValueB:          userID.String(),
		})
		if err != nil {
			return nil, fmt.Errorf("SSLCommerz payment initiation failed: %w", err)
		}
		intent.GatewayURL = sslResp.GatewayPageURL
		intent.PaymentID = tranID

		_ = s.db.WithContext(ctx).Create(&models.PaymentGatewayLog{
			OrderID:   intent.ID,
			Gateway:   "sslcommerz",
			PaymentID: tranID,
			Amount:    intent.Amount,
			Status:    "initiated",
			CreatedAt: time.Now().UTC(),
		})
	}

	if s.devAutoConfirm {
		confirmed, _, err := s.ConfirmTopup(ctx, intent.PaymentRef, intent.Amount, "DEV-"+intent.ID.String(), topupConfirmedByDev)
		if err != nil {
			return nil, err
		}
		return confirmed, nil
	}
	return intent, nil
}

// ConfirmTopup credits the wallet exactly once for a verified payment. Callers must
// have verified the payment (signature / gateway validation / admin review) first.
// The second return value reports whether this call actually moved money.
func (s *walletService) ConfirmTopup(ctx context.Context, paymentRef string, paidAmount int64, gatewayTxnID, confirmedBy string) (*models.WalletTopupIntent, bool, error) {
	paymentRef = strings.TrimSpace(paymentRef)
	gatewayTxnID = strings.TrimSpace(gatewayTxnID)
	if paymentRef == "" || gatewayTxnID == "" {
		return nil, false, ErrTopupInvalidInput
	}

	var preUserID uuid.UUID
	_ = s.db.WithContext(ctx).Raw(`SELECT user_id FROM wallet_topup_intents WHERE payment_ref = ? LIMIT 1`, paymentRef).Scan(&preUserID)
	walletCurrency := walletCurrencyForUser(ctx, s.db, preUserID)

	var intent models.WalletTopupIntent
	credited := false

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("payment_ref = ?", paymentRef).First(&intent).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrTopupNotFound
			}
			return err
		}

		if intent.Status == models.TopupStatusCompleted {
			return nil
		}
		if intent.Status != models.TopupStatusPending {
			return ErrTopupNotPending
		}
		if paidAmount != intent.Amount {
			return ErrTopupAmountMismatch
		}

		if err := tx.Exec(`
			INSERT INTO wallets (id, user_id, balance, currency, is_active, daily_limit, created_at, updated_at)
			VALUES (?, ?, 0, ?, true, 50000000, now(), now())
			ON CONFLICT (user_id) DO NOTHING`, uuid.New(), intent.UserID, walletCurrency).Error; err != nil {
			return err
		}

		var w models.Wallet
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ?", intent.UserID).First(&w).Error; err != nil {
			return err
		}

		newBalance := w.Balance + intent.Amount
		if err := tx.Model(&models.Wallet{}).Where("id = ?", w.ID).
			Updates(map[string]interface{}{"balance": newBalance, "updated_at": time.Now().UTC()}).Error; err != nil {
			return err
		}

		desc := "Wallet top-up via " + intent.Method
		refType := "wallet_topup"
		if err := tx.Create(&models.WalletTransaction{
			ID:            uuid.New(),
			CreatedAt:     time.Now().UTC(),
			WalletID:      w.ID,
			Type:          models.WalletTxTopup,
			Amount:        intent.Amount,
			BalanceAfter:  newBalance,
			ReferenceType: &refType,
			ReferenceID:   &intent.ID,
			Description:   &desc,
		}).Error; err != nil {
			return err
		}

		completedAt := time.Now().UTC()
		if err := tx.Model(&models.WalletTopupIntent{}).Where("id = ?", intent.ID).Updates(map[string]interface{}{
			"status":         models.TopupStatusCompleted,
			"gateway_txn_id": gatewayTxnID,
			"confirmed_by":   confirmedBy,
			"completed_at":   completedAt,
		}).Error; err != nil {
			return err
		}

		intent.Status = models.TopupStatusCompleted
		intent.GatewayTxnID = &gatewayTxnID
		intent.ConfirmedBy = &confirmedBy
		intent.CompletedAt = &completedAt
		credited = true
		return nil
	})
	if err != nil {
		if strings.Contains(err.Error(), "uq_wallet_topup_gateway_txn") {
			return nil, false, ErrDuplicateGatewayTxn
		}
		return nil, false, err
	}
	return &intent, credited, nil
}

// ApproveTopup is the manual review path: an admin who verified the money arrived
// (e.g. a bKash TrxID in the merchant statement) confirms the intent.
func (s *walletService) ApproveTopup(ctx context.Context, intentID uuid.UUID, gatewayTxnID string, adminID uuid.UUID) (*models.WalletTopupIntent, bool, error) {
	var intent models.WalletTopupIntent
	if err := s.db.WithContext(ctx).Where("id = ?", intentID).First(&intent).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, ErrTopupNotFound
		}
		return nil, false, err
	}
	return s.ConfirmTopup(ctx, intent.PaymentRef, intent.Amount, gatewayTxnID, "admin:"+adminID.String())
}

func (s *walletService) RejectTopup(ctx context.Context, intentID uuid.UUID, reason string) error {
	res := s.db.WithContext(ctx).Model(&models.WalletTopupIntent{}).
		Where("id = ? AND status = ?", intentID, models.TopupStatusPending).
		Updates(map[string]interface{}{"status": models.TopupStatusFailed, "failure_reason": reason})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrTopupNotPending
	}
	return nil
}

func (s *walletService) ListTopups(ctx context.Context, status string, limit int) ([]models.WalletTopupIntent, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := s.db.WithContext(ctx).Model(&models.WalletTopupIntent{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var list []models.WalletTopupIntent
	err := q.Order("created_at DESC").Limit(limit).Find(&list).Error
	return list, err
}
