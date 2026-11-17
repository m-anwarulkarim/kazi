package wallet

import (
	"context"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type WalletRepository interface {
	GetByUserID(ctx context.Context, userID uuid.UUID) (*models.Wallet, error)
	Create(ctx context.Context, wallet *models.Wallet) error
	UpdateBalance(ctx context.Context, walletID uuid.UUID, newBalance int64) error
	CreateTransaction(ctx context.Context, tx *models.WalletTransaction) error
	GetTransactions(ctx context.Context, walletID uuid.UUID, limit, offset int) ([]models.WalletTransaction, int64, error)
	SetPINHash(ctx context.Context, walletID uuid.UUID, pinHash string) error
}

type walletRepository struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) WalletRepository {
	return &walletRepository{db: db}
}

func (r *walletRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*models.Wallet, error) {
	var w models.Wallet
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&w).Error
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func (r *walletRepository) Create(ctx context.Context, wallet *models.Wallet) error {
	return r.db.WithContext(ctx).Create(wallet).Error
}

func (r *walletRepository) UpdateBalance(ctx context.Context, walletID uuid.UUID, newBalance int64) error {
	return r.db.WithContext(ctx).Model(&models.Wallet{}).Where("id = ?", walletID).Update("balance", newBalance).Error
}

func (r *walletRepository) CreateTransaction(ctx context.Context, tx *models.WalletTransaction) error {
	return r.db.WithContext(ctx).Create(tx).Error
}

func (r *walletRepository) GetTransactions(ctx context.Context, walletID uuid.UUID, limit, offset int) ([]models.WalletTransaction, int64, error) {
	if limit <= 0 {
		limit = 20
	}

	var total int64
	r.db.WithContext(ctx).Model(&models.WalletTransaction{}).Where("wallet_id = ?", walletID).Count(&total)

	var txs []models.WalletTransaction
	err := r.db.WithContext(ctx).
		Where("wallet_id = ?", walletID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&txs).Error

	return txs, total, err
}

func (r *walletRepository) SetPINHash(ctx context.Context, walletID uuid.UUID, pinHash string) error {
	return r.db.WithContext(ctx).Model(&models.Wallet{}).Where("id = ?", walletID).Update("pin_hash", pinHash).Error
}
