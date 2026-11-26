package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/money"
	"gorm.io/gorm"
	"strings"
	"time"
)

// ── Refund Claims (Unified Engine) ──────────────────────────────────

const unifiedRefundsCTE = `
WITH unified AS (
	SELECT
		r.id,
		'refund'::text AS source,
		('RF-' || UPPER(LEFT(REPLACE(r.id::text, '-', ''), 8))) AS refund_number,
		r.order_id,
		COALESCE(o.order_number, '') AS order_number,
		COALESCE(o.total_amount, 0) AS order_total,
		COALESCE(o.payment_method, '') AS payment_method,
		NULL::uuid AS support_ticket_id,
		r.user_id,
		COALESCE(u.full_name, '') AS customer_name,
		COALESCE(u.phone, '') AS customer_phone,
		COALESCE(u.email, '') AS customer_email,
		r.amount AS amount,
		COALESCE(r.approved_amount, 0) AS approved_amount,
		COALESCE(r.reason, '') AS reason,
		r.status AS status,
		COALESCE(NULLIF(r.refund_to, ''), 'wallet') AS refund_method,
		COALESCE(r.review_notes, '') AS review_notes,
		r.approved_by AS reviewed_by,
		COALESCE(rev.full_name, '') AS reviewer_name,
		r.processed_at AS processed_at,
		r.created_at AS created_at
	FROM refunds r
	LEFT JOIN users u ON u.id = r.user_id
	LEFT JOIN orders o ON o.id = r.order_id
	LEFT JOIN users rev ON rev.id = r.approved_by

	UNION ALL

	SELECT
		rc.id,
		'refund_claim'::text AS source,
		('RC-' || UPPER(LEFT(REPLACE(rc.id::text, '-', ''), 8))) AS refund_number,
		rc.order_id,
		COALESCE(o.order_number, '') AS order_number,
		COALESCE(o.total_amount, 0) AS order_total,
		COALESCE(o.payment_method, '') AS payment_method,
		rc.support_ticket_id,
		rc.user_id,
		COALESCE(u.full_name, '') AS customer_name,
		COALESCE(u.phone, '') AS customer_phone,
		COALESCE(u.email, '') AS customer_email,
		rc.requested_amount AS amount,
		COALESCE(rc.approved_amount, 0) AS approved_amount,
		COALESCE(rc.reason, '') AS reason,
		rc.status AS status,
		COALESCE(NULLIF(rc.refund_method, ''), 'wallet') AS refund_method,
		COALESCE(rc.review_notes, '') AS review_notes,
		rc.approved_by_id AS reviewed_by,
		COALESCE(rev.full_name, '') AS reviewer_name,
		rc.credited_at AS processed_at,
		rc.created_at AS created_at
	FROM refund_claims rc
	LEFT JOIN users u ON u.id = rc.user_id
	LEFT JOIN orders o ON o.id = rc.order_id
	LEFT JOIN users rev ON rev.id = rc.approved_by_id
)
`

func (r *adminRepo) GetUnifiedRefunds(ctx context.Context, q RefundListQuery) (*RefundListResponse, error) {
	limit := q.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}

	// 1. Unfiltered global stats across both tables so badge counts & totals remain accurate
	var stats RefundStats
	if err := r.db.WithContext(ctx).Raw(`
		WITH all_refunds AS (
			SELECT status, amount, COALESCE(approved_amount, 0) AS approved_amount FROM refunds
			UNION ALL
			SELECT status, requested_amount AS amount, COALESCE(approved_amount, 0) AS approved_amount FROM refund_claims
		)
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE status = 'pending') AS pending,
			COUNT(*) FILTER (WHERE status = 'approved') AS approved,
			COUNT(*) FILTER (WHERE status = 'completed') AS completed,
			COUNT(*) FILTER (WHERE status = 'rejected') AS rejected,
			COALESCE(SUM(CASE WHEN status IN ('approved', 'completed') THEN (CASE WHEN approved_amount > 0 THEN approved_amount ELSE amount END) ELSE 0 END), 0) AS total_refunded_paisa,
			COALESCE(SUM(CASE WHEN status = 'pending' THEN amount ELSE 0 END), 0) AS pending_amount_paisa
		FROM all_refunds
	`).Scan(&stats).Error; err != nil {
		return nil, err
	}

	// 2. Build dynamic WHERE clauses for filtered list & filtered total
	var conds []string
	var args []interface{}

	if st := strings.ToLower(strings.TrimSpace(q.Status)); st != "" && st != "all" {
		if st == "approved_or_completed" {
			conds = append(conds, "status IN ('approved', 'completed')")
		} else {
			conds = append(conds, "status = ?")
			args = append(args, st)
		}
	}

	if src := strings.ToLower(strings.TrimSpace(q.Source)); src != "" && src != "all" {
		conds = append(conds, "source = ?")
		args = append(args, src)
	}

	if search := strings.TrimSpace(q.Search); search != "" {
		pat := "%" + strings.ToLower(search) + "%"
		conds = append(conds, `(LOWER(refund_number) LIKE ? OR LOWER(order_number) LIKE ? OR LOWER(customer_name) LIKE ? OR LOWER(customer_phone) LIKE ? OR LOWER(customer_email) LIKE ? OR LOWER(reason) LIKE ?)`)
		args = append(args, pat, pat, pat, pat, pat, pat)
	}

	whereClause := ""
	if len(conds) > 0 {
		whereClause = " WHERE " + strings.Join(conds, " AND ")
	}

	var total int64
	if err := r.db.WithContext(ctx).Raw(
		unifiedRefundsCTE+"SELECT COUNT(*) FROM unified"+whereClause,
		args...,
	).Scan(&total).Error; err != nil {
		return nil, err
	}

	listArgs := append(append([]interface{}{}, args...), limit)
	var items []UnifiedRefundItem
	if err := r.db.WithContext(ctx).Raw(
		unifiedRefundsCTE+"SELECT * FROM unified"+whereClause+" ORDER BY created_at DESC LIMIT ?",
		listArgs...,
	).Scan(&items).Error; err != nil {
		return nil, err
	}
	if items == nil {
		items = []UnifiedRefundItem{}
	}

	return &RefundListResponse{
		Refunds: items,
		Total:   total,
		Stats:   stats,
	}, nil
}

