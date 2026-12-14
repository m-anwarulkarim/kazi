package order

import (
	"sync"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrCouponNotFound = errors.New("coupon not found or inactive")
	ErrCouponExpired  = errors.New("coupon has expired")
	ErrCouponLimit    = errors.New("coupon usage limit exceeded")
	ErrCouponMinSpend = errors.New("order does not meet minimum order amount for coupon")
)

type OrderRepository interface {
	CreateOrderWithItems(ctx context.Context, o *models.Order, items []models.OrderItem) error
	CreateOrderGuarded(ctx context.Context, o *models.Order, items []models.OrderItem, opts CreateOrderOptions) error
	FindByID(ctx context.Context, id uuid.UUID) (*models.Order, error)
	FindByOrderNumber(ctx context.Context, orderNumber string) (*models.Order, error)
	UpdateStatus(ctx context.Context, orderID uuid.UUID, newStatus string, actorID *uuid.UUID, notes string) error
	FindActiveOrdersByMerchant(ctx context.Context, merchantID uuid.UUID) ([]models.Order, error)
	FindAllOrdersByMerchant(ctx context.Context, merchantID uuid.UUID, status *string, limit, offset int) ([]models.Order, error)
	FindOrdersByCustomer(ctx context.Context, customerID uuid.UUID, status *string, limit, offset int) ([]models.Order, error)
	FindOrdersByDriver(ctx context.Context, driverID uuid.UUID, limit, offset int) ([]models.Order, error)
	FindActiveOrderByDriver(ctx context.Context, driverID uuid.UUID) (*models.Order, error)
	FindCouponByCode(ctx context.Context, code string) (*models.Coupon, error)
	ValidateCoupon(ctx context.Context, code string, orderAmountPaisa int64) (*models.Coupon, int64, error)
	CreateReview(ctx context.Context, review *models.Review) error
	GetReviewsByTarget(ctx context.Context, targetType string, targetID uuid.UUID, limit, offset int) ([]models.Review, error)

	GetActiveFlashSales(ctx context.Context) ([]models.FlashSale, error)
	CreateFlashSale(ctx context.Context, sale *models.FlashSale) error

	CreateSupportTicket(ctx context.Context, ticket *models.SupportTicket) error
	GetSupportTicketsByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.SupportTicket, error)
	GetSupportTicketByID(ctx context.Context, id uuid.UUID) (*models.SupportTicket, error)
	GetAllSupportTickets(ctx context.Context, status *string, limit, offset int) ([]models.SupportTicket, error)
	UpdateSupportTicket(ctx context.Context, ticket *models.SupportTicket) error

	CreateRefundClaim(ctx context.Context, claim *RefundClaim) error
	GetRefundClaimByTicketID(ctx context.Context, ticketID uuid.UUID) (*RefundClaim, error)
	GetAllRefundClaims(ctx context.Context, status *string, limit, offset int) ([]RefundClaim, error)
	UpdateRefundClaim(ctx context.Context, claim *RefundClaim) error

	RecordCouponUsage(ctx context.Context, usage *models.CouponUsage) error
	GetCouponUsageCount(ctx context.Context, couponID, userID uuid.UUID) (int64, error)
}

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	EnsureOrderSchema(db)
	return &orderRepository{db: db}
}

// EnsureOrderSchema guarantees runtime columns added in recent migrations exist even if
// the API boots before an external migration runner applies them.

var orderSchemaOnce sync.Once

