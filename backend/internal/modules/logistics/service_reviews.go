package logistics

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

// DriverReviewItem is one customer review a rider received, surfaced on the
// rider's own "My Reviews" page (reviews.driver_id = this rider).
type DriverReviewItem struct {
	ID           uuid.UUID `json:"id"`
	CustomerName string    `json:"customer_name"`
	Rating       float64   `json:"rating"`
	Comment      string    `json:"comment,omitempty"`
	TargetType   string    `json:"target_type"`
	CreatedAt    time.Time `json:"created_at"`
}

func (s *logisticsService) GetDriverReviews(ctx context.Context, driverID uuid.UUID, limit, offset int) ([]DriverReviewItem, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	var total int64
	if err := s.db.WithContext(ctx).Model(&models.Review{}).
		Where("driver_id = ? AND deleted_at IS NULL", driverID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	type rawRow struct {
		ID           uuid.UUID `gorm:"column:id"`
		CustomerName string    `gorm:"column:customer_name"`
		Rating       float64   `gorm:"column:rating"`
		Comment      *string   `gorm:"column:comment"`
		TargetType   *string   `gorm:"column:target_type"`
		CreatedAt    time.Time `gorm:"column:created_at"`
	}
	var rows []rawRow
	err := s.db.WithContext(ctx).Table("reviews rv").
		Select(`rv.id, COALESCE(u.full_name, 'Customer') AS customer_name, rv.rating, rv.comment, rv.target_type, rv.created_at`).
		Joins("LEFT JOIN users u ON u.id = rv.user_id").
		Where("rv.driver_id = ? AND rv.deleted_at IS NULL AND rv.is_flagged = false", driverID).
		Order("rv.created_at DESC").
		Limit(limit).Offset(offset).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	items := make([]DriverReviewItem, len(rows))
	for i, row := range rows {
		item := DriverReviewItem{ID: row.ID, CustomerName: row.CustomerName, Rating: row.Rating, CreatedAt: row.CreatedAt}
		if row.Comment != nil {
			item.Comment = *row.Comment
		}
		if row.TargetType != nil {
			item.TargetType = *row.TargetType
		}
		items[i] = item
	}
	return items, total, nil
}
