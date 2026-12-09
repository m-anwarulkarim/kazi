package promotion

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type PromotionService interface {
	ValidateCoupon(ctx context.Context, userID uuid.UUID, countryID *uuid.UUID, req *ValidateCouponRequest) (*ValidateCouponResponse, error)
	ApplyCoupon(ctx context.Context, userID uuid.UUID, countryID *uuid.UUID, req *ApplyCouponRequest) (*models.CouponUsage, error)
	GetActiveCoupons(ctx context.Context, countryID, zoneID *uuid.UUID, limit, offset int) ([]models.Coupon, int64, error)
	GetActiveFlashSales(ctx context.Context) ([]models.FlashSale, error)
}

type promotionService struct {
	repo PromotionRepository
	db   *gorm.DB
}

func NewPromotionService(repo PromotionRepository, db *gorm.DB) PromotionService {
	return &promotionService{repo: repo, db: db}
}

func (s *promotionService) ValidateCoupon(ctx context.Context, userID uuid.UUID, countryID *uuid.UUID, req *ValidateCouponRequest) (*ValidateCouponResponse, error) {
	coupon, err := s.repo.GetCouponByCode(ctx, req.Code)
	if err != nil {
		return nil, errors.New("Coupon not found")
	}

	// A coupon scoped to one country can never be validated or redeemed by a caller resolved to
	// a different country, even if they somehow learned the code -- no cross-country leakage.
	if coupon.CountryID != nil && countryID != nil && *coupon.CountryID != *countryID {
		return nil, errors.New("This coupon is not available in your country")
	}

	now := time.Now()
	if now.Before(coupon.StartsAt) {
		return nil, errors.New("This coupon is not active yet")
	}
	if now.After(coupon.ExpiresAt) {
		return nil, errors.New("This coupon has expired")
	}

	if coupon.MaxUsesTotal != nil && coupon.UsedCount >= *coupon.MaxUsesTotal {
		return nil, errors.New("This coupon has reached its usage limit")
	}

	usageCount, err := s.repo.GetUserCouponUsageCount(ctx, coupon.ID, userID)
	if err != nil {
		return nil, errors.New("Failed to validate coupon")
	}
	if usageCount >= int64(coupon.MaxUsesPerUser) {
		return nil, errors.New("You have already used this coupon the maximum number of times")
	}

	if coupon.MinOrderAmount != nil && req.OrderAmount < *coupon.MinOrderAmount {
		return nil, errors.New("Order amount is below the coupon minimum")
	}

	minVoucherBDT := s.getSettingFloat64(ctx, "min_cart_for_voucher_bdt", 200)
	minVoucherPaisa := int64(minVoucherBDT * 100)
	if req.OrderAmount < minVoucherPaisa {
		return nil, fmt.Errorf("Minimum cart value to use this coupon is BDT %.0f", minVoucherBDT)
	}

	discountAmount := s.calculateDiscount(ctx, coupon, req.OrderAmount)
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

func (s *promotionService) calculateDiscount(ctx context.Context, coupon *models.Coupon, orderAmount int64) int64 {
	couponType := ""
	if coupon.Type != nil {
		couponType = *coupon.Type
	}

	var discount int64
	switch couponType {
	case models.CouponTypePercentage:
		discount = orderAmount * coupon.Value / 10000
		if coupon.MaxDiscount != nil && discount > *coupon.MaxDiscount {
			discount = *coupon.MaxDiscount
		}

	case models.CouponTypeFixed:
		if coupon.Value > orderAmount {
			discount = orderAmount
		} else {
			discount = coupon.Value
		}

	case models.CouponTypeFreeDelivery:
		discount = coupon.Value

	case models.CouponTypeCashback:
		discount = orderAmount * coupon.Value / 10000
		if coupon.MaxDiscount != nil && discount > *coupon.MaxDiscount {
			discount = *coupon.MaxDiscount
		}

	case models.CouponTypeBogo:
		discount = coupon.Value

	default:
		discount = coupon.Value
	}

	// Platform-wide policy cap (admin "offers" settings, max_discount_pct):
	// even a misconfigured/legacy coupon can never discount more than this
	// percentage of the order, regardless of its own stored discount value.
	maxDiscountPct := s.getSettingFloat64(ctx, "max_discount_pct", 50)
	maxAllowed := int64(float64(orderAmount) * maxDiscountPct / 100)
	if discount > maxAllowed {
		discount = maxAllowed
	}
	return discount
}

func (s *promotionService) ApplyCoupon(ctx context.Context, userID uuid.UUID, countryID *uuid.UUID, req *ApplyCouponRequest) (*models.CouponUsage, error) {
	validateReq := &ValidateCouponRequest{
		Code:        req.Code,
		OrderAmount: req.OrderAmount,
	}
	result, err := s.ValidateCoupon(ctx, userID, countryID, validateReq)
	if err != nil {
		return nil, err
	}

	orderID, err := uuid.Parse(req.OrderID)
	if err != nil {
		return nil, errors.New("Invalid order ID")
	}

	if !s.getSettingBool(ctx, "allow_coupon_stacking", false) {
		var existingUsageCount int64
		if err := s.db.WithContext(ctx).Model(&models.CouponUsage{}).
			Where("order_id = ?", orderID).
			Count(&existingUsageCount).Error; err == nil && existingUsageCount > 0 {
			return nil, errors.New("Multiple coupons cannot be applied to the same order")
		}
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
		return nil, errors.New("Failed to apply coupon")
	}

	return usage, nil
}

func (s *promotionService) GetActiveCoupons(ctx context.Context, countryID, zoneID *uuid.UUID, limit, offset int) ([]models.Coupon, int64, error) {
	return s.repo.GetActiveCoupons(ctx, countryID, zoneID, limit, offset)
}

func (s *promotionService) GetActiveFlashSales(ctx context.Context) ([]models.FlashSale, error) {
	if !s.getSettingBool(ctx, "flash_deals_enabled", true) {
		return []models.FlashSale{}, nil
	}
	return s.repo.GetActiveFlashSales(ctx)
}
