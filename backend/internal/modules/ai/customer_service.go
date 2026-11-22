package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
)

// ── Tool Executors (called from executeAgentTool) ──────────────────

func (s *AIService) toolGetOrderStatus(ctx context.Context, state *AgentState, args map[string]any) (aicore.ToolResult, *ChatAction) {
	orderNumber, _ := args["order_number"].(string)

	var row struct {
		ID           uuid.UUID  `gorm:"column:id"`
		OrderNumber  string     `gorm:"column:order_number"`
		Status       string     `gorm:"column:status"`
		MerchantName string     `gorm:"column:merchant_name"`
		Subtotal     int64      `gorm:"column:subtotal"`
		DeliveryFee  int64      `gorm:"column:delivery_fee"`
		Discount     int64      `gorm:"column:discount_amount"`
		TotalAmount  int64      `gorm:"column:total_amount"`
		CreatedAt    time.Time  `gorm:"column:created_at"`
		CancelledAt  *time.Time `gorm:"column:cancelled_at"`
		CancelReason *string    `gorm:"column:cancel_reason"`
	}

	query := `
		SELECT o.id, o.order_number, o.status, COALESCE(m.business_name, '') as merchant_name,
			o.subtotal, o.delivery_fee, o.discount_amount, o.total_amount,
			o.created_at, o.cancelled_at, o.cancel_reason
		FROM orders o
		LEFT JOIN merchants m ON m.id = o.merchant_id
		WHERE o.user_id = ?`

	if orderNumber != "" {
		query += " AND o.order_number = ?"
		if err := s.db.WithContext(ctx).Raw(query+" LIMIT 1", state.UserID, orderNumber).Scan(&row).Error; err != nil || row.ID == uuid.Nil {
			return aicore.ToolResult{Name: "get_order_status", Error: "Order not found"}, nil
		}
	} else {
		query += " ORDER BY o.created_at DESC LIMIT 1"
		if err := s.db.WithContext(ctx).Raw(query, state.UserID).Scan(&row).Error; err != nil || row.ID == uuid.Nil {
			return aicore.ToolResult{Name: "get_order_status", Error: "No orders found"}, nil
		}
	}

	result := map[string]any{
		"order_id":     row.ID.String(),
		"order_number": row.OrderNumber,
		"status":       row.Status,
		"merchant":     row.MerchantName,
		"subtotal":     float64(row.Subtotal) / 100,
		"delivery_fee": float64(row.DeliveryFee) / 100,
		"discount":     float64(row.Discount) / 100,
		"total":        float64(row.TotalAmount) / 100,
		"created_at":   row.CreatedAt.Format("2006-01-02 15:04"),
	}
	if row.CancelledAt != nil {
		result["cancelled_at"] = row.CancelledAt.Format("2006-01-02 15:04")
	}
	if row.CancelReason != nil {
		result["cancel_reason"] = *row.CancelReason
	}

	data, _ := json.Marshal(result)
	return aicore.ToolResult{Name: "get_order_status", Content: string(data)}, nil
}

func (s *AIService) toolListMyOrders(ctx context.Context, state *AgentState, args map[string]any) (aicore.ToolResult, *ChatAction) {
	limit := intArg(args, "limit", 5)
	if limit > 20 {
		limit = 20
	}
	statusFilter, _ := args["status"].(string)

	type orderRow struct {
		OrderNumber  string    `gorm:"column:order_number"`
		Status       string    `gorm:"column:status"`
		MerchantName string    `gorm:"column:merchant_name"`
		TotalAmount  int64     `gorm:"column:total_amount"`
		CreatedAt    time.Time `gorm:"column:created_at"`
	}

	query := `
		SELECT o.order_number, o.status, COALESCE(m.business_name, '') as merchant_name,
			o.total_amount, o.created_at
		FROM orders o
		LEFT JOIN merchants m ON m.id = o.merchant_id
		WHERE o.user_id = ?`
	params := []any{state.UserID}

	if statusFilter != "" {
		query += " AND o.status = ?"
		params = append(params, statusFilter)
	}
	query += " ORDER BY o.created_at DESC LIMIT ?"
	params = append(params, limit)

	var rows []orderRow
	if err := s.db.WithContext(ctx).Raw(query, params...).Scan(&rows).Error; err != nil {
		return aicore.ToolResult{Name: "list_my_orders", Error: "Failed to fetch orders"}, nil
	}

	orders := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		orders = append(orders, map[string]any{
			"order_number": r.OrderNumber,
			"status":       r.Status,
			"merchant":     r.MerchantName,
			"total":        float64(r.TotalAmount) / 100,
			"date":         r.CreatedAt.Format("2006-01-02 15:04"),
		})
	}

	data, _ := json.Marshal(map[string]any{"orders": orders, "count": len(orders)})
	return aicore.ToolResult{Name: "list_my_orders", Content: string(data)}, nil
}