func EnsureOrderSchema(db *gorm.DB) {
	if db == nil {
		return
	}
		orderSchemaOnce.Do(func() {
stmts := []string{
		`ALTER TABLE orders ADD COLUMN IF NOT EXISTS dropoff_mode VARCHAR(20) NOT NULL DEFAULT 'meet_at_door'`,
		`ALTER TABLE orders ADD COLUMN IF NOT EXISTS customer_name_override VARCHAR(200)`,
		`ALTER TABLE orders ADD COLUMN IF NOT EXISTS customer_phone_override VARCHAR(20)`,
		`ALTER TABLE orders ADD COLUMN IF NOT EXISTS total_amount_adjusted_at TIMESTAMPTZ`,
		`ALTER TABLE orders ADD COLUMN IF NOT EXISTS total_amount_adjusted_by UUID REFERENCES users(id)`,
		`ALTER TABLE orders ADD COLUMN IF NOT EXISTS prescription_url VARCHAR(500)`,
	}
	for _, stmt := range stmts {
		_ = db.Exec(stmt).Error
	}

	})
}


func (r *orderRepository) CreateOrderWithItems(ctx context.Context, o *models.Order, items []models.OrderItem) error {
	return r.CreateOrderGuarded(ctx, o, items, CreateOrderOptions{})
}

// CreateOrderOptions configures the race-safe checkout guards.
type CreateOrderOptions struct {
	IdempotencyKey  string
	Fingerprint     string
	DuplicateWindow time.Duration
	MaxOpenOrders   int
}

var openOrderStatuses = []string{StatusPending, StatusConfirmed, StatusPreparing, StatusReady, StatusPickedUp, StatusOnTheWay}

