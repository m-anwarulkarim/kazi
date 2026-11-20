package review

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type ReviewService interface {
	CreateReview(ctx context.Context, userID uuid.UUID, req *CreateReviewRequest) (*models.Review, error)
	GetReview(ctx context.Context, id uuid.UUID) (*models.Review, error)
	GetUserReviews(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Review, int64, error)
	GetTargetReviews(ctx context.Context, targetID uuid.UUID, targetType string, limit, offset int) ([]models.Review, int64, error)
	GetReviewSummary(ctx context.Context, targetID uuid.UUID, targetType string) (*ReviewSummary, error)
	UpdateReview(ctx context.Context, id, userID uuid.UUID, req *UpdateReviewRequest) (*models.Review, error)
	DeleteReview(ctx context.Context, id, userID uuid.UUID) error
}

type reviewService struct {
	repo ReviewRepository
	db   *gorm.DB
}

func NewReviewService(repo ReviewRepository, db *gorm.DB) ReviewService {
	return &reviewService{repo: repo, db: db}
}

func (s *reviewService) CreateReview(ctx context.Context, userID uuid.UUID, req *CreateReviewRequest) (*models.Review, error) {
	orderID, err := uuid.Parse(req.OrderID)
	if err != nil {
		return nil, errors.New("invalid order ID")
	}

	exists, err := s.repo.ExistsByOrderAndUser(ctx, orderID, userID, req.TargetType)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("এই অর্ডারের জন্য আপনি আগেই রিভিউ দিয়েছেন | You have already reviewed this " + req.TargetType + " for this order")
	}

	var targetID uuid.UUID
	switch req.TargetType {
	case "merchant":
		if req.MerchantID == nil {
			return nil, errors.New("merchant_id is required for merchant review")
		}
		targetID, err = uuid.Parse(*req.MerchantID)
		if err != nil {
			return nil, errors.New("invalid merchant ID")
		}
	case "driver":
		if req.DriverID == nil {
			return nil, errors.New("driver_id is required for driver review")
		}
		targetID, err = uuid.Parse(*req.DriverID)
		if err != nil {
			return nil, errors.New("invalid driver ID")
		}
	default:
		return nil, errors.New("target_type must be 'merchant' or 'driver'")
	}

	review := &models.Review{
		ID:         uuid.New(),
		UserID:     userID,
		OrderID:    orderID,
		TargetType: &req.TargetType,
		TargetID:   targetID,
		Rating:     req.Rating,
		Comment:    req.Comment,
		ImageURLs:  req.ImageURLs,
		IsVerified: true,
	}

	if req.TargetType == "merchant" {
		review.MerchantID = &targetID
	} else {
		review.DriverID = &targetID
	}

	if err := s.repo.Create(ctx, review); err != nil {
		return nil, err
	}

	return s.repo.GetByID(ctx, review.ID)
}

func (s *reviewService) GetReview(ctx context.Context, id uuid.UUID) (*models.Review, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *reviewService) GetUserReviews(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Review, int64, error) {
	return s.repo.GetByUserID(ctx, userID, limit, offset)
}

func (s *reviewService) GetTargetReviews(ctx context.Context, targetID uuid.UUID, targetType string, limit, offset int) ([]models.Review, int64, error) {
	return s.repo.GetByTargetID(ctx, targetID, targetType, limit, offset)
}

func (s *reviewService) GetReviewSummary(ctx context.Context, targetID uuid.UUID, targetType string) (*ReviewSummary, error) {
	avg, total, err := s.repo.GetAverageRating(ctx, targetID, targetType)
	if err != nil {
		return nil, err
	}

	dist, err := s.repo.GetRatingDistribution(ctx, targetID, targetType)
	if err != nil {
		return nil, err
	}

	return &ReviewSummary{
		AverageRating: avg,
		TotalReviews:  total,
		Distribution:  dist,
	}, nil
}

func (s *reviewService) UpdateReview(ctx context.Context, id, userID uuid.UUID, req *UpdateReviewRequest) (*models.Review, error) {
	review, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if review.UserID != userID {
		return nil, errors.New("you can only edit your own reviews")
	}

	if req.Rating != nil {
		review.Rating = *req.Rating
	}
	if req.Comment != nil {
		review.Comment = req.Comment
	}

	if err := s.repo.Update(ctx, review); err != nil {
		return nil, err
	}

	return s.repo.GetByID(ctx, id)
}

func (s *reviewService) DeleteReview(ctx context.Context, id, userID uuid.UUID) error {
	return s.repo.Delete(ctx, id, userID)
}
