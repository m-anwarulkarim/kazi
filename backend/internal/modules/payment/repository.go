package payment

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

var (
	ErrInsufficientBalance = errors.New("insufficient wallet balance")
	ErrOptimisticLockFail  = errors.New("wallet concurrently modified, retry required")
	ErrCashLimitExceeded   = errors.New("rider cash collection limit exceeded")
)

type PaymentRepository interface {
	GetWalletByUserID(ctx context.Context, userID uint) (*Wallet, error)
	CreditWallet(ctx context.Context, userID uint, amount float64, source TransactionSource, refID string, desc string) (*Wallet, error)
	DebitWallet(ctx context.Context, userID uint, amount float64, source TransactionSource, refID string, desc string) (*Wallet, error)
	GetTransactionsByUserID(ctx context.Context, userID uint, limit, offset int) ([]WalletTransaction, error)
	GetRiderCashLimit(ctx context.Context, riderID uint) (*RiderCashLimit, error)
	AddRiderCashCollection(ctx context.Context, riderID uint, amount float64) error
	RecordRiderDeposit(ctx context.Context, riderID uint, amount float64) error
	CreatePaymentGatewayLog(ctx context.Context, log *PaymentGatewayLog) error
	UpdatePaymentGatewayLog(ctx context.Context, paymentID string, trxID string, status string) error
	CreateSettlement(ctx context.Context, settlement *MerchantSettlement) error
	GetPendingSettlements(ctx context.Context) ([]MerchantSettlement, error)
	GetActiveVIPSubscription(ctx context.Context, customerID uint) (*VIPSubscription, error)
	CreateVIPSubscription(ctx context.Context, sub *VIPSubscription) error
	CancelVIPSubscription(ctx context.Context, customerID uint) error
	GetVIPSubscriptionHistory(ctx context.Context, customerID uint, limit, offset int) ([]VIPSubscription, error)
}

type paymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepository{db: db}
}

func (r *paymentRepository) GetWalletByUserID(ctx context.Context, userID uint) (*Wallet, error) {
	var wallet Wallet
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&wallet).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &wallet, err
}

// CreditWallet safely adds funds to a user's wallet with optimistic locking and ledger entry
func (r *paymentRepository) CreditWallet(ctx context.Context, userID uint, amount float64, source TransactionSource, refID string, desc string) (*Wallet, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("credit amount must be positive, got %.2f", amount)
	}

	var updatedWallet Wallet
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var w Wallet
		if err := tx.Where("user_id = ?", userID).First(&w).Error; err != nil {
			return err
		}

		balanceBefore := w.Balance
		balanceAfter := balanceBefore + amount
		currentVersion := w.Version

		// Optimistic concurrency update
		res := tx.Model(&Wallet{}).
			Where("id = ? AND version = ?", w.ID, currentVersion).
			Updates(map[string]interface{}{
				"balance":    balanceAfter,
				"version":    currentVersion + 1,
				"updated_at": time.Now().UTC(),
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrOptimisticLockFail
		}

		// Double-entry ledger audit
		txLog := WalletTransaction{
			WalletID:      w.ID,
			UserID:        userID,
			Amount:        amount,
			Type:          TxTypeCredit,
			Source:        source,
			ReferenceID:   refID,
			BalanceBefore: balanceBefore,
			BalanceAfter:  balanceAfter,
			Description:   desc,
			CreatedAt:     time.Now().UTC(),
		}
		if err := tx.Create(&txLog).Error; err != nil {
			return err
		}

		w.Balance = balanceAfter
		w.Version = currentVersion + 1
		updatedWallet = w
		return nil
	})

	if err != nil {
		return nil, err
	}
	return &updatedWallet, nil
}

