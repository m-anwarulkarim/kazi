package handlers

import (
	"context"
	"fmt"
	"net/url"
	"strings"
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
		seen:                make(map[string]time.Time),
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
	ID      uuid.UUID
	Label   string
	Detail  string
	AgeSecs int64
}

// dispatchEscalateEvery is how long a booking must stay stuck before admins are alerted AGAIN
// (up to dispatchMaxEscalations extra times) so a missed first alert cannot hide a stuck booking for 24h.
const (
	dispatchEscalateEvery  = 30 * time.Minute
	dispatchMaxEscalations = 3
)

// escalationLevel returns 0 for the first alert window, then 1, 2, 3 every dispatchEscalateEvery.
func escalationLevel(age, after time.Duration) int {
	if age <= after {
		return 0
	}
	lvl := int((age - after) / dispatchEscalateEvery)
	if lvl > dispatchMaxEscalations {
		lvl = dispatchMaxEscalations
	}
	return lvl
}

// dispatchAlertLink deep-links an alert to the exact booking on the dispatch board.
func dispatchAlertLink(tab, ref string) string {
	if ref == "" {
		return "/admin/dispatch?tab=" + tab
	}
	return "/admin/dispatch?tab=" + tab + "&q=" + url.QueryEscape(ref)
}

type watchRule struct {
	kind    string
	tab     string // orders | rides | parcels
	noun    string // "বাংলা | English"
	problem string // "বাংলা | English"
	after   time.Duration
	query   string // must select id, label, detail, age_secs; a single ? = threshold seconds
}

func (w *DispatchWatcher) rules() []watchRule {
	return []watchRule{
		{
			// pickup / dine-in orders never need a rider, so they are excluded
			kind: "order:unassigned", tab: "orders",
			noun: "খাবার অর্ডার | Food order", problem: "রাইডার পাওয়া যায়নি | no rider found",
			after: w.OrderAfter,
			query: `SELECT id, order_number AS label, '' AS detail, EXTRACT(EPOCH FROM (now() - created_at))::bigint AS age_secs FROM orders
				WHERE driver_id IS NULL AND status IN ('confirmed','preparing','ready')
				  AND COALESCE(order_type, 'delivery') IN ('delivery','scheduled')
				  AND created_at < now() - make_interval(secs => ?) AND created_at > now() - interval '6 hours'
				  AND (scheduled_at IS NULL OR scheduled_at <= now())
				ORDER BY created_at LIMIT 50`,
		},
		{
			kind: "order:stuck_pickup", tab: "orders",
			noun: "খাবার অর্ডার | Food order", problem: "রাইডার গ্রহণ করার পর দীর্ঘক্ষণ পিকআপ হয়নি | the rider accepted but has not picked it up for a long time",
			after: w.OrderAcceptedAfter,
			query: `SELECT id, order_number AS label, '' AS detail, EXTRACT(EPOCH FROM (now() - updated_at))::bigint AS age_secs FROM orders
				WHERE driver_id IS NOT NULL AND status IN ('confirmed','preparing','ready')
				  AND updated_at < now() - make_interval(secs => ?) AND created_at > now() - interval '24 hours'
				ORDER BY updated_at LIMIT 50`,
		},
		{
			// 'on_the_way' is the status after pickup in the order flow — it was missing before
			kind: "order:stuck_delivery", tab: "orders",
			noun: "খাবার অর্ডার | Food order", problem: "পিকআপের পর দীর্ঘক্ষণ ডেলিভারি সম্পন্ন হয়নি | picked up but not delivered for a long time",
			after: w.OrderPickedUpAfter,
			query: `SELECT id, order_number AS label, '' AS detail, EXTRACT(EPOCH FROM (now() - updated_at))::bigint AS age_secs FROM orders
				WHERE driver_id IS NOT NULL AND status IN ('picked_up','on_the_way')
				  AND updated_at < now() - make_interval(secs => ?) AND created_at > now() - interval '24 hours'
				ORDER BY updated_at LIMIT 50`,
		},
		{
			kind: "ride:unassigned", tab: "rides",
			noun: "রাইড | Ride", problem: "ড্রাইভার পাওয়া যায়নি | no driver found",
			after: w.RideAfter,
			query: `SELECT id, 'RID-' || UPPER(LEFT(id::text, 8)) AS label, COALESCE(pickup_address, '') AS detail,
				       EXTRACT(EPOCH FROM (now() - created_at))::bigint AS age_secs FROM ride_trips
				WHERE driver_id IS NULL AND status = 'requested'
				  AND created_at < now() - make_interval(secs => ?) AND created_at > now() - interval '2 hours'
				ORDER BY created_at LIMIT 50`,
		},
		{
			kind: "ride:stuck_start", tab: "rides",
			noun: "রাইড | Ride", problem: "ড্রাইভার গ্রহণ করার পর দীর্ঘক্ষণ যাত্রা শুরু করেনি | the driver accepted but has not started the trip",
			after: w.RideAcceptedAfter,
			query: `SELECT id, 'RID-' || UPPER(LEFT(id::text, 8)) AS label, COALESCE(pickup_address, '') AS detail,
				       EXTRACT(EPOCH FROM (now() - COALESCE(accepted_at, requested_at, created_at)))::bigint AS age_secs FROM ride_trips
				WHERE driver_id IS NOT NULL AND status IN ('accepted','driver_arriving')
				  AND COALESCE(accepted_at, requested_at, created_at) < now() - make_interval(secs => ?) AND created_at > now() - interval '6 hours'
				ORDER BY created_at LIMIT 50`,
		},
		{
			kind: "parcel:unassigned", tab: "parcels",
			noun: "পার্সেল | Parcel", problem: "রাইডার পাওয়া যায়নি | no rider found",
			after: w.ParcelAfter,
			query: `SELECT id, tracking_code AS label, COALESCE(pickup_address, '') AS detail, EXTRACT(EPOCH FROM (now() - created_at))::bigint AS age_secs FROM parcel_orders
				WHERE driver_id IS NULL AND status = 'placed'
				  AND created_at < now() - make_interval(secs => ?) AND created_at > now() - interval '6 hours'
				ORDER BY created_at LIMIT 50`,
		},
		{
			kind: "parcel:stuck_pickup", tab: "parcels",
			noun: "পার্সেল | Parcel", problem: "রাইডার গ্রহণ করার পর দীর্ঘক্ষণ পিকআপ হয়নি | the rider accepted but has not picked it up",
			after: w.ParcelAcceptedAfter,
			query: `SELECT id, tracking_code AS label, COALESCE(pickup_address, '') AS detail, EXTRACT(EPOCH FROM (now() - updated_at))::bigint AS age_secs FROM parcel_orders
				WHERE driver_id IS NOT NULL AND status = 'rider_assigned'
				  AND updated_at < now() - make_interval(secs => ?) AND created_at > now() - interval '24 hours'
				ORDER BY updated_at LIMIT 50`,
		},
	}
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
	for _, rule := range w.rules() {
		var rows []stuckRow
		if err := w.db.WithContext(ctx).Raw(rule.query, rule.after.Seconds()).Scan(&rows).Error; err != nil {
			// one failing rule must not silence the others — log and move on
			if w.log != nil {
				w.log.Error("dispatch watcher query failed", zap.String("rule", rule.kind), zap.Error(err))
			}
			continue
		}
		w.alert(ctx, admins, rule, rows)
	}
}

