package order

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

const (
	paymentReminderGap = 5 * time.Minute
	groupExportMax     = 5000
	reminderAction     = "Group Payment Reminder"
)

// GroupTimelineEvent is one thing that happened to a group order.
type GroupTimelineEvent struct {
	At     time.Time `json:"at"`
	Kind   string    `json:"kind"` // created | joined | order | admin | payment
	Title  string    `json:"title"`
	Detail string    `json:"detail,omitempty"`
}

// AdminGroupTimeline collects creation, joins, the linked order's status changes and admin actions, oldest first.
func (s *groupOrderService) AdminGroupTimeline(ctx context.Context, id uuid.UUID) ([]GroupTimelineEvent, error) {
	db := s.db.WithContext(ctx)
	var group models.GroupOrder
	if err := db.Preload("Members").Preload("Members.User", func(q *gorm.DB) *gorm.DB { return q.Select("id", "full_name") }).
		First(&group, "id = ?", id).Error; err != nil {
		return nil, errors.New("group order not found")
	}

	events := []GroupTimelineEvent{{At: group.CreatedAt, Kind: "created", Title: "created"}}
	var shares []struct {
		At     time.Time
		Name   string
		Status string
		Due    bool
	}
	if err := db.Raw(`
		SELECT p.created_at AS at, COALESCE(u.full_name, m.guest_name, '') AS name, p.payment_status AS status,
		       COALESCE((p.gateway_response->>'refund_due')::boolean, false) AS due
		FROM group_order_payments p
		JOIN group_order_members m ON m.id = p.member_id
		LEFT JOIN users u ON u.id = m.user_id
		WHERE p.group_order_id = ? ORDER BY p.created_at LIMIT 200`, id).Scan(&shares).Error; err != nil {
		return nil, fmt.Errorf("load share payments: %w", err)
	}
	for _, sh := range shares {
		events = append(events, GroupTimelineEvent{At: sh.At, Kind: "payment", Title: shareState(sh.Status, sh.Due), Detail: sh.Name})
	}
	for _, m := range group.Members {
		name := ""
		if m.User != nil {
			name = m.User.FullName
		} else if m.GuestName != nil {
			name = *m.GuestName
		}
		events = append(events, GroupTimelineEvent{At: m.JoinedAt, Kind: "joined", Title: "joined", Detail: name})
	}
	if group.OrderID != nil {
		var history []models.OrderStatusHistory
		if err := db.Where("order_id = ?", *group.OrderID).Order("created_at").Find(&history).Error; err != nil {
			return nil, fmt.Errorf("order history: %w", err)
		}
		for _, h := range history {
			note := ""
			if h.Note != nil {
				note = *h.Note
			}
			events = append(events, GroupTimelineEvent{At: h.CreatedAt, Kind: "order", Title: h.Status, Detail: note})
		}
	}
	var actions []struct {
		CreatedAt time.Time
		Action    string
		Details   string
		UserName  string
	}
	if err := db.Raw(`SELECT created_at, action, details, user_name FROM activity_logs
		WHERE entity_type = 'GROUP_ORDER' AND entity_id = ? ORDER BY created_at`, id.String()).Scan(&actions).Error; err != nil {
		return nil, fmt.Errorf("admin actions: %w", err)
	}
	for _, a := range actions {
		events = append(events, GroupTimelineEvent{At: a.CreatedAt, Kind: "admin", Title: a.Action, Detail: a.UserName + ": " + a.Details})
	}
	sort.SliceStable(events, func(i, j int) bool { return events[i].At.Before(events[j].At) })
	return events, nil
}

func (s *groupOrderService) logGroupAction(ctx context.Context, actorID, groupID uuid.UUID, action, details string) {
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
	if err := s.db.WithContext(ctx).Exec(`
		INSERT INTO activity_logs (user_id, user_name, user_role, action, details, entity_type, entity_id, badge, badge_color, created_at)
		VALUES (?, ?, ?, ?, ?, 'GROUP_ORDER', ?, 'GROUP', 'bg-blue-50 text-blue-700 border-blue-200', ?)`,
		actorID, actor.FullName, actor.Role, action, details, groupID.String(), time.Now()).Error; err != nil {
		log.Printf("[group-order] activity log failed for %s: %v", groupID, err)
	}
}

