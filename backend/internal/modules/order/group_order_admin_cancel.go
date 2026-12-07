package order

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

// Why an admin may not cancel a group order.
const (
	GroupCancelAlreadyFinal    = "already_final"     // the group order is already cancelled or completed
	GroupCancelOrderInProgress = "order_in_progress" // the kitchen or rider already works on the real order
)

const (
	cancelReasonMin = 3
	cancelReasonMax = 500
)

// OrderLifecycle is the part of the order service a group cancel needs, so the linked order goes through the
// same state machine, stock return and history as any other cancellation.
type OrderLifecycle interface {
	AdminUpdateStatus(ctx context.Context, orderID uuid.UUID, status string, actorID *uuid.UUID, notes string, externalCarrier bool) error
	CancelOrder(ctx context.Context, orderID, userID uuid.UUID, role, reason string) error
}

// GroupLinkedOrder is the real order a submitted group order turned into.
type GroupLinkedOrder struct {
	ID            uuid.UUID `json:"id"`
	OrderNumber   string    `json:"order_number"`
	UserID        uuid.UUID `json:"-"`
	Status        string    `json:"status"`
	PaymentStatus string    `json:"payment_status"`
	TotalAmount   int64     `json:"total_amount"` // minor units
	Currency      string    `json:"currency"`
}

// GroupCancelPreview tells the admin what cancelling would do, before they do it.
type GroupCancelPreview struct {
	Allowed            bool              `json:"allowed"`
	BlockReason        string            `json:"block_reason,omitempty"`
	GroupStatus        string            `json:"group_status"`
	MemberCount        int               `json:"member_count"`
	LinkedOrder        *GroupLinkedOrder `json:"linked_order,omitempty"`
	CancelsLinkedOrder bool              `json:"cancels_linked_order"`
	RefundNeeded       bool              `json:"refund_needed"`
}

// evaluateGroupCancel holds every rule, free of the database so it is easy to test.
func evaluateGroupCancel(groupStatus string, linked *GroupLinkedOrder) GroupCancelPreview {
	p := GroupCancelPreview{GroupStatus: groupStatus, LinkedOrder: linked}
	if groupStatus == "cancelled" || groupStatus == "completed" {
		p.BlockReason = GroupCancelAlreadyFinal
		return p
	}
	if linked != nil {
		switch linked.Status {
		case StatusPending, StatusNegotiating, StatusConfirmed:
			p.CancelsLinkedOrder = true
		case StatusCancelled, StatusRefunded:
			// nothing left to cancel on the order side
		default:
			p.BlockReason = GroupCancelOrderInProgress
			return p
		}
		p.RefundNeeded = linked.PaymentStatus == PaymentStatusPaid
	}
	p.Allowed = true
	return p
}

func cleanCancelReason(reason string) (string, error) {
	r := strings.TrimSpace(reason)
	n := utf8.RuneCountInString(r)
	if n < cancelReasonMin {
		return "", fmt.Errorf("a cancellation reason of at least %d characters is required", cancelReasonMin)
	}
	if n > cancelReasonMax {
		return "", fmt.Errorf("the cancellation reason must be %d characters or fewer", cancelReasonMax)
	}
	return r, nil
}

// UseOrderLifecycle connects the order service used to cancel linked orders.
func (s *groupOrderService) UseOrderLifecycle(orders OrderLifecycle) { s.orders = orders }

func (s *groupOrderService) loadForCancel(ctx context.Context, id uuid.UUID) (*models.GroupOrder, GroupCancelPreview, error) {
	var group models.GroupOrder
	if err := s.db.WithContext(ctx).Preload("Members").First(&group, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, GroupCancelPreview{}, errors.New("group order not found")
		}
		return nil, GroupCancelPreview{}, fmt.Errorf("load group order: %w", err)
	}

	var linked *GroupLinkedOrder
	if group.OrderID != nil {
		var o models.Order
		err := s.db.WithContext(ctx).
			Select("id", "order_number", "user_id", "status", "payment_status", "total_amount", "currency").
			First(&o, "id = ?", *group.OrderID).Error
		switch {
		case err == nil:
			linked = &GroupLinkedOrder{
				ID: o.ID, OrderNumber: o.OrderNumber, UserID: o.UserID, Status: o.Status,
				PaymentStatus: o.PaymentStatus, TotalAmount: o.TotalAmount, Currency: o.Currency,
			}
		case !errors.Is(err, gorm.ErrRecordNotFound):
			// never guess "there is no order" when it simply could not be read
			return nil, GroupCancelPreview{}, fmt.Errorf("load linked order: %w", err)
		}
	}

	preview := evaluateGroupCancel(group.Status, linked)
	for _, m := range group.Members {
		if m.Status != "removed" {
			preview.MemberCount++
		}
	}
	return &group, preview, nil
}

// AdminCancelPreview reports what a cancellation would do.
func (s *groupOrderService) AdminCancelPreview(ctx context.Context, id uuid.UUID) (*GroupCancelPreview, error) {
	_, preview, err := s.loadForCancel(ctx, id)
	if err != nil {
		return nil, err
	}
	return &preview, nil
}

