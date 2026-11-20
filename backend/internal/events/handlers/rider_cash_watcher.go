package handlers

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

const defaultRiderCashMaxHours = 24

// RunCashCheck alerts admins (at most once a day per rider) about riders who have been holding
// platform cash (COD / cash rides) longer than finance.rider_cash_max_hours without depositing it.
func (w *DispatchWatcher) RunCashCheck(ctx context.Context) {
	if w.notifier == nil {
		return
	}
	admins := w.notifier.AdminRecipients(ctx)
	if len(admins) == 0 {
		return
	}

	maxHours := defaultRiderCashMaxHours
	var raw string
	if err := w.db.WithContext(ctx).Raw(`SELECT value FROM system_settings WHERE key = 'finance.rider_cash_max_hours' LIMIT 1`).Scan(&raw).Error; err == nil {
		if n, perr := strconv.Atoi(strings.Trim(strings.TrimSpace(raw), `"`)); perr == nil && n > 0 {
			maxHours = n
		}
	}

	var rows []struct {
		RiderID uuid.UUID `gorm:"column:rider_id"`
		Name    string    `gorm:"column:name"`
		Cash    int64     `gorm:"column:cash"`
		Hours   int       `gorm:"column:hours"`
	}
	if err := w.db.WithContext(ctx).Raw(`
		SELECT h.rider_id,
		       COALESCE(NULLIF(u.full_name, ''), h.rider_id::text) AS name,
		       h.collected_cash::bigint AS cash,
		       (EXTRACT(EPOCH FROM (now() - MIN(x.ts))) / 3600)::int AS hours
		FROM rider_cash_limits h
		JOIN drivers d ON d.id = h.rider_id
		LEFT JOIN users u ON u.id = d.user_id
		JOIN LATERAL (
			SELECT o.delivered_at AS ts FROM orders o
			WHERE o.driver_id = h.rider_id AND o.payment_method = 'cod' AND o.status = 'delivered'
			  AND o.delivered_at > COALESCE(h.last_deposit_at, '-infinity'::timestamptz)
			UNION ALL
			SELECT r.completed_at FROM ride_trips r
			WHERE r.driver_id = h.rider_id AND r.status = 'completed'
			  AND COALESCE(LOWER(r.payment_method), 'cash') = 'cash'
			  AND r.completed_at > COALESCE(h.last_deposit_at, '-infinity'::timestamptz)
		) x ON true
		WHERE h.collected_cash > 0
		GROUP BY h.rider_id, u.full_name, h.collected_cash
		HAVING MIN(x.ts) < now() - make_interval(hours => ?)
		LIMIT 100`, maxHours).Scan(&rows).Error; err != nil {
		w.log.Warn("rider cash watcher query failed")
		return
	}

	for _, r := range rows {
		// firstTime holds the key for 24h, so each rider is re-alerted at most daily.
		if !w.firstTime(ctx, "cash:stale:"+r.RiderID.String()) {
			continue
		}
		w.notifier.NotifyMany(ctx, admins, "ADMIN_CASH_ALERT",
			"💰 রাইডারের কাছে নগদ টাকা জমে আছে | Rider holding cash",
			fmt.Sprintf("%s — ৳%.2f প্রায় %d ঘণ্টা ধরে জমা দেননি। | has held ৳%.2f for about %d hours without depositing.",
				r.Name, float64(r.Cash)/100, r.Hours, float64(r.Cash)/100, r.Hours),
			map[string]interface{}{
				"entity_type": "rider_cash", "entity_id": r.RiderID.String(),
				"hours": r.Hours, "cash": r.Cash, "link": "/admin/finance",
				"checked_at": time.Now().UTC().Format(time.RFC3339),
			})
	}
}
