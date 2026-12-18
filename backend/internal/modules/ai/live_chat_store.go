package ai

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/modules/notification"
)

// LiveChatThreadSummary represents a persisted unified Kazi AI / Live Support thread.
type LiveChatThreadSummary struct {
	ID                 uuid.UUID  `json:"id" gorm:"column:id"`
	UserID             *uuid.UUID `json:"user_id,omitempty" gorm:"column:user_id"`
	SessionKey         string     `json:"session_key,omitempty" gorm:"column:session_key"`
	Portal             string     `json:"portal" gorm:"column:portal"`
	Title              string     `json:"title" gorm:"column:title"`
	UserName           string     `json:"user_name" gorm:"column:user_name"`
	UserPhone          string     `json:"user_phone" gorm:"column:user_phone"`
	MerchantID         *uuid.UUID `json:"merchant_id,omitempty" gorm:"column:merchant_id"`
	MerchantName       string     `json:"merchant_name" gorm:"column:merchant_name"`
	DriverID           *uuid.UUID `json:"driver_id,omitempty" gorm:"column:driver_id"`
	CountryCode        string     `json:"country_code" gorm:"column:country_code"`
	AIEnabled          bool       `json:"ai_enabled" gorm:"column:ai_enabled"`
	HandledBy          string     `json:"handled_by" gorm:"column:handled_by"`
	AssignedAdminID    *uuid.UUID `json:"assigned_admin_id,omitempty" gorm:"column:assigned_admin_id"`
	AssignedAdminName  string     `json:"assigned_admin_name" gorm:"column:assigned_admin_name"`
	UnreadAdminCount   int        `json:"unread_admin_count" gorm:"column:unread_admin_count"`
	UnreadUserCount    int        `json:"unread_user_count" gorm:"column:unread_user_count"`
	MessageCount       int        `json:"message_count" gorm:"column:message_count"`
	LastMessagePreview string     `json:"last_message_preview" gorm:"column:last_message_preview"`
	LastSenderType     string     `json:"last_sender_type" gorm:"column:last_sender_type"`
	Status             string     `json:"status" gorm:"column:status"`
	LastMessageAt      time.Time  `json:"last_message_at" gorm:"column:last_message_at"`
	CreatedAt          time.Time  `json:"created_at" gorm:"column:created_at"`
}

// LiveChatMessageItem represents a persisted message inside ai_messages.
type LiveChatMessageItem struct {
	ID             uuid.UUID  `json:"id" gorm:"column:id"`
	ConversationID uuid.UUID  `json:"conversation_id" gorm:"column:conversation_id"`
	Role           string     `json:"role" gorm:"column:role"`
	SenderType     string     `json:"sender_type" gorm:"column:sender_type"`
	SenderID       *uuid.UUID `json:"sender_id,omitempty" gorm:"column:sender_id"`
	SenderName     string     `json:"sender_name" gorm:"column:sender_name"`
	Content        string     `json:"content" gorm:"column:content"`
	ImageURL       string     `json:"image_url,omitempty" gorm:"column:image_url"`
	TokensUsed     int        `json:"tokens_used,omitempty" gorm:"column:tokens_used"`
	LatencyMs      int        `json:"latency_ms,omitempty" gorm:"column:latency_ms"`
	CreatedAt      time.Time  `json:"created_at" gorm:"column:created_at"`
}

