package notification

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/push"
	"github.com/redis/go-redis/v9"
)

type NotificationService interface {
	GetNotifications(ctx context.Context, userID uuid.UUID, limit, offset int) (*NotificationListResponse, error)
	MarkAsRead(ctx context.Context, id, userID uuid.UUID) error
	MarkAllAsRead(ctx context.Context, userID uuid.UUID) error
	GetUnreadCount(ctx context.Context, userID uuid.UUID) (int64, error)
	SendNotification(ctx context.Context, req *CreateNotificationRequest) (*models.Notification, error)
	GetPreferences(ctx context.Context, userID uuid.UUID) (*models.NotificationPreference, error)
	UpdatePreferences(ctx context.Context, userID uuid.UUID, req *UpdatePreferencesRequest) (*models.NotificationPreference, error)
	RegisterPushToken(ctx context.Context, userID uuid.UUID, req *RegisterPushTokenRequest) error
	RemovePushToken(ctx context.Context, token string) error
}

type notificationService struct {
	repo   NotificationRepository
	rdb    *redis.Client
	pusher push.Sender
	hub    *NotificationHub
}

func NewNotificationService(repo NotificationRepository, rdb *redis.Client) NotificationService {
	return &notificationService{repo: repo, rdb: rdb}
}

func NewNotificationServiceWithPush(repo NotificationRepository, rdb *redis.Client, pusher push.Sender) NotificationService {
	return &notificationService{repo: repo, rdb: rdb, pusher: pusher}
}

func NewNotificationServiceFull(repo NotificationRepository, rdb *redis.Client, pusher push.Sender, hub *NotificationHub) NotificationService {
	return &notificationService{repo: repo, rdb: rdb, pusher: pusher, hub: hub}
}

func unreadCacheKey(userID uuid.UUID) string {
	return fmt.Sprintf("notif:unread:%s", userID.String())
}

func (s *notificationService) invalidateUnreadCache(ctx context.Context, userID uuid.UUID) {
	if s.rdb != nil {
		s.rdb.Del(ctx, unreadCacheKey(userID))
	}
}

func (s *notificationService) GetNotifications(ctx context.Context, userID uuid.UUID, limit, offset int) (*NotificationListResponse, error) {
	if limit <= 0 {
		limit = 20
	}

	notifications, total, err := s.repo.GetByUserID(ctx, userID, limit, offset)
	if err != nil {
		return nil, err
	}

	return &NotificationListResponse{
		Notifications: notifications,
		Total:         total,
		Limit:         limit,
		Offset:        offset,
	}, nil
}

func (s *notificationService) MarkAsRead(ctx context.Context, id, userID uuid.UUID) error {
	if err := s.repo.MarkAsRead(ctx, id, userID); err != nil {
		return err
	}
	s.invalidateUnreadCache(ctx, userID)
	return nil
}

func (s *notificationService) MarkAllAsRead(ctx context.Context, userID uuid.UUID) error {
	if err := s.repo.MarkAllAsRead(ctx, userID); err != nil {
		return err
	}
	s.invalidateUnreadCache(ctx, userID)
	return nil
}

func (s *notificationService) GetUnreadCount(ctx context.Context, userID uuid.UUID) (int64, error) {
	if s.rdb != nil {
		key := unreadCacheKey(userID)
		val, err := s.rdb.Get(ctx, key).Result()
		if err == nil {
			if count, parseErr := strconv.ParseInt(val, 10, 64); parseErr == nil {
				return count, nil
			}
		}
	}

	count, err := s.repo.GetUnreadCount(ctx, userID)
	if err != nil {
		return 0, err
	}

	if s.rdb != nil {
		s.rdb.Set(ctx, unreadCacheKey(userID), count, 60*time.Second)
	}

	return count, nil
}

