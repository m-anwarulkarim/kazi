package subscriptions

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/order"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// OrderCreator is the real checkout (order.OrderService satisfies it).
type OrderCreator interface {
	CreateOrder(ctx context.Context, customerID uuid.UUID, req *order.CreateOrderRequest, visitorIP, userAgent string) (*models.Order, error)
}

// Notifier delivers an in-app/push notification (handlers.Notifier satisfies it).
type Notifier interface {
	Notify(ctx context.Context, userID uuid.UUID, notifType, title, body string, data map[string]interface{})
}

// Runner executes due subscription boxes and replenishment rules.
type Runner struct {
	db     *gorm.DB
	orders OrderCreator
	notify Notifier
	log    *zap.Logger
	loc    *time.Location
	now    func() time.Time
}

func NewRunner(db *gorm.DB, orders OrderCreator, notify Notifier, log *zap.Logger) *Runner {
	loc, err := time.LoadLocation("Asia/Dhaka")
	if err != nil {
		loc = time.FixedZone("BST", 6*3600)
	}
	return &Runner{db: db, orders: orders, notify: notify, log: log, loc: loc, now: time.Now}
}

type dueBox struct {
	ID              uuid.UUID  `gorm:"column:id"`
	UserID          uuid.UUID  `gorm:"column:user_id"`
	MerchantID      uuid.UUID  `gorm:"column:merchant_id"`
	Name            string     `gorm:"column:name"`
	Frequency       string     `gorm:"column:frequency"`
	DeliveryAddress *string    `gorm:"column:delivery_address"`
	PaymentMethod   *string    `gorm:"column:payment_method"`
	SkippedDates    []byte     `gorm:"column:skipped_dates"`
	FailedAttempts  int        `gorm:"column:failed_attempts"`
	DueAt           *time.Time `gorm:"column:next_delivery_at"`
}

// Run processes everything that is due. Safe to call from several workers: boxes are claimed with a short
// lease (FOR UPDATE SKIP LOCKED + next_delivery_at pushed forward), so one box is never ordered twice.
func (r *Runner) Run(ctx context.Context) {
	r.runBoxes(ctx)
	r.runReplenish(ctx)
}

func (r *Runner) claimBoxes(ctx context.Context) ([]dueBox, error) {
	var boxes []dueBox
	err := r.db.WithContext(ctx).Raw(`
		UPDATE subscription_boxes b
		SET next_delivery_at = now() + interval '20 minutes', last_run_at = now()
		WHERE b.id IN (
			SELECT id FROM subscription_boxes
			WHERE is_active = true AND merchant_id IS NOT NULL
			  AND next_delivery_at IS NOT NULL AND next_delivery_at <= now()
			  AND (skip_until IS NULL OR skip_until < CURRENT_DATE)
			ORDER BY next_delivery_at
			LIMIT 50
			FOR UPDATE SKIP LOCKED
		)
		RETURNING b.id, b.user_id, b.merchant_id, b.name, b.frequency, b.delivery_address,
		          b.payment_method, COALESCE(b.skipped_dates, '[]'::jsonb) AS skipped_dates,
		          b.failed_attempts, b.next_delivery_at`).Scan(&boxes).Error
	return boxes, err
}

func (r *Runner) runBoxes(ctx context.Context) {
	boxes, err := r.claimBoxes(ctx)
	if err != nil {
		r.log.Error("subscriptions: claim failed", zap.Error(err))
		return
	}
	for _, b := range boxes {
		if ctx.Err() != nil {
			return
		}
		r.runBox(ctx, b)
	}
}

func (r *Runner) record(ctx context.Context, b dueBox, status string, orderID *uuid.UUID, msg string) {
	_ = r.db.WithContext(ctx).Exec(`
		INSERT INTO subscription_runs (id, box_id, user_id, status, order_id, error)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, NULLIF(?, ''))`, b.ID, b.UserID, status, orderID, msg).Error
}