// CreateOrderGuarded inserts an order atomically. A per-customer advisory lock serialises
// concurrent checkouts so the idempotency, duplicate-submission and open-order-cap checks
// cannot be raced; wallet payment is debited in the same transaction as the insert.
func (r *orderRepository) CreateOrderGuarded(ctx context.Context, o *models.Order, items []models.OrderItem, opts CreateOrderOptions) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtextextended(?, 0))`, "order:create:"+o.UserID.String()).Error; err != nil {
			return fmt.Errorf("failed to lock checkout: %w", err)
		}

		if opts.IdempotencyKey != "" {
			if ex, err := findRecentOrder(tx, o.UserID, "idempotency_key", opts.IdempotencyKey, 24*time.Hour, false); err != nil {
				return err
			} else if ex != nil {
				return &DuplicateOrderError{Order: ex}
			}
		}
		if opts.Fingerprint != "" && opts.DuplicateWindow > 0 {
			if ex, err := findRecentOrder(tx, o.UserID, "fingerprint", opts.Fingerprint, opts.DuplicateWindow, true); err != nil {
				return err
			} else if ex != nil {
				return &DuplicateOrderError{Order: ex}
			}
		}
		if opts.MaxOpenOrders > 0 {
			var open int64
			if err := tx.Model(&models.Order{}).
				Where("user_id = ? AND status IN ? AND created_at > NOW() - INTERVAL '24 hours' AND (scheduled_at IS NULL OR scheduled_at <= NOW())", o.UserID, openOrderStatuses).
				Count(&open).Error; err != nil {
				return err
			}
			if int(open) >= opts.MaxOpenOrders {
				return ErrTooManyOpenOrders
			}
		}

		if err := debitWalletForOrder(tx, o); err != nil {
			return err
		}

		if err := tx.Create(o).Error; err != nil {
			return fmt.Errorf("failed to create order: %w", err)
		}

		for i := range items {
			items[i].OrderID = o.ID
			if err := tx.Create(&items[i]).Error; err != nil {
				return fmt.Errorf("failed to create order item: %w", err)
			}
		}

		historyEntry := models.OrderStatusHistory{
			OrderID: o.ID,
			Status:  o.Status,
		}
		note := "Order placed by customer"
		historyEntry.Note = &note
		if err := tx.Create(&historyEntry).Error; err != nil {
			return fmt.Errorf("failed to create initial order log: %w", err)
		}

		if o.CouponID != nil {
			var coupon models.Coupon
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				First(&coupon, "id = ?", *o.CouponID).Error; err != nil {
				return fmt.Errorf("coupon no longer available")
			}
			now := time.Now().UTC()
			if !coupon.IsActive || now.Before(coupon.StartsAt) || now.After(coupon.ExpiresAt) {
				return fmt.Errorf("coupon is no longer active")
			}
			if coupon.MaxUsesTotal != nil && *coupon.MaxUsesTotal > 0 && coupon.UsedCount >= *coupon.MaxUsesTotal {
				return fmt.Errorf("coupon usage limit reached")
			}
			if coupon.MaxUsesPerUser > 0 {
				var userUses int64
				if err := tx.Model(&models.CouponUsage{}).
					Where("coupon_id = ? AND user_id = ?", coupon.ID, o.UserID).
					Count(&userUses).Error; err != nil {
					return err
				}
				if int(userUses) >= coupon.MaxUsesPerUser {
					return fmt.Errorf("coupon per-user usage limit reached")
				}
			}
			res := tx.Model(&models.Coupon{}).
				Where("id = ? AND (max_uses_total IS NULL OR max_uses_total <= 0 OR used_count < max_uses_total)", coupon.ID).
				UpdateColumn("used_count", gorm.Expr("used_count + 1"))
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return fmt.Errorf("coupon usage limit reached")
			}
			usage := models.CouponUsage{
				ID:             uuid.New(),
				CouponID:       coupon.ID,
				UserID:         o.UserID,
				OrderID:        o.ID,
				DiscountAmount: o.DiscountAmount,
				CreatedAt:      now,
			}
			if err := tx.Create(&usage).Error; err != nil {
				return fmt.Errorf("failed to record coupon usage: %w", err)
			}
		}

		return nil
	})
}

func findRecentOrder(tx *gorm.DB, userID uuid.UUID, metaKey, value string, within time.Duration, excludeCancelled bool) (*models.Order, error) {
	q := tx.Preload("Items").
		Where("user_id = ? AND metadata->>'"+metaKey+"' = ? AND created_at > ?", userID, value, time.Now().UTC().Add(-within))
	if excludeCancelled {
		q = q.Where("status NOT IN ?", []string{StatusCancelled, StatusRefunded})
	}
	var found []models.Order
	if err := q.Order("created_at DESC").Limit(1).Find(&found).Error; err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, nil
	}
	return &found[0], nil
}

func (r *orderRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Order, error) {
	var o models.Order
	err := r.db.WithContext(ctx).
		Preload("Items").
		Preload("Merchant").
		Preload("User").
		Preload("Substitutions", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("Substitutions.ProposedProduct").
		Preload("Substitutions.CustomerSelectedProduct").
		First(&o, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &o, err
}

func (r *orderRepository) FindByOrderNumber(ctx context.Context, orderNumber string) (*models.Order, error) {
	var o models.Order
	err := r.db.WithContext(ctx).Preload("Items").Where("order_number = ?", orderNumber).First(&o).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &o, err
}

func (r *orderRepository) UpdateStatus(ctx context.Context, orderID uuid.UUID, newStatus string, actorID *uuid.UUID, notes string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var o models.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&o, "id = ?", orderID).Error; err != nil {
			return err
		}
		if isTerminalTransitionBlocked(o.Status, newStatus) {
			return &TransitionError{From: o.Status, To: newStatus,
				Msg: fmt.Sprintf("Order cannot change from %s to %s", o.Status, newStatus)}
		}

		now := time.Now().UTC()
		updates := map[string]interface{}{
			"status":     newStatus,
			"updated_at": now,
		}
		switch newStatus {
		case StatusConfirmed:
			updates["confirmed_at"] = now
		case StatusPreparing:
			updates["preparing_at"] = now
			if o.ConfirmedAt == nil {
				updates["confirmed_at"] = now
			}
		case StatusReady:
			updates["ready_at"] = now
		case StatusPickedUp:
			updates["picked_up_at"] = now
		case StatusDelivered:
			updates["delivered_at"] = now
			updates["payment_status"] = PaymentStatusPaid
		case StatusCancelled:
			updates["cancelled_at"] = now
			if notes != "" {
				updates["cancel_reason"] = notes
			}
		}

		if err := tx.Model(&o).Updates(updates).Error; err != nil {
			return err
		}
		if newStatus == StatusCancelled {
			if err := refundWalletForOrder(tx, orderID); err != nil {
				return err
			}
		}

		entry := models.OrderStatusHistory{
			OrderID:   orderID,
			Status:    newStatus,
			ChangedBy: actorID,
		}
		if notes != "" {
			entry.Note = &notes
		}
		return tx.Create(&entry).Error
	})
}

func (r *orderRepository) FindActiveOrdersByMerchant(ctx context.Context, merchantID uuid.UUID) ([]models.Order, error) {
	var orders []models.Order
	activeStatuses := []string{StatusPending, StatusNegotiating, StatusConfirmed, StatusPreparing, StatusReady}
	err := r.db.WithContext(ctx).Preload("Items").Preload("Substitutions").
		Where("merchant_id = ? AND status IN ? AND archived_at IS NULL", merchantID, activeStatuses).
		Order("created_at ASC").
		Find(&orders).Error
	return orders, err
}

func (r *orderRepository) FindAllOrdersByMerchant(ctx context.Context, merchantID uuid.UUID, status *string, limit, offset int) ([]models.Order, error) {
	if limit <= 0 {
		limit = 30
	}
	var orders []models.Order
	q := r.db.WithContext(ctx).Preload("Items").
		Where("merchant_id = ? AND archived_at IS NULL", merchantID)
	if status != nil && *status != "" {
		q = q.Where("status = ?", *status)
	}
	err := q.Order("created_at DESC").
		Limit(limit).Offset(offset).
		Find(&orders).Error
	return orders, err
}

func (r *orderRepository) FindOrdersByCustomer(ctx context.Context, customerID uuid.UUID, status *string, limit, offset int) ([]models.Order, error) {
	if limit <= 0 {
		limit = 20
	}
	var orders []models.Order
	q := r.db.WithContext(ctx).Preload("Items").Preload("Merchant").
		Where("user_id = ? AND archived_at IS NULL", customerID)
	if status != nil && *status != "" {
		q = q.Where("status = ?", *status)
	}
	err := q.Order("created_at DESC").
		Limit(limit).Offset(offset).
		Find(&orders).Error
	return orders, err
}

func (r *orderRepository) FindOrdersByDriver(ctx context.Context, driverID uuid.UUID, limit, offset int) ([]models.Order, error) {
	if limit <= 0 {
		limit = 20
	}
	var orders []models.Order
	err := r.db.WithContext(ctx).Preload("Items").
		Where("driver_id = ? AND archived_at IS NULL", driverID).
		Order("created_at DESC").
		Limit(limit).Offset(offset).
		Find(&orders).Error
	return orders, err
}

func (r *orderRepository) FindActiveOrderByDriver(ctx context.Context, driverID uuid.UUID) (*models.Order, error) {
	var o models.Order
	activeStatuses := []string{StatusPickedUp, StatusOnTheWay}
	err := r.db.WithContext(ctx).Preload("Items").
		Where("driver_id = ? AND status IN ? AND archived_at IS NULL", driverID, activeStatuses).
		First(&o).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &o, err
}

func (r *orderRepository) FindCouponByCode(ctx context.Context, code string) (*models.Coupon, error) {
	var coupon models.Coupon
	err := r.db.WithContext(ctx).Where("code = ? AND is_active = ?", code, true).First(&coupon).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &coupon, err
}

func (r *orderRepository) ValidateCoupon(ctx context.Context, code string, orderAmountPaisa int64) (*models.Coupon, int64, error) {
	coupon, err := r.FindCouponByCode(ctx, code)
	if err != nil {
		return nil, 0, err
	}
	if coupon == nil {
		return nil, 0, ErrCouponNotFound
	}

	now := time.Now().UTC()
	if now.Before(coupon.StartsAt) || now.After(coupon.ExpiresAt) {
		return nil, 0, ErrCouponExpired
	}

	if coupon.MaxUsesTotal != nil && coupon.UsedCount >= *coupon.MaxUsesTotal {
		return nil, 0, ErrCouponLimit
	}

	if coupon.MinOrderAmount != nil && orderAmountPaisa < *coupon.MinOrderAmount {
		return nil, 0, ErrCouponMinSpend
	}

	var discount int64
	cType := ""
	if coupon.Type != nil {
		cType = strings.ToLower(strings.TrimSpace(*coupon.Type))
	}
	switch cType {
	case DiscountPercentage, "cashback":
		bps := coupon.Value
		if bps > 0 && bps <= 100 {
			bps = bps * 100
		}
		discount = (orderAmountPaisa * bps) / 10000
		if coupon.MaxDiscount != nil && *coupon.MaxDiscount > 0 && discount > *coupon.MaxDiscount {
			discount = *coupon.MaxDiscount
		}
	case "bogo":
		if coupon.Value <= 100 {
			discount = orderAmountPaisa / 2
			if coupon.MaxDiscount != nil && *coupon.MaxDiscount > 0 && discount > *coupon.MaxDiscount {
				discount = *coupon.MaxDiscount
			}
		} else {
			discount = coupon.Value
		}
	default:
		discount = coupon.Value
	}

	if discount > orderAmountPaisa {
		discount = orderAmountPaisa
	}

	return coupon, discount, nil
}

func (r *orderRepository) CreateReview(ctx context.Context, review *models.Review) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtextextended(?, 0))`, "review:"+review.UserID.String()+":"+review.OrderID.String()).Error; err != nil {
			return err
		}
		var existing int64
		if err := tx.Model(&models.Review{}).
			Where("user_id = ? AND order_id = ? AND COALESCE(target_type, '') = ? AND deleted_at IS NULL", review.UserID, review.OrderID, DerefStr(review.TargetType)).
			Count(&existing).Error; err != nil {
			return err
		}
		if existing > 0 {
			return ErrReviewExists
		}
		if err := tx.Create(review).Error; err != nil {
			return err
		}

		if review.TargetType != nil && *review.TargetType == "merchant" {
			var avgRating float64
			var count int64
			tx.Model(&models.Review{}).Where("target_type = 'merchant' AND target_id = ? AND is_flagged = false", review.TargetID).Count(&count)
			tx.Model(&models.Review{}).Where("target_type = 'merchant' AND target_id = ? AND is_flagged = false", review.TargetID).
				Select("COALESCE(AVG(rating), 0)").Scan(&avgRating)

			_ = tx.Model(&models.Merchant{}).Where("id = ?", review.TargetID).
				Updates(map[string]interface{}{"rating_avg": avgRating, "rating_count": count})
		}

		// A driver's rating_avg blends two sources: delivery-order reviews (this
		// table) and ride-hailing trip ratings (ride_trips.rating_by_rider) — see
		// the matching blend in logistics.RateRide so both paths agree instead of
		// silently overwriting each other with a partial average.
		//
		// The "reviews" side is restricted to rows whose order_id resolves to a
		// real order: a ride rating-with-comment also files a "driver" review
		// (see logistics.RateRide) purely so the comment is visible in admin/rider
		// review lists, but its order_id is the ride's id, not an order's — that
		// rating is already counted via ride_trips.rating_by_rider, so counting
		// it again here would double it in the average.
		if review.TargetType != nil && *review.TargetType == "driver" {
			tx.Exec(`
				UPDATE drivers SET rating_avg = COALESCE((
					SELECT ROUND(AVG(r)::numeric, 2) FROM (
						SELECT rv.rating AS r FROM reviews rv
						WHERE rv.driver_id = ? AND rv.deleted_at IS NULL AND rv.is_flagged = false
						  AND EXISTS (SELECT 1 FROM orders o WHERE o.id = rv.order_id)
						UNION ALL
						SELECT rating_by_rider::numeric AS r FROM ride_trips WHERE driver_id = ? AND rating_by_rider IS NOT NULL
					) combined
				), 0)
				WHERE id = ?`, review.TargetID, review.TargetID, review.TargetID)
		}
		return nil
	})
}