// AdminUnlockGroupOrder reopens a locked group (for example when the host left it locked and went away).
func (s *groupOrderService) AdminUnlockGroupOrder(ctx context.Context, id, actorID uuid.UUID) error {
	res := s.db.WithContext(ctx).Model(&models.GroupOrder{}).Where("id = ? AND status = 'locked'", id).Update("status", "open")
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("only a locked group order can be unlocked")
	}
	s.logGroupAction(ctx, actorID, id, "Group Order Unlocked", "Reopened by admin")
	return nil
}

type AdminUpdateGroupOrderInput struct {
	ExtendMinutes   *int    `json:"extend_minutes"`
	DeliveryAddress *string `json:"delivery_address"`
	DeliveryNote    *string `json:"delivery_note"`
	BillSplitMode   *string `json:"bill_split_mode"`
}

// AdminUpdateGroupOrder lets an admin extend the deadline, update delivery address/note,
// or adjust the bill split mode while the group order is still open or locked.
func (s *groupOrderService) AdminUpdateGroupOrder(ctx context.Context, id, actorID uuid.UUID, req AdminUpdateGroupOrderInput) (*models.GroupOrder, error) {
	db := s.db.WithContext(ctx)
	var group models.GroupOrder
	if err := db.Preload("Members").First(&group, "id = ?", id).Error; err != nil {
		return nil, errors.New("group order not found")
	}
	if group.Status != "open" && group.Status != "locked" {
		return nil, fmt.Errorf("group order cannot be edited when status is %s", group.Status)
	}

	updates := map[string]interface{}{}
	changes := []string{}

	if req.ExtendMinutes != nil && *req.ExtendMinutes > 0 {
		if *req.ExtendMinutes > 1440 {
			return nil, errors.New("cannot extend deadline by more than 24 hours at once")
		}
		base := time.Now()
		if group.Deadline != nil && group.Deadline.After(base) {
			base = *group.Deadline
		}
		newDeadline := base.Add(time.Duration(*req.ExtendMinutes) * time.Minute)
		updates["deadline"] = newDeadline
		changes = append(changes, fmt.Sprintf("deadline +%dm", *req.ExtendMinutes))
	}
	if req.DeliveryAddress != nil {
		addr := strings.TrimSpace(*req.DeliveryAddress)
		if addr == "" || len(addr) > 400 {
			return nil, errors.New("delivery address must be 1–400 characters")
		}
		updates["delivery_address"] = addr
		changes = append(changes, "delivery_address updated")
	}
	if req.DeliveryNote != nil {
		note := strings.TrimSpace(*req.DeliveryNote)
		if len(note) > 500 {
			return nil, errors.New("delivery note too long (max 500 chars)")
		}
		updates["delivery_note"] = note
		changes = append(changes, "delivery_note updated")
	}
	splitChanged := false
	if req.BillSplitMode != nil {
		mode := strings.ToLower(strings.TrimSpace(*req.BillSplitMode))
		switch mode {
		case "single", "equal", "per_item":
		default:
			return nil, errors.New("bill_split_mode must be single, equal, or per_item")
		}
		updates["bill_split_mode"] = mode
		group.BillSplitMode = mode
		splitChanged = true
		changes = append(changes, fmt.Sprintf("split=%s", mode))
	}

	if len(updates) == 0 {
		return nil, errors.New("no fields provided to update")
	}
	updates["updated_at"] = time.Now()
	if err := db.Model(&models.GroupOrder{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	if splitChanged {
		s.calculateShares(ctx, &group)
	}
	s.logGroupAction(ctx, actorID, id, "Group Order Edited", strings.Join(changes, ", "))
	return s.GetGroupOrder(ctx, id)
}

func canRemindPayment(status, split string) bool {
	return status == "submitted" && (split == "equal" || split == "per_item")
}

// AdminSendPaymentReminders notifies every registered member who owes a share, at most once per few minutes.
func (s *groupOrderService) AdminSendPaymentReminders(ctx context.Context, id, actorID uuid.UUID) (int, error) {
	db := s.db.WithContext(ctx)
	var group models.GroupOrder
	if err := db.Preload("Members").First(&group, "id = ?", id).Error; err != nil {
		return 0, errors.New("group order not found")
	}
	if !canRemindPayment(group.Status, group.BillSplitMode) || group.OrderID == nil {
		return 0, errors.New("reminders are only for submitted group orders with a split bill")
	}
	if s.notifier == nil {
		return 0, errors.New("notifications are not configured")
	}
	var recent int64
	if err := db.Raw(`SELECT COUNT(*) FROM activity_logs WHERE entity_type = 'GROUP_ORDER' AND entity_id = ? AND action = ? AND created_at > ?`,
		id.String(), reminderAction, time.Now().Add(-paymentReminderGap)).Scan(&recent).Error; err != nil {
		return 0, fmt.Errorf("check last reminder: %w", err)
	}
	if recent > 0 {
		return 0, errors.New("a reminder was sent a moment ago, please wait a few minutes")
	}
	sent := 0
	for _, m := range group.Members {
		if m.UserID == nil || m.Status == "removed" || m.PaidAt != nil || m.ShareAmount <= 0 {
			continue
		}
		s.notifier.Notify(ctx, *m.UserID, "GROUP_SPLIT_PAYMENT", "Payment reminder",
			fmt.Sprintf("Please pay your share of group order %s.", group.ShareCode),
			map[string]interface{}{
				"order_id":       group.OrderID.String(),
				"group_order_id": group.ID.String(),
				"member_id":      m.ID.String(),
				"share_amount":   m.ShareAmount,
				"payment_url":    fmt.Sprintf("/group-orders/%s/pay", group.ID.String()),
			})
		sent++
	}
	if sent == 0 {
		return 0, errors.New("no registered member has an unpaid share")
	}
	s.logGroupAction(ctx, actorID, id, reminderAction, fmt.Sprintf("Sent to %d members", sent))
	return sent, nil
}

// csvSafe stops a spreadsheet from running a name that starts like a formula.
func csvSafe(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

// AdminExportGroupOrders writes the filtered list as CSV (UTF-8 with BOM so Excel shows Bangla).
func (s *groupOrderService) AdminExportGroupOrders(ctx context.Context, f GroupListFilter, w io.Writer) error {
	f.Limit = 500
	if _, err := w.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return err
	}
	out := csv.NewWriter(w)
	_ = out.Write([]string{"Created", "Code", "Restaurant", "Host", "Phone", "Members", "Total", "Currency", "Split", "Type", "Status"})
	for written := 0; written < groupExportMax; {
		f.Page = written/f.Limit + 1
		rows, total, err := s.AdminListGroupOrders(ctx, f)
		if err != nil {
			return err
		}
		for _, r := range rows {
			_ = out.Write([]string{
				r.CreatedAt.Format(time.RFC3339), r.ShareCode, csvSafe(r.MerchantName), csvSafe(r.HostName), csvSafe(r.HostPhone),
				strconv.Itoa(r.MemberCount), strconv.FormatFloat(float64(r.TotalAmount)/100, 'f', 2, 64), r.Currency,
				r.BillSplitMode, r.OrderType, r.Status,
			})
		}
		written += len(rows)
		if len(rows) < f.Limit || int64(written) >= total {
			break
		}
	}
	out.Flush()
	return out.Error()
}

// hostCancel is the host's own cancellation, with the same safety as the admin's: a linked order is cancelled
// under the customer's rules first (if that is refused nothing changes), and held money is queued for refund.
func (s *groupOrderService) hostCancel(ctx context.Context, groupID, hostID uuid.UUID) error {
	group, preview, err := s.loadForCancel(ctx, groupID)
	if err != nil {
		return err
	}
	if group.MasterUserID != hostID {
		return errors.New("group order not found or unauthorized")
	}
	if !preview.Allowed {
		if preview.BlockReason == GroupCancelOrderInProgress {
			return errors.New("the restaurant is already working on this order, please contact support")
		}
		return fmt.Errorf("group order is already %s", group.Status)
	}
	const reason = "Cancelled by the group host"
	if preview.CancelsLinkedOrder {
		if s.orders == nil {
			return errors.New("order lifecycle service is not configured")
		}
		if err := s.orders.CancelOrder(ctx, preview.LinkedOrder.ID, hostID, "customer", reason); err != nil {
			return err
		}
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.GroupOrder{}).Where("id = ?", groupID).Update("status", "cancelled").Error; err != nil {
			return err
		}
		if preview.RefundNeeded {
			// only if cancelling the order did not already refund it
			var still string
			if err := tx.Raw(`SELECT payment_status FROM orders WHERE id = ?`, preview.LinkedOrder.ID).Scan(&still).Error; err != nil {
				return err
			}
			if still == PaymentStatusPaid {
				return queueRefundClaim(tx, preview.LinkedOrder, reason)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.notifyGroupCancelled(ctx, group, reason, preview)
	return nil
}

// deletableGroupStatuses: only a settled group order can be sent to trash. A live one
// (open/locked/submitted) must be cancelled first, so an admin can't make an active
// order, its members or its linked payment vanish from the list by accident.
var deletableGroupStatuses = map[string]bool{"cancelled": true, "completed": true}

func cleanDeleteReason(reason string) (string, error) {
	reason = strings.TrimSpace(reason)
	if len(reason) < 3 || len(reason) > 500 {
		return "", errors.New("a delete reason of 3–500 characters is required")
	}
	return reason, nil
}

// AdminDeleteGroupOrder soft-deletes a settled (cancelled/completed) group order: it
// disappears from the normal admin list but stays in the database, recoverable from
// Trash, with who/why/when recorded for audit.
func (s *groupOrderService) AdminDeleteGroupOrder(ctx context.Context, id, actorID uuid.UUID, reason string) error {
	clean, err := cleanDeleteReason(reason)
	if err != nil {
		return err
	}
	db := s.db.WithContext(ctx)
	var group models.GroupOrder
	if err := db.First(&group, "id = ?", id).Error; err != nil {
		return errors.New("group order not found")
	}
	if group.DeletedAt != nil {
		return errors.New("group order is already in trash")
	}
	if !deletableGroupStatuses[group.Status] {
		return fmt.Errorf("only a cancelled or completed group order can be deleted (currently %s)", group.Status)
	}
	now := time.Now()
	res := db.Model(&models.GroupOrder{}).Where("id = ? AND deleted_at IS NULL", id).Updates(map[string]interface{}{
		"deleted_at":    now,
		"deleted_by":    actorID,
		"delete_reason": clean,
		"updated_at":    now,
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("group order is already in trash")
	}
	s.logGroupAction(ctx, actorID, id, "Group Order Deleted", clean)
	return nil
}

// AdminRestoreGroupOrder brings a soft-deleted group order back onto the normal admin list.
func (s *groupOrderService) AdminRestoreGroupOrder(ctx context.Context, id, actorID uuid.UUID) error {
	db := s.db.WithContext(ctx)
	res := db.Model(&models.GroupOrder{}).Where("id = ? AND deleted_at IS NOT NULL", id).Updates(map[string]interface{}{
		"deleted_at":    nil,
		"deleted_by":    nil,
		"delete_reason": nil,
		"updated_at":    time.Now(),
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("group order is not in trash")
	}
	s.logGroupAction(ctx, actorID, id, "Group Order Restored", "Restored from trash")
	return nil
}

// shareState names a share payment; refund_due means the money must be returned by hand.
func shareState(status string, refundDue bool) string {
	switch {
	case refundDue:
		return "refund_due"
	case status == "refunded":
		return "returned"
	default:
		return "paid"
	}
}