func (r *Runner) runBox(ctx context.Context, b dueBox) {
	now := r.now()

	if IsSkipped(b.SkippedDates, now, r.loc) {
		_ = r.db.WithContext(ctx).Exec(`UPDATE subscription_boxes SET next_delivery_at = ?, updated_at = now() WHERE id = ?`,
			NextDelivery(now, b.Frequency), b.ID).Error
		r.record(ctx, b, "skipped", nil, "")
		return
	}

	var rows []struct {
		ProductID uuid.UUID `gorm:"column:product_id"`
		Name      string    `gorm:"column:product_name"`
		Quantity  int       `gorm:"column:quantity"`
	}
	_ = r.db.WithContext(ctx).Raw(`
		SELECT product_id, product_name, quantity FROM subscription_box_items
		WHERE subscription_box_id = ? AND product_id IS NOT NULL`, b.ID).Scan(&rows).Error
	if len(rows) == 0 {
		r.fail(ctx, b, "box has no valid products", true)
		return
	}
	items := make([]order.OrderItemRequest, 0, len(rows))
	ids := make([]uuid.UUID, 0, len(rows))
	for _, it := range rows {
		q := it.Quantity
		if q < 1 {
			q = 1
		}
		items = append(items, order.OrderItemRequest{ProductID: it.ProductID, ItemName: it.Name, Quantity: q})
		ids = append(ids, it.ProductID)
	}

	if bad, err := r.allergenConflict(ctx, b.UserID, ids); err != nil {
		r.fail(ctx, b, "allergen check failed: "+err.Error(), false)
		return
	} else if bad != "" {
		r.pause(ctx, b, "allergen conflict: "+bad)
		return
	}

	addr, lat, lng := r.address(ctx, b)
	if addr == "" {
		r.pause(ctx, b, "no delivery address")
		return
	}
	pay := order.PaymentMethodWallet
	if b.PaymentMethod != nil && strings.EqualFold(*b.PaymentMethod, "cod") {
		pay = order.PaymentMethodCOD
	}
	key := fmt.Sprintf("sub-%s-%s", b.ID, now.In(r.loc).Format("20060102"))
	o, err := r.orders.CreateOrder(ctx, b.UserID, &order.CreateOrderRequest{
		MerchantID:          b.MerchantID,
		OrderType:           order.OrderTypeFood,
		PaymentMethod:       pay,
		DeliveryAddress:     addr,
		DeliveryLat:         lat,
		DeliveryLng:         lng,
		SpecialInstructions: "Subscription box: " + b.Name,
		IdempotencyKey:      key,
		Items:               items,
	}, "", "kazi-subscription-worker")
	if err != nil {
		r.fail(ctx, b, err.Error(), false)
		return
	}

	_ = r.db.WithContext(ctx).Exec(`
		UPDATE subscription_boxes
		SET total_deliveries = total_deliveries + 1, next_delivery_at = ?, failed_attempts = 0,
		    last_error = NULL, last_order_id = ?, updated_at = now()
		WHERE id = ?`, NextDelivery(now, b.Frequency), o.ID, b.ID).Error
	r.record(ctx, b, "ordered", &o.ID, "")
	r.notify.Notify(ctx, b.UserID, "subscription_order", "Subscription order placed",
		fmt.Sprintf("Your \"%s\" box order #%s was placed.", b.Name, o.OrderNumber),
		map[string]interface{}{"order_id": o.ID.String(), "box_id": b.ID.String()})
}

// fail records a failed attempt, backs off, and pauses the box after MaxAttempts (or immediately when permanent).
func (r *Runner) fail(ctx context.Context, b dueBox, msg string, permanent bool) {
	attempts := b.FailedAttempts + 1
	if permanent || attempts >= MaxAttempts {
		r.pause(ctx, b, msg)
		return
	}
	_ = r.db.WithContext(ctx).Exec(`
		UPDATE subscription_boxes SET failed_attempts = ?, last_error = ?, next_delivery_at = ?, updated_at = now() WHERE id = ?`,
		attempts, truncate(msg, 400), r.now().Add(Backoff(attempts)), b.ID).Error
	r.record(ctx, b, "failed", nil, msg)
	r.log.Warn("subscriptions: run failed, will retry", zap.String("box", b.ID.String()), zap.Int("attempt", attempts), zap.String("error", msg))
}

