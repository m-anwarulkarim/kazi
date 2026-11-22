package order

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/events"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (s *orderService) ProposeSubstitution(ctx context.Context, orderID, callerUserID uuid.UUID, callerRole string, req *ProposeSubstitutionRequest) (*models.OrderSubstitution, error) {
	if req == nil || req.OriginalItemID == uuid.Nil || req.ProposedProductID == uuid.Nil {
		return nil, errors.New("original_item_id and proposed_product_id are required")
	}
	if req.OfferPrice < 0 {
		return nil, errors.New("offer_price cannot be negative")
	}

	order, err := s.repo.FindByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, errors.New("order not found")
	}

	// Verify caller authorization: must be merchant owning the order, or admin
	if !s.CanAccessMerchant(ctx, callerUserID, callerRole, order.MerchantID) {
		return nil, errors.New("forbidden: not authorized to manage this merchant's orders")
	}

	// Must be pending or already negotiating
	if order.Status != StatusPending && order.Status != StatusNegotiating {
		return nil, fmt.Errorf("cannot propose substitution on order with status '%s'", order.Status)
	}

	// Find the original item in the order
	var originalItem *models.OrderItem
	for i := range order.Items {
		if order.Items[i].ID == req.OriginalItemID {
			originalItem = &order.Items[i]
			break
		}
	}
	if originalItem == nil {
		return nil, errors.New("original item not found in this order")
	}

	// Fetch proposed product
	var proposedProduct models.Product
	if err := s.db.WithContext(ctx).Where("id = ? AND merchant_id = ? AND is_available = true", req.ProposedProductID, order.MerchantID).First(&proposedProduct).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("proposed product not found or not available from this store")
		}
		return nil, err
	}

	offerPaisa := ToPaisa(req.OfferPrice)
	discountPaisa := int64(0)
	if proposedProduct.Price > offerPaisa {
		discountPaisa = proposedProduct.Price - offerPaisa
	}

	var merchantNote *string
	if strings.TrimSpace(req.MerchantNote) != "" {
		n := strings.TrimSpace(req.MerchantNote)
		merchantNote = &n
	}

	now := time.Now().UTC()
	expiresAt := now.Add(5 * time.Minute)

	sub := &models.OrderSubstitution{
		ID:                     uuid.New(),
		OrderID:                orderID,
		OriginalItemID:         req.OriginalItemID,
		ProposedProductID:      req.ProposedProductID,
		ProposedProductName:    proposedProduct.Name,
		OriginalPrice:          originalItem.UnitPrice,
		RegularSubstitutePrice: proposedProduct.Price,
		OfferPrice:             offerPaisa,
		DiscountAmount:         discountPaisa,
		MerchantNote:           merchantNote,
		Status:                 SubstitutionPendingCustomer,
		ExpiresAt:              expiresAt,
		CreatedAt:              now,
		UpdatedAt:              now,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Save substitution record
		if err := tx.Create(sub).Error; err != nil {
			return err
		}

		// Update order status to negotiating
		if err := tx.Model(&models.Order{}).Where("id = ?", orderID).Updates(map[string]interface{}{
			"status":     StatusNegotiating,
			"updated_at": now,
		}).Error; err != nil {
			return err
		}

		// Insert order status history
		histNote := fmt.Sprintf("মার্চেন্ট বিকল্প পণ্যের অফার দিয়েছেন: %s (৳%.2f)", proposedProduct.Name, req.OfferPrice)
		history := models.OrderStatusHistory{
			ID:            uuid.New(),
			OrderID:       orderID,
			Status:        StatusNegotiating,
			ChangedBy:     &callerUserID,
			ChangedByRole: strPtr("merchant"),
			Note:          &histNote,
			CreatedAt:     now,
		}
		return tx.Create(&history).Error
	})
	if err != nil {
		return nil, err
	}

	// Populate ProposedProduct for response
	sub.ProposedProduct = &proposedProduct

	// Trigger notifications to customer (in-app + device push)
	if s.notifier != nil && order.UserID != uuid.Nil {
		pushTitle := "মার্চেন্ট একটি দারুণ অফার দিয়েছেন! 🎁"
		pushBody := fmt.Sprintf("আপনার অর্ডারের '%s' এর বদলে লোভনীয় অফারে '%s' (৳%.2f) প্রস্তাব করা হয়েছে। ৫ মিনিটের মধ্যে গ্রহণ করুন!", originalItem.ProductName, proposedProduct.Name, req.OfferPrice)
		s.notifier.Notify(ctx, order.UserID, "order_deal_offer", pushTitle, pushBody, map[string]interface{}{
			"order_id":        orderID.String(),
			"substitution_id": sub.ID.String(),
			"offer_price":     req.OfferPrice,
			"product_name":    proposedProduct.Name,
			"expires_at":      expiresAt.Format(time.RFC3339),
		})
	}

	if s.producer != nil {
		_ = s.producer.Publish(ctx, events.TopicOrderStatusChanged, orderID.String(), events.OrderStatusPayload{
			OrderID:   orderID.String(),
			OldStatus: order.Status,
			NewStatus: StatusNegotiating,
		})
	}

	return sub, nil
}

