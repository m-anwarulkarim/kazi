package handlers

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// DispatchWatcher raises ONE alert per stuck booking to every admin when no rider has
// accepted it within a threshold. Admins are deliberately not notified of every normal
// order — at marketplace volume that would be noise — only of ones that need a human.
type DispatchWatcher struct {
	db       *gorm.DB
	rdb      *redis.Client
	notifier *Notifier
	log      *zap.Logger

	OrderAfter  time.Duration
	RideAfter   time.Duration
	ParcelAfter time.Duration

	mu   sync.Mutex
	seen map[string]time.Time // fallback dedupe when Redis is unavailable
}

func NewDispatchWatcher(db *gorm.DB, rdb *redis.Client, notifier *Notifier, log *zap.Logger) *DispatchWatcher {
	return &DispatchWatcher{
		db: db, rdb: rdb, notifier: notifier, log: log,
		OrderAfter: 10 * time.Minute, RideAfter: 3 * time.Minute, ParcelAfter: 10 * time.Minute,
		seen: make(map[string]time.Time),
	}
}

// firstTime reports whether this key has not been alerted for yet (and marks it).
func (w *DispatchWatcher) firstTime(ctx context.Context, key string) bool {
	if w.rdb != nil {
		ok, err := w.rdb.SetNX(ctx, "dispatch:alerted:"+key, 1, 24*time.Hour).Result()
		if err == nil {
			return ok
		}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	now := time.Now()
	for k, t := range w.seen { // keep the fallback map bounded
		if now.Sub(t) > 24*time.Hour {
			delete(w.seen, k)
		}
	}
	if _, dup := w.seen[key]; dup {
		return false
	}
	w.seen[key] = now
	return true
}

type stuckRow struct {
	ID    uuid.UUID
	Label string
}

// Run scans once. Call it from a ticker.
func (w *DispatchWatcher) Run(ctx context.Context) {
	if w.notifier == nil {
		return
	}
	admins := w.notifier.AdminRecipients(ctx)
	if len(admins) == 0 {
		return
	}

	var orders []stuckRow
	_ = w.db.WithContext(ctx).Raw(`
		SELECT id, order_number AS label FROM orders
		WHERE driver_id IS NULL AND status IN ('confirmed','preparing','ready')
		  AND created_at < now() - make_interval(secs => ?) AND created_at > now() - interval '6 hours'
		  AND (scheduled_at IS NULL OR scheduled_at <= now())
		LIMIT 50`, w.OrderAfter.Seconds()).Scan(&orders)
	w.alert(ctx, admins, "order", orders, "খাবার অর্ডার", "রাইডার পাওয়া যায়নি", "dispatch")

	var rides []stuckRow
	_ = w.db.WithContext(ctx).Raw(`
		SELECT id, COALESCE(pickup_address, '') AS label FROM ride_trips
		WHERE driver_id IS NULL AND status = 'requested'
		  AND created_at < now() - make_interval(secs => ?) AND created_at > now() - interval '2 hours'
		LIMIT 50`, w.RideAfter.Seconds()).Scan(&rides)
	w.alert(ctx, admins, "ride", rides, "রাইড", "ড্রাইভার পাওয়া যায়নি", "dispatch")

	var parcels []stuckRow
	_ = w.db.WithContext(ctx).Raw(`
		SELECT id, tracking_code AS label FROM parcel_orders
		WHERE driver_id IS NULL AND status = 'placed'
		  AND created_at < now() - make_interval(secs => ?) AND created_at > now() - interval '6 hours'
		LIMIT 50`, w.ParcelAfter.Seconds()).Scan(&parcels)
	w.alert(ctx, admins, "parcel", parcels, "পার্সেল", "রাইডার পাওয়া যায়নি", "dispatch")
}

func (w *DispatchWatcher) alert(ctx context.Context, admins []uuid.UUID, kind string, rows []stuckRow, noun, problem, _ string) {
	for _, r := range rows {
		if !w.firstTime(ctx, kind+":"+r.ID.String()) {
			continue
		}
		w.notifier.NotifyMany(ctx, admins, "ADMIN_DISPATCH_ALERT",
			fmt.Sprintf("⚠️ %s আটকে আছে", noun),
			fmt.Sprintf("%s %s — %s। ম্যানুয়ালি রাইডার অ্যাসাইন করুন।", noun, r.Label, problem),
			map[string]interface{}{"entity_type": kind, "entity_id": r.ID.String(), "link": "/admin/dispatch"})
	}
}