func (r *orderRepository) GetReviewsByTarget(ctx context.Context, targetType string, targetID uuid.UUID, limit, offset int) ([]models.Review, error) {
	if limit <= 0 {
		limit = 20
	}
	var list []models.Review
	err := r.db.WithContext(ctx).Where("target_type = ? AND target_id = ?", targetType, targetID).
		Order("created_at DESC").Limit(limit).Offset(offset).Find(&list).Error
	return list, err
}

// Flash Sales

func (r *orderRepository) GetActiveFlashSales(ctx context.Context) ([]models.FlashSale, error) {
	var sales []models.FlashSale
	now := time.Now().UTC()
	err := r.db.WithContext(ctx).
		Where("starts_at <= ? AND ends_at >= ?", now, now).
		Order("starts_at ASC").Find(&sales).Error
	return sales, err
}

func (r *orderRepository) CreateFlashSale(ctx context.Context, sale *models.FlashSale) error {
	return r.db.WithContext(ctx).Create(sale).Error
}

// Support Tickets

func (r *orderRepository) CreateSupportTicket(ctx context.Context, ticket *models.SupportTicket) error {
	return r.db.WithContext(ctx).Create(ticket).Error
}

func (r *orderRepository) GetSupportTicketsByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.SupportTicket, error) {
	if limit <= 0 {
		limit = 20
	}
	var tickets []models.SupportTicket
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("created_at DESC").Limit(limit).Offset(offset).Find(&tickets).Error
	return tickets, err
}

