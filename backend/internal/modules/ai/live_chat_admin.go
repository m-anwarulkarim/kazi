package ai

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// RegisterAdminLiveChatRoutes mounts /api/v1/admin/live-chat/* endpoints for Admins.
func (h *AIHandler) RegisterAdminLiveChatRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Group(func(ar chi.Router) {
		ar.Use(authMw)
		ar.Use(middleware.RequireRole("admin", "super_admin"))
		ar.Get("/admin/live-chat/settings", h.AdminGetLiveChatSettings)
		ar.Put("/admin/live-chat/settings", h.AdminUpdateLiveChatSettings)
		ar.Get("/admin/live-chat/threads", h.AdminListLiveChatThreads)
		ar.Get("/admin/live-chat/threads/{id}", h.AdminGetLiveChatThread)
		ar.Post("/admin/live-chat/threads/{id}/reply", h.AdminReplyLiveChatThread)
		ar.Put("/admin/live-chat/threads/{id}/control", h.AdminControlLiveChatThread)
	})
}

// GetCopilotCurrentThread returns the caller's latest active thread + messages for the given portal.
func (h *AIHandler) GetCopilotCurrentThread(w http.ResponseWriter, r *http.Request) {
	if h.service == nil || h.service.db == nil {
		response.Success(w, http.StatusOK, "", map[string]any{"thread": nil, "messages": []LiveChatMessageItem{}})
		return
	}
	portal := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("portal")))
	if portal == "" {
		portal = "customer"
	}
	sessionKey := strings.TrimSpace(r.URL.Query().Get("session_key"))
	userID := middleware.GetUserID(r)

	var thread LiveChatThreadSummary
	if userID != uuid.Nil {
		_ = h.service.db.WithContext(r.Context()).Raw(
			liveChatThreadSelectSQL+` WHERE c.user_id = ? AND c.portal = ? AND c.status = 'open' ORDER BY c.last_message_at DESC LIMIT 1`,
			userID, portal,
		).Scan(&thread).Error
	} else if sessionKey != "" {
		_ = h.service.db.WithContext(r.Context()).Raw(
			liveChatThreadSelectSQL+` WHERE c.session_key = ? AND c.portal = ? AND c.status = 'open' ORDER BY c.last_message_at DESC LIMIT 1`,
			sessionKey, portal,
		).Scan(&thread).Error
	}
	if thread.ID == uuid.Nil {
		response.Success(w, http.StatusOK, "", map[string]any{"thread": nil, "messages": []LiveChatMessageItem{}})
		return
	}
	msgs := h.loadThreadMessages(r, thread.ID, "")
	_ = h.service.db.WithContext(r.Context()).Exec(`UPDATE ai_conversations SET unread_user_count = 0 WHERE id = ?`, thread.ID).Error
	response.Success(w, http.StatusOK, "", map[string]any{
		"thread":   thread,
		"messages": msgs,
	})
}

// GetCopilotThreadMessages returns messages & live AI/human control state for a thread (JWT or guest session_key).
func (h *AIHandler) GetCopilotThreadMessages(w http.ResponseWriter, r *http.Request) {
	if h.service == nil || h.service.db == nil {
		response.Error(w, http.StatusServiceUnavailable, "Live chat unavailable")
		return
	}
	convID := NormalizeConversationUUID(chi.URLParam(r, "id"))
	var thread LiveChatThreadSummary
	if err := h.service.db.WithContext(r.Context()).Raw(liveChatThreadSelectSQL+` WHERE c.id = ? LIMIT 1`, convID).Scan(&thread).Error; err != nil || thread.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Conversation not found")
		return
	}

	userID := middleware.GetUserID(r)
	role := middleware.GetUserRole(r)
	sessionKey := strings.TrimSpace(r.URL.Query().Get("session_key"))
	if !CanAccessThread(thread.UserID, thread.SessionKey, userID, role, sessionKey) {
		response.Error(w, http.StatusForbidden, "Forbidden: you do not have access to this conversation")
		return
	}

	after := strings.TrimSpace(r.URL.Query().Get("after"))
	msgs := h.loadThreadMessages(r, thread.ID, after)
	if role != "admin" && role != "super_admin" {
		_ = h.service.db.WithContext(r.Context()).Exec(`UPDATE ai_conversations SET unread_user_count = 0 WHERE id = ?`, thread.ID).Error
	}
	response.Success(w, http.StatusOK, "", map[string]any{
		"conversation_id":     thread.ID.String(),
		"ai_enabled":          thread.AIEnabled,
		"handled_by":          thread.HandledBy,
		"assigned_admin_name": thread.AssignedAdminName,
		"status":              thread.Status,
		"messages":            msgs,
	})
}

