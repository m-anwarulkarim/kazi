// service_operations.go implements reviews, campaigns, support tickets, refund claims, cancellations, delivery timing, and address updates.
package order

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/security"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (s *orderService) CreateReview(ctx context.Context, customerID uuid.UUID, req *CreateReviewRequest) (*models.Review, error) {
	if !s.getSettingBool(ctx, "products", "allow_customer_reviews", true) {
		return nil, errors.New("customer reviews are currently disabled")
	}

	order, err := s.repo.FindByID(ctx, req.OrderID)
	if err != nil || order == nil {
		return nil, errors.New("order not found")
	}

	if order.UserID != customerID {
		return nil, errors.New("unauthorized to review this order")
	}

	// products.verified_purchase_only: when on, only delivered orders can be reviewed; when off,
	// any order that was not cancelled/refunded may be (it is then stored as unverified).
	verifiedOnly := s.getSettingBool(ctx, "products", "verified_purchase_only", true)
	if verifiedOnly && order.Status != StatusDelivered {
		return nil, errors.New("only delivered orders can be reviewed")
	}
	if order.Status == StatusCancelled || order.Status == StatusRefunded {
		return nil, errors.New("cancelled or refunded orders cannot be reviewed")
	}

	targetType := "merchant"
	targetID := order.MerchantID
	if req.MerchantID != uuid.Nil && req.MerchantID != order.MerchantID {
		return nil, errors.New("This restaurant does not belong to the order")
	}

	review := &models.Review{
		UserID:     customerID,
		OrderID:    req.OrderID,
		MerchantID: &targetID,
		TargetType: &targetType,
		TargetID:   targetID,
		Rating:     float64(req.StoreRating),
		Comment:    StrPtr(req.Comment),
		IsVerified: order.Status == StatusDelivered,
	}

	if err := s.repo.CreateReview(ctx, review); err != nil {
		return nil, fmt.Errorf("failed to create review: %w", err)
	}

	// A single review form also lets the customer rate the delivery rider â€”
	// stored as its own review row (target_type "driver") so it feeds the
	// same admin moderation list and the rider's own "my reviews" page.
	if req.RiderRating > 0 && order.DriverID != nil {
		driverTargetType := "driver"
		driverReview := &models.Review{
			UserID:     customerID,
			OrderID:    req.OrderID,
			DriverID:   order.DriverID,
			TargetType: &driverTargetType,
			TargetID:   *order.DriverID,
			Rating:     float64(req.RiderRating),
			Comment:    StrPtr(req.Comment),
			IsVerified: order.Status == StatusDelivered,
		}
		if err := s.repo.CreateReview(ctx, driverReview); err != nil && !errors.Is(err, ErrReviewExists) {
			return nil, fmt.Errorf("failed to create rider review: %w", err)
		}
	}

	// Lets the order list flag this order as "already rated" without a
	// separate lookup (orders.rating_customer was previously unused).
	_ = s.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", order.ID).
		Update("rating_customer", float64(req.StoreRating))

	return review, nil
}

func (s *orderService) GetActiveFlashSales(ctx context.Context) ([]models.FlashSale, error) {
	return s.repo.GetActiveFlashSales(ctx)
}

func (s *orderService) GetActiveCampaigns(ctx context.Context) ([]models.Coupon, error) {
	var campaigns []models.Coupon
	now := time.Now()
	err := s.db.WithContext(ctx).
		Where("is_active = ? AND starts_at <= ? AND expires_at >= ?", true, now, now).
		Order("created_at DESC").
		Limit(20).
		Find(&campaigns).Error
	return campaigns, err
}

func (s *orderService) CreateSupportTicket(ctx context.Context, userID uuid.UUID, req *CreateSupportTicketRequest) (*models.SupportTicket, error) {
	ticketNumber := fmt.Sprintf("TKT-%s-%s", time.Now().Format("060102"), security.GenerateCryptoNumber(6))
	ticket := &models.SupportTicket{
		TicketNumber: ticketNumber,
		UserID:       userID,
		OrderID:      req.OrderID,
		Subject:      StrPtr(req.Subject),
		Description:  StrPtr(req.Description),
		Status:       TicketStatusOpen,
		Priority:     "normal",
	}
	if req.Category != "" {
		ticket.Category = &req.Category
	}
	if err := s.repo.CreateSupportTicket(ctx, ticket); err != nil {
		return nil, fmt.Errorf("failed to create support ticket: %w", err)
	}
	return ticket, nil
}

