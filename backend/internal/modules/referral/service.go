package referral

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ReferralService interface {
	GenerateCode(ctx context.Context, userID uuid.UUID) (*Referral, error)
	ApplyCode(ctx context.Context, newUserID uuid.UUID, code string) error
	GetMyReferrals(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Referral, int64, error)
	GetStats(ctx context.Context, userID uuid.UUID) (*ReferralStats, error)
}

type referralService struct {
	repo         ReferralRepository
	db           *gorm.DB
	rewardPoints int
}

func NewReferralService(repo ReferralRepository, db *gorm.DB) ReferralService {
	return &referralService{repo: repo, db: db, rewardPoints: 100}
}

func (s *referralService) GenerateCode(ctx context.Context, userID uuid.UUID) (*Referral, error) {
	code := generateCode()
	ref := &Referral{
		ReferrerID: userID,
		Code:       code,
		Status:     "pending",
		CreatedAt:  time.Now().UTC(),
	}
	if err := s.repo.Create(ctx, ref); err != nil {
		return nil, fmt.Errorf("failed to create referral: %w", err)
	}
	return ref, nil
}

func (s *referralService) ApplyCode(ctx context.Context, newUserID uuid.UUID, code string) error {
	existing, err := s.repo.GetByRefereeID(ctx, newUserID)
	if err != nil {
		return err
	}
	if existing != nil {
		return errors.New("you have already used a referral code")
	}

	ref, err := s.repo.GetByCode(ctx, strings.ToUpper(code))
	if err != nil {
		return err
	}
	if ref == nil {
		return errors.New("invalid referral code")
	}
	if ref.ReferrerID == newUserID {
		return errors.New("cannot use your own referral code")
	}

	return s.repo.MarkCompleted(ctx, ref.ID, newUserID, s.rewardPoints)
}

func (s *referralService) GetMyReferrals(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Referral, int64, error) {
	return s.repo.GetByReferrerID(ctx, userID, limit, offset)
}

func (s *referralService) GetStats(ctx context.Context, userID uuid.UUID) (*ReferralStats, error) {
	return s.repo.GetStats(ctx, userID)
}

func generateCode() string {
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 8)
	for i := range b {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		b[i] = charset[n.Int64()]
	}
	return "KAZI" + string(b)
}