// DebitWallet safely deducts funds from a user's wallet with balance validation and optimistic locking
func (r *paymentRepository) DebitWallet(ctx context.Context, userID uint, amount float64, source TransactionSource, refID string, desc string) (*Wallet, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("debit amount must be positive, got %.2f", amount)
	}

	var updatedWallet Wallet
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var w Wallet
		if err := tx.Where("user_id = ?", userID).First(&w).Error; err != nil {
			return err
		}

		balanceBefore := w.Balance
		if balanceBefore < amount {
			return ErrInsufficientBalance
		}

		balanceAfter := balanceBefore - amount
		currentVersion := w.Version

		// Optimistic concurrency update
		res := tx.Model(&Wallet{}).
			Where("id = ? AND version = ?", w.ID, currentVersion).
			Updates(map[string]interface{}{
				"balance":    balanceAfter,
				"version":    currentVersion + 1,
				"updated_at": time.Now().UTC(),
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrOptimisticLockFail
		}

		// Double-entry ledger audit
		txLog := WalletTransaction{
			WalletID:      w.ID,
			UserID:        userID,
			Amount:        amount,
			Type:          TxTypeDebit,
			Source:        source,
			ReferenceID:   refID,
			BalanceBefore: balanceBefore,
			BalanceAfter:  balanceAfter,
			Description:   desc,
			CreatedAt:     time.Now().UTC(),
		}
		if err := tx.Create(&txLog).Error; err != nil {
			return err
		}

		w.Balance = balanceAfter
		w.Version = currentVersion + 1
		updatedWallet = w
		return nil
	})

	if err != nil {
		return nil, err
	}
	return &updatedWallet, nil
}

func (r *paymentRepository) GetTransactionsByUserID(ctx context.Context, userID uint, limit, offset int) ([]WalletTransaction, error) {
	if limit <= 0 {
		limit = 20
	}
	var list []WalletTransaction
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error
	return list, err
}

func (r *paymentRepository) GetRiderCashLimit(ctx context.Context, riderID uint) (*RiderCashLimit, error) {
	var limit RiderCashLimit
	err := r.db.WithContext(ctx).Where("rider_id = ?", riderID).First(&limit).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &limit, err
}

// AddRiderCashCollection accumulates collected Cash on Delivery and blocks rider if limit breached
func (r *paymentRepository) AddRiderCashCollection(ctx context.Context, riderID uint, amount float64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var limit RiderCashLimit
		if err := tx.Where("rider_id = ?", riderID).First(&limit).Error; err != nil {
			return err
		}

		newTotal := limit.CollectedCash + amount
		isBlocked := newTotal >= limit.MaxCashLimit

		return tx.Model(&limit).Updates(map[string]interface{}{
			"collected_cash": newTotal,
			"is_blocked":     isBlocked,
			"updated_at":     time.Now().UTC(),
		}).Error
	})
}

// RecordRiderDeposit records when rider deposits cash at hub/bKash and unblocks rider
func (r *paymentRepository) RecordRiderDeposit(ctx context.Context, riderID uint, amount float64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var limit RiderCashLimit
		if err := tx.Where("rider_id = ?", riderID).First(&limit).Error; err != nil {
			return err
		}

		newTotal := limit.CollectedCash - amount
		if newTotal < 0 {
			newTotal = 0
		}
		isBlocked := newTotal >= limit.MaxCashLimit
		now := time.Now().UTC()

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

func (r *paymentRepository) CreateSettlement(ctx context.Context, settlement *MerchantSettlement) error {
	return r.db.WithContext(ctx).Create(settlement).Error
}

func (r *paymentRepository) GetPendingSettlements(ctx context.Context) ([]MerchantSettlement, error) {
	var list []MerchantSettlement
	err := r.db.WithContext(ctx).Where("status = ?", SettlementPending).Order("period_end ASC").Find(&list).Error
	return list, err
}

func (r *paymentRepository) GetActiveVIPSubscription(ctx context.Context, customerID uint) (*VIPSubscription, error) {
	var sub VIPSubscription
	err := r.db.WithContext(ctx).
		Where("customer_id = ? AND status = ? AND expires_at > ?", customerID, SubStatusActive, time.Now().UTC()).
		First(&sub).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &sub, err
}

func (r *paymentRepository) CreateVIPSubscription(ctx context.Context, sub *VIPSubscription) error {
	return r.db.WithContext(ctx).Create(sub).Error
}

func (r *paymentRepository) CancelVIPSubscription(ctx context.Context, customerID uint) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&VIPSubscription{}).
		Where("customer_id = ? AND status = ?", customerID, SubStatusActive).
		Updates(map[string]interface{}{
			"status":       SubStatusCancelled,
			"cancelled_at": &now,
			"updated_at":   now,
		}).Error
}

func (r *paymentRepository) GetVIPSubscriptionHistory(ctx context.Context, customerID uint, limit, offset int) ([]VIPSubscription, error) {
	if limit <= 0 {
		limit = 20
	}
	var list []VIPSubscription
	err := r.db.WithContext(ctx).Where("customer_id = ?", customerID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error
	return list, err
}
