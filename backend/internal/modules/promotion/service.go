package promotion

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type PromotionService interface {
	ValidateCoupon(ctx context.Context, userID uuid.UUID, req *ValidateCouponRequest) (*ValidateCouponResponse, error)
	ApplyCoupon(ctx context.Context, userID uuid.UUID, req *ApplyCouponRequest) (*models.CouponUsage, error)
	GetActiveCoupons(ctx context.Context, limit, offset int) ([]models.Coupon, int64, error)
	GetActiveFlashSales(ctx context.Context) ([]models.FlashSale, error)
}

type promotionService struct {
	repo PromotionRepository
	db   *gorm.DB
}

func NewPromotionService(repo PromotionRepository, db *gorm.DB) PromotionService {
	return &promotionService{repo: repo, db: db}
}

func (s *promotionService) ValidateCoupon(ctx context.Context, userID uuid.UUID, req *ValidateCouponRequest) (*ValidateCouponResponse, error) {
	coupon, err := s.repo.GetCouponByCode(ctx, req.Code)
	if err != nil {
		return nil, errors.New("কুপন পাওয়া যায়নি")
	}

	now := time.Now()
	if now.Before(coupon.StartsAt) {
		return nil, errors.New("কুপনটি এখনো শুরু হয়নি")
	}
	if now.After(coupon.ExpiresAt) {
		return nil, errors.New("কুপনের মেয়াদ শেষ হয়ে গেছে")
	}

	if coupon.MaxUsesTotal != nil && coupon.UsedCount >= *coupon.MaxUsesTotal {
		return nil, errors.New("কুপনের ব্যবহার সীমা শেষ হয়ে গেছে")
	}

	usageCount, err := s.repo.GetUserCouponUsageCount(ctx, coupon.ID, userID)
	if err != nil {
		return nil, errors.New("কুপন যাচাই করতে সমস্যা হয়েছে")
	}
	if usageCount >= int64(coupon.MaxUsesPerUser) {
		return nil, errors.New("আপনি এই কুপনটি সর্বোচ্চ বার ব্যবহার করেছেন")
	}

	if coupon.MinOrderAmount != nil && req.OrderAmount < *coupon.MinOrderAmount {
		return nil, errors.New("অর্ডারের পরিমাণ কুপনের ন্যূনতম সীমার কম")
	}

	discountAmount := s.calculateDiscount(coupon, req.OrderAmount)
	finalAmount := req.OrderAmount - discountAmount
	if finalAmount < 0 {
		finalAmount = 0
	}

	return &ValidateCouponResponse{
		Coupon:         *coupon,
		DiscountAmount: discountAmount,
		FinalAmount:    finalAmount,
	}, nil
}

func (s *promotionService) calculateDiscount(coupon *models.Coupon, orderAmount int64) int64 {
	couponType := ""
	if coupon.Type != nil {
		couponType = *coupon.Type
	}

	switch couponType {
	case models.CouponTypePercentage:
		discount := orderAmount * coupon.Value / 10000
		if coupon.MaxDiscount != nil && discount > *coupon.MaxDiscount {
			discount = *coupon.MaxDiscount
		}
		return discount

	case models.CouponTypeFixed:
		if coupon.Value > orderAmount {
			return orderAmount
		}
		return coupon.Value

	case models.CouponTypeFreeDelivery:
		return coupon.Value

	case models.CouponTypeCashback:
		discount := orderAmount * coupon.Value / 10000
		if coupon.MaxDiscount != nil && discount > *coupon.MaxDiscount {
			discount = *coupon.MaxDiscount
		}
		return discount

	case models.CouponTypeBogo:
		return coupon.Value

	default:
		return coupon.Value
	}
}

func (s *promotionService) ApplyCoupon(ctx context.Context, userID uuid.UUID, req *ApplyCouponRequest) (*models.CouponUsage, error) {
	validateReq := &ValidateCouponRequest{
		Code:        req.Code,
		OrderAmount: req.OrderAmount,
	}
	result, err := s.ValidateCoupon(ctx, userID, validateReq)
	if err != nil {
		return nil, err
	}

	orderID, err := uuid.Parse(req.OrderID)
	if err != nil {
		return nil, errors.New("অবৈধ অর্ডার আইডি")
	}

	usage := &models.CouponUsage{
		ID:             uuid.New(),
		CouponID:       result.Coupon.ID,
		UserID:         userID,
		OrderID:        orderID,
		DiscountAmount: result.DiscountAmount,
		CreatedAt:      time.Now(),
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(usage).Error; err != nil {
			return err
		}
		return tx.Model(&models.Coupon{}).
			Where("id = ?", result.Coupon.ID).
			UpdateColumn("used_count", gorm.Expr("used_count + 1")).Error
	})
	if err != nil {
		return nil, errors.New("কুপন প্রয়োগ করতে সমস্যা হয়েছে")
	}

	return usage, nil
}

func (s *promotionService) GetActiveCoupons(ctx context.Context, limit, offset int) ([]models.Coupon, int64, error) {
	return s.repo.GetActiveCoupons(ctx, limit, offset)
}

func (s *promotionService) GetActiveFlashSales(ctx context.Context) ([]models.FlashSale, error) {
	return s.repo.GetActiveFlashSales(ctx)
}
