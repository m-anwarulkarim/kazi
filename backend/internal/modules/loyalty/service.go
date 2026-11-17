package loyalty

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type LoyaltyService interface {
	GetAccount(ctx context.Context, userID uuid.UUID) (*models.LoyaltyAccount, error)
	EarnPoints(ctx context.Context, userID uuid.UUID, points int, reason string, refID *uuid.UUID) error
	RedeemPoints(ctx context.Context, userID uuid.UUID, points int) error
	GetTransactions(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.LoyaltyTransaction, int64, error)
	GetTiers(ctx context.Context) ([]models.LoyaltyTier, error)
	GetChallenges(ctx context.Context, userID uuid.UUID) ([]ChallengeResponse, error)
}

type loyaltyService struct {
	repo LoyaltyRepository
	db   *gorm.DB
}

func NewLoyaltyService(repo LoyaltyRepository, db *gorm.DB) LoyaltyService {
	return &loyaltyService{repo: repo, db: db}
}

func (s *loyaltyService) getOrCreateAccount(ctx context.Context, userID uuid.UUID) (*models.LoyaltyAccount, error) {
	account, err := s.repo.GetAccountByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if account == nil {
		account = &models.LoyaltyAccount{
			ID:        uuid.New(),
			UserID:    userID,
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
		}
		if err := s.repo.CreateAccount(ctx, account); err != nil {
			return nil, err
		}
	}
	return account, nil
}

func (s *loyaltyService) GetAccount(ctx context.Context, userID uuid.UUID) (*models.LoyaltyAccount, error) {
	return s.getOrCreateAccount(ctx, userID)
}

func (s *loyaltyService) EarnPoints(ctx context.Context, userID uuid.UUID, points int, reason string, refID *uuid.UUID) error {
	account, err := s.getOrCreateAccount(ctx, userID)
	if err != nil {
		return err
	}

	account.TotalPoints += points
	account.AvailablePoints += points
	account.LifetimePoints += points

	if err := s.repo.UpdateAccount(ctx, account); err != nil {
		return err
	}

	txType := "earn"
	return s.repo.CreateTransaction(ctx, &models.LoyaltyTransaction{
		AccountID:    account.ID,
		Type:         &txType,
		Points:       points,
		BalanceAfter: account.AvailablePoints,
		ReferenceID:  refID,
		Description:  &reason,
	})
}

func (s *loyaltyService) RedeemPoints(ctx context.Context, userID uuid.UUID, points int) error {
	account, err := s.getOrCreateAccount(ctx, userID)
	if err != nil {
		return err
	}

	if account.AvailablePoints < points {
		return errors.New("insufficient points")
	}

	account.AvailablePoints -= points
	if err := s.repo.UpdateAccount(ctx, account); err != nil {
		return err
	}

	txType := "redeem"
	desc := "Points redeemed"
	return s.repo.CreateTransaction(ctx, &models.LoyaltyTransaction{
		AccountID:    account.ID,
		Type:         &txType,
		Points:       -points,
		BalanceAfter: account.AvailablePoints,
		Description:  &desc,
	})
}

func (s *loyaltyService) GetTransactions(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.LoyaltyTransaction, int64, error) {
	account, err := s.getOrCreateAccount(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	return s.repo.GetTransactions(ctx, account.ID, limit, offset)
}

func (s *loyaltyService) GetTiers(ctx context.Context) ([]models.LoyaltyTier, error) {
	return s.repo.GetTiers(ctx)
}

func (s *loyaltyService) GetChallenges(ctx context.Context, userID uuid.UUID) ([]ChallengeResponse, error) {
	challenges, err := s.repo.GetActiveChallenges(ctx)
	if err != nil {
		return nil, err
	}

	progressList, _ := s.repo.GetUserProgress(ctx, userID)
	progressMap := make(map[uuid.UUID]models.UserChallengeProgress)
	for _, p := range progressList {
		progressMap[p.ChallengeID] = p
	}

	var result []ChallengeResponse
	for _, c := range challenges {
		cr := ChallengeResponse{ID: c.ID}
		if c.Title != nil {
			cr.Title = *c.Title
		}
		if c.TitleBn != nil {
			cr.TitleBn = *c.TitleBn
		}
		if c.Description != nil {
			cr.Description = *c.Description
		}
		if c.TargetValue != nil {
			cr.TargetValue = *c.TargetValue
		}
		if c.RewardPoints != nil {
			cr.RewardPoints = *c.RewardPoints
		}
		if c.EndsAt != nil {
			cr.EndsAt = c.EndsAt.Format(time.RFC3339)
		}
		if p, ok := progressMap[c.ID]; ok {
			cr.CurrentValue = p.CurrentValue
			cr.IsCompleted = p.IsCompleted
		}
		result = append(result, cr)
	}
	return result, nil
}
