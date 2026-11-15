package order

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

var (
	ErrCouponNotFound = errors.New("coupon not found or inactive")
	ErrCouponExpired  = errors.New("coupon has expired")
	ErrCouponLimit    = errors.New("coupon usage limit exceeded")
	ErrCouponMinSpend = errors.New("order does not meet minimum order amount for coupon")
)

type OrderRepository interface {
	CreateOrderWithItems(ctx context.Context, o *Order, items []OrderItem) error
	FindByID(ctx context.Context, id uint) (*Order, error)
	FindByOrderNumber(ctx context.Context, orderNumber string) (*Order, error)
	UpdateStatus(ctx context.Context, orderID uint, newStatus OrderStatus, changedByID *uint, notes string) error
	FindActiveOrdersByRestaurant(ctx context.Context, restaurantID uint) ([]Order, error)
	FindOrdersByCustomer(ctx context.Context, customerID uint, limit, offset int) ([]Order, error)
	FindOrdersByRider(ctx context.Context, riderID uint, limit, offset int) ([]Order, error)
	FindActiveOrderByRider(ctx context.Context, riderID uint) (*Order, error)
	FindCouponByCode(ctx context.Context, code string) (*Coupon, error)
	ValidateCoupon(ctx context.Context, code string, orderAmount float64) (*Coupon, float64, error)
	CreateReview(ctx context.Context, review *Review) error
	GetReviewsByRestaurant(ctx context.Context, restaurantID uint, limit, offset int) ([]Review, error)

	// Promo Banners
	GetActiveBanners(ctx context.Context, position BannerPosition) ([]PromoBanner, error)
	GetBannerByID(ctx context.Context, id uint) (*PromoBanner, error)
	CreateBanner(ctx context.Context, banner *PromoBanner) error
	UpdateBanner(ctx context.Context, banner *PromoBanner) error
	DeleteBanner(ctx context.Context, id uint) error
	IncrementBannerClick(ctx context.Context, id uint) error

	// Promo Campaigns
	GetActiveCampaigns(ctx context.Context) ([]PromoCampaign, error)
	GetCampaignByID(ctx context.Context, id uint) (*PromoCampaign, error)
	CreateCampaign(ctx context.Context, campaign *PromoCampaign) error
	UpdateCampaign(ctx context.Context, campaign *PromoCampaign) error

	// Support Tickets
	CreateSupportTicket(ctx context.Context, ticket *SupportTicket) error
	GetSupportTicketsByCustomer(ctx context.Context, customerID uint, limit, offset int) ([]SupportTicket, error)
	GetSupportTicketByID(ctx context.Context, id uint) (*SupportTicket, error)
	GetAllSupportTickets(ctx context.Context, status *TicketStatus, limit, offset int) ([]SupportTicket, error)
	UpdateSupportTicket(ctx context.Context, ticket *SupportTicket) error

	// Refund Claims
	CreateRefundClaim(ctx context.Context, claim *RefundClaim) error
	GetRefundClaimByTicketID(ctx context.Context, ticketID uint) (*RefundClaim, error)
	GetAllRefundClaims(ctx context.Context, status *RefundStatus, limit, offset int) ([]RefundClaim, error)
	UpdateRefundClaim(ctx context.Context, claim *RefundClaim) error

	// Coupon Usage
	RecordCouponUsage(ctx context.Context, usage *CouponUsage) error
	GetCouponUsageCount(ctx context.Context, couponID, customerID uint) (int64, error)
}

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db: db}
}