func (w *DispatchWatcher) alert(ctx context.Context, admins []uuid.UUID, rule watchRule, rows []stuckRow) {
	for _, r := range rows {
		level := escalationLevel(time.Duration(r.AgeSecs)*time.Second, rule.after)
		if !w.firstTime(ctx, fmt.Sprintf("%s:%s:%d", rule.kind, r.ID.String(), level)) {
			continue
		}
		mins := int(r.AgeSecs / 60)
		title := fmt.Sprintf("⚠️ %s আটকে আছে | %s needs attention", bnPart(rule.noun), enPart(rule.noun))
		if level > 0 {
			title = fmt.Sprintf("🔴 %s এখনও আটকে | %s is still stuck", bnPart(rule.noun), enPart(rule.noun))
		}
		ref := r.Label
		if r.Detail != "" {
			ref = fmt.Sprintf("%s (%s)", r.Label, r.Detail)
		}
		body := fmt.Sprintf("%s %s — %s (%d মিনিট ধরে)। ডিসপ্যাচ প্যানেল থেকে চেক বা রি-অ্যাসাইন করুন। | %s %s — %s (for %d min). Check or reassign it from the dispatch board.",
			bnPart(rule.noun), ref, bnPart(rule.problem), mins,
			enPart(rule.noun), ref, enPart(rule.problem), mins)
		w.notifier.NotifyMany(ctx, admins, "ADMIN_DISPATCH_ALERT", title, body,
			map[string]interface{}{
				"entity_type": rule.kind, "entity_id": r.ID.String(),
				"escalation": level, "waiting_minutes": mins,
				"link": dispatchAlertLink(rule.tab, r.Label),
			})
	}
}

// bnPart / enPart split a "বাংলা | English" literal.
func bnPart(s string) string { return strings.TrimSpace(strings.SplitN(s, "|", 2)[0]) }

func enPart(s string) string {
	parts := strings.SplitN(s, "|", 2)
	if len(parts) < 2 {
		return strings.TrimSpace(parts[0])
	}
	return strings.TrimSpace(parts[1])
}