func (r *Runner) pause(ctx context.Context, b dueBox, reason string) {
	_ = r.db.WithContext(ctx).Exec(`
		UPDATE subscription_boxes SET is_active = false, paused_reason = ?, last_error = ?, failed_attempts = ?, updated_at = now() WHERE id = ?`,
		truncate(reason, 400), truncate(reason, 400), b.FailedAttempts+1, b.ID).Error
	r.record(ctx, b, "paused", nil, reason)
	r.notify.Notify(ctx, b.UserID, "subscription_paused", "Subscription paused",
		fmt.Sprintf("Your \"%s\" box was paused: %s", b.Name, reason),
		map[string]interface{}{"box_id": b.ID.String()})
}

func (r *Runner) address(ctx context.Context, b dueBox) (string, float64, float64) {
	var row struct {
		Addr string  `gorm:"column:full_address"`
		Lat  float64 `gorm:"column:lat"`
		Lng  float64 `gorm:"column:lng"`
	}
	_ = r.db.WithContext(ctx).Raw(`
		SELECT a.full_address, COALESCE(ST_Y(a.location::geometry), 0) AS lat, COALESCE(ST_X(a.location::geometry), 0) AS lng
		FROM subscription_boxes sb
		JOIN user_addresses a ON a.user_id = sb.user_id AND a.deleted_at IS NULL
		WHERE sb.id = ?
		ORDER BY (a.id = sb.delivery_address_id) DESC, a.is_default DESC, a.created_at DESC
		LIMIT 1`, b.ID).Scan(&row).Error
	if row.Addr == "" && b.DeliveryAddress != nil {
		return strings.TrimSpace(*b.DeliveryAddress), 0, 0
	}
	return row.Addr, row.Lat, row.Lng
}

// allergenConflict is fail-closed and always enforced for unattended orders, regardless of hard_block setting.
func (r *Runner) allergenConflict(ctx context.Context, userID uuid.UUID, productIDs []uuid.UUID) (string, error) {
	var raw string
	if err := r.db.WithContext(ctx).Raw(`
		SELECT COALESCE((SELECT allergen_tags FROM user_food_preferences WHERE user_id = ? LIMIT 1), '[]'::jsonb)::text`, userID).Scan(&raw).Error; err != nil {
		return "", err
	}
	var userTags []string
	_ = json.Unmarshal([]byte(raw), &userTags)
	if len(userTags) == 0 {
		return "", nil
	}
	var rows []struct {
		Name string `gorm:"column:name"`
		Tags string `gorm:"column:tags"`
	}
	if err := r.db.WithContext(ctx).Raw(`
		SELECT name, COALESCE(array_to_json(allergens), '[]')::text AS tags FROM products WHERE id IN ?`, productIDs).Scan(&rows).Error; err != nil {
		return "", err
	}
	for _, p := range rows {
		var pt []string
		_ = json.Unmarshal([]byte(p.Tags), &pt)
		if c := Conflicts(pt, userTags); len(c) > 0 {
			return fmt.Sprintf("%s (%s)", p.Name, strings.Join(c, ",")), nil
		}
	}
	return "", nil
}

// ── Replenishment rules ─────────────────────────────────────────────

type dueRule struct {
	ID          uuid.UUID `gorm:"column:id"`
	UserID      uuid.UUID `gorm:"column:user_id"`
	MerchantID  uuid.UUID `gorm:"column:merchant_id"`
	ProductID   uuid.UUID `gorm:"column:product_id"`
	ProductName string    `gorm:"column:product_name"`
	Quantity    int       `gorm:"column:quantity"`
	IntervalDay int       `gorm:"column:interval_days"`
	AutoOrder   bool      `gorm:"column:auto_order"`
}