// CreateOrderWithItems executes atomic ACID transaction for order and item persistence
func (r *orderRepository) CreateOrderWithItems(ctx context.Context, o *Order, items []OrderItem) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Create main Order record
		if err := tx.Create(o).Error; err != nil {
			return fmt.Errorf("failed to create order: %w", err)
		}

		// 2. Insert Order Items and their modifiers
		for i := range items {
			items[i].OrderID = o.ID
			if err := tx.Create(&items[i]).Error; err != nil {
				return fmt.Errorf("failed to create order item: %w", err)
			}
		}

		// 3. Create initial status log
		initialLog := OrderStatusLog{
			OrderID:        o.ID,
			PreviousStatus: "",
			NewStatus:      o.Status,
			Notes:          "Order placed by customer",
			CreatedAt:      time.Now().UTC(),
		}
		if err := tx.Create(&initialLog).Error; err != nil {
			return fmt.Errorf("failed to create initial order log: %w", err)
		}

		// 4. Increment coupon usage if used
		if o.CouponCode != "" {
			_ = tx.Model(&Coupon{}).Where("code = ?", o.CouponCode).UpdateColumn("used_count", gorm.Expr("used_count + 1"))
		}

		return nil
	})
}

func (r *orderRepository) FindByID(ctx context.Context, id uint) (*Order, error) {
	var o Order
	err := r.db.WithContext(ctx).Preload("Items.Addons").Preload("StatusLogs").Preload("Review").First(&o, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &o, err
}

func (r *orderRepository) FindByOrderNumber(ctx context.Context, orderNumber string) (*Order, error) {
	var o Order
	err := r.db.WithContext(ctx).Preload("Items.Addons").Preload("StatusLogs").Preload("Review").Where("order_number = ?", orderNumber).First(&o).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &o, err
}

// UpdateStatus atomically updates order status and appends to the immutable audit timeline
func (r *orderRepository) UpdateStatus(ctx context.Context, orderID uint, newStatus OrderStatus, changedByID *uint, notes string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var o Order
		if err := tx.First(&o, orderID).Error; err != nil {
			return err
		}

		prevStatus := o.Status
		if err := tx.Model(&o).Update("status", newStatus).Error; err != nil {
			return err
		}

		logEntry := OrderStatusLog{
			OrderID:        orderID,
			PreviousStatus: prevStatus,
			NewStatus:      newStatus,
			ChangedByID:    changedByID,
			Notes:          notes,
			CreatedAt:      time.Now().UTC(),
		}
		return tx.Create(&logEntry).Error
	})
}

func (r *orderRepository) FindActiveOrdersByRestaurant(ctx context.Context, restaurantID uint) ([]Order, error) {
	var orders []Order
	activeStatuses := []OrderStatus{
		StatusPlaced,
		StatusAcceptedByRest,
		StatusPreparing,
		StatusReadyForPickup,
	}
	err := r.db.WithContext(ctx).Preload("Items.Addons").
		Where("restaurant_id = ? AND status IN ?", restaurantID, activeStatuses).
		Order("created_at ASC").
		Find(&orders).Error
	return orders, err
}

func (r *orderRepository) FindOrdersByCustomer(ctx context.Context, customerID uint, limit, offset int) ([]Order, error) {
	var orders []Order
	if limit <= 0 {
		limit = 20
	}
	err := r.db.WithContext(ctx).Preload("Items.Addons").Preload("Review").
		Where("customer_id = ?", customerID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&orders).Error
	return orders, err
}

func (r *orderRepository) FindOrdersByRider(ctx context.Context, riderID uint, limit, offset int) ([]Order, error) {
	var orders []Order
	if limit <= 0 {
		limit = 20
	}
	err := r.db.WithContext(ctx).Preload("Items").
		Where("rider_id = ?", riderID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&orders).Error
	return orders, err
}

func (r *orderRepository) FindActiveOrderByRider(ctx context.Context, riderID uint) (*Order, error) {
	var o Order
	activeStatuses := []OrderStatus{
		StatusRiderAssigned,
		StatusPickedUp,
	}
	err := r.db.WithContext(ctx).Preload("Items.Addons").
		Where("rider_id = ? AND status IN ?", riderID, activeStatuses).
		First(&o).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &o, err
}

func (r *orderRepository) FindCouponByCode(ctx context.Context, code string) (*Coupon, error) {
	var coupon Coupon
	err := r.db.WithContext(ctx).Where("code = ? AND is_active = ?", code, true).First(&coupon).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &coupon, err
}