func (s *orderService) GetCustomerTickets(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.SupportTicket, error) {
	return s.repo.GetSupportTicketsByUser(ctx, userID, limit, offset)
}

func (s *orderService) GetTicketByID(ctx context.Context, id uuid.UUID) (*models.SupportTicket, error) {
	return s.repo.GetSupportTicketByID(ctx, id)
}

func (s *orderService) GetAllTickets(ctx context.Context, status *string, limit, offset int) ([]models.SupportTicket, error) {
	return s.repo.GetAllSupportTickets(ctx, status, limit, offset)
}

func (s *orderService) UpdateTicket(ctx context.Context, id uuid.UUID, req *UpdateSupportTicketRequest) (*models.SupportTicket, error) {
	ticket, err := s.repo.GetSupportTicketByID(ctx, id)
	if err != nil || ticket == nil {
		return nil, errors.New("ticket not found")
	}
	if req.Status != "" {
		ticket.Status = req.Status
	}
	if req.AssignedTo != nil {
		ticket.AssignedTo = req.AssignedTo
	}
	if req.Priority != "" {
		ticket.Priority = req.Priority
	}
	if err := s.repo.UpdateSupportTicket(ctx, ticket); err != nil {
		return nil, fmt.Errorf("failed to update ticket: %w", err)
	}
	return ticket, nil
}

func (s *orderService) CreateRefundClaim(ctx context.Context, userID uuid.UUID, req *CreateRefundClaimRequest) (*RefundClaim, error) {
	ticket, err := s.repo.GetSupportTicketByID(ctx, req.SupportTicketID)
	if err != nil || ticket == nil {
		return nil, errors.New("support ticket not found")
	}
	if ticket.UserID != userID {
		return nil, errors.New("unauthorized to create refund for this ticket")
	}

	claim := &RefundClaim{
		SupportTicketID: req.SupportTicketID,
		OrderID:         req.OrderID,
		UserID:          userID,
		RequestedAmount: ToPaisa(req.RequestedAmount),
		Reason:          StrPtr(req.Reason),
		Status:          RefundStatusPending,
	}
	if err := s.repo.CreateRefundClaim(ctx, claim); err != nil {
		return nil, fmt.Errorf("failed to create refund claim: %w", err)
	}
	return claim, nil
}

func (s *orderService) GetRefundClaims(ctx context.Context, status *string, limit, offset int) ([]RefundClaim, error) {
	return s.repo.GetAllRefundClaims(ctx, status, limit, offset)
}

// checkClaimStatusChange keeps this path from moving money state: approving credits the wallet and
// must go through the admin review (PUT /admin/refund-claims/{id}/review), which does both together.
func checkClaimStatusChange(current, next string) error {
	if next != "rejected" {
		return errors.New("approve refunds from the admin refund review, which also credits the money")
	}
	if current != "pending" {
		return errors.New("this refund claim has already been processed")
	}
	return nil
}

func (s *orderService) UpdateRefundClaim(ctx context.Context, id uuid.UUID, req *UpdateRefundClaimRequest, approvedByID uuid.UUID) (*RefundClaim, error) {
	var claim RefundClaim
	if err := s.db.WithContext(ctx).First(&claim, "id = ?", id).Error; err != nil {
		return nil, errors.New("refund claim not found")
	}
	if err := checkClaimStatusChange(claim.Status, req.Status); err != nil {
		return nil, err
	}

	claim.Status = req.Status
	claim.ApprovedByID = &approvedByID

	if err := s.repo.UpdateRefundClaim(ctx, &claim); err != nil {
		return nil, fmt.Errorf("failed to update refund claim: %w", err)
	}
	return &claim, nil
}