func (s *orderService) AcceptSubstitution(ctx context.Context, orderID, customerID uuid.UUID, subID uuid.UUID) (*models.Order, error) {
	order, err := s.repo.FindByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, errors.New("order not found")
	}

	// Must belong to the customer
	if order.UserID != customerID {
		return nil, errors.New("forbidden: you do not own this order")
	}

	var sub models.OrderSubstitution
	if err := s.db.WithContext(ctx).Where("id = ? AND order_id = ?", subID, orderID).First(&sub).Error; err != nil {
		return nil, errors.New("substitution proposal not found")
	}

	if sub.Status != SubstitutionPendingCustomer {
		return nil, fmt.Errorf("substitution proposal is already '%s'", sub.Status)
	}

	now := time.Now().UTC()
	if now.After(sub.ExpiresAt) {
		_ = s.db.WithContext(ctx).Model(&sub).Update("status", SubstitutionExpired)
		return nil, errors.New("অফারের মেয়াদ শেষ হয়ে গেছে (Offer has expired)")
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Mark substitution as accepted
		if err := tx.Model(&sub).Updates(map[string]interface{}{
			"status":     SubstitutionAccepted,
			"updated_at": now,
		}).Error; err != nil {
			return err
		}

		// Find and update original item
		var origItem models.OrderItem
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", sub.OriginalItemID).First(&origItem).Error; err != nil {
			return err
		}

		qty := origItem.Quantity
		if qty <= 0 {
			qty = 1
		}
		newTotalPrice := sub.OfferPrice * int64(qty)
		subNote := fmt.Sprintf("মার্চেন্টের স্পেশাল অফার মূল্যে প্রতিস্থাপিত: %s", sub.ProposedProductName)

		if err := tx.Model(&origItem).Updates(map[string]interface{}{
			"product_id":        sub.ProposedProductID,
			"product_name":      sub.ProposedProductName,
			"unit_price":        sub.OfferPrice,
			"total_price":       newTotalPrice,
			"status":            "substituted",
			"substitution_note": subNote,
		}).Error; err != nil {
			return err
		}

		// Recalculate order totals
		var allItems []models.OrderItem
		if err := tx.Where("order_id = ?", orderID).Find(&allItems).Error; err != nil {
			return err
		}

		newSubtotal := int64(0)
		for _, it := range allItems {
			if it.Status != "unavailable" && it.Status != "cancelled" {
				newSubtotal += it.TotalPrice
			}
		}

		oldTotal := order.TotalAmount
		newTotal := newSubtotal + order.DeliveryFee + order.ServiceFee + order.TaxAmount + order.TipAmount - order.DiscountAmount
		if newTotal < 0 {
			newTotal = 0
		}

		orderUpdates := map[string]interface{}{
			"subtotal":     newSubtotal,
			"total_amount": newTotal,
			"status":       StatusConfirmed,
			"confirmed_at": now,
			"updated_at":   now,
		}

		// Check if difference should be refunded to user wallet (for prepaid orders)
		diff := oldTotal - newTotal
		if diff > 0 && order.PaymentStatus == PaymentStatusPaid {
			var wRow struct {
				ID      uuid.UUID `gorm:"column:id"`
				Balance int64     `gorm:"column:balance"`
			}
			if err := tx.Raw(`
				INSERT INTO wallets (id, user_id, balance, currency, is_active, created_at, updated_at)
				VALUES (gen_random_uuid(), ?, ?, 'BDT', true, ?, ?)
				ON CONFLICT (user_id) DO UPDATE
				SET balance = wallets.balance + EXCLUDED.balance, updated_at = EXCLUDED.updated_at
				RETURNING id, balance
			`, order.UserID, diff, now, now).Scan(&wRow).Error; err != nil {
				return err
			}

			desc := fmt.Sprintf("Price difference refund for modified order %s (৳%.2f) credited to KAZI Wallet", order.OrderNumber, FromPaisa(diff))
			if err := tx.Exec(`
				INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
				VALUES (?, ?, 'refund', ?, ?, 'order', ?, ?, ?)
			`, uuid.New(), wRow.ID, diff, wRow.Balance, order.ID, desc, now).Error; err != nil {
				return err
			}
		}

		if err := tx.Model(&models.Order{}).Where("id = ?", orderID).Updates(orderUpdates).Error; err != nil {
			return err
		}

		histNote := fmt.Sprintf("কাস্টমার অফার গ্রহণ করেছেন: %s", sub.ProposedProductName)
		history := models.OrderStatusHistory{
			ID:            uuid.New(),
			OrderID:       orderID,
			Status:        StatusConfirmed,
			ChangedBy:     &customerID,
			ChangedByRole: strPtr("customer"),
			Note:          &histNote,
			CreatedAt:     now,
		}
		return tx.Create(&history).Error
	})
	if err != nil {
		return nil, err
	}

	// Notify merchant that customer accepted deal
	if s.notifier != nil {
		var merchant models.Merchant
		if err := s.db.WithContext(ctx).Select("user_id").First(&merchant, "id = ?", order.MerchantID).Error; err == nil && merchant.UserID != uuid.Nil {
			title := "কাস্টমার অফার গ্রহণ করেছেন! 🍳"
			body := fmt.Sprintf("অর্ডার #%s এর বিকল্প অফার '%s' গৃহীত হয়েছে। রান্না শুরু করুন!", order.OrderNumber, sub.ProposedProductName)
			s.notifier.Notify(ctx, merchant.UserID, "order_deal_accepted", title, body, map[string]interface{}{
				"order_id":        orderID.String(),
				"substitution_id": sub.ID.String(),
			})
		}
	}

	if s.producer != nil {
		_ = s.producer.Publish(ctx, events.TopicOrderStatusChanged, orderID.String(), events.OrderStatusPayload{
			OrderID:   orderID.String(),
			OldStatus: StatusNegotiating,
			NewStatus: StatusConfirmed,
		})
	}

	return s.repo.FindByID(ctx, orderID)
}