func (r *orderRepository) ValidateCoupon(ctx context.Context, code string, orderAmount float64) (*Coupon, float64, error) {
	coupon, err := r.FindCouponByCode(ctx, code)
	if err != nil {
		return nil, 0, err
	}
	if coupon == nil {
		return nil, 0, ErrCouponNotFound
	}

	now := time.Now().UTC()
	if now.Before(coupon.ValidFrom) || now.After(coupon.ValidUntil) {
		return nil, 0, ErrCouponExpired
	}

	if coupon.UsageLimit > 0 && coupon.UsedCount >= coupon.UsageLimit {
		return nil, 0, ErrCouponLimit
	}

	if orderAmount < coupon.MinOrderAmount {
		return nil, 0, ErrCouponMinSpend
	}

	var discount float64
	if coupon.DiscountType == DiscountPercentage {
		discount = (orderAmount * coupon.DiscountValue) / 100.0
		if coupon.MaxDiscountAmount > 0 && discount > coupon.MaxDiscountAmount {
			discount = coupon.MaxDiscountAmount
		}
	} else {
		discount = coupon.DiscountValue
	}

	if discount > orderAmount {
		discount = orderAmount
	}

	return coupon, discount, nil
}

func (r *orderRepository) CreateReview(ctx context.Context, review *Review) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(review).Error; err != nil {
			return err
		}

		// Recalculate restaurant rating if restaurant review
		if review.RestaurantID != nil {
			var avgRating float64
			var totalReviews int64
			tx.Model(&Review{}).Where("restaurant_id = ?", *review.RestaurantID).Count(&totalReviews)
			tx.Model(&Review{}).Where("restaurant_id = ?", *review.RestaurantID).Select("COALESCE(AVG(store_rating), 5.0)").Scan(&avgRating)

			_ = tx.Model(&restaurantModelPlaceholder{}).Table("restaurants").
				Where("id = ?", *review.RestaurantID).
				Updates(map[string]interface{}{
					"rating":        avgRating,
					"total_reviews": totalReviews,
				})
		}
		return nil
	})
}

type restaurantModelPlaceholder struct{}