func (s *orderService) CancelOrder(ctx context.Context, orderID, userID uuid.UUID, role, reason string) error {
	orderRecord, err := s.repo.FindByID(ctx, orderID)
	if err != nil || orderRecord == nil {
		return errors.New("order not found")
	}
	callerRole := strings.ToLower(strings.TrimSpace(role))
	callerIsAdmin := callerRole == "admin" || callerRole == "super_admin"
	callerIsOrderMerchant := callerRole == "merchant" && s.CanAccessMerchant(ctx, userID, role, orderRecord.MerchantID)
	callerIsAssignedRider := false
	if orderRecord.DriverID != nil && *orderRecord.DriverID != uuid.Nil && s.db != nil {
		var drv struct {
			ID uuid.UUID `gorm:"column:id"`
		}
		if err := s.db.WithContext(ctx).Table("drivers").Select("id").Where("user_id = ? AND deleted_at IS NULL", userID).Take(&drv).Error; err == nil {
			if drv.ID == *orderRecord.DriverID {
				callerIsAssignedRider = true
			}
		}
	}

	if !callerIsAdmin && !callerIsOrderMerchant && !callerIsAssignedRider && orderRecord.UserID != userID {
		return errors.New("unauthorized to cancel this order")
	}

	isStaffOrRider := callerIsAdmin || callerIsOrderMerchant || callerIsAssignedRider
	if !isStaffOrRider {
		// Once a rider has accepted/been assigned to this order, customer can no longer cancel directly.
		// Customer should call the rider or contact support; rider or admin can cancel it.
		if orderRecord.DriverID != nil && *orderRecord.DriverID != uuid.Nil {
			return &TransitionError{From: orderRecord.Status, To: StatusCancelled,
				Msg: "Rider is already confirmed for this order. Please call your rider or contact support to request cancellation."}
		}
		switch orderRecord.Status {
		case "pending", "placed", "confirmed", "PLACED":
			// allowed
		default:
			return fmt.Errorf("order cannot be cancelled once status is %s", orderRecord.Status)
		}
		// order-settings.customer_cancel_window_min: once a merchant has accepted the order, a customer
		// may only cancel within this many minutes of placing it. Pending orders stay freely cancellable.
		if orderRecord.Status != StatusPending && orderRecord.Status != "placed" && orderRecord.Status != "PLACED" {
			window := s.getSettingInt64(ctx, "order-settings", "customer_cancel_window_min", 5)
			if window >= 0 && time.Since(orderRecord.CreatedAt) > time.Duration(window)*time.Minute {
				return fmt.Errorf("the %d-minute free cancellation window has passed, please contact support", window)
			}
		}
	} else {
		// Admin, assigned rider, or merchant can cancel any active non-terminal order
		switch orderRecord.Status {
		case StatusDelivered, StatusCancelled, StatusRefunded:
			return fmt.Errorf("order cannot be cancelled once status is %s", orderRecord.Status)
		}
	}

	now := time.Now().UTC()
	if reason == "" {
		if callerIsAssignedRider {
			reason = "Cancelled by rider (customer requested)"
		} else if callerIsAdmin {
			reason = "Cancelled by admin"
		} else {
			reason = "Cancelled by customer"
		}
	}
	cancelledBy := role
	if callerIsAssignedRider && !callerIsAdmin {
		cancelledBy = "rider"
	} else if cancelledBy == "" {
		cancelledBy = "customer"
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(
			`UPDATE orders SET status = 'cancelled', cancelled_at = ?, cancel_reason = ?, cancelled_by = ?, updated_at = ?
			 WHERE id = ? AND status NOT IN ('delivered', 'cancelled', 'refunded')`,
			now, reason, cancelledBy, now, orderID,
		)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return &TransitionError{From: orderRecord.Status, To: StatusCancelled,
				Msg: "The order status just changed and it can no longer be cancelled"}
		}
		return refundWalletForOrder(tx, orderID)
	}); err != nil {
		return err
	}

	// Restore tracked stock for cancelled order items
	var items []models.OrderItem
	if err := s.db.WithContext(ctx).Where("order_id = ?", orderID).Find(&items).Error; err == nil && len(items) > 0 {
		s.adjustTrackedStockForOrder(ctx, orderRecord.MerchantID, orderRecord.OrderNumber, items, false)
	}
	return nil
}

