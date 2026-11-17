package review

import (
	"context"
	"math"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type ReviewRepository interface {
	Create(ctx context.Context, review *models.Review) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Review, error)
	GetByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Review, int64, error)
	GetByTargetID(ctx context.Context, targetID uuid.UUID, targetType string, limit, offset int) ([]models.Review, int64, error)
	Update(ctx context.Context, review *models.Review) error
	Delete(ctx context.Context, id, userID uuid.UUID) error
	GetAverageRating(ctx context.Context, targetID uuid.UUID, targetType string) (float64, int64, error)
	GetRatingDistribution(ctx context.Context, targetID uuid.UUID, targetType string) (map[int]int64, error)
	ExistsByOrderAndUser(ctx context.Context, orderID, userID uuid.UUID, targetType string) (bool, error)
}

type reviewRepository struct {
	db *gorm.DB
}

func NewReviewRepository(db *gorm.DB) ReviewRepository {
	return &reviewRepository{db: db}
}

func (r *reviewRepository) Create(ctx context.Context, review *models.Review) error {
	return r.db.WithContext(ctx).Create(review).Error
}

func (r *reviewRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Review, error) {
	var review models.Review
	err := r.db.WithContext(ctx).Preload("User").Where("id = ? AND deleted_at IS NULL", id).First(&review).Error
	if err != nil {
		return nil, err
	}
	return &review, nil
}

func (r *reviewRepository) GetByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Review, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	var reviews []models.Review
	var total int64

	base := r.db.WithContext(ctx).Model(&models.Review{}).Where("user_id = ? AND deleted_at IS NULL", userID)
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := base.Preload("User").Order("created_at DESC").Limit(limit).Offset(offset).Find(&reviews).Error
	return reviews, total, err
}

func (r *reviewRepository) GetByTargetID(ctx context.Context, targetID uuid.UUID, targetType string, limit, offset int) ([]models.Review, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	var reviews []models.Review
	var total int64

	base := r.db.WithContext(ctx).Model(&models.Review{}).Where("target_id = ? AND target_type = ? AND deleted_at IS NULL", targetID, targetType)
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := base.Preload("User").Order("created_at DESC").Limit(limit).Offset(offset).Find(&reviews).Error
	return reviews, total, err
}

func (r *reviewRepository) Update(ctx context.Context, review *models.Review) error {
	return r.db.WithContext(ctx).Save(review).Error
}

func (r *reviewRepository) Delete(ctx context.Context, id, userID uuid.UUID) error {
	result := r.db.WithContext(ctx).Where("id = ? AND user_id = ? AND deleted_at IS NULL", id, userID).Delete(&models.Review{})
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}

func (r *reviewRepository) GetAverageRating(ctx context.Context, targetID uuid.UUID, targetType string) (float64, int64, error) {
	var result struct {
		Avg   float64
		Count int64
	}
	err := r.db.WithContext(ctx).Model(&models.Review{}).
		Where("target_id = ? AND target_type = ? AND deleted_at IS NULL", targetID, targetType).
		Select("COALESCE(AVG(rating), 0) as avg, COUNT(*) as count").
		Scan(&result).Error
	return math.Round(result.Avg*10) / 10, result.Count, err
}

func (r *reviewRepository) GetRatingDistribution(ctx context.Context, targetID uuid.UUID, targetType string) (map[int]int64, error) {
	type row struct {
		Star  int   `gorm:"column:star"`
		Count int64 `gorm:"column:count"`
	}
	var rows []row
	err := r.db.WithContext(ctx).Model(&models.Review{}).
		Where("target_id = ? AND target_type = ? AND deleted_at IS NULL", targetID, targetType).
		Select("FLOOR(rating)::int as star, COUNT(*) as count").
		Group("star").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	dist := map[int]int64{1: 0, 2: 0, 3: 0, 4: 0, 5: 0}
	for _, r := range rows {
		if r.Star >= 1 && r.Star <= 5 {
			dist[r.Star] = r.Count
		}
	}
	return dist, nil
}

func (r *reviewRepository) ExistsByOrderAndUser(ctx context.Context, orderID, userID uuid.UUID, targetType string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Review{}).
		Where("order_id = ? AND user_id = ? AND target_type = ? AND deleted_at IS NULL", orderID, userID, targetType).
		Count(&count).Error
	return count > 0, err
}