func (r *orderRepository) GetSupportTicketByID(ctx context.Context, id uuid.UUID) (*models.SupportTicket, error) {
	var ticket models.SupportTicket
	err := r.db.WithContext(ctx).First(&ticket, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &ticket, err
}

func (r *orderRepository) GetAllSupportTickets(ctx context.Context, status *string, limit, offset int) ([]models.SupportTicket, error) {
	if limit <= 0 {
		limit = 20
	}
	query := r.db.WithContext(ctx).Model(&models.SupportTicket{})
	if status != nil {
		query = query.Where("status = ?", *status)
	}
	var tickets []models.SupportTicket
	err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&tickets).Error
	return tickets, err
}

func (r *orderRepository) UpdateSupportTicket(ctx context.Context, ticket *models.SupportTicket) error {
	return r.db.WithContext(ctx).Save(ticket).Error
}

// Refund Claims

func (r *orderRepository) CreateRefundClaim(ctx context.Context, claim *RefundClaim) error {
	return r.db.WithContext(ctx).Create(claim).Error
}

func (r *orderRepository) GetRefundClaimByTicketID(ctx context.Context, ticketID uuid.UUID) (*RefundClaim, error) {
	var claim RefundClaim
	err := r.db.WithContext(ctx).Where("support_ticket_id = ?", ticketID).First(&claim).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &claim, err
}

func (r *orderRepository) GetAllRefundClaims(ctx context.Context, status *string, limit, offset int) ([]RefundClaim, error) {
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

// Coupon Usage

func (r *orderRepository) RecordCouponUsage(ctx context.Context, usage *models.CouponUsage) error {
	return r.db.WithContext(ctx).Create(usage).Error
}

func (r *orderRepository) GetCouponUsageCount(ctx context.Context, couponID, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.CouponUsage{}).
		Where("coupon_id = ? AND user_id = ?", couponID, userID).
		Count(&count).Error
	return count, err
}
