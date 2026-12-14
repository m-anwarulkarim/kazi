package order

import (
	"sync"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)


var orderChatSchemaOnce sync.Once

func EnsureOrderChatSchema(db *gorm.DB) {
	if db == nil {
		return
	}
		orderChatSchemaOnce.Do(func() {
stmts := []string{
		`CREATE TABLE IF NOT EXISTS order_chat_messages (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			order_id UUID NOT NULL,
			sender_id UUID NOT NULL,
			sender_role VARCHAR(24) NOT NULL DEFAULT 'customer',
			sender_name VARCHAR(140) NOT NULL DEFAULT 'User',
			message TEXT NOT NULL DEFAULT '',
			image_url TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_order_chat_order_time ON order_chat_messages(order_id, created_at ASC)`,
	}
	for _, s := range stmts {
		_ = db.Exec(s).Error
	}

	})
}


type OrderChatMessageDTO struct {
	ID         uuid.UUID `json:"id"`
	OrderID    uuid.UUID `json:"order_id"`
	SenderID   uuid.UUID `json:"sender_id"`
	SenderRole string    `json:"sender_role"`
	SenderName string    `json:"sender_name"`
	Message    string    `json:"message"`
	ImageURL   string    `json:"image_url"`
	CreatedAt  time.Time `json:"created_at"`
}

type orderChatAccess struct {
	OrderID         uuid.UUID
	OrderNumber     string
	OrderStatus     string
	CustomerID      *uuid.UUID
	MerchantOwnerID *uuid.UUID
	DriverUserID    *uuid.UUID
	SenderRole      string
	SenderName      string
	ReadOnly        bool
}

func isOrderTerminalForChat(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "delivered", "completed", "cancelled", "canceled", "refunded", "failed", "rejected":
		return true
	default:
		return false
	}
}

func (h *OrderHandler) resolveOrderChatParticipant(ctx context.Context, orderID, uid uuid.UUID) (*orderChatAccess, int, string) {
	if h.db == nil {
		return nil, http.StatusInternalServerError, "Database unavailable"
	}
	var ord struct {
		ID              uuid.UUID  `gorm:"column:id"`
		OrderNumber     string     `gorm:"column:order_number"`
		Status          string     `gorm:"column:status"`
		MerchantID      *uuid.UUID `gorm:"column:merchant_id"`
		CustomerID      *uuid.UUID `gorm:"column:user_id"`
		MerchantOwnerID *uuid.UUID `gorm:"column:merchant_owner_id"`
		DriverUserID    *uuid.UUID `gorm:"column:driver_user_id"`
	}
	res := h.db.WithContext(ctx).Raw(`
		SELECT o.id,
		       COALESCE(o.order_number, '') AS order_number,
		       COALESCE(o.status, '') AS status,
		       o.merchant_id,
		       o.user_id,
		       m.user_id AS merchant_owner_id,
		       d.user_id AS driver_user_id
		FROM orders o
		LEFT JOIN merchants m ON m.id = o.merchant_id
		LEFT JOIN drivers d ON d.id = o.driver_id
		WHERE o.id = ?
		LIMIT 1
	`, orderID).Scan(&ord)
	if res.Error != nil || res.RowsAffected == 0 {
		return nil, http.StatusNotFound, "Order not found"
	}

	var usr struct {
		Name string `gorm:"column:name"`
		Role string `gorm:"column:role"`
	}
	if uRes := h.db.WithContext(ctx).Raw(`
		SELECT COALESCE(NULLIF(TRIM(full_name), ''), phone, 'User') AS name,
		       COALESCE(role, 'customer') AS role
		FROM users WHERE id = ? LIMIT 1
	`, uid).Scan(&usr); uRes.Error != nil || uRes.RowsAffected == 0 {
		return nil, http.StatusUnauthorized, "User not found"
	}

	roleLower := strings.ToLower(strings.TrimSpace(usr.Role))
	senderRole := ""
	switch {
	case roleLower == "admin" || roleLower == "super_admin" || roleLower == "support":
		senderRole = "admin"
	case ord.DriverUserID != nil && *ord.DriverUserID == uid:
		senderRole = "rider"
	case ord.MerchantOwnerID != nil && *ord.MerchantOwnerID == uid:
		senderRole = "merchant"
	case ord.CustomerID != nil && *ord.CustomerID == uid:
		senderRole = "customer"
	default:
		if ord.MerchantID != nil && *ord.MerchantID != uuid.Nil {
			var staffCnt int64
			_ = h.db.WithContext(ctx).Raw(`
				SELECT COUNT(*) FROM merchant_staff
				WHERE merchant_id = ? AND user_id = ? AND COALESCE(status, CASE WHEN is_active THEN 'active' ELSE 'suspended' END) = 'active'
			`, *ord.MerchantID, uid).Scan(&staffCnt).Error
			if staffCnt > 0 {
				senderRole = "merchant"
			}
		}
		if senderRole == "" {
			return nil, http.StatusForbidden, "You do not have access to this order's chat"
		}
	}

	return &orderChatAccess{
		OrderID:         ord.ID,
		OrderNumber:     ord.OrderNumber,
		OrderStatus:     ord.Status,
		CustomerID:      ord.CustomerID,
		MerchantOwnerID: ord.MerchantOwnerID,
		DriverUserID:    ord.DriverUserID,
		SenderRole:      senderRole,
		SenderName:      usr.Name,
		ReadOnly:        isOrderTerminalForChat(ord.Status),
	}, http.StatusOK, ""
}