func (s *orderService) CustomizeSubstitution(ctx context.Context, orderID, customerID uuid.UUID, req *CustomizeSubstitutionRequest) (*models.OrderSubstitution, error) {
	if req == nil || req.SubstitutionID == uuid.Nil || req.CustomerSelectedProductID == uuid.Nil {
		return nil, errors.New("substitution_id and customer_selected_product_id are required")
	}

	order, err := s.repo.FindByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, errors.New("order not found")
	}
	if order.UserID != customerID {
		return nil, errors.New("forbidden: you do not own this order")
	}

	var sub models.OrderSubstitution
	if err := s.db.WithContext(ctx).Where("id = ? AND order_id = ?", req.SubstitutionID, orderID).First(&sub).Error; err != nil {
		return nil, errors.New("substitution proposal not found")
	}
	if sub.Status != SubstitutionPendingCustomer {
		return nil, fmt.Errorf("substitution is already '%s'", sub.Status)
	}

	var selectedProduct models.Product
	if err := s.db.WithContext(ctx).Where("id = ? AND merchant_id = ? AND is_available = true", req.CustomerSelectedProductID, order.MerchantID).First(&selectedProduct).Error; err != nil {
		return nil, errors.New("chosen product is not available from this store")
	}

	now := time.Now().UTC()
	var custNote *string
	if strings.TrimSpace(req.CustomerNote) != "" {
		n := strings.TrimSpace(req.CustomerNote)
		custNote = &n
	}

	subUpdates := map[string]interface{}{
		"customer_selected_product_id": req.CustomerSelectedProductID,
		"customer_note":               custNote,
		"status":                      SubstitutionCustomerCountered,
		"updated_at":                  now,
	}

	if err := s.db.WithContext(ctx).Model(&sub).Updates(subUpdates).Error; err != nil {
		return nil, err
	}

	// Notify merchant that customer customized alternative
	if s.notifier != nil {
		var merchant models.Merchant
		if err := s.db.WithContext(ctx).Select("user_id").First(&merchant, "id = ?", order.MerchantID).Error; err == nil && merchant.UserID != uuid.Nil {
			title := "কাস্টমার ভিন্ন পণ্য পছন্দ করেছেন 🔄"
			body := fmt.Sprintf("অর্ডার #%s এর জন্য কাস্টমার '%s' চেয়েছেন। অনুগ্রহ করে নিশ্চিত করুন!", order.OrderNumber, selectedProduct.Name)
			s.notifier.Notify(ctx, merchant.UserID, "order_deal_countered", title, body, map[string]interface{}{
				"order_id":        orderID.String(),
				"substitution_id": sub.ID.String(),
				"product_name":    selectedProduct.Name,
			})
		}
	}

	sub.CustomerSelectedProductID = &req.CustomerSelectedProductID
	sub.CustomerSelectedProduct = &selectedProduct
	sub.CustomerNote = custNote
	sub.Status = SubstitutionCustomerCountered

	return &sub, nil
}