// adjustTrackedStockForOrder atomically decrements (deduct=true) or restores (deduct=false)
// products with track_stock = true and records merchant_stock_logs entries.
func (s *orderService) adjustTrackedStockForOrder(ctx context.Context, merchantID uuid.UUID, orderNumber string, items []models.OrderItem, deduct bool) {
	if s.db == nil || merchantID == uuid.Nil || len(items) == 0 {
		return
	}
	for _, it := range items {
		if it.ProductID == uuid.Nil || it.Quantity <= 0 {
			continue
		}
		pid := it.ProductID
		delta := it.Quantity
		reason := "return"
		note := fmt.Sprintf("Restored from cancelled order #%s", orderNumber)
		if deduct {
			delta = -it.Quantity
			reason = "order"
			note = fmt.Sprintf("Customer order #%s", orderNumber)
		}

		if it.VariantID != nil && *it.VariantID != uuid.Nil {
			_ = s.db.WithContext(ctx).Exec(`
				UPDATE product_sku_variants
				SET stock_quantity = GREATEST(0, stock_quantity + ?),
				    is_available = CASE WHEN GREATEST(0, stock_quantity + ?) <= 0 THEN false ELSE true END,
				    updated_at = NOW()
				WHERE id = ? AND product_id = ?`,
				delta, delta, *it.VariantID, pid,
			)
		}

		res := s.db.WithContext(ctx).Exec(`
			UPDATE products
			SET stock_quantity = GREATEST(0, COALESCE(stock_quantity, 0) + ?),
			    is_available = CASE
			        WHEN GREATEST(0, COALESCE(stock_quantity, 0) + ?) <= 0 THEN false
			        ELSE true
			    END,
			    updated_at = NOW()
			WHERE id = ? AND merchant_id = ? AND track_stock = true AND deleted_at IS NULL`,
			delta, delta, pid, merchantID,
		)
		if res.Error == nil && res.RowsAffected > 0 {
			_ = s.db.WithContext(ctx).Exec(`
				INSERT INTO merchant_stock_logs (id, product_id, merchant_id, change_qty, reason, reference_id, notes, created_at)
				VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, NOW())`,
				pid, merchantID, delta, reason, orderNumber, note,
			)
		}
	}
}

func (s *orderService) AddTip(ctx context.Context, orderID, userID uuid.UUID, tipAmount float64) (*models.Order, error) {
	if math.IsNaN(tipAmount) || math.IsInf(tipAmount, 0) {
		return nil, errors.New("tip amount is invalid")
	}
	tipPaisa := ToPaisa(tipAmount)
	if tipPaisa <= 0 {
		return nil, errors.New("tip must be positive")
	}

	const maxCumulativeTipMinor int64 = 500000 // cap post-order cumulative tips

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var o models.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&o, "id = ?", orderID).Error; err != nil {
			return errors.New("order not found")
		}
		if o.UserID != userID {
			return errors.New("unauthorized to tip on this order")
		}
		if o.Status == StatusCancelled || o.Status == StatusRefunded {
			return errors.New("cannot add tip to a cancelled or refunded order")
		}
		if o.TipAmount+tipPaisa > maxCumulativeTipMinor {
			return errors.New("tip exceeds maximum allowed amount for this order")
		}

		// Atomically debit the customer's wallet so tips are always backed by settled funds.
		var w models.Wallet
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ?", userID).First(&w).Error; err != nil {
			return errors.New("wallet required to add a post-order tip")
		}
		if w.Balance < tipPaisa {
			return &InsufficientWalletError{Needed: tipPaisa, Balance: w.Balance}
		}
		newBalance := w.Balance - tipPaisa
		now := time.Now().UTC()
		res := tx.Model(&models.Wallet{}).Where("id = ? AND balance >= ?", w.ID, tipPaisa).
			Updates(map[string]interface{}{"balance": gorm.Expr("balance - ?", tipPaisa), "updated_at": now})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return &InsufficientWalletError{Needed: tipPaisa, Balance: w.Balance}
		}

		refType := "order_tip"
		refID := o.ID
		desc := fmt.Sprintf("Rider tip for order %s", o.OrderNumber)
		if err := tx.Create(&models.WalletTransaction{
			ID:            uuid.New(),
			WalletID:      w.ID,
			Type:          models.WalletTxDebit,
			Amount:        tipPaisa,
			BalanceAfter:  newBalance,
			ReferenceType: &refType,
			ReferenceID:   &refID,
			Description:   &desc,
			CreatedAt:     now,
		}).Error; err != nil {
			return err
		}

		return tx.Exec(
			`UPDATE orders SET tip_amount = tip_amount + ?, total_amount = total_amount + ?, updated_at = ? WHERE id = ?`,
			tipPaisa, tipPaisa, now, orderID,
		).Error
	})
	if err != nil {
		return nil, err
	}
	return s.repo.FindByID(ctx, orderID)
}

