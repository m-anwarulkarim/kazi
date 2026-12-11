package payment

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrInsufficientBalance = errors.New("insufficient wallet balance")
	ErrCashLimitExceeded   = errors.New("rider cash collection limit exceeded")
)

type PaymentRepository interface {
	GetWalletByUserID(ctx context.Context, userID uuid.UUID) (*models.Wallet, error)
	CreditWallet(ctx context.Context, userID uuid.UUID, amountPaisa int64, source, refID, desc string) (*models.Wallet, error)
	DebitWallet(ctx context.Context, userID uuid.UUID, amountPaisa int64, source, refID, desc string) (*models.Wallet, error)
	GetTransactionsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.WalletTransaction, error)

	GetRiderCashLimit(ctx context.Context, riderID uuid.UUID) (*RiderCashLimit, error)
	AddRiderCashCollection(ctx context.Context, riderID uuid.UUID, amountPaisa int64) error
	RecordRiderDeposit(ctx context.Context, riderID uuid.UUID, amountPaisa int64) error

	CreatePaymentGatewayLog(ctx context.Context, log *PaymentGatewayLog) error
	UpdatePaymentGatewayLog(ctx context.Context, paymentID string, trxID string, status string) error

	CreateSettlement(ctx context.Context, settlement *models.MerchantSettlement) error
	GetPendingSettlements(ctx context.Context) ([]models.MerchantSettlement, error)

	GetActiveSubscription(ctx context.Context, userID uuid.UUID) (*models.Subscription, error)
	CreateSubscription(ctx context.Context, sub *models.Subscription) error
	CancelSubscription(ctx context.Context, userID uuid.UUID) error
	GetSubscriptionHistory(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Subscription, error)
	GetActiveSubscriptionPlans(ctx context.Context) ([]models.SubscriptionPlan, error)
	GetSubscriptionPlanByID(ctx context.Context, planID uuid.UUID) (*models.SubscriptionPlan, error)
}

type paymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepository{db: db}
}

func (r *paymentRepository) GetWalletByUserID(ctx context.Context, userID uuid.UUID) (*models.Wallet, error) {
	var wallet models.Wallet
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&wallet).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &wallet, err
}

func (r *paymentRepository) CreditWallet(ctx context.Context, userID uuid.UUID, amountPaisa int64, source, refID, desc string) (*models.Wallet, error) {
	if amountPaisa <= 0 {
		return nil, fmt.Errorf("credit amount must be positive")
	}

	var updated models.Wallet
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var w models.Wallet
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ?", userID).First(&w).Error; err != nil {
			return err
		}

		balanceBefore := w.Balance
		balanceAfter := balanceBefore + amountPaisa

		if err := tx.Model(&w).Update("balance", balanceAfter).Error; err != nil {
			return err
		}

		refUUID, _ := uuid.Parse(refID)
		var refUUIDPtr *uuid.UUID
		if refUUID != uuid.Nil {
			refUUIDPtr = &refUUID
		}

		txType := models.WalletTxCredit
		if source == SourceWalletTopup {
			txType = models.WalletTxTopup
		} else if source == SourceRefund {
			txType = models.WalletTxRefund
		}
		txLog := models.WalletTransaction{
			ID:            uuid.New(),
			WalletID:      w.ID,
			Type:          txType,
			Amount:        amountPaisa,
			BalanceAfter:  balanceAfter,
			ReferenceType: strPtr(source),
			ReferenceID:   refUUIDPtr,
			Description:   strPtr(desc),
			CreatedAt:     time.Now().UTC(),
		}
		if err := tx.Create(&txLog).Error; err != nil {
			return err
		}

		w.Balance = balanceAfter
		updated = w
		return nil
	})

	if err != nil {
		return nil, err
	}
	return &updated, nil
}

func (r *paymentRepository) DebitWallet(ctx context.Context, userID uuid.UUID, amountPaisa int64, source, refID, desc string) (*models.Wallet, error) {
	if amountPaisa <= 0 {
		return nil, fmt.Errorf("debit amount must be positive")
	}

	var updated models.Wallet
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var w models.Wallet
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ?", userID).First(&w).Error; err != nil {
			return err
		}

		if w.Balance < amountPaisa {
			return ErrInsufficientBalance
		}

		balanceAfter := w.Balance - amountPaisa

		if err := tx.Model(&w).Update("balance", balanceAfter).Error; err != nil {
			return err
		}

		refUUID, _ := uuid.Parse(refID)
		var refUUIDPtr *uuid.UUID
		if refUUID != uuid.Nil {
			refUUIDPtr = &refUUID
		}

		txLog := models.WalletTransaction{
			ID:            uuid.New(),
			WalletID:      w.ID,
			Type:          models.WalletTxDebit,
			Amount:        amountPaisa,
			BalanceAfter:  balanceAfter,
			ReferenceType: strPtr(source),
			ReferenceID:   refUUIDPtr,
			Description:   strPtr(desc),
			CreatedAt:     time.Now().UTC(),
		}
		if err := tx.Create(&txLog).Error; err != nil {
			return err
		}

		w.Balance = balanceAfter
		updated = w
		return nil
	})

	if err != nil {
		return nil, err
	}
	return &updated, nil
}

