package platform

import (
	"context"
	"log"
	"time"
)

// The dispatch board is told that something changed, never what: the frame carries no data,
// and the board re-reads through its own authorised endpoint.
const (
	dispatchChangedFrame  = `{"type":"dispatch_changed"}`
	dispatchWatchInterval = 3 * time.Second
	dispatchWatchTimeout  = 2 * time.Second
)

// A fingerprint of every unfinished job's status and rider. Watching the table itself catches
// every writer (apps, workers, admin) without each of them having to announce its change.
// The status lists are the unfinished ones, so the status indexes apply.
const dispatchFingerprintSQL = `
	SELECT CONCAT_WS('|',
		(SELECT CONCAT(COUNT(*), ':', COALESCE(SUM(hashtext(CONCAT(id, status, driver_id))::bigint), 0))
		   FROM orders WHERE status IN ('pending', 'confirmed', 'preparing', 'ready', 'picked_up', 'on_the_way')),
		(SELECT CONCAT(COUNT(*), ':', COALESCE(SUM(hashtext(CONCAT(id, status, driver_id))::bigint), 0))
		   FROM ride_trips WHERE status IN ('requested', 'accepted', 'driver_arriving', 'in_progress')),
		(SELECT CONCAT(COUNT(*), ':', COALESCE(SUM(hashtext(CONCAT(id, status, driver_id))::bigint), 0))
		   FROM parcel_orders WHERE status IN ('placed', 'rider_assigned', 'picked_up', 'in_transit'))
	)`

// dispatchWatch remembers the last fingerprint. The first one after a reset is only a baseline.
type dispatchWatch struct{ last string }

func (w *dispatchWatch) changed(current string) bool {
	moved := w.last != "" && current != w.last
	w.last = current
	return moved
}

// StartDispatchWatcher signals admins connected to this instance when the board changes.
// It runs no query while no admin is connected.
func (h *Handler) StartDispatchWatcher(ctx context.Context) {
	if h.notifHub == nil || h.db == nil {
		return
	}
	go func() {
		ticker := time.NewTicker(dispatchWatchInterval)
		defer ticker.Stop()
		var watch dispatchWatch
		failing := false
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			if !h.notifHub.HasRole("admin") {
				watch = dispatchWatch{}
				continue
			}
			queryCtx, cancel := context.WithTimeout(ctx, dispatchWatchTimeout)
			var fingerprint string
			err := h.db.WithContext(queryCtx).Raw(dispatchFingerprintSQL).Scan(&fingerprint).Error
			cancel()
			if err != nil {
				if !failing { // once per outage, not every tick
					log.Printf("[dispatch] change watcher failed: %v", err)
				}
				failing = true
				continue
			}
			failing = false
			if watch.changed(fingerprint) {
				h.notifHub.SendToRole("admin", []byte(dispatchChangedFrame))
			}
		}
	}()
}