func (s *AIService) toolCancelOrder(ctx context.Context, state *AgentState, args map[string]any) (aicore.ToolResult, *ChatAction) {
	orderIDStr, _ := args["order_id"].(string)
	reason, _ := args["reason"].(string)

	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		return aicore.ToolResult{Name: "cancel_order", Error: "Invalid order ID"}, nil
	}

	var status string
	var createdAt time.Time
	if err := s.db.WithContext(ctx).Raw(
		"SELECT status, created_at FROM orders WHERE id = ? AND user_id = ?",
		orderID, state.UserID,
	).Row().Scan(&status, &createdAt); err != nil {
		return aicore.ToolResult{Name: "cancel_order", Error: "Order not found"}, nil
	}

	if status != "pending" && status != "confirmed" {
		return aicore.ToolResult{Name: "cancel_order", Error: fmt.Sprintf("Cannot cancel order in '%s' status. Only pending/confirmed orders can be cancelled.", status)}, nil
	}

	if time.Since(createdAt).Minutes() > float64(cancelWindowMinutes) {
		return aicore.ToolResult{Name: "cancel_order", Error: fmt.Sprintf("Cancellation window expired (%d minutes).", cancelWindowMinutes)}, nil
	}

	if reason == "" {
		reason = "Cancelled by AI assistant per user request"
	}

	now := time.Now().UTC()
	if err := s.db.WithContext(ctx).Exec(`
		UPDATE orders SET status = 'cancelled', cancelled_at = ?, cancel_reason = ?, cancelled_by = 'customer', updated_at = ?
		WHERE id = ? AND user_id = ?`,
		now, reason, now, orderID, state.UserID,
	).Error; err != nil {
		return aicore.ToolResult{Name: "cancel_order", Error: "Failed to cancel order"}, nil
	}

	s.db.WithContext(ctx).Exec(`
		INSERT INTO order_status_history (id, order_id, status, note, created_at)
		VALUES (?, ?, 'cancelled', ?, ?)`,
		uuid.New(), orderID, reason, now,
	)

	guard := NewSafetyGuard(s.db)
	guard.RecordAudit(ctx, state.UserID, "cancel_order", orderIDStr, "cancelled", 1.0, 0, true)

	data, _ := json.Marshal(map[string]any{"cancelled": true, "order_id": orderID.String()})
	return aicore.ToolResult{Name: "cancel_order", Content: string(data)}, nil
}

func (s *AIService) toolRequestRefund(ctx context.Context, state *AgentState, args map[string]any) (aicore.ToolResult, *ChatAction) {
	orderIDStr, _ := args["order_id"].(string)
	reason, _ := args["reason"].(string)

	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		return aicore.ToolResult{Name: "request_refund", Error: "Invalid order ID"}, nil
	}

	var status string
	var totalAmount int64
	if err := s.db.WithContext(ctx).Raw(
		"SELECT status, total_amount FROM orders WHERE id = ? AND user_id = ?",
		orderID, state.UserID,
	).Row().Scan(&status, &totalAmount); err != nil {
		return aicore.ToolResult{Name: "request_refund", Error: "Order not found"}, nil
	}

	if status != "delivered" && status != "cancelled" {
		return aicore.ToolResult{Name: "request_refund", Error: fmt.Sprintf("Refund not available for '%s' orders. Only delivered/cancelled orders qualify.", status)}, nil
	}

	ticketNumber := fmt.Sprintf("TKT-%s-%04d", time.Now().Format("20060102"), time.Now().UnixMilli()%10000)
	subject := fmt.Sprintf("Refund request for order (AI-generated)")

	s.db.WithContext(ctx).Exec(`
		INSERT INTO support_tickets (id, ticket_number, user_id, order_id, category, subject, description, priority, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'refund', ?, ?, 'high', 'open', NOW(), NOW())`,
		uuid.New(), ticketNumber, state.UserID, orderID, subject, reason,
	)

	guard := NewSafetyGuard(s.db)
	guard.RecordAudit(ctx, state.UserID, "request_refund", orderIDStr, ticketNumber, 1.0, 0, true)

	data, _ := json.Marshal(map[string]any{
		"ticket_number": ticketNumber,
		"amount_bdt":    float64(totalAmount) / 100,
		"status":        "submitted",
	})
	return aicore.ToolResult{Name: "request_refund", Content: string(data)}, nil
}