// UpsertLiveChatUserMessage persists an incoming user message into ai_conversations + ai_messages.
func (s *AIService) UpsertLiveChatUserMessage(
	ctx context.Context,
	caller CopilotCallerContext,
	convID uuid.UUID,
	sessionKey, content, imageURL string,
) (LiveChatThreadSummary, LiveChatMessageItem, bool, error) {
	var thread LiveChatThreadSummary
	var msg LiveChatMessageItem
	if s.db == nil {
		return thread, msg, false, nil
	}
	userName := "Guest"
	userPhone := ""
	var userPtr *uuid.UUID
	if caller.UserID != uuid.Nil {
		u := caller.UserID
		userPtr = &u
		var uRow struct {
			FullName string `gorm:"column:full_name"`
			Phone    string `gorm:"column:phone"`
		}
		_ = s.db.WithContext(ctx).Raw(`SELECT COALESCE(full_name,'') AS full_name, COALESCE(phone,'') AS phone FROM users WHERE id = ? LIMIT 1`, caller.UserID).Scan(&uRow).Error
		if strings.TrimSpace(uRow.FullName) != "" {
			userName = strings.TrimSpace(uRow.FullName)
		} else {
			userName = strings.Title(caller.Portal) + " User"
		}
		userPhone = strings.TrimSpace(uRow.Phone)
	}
	var merchantPtr *uuid.UUID
	if caller.MerchantID != uuid.Nil {
		m := caller.MerchantID
		merchantPtr = &m
	}
	var driverPtr *uuid.UUID
	if caller.DriverID != uuid.Nil {
		d := caller.DriverID
		driverPtr = &d
	}

	preview := TruncateRunes(strings.TrimSpace(content), 160)
	title := TruncateRunes(strings.TrimSpace(content), 80)
	cleanSess := strings.TrimSpace(sessionKey)
	if len(cleanSess) > 118 {
		cleanSess = cleanSess[:118]
	}

	err := s.db.WithContext(ctx).Exec(`
		INSERT INTO ai_conversations (
			id, user_id, title, portal, session_key, user_name, user_phone,
			merchant_id, merchant_name, driver_id, country_code,
			ai_enabled, handled_by, unread_admin_count, message_count,
			last_message_preview, last_sender_type, status, last_message_at, created_at, updated_at
		) VALUES (
			?, ?, ?, ?, NULLIF(?, ''), ?, NULLIF(?, ''),
			?, NULLIF(?, ''), ?, NULLIF(?, ''),
			true, 'ai', 1, 1,
			?, 'user', 'open', NOW(), NOW(), NOW()
		)
		ON CONFLICT (id) DO UPDATE SET
			user_id = COALESCE(ai_conversations.user_id, EXCLUDED.user_id),
			session_key = COALESCE(NULLIF(ai_conversations.session_key, ''), EXCLUDED.session_key),
			user_name = COALESCE(NULLIF(EXCLUDED.user_name, 'Guest'), ai_conversations.user_name),
			user_phone = COALESCE(NULLIF(EXCLUDED.user_phone, ''), ai_conversations.user_phone),
			merchant_id = COALESCE(ai_conversations.merchant_id, EXCLUDED.merchant_id),
			merchant_name = COALESCE(NULLIF(ai_conversations.merchant_name, ''), EXCLUDED.merchant_name),
			driver_id = COALESCE(ai_conversations.driver_id, EXCLUDED.driver_id),
			unread_admin_count = ai_conversations.unread_admin_count + 1,
			message_count = ai_conversations.message_count + 1,
			last_message_preview = EXCLUDED.last_message_preview,
			last_sender_type = 'user',
			status = 'open',
			last_message_at = NOW(),
			updated_at = NOW()
	`, convID, userPtr, title, caller.Portal, cleanSess, userName, userPhone,
		merchantPtr, caller.MerchantName, driverPtr, caller.CountryCode, preview).Error
	if err != nil {
		return thread, msg, false, err
	}

	msgID := uuid.New()
	now := time.Now().UTC()
	err = s.db.WithContext(ctx).Exec(`
		INSERT INTO ai_messages (id, conversation_id, role, sender_type, sender_id, sender_name, content, image_url, created_at)
		VALUES (?, ?, 'user', 'user', ?, ?, ?, NULLIF(?, ''), ?)
	`, msgID, convID, userPtr, userName, content, strings.TrimSpace(imageURL), now).Error
	if err != nil {
		return thread, msg, false, err
	}
	msg = LiveChatMessageItem{
		ID: msgID, ConversationID: convID, Role: "user", SenderType: "user",
		SenderID: userPtr, SenderName: userName, Content: content, ImageURL: strings.TrimSpace(imageURL), CreatedAt: now,
	}

	_ = s.db.WithContext(ctx).Raw(liveChatThreadSelectSQL+` WHERE c.id = ? LIMIT 1`, convID).Scan(&thread).Error
	var adminCount int64
	_ = s.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM ai_messages WHERE conversation_id = ? AND sender_type = 'admin'`, convID).Scan(&adminCount).Error
	return thread, msg, adminCount > 0, nil
}

// SaveLiveChatReply persists an AI or Admin reply and updates thread state.
func (s *AIService) SaveLiveChatReply(
	ctx context.Context,
	convID uuid.UUID,
	senderType string,
	senderID *uuid.UUID,
	senderName, content, imageURL string,
	tokensUsed, latencyMs int,
	autoPauseAI bool,
) (LiveChatThreadSummary, LiveChatMessageItem, error) {
	var thread LiveChatThreadSummary
	var msg LiveChatMessageItem
	if s.db == nil {
		return thread, msg, nil
	}
	msgID := uuid.New()
	now := time.Now().UTC()
	if err := s.db.WithContext(ctx).Exec(`
		INSERT INTO ai_messages (id, conversation_id, role, sender_type, sender_id, sender_name, content, image_url, tokens_used, latency_ms, created_at)
		VALUES (?, ?, 'assistant', ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?)
	`, msgID, convID, senderType, senderID, senderName, content, strings.TrimSpace(imageURL), tokensUsed, latencyMs, now).Error; err != nil {
		return thread, msg, err
	}
	msg = LiveChatMessageItem{
		ID: msgID, ConversationID: convID, Role: "assistant", SenderType: senderType,
		SenderID: senderID, SenderName: senderName, Content: content, ImageURL: strings.TrimSpace(imageURL),
		TokensUsed: tokensUsed, LatencyMs: latencyMs, CreatedAt: now,
	}

	preview := TruncateRunes(strings.TrimSpace(content), 160)
	if senderType == "admin" && autoPauseAI {
		_ = s.db.WithContext(ctx).Exec(`
			UPDATE ai_conversations
			SET ai_enabled = false, handled_by = 'human_admin',
			    assigned_admin_id = ?, assigned_admin_name = ?,
			    unread_admin_count = 0, unread_user_count = unread_user_count + 1,
			    message_count = message_count + 1,
			    last_message_preview = ?, last_sender_type = 'admin',
			    last_message_at = NOW(), updated_at = NOW()
			WHERE id = ?
		`, senderID, senderName, preview, convID).Error
	} else {
		unreadAdminSQL := "unread_admin_count"
		if senderType == "admin" {
			unreadAdminSQL = "0"
		}
		_ = s.db.WithContext(ctx).Exec(`
			UPDATE ai_conversations
			SET unread_admin_count = `+unreadAdminSQL+`,
			    unread_user_count = unread_user_count + 1,
			    message_count = message_count + 1,
			    last_message_preview = ?, last_sender_type = ?,
			    last_message_at = NOW(), updated_at = NOW()
			WHERE id = ?
		`, preview, senderType, convID).Error
	}

	_ = s.db.WithContext(ctx).Raw(liveChatThreadSelectSQL+` WHERE c.id = ? LIMIT 1`, convID).Scan(&thread).Error
	return thread, msg, nil
}

// BroadcastLiveChatEvent pushes real-time chat updates to connected Admins and (when applicable) the user.
func BroadcastLiveChatEvent(hub *notification.NotificationHub, notifType string, thread LiveChatThreadSummary, msg *LiveChatMessageItem) {
	if hub == nil {
		return
	}
	payload, _ := json.Marshal(map[string]any{
		"conversation_id": thread.ID.String(),
		"portal":          thread.Portal,
		"ai_enabled":      thread.AIEnabled,
		"handled_by":      thread.HandledBy,
		"assigned_admin":  thread.AssignedAdminName,
		"status":          thread.Status,
		"thread":          thread,
		"message":         msg,
	})
	title := "Live Chat Update"
	body := thread.LastMessagePreview
	if msg != nil && msg.SenderName != "" {
		title = msg.SenderName + " (" + strings.Title(thread.Portal) + ")"
		body = TruncateRunes(msg.Content, 120)
	}
	raw, err := json.Marshal(notification.NotifWSMessage{
		Type:      "notification",
		ID:        uuid.NewString(),
		NotifType: notifType,
		Title:     title,
		Body:      body,
		Data:      payload,
		Timestamp: time.Now().Unix(),
	})
	if err != nil {
		return
	}
	// SendToRole("admin", ...) delivers to both admin & super_admin connections.
	hub.SendToRole("admin", raw)
	if thread.UserID != nil && *thread.UserID != uuid.Nil {
		if notifType == "live_chat_control" || (msg != nil && msg.SenderType == "admin") {
			hub.SendToUser(*thread.UserID, raw)
		}
	}
}

const liveChatThreadSelectSQL = `
SELECT
	c.id, c.user_id, COALESCE(c.session_key, '') AS session_key,
	COALESCE(NULLIF(c.portal, ''), 'customer') AS portal,
	COALESCE(c.title, '') AS title,
	COALESCE(NULLIF(c.user_name, ''), 'Guest') AS user_name,
	COALESCE(c.user_phone, '') AS user_phone,
	c.merchant_id, COALESCE(c.merchant_name, '') AS merchant_name,
	c.driver_id, COALESCE(c.country_code, '') AS country_code,
	COALESCE(c.ai_enabled, true) AS ai_enabled,
	COALESCE(NULLIF(c.handled_by, ''), 'ai') AS handled_by,
	c.assigned_admin_id, COALESCE(c.assigned_admin_name, '') AS assigned_admin_name,
	COALESCE(c.unread_admin_count, 0) AS unread_admin_count,
	COALESCE(c.unread_user_count, 0) AS unread_user_count,
	COALESCE(c.message_count, 0) AS message_count,
	COALESCE(c.last_message_preview, '') AS last_message_preview,
	COALESCE(c.last_sender_type, '') AS last_sender_type,
	COALESCE(NULLIF(c.status, ''), 'open') AS status,
	COALESCE(c.last_message_at, c.created_at) AS last_message_at,
	c.created_at
FROM ai_conversations c
`