func (h *OrderHandler) ListOrderChatMessages(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	ctx := r.Context()
	acc, code, errMsg := h.resolveOrderChatParticipant(ctx, orderID, uid)
	if acc == nil {
		response.Error(w, code, errMsg)
		return
	}

	msgs := make([]OrderChatMessageDTO, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT id, order_id, sender_id, sender_role, sender_name, message, image_url, created_at
		FROM order_chat_messages
		WHERE order_id = ?
		ORDER BY created_at ASC
		LIMIT 200
	`, orderID).Scan(&msgs).Error

	response.Success(w, http.StatusOK, "Order chat messages", map[string]any{
		"messages":     msgs,
		"read_only":    acc.ReadOnly,
		"viewer_role":  acc.SenderRole,
		"order_number": acc.OrderNumber,
	})
}

func (h *OrderHandler) SendOrderChatMessage(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	ctx := r.Context()
	acc, code, errMsg := h.resolveOrderChatParticipant(ctx, orderID, uid)
	if acc == nil {
		response.Error(w, code, errMsg)
		return
	}
	if acc.ReadOnly && acc.SenderRole != "admin" {
		response.Error(w, http.StatusForbidden, "Cannot send new messages after delivery is completed or cancelled")
		return
	}

	var req struct {
		Message  string `json:"message"`
		ImageURL string `json:"image_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid payload")
		return
	}
	text := strings.TrimSpace(req.Message)
	img := strings.TrimSpace(req.ImageURL)
	if len([]rune(text)) > 1000 {
		text = string([]rune(text)[:1000])
	}
	if text == "" && img == "" {
		response.Error(w, http.StatusBadRequest, "Please provide a message or an image")
		return
	}

	var saved OrderChatMessageDTO
	if err := h.db.WithContext(ctx).Raw(`
		INSERT INTO order_chat_messages (order_id, sender_id, sender_role, sender_name, message, image_url)
		VALUES (?, ?, ?, ?, ?, ?)
		RETURNING id, order_id, sender_id, sender_role, sender_name, message, image_url, created_at
	`, orderID, uid, acc.SenderRole, acc.SenderName, text, img).Scan(&saved).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save chat message")
		return
	}

	// Real-time WebSocket/NATS broadcast to anyone viewing this order
	if h.hub != nil {
		preview := text
		if preview == "" && img != "" {
			preview = "Sent an image"
		}
		h.hub.BroadcastOrderEvent(orderID, "ORDER_CHAT", preview, saved)
	}

	// Async FCM push notification to other order participants
	go h.sendOrderChatPush(*acc, uid, saved)

	response.Success(w, http.StatusCreated, "Message sent", saved)
}

func (h *OrderHandler) sendOrderChatPush(acc orderChatAccess, senderUID uuid.UUID, msg OrderChatMessageDTO) {
	if h.pusher == nil || h.db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	recipientIDs := make([]uuid.UUID, 0, 3)
	addRecipient := func(id *uuid.UUID) {
		if id == nil || *id == uuid.Nil || *id == senderUID {
			return
		}
		for _, ex := range recipientIDs {
			if ex == *id {
				return
			}
		}
		recipientIDs = append(recipientIDs, *id)
	}
	addRecipient(acc.CustomerID)
	addRecipient(acc.DriverUserID)
	addRecipient(acc.MerchantOwnerID)

	if len(recipientIDs) == 0 {
		return
	}

	tokens := make([]string, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT DISTINCT token FROM push_tokens WHERE is_active = true AND user_id IN ? LIMIT 30
	`, recipientIDs).Scan(&tokens).Error
	if len(tokens) == 0 {
		return
	}

	roleLabel := "Customer"
	switch msg.SenderRole {
	case "rider":
		roleLabel = "Rider"
	case "merchant":
		roleLabel = "Store"
	case "admin":
		roleLabel = "Support"
	}
	title := fmt.Sprintf("Order #%s · %s (%s)", acc.OrderNumber, msg.SenderName, roleLabel)
	body := msg.Message
	if body == "" && msg.ImageURL != "" {
		body = "Sent an image (tap to view)"
	}
	clickURL := fmt.Sprintf("/orders/track/%s", acc.OrderID.String())
	if acc.DriverUserID != nil && len(recipientIDs) == 1 && recipientIDs[0] == *acc.DriverUserID {
		clickURL = "/rider"
	}
	_ = h.pusher.SendMulti(ctx, tokens, title, body, map[string]string{
		"type":      "ORDER_CHAT",
		"order_id":  acc.OrderID.String(),
		"link_url":  clickURL,
		"click_url": clickURL,
	})
}