func (s *orderService) UploadDeliveryPhoto(ctx context.Context, orderID, callerUserID uuid.UUID, callerRole, photoURL string) error {
	var o struct {
		ID       uuid.UUID  `gorm:"column:id"`
		DriverID *uuid.UUID `gorm:"column:driver_id"`
	}
	if err := s.db.WithContext(ctx).Table("orders").Select("id, driver_id").Where("id = ?", orderID).Take(&o).Error; err != nil {
		return errors.New("order not found")
	}

	role := strings.ToLower(strings.TrimSpace(callerRole))
	if role != "admin" && role != "super_admin" {
		var drv struct {
			ID uuid.UUID `gorm:"column:id"`
		}
		if err := s.db.WithContext(ctx).Table("drivers").Select("id").Where("user_id = ? AND deleted_at IS NULL", callerUserID).Take(&drv).Error; err != nil || o.DriverID == nil || *o.DriverID != drv.ID {
			return errors.New("unauthorized: only the assigned rider or admin can upload delivery proof")
		}
	}

	now := time.Now().UTC()
	return s.db.WithContext(ctx).Exec(
		`UPDATE orders SET delivery_photo_url = ?, updated_at = ? WHERE id = ?`,
		photoURL, now, orderID,
	).Error
}

func (s *orderService) GetReorderPayload(ctx context.Context, orderID, userID uuid.UUID) (*OrderResponse, error) {
	orderRecord, err := s.repo.FindByID(ctx, orderID)
	if err != nil || orderRecord == nil {
		return nil, errors.New("order not found")
	}
	if orderRecord.UserID != userID {
		return nil, errors.New("unauthorized to reorder this order")
	}
	return ToOrderResponse(orderRecord), nil
}

func (s *orderService) AutoCancelStalePendingOrders(ctx context.Context) (int, error) {
	if s.db == nil {
		return 0, errors.New("database not configured")
	}
	// order-settings.auto_cancel_minutes: a value <= 0 disables auto-cancellation.
	minutes := s.getSettingInt64(ctx, "order-settings", "auto_cancel_minutes", 15)
	if minutes <= 0 {
		return 0, nil
	}
	now := time.Now().UTC()
	cutoff := now.Add(-time.Duration(minutes) * time.Minute)

	// Scheduled orders are timed from their scheduled slot, not from when they were placed.
	var stale []models.Order
	if err := s.db.WithContext(ctx).
		Where("status = ? AND COALESCE(scheduled_at, created_at) < ?", StatusPending, cutoff).
		Order("created_at ASC").Limit(200).
		Find(&stale).Error; err != nil {
		return 0, err
	}

	reason := fmt.Sprintf("Auto-cancelled: merchant did not respond within %d minutes", minutes)
	cancelled := 0
	for _, o := range stale {
		// Re-check status in the UPDATE so a merchant accepting at the same moment wins the race.
		var rows int64
		txErr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			res := tx.Exec(
				`UPDATE orders SET status = 'cancelled', cancelled_at = ?, cancel_reason = ?, cancelled_by = ?, updated_at = ? WHERE id = ? AND status = ?`,
				now, reason, "system", now, o.ID, StatusPending,
			)
			if res.Error != nil {
				return res.Error
			}
			rows = res.RowsAffected
			if rows == 0 {
				return nil
			}
			return refundWalletForOrder(tx, o.ID)
		})
		if txErr != nil || rows == 0 {
			continue
		}
		cancelled++

		var items []models.OrderItem
		if err := s.db.WithContext(ctx).Where("order_id = ?", o.ID).Find(&items).Error; err == nil && len(items) > 0 {
			s.adjustTrackedStockForOrder(ctx, o.MerchantID, o.OrderNumber, items, false)
		}
		if s.producer != nil {
			_ = s.producer.Publish(ctx, events.TopicOrderStatusChanged, o.ID.String(), events.OrderStatusPayload{
				OrderID:   o.ID.String(),
				OldStatus: StatusPending,
				NewStatus: StatusCancelled,
			})
		}
	}
	return cancelled, nil
}

