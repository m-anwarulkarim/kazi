package admin

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type ReviewListQuery struct {
	TargetType string // "" | "merchant" | "driver" | "product"
	Flagged    *bool
	Page       int
	Limit      int
}

type ReviewListItem struct {
	ID           uuid.UUID  `json:"id"`
	CustomerName string     `json:"customer_name"`
	OrderID      uuid.UUID  `json:"order_id"`
	OrderNumber  string     `json:"order_number,omitempty"`
	MerchantID   *uuid.UUID `json:"merchant_id,omitempty"`
	MerchantName string     `json:"merchant_name,omitempty"`
	DriverID     *uuid.UUID `json:"driver_id,omitempty"`
	DriverName   string     `json:"driver_name,omitempty"`
	TargetType   string     `json:"target_type"`
	Rating       float64    `json:"rating"`
	Comment      string     `json:"comment,omitempty"`
	ImageURLs    []string   `json:"image_urls,omitempty"`
	IsVerified   bool       `json:"is_verified"`
	IsFlagged    bool       `json:"is_flagged"`
	Reply        string     `json:"reply,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

type ReviewListResponse struct {
	Data       []ReviewListItem `json:"data"`
	Total      int64            `json:"total"`
	Page       int              `json:"page"`
	Limit      int              `json:"limit"`
	TotalPages int              `json:"total_pages"`
}

func (r *adminRepo) ListReviews(ctx context.Context, q ReviewListQuery) (*ReviewListResponse, error) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Limit <= 0 || q.Limit > 100 {
		q.Limit = 20
	}

	countQuery := r.db.WithContext(ctx).Model(&models.Review{})
	if q.TargetType != "" {
		countQuery = countQuery.Where("target_type = ?", q.TargetType)
	}
	if q.Flagged != nil {
		countQuery = countQuery.Where("is_flagged = ?", *q.Flagged)
	}
	var total int64
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	type rawRow struct {
		ID           uuid.UUID        `gorm:"column:id"`
		CustomerName string           `gorm:"column:customer_name"`
		OrderID      uuid.UUID        `gorm:"column:order_id"`
		OrderNumber  *string          `gorm:"column:order_number"`
		MerchantID   *uuid.UUID       `gorm:"column:merchant_id"`
		MerchantName *string          `gorm:"column:merchant_name"`
		DriverID     *uuid.UUID       `gorm:"column:driver_id"`
		DriverName   *string          `gorm:"column:driver_name"`
		TargetType   *string          `gorm:"column:target_type"`
		Rating       float64          `gorm:"column:rating"`
		Comment      *string          `gorm:"column:comment"`
		ImageURLs    models.StringArr `gorm:"column:image_urls;type:text[]"`
		IsVerified   bool             `gorm:"column:is_verified"`
		IsFlagged    bool             `gorm:"column:is_flagged"`
		Reply        *string          `gorm:"column:reply"`
		CreatedAt    time.Time        `gorm:"column:created_at"`
	}

	var rows []rawRow
	offset := (q.Page - 1) * q.Limit
	query := r.db.WithContext(ctx).Table("reviews rv").
		Select(`rv.id, COALESCE(u.full_name, 'Customer') AS customer_name, rv.order_id,
			o.order_number,
			rv.merchant_id, m.business_name AS merchant_name,
			rv.driver_id, du.full_name AS driver_name,
			rv.target_type, rv.rating, rv.comment, rv.image_urls,
			rv.is_verified, rv.is_flagged, rv.reply, rv.created_at`).
		Joins("LEFT JOIN users u ON u.id = rv.user_id").
		Joins("LEFT JOIN orders o ON o.id = rv.order_id").
		Joins("LEFT JOIN merchants m ON m.id = rv.merchant_id").
		Joins("LEFT JOIN drivers d ON d.id = rv.driver_id").
		Joins("LEFT JOIN users du ON du.id = d.user_id").
		Where("rv.deleted_at IS NULL")
	if q.TargetType != "" {
		query = query.Where("rv.target_type = ?", q.TargetType)
	}
	if q.Flagged != nil {
		query = query.Where("rv.is_flagged = ?", *q.Flagged)
	}
	if err := query.Order("rv.created_at DESC").Limit(q.Limit).Offset(offset).Scan(&rows).Error; err != nil {
		return nil, err
	}

	items := make([]ReviewListItem, len(rows))
	for i, row := range rows {
		item := ReviewListItem{
			ID:           row.ID,
			CustomerName: row.CustomerName,
			OrderID:      row.OrderID,
			MerchantID:   row.MerchantID,
			DriverID:     row.DriverID,
			Rating:       row.Rating,
			ImageURLs:    []string(row.ImageURLs),
			IsVerified:   row.IsVerified,
			IsFlagged:    row.IsFlagged,
			CreatedAt:    row.CreatedAt,
		}
		if row.OrderNumber != nil {
			item.OrderNumber = *row.OrderNumber
		}
		if row.MerchantName != nil {
			item.MerchantName = *row.MerchantName
		}
		if row.DriverName != nil {
			item.DriverName = *row.DriverName
		}
		if row.TargetType != nil {
			item.TargetType = *row.TargetType
		}
		if row.Comment != nil {
			item.Comment = *row.Comment
		}
		if row.Reply != nil {
			item.Reply = *row.Reply
		}
		items[i] = item
	}

	totalPages := int((total + int64(q.Limit) - 1) / int64(q.Limit))
	return &ReviewListResponse{Data: items, Total: total, Page: q.Page, Limit: q.Limit, TotalPages: totalPages}, nil
}

func (r *adminRepo) SetReviewFlag(ctx context.Context, id uuid.UUID, flagged bool) error {
	var rv models.Review
	if err := r.db.WithContext(ctx).First(&rv, "id = ?", id).Error; err != nil {
		return err
	}
	res := r.db.WithContext(ctx).Model(&models.Review{}).Where("id = ?", id).Update("is_flagged", flagged)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	r.recomputeReviewTargetRating(ctx, &rv)
	return nil
}

func (r *adminRepo) DeleteReview(ctx context.Context, id uuid.UUID) error {
	var rv models.Review
	if err := r.db.WithContext(ctx).First(&rv, "id = ?", id).Error; err != nil {
		return err
	}
	res := r.db.WithContext(ctx).Delete(&models.Review{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	r.recomputeReviewTargetRating(ctx, &rv)
	return nil
}

// recomputeReviewTargetRating refreshes the merchant's or driver's rating_avg
// after an admin flags/unflags or deletes a review — otherwise a moderated-
// away review keeps influencing the displayed average forever. Flagged and
// (now) deleted reviews are excluded from the average, same as the on-create
// computation in order.CreateReview / logistics.RateRide.
func (r *adminRepo) recomputeReviewTargetRating(ctx context.Context, rv *models.Review) {
	if rv.TargetType == nil {
		return
	}
	switch *rv.TargetType {
	case "merchant":
		var avgRating float64
		var count int64
		r.db.WithContext(ctx).Model(&models.Review{}).
			Where("target_type = 'merchant' AND target_id = ? AND is_flagged = false", rv.TargetID).Count(&count)
		r.db.WithContext(ctx).Model(&models.Review{}).
			Where("target_type = 'merchant' AND target_id = ? AND is_flagged = false", rv.TargetID).
			Select("COALESCE(AVG(rating), 0)").Scan(&avgRating)
		r.db.WithContext(ctx).Model(&models.Merchant{}).Where("id = ?", rv.TargetID).
			Updates(map[string]interface{}{"rating_avg": avgRating, "rating_count": count})
	case "driver":
		if rv.DriverID == nil {
			return
		}
		r.db.WithContext(ctx).Exec(`
			UPDATE drivers SET rating_avg = COALESCE((
				SELECT ROUND(AVG(r)::numeric, 2) FROM (
					SELECT rv2.rating AS r FROM reviews rv2
					WHERE rv2.driver_id = ? AND rv2.deleted_at IS NULL AND rv2.is_flagged = false
					  AND EXISTS (SELECT 1 FROM orders o WHERE o.id = rv2.order_id)
					UNION ALL
					SELECT rating_by_rider::numeric AS r FROM ride_trips WHERE driver_id = ? AND rating_by_rider IS NOT NULL
				) combined
			), 0)
			WHERE id = ?`, *rv.DriverID, *rv.DriverID, *rv.DriverID)
	}
}