func (h *AIHandler) loadThreadMessages(r *http.Request, convID uuid.UUID, after string) []LiveChatMessageItem {
	var msgs []LiveChatMessageItem
	sql := `
		SELECT id, conversation_id, COALESCE(role,'user') AS role,
		       COALESCE(NULLIF(sender_type,''), CASE WHEN role = 'assistant' THEN 'ai' ELSE 'user' END) AS sender_type,
		       sender_id, COALESCE(sender_name,'') AS sender_name,
		       COALESCE(content,'') AS content, COALESCE(image_url,'') AS image_url,
		       COALESCE(tokens_used,0) AS tokens_used, COALESCE(latency_ms,0) AS latency_ms,
		       created_at
		FROM ai_messages
		WHERE conversation_id = ?
	`
	args := []any{convID}
	if after != "" {
		if ts, err := time.Parse(time.RFC3339Nano, after); err == nil {
			sql += ` AND created_at > ? `
			args = append(args, ts)
		}
	}
	sql += ` ORDER BY created_at ASC LIMIT 200 `
	_ = h.service.db.WithContext(r.Context()).Raw(sql, args...).Scan(&msgs).Error
	if msgs == nil {
		msgs = []LiveChatMessageItem{}
	}
	return msgs
}

// AdminGetLiveChatSettings returns global & per-role AI auto-reply toggles.
func (h *AIHandler) AdminGetLiveChatSettings(w http.ResponseWriter, r *http.Request) {
	policy := LoadLiveChatPolicy(r.Context(), h.service.db)
	response.Success(w, http.StatusOK, "Live chat settings loaded", policy)
}

// AdminUpdateLiveChatSettings updates global & per-role AI auto-reply toggles.
func (h *AIHandler) AdminUpdateLiveChatSettings(w http.ResponseWriter, r *http.Request) {
	var req LiveChatPolicy
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid settings payload")
		return
	}
	if err := SaveLiveChatPolicy(r.Context(), h.service.db, req); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save live chat settings")
		return
	}
	saved := LoadLiveChatPolicy(r.Context(), h.service.db)
	response.Success(w, http.StatusOK, "Live chat policy updated", saved)
}

// AdminListLiveChatThreads lists Customer, Merchant, and Rider threads with unread & portal summary counts.
func (h *AIHandler) AdminListLiveChatThreads(w http.ResponseWriter, r *http.Request) {
	portal := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("portal")))
	status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	q := strings.TrimSpace(r.URL.Query().Get("q"))

	sql := liveChatThreadSelectSQL + ` WHERE c.portal IN ('customer', 'merchant', 'rider') `
	args := []any{}
	if portal != "" && portal != "all" {
		sql += ` AND c.portal = ? `
		args = append(args, portal)
	}
	if status != "" && status != "all" {
		sql += ` AND c.status = ? `
		args = append(args, status)
	}
	if q != "" {
		like := "%" + strings.ToLower(q) + "%"
		sql += ` AND (LOWER(COALESCE(c.user_name,'')) LIKE ? OR LOWER(COALESCE(c.merchant_name,'')) LIKE ? OR LOWER(COALESCE(c.user_phone,'')) LIKE ? OR LOWER(COALESCE(c.last_message_preview,'')) LIKE ?) `
		args = append(args, like, like, like, like)
	}
	sql += ` ORDER BY c.last_message_at DESC LIMIT 120 `

	var threads []LiveChatThreadSummary
	if err := h.service.db.WithContext(r.Context()).Raw(sql, args...).Scan(&threads).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load live chat threads")
		return
	}
	if threads == nil {
		threads = []LiveChatThreadSummary{}
	}

	var counts []struct {
		Portal string `gorm:"column:portal"`
		Total  int    `gorm:"column:total"`
		Unread int    `gorm:"column:unread"`
	}
	_ = h.service.db.WithContext(r.Context()).Raw(`
		SELECT portal, COUNT(*) AS total, COALESCE(SUM(unread_admin_count), 0) AS unread
		FROM ai_conversations
		WHERE portal IN ('customer', 'merchant', 'rider') AND status = 'open'
		GROUP BY portal
	`).Scan(&counts).Error
	summary := map[string]map[string]int{
		"customer": {"open": 0, "unread": 0},
		"merchant": {"open": 0, "unread": 0},
		"rider":    {"open": 0, "unread": 0},
	}
	totalUnread := 0
	for _, c := range counts {
		if _, ok := summary[c.Portal]; ok {
			summary[c.Portal]["open"] = c.Total
			summary[c.Portal]["unread"] = c.Unread
			totalUnread += c.Unread
		}
	}

	response.Success(w, http.StatusOK, "Live chat threads loaded", map[string]any{
		"threads":      threads,
		"summary":      summary,
		"total_unread": totalUnread,
	})
}