// AwardDeliveryLoyaltyPoints credits reward points for a delivered order using the admin-configured
// earn rate (reward-points.points_per_100_bdt). It is idempotent per order and a no-op until a
// loyalty service has been attached via SetLoyaltyService.
func (s *orderService) AwardDeliveryLoyaltyPoints(ctx context.Context, orderID uuid.UUID) error {
	if s.loyalty == nil || s.db == nil {
		return nil
	}
	o, err := s.repo.FindByID(ctx, orderID)
	if err != nil || o == nil {
		return errors.New("order not found")
	}
	if o.Status != StatusDelivered {
		return nil
	}
	per100 := s.getSettingInt64(ctx, "reward-points", "points_per_100_bdt", 10)
	if per100 <= 0 {
		return nil
	}
	points := int(o.TotalAmount * per100 / 10000) // total is in paisa: à§³100 == 10000 paisa
	if points <= 0 {
		return nil
	}

	var already int64
	if err := s.db.WithContext(ctx).Raw(
		`SELECT COUNT(*)::bigint FROM loyalty_transactions WHERE reference_id = ? AND type = 'earn'`, o.ID,
	).Scan(&already).Error; err != nil {
		return err
	}
	if already > 0 {
		return nil
	}
	return s.loyalty.EarnPoints(ctx, o.UserID, points, "order_delivered", &o.ID)
}

// â”€â”€â”€ Delivery Time Control â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€

func (s *orderService) UpdateDeliveryTime(ctx context.Context, orderID, actorID uuid.UUID, actorRole string, req *UpdateDeliveryTimeRequest) (*models.OrderTimeExtension, error) {
	var o models.Order
	if err := s.db.WithContext(ctx).Where("id = ?", orderID).First(&o).Error; err != nil {
		return nil, fmt.Errorf("order not found: %w", err)
	}

	// Only allow changes on active orders
	if o.Status == "delivered" || o.Status == "cancelled" {
		return nil, errors.New("cannot change delivery time for completed or cancelled orders")
	}

	prevETA := 0
	if o.EstimatedDeliveryTime != nil {
		prevETA = *o.EstimatedDeliveryTime
	}
	newETA := prevETA + req.ExtraMinutes

	status := "rider_update"
	var driverID *uuid.UUID
	var adminID *uuid.UUID
	var adminNotes *string

	if actorRole == "admin" || actorRole == "super_admin" {
		status = "admin_override"
		adminID = &actorID
		if req.AdminNotes != "" {
			adminNotes = &req.AdminNotes
		}
	} else {
		driverID = &actorID
	}

	ext := models.OrderTimeExtension{
		ID:                 uuid.New(),
		OrderID:            orderID,
		DriverID:           driverID,
		ExtraMinutes:       req.ExtraMinutes,
		Reason:             req.Reason,
		Status:             status,
		PreviousETAMinutes: &prevETA,
		NewETAMinutes:      &newETA,
		AdminID:            adminID,
		AdminNotes:         adminNotes,
	}

	if err := s.db.WithContext(ctx).Create(&ext).Error; err != nil {
		return nil, fmt.Errorf("failed to create time extension: %w", err)
	}

	// Update the order's ETA fields
	totalExtended := 0
	if o.ETAExtendedMinutes != nil {
		totalExtended = *o.ETAExtendedMinutes
	}
	totalExtended += req.ExtraMinutes

	updates := map[string]interface{}{
		"eta_extended_minutes": totalExtended,
		"eta_extension_reason": req.Reason,
	}
	if status == "admin_override" {
		overrideTime := time.Now().Add(time.Duration(newETA) * time.Minute)
		updates["admin_eta_override"] = overrideTime
	}

	if err := s.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", orderID).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("failed to update order ETA: %w", err)
	}

	// Notify customer about ETA change
	if s.notifier != nil {
		etaText := fmt.Sprintf("à¦¡à§‡à¦²à¦¿à¦­à¦¾à¦°à¦¿ à¦¸à¦®à¦¯à¦¼ %d à¦®à¦¿à¦¨à¦¿à¦Ÿ à¦¬à¦¾à¦¡à¦¼à¦¾à¦¨à§‹ à¦¹à¦¯à¦¼à§‡à¦›à§‡à¥¤ à¦•à¦¾à¦°à¦£: %s / Delivery time extended by %d minutes. Reason: %s", req.ExtraMinutes, req.Reason, req.ExtraMinutes, req.Reason)
		s.notifier.Notify(ctx, o.UserID, "order_eta_updated", "à¦¡à§‡à¦²à¦¿à¦­à¦¾à¦°à¦¿ à¦¸à¦®à¦¯à¦¼ à¦†à¦ªà¦¡à§‡à¦Ÿ", etaText, map[string]interface{}{
			"order_id":      orderID.String(),
			"extra_minutes": req.ExtraMinutes,
			"reason":        req.Reason,
			"new_eta":       newETA,
		})
	}

	return &ext, nil
}