func (r *Runner) runReplenish(ctx context.Context) {
	var rules []dueRule
	err := r.db.WithContext(ctx).Raw(`
		UPDATE replenish_rules SET next_due_at = now() + interval '20 minutes'
		WHERE id IN (
			SELECT id FROM replenish_rules WHERE is_active = true AND next_due_at <= now()
			ORDER BY next_due_at LIMIT 50 FOR UPDATE SKIP LOCKED
		)
		RETURNING id, user_id, merchant_id, product_id, product_name, quantity, interval_days, auto_order`).Scan(&rules).Error
	if err != nil {
		r.log.Error("subscriptions: replenish claim failed", zap.Error(err))
		return
	}
	for _, ru := range rules {
		if ctx.Err() != nil {
			return
		}
		next := r.now().AddDate(0, 0, ru.IntervalDay)
		if !ru.AutoOrder {
			// Suggestion only: never spend money the user has not pre-approved.
			_ = r.db.WithContext(ctx).Exec(`UPDATE replenish_rules SET next_due_at = ? WHERE id = ?`, next, ru.ID).Error
			r.notify.Notify(ctx, ru.UserID, "replenish_suggestion", "Time to restock?",
				fmt.Sprintf("You usually reorder %s about now. Ask the AI assistant to order it again.", ru.ProductName),
				map[string]interface{}{"product_id": ru.ProductID.String(), "merchant_id": ru.MerchantID.String()})
			continue
		}
		if bad, aerr := r.allergenConflict(ctx, ru.UserID, []uuid.UUID{ru.ProductID}); aerr != nil || bad != "" {
			_ = r.db.WithContext(ctx).Exec(`UPDATE replenish_rules SET is_active = false WHERE id = ?`, ru.ID).Error
			continue
		}
		var addr struct {
			Addr string  `gorm:"column:full_address"`
			Lat  float64 `gorm:"column:lat"`
			Lng  float64 `gorm:"column:lng"`
		}
		_ = r.db.WithContext(ctx).Raw(`
			SELECT full_address, COALESCE(ST_Y(location::geometry),0) AS lat, COALESCE(ST_X(location::geometry),0) AS lng
			FROM user_addresses WHERE user_id = ? AND deleted_at IS NULL ORDER BY is_default DESC, created_at DESC LIMIT 1`, ru.UserID).Scan(&addr).Error
		if addr.Addr == "" {
			_ = r.db.WithContext(ctx).Exec(`UPDATE replenish_rules SET next_due_at = ? WHERE id = ?`, r.now().Add(24*time.Hour), ru.ID).Error
			continue
		}
		o, oerr := r.orders.CreateOrder(ctx, ru.UserID, &order.CreateOrderRequest{
			MerchantID: ru.MerchantID, OrderType: order.OrderTypeFood, PaymentMethod: order.PaymentMethodCOD,
			DeliveryAddress: addr.Addr, DeliveryLat: addr.Lat, DeliveryLng: addr.Lng,
			SpecialInstructions: "Auto replenish: " + ru.ProductName,
			IdempotencyKey:      fmt.Sprintf("rep-%s-%s", ru.ID, r.now().In(r.loc).Format("20060102")),
			Items:               []order.OrderItemRequest{{ProductID: ru.ProductID, ItemName: ru.ProductName, Quantity: ru.Quantity}},
		}, "", "kazi-replenish-worker")
		if oerr != nil {
			_ = r.db.WithContext(ctx).Exec(`UPDATE replenish_rules SET next_due_at = ? WHERE id = ?`, r.now().Add(6*time.Hour), ru.ID).Error
			r.log.Warn("subscriptions: replenish order failed", zap.String("rule", ru.ID.String()), zap.Error(oerr))
			continue
		}
		_ = r.db.WithContext(ctx).Exec(`UPDATE replenish_rules SET next_due_at = ?, last_ordered_at = now() WHERE id = ?`, next, ru.ID).Error
		r.notify.Notify(ctx, ru.UserID, "replenish_order", "Auto-reorder placed",
			fmt.Sprintf("%s was reordered automatically (order #%s).", ru.ProductName, o.OrderNumber),
			map[string]interface{}{"order_id": o.ID.String()})
	}
}

func truncate(s string, n int) string {
	rs := []rune(s)
	if len(rs) <= n {
		return s
	}
	return string(rs[:n])
}

