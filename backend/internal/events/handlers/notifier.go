package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/push"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Notifier is the single delivery path for worker-originated notifications:
// persist to the notifications table -> invalidate unread cache -> realtime frame
// (Redis bridge to the API's WebSocket hub) -> FCM push to the user's devices.
type Notifier struct {
	db     *gorm.DB
	rdb    *redis.Client
	pusher push.Sender
	log    *zap.Logger
}

func NewNotifier(db *gorm.DB, rdb *redis.Client, pusher push.Sender, log *zap.Logger) *Notifier {
	return &Notifier{db: db, rdb: rdb, pusher: pusher, log: log}
}

// Notify delivers one notification to one user. It never returns an error: a
// delivery failure must not make the Kafka consumer retry the whole event.
func (n *Notifier) Notify(ctx context.Context, userID uuid.UUID, notifType, title, body string, data map[string]interface{}) {
	if n == nil || userID == uuid.Nil {
		return
	}
	dataJSON, _ := json.Marshal(data)
	now := time.Now()
	notif := &models.Notification{
		ID:        uuid.New(),
		UserID:    userID,
		Type:      notifType,
		Title:     title,
		Body:      body,
		Channel:   strPtr("push"),
		CreatedAt: now,
		SentAt:    &now,
		Data:      models.JSON(dataJSON),
	}
	if err := n.db.WithContext(ctx).Create(notif).Error; err != nil {
		n.log.Error("failed to persist notification", zap.String("user_id", userID.String()), zap.String("type", notifType), zap.Error(err))
		return
	}
	if n.rdb != nil {
		_ = n.rdb.Del(ctx, fmt.Sprintf("notif:unread:%s", userID.String())).Err()
		notification.PublishRealtime(ctx, n.rdb, userID, notification.NotifWSMessage{
			Type:      "notification",
			ID:        notif.ID.String(),
			NotifType: notifType,
			Title:     title,
			Body:      body,
			Data:      json.RawMessage(dataJSON),
			Timestamp: now.UTC().Unix(),
		})
	}
	if n.pusher != nil {
		go func() {
			pctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			var tokens []string
			if err := n.db.WithContext(pctx).Model(&models.PushToken{}).
				Where("user_id = ? AND is_active = true", userID).Pluck("token", &tokens).Error; err != nil || len(tokens) == 0 {
				return
			}
			pushData := map[string]string{"type": notifType}
			for k, v := range data {
				if s, ok := v.(string); ok {
					pushData[k] = s
				}
			}
			_ = n.pusher.SendMulti(pctx, tokens, title, body, pushData)
		}()
	}
}

// NotifyMany delivers the same notification to several users.
func (n *Notifier) NotifyMany(ctx context.Context, userIDs []uuid.UUID, notifType, title, body string, data map[string]interface{}) {
	seen := make(map[uuid.UUID]bool, len(userIDs))
	for _, id := range userIDs {
		if id == uuid.Nil || seen[id] {
			continue
		}
		seen[id] = true
		n.Notify(ctx, id, notifType, title, body, data)
	}
}

// MerchantRecipients returns the owner and active staff user IDs of a merchant.
func (n *Notifier) MerchantRecipients(ctx context.Context, merchantID uuid.UUID) []uuid.UUID {
	var ids []uuid.UUID
	_ = n.db.WithContext(ctx).Raw(`
		SELECT user_id FROM merchants WHERE id = ? AND deleted_at IS NULL
		UNION
		SELECT user_id FROM merchant_staff WHERE merchant_id = ? AND is_active = true`,
		merchantID, merchantID).Scan(&ids).Error
	return ids
}

// AdminRecipients returns every active admin / super_admin user.
func (n *Notifier) AdminRecipients(ctx context.Context) []uuid.UUID {
	var ids []uuid.UUID
	_ = n.db.WithContext(ctx).Raw(
		`SELECT id FROM users WHERE role IN ('admin','super_admin') AND deleted_at IS NULL`).Scan(&ids).Error
	return ids
}

// NearbyDriverUsers returns the user IDs of the closest verified online riders to a
// point (nearest first; riders without a known location sort last).
func (n *Notifier) NearbyDriverUsers(ctx context.Context, lat, lng float64, limit int, exclude uuid.UUID) []uuid.UUID {
	var ids []uuid.UUID
	_ = n.db.WithContext(ctx).Raw(`
		SELECT d.user_id
		FROM drivers d
		WHERE d.deleted_at IS NULL AND d.is_verified = true AND d.status = 'online' AND d.user_id <> ?
		ORDER BY CASE WHEN d.current_location IS NOT NULL
			THEN ST_Distance(d.current_location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography)
			ELSE 999999999 END ASC
		LIMIT ?`, exclude, lng, lat, limit).Scan(&ids).Error
	return ids
}