// AdminCancelGroupOrder cancels a group order safely: the linked order is cancelled first (if that is refused,
// nothing else changes), a paid order is queued as a refund claim for approval (money is never moved here),
// members are told, and who did it and why is written to the activity log. Running it again after a partial
// failure finishes the job.
func (s *groupOrderService) AdminCancelGroupOrder(ctx context.Context, groupOrderID, actorID uuid.UUID, reason string) (*GroupCancelPreview, error) {
	reason, err := cleanCancelReason(reason)
	if err != nil {
		return nil, err
	}
	group, preview, err := s.loadForCancel(ctx, groupOrderID)
	if err != nil {
		return nil, err
	}
	if !preview.Allowed {
		if preview.BlockReason == GroupCancelOrderInProgress {
			return nil, errors.New("the restaurant or rider is already working on this order, so it cannot be cancelled here")
		}
		return nil, fmt.Errorf("group order is already %s", group.Status)
	}

	if preview.CancelsLinkedOrder {
		if s.orders == nil {
			return nil, errors.New("order lifecycle service is not configured")
		}
		if err := s.orders.AdminUpdateStatus(ctx, preview.LinkedOrder.ID, StatusCancelled, &actorID, reason, false); err != nil {
			return nil, fmt.Errorf("could not cancel the linked order: %w", err)
		}
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.GroupOrder{}).
			Where("id = ? AND status NOT IN ?", groupOrderID, []string{"cancelled", "completed"}).
			Update("status", "cancelled")
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errors.New("group order was changed by someone else, please reload")
		}
		if preview.RefundNeeded {
			return queueRefundClaim(tx, preview.LinkedOrder, reason)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.recordGroupCancel(ctx, group, actorID, reason, preview)
	s.notifyGroupCancelled(ctx, group, reason, preview)
	return &preview, nil
}

// queueRefundClaim puts the paid amount in the admin refund-claims queue (a claim needs a support ticket).
// A claim already waiting for this order is not duplicated.
func queueRefundClaim(tx *gorm.DB, o *GroupLinkedOrder, reason string) error {
	var existing int64
	if err := tx.Model(&RefundClaim{}).Where("order_id = ? AND status <> ?", o.ID, "rejected").Count(&existing).Error; err != nil {
		return fmt.Errorf("check existing refund claim: %w", err)
	}
	if existing > 0 {
		return nil
	}
	ticketID := uuid.New()
	ticketNumber := "GRP-" + strings.ToUpper(ticketID.String()[:10])
	if err := tx.Exec(`
		INSERT INTO support_tickets (id, ticket_number, user_id, order_id, category, subject, description, priority, status)
		VALUES (?, ?, ?, ?, 'refund', ?, ?, 'high', 'open')`,
		ticketID, ticketNumber, o.UserID, o.ID,
		"Refund for cancelled group order "+o.OrderNumber,
		"Group order cancelled by admin. Reason: "+reason).Error; err != nil {
		return fmt.Errorf("create refund ticket: %w", err)
	}
	claim := &RefundClaim{
		ID:              uuid.New(),
		SupportTicketID: ticketID,
		UserID:          o.UserID,
		OrderID:         o.ID,
		RequestedAmount: o.TotalAmount,
		Status:          RefundStatusPending,
		Reason:          StrPtr(reason),
	}
	if err := tx.Create(claim).Error; err != nil {
		return fmt.Errorf("create refund claim: %w", err)
	}
	return nil
}

func (s *groupOrderService) recordGroupCancel(ctx context.Context, group *models.GroupOrder, actorID uuid.UUID, reason string, p GroupCancelPreview) {
	var actor struct {
		FullName string
		Role     string
	}
	_ = s.db.WithContext(ctx).Raw(`SELECT full_name, role FROM users WHERE id = ?`, actorID).Scan(&actor).Error
	if actor.FullName == "" {
		actor.FullName = "Admin"
	}
	if actor.Role == "" {
		actor.Role = "admin"
	}
	details := fmt.Sprintf("Cancelled group order %s. Reason: %s", group.ShareCode, reason)
	if p.CancelsLinkedOrder && p.LinkedOrder != nil {
		details += fmt.Sprintf(" (order %s cancelled too)", p.LinkedOrder.OrderNumber)
	}
	if p.RefundNeeded {
		details += " (refund claim queued)"
	}
	if err := s.db.WithContext(ctx).Exec(`
		INSERT INTO activity_logs (user_id, user_name, user_role, action, details, entity_type, entity_id, badge, badge_color, created_at)
		VALUES (?, ?, ?, 'Group Order Cancelled', ?, 'GROUP_ORDER', ?, 'CANCELLED', 'bg-rose-50 text-rose-700 border-rose-200', ?)`,
		actorID, actor.FullName, actor.Role, details, group.ID.String(), time.Now()).Error; err != nil {
		log.Printf("[group-order] activity log failed for %s: %v", group.ID, err)
	}
}

func (s *groupOrderService) notifyGroupCancelled(ctx context.Context, group *models.GroupOrder, reason string, p GroupCancelPreview) {
	if s.notifier == nil {
		return
	}
	body := fmt.Sprintf("Group order %s was cancelled. Reason: %s", group.ShareCode, reason)
	if p.RefundNeeded {
		body += " A refund has been requested and is waiting for approval."
	}
	sent := map[uuid.UUID]bool{}
	recipients := []uuid.UUID{group.MasterUserID}
	for _, m := range group.Members {
		if m.UserID != nil && m.Status != "removed" {
			recipients = append(recipients, *m.UserID)
		}
	}
	for _, uid := range recipients {
		if uid == uuid.Nil || sent[uid] {
			continue
		}
		sent[uid] = true
		s.notifier.Notify(ctx, uid, "GROUP_ORDER_CANCELLED", "Group order cancelled", body, map[string]interface{}{
			"group_order_id": group.ID.String(),
		})
	}
}
