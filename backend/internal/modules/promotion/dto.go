package promotion

import "github.com/kazi/delivery-platform/internal/models"

type ValidateCouponRequest struct {
	Code        string  `json:"code" validate:"required"`
	OrderAmount int64   `json:"order_amount" validate:"required"`
	MerchantID  *string `json:"merchant_id,omitempty"`
}

type ValidateCouponResponse struct {
	Coupon         models.Coupon `json:"coupon"`
	DiscountAmount int64         `json:"discount_amount"`
	FinalAmount    int64         `json:"final_amount"`
}

type ApplyCouponRequest struct {
	Code        string `json:"code" validate:"required"`
	OrderID     string `json:"order_id" validate:"required,uuid"`
	OrderAmount int64  `json:"order_amount" validate:"required"`
}

type CouponResponse struct {
	models.Coupon
}

type FlashSaleResponse struct {
	models.FlashSale
}