// AdminGetLiveChatThread returns full thread metadata + all messages and clears unread_admin_count.
func (h *AIHandler) AdminGetLiveChatThread(w http.ResponseWriter, r *http.Request) {
	convID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid conversation ID")
		return
	}
	var thread LiveChatThreadSummary
	if err := h.service.db.WithContext(r.Context()).Raw(liveChatThreadSelectSQL+` WHERE c.id = ? LIMIT 1`, convID).Scan(&thread).Error; err != nil || thread.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Conversation not found")
		return
	}
	_ = h.service.db.WithContext(r.Context()).Exec(`UPDATE ai_conversations SET unread_admin_count = 0 WHERE id = ?`, convID).Error
	thread.UnreadAdminCount = 0
	msgs := h.loadThreadMessages(r, convID, "")
	response.Success(w, http.StatusOK, "Live chat thread loaded", map[string]any{
		"thread":   thread,
		"messages": msgs,
	})
}

// AdminReplyLiveChatThread sends a human Admin reply directly into the user's open Kazi AI widget.
func (h *AIHandler) AdminReplyLiveChatThread(w http.ResponseWriter, r *http.Request) {
	convID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid conversation ID")
		return
	}
	var req struct {
		Content  string `json:"content"`
		ImageURL string `json:"image_url,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || (strings.TrimSpace(req.Content) == "" && strings.TrimSpace(req.ImageURL) == "") {
		response.Error(w, http.StatusBadRequest, "content or image_url is required")
		return
	}

	adminID := middleware.GetUserID(r)
	adminName := "KAZI Support"
	if adminID != uuid.Nil {
		var name string
		_ = h.service.db.WithContext(r.Context()).Raw(`SELECT COALESCE(NULLIF(TRIM(full_name),''), 'KAZI Support') FROM users WHERE id = ?`, adminID).Scan(&name).Error
		if strings.TrimSpace(name) != "" {
			adminName = strings.TrimSpace(name)
		}
	}
	policy := LoadLiveChatPolicy(r.Context(), h.service.db)
	var adminPtr *uuid.UUID
	if adminID != uuid.Nil {
		a := adminID
		adminPtr = &a
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		content = "Sent an attachment"
	}

	thread, msg, err := h.service.SaveLiveChatReply(
		r.Context(), convID, "admin", adminPtr, adminName, content, req.ImageURL, 0, 0, policy.AutoPauseAIOnAdminReply,
	)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to send reply")
		return
	}
	BroadcastLiveChatEvent(h.notifHub, "live_chat_message", thread, &msg)
	response.Success(w, http.StatusOK, "Reply sent", map[string]any{
		"thread":  thread,
		"message": msg,
	})
}

// AdminControlLiveChatThread toggles per-thread AI Auto-Reply ON/OFF or updates status (open/resolved/archived).
func (h *AIHandler) AdminControlLiveChatThread(w http.ResponseWriter, r *http.Request) {
	convID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid conversation ID")
		return
	}
	var req struct {
		AIEnabled *bool  `json:"ai_enabled,omitempty"`
		Status    string `json:"status,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid control payload")
		return
	}

	if req.AIEnabled != nil {
		handledBy := "human_admin"
		if *req.AIEnabled {
			handledBy = "ai"
		}
		adminID := middleware.GetUserID(r)
		var adminPtr *uuid.UUID
		if !*req.AIEnabled && adminID != uuid.Nil {
			a := adminID
			adminPtr = &a
		}
		if err := h.service.db.WithContext(r.Context()).Exec(`
			UPDATE ai_conversations
			SET ai_enabled = ?, handled_by = ?,
			    assigned_admin_id = CASE WHEN ? = false THEN COALESCE(assigned_admin_id, ?) ELSE assigned_admin_id END,
			    updated_at = NOW()
			WHERE id = ?
		`, *req.AIEnabled, handledBy, *req.AIEnabled, adminPtr, convID).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to update AI mode")
			return
		}
	}

	if st := strings.ToLower(strings.TrimSpace(req.Status)); st == "open" || st == "resolved" || st == "archived" {
		if err := h.service.db.WithContext(r.Context()).Exec(`
			UPDATE ai_conversations SET status = ?, updated_at = NOW() WHERE id = ?
		`, st, convID).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to update thread status")
			return
		}
	}

	var thread LiveChatThreadSummary
	_ = h.service.db.WithContext(r.Context()).Raw(liveChatThreadSelectSQL+` WHERE c.id = ? LIMIT 1`, convID).Scan(&thread).Error
	BroadcastLiveChatEvent(h.notifHub, "live_chat_control", thread, nil)
	response.Success(w, http.StatusOK, "Thread updated", thread)
}