func (r *adminRepo) GetUnifiedRefundByID(ctx context.Context, id uuid.UUID, sourceHint string) (*UnifiedRefundItem, error) {
	where := " WHERE id = ?"
	args := []interface{}{id}
	if src := strings.ToLower(strings.TrimSpace(sourceHint)); src == "refund" || src == "refund_claim" {
		where += " AND source = ?"
		args = append(args, src)
	}
	var items []UnifiedRefundItem
	if err := r.db.WithContext(ctx).Raw(
		unifiedRefundsCTE+"SELECT * FROM unified"+where+" LIMIT 1",
		args...,
	).Scan(&items).Error; err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, ErrRefundNotFound
	}
	return &items[0], nil
}

func (r *adminRepo) ReviewUnifiedRefund(ctx context.Context, id uuid.UUID, req *ReviewRefundRequest, reviewerID uuid.UUID, clientIP, userAgent string) (*ReviewRefundResponse, error) {
	sourceHint := strings.ToLower(strings.TrimSpace(req.Source))
	if sourceHint != "" && sourceHint != "refund" && sourceHint != "refund_claim" {
		return nil, fmt.Errorf("%w: invalid source %q (expected 'refund' or 'refund_claim')", ErrValidation, req.Source)
	}

	actionStatus := strings.ToLower(strings.TrimSpace(req.Status))
	if actionStatus != "approved" && actionStatus != "rejected" {
		return nil, fmt.Errorf("%w: invalid status %q (expected 'approved' or 'rejected')", ErrValidation, req.Status)
	}

	reviewNotes := strings.TrimSpace(req.ReviewNotes)
	now := time.Now().UTC()

	var (
		foundSource    string
		finalStatus    string
		approvedAmt    int64
		walletCredited bool
		walletBalance  *int64
	)

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		type refundRecord struct {
			ID             uuid.UUID  `gorm:"column:id"`
			OrderID        *uuid.UUID `gorm:"column:order_id"`
			UserID         uuid.UUID  `gorm:"column:user_id"`
			Amount         int64      `gorm:"column:amount"`
			ApprovedAmount int64      `gorm:"column:approved_amount"`
			Status         string     `gorm:"column:status"`
			Reason         string     `gorm:"column:reason"`
			RefundMethod   string     `gorm:"column:refund_method"`
		}

		var rec refundRecord
		found := false

		if sourceHint == "" || sourceHint == "refund" {
			res := tx.Raw(`
				SELECT id, order_id, user_id, amount,
				       COALESCE(approved_amount, 0) AS approved_amount,
				       status, COALESCE(reason, '') AS reason,
				       COALESCE(NULLIF(refund_to, ''), 'wallet') AS refund_method
				FROM refunds
				WHERE id = ?
				FOR UPDATE
			`, id).Scan(&rec)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected > 0 {
				found = true
				foundSource = "refund"
			}
		}

		if !found && (sourceHint == "" || sourceHint == "refund_claim") {
			res := tx.Raw(`
				SELECT id, order_id, user_id, requested_amount AS amount,
				       COALESCE(approved_amount, 0) AS approved_amount,
				       status, COALESCE(reason, '') AS reason,
				       COALESCE(NULLIF(refund_method, ''), 'wallet') AS refund_method
				FROM refund_claims
				WHERE id = ?
				FOR UPDATE
			`, id).Scan(&rec)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected > 0 {
				found = true
				foundSource = "refund_claim"
			}
		}

		if !found {
			return ErrRefundNotFound
		}

		// Idempotency guard
		if strings.ToLower(strings.TrimSpace(rec.Status)) != "pending" {
			return ErrRefundAlreadyProcessed
		}

		oldVal := map[string]interface{}{
			"status":          rec.Status,
			"amount":          rec.Amount,
			"approved_amount": rec.ApprovedAmount,
			"refund_method":   rec.RefundMethod,
		}

		var orderNumber string
		var orderTotal int64
		var orderStatus string
		hasOrder := false
		if rec.OrderID != nil && *rec.OrderID != uuid.Nil {
			var ordRow struct {
				OrderNumber string `gorm:"column:order_number"`
				TotalAmount int64  `gorm:"column:total_amount"`
				Status      string `gorm:"column:status"`
			}
			oRes := tx.Raw(`
				SELECT order_number, total_amount, status
				FROM orders
				WHERE id = ?
				LIMIT 1
			`, *rec.OrderID).Scan(&ordRow)
			if oRes.Error == nil && oRes.RowsAffected > 0 {
				hasOrder = true
				orderNumber = ordRow.OrderNumber
				orderTotal = ordRow.TotalAmount
				orderStatus = ordRow.Status
			}
		}

		var reviewerPtr *uuid.UUID
		if reviewerID != uuid.Nil {
			reviewerPtr = &reviewerID
		}

		if actionStatus == "approved" {
			if req.ApprovedAmount == nil || *req.ApprovedAmount <= 0 {
				approvedAmt = rec.Amount
			} else {
				approvedAmt = *req.ApprovedAmount
			}
			if approvedAmt > rec.Amount {
				return fmt.Errorf("%w: approved_amount (%d) cannot exceed requested amount (%d)", ErrValidation, approvedAmt, rec.Amount)
			}
			if approvedAmt <= 0 {
				return fmt.Errorf("%w: approved_amount must be greater than zero", ErrValidation)
			}

			var userCurrency string
			tx.Raw(`SELECT currency FROM users WHERE id = ?`, rec.UserID).Scan(&userCurrency)
			if userCurrency == "" {
				userCurrency = "BDT"
			}

			if foundSource == "refund" {
				finalStatus = "completed"
				if err := tx.Exec(`
					UPDATE refunds
					SET status = 'completed',
					    approved_amount = ?,
					    approved_by = ?,
					    review_notes = ?,
					    processed_at = ?,
					    updated_at = ?
					WHERE id = ?
				`, approvedAmt, reviewerPtr, reviewNotes, now, now, id).Error; err != nil {
					return err
				}
			} else {
				finalStatus = "approved"
				if err := tx.Exec(`
					UPDATE refund_claims
					SET status = 'approved',
					    approved_amount = ?,
					    approved_by_id = ?,
					    review_notes = ?,
					    credited_at = ?,
					    updated_at = ?
					WHERE id = ?
				`, approvedAmt, reviewerPtr, reviewNotes, now, now, id).Error; err != nil {
					return err
				}
			}

			// Wallet credit when refund_method != 'original'
			if strings.ToLower(strings.TrimSpace(rec.RefundMethod)) != "original" {
				var wRow struct {
					ID      uuid.UUID `gorm:"column:id"`
					Balance int64     `gorm:"column:balance"`
				}
				if err := tx.Raw(`
					INSERT INTO wallets (id, user_id, balance, currency, is_active, created_at, updated_at)
					VALUES (gen_random_uuid(), ?, ?, ?, true, ?, ?)
					ON CONFLICT (user_id) DO UPDATE
					SET balance = wallets.balance + EXCLUDED.balance, updated_at = EXCLUDED.updated_at
					RETURNING id, balance
				`, rec.UserID, approvedAmt, userCurrency, now, now).Scan(&wRow).Error; err != nil {
					return err
				}

				desc := fmt.Sprintf("Refund credited (%s)", money.FormatMoney(approvedAmt, userCurrency))
				if orderNumber != "" {
					desc = fmt.Sprintf("Refund credited (%s) for order %s", money.FormatMoney(approvedAmt, userCurrency), orderNumber)
				}
				if err := tx.Exec(`
					INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
					VALUES (?, ?, 'refund', ?, ?, ?, ?, ?, ?)
				`, uuid.New(), wRow.ID, approvedAmt, wRow.Balance, foundSource, id, desc, now).Error; err != nil {
					return err
				}

				walletCredited = true
				bal := wRow.Balance
				walletBalance = &bal
			}

			// Order payment_status update + order_status_history entry
			if hasOrder && rec.OrderID != nil {
				newPayStatus := "partially_refunded"
				if approvedAmt >= orderTotal {
					newPayStatus = "refunded"
				}
				if err := tx.Exec(`
					UPDATE orders
					SET payment_status = ?, updated_at = ?
					WHERE id = ?
				`, newPayStatus, now, *rec.OrderID).Error; err != nil {
					return err
				}

				role := "admin"
				histNote := fmt.Sprintf("Refund of %s approved (%s)", money.FormatMoney(approvedAmt, userCurrency), foundSource)
				if walletCredited {
					histNote += " and credited to customer wallet"
				}
				if reviewNotes != "" {
					histNote += " — " + reviewNotes
				}
				hist := models.OrderStatusHistory{
					ID:            uuid.New(),
					OrderID:       *rec.OrderID,
					Status:        orderStatus,
					ChangedBy:     reviewerPtr,
					ChangedByRole: &role,
					Note:          &histNote,
					CreatedAt:     now,
				}
				if err := tx.Create(&hist).Error; err != nil {
					return err
				}
			}

			// Customer in-app notification
			notifBody := fmt.Sprintf("Your refund of %s has been approved", money.FormatMoney(approvedAmt, userCurrency))
			if orderNumber != "" {
				notifBody += fmt.Sprintf(" for order %s", orderNumber)
			}
			if walletCredited {
				notifBody += " and credited to your KAZI Wallet."
			} else {
				notifBody += " and will be refunded to your original payment method."
			}
			notifData, _ := json.Marshal(map[string]interface{}{
				"refund_id":       id,
				"source":          foundSource,
				"order_id":        rec.OrderID,
				"order_number":    orderNumber,
				"approved_amount": approvedAmt,
				"wallet_credited": walletCredited,
				"status":          finalStatus,
			})
			if err := tx.Exec(`
				INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, created_at)
				VALUES (?, ?, 'refund_approved', ?, ?, ?::jsonb, 'in_app', false, ?)
			`, uuid.New(), rec.UserID, "Refund Approved", notifBody, string(notifData), now).Error; err != nil {
				return err
			}
		} else {
			finalStatus = "rejected"
			approvedAmt = 0
			if foundSource == "refund" {
				if err := tx.Exec(`
					UPDATE refunds
					SET status = 'rejected',
					    approved_by = ?,
					    review_notes = ?,
					    processed_at = ?,
					    updated_at = ?
					WHERE id = ?
				`, reviewerPtr, reviewNotes, now, now, id).Error; err != nil {
					return err
				}
			} else {
				if err := tx.Exec(`
					UPDATE refund_claims
					SET status = 'rejected',
					    approved_by_id = ?,
					    review_notes = ?,
					    updated_at = ?
					WHERE id = ?
				`, reviewerPtr, reviewNotes, now, id).Error; err != nil {
					return err
				}
			}

			// Customer rejection notification
			var rejectCurrency string
			tx.Raw(`SELECT currency FROM users WHERE id = ?`, rec.UserID).Scan(&rejectCurrency)
			if rejectCurrency == "" {
				rejectCurrency = "BDT"
			}
			notifBody := fmt.Sprintf("Your refund request of %s was rejected.", money.FormatMoney(rec.Amount, rejectCurrency))
			if orderNumber != "" {
				notifBody = fmt.Sprintf("Your refund request of %s for order %s was rejected.", money.FormatMoney(rec.Amount, rejectCurrency), orderNumber)
			}
			if reviewNotes != "" {
				notifBody += " Reason: " + reviewNotes
			}
			notifData, _ := json.Marshal(map[string]interface{}{
				"refund_id":    id,
				"source":       foundSource,
				"order_id":     rec.OrderID,
				"order_number": orderNumber,
				"status":       "rejected",
				"review_notes": reviewNotes,
			})
			if err := tx.Exec(`
				INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, created_at)
				VALUES (?, ?, 'refund_rejected', ?, ?, ?::jsonb, 'in_app', false, ?)
			`, uuid.New(), rec.UserID, "Refund Request Rejected", notifBody, string(notifData), now).Error; err != nil {
				return err
			}
		}

		// Audit log entry inside transaction
		newVal := map[string]interface{}{
			"status":          finalStatus,
			"approved_amount": approvedAmt,
			"wallet_credited": walletCredited,
			"review_notes":    reviewNotes,
			"source":          foundSource,
		}
		if err := insertAuditLog(tx, reviewerID, "admin.refund.review", foundSource, &id, oldVal, newVal, clientIP, userAgent); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	updatedItem, _ := r.GetUnifiedRefundByID(ctx, id, foundSource)
	return &ReviewRefundResponse{
		ID:             id,
		Source:         foundSource,
		Status:         finalStatus,
		ApprovedAmount: approvedAmt,
		WalletCredited: walletCredited,
		WalletBalance:  walletBalance,
		ReviewNotes:    reviewNotes,
		Refund:         updatedItem,
	}, nil
}