func (s *AIService) toolUpdateDeliveryAddress(ctx context.Context, state *AgentState, args map[string]any) (aicore.ToolResult, *ChatAction) {
	addressIDStr, _ := args["address_id"].(string)
	label, _ := args["label"].(string)
	fullAddress, _ := args["full_address"].(string)
	lat := floatArg(args, "lat", 0)
	lng := floatArg(args, "lng", 0)

	if fullAddress == "" {
		return aicore.ToolResult{Name: "update_delivery_address", Error: "full_address is required"}, nil
	}
	if lat == 0 && lng == 0 {
		lat = state.Lat
		lng = state.Lng
	}
	if label == "" {
		label = "AI Added"
	}

	now := time.Now().UTC()

	if addressIDStr != "" {
		addrID, err := uuid.Parse(addressIDStr)
		if err != nil {
			return aicore.ToolResult{Name: "update_delivery_address", Error: "Invalid address ID"}, nil
		}
		if err := s.db.WithContext(ctx).Exec(`
			UPDATE user_addresses SET label = ?, full_address = ?, location = ST_SetSRID(ST_MakePoint(?, ?), 4326), updated_at = ?
			WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
			label, fullAddress, lng, lat, now, addrID, state.UserID,
		).Error; err != nil {
			return aicore.ToolResult{Name: "update_delivery_address", Error: "Failed to update address"}, nil
		}
		data, _ := json.Marshal(map[string]any{"updated": true, "address_id": addrID.String()})
		return aicore.ToolResult{Name: "update_delivery_address", Content: string(data)}, nil
	}

	newID := uuid.New()
	if err := s.db.WithContext(ctx).Exec(`
		INSERT INTO user_addresses (id, user_id, label, full_address, location, is_default, created_at, updated_at)
		VALUES (?, ?, ?, ?, ST_SetSRID(ST_MakePoint(?, ?), 4326), false, ?, ?)`,
		newID, state.UserID, label, fullAddress, lng, lat, now, now,
	).Error; err != nil {
		return aicore.ToolResult{Name: "update_delivery_address", Error: "Failed to create address"}, nil
	}

	data, _ := json.Marshal(map[string]any{"created": true, "address_id": newID.String()})
	return aicore.ToolResult{Name: "update_delivery_address", Content: string(data)}, nil
}

func (s *AIService) toolUpdateProfile(ctx context.Context, state *AgentState, args map[string]any) (aicore.ToolResult, *ChatAction) {
	fullName, _ := args["full_name"].(string)
	email, _ := args["email"].(string)
	locale, _ := args["locale"].(string)

	updates := make(map[string]any)
	if fullName != "" {
		updates["full_name"] = fullName
	}
	if email != "" {
		updates["email"] = email
	}
	if locale == "bn" || locale == "en" {
		updates["locale"] = locale
	}

	if len(updates) == 0 {
		return aicore.ToolResult{Name: "update_profile", Error: "No fields to update"}, nil
	}

	setClauses := make([]string, 0, len(updates)+1)
	params := make([]any, 0, len(updates)+2)
	for col, val := range updates {
		setClauses = append(setClauses, col+" = ?")
		params = append(params, val)
	}
	setClauses = append(setClauses, "updated_at = ?")
	params = append(params, time.Now().UTC())
	params = append(params, state.UserID)

	query := "UPDATE users SET " + strings.Join(setClauses, ", ") + " WHERE id = ? AND deleted_at IS NULL"
	if err := s.db.WithContext(ctx).Exec(query, params...).Error; err != nil {
		return aicore.ToolResult{Name: "update_profile", Error: "Failed to update profile"}, nil
	}

	data, _ := json.Marshal(map[string]any{"updated": true, "fields": updates})
	return aicore.ToolResult{Name: "update_profile", Content: string(data)}, nil
}

func (s *AIService) toolCreateSupportTicket(ctx context.Context, state *AgentState, args map[string]any) (aicore.ToolResult, *ChatAction) {
	category, _ := args["category"].(string)
	subject, _ := args["subject"].(string)
	description, _ := args["description"].(string)
	orderIDStr, _ := args["order_id"].(string)

	if description == "" {
		for _, key := range []string{"details", "reason", "issue", "message", "complaint", "desc"} {
			if v, ok := args[key].(string); ok && v != "" {
				description = v
				break
			}
		}
	}
	if subject == "" {
		for _, key := range []string{"title", "issue_type", "type"} {
			if v, ok := args[key].(string); ok && v != "" {
				subject = v
				break
			}
		}
	}

	validCategories := map[string]string{
		"driver":          "driver",
		"rider":           "driver",
		"delivery":        "driver",
		"rider_issue":     "driver",
		"rider_behavior":  "driver",
		"driver_behavior": "driver",
		"food":            "order_issue",
		"food_quality":    "order_issue",
		"order":           "order_issue",
		"order_issue":     "order_issue",
		"refund":          "refund",
		"payment":         "payment",
		"account":         "account",
		"merchant":        "merchant",
		"restaurant":      "merchant",
		"other":           "other",
	}
	cat := strings.ToLower(strings.TrimSpace(category))
	normalizedCat, ok := validCategories[cat]
	if !ok {
		normalizedCat = "other"
	}

	if subject == "" {
		subject = "Customer issue: " + normalizedCat
	}
	if description == "" {
		description = "Customer submitted support request"
	}

	ticketNumber := fmt.Sprintf("TKT-%s-%04d", time.Now().Format("20060102"), time.Now().UnixMilli()%10000)
	ticketID := uuid.New()

	var orderPtr *uuid.UUID
	if orderIDStr != "" {
		if oid, err := uuid.Parse(orderIDStr); err == nil {
			orderPtr = &oid
		}
	}

	if err := s.db.WithContext(ctx).Exec(`
		INSERT INTO support_tickets (id, ticket_number, user_id, order_id, category, subject, description, priority, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'normal', 'open', NOW(), NOW())`,
		ticketID, ticketNumber, state.UserID, orderPtr, normalizedCat, subject, description,
	).Error; err != nil {
		return aicore.ToolResult{Name: "create_support_ticket", Error: "Failed to create ticket: " + err.Error()}, nil
	}

	data, _ := json.Marshal(map[string]any{
		"ticket_id":     ticketID.String(),
		"ticket_number": ticketNumber,
		"category":      normalizedCat,
		"status":        "open",
	})
	return aicore.ToolResult{Name: "create_support_ticket", Content: string(data)}, nil
}

func (s *AIService) toolReorder(ctx context.Context, state *AgentState, args map[string]any) (aicore.ToolResult, *ChatAction) {
	orderIDStr, _ := args["order_id"].(string)
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		return aicore.ToolResult{Name: "reorder", Error: "Invalid order ID"}, nil
	}

	var merchantID uuid.UUID
	var merchantName string
	if err := s.db.WithContext(ctx).Raw(`
		SELECT o.merchant_id, COALESCE(m.business_name, '') as merchant_name
		FROM orders o LEFT JOIN merchants m ON m.id = o.merchant_id
		WHERE o.id = ? AND o.user_id = ?`,
		orderID, state.UserID,
	).Row().Scan(&merchantID, &merchantName); err != nil {
		return aicore.ToolResult{Name: "reorder", Error: "Original order not found"}, nil
	}

	type itemRow struct {
		ProductID   uuid.UUID `gorm:"column:product_id"`
		ProductName string    `gorm:"column:product_name"`
		Quantity    int       `gorm:"column:quantity"`
		UnitPrice   int64     `gorm:"column:unit_price"`
	}
	var items []itemRow
	s.db.WithContext(ctx).Raw(`
		SELECT product_id, product_name, quantity, unit_price
		FROM order_items WHERE order_id = ?`, orderID,
	).Scan(&items)

	if len(items) == 0 {
		return aicore.ToolResult{Name: "reorder", Error: "No items found in original order"}, nil
	}

	cartItems := make([]aicore.OrderCartItem, 0, len(items))
	var subtotalPaisa int64
	for _, item := range items {
		priceBDT := float64(item.UnitPrice) / 100
		cartItems = append(cartItems, aicore.OrderCartItem{
			ProductID:    item.ProductID.String(),
			ProductName:  item.ProductName,
			Quantity:     item.Quantity,
			UnitPrice:    priceBDT,
			MerchantID:   merchantID.String(),
			MerchantName: merchantName,
		})
		subtotalPaisa += item.UnitPrice * int64(item.Quantity)
	}

	subtotalBDT := float64(subtotalPaisa) / 100
	deliveryBDT := float64(defaultDeliveryFee) / 100
	totalBDT := subtotalBDT + deliveryBDT

	state.PendingCart = &aicore.CartPreview{
		MerchantID:   merchantID.String(),
		MerchantName: merchantName,
		Items:        cartItems,
		Subtotal:     subtotalBDT,
		DeliveryFee:  deliveryBDT,
		Total:        totalBDT,
	}

	data, _ := json.Marshal(state.PendingCart)
	return aicore.ToolResult{Name: "reorder", Content: string(data)},
		&ChatAction{Type: "cart_preview", Payload: state.PendingCart}
}

func (s *AIService) toolApplyCoupon(ctx context.Context, state *AgentState, args map[string]any) (aicore.ToolResult, *ChatAction) {
	code, _ := args["code"].(string)
	orderAmount := floatArg(args, "order_amount", 0)

	if code == "" {
		return aicore.ToolResult{Name: "apply_coupon", Error: "Coupon code is required"}, nil
	}

	var coupon struct {
		ID              uuid.UUID `gorm:"column:id"`
		Code            string    `gorm:"column:code"`
		Title           string    `gorm:"column:title"`
		Type            string    `gorm:"column:type"`
		Value           int64     `gorm:"column:value"`
		MaxDiscount     *int64    `gorm:"column:max_discount"`
		MinOrderAmount  *int64    `gorm:"column:min_order_amount"`
		MaxUsesPerUser  int       `gorm:"column:max_uses_per_user"`
		UsedCount       int       `gorm:"column:used_count"`
		MaxUsesTotal    *int      `gorm:"column:max_uses_total"`
		ExpiresAt       time.Time `gorm:"column:expires_at"`
	}

	if err := s.db.WithContext(ctx).Raw(`
		SELECT id, code, title, type, value, max_discount, min_order_amount,
			max_uses_per_user, used_count, max_uses_total, expires_at
		FROM coupons WHERE UPPER(code) = UPPER(?) AND is_active = true AND starts_at <= NOW() AND expires_at >= NOW()`,
		code,
	).Scan(&coupon).Error; err != nil || coupon.ID == uuid.Nil {
		return aicore.ToolResult{Name: "apply_coupon", Error: "Invalid or expired coupon code"}, nil
	}

	if coupon.MaxUsesTotal != nil && coupon.UsedCount >= *coupon.MaxUsesTotal {
		return aicore.ToolResult{Name: "apply_coupon", Error: "Coupon usage limit reached"}, nil
	}

	orderAmountPaisa := int64(orderAmount * 100)
	if coupon.MinOrderAmount != nil && orderAmountPaisa < *coupon.MinOrderAmount {
		minBDT := float64(*coupon.MinOrderAmount) / 100
		return aicore.ToolResult{Name: "apply_coupon", Error: fmt.Sprintf("Minimum order amount is ৳%.0f", minBDT)}, nil
	}

	var discountPaisa int64
	switch coupon.Type {
	case "percentage":
		discountPaisa = orderAmountPaisa * coupon.Value / 10000
		if coupon.MaxDiscount != nil && discountPaisa > *coupon.MaxDiscount {
			discountPaisa = *coupon.MaxDiscount
		}
	case "fixed":
		discountPaisa = coupon.Value
	case "free_delivery":
		discountPaisa = defaultDeliveryFee
	default:
		discountPaisa = coupon.Value
	}

	data, _ := json.Marshal(map[string]any{
		"valid":        true,
		"coupon_id":    coupon.ID.String(),
		"code":         coupon.Code,
		"title":        coupon.Title,
		"type":         coupon.Type,
		"discount_bdt": float64(discountPaisa) / 100,
		"expires_at":   coupon.ExpiresAt.Format("2006-01-02"),
	})
	return aicore.ToolResult{Name: "apply_coupon", Content: string(data)}, nil
}

// ── Intent Handlers (called from processIntent) ────────────────────

func (s *AIService) handleCancelIntent(ctx context.Context, userID uuid.UUID, msg, lang string) intentResult {
	if s.hasPendingCartPreview(ctx, userID) {
		reply := "ঠিক আছে, অর্ডার বাতিল করলাম। অন্য কিছু অর্ডার করতে চাইলে বলুন!"
		if lang == "en" {
			reply = "OK, cancelled the order. Tell me if you want to order something else!"
		}
		return intentResult{intent: "order_cancelled", reply: reply}
	}

	var orderID uuid.UUID
	var orderNumber, status string
	if err := s.db.WithContext(ctx).Raw(`
		SELECT id, order_number, status FROM orders
		WHERE user_id = ? AND status IN ('pending', 'confirmed')
		ORDER BY created_at DESC LIMIT 1`, userID,
	).Row().Scan(&orderID, &orderNumber, &status); err != nil {
		reply := "আপনার কোনো বাতিলযোগ্য অর্ডার নেই।"
		if lang == "en" {
			reply = "You don't have any orders that can be cancelled."
		}
		return intentResult{intent: "cancel", reply: reply}
	}

	reply := fmt.Sprintf("আপনার সর্বশেষ অর্ডার %s (স্ট্যাটাস: %s) বাতিল করবো?\n\n\"হ্যাঁ বাতিল করো\" বলুন কনফার্ম করতে।", orderNumber, status)
	if lang == "en" {
		reply = fmt.Sprintf("Cancel your latest order %s (status: %s)?\n\nSay \"yes cancel it\" to confirm.", orderNumber, status)
	}
	return intentResult{intent: "cancel", reply: reply}
}

func (s *AIService) handleRefundIntent(ctx context.Context, userID uuid.UUID, lang string) intentResult {
	var orderNumber string
	var totalAmount int64
	if err := s.db.WithContext(ctx).Raw(`
		SELECT order_number, total_amount FROM orders
		WHERE user_id = ? AND status IN ('delivered', 'cancelled')
		ORDER BY created_at DESC LIMIT 1`, userID,
	).Row().Scan(&orderNumber, &totalAmount); err != nil {
		reply := "রিফান্ডযোগ্য কোনো অর্ডার পাওয়া যায়নি।"
		if lang == "en" {
			reply = "No refund-eligible orders found."
		}
		return intentResult{intent: "refund", reply: reply}
	}

	totalBDT := float64(totalAmount) / 100
	reply := fmt.Sprintf("আপনার অর্ডার %s (৳%.0f) এর জন্য রিফান্ড রিকোয়েস্ট করবেন?\n\nরিফান্ডের কারণ বলুন, যেমন: \"খাবার পাইনি\" বা \"ভুল আইটেম এসেছে\"।", orderNumber, totalBDT)
	if lang == "en" {
		reply = fmt.Sprintf("Request a refund for order %s (৳%.0f)?\n\nPlease tell me the reason, e.g. \"food not received\" or \"wrong items delivered\".", orderNumber, totalBDT)
	}
	return intentResult{intent: "refund", reply: reply}
}

func (s *AIService) handleAddressIntent(ctx context.Context, userID uuid.UUID, lang string) intentResult {
	type addrRow struct {
		ID      uuid.UUID `gorm:"column:id"`
		Label   string    `gorm:"column:label"`
		Address string    `gorm:"column:full_address"`
	}
	var addrs []addrRow
	s.db.WithContext(ctx).Raw(`
		SELECT id, COALESCE(label, '') as label, full_address
		FROM user_addresses WHERE user_id = ? AND deleted_at IS NULL
		ORDER BY is_default DESC, created_at DESC LIMIT 5`, userID,
	).Scan(&addrs)

	if len(addrs) == 0 {
		reply := "আপনার কোনো সেভ করা ঠিকানা নেই। নতুন ঠিকানা যোগ করতে চাইলে বলুন — যেমন: \"ঠিকানা যোগ করো: বাসা ১২, রোড ৫, ধানমন্ডি\"।"
		if lang == "en" {
			reply = "You don't have any saved addresses. To add one, say something like: \"Add address: House 12, Road 5, Dhanmondi\"."
		}
		return intentResult{intent: "address", reply: reply}
	}

	var sb strings.Builder
	if lang == "en" {
		sb.WriteString("Your saved addresses:\n\n")
	} else {
		sb.WriteString("আপনার সেভ করা ঠিকানাগুলো:\n\n")
	}
	for i, a := range addrs {
		lbl := a.Label
		if lbl == "" {
			lbl = "Address"
		}
		sb.WriteString(fmt.Sprintf("%d. **%s** — %s\n", i+1, lbl, a.Address))
	}
	if lang == "en" {
		sb.WriteString("\nSay \"change address\" or \"add new address\" to update.")
	} else {
		sb.WriteString("\n\"ঠিকানা চেঞ্জ করো\" বা \"নতুন ঠিকানা যোগ করো\" বলুন পরিবর্তন করতে।")
	}
	return intentResult{intent: "address", reply: sb.String()}
}

func (s *AIService) handleSupportIntent(ctx context.Context, userID uuid.UUID, lang string) intentResult {
	reply := "আপনার সমস্যাটি সংক্ষেপে বলুন — আমি সাপোর্ট টিকেট তৈরি করে দেবো।\n\n" +
		"যেমন: \"পেমেন্টে সমস্যা হচ্ছে\" বা \"রাইডার আসেনি\"।"
	if lang == "en" {
		reply = "Please briefly describe your issue — I'll create a support ticket for you.\n\n" +
			"For example: \"Payment issue\" or \"Driver didn't arrive\"."
	}
	return intentResult{intent: "support", reply: reply}
}

func (s *AIService) handleReorderIntent(ctx context.Context, userID uuid.UUID, lang string) intentResult {
	type orderRow struct {
		ID           uuid.UUID `gorm:"column:id"`
		OrderNumber  string    `gorm:"column:order_number"`
		MerchantName string    `gorm:"column:merchant_name"`
		TotalAmount  int64     `gorm:"column:total_amount"`
	}
	var orders []orderRow
	s.db.WithContext(ctx).Raw(`
		SELECT o.id, o.order_number, COALESCE(m.business_name, '') as merchant_name, o.total_amount
		FROM orders o LEFT JOIN merchants m ON m.id = o.merchant_id
		WHERE o.user_id = ? AND o.status = 'delivered'
		ORDER BY o.created_at DESC LIMIT 3`, userID,
	).Scan(&orders)

	if len(orders) == 0 {
		reply := "আগের কোনো ডেলিভার হওয়া অর্ডার পাওয়া যায়নি।"
		if lang == "en" {
			reply = "No previous delivered orders found to reorder."
		}
		return intentResult{intent: "reorder", reply: reply}
	}

	var sb strings.Builder
	if lang == "en" {
		sb.WriteString("Your recent delivered orders:\n\n")
	} else {
		sb.WriteString("আপনার সাম্প্রতিক ডেলিভার হওয়া অর্ডার:\n\n")
	}
	for i, o := range orders {
		totalBDT := float64(o.TotalAmount) / 100
		sb.WriteString(fmt.Sprintf("%d. **%s** — %s (৳%.0f)\n", i+1, o.OrderNumber, o.MerchantName, totalBDT))
	}
	if lang == "en" {
		sb.WriteString("\nTell me which one to reorder!")
	} else {
		sb.WriteString("\nকোনটা আবার অর্ডার করবেন বলুন!")
	}
	return intentResult{intent: "reorder", reply: sb.String()}
}

func (s *AIService) handleProfileIntent(ctx context.Context, userID uuid.UUID, lang string) intentResult {
	var fullName, email, locale string
	if err := s.db.WithContext(ctx).Raw(
		"SELECT full_name, COALESCE(email, '') as email, COALESCE(locale, 'bn') as locale FROM users WHERE id = ?", userID,
	).Row().Scan(&fullName, &email, &locale); err != nil {
		reply := "প্রোফাইল তথ্য পাওয়া যায়নি।"
		if lang == "en" {
			reply = "Could not fetch profile information."
		}
		return intentResult{intent: "profile", reply: reply}
	}

	emailDisplay := email
	if emailDisplay == "" {
		if lang == "en" {
			emailDisplay = "Not set"
		} else {
			emailDisplay = "সেট করা হয়নি"
		}
	}

	reply := fmt.Sprintf("আপনার প্রোফাইল:\n\n👤 নাম: %s\n📧 ইমেইল: %s\n🌐 ভাষা: %s\n\nকী পরিবর্তন করতে চান বলুন — যেমন: \"নাম চেঞ্জ করো\" বা \"ইমেইল আপডেট করো\"।", fullName, emailDisplay, locale)
	if lang == "en" {
		reply = fmt.Sprintf("Your profile:\n\n👤 Name: %s\n📧 Email: %s\n🌐 Language: %s\n\nTell me what to change — e.g. \"Change name\" or \"Update email\".", fullName, emailDisplay, locale)
	}
	return intentResult{intent: "profile", reply: reply}
}