func (s *orderService) GetDeliveryTimeLogs(ctx context.Context, orderID uuid.UUID) ([]models.OrderTimeExtension, error) {
	var logs []models.OrderTimeExtension
	if err := s.db.WithContext(ctx).Where("order_id = ?", orderID).Order("created_at DESC").Find(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}

func (s *orderService) UpdateMerchantDeliveryTime(ctx context.Context, merchantID uuid.UUID, req *MerchantDeliveryTimeRequest) error {
	updates := map[string]interface{}{}
	if req.ManualDeliveryTimeMin != nil {
		updates["manual_delivery_time_min"] = *req.ManualDeliveryTimeMin
	}
	if req.ManualDeliveryTimeMax != nil {
		updates["manual_delivery_time_max"] = *req.ManualDeliveryTimeMax
	}
	if len(updates) == 0 {
		return errors.New("no delivery time values provided")
	}
	return s.db.WithContext(ctx).Model(&models.Merchant{}).Where("id = ?", merchantID).Updates(updates).Error
}

// UpdateDropoffMode lets the order owner (or an admin) switch dropoff preference while the order is active.
func (s *orderService) UpdateDropoffMode(ctx context.Context, orderID, callerUserID uuid.UUID, callerRole, mode string) (string, error) {
	raw := strings.ToLower(strings.TrimSpace(mode))
	switch raw {
	case DropoffMeetAtDoor, DropoffMeetOutside, DropoffLeaveAtDoor:
	default:
		return "", errors.New("invalid dropoff_mode: must be meet_at_door, meet_outside, or leave_at_door")
	}

	o, err := s.repo.FindByID(ctx, orderID)
	if err != nil || o == nil {
		return "", errors.New("order not found")
	}
	role := strings.ToLower(strings.TrimSpace(callerRole))
	if role != "admin" && role != "super_admin" && o.UserID != callerUserID {
		return "", errors.New("unauthorized: you cannot update this order")
	}
	switch o.Status {
	case StatusDelivered, StatusCancelled, StatusRefunded:
		return "", errors.New("dropoff mode cannot be changed after order completion or cancellation")
	}

	if err := s.db.WithContext(ctx).Exec(
		`UPDATE orders SET dropoff_mode = ?, updated_at = ? WHERE id = ?`,
		raw, time.Now().UTC(), orderID,
	).Error; err != nil {
		return "", err
	}
	return raw, nil
}

// normalizeDropoffMode validates and returns a known dropoff mode; defaults to meet_at_door.
func normalizeDropoffMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case DropoffMeetAtDoor:
		return DropoffMeetAtDoor
	case DropoffMeetOutside:
		return DropoffMeetOutside
	case DropoffLeaveAtDoor:
		return DropoffLeaveAtDoor
	default:
		return DropoffMeetAtDoor
	}
}