func (s *orderService) ConfirmCounterSubstitution(ctx context.Context, orderID, merchantID uuid.UUID, subID uuid.UUID) (*models.Order, error) {
	order, err := s.repo.FindByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, errors.New("order not found")
	}
	if order.MerchantID != merchantID {
		return nil, errors.New("forbidden: not authorized for this store's order")
	}

	var sub models.OrderSubstitution
	if err := s.db.WithContext(ctx).Where("id = ? AND order_id = ?", subID, orderID).First(&sub).Error; err != nil {
		return nil, errors.New("substitution not found")
	}
	if sub.Status != SubstitutionCustomerCountered || sub.CustomerSelectedProductID == nil {
		return nil, errors.New("no pending customer counter-proposal to confirm")
	}

	var product models.Product
	if err := s.db.WithContext(ctx).Where("id = ?", *sub.CustomerSelectedProductID).First(&product).Error; err != nil {
		return nil, errors.New("customer chosen product not found")
	}

	now := time.Now().UTC()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&sub).Updates(map[string]interface{}{
			"status":     SubstitutionAccepted,
			"updated_at": now,
		}).Error; err != nil {
			return err
		}

		var origItem models.OrderItem
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", sub.OriginalItemID).First(&origItem).Error; err != nil {
			return err
		}

		qty := origItem.Quantity
		if qty <= 0 {
			qty = 1
		}
		newTotalPrice := product.Price * int64(qty)
		subNote := fmt.Sprintf("কাস্টমারের পছন্দের বিকল্প পণ্য: %s", product.Name)

		if err := tx.Model(&origItem).Updates(map[string]interface{}{
			"product_id":        product.ID,
			"product_name":      product.Name,
			"unit_price":        product.Price,
			"total_price":       newTotalPrice,
			"status":            "substituted",
			"substitution_note": subNote,
		}).Error; err != nil {
			return err
		}

		var allItems []models.OrderItem
		if err := tx.Where("order_id = ?", orderID).Find(&allItems).Error; err != nil {
			return err
		}

		newSubtotal := int64(0)
		for _, it := range allItems {
			if it.Status != "unavailable" && it.Status != "cancelled" {
				newSubtotal += it.TotalPrice
			}
		}

		oldTotal := order.TotalAmount
		newTotal := newSubtotal + order.DeliveryFee + order.ServiceFee + order.TaxAmount + order.TipAmount - order.DiscountAmount
		if newTotal < 0 {
			newTotal = 0
		}

		diff := oldTotal - newTotal
		if diff > 0 && order.PaymentStatus == PaymentStatusPaid {
			var wRow struct {
				ID      uuid.UUID `gorm:"column:id"`
				Balance int64     `gorm:"column:balance"`
			}
			if err := tx.Raw(`
				INSERT INTO wallets (id, user_id, balance, currency, is_active, created_at, updated_at)
				VALUES (gen_random_uuid(), ?, ?, 'BDT', true, ?, ?)
				ON CONFLICT (user_id) DO UPDATE
				SET balance = wallets.balance + EXCLUDED.balance, updated_at = EXCLUDED.updated_at
				RETURNING id, balance
			`, order.UserID, diff, now, now).Scan(&wRow).Error; err != nil {
				return err
			}

			desc := fmt.Sprintf("Refund difference for order %s (৳%.2f) credited to KAZI Wallet", order.OrderNumber, FromPaisa(diff))
			_ = tx.Exec(`
				INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
				VALUES (?, ?, 'refund', ?, ?, 'order', ?, ?, ?)
			`, uuid.New(), wRow.ID, diff, wRow.Balance, order.ID, desc, now)
		}

		orderUpdates := map[string]interface{}{
			"subtotal":     newSubtotal,
			"total_amount": newTotal,
			"status":       StatusConfirmed,
			"confirmed_at": now,
			"updated_at":   now,
		}

		if err := tx.Model(&models.Order{}).Where("id = ?", orderID).Updates(orderUpdates).Error; err != nil {
			return err
		}

		histNote := fmt.Sprintf("মার্চেন্ট কাস্টমারের কাস্টমাইজেশন নিশ্চিত করেছেন: %s", product.Name)
		history := models.OrderStatusHistory{
			ID:            uuid.New(),
			OrderID:       orderID,
			Status:        StatusConfirmed,
			ChangedBy:     &merchantID,
			ChangedByRole: strPtr("merchant"),
			Note:          &histNote,
			CreatedAt:     now,
		}
		return tx.Create(&history).Error
	})
	if err != nil {
		return nil, err
	}

	if s.notifier != nil && order.UserID != uuid.Nil {
		s.notifier.Notify(ctx, order.UserID, "order_status", "অর্ডার কনফার্ম হয়েছে! 🍳", fmt.Sprintf("আপনার পছন্দের বিকল্প '%s' গ্রহণ করা হয়েছে এবং অর্ডার প্রস্তুত করা হচ্ছে।", product.Name), map[string]interface{}{
			"order_id": orderID.String(),
			"status":   StatusConfirmed,
		})
	}

	if s.producer != nil {
		_ = s.producer.Publish(ctx, events.TopicOrderStatusChanged, orderID.String(), events.OrderStatusPayload{
			OrderID:   orderID.String(),
			OldStatus: StatusNegotiating,
			NewStatus: StatusConfirmed,
		})
	}

	return s.repo.FindByID(ctx, orderID)
}

