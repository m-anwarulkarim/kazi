package wallet

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type WalletService interface {
	GetOrCreateWallet(ctx context.Context, userID uuid.UUID) (*models.Wallet, error)
	GetBalance(ctx context.Context, userID uuid.UUID) (*WalletResponse, error)
	GetTransactions(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.WalletTransaction, int64, error)
	Topup(ctx context.Context, userID uuid.UUID, req *TopupRequest) (*models.WalletTransaction, error)
	SetPIN(ctx context.Context, userID uuid.UUID, req *SetPINRequest) error
	VerifyPIN(ctx context.Context, wallet *models.Wallet, pin string) error
}

type walletService struct {
	repo WalletRepository
	db   *gorm.DB
	rdb  *redis.Client
}

func NewWalletService(repo WalletRepository, db *gorm.DB, rdb *redis.Client) WalletService {
	return &walletService{repo: repo, db: db, rdb: rdb}
}

func (s *walletService) GetOrCreateWallet(ctx context.Context, userID uuid.UUID) (*models.Wallet, error) {
	w, err := s.repo.GetByUserID(ctx, userID)
	if err == nil {
		return w, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	w = &models.Wallet{
		ID:         uuid.New(),
		UserID:     userID,
		Balance:    0,
		Currency:   "BDT",
		IsActive:   true,
		DailyLimit: 50000000,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	if err := s.repo.Create(ctx, w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *walletService) GetBalance(ctx context.Context, userID uuid.UUID) (*WalletResponse, error) {
	w, err := s.GetOrCreateWallet(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &WalletResponse{
		ID:         w.ID,
		UserID:     w.UserID,
		Balance:    w.Balance,
		Currency:   w.Currency,
		IsActive:   w.IsActive,
		DailyLimit: w.DailyLimit,
		CreatedAt:  w.CreatedAt,
	}, nil
}

func (s *walletService) GetTransactions(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.WalletTransaction, int64, error) {
	w, err := s.GetOrCreateWallet(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	return s.repo.GetTransactions(ctx, w.ID, limit, offset)
}

func (s *walletService) Topup(ctx context.Context, userID uuid.UUID, req *TopupRequest) (*models.WalletTransaction, error) {
	var txn *models.WalletTransaction

	err := s.db.WithContext(ctx).Transaction(func(dbTx *gorm.DB) error {
		var w models.Wallet
		if err := dbTx.Where("user_id = ?", userID).First(&w).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("wallet not found — please create wallet first")
			}
			return err
		}

		newBalance := w.Balance + req.Amount
		if err := dbTx.Model(&models.Wallet{}).Where("id = ?", w.ID).Update("balance", newBalance).Error; err != nil {
			return err
		}

		txn = &models.WalletTransaction{
			ID:           uuid.New(),
			CreatedAt:    time.Now(),
			WalletID:     w.ID,
			Type:         models.WalletTxTopup,
			Amount:       req.Amount,
			BalanceAfter: newBalance,
		}
		desc := "Wallet topup via " + req.Method
		txn.Description = &desc

		return dbTx.Create(txn).Error
	})

	if err != nil {
		return nil, err
	}
	return txn, nil
}

func (s *walletService) SetPIN(ctx context.Context, userID uuid.UUID, req *SetPINRequest) error {
	w, err := s.GetOrCreateWallet(ctx, userID)
	if err != nil {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.PIN), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash PIN")
	}

	return s.repo.SetPINHash(ctx, w.ID, string(hash))
}

func (s *walletService) VerifyPIN(ctx context.Context, wallet *models.Wallet, pin string) error {
	if wallet.PINHash == nil {
		return errors.New("PIN not set")
	}
	return bcrypt.CompareHashAndPassword([]byte(*wallet.PINHash), []byte(pin))
}
