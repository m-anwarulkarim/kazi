package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *adminRepo) UpdateOrderStatus(ctx context.Context, id uuid.UUID, status, cancelReason, note string, changedBy *uuid.UUID, changedByRole string) (string, error) {
	normalized, err := NormalizeOrderStatus(status)
	if err != nil {
		return "", err
	}

	now := time.Now()
	updates := map[string]interface{}{
		"status":     normalized,
		"updated_at": now,
	}

	cleanReason := strings.TrimSpace(cancelReason)
	cleanNote := strings.TrimSpace(note)

	switch normalized {
	case "confirmed":
		updates["confirmed_at"] = now
	case "preparing":
		updates["preparing_at"] = now
	case "ready":
		updates["ready_at"] = now
	case "picked_up":
		updates["picked_up_at"] = now
	case "delivered":
		updates["delivered_at"] = now
	case "cancelled":
		updates["cancelled_at"] = now
		updates["cancelled_by"] = "admin"
		reason := cleanReason
		if reason == "" {
			reason = cleanNote
		}
		if reason != "" {
			updates["cancel_reason"] = reason
		}
	}

	role := strings.ToLower(strings.TrimSpace(changedByRole))
	if role == "" {
		role = "admin"
	}
	if len(role) > 20 {
		role = role[:20]
	}

	historyNote := cleanNote
	if historyNote == "" && cleanReason != "" {
		historyNote = cleanReason
	}
	if historyNote == "" {
		historyNote = fmt.Sprintf("Status updated to %s by admin", normalized)
	}

	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.Order{}).
			Where("id = ?", id).
			Updates(updates)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		hist := models.OrderStatusHistory{
			ID:            uuid.New(),
			OrderID:       id,
			Status:        normalized,
			ChangedBy:     changedBy,
			ChangedByRole: &role,
			Note:          &historyNote,
			CreatedAt:     now,
		}
		return tx.Create(&hist).Error
	})
	if err != nil {
		return "", err
	}
	if normalized == "delivered" {
		r.recordOrderCommissionLedger(ctx, id)
	}
	return normalized, nil
}

func (r *adminRepo) RecordOrderCommission(ctx context.Context, orderID uuid.UUID) {
	r.recordOrderCommissionLedger(ctx, orderID)
}

func (r *adminRepo) UpdatePaymentStatus(ctx context.Context, id uuid.UUID, paymentStatus, note string, changedBy *uuid.UUID, changedByRole string) (string, error) {
	normalized, err := NormalizePaymentStatus(paymentStatus)
	if err != nil {
		return "", err
	}

	now := time.Now()
	role := strings.ToLower(strings.TrimSpace(changedByRole))
	if role == "" {
		role = "admin"
	}
	if len(role) > 20 {
		role = role[:20]
	}

	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ord models.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, user_id, total_amount, payment_method, order_number, status, payment_status").
			First(&ord, "id = ?", id).Error; err != nil {
			return err
		}

		if ord.PaymentStatus == "refunded" {
			return errors.New("cannot change payment status of an already refunded order")
		}

		if ord.Status == "cancelled" && normalized == "paid" {
			return errors.New("cannot mark a cancelled order as paid")
		}

		orderUpdates := map[string]interface{}{
			"payment_status": normalized,
			"updated_at":     now,
		}

		// Sync lifecycle status if refunding
		if normalized == "refunded" && ord.Status != "cancelled" && ord.Status != "refunded" {
			orderUpdates["status"] = "refunded"
		}

		if err := tx.Model(&models.Order{}).
			Where("id = ?", id).
			Updates(orderUpdates).Error; err != nil {
			return err
		}

		// Wallet refund and finance reversal if transitioning to refunded
		if normalized == "refunded" && ord.PaymentStatus == "paid" {
			if ord.Status == "delivered" {
				if _, err := finance.ReverseOrderSettlement(ctx, tx, id, "order payment marked refunded by admin"); err != nil {
					return fmt.Errorf("failed to reverse order settlement: %w", err)
				}
			}
			if ord.TotalAmount > 0 {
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
				`, ord.UserID, ord.TotalAmount, now, now).Scan(&wRow).Error; err != nil {
					return err
				}

				pm := "ONLINE"
				if ord.PaymentMethod != nil && *ord.PaymentMethod != "" {
					pm = strings.ToUpper(*ord.PaymentMethod)
				}
				desc := fmt.Sprintf("Refund for order %s (%s) credited to KAZI Wallet", ord.OrderNumber, pm)
				refType := "order"
				refID := ord.ID
				if err := tx.Exec(`
					INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
					VALUES (?, ?, 'refund', ?, ?, ?, ?, ?, ?)
				`, uuid.New(), wRow.ID, ord.TotalAmount, wRow.Balance, refType, refID, desc, now).Error; err != nil {
					return err
				}

				metaUpdates := map[string]interface{}{
					"refund_method": "wallet",
					"refunded_at":   now.Format(time.RFC3339),
				}
				metaJSON, _ := json.Marshal(metaUpdates)
				_ = tx.Model(&models.Order{}).Where("id = ?", id).
					Update("metadata", gorm.Expr("COALESCE(metadata, '{}'::jsonb) || ?::jsonb", string(metaJSON))).Error
			}
		}

		historyNote := fmt.Sprintf("Payment status changed from '%s' to '%s'", ord.PaymentStatus, normalized)
		if cleanNote := strings.TrimSpace(note); cleanNote != "" {
			historyNote = historyNote + " — " + cleanNote
		}

		hist := models.OrderStatusHistory{
			ID:            uuid.New(),
			OrderID:       id,
			Status:        ord.Status,
			ChangedBy:     changedBy,
			ChangedByRole: &role,
			Note:          &historyNote,
			CreatedAt:     now,
		}
		return tx.Create(&hist).Error
	})
	if err != nil {
		return "", err
	}
	return normalized, nil
}

var validCallStatuses = map[string]bool{
	"PENDING":               true,
	"CONFIRMED_BY_PHONE":    true,
	"BUSY":                  true,
	"NO_RESPONSE":           true,
	"CANCELLED_BY_CUSTOMER": true,
}

func (r *adminRepo) UpdateCallStatus(ctx context.Context, id uuid.UUID, callStatus, notes string) error {
	normStatus := strings.ToUpper(strings.TrimSpace(callStatus))
	if !validCallStatuses[normStatus] {
		return fmt.Errorf("invalid call status: %q", callStatus)
	}

	metadata := map[string]interface{}{
		"call_status": normStatus,
	}
	if trimmedNotes := strings.TrimSpace(notes); trimmedNotes != "" {
		metadata["staff_notes"] = trimmedNotes
	}

	metaJSON, _ := json.Marshal(metadata)
	res := r.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", id).
		Update("metadata", gorm.Expr("COALESCE(metadata, '{}'::jsonb) || ?::jsonb", string(metaJSON)))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
