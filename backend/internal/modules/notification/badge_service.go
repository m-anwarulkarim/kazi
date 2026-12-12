package notification

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// BadgeCounts holds real-time nav badge counts for each user role.
type BadgeCounts struct {
	// Admin global counts
	PendingOrders       int64 `json:"pending_orders,omitempty"`
	PendingWithdrawals  int64 `json:"pending_withdrawals,omitempty"`
	PendingMerchantApps    int64 `json:"pending_merchant_apps,omitempty"`
	PendingMerchantChanges int64 `json:"pending_merchant_changes,omitempty"`
	PendingRiderApps       int64 `json:"pending_rider_apps,omitempty"`
	OpenTickets         int64 `json:"open_tickets,omitempty"`
	PendingRefunds      int64 `json:"pending_refunds,omitempty"`

	// Merchant-scoped counts
	MerchantOrders     int64 `json:"merchant_orders,omitempty"`
	MerchantWithdrawal int64 `json:"merchant_withdrawal,omitempty"`

	// Rider-scoped counts
	ActiveRuns     int64 `json:"active_runs,omitempty"`
	PendingCashout int64 `json:"pending_cashout,omitempty"`
}

// BadgeWSMessage is sent over the existing WebSocket hub for real-time badge updates.
type BadgeWSMessage struct {
	Type   string      `json:"type"` // always "badge_update"
	Counts BadgeCounts `json:"counts"`
}

// BadgeBroadcastChannel is the Redis pub/sub channel for role-scoped badge broadcasts.
const BadgeBroadcastChannel = "kazi:badge:broadcast"

// BadgeService computes, caches, and broadcasts nav badge counts.
type BadgeService struct {
	db  *gorm.DB
	rdb *redis.Client
	hub *NotificationHub
}

// NewBadgeService creates a new BadgeService.
func NewBadgeService(db *gorm.DB, rdb *redis.Client, hub *NotificationHub) *BadgeService {
	return &BadgeService{db: db, rdb: rdb, hub: hub}
}

func badgeCacheKey(role, id string) string {
	return fmt.Sprintf("badge:%s:%s", role, id)
}