func (s *orderService) RemoveItemSubstitution(ctx context.Context, orderID, customerID uuid.UUID, subID uuid.UUID) (*models.Order, error) {
	order, err := s.repo.FindByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, errors.New("order not found")
	}
	if order.UserID != customerID {
		return nil, errors.New("forbidden: you do not own this order")
	}

	var sub models.OrderSubstitution
	if err := s.db.WithContext(ctx).Where("id = ? AND order_id = ?", subID, orderID).First(&sub).Error; err != nil {
		return nil, errors.New("substitution proposal not found")
	}

	now := time.Now().UTC()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Mark substitution as rejected
		if err := tx.Model(&sub).Updates(map[string]interface{}{
			"status":     SubstitutionRejected,
			"updated_at": now,
		}).Error; err != nil {
			return err
		}

		// Mark original item as unavailable
		var origItem models.OrderItem
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", sub.OriginalItemID).First(&origItem).Error; err != nil {
			return err
		}

		if err := tx.Model(&origItem).Updates(map[string]interface{}{
			"status":            "unavailable",
			"substitution_note": "কাস্টমার আইটেমটি বাদ দিয়েছেন (Customer skipped item)",
		}).Error; err != nil {
			return err
		}

		// Count remaining active items
		var allItems []models.OrderItem
		if err := tx.Where("order_id = ?", orderID).Find(&allItems).Error; err != nil {
			return err
		}

		remainingActive := 0
		newSubtotal := int64(0)
		for _, it := range allItems {
			if it.Status != "unavailable" && it.Status != "cancelled" {
				remainingActive++
				newSubtotal += it.TotalPrice
			}
		}

		if remainingActive == 0 {
			// Cancel order with 100% refund
			if order.PaymentStatus == PaymentStatusPaid && order.TotalAmount > 0 {
				var wRow struct {
					ID      uuid.UUID `gorm:"column:id"`
					Balance int64     `gorm:"column:balance"`
				}
				if err := tx.Raw(`
					INSERT INTO wallets (id, user_id, balance, currency, is_active, created_at, updated_at)
					VALUES (gen_random_uuid(), ?, ?, 'BDT', true, ?, ?)
					ON CONFLICT (user_id) DO UPDATE
					SET balance = wallets.balance + EXCLUDED.balance, updated_at = EXCLUDED.updated_at
					RETURNING id, balance
				`, order.UserID, order.TotalAmount, now, now).Scan(&wRow).Error; err != nil {
					return err
				}

				desc := fmt.Sprintf("Full refund for cancelled order %s (৳%.2f) credited to KAZI Wallet", order.OrderNumber, FromPaisa(order.TotalAmount))
				_ = tx.Exec(`
					INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
					VALUES (?, ?, 'refund', ?, ?, 'order', ?, ?, ?)
				`, uuid.New(), wRow.ID, order.TotalAmount, wRow.Balance, order.ID, desc, now)
			}

			cancelReason := "অনুপস্থিত পণ্য বাদ দেওয়ার পর কোনো আইটেম অবশিষ্ট নেই (All items unavailable)"
			return tx.Model(&models.Order{}).Where("id = ?", orderID).Updates(map[string]interface{}{
				"status":        StatusCancelled,
				"cancel_reason": cancelReason,
				"cancelled_at":  now,
				"updated_at":    now,
			}).Error
		}

		// Partial removal: refund the removed item value
		refundPaisa := origItem.TotalPrice
		oldTotal := order.TotalAmount
		newTotal := newSubtotal + order.DeliveryFee + order.ServiceFee + order.TaxAmount + order.TipAmount - order.DiscountAmount
		if newTotal < 0 {
			newTotal = 0
		}

		diff := oldTotal - newTotal
		if diff > 0 && order.PaymentStatus == PaymentStatusPaid {
			var wRow struct {
				ID      uuid.UUID `gorm:"column:id"`
				Balance int64     `gorm:"column:balance"`
			}
			if err := tx.Raw(`
				INSERT INTO wallets (id, user_id, balance, currency, is_active, created_at, updated_at)
				VALUES (gen_random_uuid(), ?, ?, 'BDT', true, ?, ?)
				ON CONFLICT (user_id) DO UPDATE
				SET balance = wallets.balance + EXCLUDED.balance, updated_at = EXCLUDED.updated_at
				RETURNING id, balance
			`, order.UserID, refundPaisa, now, now).Scan(&wRow).Error; err != nil {
				return err
			}

			desc := fmt.Sprintf("Item removal refund for order %s (৳%.2f) credited to KAZI Wallet", order.OrderNumber, FromPaisa(refundPaisa))
			_ = tx.Exec(`
				INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
				VALUES (?, ?, 'refund', ?, ?, 'order', ?, ?, ?)
			`, uuid.New(), wRow.ID, refundPaisa, wRow.Balance, order.ID, desc, now)
		}

		orderUpdates := map[string]interface{}{
			"subtotal":     newSubtotal,
			"total_amount": newTotal,
			"status":       StatusConfirmed,
			"confirmed_at": now,
			"updated_at":   now,
		}

		if err := tx.Model(&models.Order{}).Where("id = ?", orderID).Updates(orderUpdates).Error; err != nil {
			return err
		}

		histNote := fmt.Sprintf("কাস্টমার আইটেম বাদ দিয়েছেন: %s (টাকা সমন্বয় করা হয়েছে)", origItem.ProductName)
		history := models.OrderStatusHistory{
			ID:            uuid.New(),
			OrderID:       orderID,
			Status:        StatusConfirmed,
			ChangedBy:     &customerID,
			ChangedByRole: strPtr("customer"),
			Note:          &histNote,
			CreatedAt:     now,
		}
		return tx.Create(&history).Error
	})
	if err != nil {
		return nil, err
	}

	// Notify merchant
	if s.notifier != nil {
		var merchant models.Merchant
		if err := s.db.WithContext(ctx).Select("user_id").First(&merchant, "id = ?", order.MerchantID).Error; err == nil && merchant.UserID != uuid.Nil {
			title := "কাস্টমার আইটেম বাদ দিয়েছেন ❌"
			body := fmt.Sprintf("অর্ডার #%s থেকে অনুপস্থিত পণ্য বাদ দিয়ে বাকি অর্ডার কনফার্ম করা হয়েছে।", order.OrderNumber)
			s.notifier.Notify(ctx, merchant.UserID, "order_item_removed", title, body, map[string]interface{}{
				"order_id": orderID.String(),
			})
		}
	}

	if s.producer != nil {
		_ = s.producer.Publish(ctx, events.TopicOrderStatusChanged, orderID.String(), events.OrderStatusPayload{
			OrderID:   orderID.String(),
			OldStatus: StatusNegotiating,
			NewStatus: StatusConfirmed,
		})
	}

	return s.repo.FindByID(ctx, orderID)
}

func (s *orderService) GetOrderSubstitutions(ctx context.Context, orderID uuid.UUID) ([]models.OrderSubstitution, error) {
	var subs []models.OrderSubstitution
	err := s.db.WithContext(ctx).
		Preload("OriginalItem").
		Preload("ProposedProduct").
		Preload("CustomerSelectedProduct").
		Where("order_id = ?", orderID).
		Order("created_at DESC").
		Find(&subs).Error
	return subs, err
}

func strPtr(s string) *string {
	return &s
}
