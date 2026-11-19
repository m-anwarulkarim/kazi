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

	OrderAfter          time.Duration
	OrderAcceptedAfter  time.Duration
	OrderPickedUpAfter  time.Duration
	RideAfter           time.Duration
	RideAcceptedAfter   time.Duration
	ParcelAfter         time.Duration
	ParcelAcceptedAfter time.Duration

	mu   sync.Mutex
	seen map[string]time.Time // fallback dedupe when Redis is unavailable
}

func NewDispatchWatcher(db *gorm.DB, rdb *redis.Client, notifier *Notifier, log *zap.Logger) *DispatchWatcher {
	return &DispatchWatcher{
		db: db, rdb: rdb, notifier: notifier, log: log,
		OrderAfter:          10 * time.Minute,
		OrderAcceptedAfter:  25 * time.Minute,
		OrderPickedUpAfter:  45 * time.Minute,
		RideAfter:           3 * time.Minute,
		RideAcceptedAfter:   10 * time.Minute,
		ParcelAfter:         10 * time.Minute,
		ParcelAcceptedAfter: 25 * time.Minute,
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

	// 1. Food: Unassigned
	var orders []stuckRow
	_ = w.db.WithContext(ctx).Raw(`
		SELECT id, order_number AS label FROM orders
		WHERE driver_id IS NULL AND status IN ('confirmed','preparing','ready')
		  AND created_at < now() - make_interval(secs => ?) AND created_at > now() - interval '6 hours'
		  AND (scheduled_at IS NULL OR scheduled_at <= now())
		LIMIT 50`, w.OrderAfter.Seconds()).Scan(&orders)
	w.alert(ctx, admins, "order:unassigned", orders, "খাবার অর্ডার", "রাইডার পাওয়া যায়নি")

	// 2. Food: Accepted/Assigned but stuck before pickup
	var ordersStuckBeforePickup []stuckRow
	_ = w.db.WithContext(ctx).Raw(`
		SELECT id, order_number AS label FROM orders
		WHERE driver_id IS NOT NULL AND status IN ('confirmed','preparing','ready')
		  AND updated_at < now() - make_interval(secs => ?) AND created_at > now() - interval '24 hours'
		LIMIT 50`, w.OrderAcceptedAfter.Seconds()).Scan(&ordersStuckBeforePickup)
	w.alert(ctx, admins, "order:stuck_pickup", ordersStuckBeforePickup, "খাবার অর্ডার", "রাইডার গ্রহণ করার পর দীর্ঘক্ষণ পিকআপ হয়নি")

	// 3. Food: Picked up but stuck before delivery
	var ordersStuckInDelivery []stuckRow
	_ = w.db.WithContext(ctx).Raw(`
		SELECT id, order_number AS label FROM orders
		WHERE driver_id IS NOT NULL AND status = 'picked_up'
		  AND updated_at < now() - make_interval(secs => ?) AND created_at > now() - interval '24 hours'
		LIMIT 50`, w.OrderPickedUpAfter.Seconds()).Scan(&ordersStuckInDelivery)
	w.alert(ctx, admins, "order:stuck_delivery", ordersStuckInDelivery, "খাবার অর্ডার", "পিকআপের পর দীর্ঘক্ষণ ডেলিভারি সম্পন্ন হয়নি")

	// 4. Ride: Unassigned
	var rides []stuckRow
	_ = w.db.WithContext(ctx).Raw(`
		SELECT id, COALESCE(pickup_address, '') AS label FROM ride_trips
		WHERE driver_id IS NULL AND status = 'requested'
		  AND created_at < now() - make_interval(secs => ?) AND created_at > now() - interval '2 hours'
		LIMIT 50`, w.RideAfter.Seconds()).Scan(&rides)
	w.alert(ctx, admins, "ride:unassigned", rides, "রাইড", "ড্রাইভার পাওয়া যায়নি")

	// 5. Ride: Accepted but trip not started
	var ridesStuckBeforeStart []stuckRow
	_ = w.db.WithContext(ctx).Raw(`
		SELECT id, COALESCE(pickup_address, '') AS label FROM ride_trips
		WHERE driver_id IS NOT NULL AND status IN ('accepted','driver_arriving')
		  AND updated_at < now() - make_interval(secs => ?) AND created_at > now() - interval '6 hours'
		LIMIT 50`, w.RideAcceptedAfter.Seconds()).Scan(&ridesStuckBeforeStart)
	w.alert(ctx, admins, "ride:stuck_start", ridesStuckBeforeStart, "রাইড", "ড্রাইভার গ্রহণ করার পর দীর্ঘক্ষণ যাত্রা শুরু করেনি")

	// 6. Parcel: Unassigned
	var parcels []stuckRow
	_ = w.db.WithContext(ctx).Raw(`
		SELECT id, tracking_code AS label FROM parcel_orders
		WHERE driver_id IS NULL AND status = 'placed'
		  AND created_at < now() - make_interval(secs => ?) AND created_at > now() - interval '6 hours'
		LIMIT 50`, w.ParcelAfter.Seconds()).Scan(&parcels)
	w.alert(ctx, admins, "parcel:unassigned", parcels, "পার্সেল", "রাইডার পাওয়া যায়নি")

	// 7. Parcel: Accepted but not picked up
	var parcelsStuckBeforePickup []stuckRow
	_ = w.db.WithContext(ctx).Raw(`
		SELECT id, tracking_code AS label FROM parcel_orders
		WHERE driver_id IS NOT NULL AND status = 'rider_assigned'
		  AND updated_at < now() - make_interval(secs => ?) AND created_at > now() - interval '24 hours'
		LIMIT 50`, w.ParcelAcceptedAfter.Seconds()).Scan(&parcelsStuckBeforePickup)
	w.alert(ctx, admins, "parcel:stuck_pickup", parcelsStuckBeforePickup, "পার্সেল", "রাইডার গ্রহণ করার পর দীর্ঘক্ষণ পিকআপ হয়নি")
}

func (w *DispatchWatcher) alert(ctx context.Context, admins []uuid.UUID, kind string, rows []stuckRow, noun, problem string) {
	for _, r := range rows {
		if !w.firstTime(ctx, kind+":"+r.ID.String()) {
			continue
		}
		w.notifier.NotifyMany(ctx, admins, "ADMIN_DISPATCH_ALERT",
			fmt.Sprintf("⚠️ %s আটকে আছে", noun),
			fmt.Sprintf("%s %s — %s। ডিসপ্যাচ প্যানেল থেকে চেক বা রি-অ্যাসাইন করুন।", noun, r.Label, problem),
			map[string]interface{}{"entity_type": kind, "entity_id": r.ID.String(), "link": "/admin/dispatch"})
	}
}