func (r *paymentRepository) GetTransactionsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.WalletTransaction, error) {
	if limit <= 0 {
		limit = 20
	}
	var wallet models.Wallet
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&wallet).Error; err != nil {
		return nil, err
	}
	var list []models.WalletTransaction
	err := r.db.WithContext(ctx).Where("wallet_id = ?", wallet.ID).
		Order("created_at DESC").Limit(limit).Offset(offset).Find(&list).Error
	return list, err
}

func (r *paymentRepository) GetRiderCashLimit(ctx context.Context, riderID uuid.UUID) (*RiderCashLimit, error) {
	var limit RiderCashLimit
	err := r.db.WithContext(ctx).Where("rider_id = ?", riderID).First(&limit).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &limit, err
}

func (r *paymentRepository) AddRiderCashCollection(ctx context.Context, riderID uuid.UUID, amountPaisa int64) error {
	if amountPaisa <= 0 {
		return errors.New("cash collection amount must be positive")
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var limit RiderCashLimit
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("rider_id = ?", riderID).First(&limit).Error; err != nil {
			return err
		}

		newTotal := limit.CollectedCash + amountPaisa
		isBlocked := newTotal >= limit.MaxCashLimit

		return tx.Model(&limit).Updates(map[string]interface{}{
			"collected_cash": newTotal,
			"is_blocked":     isBlocked,
			"updated_at":     time.Now().UTC(),
		}).Error
	})
}

func (r *paymentRepository) RecordRiderDeposit(ctx context.Context, riderID uuid.UUID, amountPaisa int64) error {
	if amountPaisa <= 0 {
		return errors.New("deposit amount must be positive")
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var limit RiderCashLimit
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("rider_id = ?", riderID).First(&limit).Error; err != nil {
			return err
		}

		newTotal := limit.CollectedCash - amountPaisa
		if newTotal < 0 {
			newTotal = 0
		}
		isBlocked := newTotal >= limit.MaxCashLimit
		now := time.Now().UTC()
		// Journal the cash the rider actually hands over (never more than they hold).
		deposited := limit.CollectedCash - newTotal
		if deposited > 0 {
			if _, err := finance.RecordRiderCashDeposit(ctx, tx, riderID, deposited, uuid.New().String()); err != nil {
				return err
			}
		}

		return tx.Model(&limit).Updates(map[string]interface{}{
			"collected_cash":  newTotal,
			"is_blocked":      isBlocked,
			"last_deposit_at": &now,
			"updated_at":      now,
		}).Error
	})
}

func (r *paymentRepository) CreatePaymentGatewayLog(ctx context.Context, log *PaymentGatewayLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *paymentRepository) UpdatePaymentGatewayLog(ctx context.Context, paymentID string, trxID string, status string) error {
	return r.db.WithContext(ctx).Model(&PaymentGatewayLog{}).
		Where("payment_id = ?", paymentID).
		Updates(map[string]interface{}{
			"trx_id": trxID,
			"status": status,
		}).Error
}

func (r *paymentRepository) CreateSettlement(ctx context.Context, settlement *models.MerchantSettlement) error {
	return r.db.WithContext(ctx).Create(settlement).Error
}

func (r *paymentRepository) GetPendingSettlements(ctx context.Context) ([]models.MerchantSettlement, error) {
	var list []models.MerchantSettlement
	err := r.db.WithContext(ctx).Where("status = ?", SettlementPending).Order("period_end ASC").Find(&list).Error
	return list, err
}

func (r *paymentRepository) GetActiveSubscription(ctx context.Context, userID uuid.UUID) (*models.Subscription, error) {
	var sub models.Subscription
	err := r.db.WithContext(ctx).Preload("Plan").
		Where("user_id = ? AND status = ? AND current_period_end > ?", userID, SubStatusActive, time.Now().UTC()).
		First(&sub).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &sub, err
}

func (r *paymentRepository) CreateSubscription(ctx context.Context, sub *models.Subscription) error {
	return r.db.WithContext(ctx).Create(sub).Error
}

func (r *paymentRepository) CancelSubscription(ctx context.Context, userID uuid.UUID) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&models.Subscription{}).
		Where("user_id = ? AND status = ?", userID, SubStatusActive).
		Updates(map[string]interface{}{
			"status":       SubStatusCancelled,
			"cancelled_at": &now,
			"updated_at":   now,
		}).Error
}

func (r *paymentRepository) GetSubscriptionHistory(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Subscription, error) {
	if limit <= 0 {
		limit = 20
	}
	var list []models.Subscription
	err := r.db.WithContext(ctx).Preload("Plan").Where("user_id = ?", userID).
		Order("created_at DESC").Limit(limit).Offset(offset).Find(&list).Error
	return list, err
}

func (r *paymentRepository) GetActiveSubscriptionPlans(ctx context.Context) ([]models.SubscriptionPlan, error) {
	var plans []models.SubscriptionPlan
	err := r.db.WithContext(ctx).Where("is_active = ?", true).Order("price_monthly ASC").Find(&plans).Error
	return plans, err
}

func (r *paymentRepository) GetSubscriptionPlanByID(ctx context.Context, planID uuid.UUID) (*models.SubscriptionPlan, error) {
	var plan models.SubscriptionPlan
	err := r.db.WithContext(ctx).First(&plan, "id = ?", planID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &plan, err
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