// GetAdminCounts returns badge counts for the admin panel (global across all merchants/riders).
func (s *BadgeService) GetAdminCounts(ctx context.Context) (BadgeCounts, error) {
	cacheKey := badgeCacheKey("admin", "global")
	if s.rdb != nil {
		if val, err := s.rdb.Get(ctx, cacheKey).Result(); err == nil {
			var c BadgeCounts
			if json.Unmarshal([]byte(val), &c) == nil {
				return c, nil
			}
		}
	}

	var counts BadgeCounts
	if s.db == nil {
		return counts, nil
	}

	type row struct{ Count int64 }
	var r row

	s.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) AS count FROM orders WHERE status IN ('placed','pending') AND archived_at IS NULL`,
	).Scan(&r)
	counts.PendingOrders = r.Count

	s.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) AS count FROM merchant_payouts WHERE status = 'pending'`,
	).Scan(&r)
	counts.PendingWithdrawals = r.Count

	r.Count = 0
	s.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) AS count FROM driver_onboarding_applications WHERE status IN ('pending','documents_uploaded') AND archived_at IS NULL`,
	).Scan(&r)
	counts.PendingRiderApps = r.Count

	r.Count = 0
	s.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) AS count FROM merchant_onboarding_applications WHERE status IN ('pending','documents_uploaded','under_review','changes_requested') AND archived_at IS NULL`,
	).Scan(&r)
	counts.PendingMerchantApps = r.Count

	r.Count = 0
	s.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) AS count FROM merchant_change_requests WHERE status = 'pending'`,
	).Scan(&r)
	counts.PendingMerchantChanges = r.Count

	s.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) AS count FROM support_tickets WHERE status = 'open'`,
	).Scan(&r)
	counts.OpenTickets = r.Count

	s.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) AS count FROM refund_claims WHERE status = 'pending'`,
	).Scan(&r)
	counts.PendingRefunds = r.Count

	s.setCacheJSON(ctx, cacheKey, counts, 8*time.Second)
	return counts, nil
}

// GetMerchantCounts returns badge counts scoped to a specific merchant.
func (s *BadgeService) GetMerchantCounts(ctx context.Context, merchantID uuid.UUID) (BadgeCounts, error) {
	cacheKey := badgeCacheKey("merchant", merchantID.String())
	if s.rdb != nil {
		if val, err := s.rdb.Get(ctx, cacheKey).Result(); err == nil {
			var c BadgeCounts
			if json.Unmarshal([]byte(val), &c) == nil {
				return c, nil
			}
		}
	}

	var counts BadgeCounts
	if s.db == nil {
		return counts, nil
	}

	type row struct{ Count int64 }
	var r row

	s.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) AS count FROM orders WHERE merchant_id = ? AND status IN ('placed','pending') AND archived_at IS NULL`,
		merchantID,
	).Scan(&r)
	counts.MerchantOrders = r.Count

	s.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) AS count FROM merchant_payouts WHERE merchant_id = ? AND status = 'pending'`,
		merchantID,
	).Scan(&r)
	counts.MerchantWithdrawal = r.Count

	s.setCacheJSON(ctx, cacheKey, counts, 8*time.Second)
	return counts, nil
}

// GetRiderCounts returns badge counts scoped to a specific rider (by user_id).
func (s *BadgeService) GetRiderCounts(ctx context.Context, riderUserID uuid.UUID) (BadgeCounts, error) {
	cacheKey := badgeCacheKey("rider", riderUserID.String())
	if s.rdb != nil {
		if val, err := s.rdb.Get(ctx, cacheKey).Result(); err == nil {
			var c BadgeCounts
			if json.Unmarshal([]byte(val), &c) == nil {
				return c, nil
			}
		}
	}

	var counts BadgeCounts
	if s.db == nil {
		return counts, nil
	}

	type row struct{ Count int64 }
	var r row

	s.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) AS count FROM orders WHERE driver_id = ? AND status IN ('ready','picked_up') AND archived_at IS NULL`,
		riderUserID,
	).Scan(&r)
	counts.ActiveRuns = r.Count

	s.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) AS count FROM driver_cashout_requests WHERE driver_id = ? AND status = 'pending'`,
		riderUserID,
	).Scan(&r)
	counts.PendingCashout = r.Count

	s.setCacheJSON(ctx, cacheKey, counts, 8*time.Second)
	return counts, nil
}

// InvalidateAdminCache removes the admin badge cache, forcing the next read to query the DB.
func (s *BadgeService) InvalidateAdminCache(ctx context.Context) {
	if s.rdb != nil {
		s.rdb.Del(ctx, badgeCacheKey("admin", "global"))
	}
}

// InvalidateMerchantCache removes the cache for a specific merchant.
func (s *BadgeService) InvalidateMerchantCache(ctx context.Context, merchantID uuid.UUID) {
	if s.rdb != nil {
		s.rdb.Del(ctx, badgeCacheKey("merchant", merchantID.String()))
	}
}

// InvalidateRiderCache removes the cache for a specific rider.
func (s *BadgeService) InvalidateRiderCache(ctx context.Context, riderUserID uuid.UUID) {
	if s.rdb != nil {
		s.rdb.Del(ctx, badgeCacheKey("rider", riderUserID.String()))
	}
}

// BroadcastAdminBadge invalidates the admin cache, re-fetches counts, and publishes a
// badge_update WebSocket frame via the Redis bridge, which delivers it to admins only.
func (s *BadgeService) BroadcastAdminBadge(ctx context.Context) {
	s.InvalidateAdminCache(ctx)
	counts, err := s.GetAdminCounts(ctx)
	if err != nil {
		return
	}
	frame, err := json.Marshal(BadgeWSMessage{Type: "badge_update", Counts: counts})
	if err != nil {
		return
	}
	if s.rdb != nil {
		payload, _ := json.Marshal(map[string]interface{}{
			"broadcast_role": "admin",
			"frame":          json.RawMessage(frame),
		})
		s.rdb.Publish(ctx, BadgeBroadcastChannel, payload)
	}
}

// BroadcastMerchantBadge sends updated badge counts directly to a merchant user over WebSocket.
func (s *BadgeService) BroadcastMerchantBadge(ctx context.Context, merchantID, merchantUserID uuid.UUID) {
	s.InvalidateMerchantCache(ctx, merchantID)
	counts, err := s.GetMerchantCounts(ctx, merchantID)
	if err != nil || s.hub == nil {
		return
	}
	frame, err := json.Marshal(BadgeWSMessage{Type: "badge_update", Counts: counts})
	if err != nil {
		return
	}
	s.hub.SendToUser(merchantUserID, frame)
}

// BroadcastRiderBadge sends updated badge counts directly to a rider user over WebSocket.
func (s *BadgeService) BroadcastRiderBadge(ctx context.Context, riderUserID uuid.UUID) {
	s.InvalidateRiderCache(ctx, riderUserID)
	counts, err := s.GetRiderCounts(ctx, riderUserID)
	if err != nil || s.hub == nil {
		return
	}
	frame, err := json.Marshal(BadgeWSMessage{Type: "badge_update", Counts: counts})
	if err != nil {
		return
	}
	s.hub.SendToUser(riderUserID, frame)
}

// StartAdminBadgeBridge subscribes to BadgeBroadcastChannel and delivers badge_update
// frames only to connections whose token role matches the broadcast's role.
func (h *NotificationHub) StartAdminBadgeBridge(ctx context.Context) {
	if h.rdb == nil {
		return
	}
	go func() {
		for ctx.Err() == nil {
			sub := h.rdb.Subscribe(ctx, BadgeBroadcastChannel)
			ch := sub.Channel()
		loop:
			for {
				select {
				case <-ctx.Done():
					_ = sub.Close()
					return
				case m, ok := <-ch:
					if !ok {
						break loop
					}
					var env struct {
						BroadcastRole string          `json:"broadcast_role"`
						Frame         json.RawMessage `json:"frame"`
					}
					if json.Unmarshal([]byte(m.Payload), &env) != nil {
						continue
					}
					h.SendToRole(env.BroadcastRole, []byte(env.Frame))
				}
			}
			_ = sub.Close()
			select {
			case <-ctx.Done():
				return
			case <-time.After(2 * time.Second):
			}
		}
	}()
}

func (s *BadgeService) setCacheJSON(ctx context.Context, key string, val interface{}, ttl time.Duration) {
	if s.rdb == nil {
		return
	}
	data, err := json.Marshal(val)
	if err != nil {
		return
	}
	s.rdb.Set(ctx, key, data, ttl)
}
