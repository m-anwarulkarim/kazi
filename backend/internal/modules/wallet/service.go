package wallet

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/payment/bkash"
	"github.com/kazi/delivery-platform/internal/payment/sslcommerz"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type WalletService interface {
	GetOrCreateWallet(ctx context.Context, userID uuid.UUID) (*models.Wallet, error)
	GetBalance(ctx context.Context, userID uuid.UUID) (*WalletResponse, error)
	GetTransactions(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.WalletTransaction, int64, error)
	Topup(ctx context.Context, userID uuid.UUID, req *TopupRequest) (*models.WalletTopupIntent, error)
	ConfirmTopup(ctx context.Context, paymentRef string, paidAmount int64, gatewayTxnID, confirmedBy string) (*models.WalletTopupIntent, bool, error)
	ApproveTopup(ctx context.Context, intentID uuid.UUID, gatewayTxnID string, adminID uuid.UUID) (*models.WalletTopupIntent, bool, error)
	RejectTopup(ctx context.Context, intentID uuid.UUID, reason string) error
	ListTopups(ctx context.Context, status string, limit int) ([]models.WalletTopupIntent, error)
	SetPIN(ctx context.Context, userID uuid.UUID, req *SetPINRequest) error
	VerifyPIN(ctx context.Context, wallet *models.Wallet, pin string) error
	GetDB() *gorm.DB
}

type walletService struct {
	repo           WalletRepository
	db             *gorm.DB
	rdb            *redis.Client
	devAutoConfirm bool
	bkashClient    bkash.Client
	sslClient      sslcommerz.Client
}

func (s *walletService) GetDB() *gorm.DB { return s.db }

// Option configures optional wallet service behaviour.
type Option func(*walletService)

// WithDevAutoConfirm credits top-ups immediately. It exists for local development only;
// callers must pass false in production.
func WithDevAutoConfirm(enabled bool) Option {
	return func(s *walletService) { s.devAutoConfirm = enabled }
}

// WithBKashClient enables real bKash tokenized checkout for wallet top-ups.
func WithBKashClient(cli bkash.Client) Option {
	return func(s *walletService) { s.bkashClient = cli }
}

// WithSSLClient enables real SSLCommerz checkout for wallet top-ups (Cards, Nagad, etc.).
func WithSSLClient(cli sslcommerz.Client) Option {
	return func(s *walletService) { s.sslClient = cli }
}

func NewWalletService(repo WalletRepository, db *gorm.DB, rdb *redis.Client, opts ...Option) WalletService {
	s := &walletService{repo: repo, db: db, rdb: rdb}
	for _, o := range opts {
		o(s)
	}
	return s
}

func (s *walletService) GetOrCreateWallet(ctx context.Context, userID uuid.UUID) (*models.Wallet, error) {
	w, err := s.repo.GetByUserID(ctx, userID)
	if err == nil {
		return w, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	currency := walletCurrencyForUser(ctx, s.db, userID)
	w = &models.Wallet{
		ID:         uuid.New(),
		UserID:     userID,
		Balance:    0,
		Currency:   currency,
		IsActive:   true,
		DailyLimit: 50000000,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	if err := s.repo.Create(ctx, w); err != nil {
		if existing, getErr := s.repo.GetByUserID(ctx, userID); getErr == nil {
			return existing, nil
		}
		return nil, err
	}
	return w, nil
}

// walletCurrencyForUser resolves which currency a user's wallet should run
// in, from the countries table (via users.country_id, falling back to
// users.country_code) rather than a hardcoded country-code switch — so a
// newly added market gets the right wallet currency purely from its
// countries row, no Go change needed. "BDT" is used only as the very last
// resort when the DB can't be reached or the user has no country at all.
func walletCurrencyForUser(ctx context.Context, db *gorm.DB, userID uuid.UUID) string {
	const lastResort = "BDT"
	if db == nil {
		return lastResort
	}
	var row struct {
		CountryCurrencyCode string `gorm:"column:country_currency_code"`
		Currency            string `gorm:"column:currency"`
	}
	err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(c.currency_code, c.currency, '') AS country_currency_code,
		       COALESCE(u.currency, '') AS currency
		FROM users u
		LEFT JOIN countries c ON c.id = u.country_id OR c.code = u.country_code
		WHERE u.id = ? LIMIT 1`, userID).Scan(&row).Error
	if err != nil {
		return lastResort
	}
	if row.CountryCurrencyCode != "" {
		return row.CountryCurrencyCode
	}
	if row.Currency != "" {
		return row.Currency
	}
	return lastResort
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
