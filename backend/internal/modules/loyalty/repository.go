package loyalty

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type LoyaltyRepository interface {
	GetAccountByUserID(ctx context.Context, userID uuid.UUID) (*models.LoyaltyAccount, error)
	CreateAccount(ctx context.Context, account *models.LoyaltyAccount) error
	UpdateAccount(ctx context.Context, account *models.LoyaltyAccount) error
	CreateTransaction(ctx context.Context, tx *models.LoyaltyTransaction) error
	GetTransactions(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]models.LoyaltyTransaction, int64, error)
	GetTiers(ctx context.Context) ([]models.LoyaltyTier, error)
	GetActiveChallenges(ctx context.Context) ([]models.GamificationChallenge, error)
	GetUserProgress(ctx context.Context, userID uuid.UUID) ([]models.UserChallengeProgress, error)
}

type loyaltyRepository struct {
	db *gorm.DB
}

func NewLoyaltyRepository(db *gorm.DB) LoyaltyRepository {
	return &loyaltyRepository{db: db}
}

func (r *loyaltyRepository) GetAccountByUserID(ctx context.Context, userID uuid.UUID) (*models.LoyaltyAccount, error) {
	var account models.LoyaltyAccount
	err := r.db.WithContext(ctx).Preload("Tier").Where("user_id = ?", userID).First(&account).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &account, err
}

func (r *loyaltyRepository) CreateAccount(ctx context.Context, account *models.LoyaltyAccount) error {
	return r.db.WithContext(ctx).Create(account).Error
}

func (r *loyaltyRepository) UpdateAccount(ctx context.Context, account *models.LoyaltyAccount) error {
	account.UpdatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Save(account).Error
}

func (r *loyaltyRepository) CreateTransaction(ctx context.Context, tx *models.LoyaltyTransaction) error {
	if tx.ID == uuid.Nil {
		tx.ID = uuid.New()
	}
	if tx.CreatedAt.IsZero() {
		tx.CreatedAt = time.Now().UTC()
	}
	return r.db.WithContext(ctx).Create(tx).Error
}

func (r *loyaltyRepository) GetTransactions(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]models.LoyaltyTransaction, int64, error) {
	var txs []models.LoyaltyTransaction
	var total int64

	q := r.db.WithContext(ctx).Model(&models.LoyaltyTransaction{}).Where("account_id = ?", accountID)
	q.Count(&total)

	if limit <= 0 {
		limit = 20
	}
	err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&txs).Error
	return txs, total, err
}

func (r *loyaltyRepository) GetTiers(ctx context.Context) ([]models.LoyaltyTier, error) {
	var tiers []models.LoyaltyTier
	err := r.db.WithContext(ctx).Order("min_points ASC").Find(&tiers).Error
	return tiers, err
}

func (r *loyaltyRepository) GetActiveChallenges(ctx context.Context) ([]models.GamificationChallenge, error) {
	var challenges []models.GamificationChallenge
	err := r.db.WithContext(ctx).Where("is_active = true AND (ends_at IS NULL OR ends_at > now())").Find(&challenges).Error
	return challenges, err
}

func (r *loyaltyRepository) GetUserProgress(ctx context.Context, userID uuid.UUID) ([]models.UserChallengeProgress, error) {
	var progress []models.UserChallengeProgress
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&progress).Error
	return progress, err
}