func (s *notificationService) SendNotification(ctx context.Context, req *CreateNotificationRequest) (*models.Notification, error) {
	n := &models.Notification{
		ID:        uuid.New(),
		UserID:    req.UserID,
		Type:      req.Type,
		Title:     req.Title,
		Body:      req.Body,
		Data:      req.Data,
		Channel:   req.Channel,
		CreatedAt: time.Now(),
	}

	now := time.Now()
	n.SentAt = &now

	if err := s.repo.Create(ctx, n); err != nil {
		return nil, err
	}

	s.invalidateUnreadCache(ctx, req.UserID)

	// The notifications row above is persisted unconditionally so the user can
	// still see it in their in-app history; only the outbound push/WS delivery
	// is gated on their notification preferences (quiet hours, disabled types,
	// push toggle). Safety-critical types always bypass this check.
	deliver, _ := ShouldDeliverPush(ctx, s.repo, req.UserID, req.Type)

	if deliver && s.pusher != nil {
		go func() {
			tokens, err := s.repo.GetActiveTokensByUserID(context.Background(), req.UserID)
			if err != nil || len(tokens) == 0 {
				return
			}
			data := map[string]string{"type": req.Type}
			if len(req.Data) > 0 {
				var rawData map[string]interface{}
				if json.Unmarshal(req.Data, &rawData) == nil {
					for _, k := range []string{"link_url", "click_url", "order_id", "ride_id"} {
						if sVal, ok := rawData[k].(string); ok && sVal != "" {
							data[k] = sVal
						}
					}
				}
			}
			_ = s.pusher.SendMulti(context.Background(), tokens, req.Title, req.Body, data)
		}()
	}

	if deliver {
		wsMsg := NotifWSMessage{
			Type:      "notification",
			ID:        n.ID.String(),
			NotifType: req.Type,
			Title:     req.Title,
			Body:      req.Body,
			Data:      json.RawMessage(n.Data),
			Timestamp: time.Now().UTC().Unix(),
		}
		if s.hub != nil {
			s.hub.SendNotifMessage(req.UserID, wsMsg)
		} else if s.rdb != nil {
			PublishRealtime(ctx, s.rdb, req.UserID, wsMsg)
		}
	}

	return n, nil
}

func (s *notificationService) GetPreferences(ctx context.Context, userID uuid.UUID) (*models.NotificationPreference, error) {
	pref, err := s.repo.GetPreferences(ctx, userID)
	if err != nil {
		return nil, err
	}
	if pref == nil {
		pref = &models.NotificationPreference{
			ID:              uuid.New(),
			UserID:          userID,
			PushEnabled:     true,
			SMSEnabled:      true,
			EmailEnabled:    true,
			WhatsappEnabled: false,
			UpdatedAt:       time.Now(),
		}
	}
	return pref, nil
}

func (s *notificationService) UpdatePreferences(ctx context.Context, userID uuid.UUID, req *UpdatePreferencesRequest) (*models.NotificationPreference, error) {
	pref, err := s.repo.GetPreferences(ctx, userID)
	if err != nil {
		return nil, err
	}
	if pref == nil {
		pref = &models.NotificationPreference{
			ID:              uuid.New(),
			UserID:          userID,
			PushEnabled:     true,
			SMSEnabled:      true,
			EmailEnabled:    true,
			WhatsappEnabled: false,
		}
	}

	if req.PushEnabled != nil {
		pref.PushEnabled = *req.PushEnabled
	}
	if req.SMSEnabled != nil {
		pref.SMSEnabled = *req.SMSEnabled
	}
	if req.EmailEnabled != nil {
		pref.EmailEnabled = *req.EmailEnabled
	}
	if req.WhatsappEnabled != nil {
		pref.WhatsappEnabled = *req.WhatsappEnabled
	}
	if req.QuietHours != nil {
		pref.QuietHours = *req.QuietHours
	}
	if req.DisabledTypes != nil {
		pref.DisabledTypes = *req.DisabledTypes
	}
	pref.UpdatedAt = time.Now()

	if err := s.repo.UpsertPreferences(ctx, pref); err != nil {
		return nil, err
	}
	return pref, nil
}

func (s *notificationService) RegisterPushToken(ctx context.Context, userID uuid.UUID, req *RegisterPushTokenRequest) error {
	token := &models.PushToken{
		ID:       uuid.New(),
		UserID:   userID,
		Token:    req.Token,
		Platform: req.Platform,
		IsActive: true,
	}
	return s.repo.SavePushToken(ctx, token)
}

func (s *notificationService) RemovePushToken(ctx context.Context, token string) error {
	return s.repo.DeletePushToken(ctx, token)
}
