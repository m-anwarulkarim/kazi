package promotion

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type PromotionRepository interface {
	GetCouponByCode(ctx context.Context, code string) (*models.Coupon, error)
	GetActiveCoupons(ctx context.Context, limit, offset int) ([]models.Coupon, int64, error)
	GetUserCouponUsageCount(ctx context.Context, couponID, userID uuid.UUID) (int64, error)
	CreateCouponUsage(ctx context.Context, usage *models.CouponUsage) error
	IncrementCouponUsedCount(ctx context.Context, couponID uuid.UUID) error
	GetActiveFlashSales(ctx context.Context) ([]models.FlashSale, error)
	GetFlashSaleByID(ctx context.Context, id uuid.UUID) (*models.FlashSale, error)
}

type promotionRepository struct {
	db *gorm.DB
}

func NewPromotionRepository(db *gorm.DB) PromotionRepository {
	return &promotionRepository{db: db}
}

func (r *promotionRepository) GetCouponByCode(ctx context.Context, code string) (*models.Coupon, error) {
	var coupon models.Coupon
	err := r.db.WithContext(ctx).
		Where("code = ? AND is_active = ?", code, true).
		First(&coupon).Error
	if err != nil {
		return nil, err
	}
	return &coupon, nil
}

func (r *promotionRepository) GetActiveCoupons(ctx context.Context, limit, offset int) ([]models.Coupon, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	now := time.Now()
	var coupons []models.Coupon
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Coupon{}).
		Where("is_active = ? AND starts_at <= ? AND expires_at >= ?", true, now, now)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&coupons).Error; err != nil {
		return nil, 0, err
	}

	return coupons, total, nil
}

func (r *promotionRepository) GetUserCouponUsageCount(ctx context.Context, couponID, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.CouponUsage{}).
		Where("coupon_id = ? AND user_id = ?", couponID, userID).
		Count(&count).Error
	return count, err
}

func (r *promotionRepository) CreateCouponUsage(ctx context.Context, usage *models.CouponUsage) error {
	return r.db.WithContext(ctx).Create(usage).Error
}

func (r *promotionRepository) IncrementCouponUsedCount(ctx context.Context, couponID uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&models.Coupon{}).
		Where("id = ?", couponID).
		UpdateColumn("used_count", gorm.Expr("used_count + 1")).Error
}

func (r *promotionRepository) GetActiveFlashSales(ctx context.Context) ([]models.FlashSale, error) {
	now := time.Now()
	var sales []models.FlashSale
	err := r.db.WithContext(ctx).
		Where("is_active = ? AND starts_at <= ? AND ends_at >= ?", true, now, now).
		Order("starts_at ASC").
		Find(&sales).Error
	return sales, err
}

func (r *promotionRepository) GetFlashSaleByID(ctx context.Context, id uuid.UUID) (*models.FlashSale, error) {
	var sale models.FlashSale
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&sale).Error
	if err != nil {
		return nil, err
	}
	return &sale, nil
}