// ChangeAddress updates the delivery address, coordinates, fee, total, and ETA for an active delivery order.
func (s *orderService) ChangeAddress(ctx context.Context, orderID, callerUserID uuid.UUID, callerRole string, req ChangeAddressRequest) (*ChangeAddressResponse, error) {
	if !req.PinConfirmed {
		return nil, errors.New("pin_confirmed must be true to change delivery address")
	}
	newAddr := strings.TrimSpace(req.NewAddress)
	if newAddr == "" {
		return nil, errors.New("new_address is required")
	}
	if req.NewLat < -90 || req.NewLat > 90 || req.NewLng < -180 || req.NewLng > 180 {
		return nil, errors.New("invalid coordinates")
	}

	o, err := s.repo.FindByID(ctx, orderID)
	if err != nil || o == nil {
		return nil, errors.New("order not found")
	}
	role := strings.ToLower(strings.TrimSpace(callerRole))
	if role != "admin" && role != "super_admin" && o.UserID != callerUserID {
		return nil, errors.New("unauthorized: you cannot update this order")
	}
	switch o.Status {
	case StatusDelivered, StatusCancelled, StatusRefunded:
		return nil, errors.New("delivery address cannot be changed after order completion or cancellation")
	}
	if o.OrderType != "" && o.OrderType != OrderTypeDelivery {
		return nil, errors.New("delivery address can only be changed for delivery orders")
	}

	var distanceDeltaKm float64
	if o.DeliveryLocation != nil && (o.DeliveryLocation.Lat != 0 || o.DeliveryLocation.Lng != 0) {
		distanceDeltaKm = haversineKm(o.DeliveryLocation.Lat, o.DeliveryLocation.Lng, req.NewLat, req.NewLng)
	}

	extraMinutes := 0
	var extraChargePaisa int64
	if distanceDeltaKm >= 0.05 {
		extraMinutes = int(math.Ceil(distanceDeltaKm * 3.0))
		// 15 BDT/km (1500 paisa/km) + 2 BDT/min (200 paisa/min)
		extraChargePaisa = int64(math.Round(distanceDeltaKm*1500)) + int64(extraMinutes)*200
	}

	prevETA := 30
	if o.EstimatedDeliveryTime != nil && *o.EstimatedDeliveryTime > 0 {
		prevETA = *o.EstimatedDeliveryTime
	}
	newETA := prevETA + extraMinutes
	newDeliveryFee := o.DeliveryFee + extraChargePaisa
	newTotalAmount := o.TotalAmount + extraChargePaisa

	now := time.Now().UTC()
	updates := map[string]interface{}{
		"delivery_address":        newAddr,
		"delivery_location":       models.NewGeoPoint(req.NewLat, req.NewLng),
		"delivery_fee":            newDeliveryFee,
		"total_amount":            newTotalAmount,
		"estimated_delivery_time": newETA,
		"updated_at":              now,
	}
	if err := s.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", orderID).Updates(updates).Error; err != nil {
		return nil, err
	}

	if s.notifier != nil {
		payload := map[string]interface{}{
			"order_id":      o.ID.String(),
			"order_number":  o.OrderNumber,
			"new_address":   newAddr,
			"new_lat":       req.NewLat,
			"new_lng":       req.NewLng,
			"extra_minutes": extraMinutes,
		}
		if o.DriverID != nil && *o.DriverID != uuid.Nil {
			s.notifier.Notify(ctx, *o.DriverID, "order_address_changed", "Delivery Address Updated",
				fmt.Sprintf("Order #%s dropoff changed to %s (ETA +%d min)", o.OrderNumber, newAddr, extraMinutes), payload)
		}
		if o.MerchantID != uuid.Nil {
			s.notifier.Notify(ctx, o.MerchantID, "order_address_changed", "Delivery Address Updated",
				fmt.Sprintf("Order #%s delivery address updated to %s", o.OrderNumber, newAddr), payload)
		}
	}

	minEta := newETA - 2
	if minEta < 1 {
		minEta = 1
	}
	maxEta := newETA + 5

	return &ChangeAddressResponse{
		OrderID:              o.ID.String(),
		NewAddress:           newAddr,
		NewLat:               req.NewLat,
		NewLng:               req.NewLng,
		DistanceDeltaKm:      math.Round(distanceDeltaKm*100) / 100,
		ExtraCharge:          FromPaisa(extraChargePaisa),
		ExtraMinutes:         extraMinutes,
		NewDeliveryFee:       FromPaisa(newDeliveryFee),
		NewTotalAmount:       FromPaisa(newTotalAmount),
		NewEstimatedMinutes:  newETA,
		EstimatedDeliveryMin: &minEta,
		EstimatedDeliveryMax: &maxEta,
	}, nil
}

func haversineKm(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKm = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusKm * c
}
