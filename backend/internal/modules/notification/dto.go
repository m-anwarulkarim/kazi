package notification

import (
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

type CreateNotificationRequest struct {
	UserID  uuid.UUID   `json:"user_id" validate:"required"`
	Type    string      `json:"type" validate:"required,max=30"`
	Title   string      `json:"title" validate:"required,max=200"`
	Body    string      `json:"body" validate:"required"`
	Data    models.JSON `json:"data,omitempty"`
	Channel *string     `json:"channel,omitempty"`
}

type UpdatePreferencesRequest struct {
	PushEnabled     *bool             `json:"push_enabled,omitempty"`
	SMSEnabled      *bool             `json:"sms_enabled,omitempty"`
	EmailEnabled    *bool             `json:"email_enabled,omitempty"`
	WhatsappEnabled *bool             `json:"whatsapp_enabled,omitempty"`
	QuietHours      *models.JSON      `json:"quiet_hours,omitempty"`
	DisabledTypes   *models.StringArr `json:"disabled_types,omitempty"`
}

type RegisterPushTokenRequest struct {
	Token    string  `json:"token" validate:"required"`
	Platform *string `json:"platform,omitempty"`
}

type NotificationListResponse struct {
	Notifications []models.Notification `json:"notifications"`
	Total         int64                 `json:"total"`
	Limit         int                   `json:"limit"`
	Offset        int                   `json:"offset"`
}