func (r *orderRepository) GetReviewsByRestaurant(ctx context.Context, restaurantID uint, limit, offset int) ([]Review, error) {
	var list []Review
	if limit <= 0 {
		limit = 20
	}
	err := r.db.WithContext(ctx).Where("restaurant_id = ?", restaurantID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error
	return list, err
}

// ========================================================================
// Promo Banner Repository Methods
// ========================================================================

func (r *orderRepository) GetActiveBanners(ctx context.Context, position BannerPosition) ([]PromoBanner, error) {
	var banners []PromoBanner
	query := r.db.WithContext(ctx).Where("is_active = ?", true)
	if position != "" {
		query = query.Where("position = ?", position)
	}
	query = query.Where("(starts_at IS NULL OR starts_at <= NOW())").
		Where("(ends_at IS NULL OR ends_at >= NOW())")
	err := query.Order("priority DESC").Find(&banners).Error
	return banners, err
}

func (r *orderRepository) GetBannerByID(ctx context.Context, id uint) (*PromoBanner, error) {
	var banner PromoBanner
	err := r.db.WithContext(ctx).First(&banner, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &banner, err
}

func (r *orderRepository) CreateBanner(ctx context.Context, banner *PromoBanner) error {
	return r.db.WithContext(ctx).Create(banner).Error
}

func (r *orderRepository) UpdateBanner(ctx context.Context, banner *PromoBanner) error {
	return r.db.WithContext(ctx).Save(banner).Error
}

func (r *orderRepository) DeleteBanner(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&PromoBanner{}, id).Error
}

func (r *orderRepository) IncrementBannerClick(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Model(&PromoBanner{}).Where("id = ?", id).
		Update("click_count", gorm.Expr("click_count + 1")).Error
}

// ========================================================================
// Promo Campaign Repository Methods
// ========================================================================

func (r *orderRepository) GetActiveCampaigns(ctx context.Context) ([]PromoCampaign, error) {
	var campaigns []PromoCampaign
	now := time.Now().UTC()
	err := r.db.WithContext(ctx).
		Where("is_active = ? AND starts_at <= ? AND ends_at >= ?", true, now, now).
		Order("starts_at ASC").
		Find(&campaigns).Error
	return campaigns, err
}

func (r *orderRepository) GetCampaignByID(ctx context.Context, id uint) (*PromoCampaign, error) {
	var campaign PromoCampaign
	err := r.db.WithContext(ctx).First(&campaign, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &campaign, err
}

func (r *orderRepository) CreateCampaign(ctx context.Context, campaign *PromoCampaign) error {
	return r.db.WithContext(ctx).Create(campaign).Error
}

func (r *orderRepository) UpdateCampaign(ctx context.Context, campaign *PromoCampaign) error {
	return r.db.WithContext(ctx).Save(campaign).Error
}

// ========================================================================
// Support Ticket Repository Methods
// ========================================================================

func (r *orderRepository) CreateSupportTicket(ctx context.Context, ticket *SupportTicket) error {
	return r.db.WithContext(ctx).Create(ticket).Error
}

func (r *orderRepository) GetSupportTicketsByCustomer(ctx context.Context, customerID uint, limit, offset int) ([]SupportTicket, error) {
	if limit <= 0 {
		limit = 20
	}
	var tickets []SupportTicket
	err := r.db.WithContext(ctx).Where("customer_id = ?", customerID).
		Order("created_at DESC").
		Limit(limit).Offset(offset).
		Find(&tickets).Error
	return tickets, err
}

func (r *orderRepository) GetSupportTicketByID(ctx context.Context, id uint) (*SupportTicket, error) {
	var ticket SupportTicket
	err := r.db.WithContext(ctx).First(&ticket, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &ticket, err
}

func (r *orderRepository) GetAllSupportTickets(ctx context.Context, status *TicketStatus, limit, offset int) ([]SupportTicket, error) {
	if limit <= 0 {
		limit = 20
	}
	query := r.db.WithContext(ctx).Model(&SupportTicket{})
	if status != nil {
		query = query.Where("status = ?", *status)
	}
	var tickets []SupportTicket
	err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&tickets).Error
	return tickets, err
}

func (r *orderRepository) UpdateSupportTicket(ctx context.Context, ticket *SupportTicket) error {
	return r.db.WithContext(ctx).Save(ticket).Error
}

// ========================================================================
// Refund Claim Repository Methods
// ========================================================================

func (r *orderRepository) CreateRefundClaim(ctx context.Context, claim *RefundClaim) error {
	return r.db.WithContext(ctx).Create(claim).Error
}

func (r *orderRepository) GetRefundClaimByTicketID(ctx context.Context, ticketID uint) (*RefundClaim, error) {
	var claim RefundClaim
	err := r.db.WithContext(ctx).Where("support_ticket_id = ?", ticketID).First(&claim).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &claim, err
}

func (r *orderRepository) GetAllRefundClaims(ctx context.Context, status *RefundStatus, limit, offset int) ([]RefundClaim, error) {
	if limit <= 0 {
		limit = 20
	}
	query := r.db.WithContext(ctx).Model(&RefundClaim{})
	if status != nil {
		query = query.Where("status = ?", *status)
	}
	var claims []RefundClaim
	err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&claims).Error
	return claims, err
}

func (r *orderRepository) UpdateRefundClaim(ctx context.Context, claim *RefundClaim) error {
	return r.db.WithContext(ctx).Save(claim).Error
}

// ========================================================================
// Coupon Usage Repository Methods
// ========================================================================

func (r *orderRepository) RecordCouponUsage(ctx context.Context, usage *CouponUsage) error {
	return r.db.WithContext(ctx).Create(usage).Error
}

func (r *orderRepository) GetCouponUsageCount(ctx context.Context, couponID, customerID uint) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&CouponUsage{}).
		Where("coupon_id = ? AND customer_id = ?", couponID, customerID).
		Count(&count).Error
	return count, err
}
