package notification

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// RealtimeChannel is the Redis pub/sub channel that carries realtime notification
// frames from out-of-process producers (the Kafka worker) to the API process, which
// owns the live WebSocket connections.
const RealtimeChannel = "kazi:notif:realtime"

type realtimeEnvelope struct {
	UserID string          `json:"user_id"`
	Frame  json.RawMessage `json:"frame"`
}

// PublishRealtime publishes a WebSocket frame for a user to every API instance.
// It is fire-and-forget: the notification is already persisted, so a lost realtime
// frame only delays the user until their next poll.
func PublishRealtime(ctx context.Context, rdb *redis.Client, userID uuid.UUID, msg NotifWSMessage) {
	if rdb == nil || userID == uuid.Nil {
		return
	}
	frame, err := json.Marshal(msg)
	if err != nil {
		return
	}
	payload, err := json.Marshal(realtimeEnvelope{UserID: userID.String(), Frame: frame})
	if err != nil {
		return
	}
	_ = rdb.Publish(ctx, RealtimeChannel, payload).Err()
}

// StartRedisBridge subscribes to RealtimeChannel and forwards frames to locally
// connected WebSocket clients. It returns immediately; the loop stops with ctx.
func (h *NotificationHub) StartRedisBridge(ctx context.Context) {
	if h.rdb == nil {
		return
	}
	go func() {
		for ctx.Err() == nil {
			sub := h.rdb.Subscribe(ctx, RealtimeChannel)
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
					var env realtimeEnvelope
					if json.Unmarshal([]byte(m.Payload), &env) != nil {
						continue
					}
					uid, err := uuid.Parse(env.UserID)
					if err != nil {
						continue
					}
					h.SendToUser(uid, env.Frame)
				}
			}
			_ = sub.Close()
			select { // resubscribe after a short backoff if the connection dropped
			case <-ctx.Done():
				return
			case <-time.After(2 * time.Second):
			}
		}
	}()
}
