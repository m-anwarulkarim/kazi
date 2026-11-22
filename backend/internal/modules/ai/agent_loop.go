package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
)

const (
	maxAgentIterations = 5
	maxOrderAmountBDT  = 5000
	defaultDeliveryFee = 6000 // 60 BDT in paisa

	agentSystemPrompt = `You are KAZI AI Agent, an intelligent food ordering assistant for KAZI SuperApp in Bangladesh.
You can search restaurants, view menus, check user preferences, build carts, and place orders.

When you need to call a tool, output EXACTLY one JSON block per tool in this format:
` + "```" + `tool
{"name": "tool_name", "args": {"key": "value"}}
` + "```" + `

RULES:
1. Always check user preferences first to personalize recommendations
2. When user asks to order, search for matching restaurants near them
3. Show menu items with prices before building a cart
4. ALWAYS show cart preview and get explicit confirmation before placing order
5. Never place an order without user saying "confirm", "হ্যাঁ", "yes", "কনফার্ম", "অর্ডার দাও"
6. Respond in Bengali by default, English if the user writes in English
7. Maximum spending limit per AI order: 5000 BDT
8. If unsure, ask the user to clarify

Available tools: search_restaurants, get_menu, get_user_preferences, build_cart, place_order, get_user_address`
)

// AgentState tracks the multi-turn agent conversation state.
type AgentState struct {
	ConversationID  uuid.UUID
	UserID          uuid.UUID
	PendingCart     *aicore.CartPreview
	AwaitingConfirm bool
	TotalSpent      float64
	Iterations      int
	Lang            string
	Lat             float64
	Lng             float64
}

// RunAgentLoop executes the agentic tool-use loop.
func (s *AIService) RunAgentLoop(ctx context.Context, state *AgentState, userMessage string) (*ChatResponse, error) {
	if state.AwaitingConfirm && state.PendingCart != nil {
		if isConfirmation(userMessage) {
			return s.executePlaceOrder(ctx, state)
		}
		if isRejection(userMessage) {
			state.PendingCart = nil
			state.AwaitingConfirm = false
			reply := "ঠিক আছে, অর্ডার বাতিল করলাম। অন্য কিছু অর্ডার করতে চাইলে বলুন!"
			if state.Lang == "en" {
				reply = "OK, cancelled the order. Tell me if you want to order something else!"
			}
			return &ChatResponse{
				ConversationID: state.ConversationID.String(),
				Reply:          reply,
				Intent:         "order_cancelled",
				Suggestions:    []string{"অন্য কিছু দেখাও", "সাজেস্ট করো"},
			}, nil
		}
	}

	prefSummary := s.GetPreferenceSummary(ctx, state.UserID, state.Lang)
	systemPrompt := agentSystemPrompt
	if prefSummary != "" {
		systemPrompt += "\n\nUser preferences: " + prefSummary
	}

	chatReq := aicore.ChatRequest{
		SystemPrompt: systemPrompt,
		Messages: []aicore.Message{
			{Role: "user", Content: userMessage},
		},
		MaxTokens:   1024,
		Temperature: 0.3,
	}

	resp, err := s.provider.Chat(ctx, chatReq)
	if err != nil {
		return nil, fmt.Errorf("agent chat: %w", err)
	}

	toolCalls := extractToolCalls(resp.Content)
	if len(toolCalls) == 0 {
		return &ChatResponse{
			ConversationID: state.ConversationID.String(),
			Reply:          resp.Content,
			Intent:         "agent_response",
		}, nil
	}

	var results []aicore.ToolResult
	var lastAction *ChatAction
	for _, tc := range toolCalls {
		result, action := s.executeAgentTool(ctx, state, tc)
		results = append(results, result)
		if action != nil {
			lastAction = action
		}
		s.recordToolAudit(ctx, state, tc, result)
	}

	var resultSummary strings.Builder
	for _, r := range results {
		if r.Error != "" {
			resultSummary.WriteString(fmt.Sprintf("[Tool %s error: %s]\n", r.Name, r.Error))
		} else {
			resultSummary.WriteString(fmt.Sprintf("[Tool %s result: %s]\n", r.Name, r.Content))
		}
	}

	followUp := aicore.ChatRequest{
		SystemPrompt: systemPrompt,
		Messages: []aicore.Message{
			{Role: "user", Content: userMessage},
			{Role: "model", Content: resp.Content},
			{Role: "user", Content: "Tool results:\n" + resultSummary.String() + "\nBased on these results, respond to the user naturally in " + state.Lang + "."},
		},
		MaxTokens:   1024,
		Temperature: 0.4,
	}

	finalResp, err := s.provider.Chat(ctx, followUp)
	if err != nil {
		return s.buildFallbackResponse(state, results, lastAction), nil
	}

	chatResp := &ChatResponse{
		ConversationID: state.ConversationID.String(),
		Reply:          finalResp.Content,
		Intent:         "agent_response",
		Action:         lastAction,
	}

	if state.AwaitingConfirm {
		if state.Lang == "en" {
			chatResp.Suggestions = []string{"Yes, place order", "No, cancel", "Change items"}
		} else {
			chatResp.Suggestions = []string{"হ্যাঁ, অর্ডার দাও", "না, বাতিল", "আইটেম বদলাও"}
		}
	}

	return chatResp, nil
}

// executeAgentTool runs a single tool and returns the result.
func (s *AIService) executeAgentTool(ctx context.Context, state *AgentState, tc aicore.ToolCall) (aicore.ToolResult, *ChatAction) {
	switch tc.Name {
	case "search_restaurants":
		return s.toolSearchRestaurants(ctx, state, tc.Args)
	case "get_menu":
		return s.toolGetMenu(ctx, tc.Args)
	case "get_user_preferences":
		return s.toolGetPreferences(ctx, state)
	case "build_cart":
		return s.toolBuildCart(ctx, state, tc.Args)
	case "get_user_address":
		return s.toolGetAddress(ctx, state)
	case "place_order":
		state.AwaitingConfirm = true
		return aicore.ToolResult{
			Name:    "place_order",
			Content: "Order requires user confirmation. Ask the user to confirm before placing.",
		}, nil
	// ── Customer Service Tools ──────────────────────────────────
	case "get_order_status":
		return s.toolGetOrderStatus(ctx, state, tc.Args)
	case "list_my_orders":
		return s.toolListMyOrders(ctx, state, tc.Args)
	case "cancel_order":
		return s.toolCancelOrder(ctx, state, tc.Args)
	case "request_refund":
		return s.toolRequestRefund(ctx, state, tc.Args)
	case "update_delivery_address":
		return s.toolUpdateDeliveryAddress(ctx, state, tc.Args)
	case "update_profile":
		return s.toolUpdateProfile(ctx, state, tc.Args)
	case "create_support_ticket":
		return s.toolCreateSupportTicket(ctx, state, tc.Args)
	case "reorder":
		return s.toolReorder(ctx, state, tc.Args)
	case "apply_coupon":
		return s.toolApplyCoupon(ctx, state, tc.Args)
	default:
		return aicore.ToolResult{Name: tc.Name, Error: "unknown tool"}, nil
	}
}

// ── Tool Implementations ────────────────────────────────────────────

func (s *AIService) toolSearchRestaurants(ctx context.Context, state *AgentState, args map[string]any) (aicore.ToolResult, *ChatAction) {
	query, _ := args["query"].(string)
	if query == "" {
		return aicore.ToolResult{Name: "search_restaurants", Error: "query is required"}, nil
	}

	lat := floatArg(args, "lat", state.Lat)
	lng := floatArg(args, "lng", state.Lng)
	limit := intArg(args, "limit", 5)

	type row struct {
		ID         uuid.UUID `gorm:"column:id"`
		Name       string    `gorm:"column:name"`
		Rating     float64   `gorm:"column:rating"`
		Address    string    `gorm:"column:address"`
		DistanceKm float64   `gorm:"column:distance_km"`
	}

	var rows []row
	err := s.db.WithContext(ctx).Raw(`
		SELECT DISTINCT m.id, m.business_name AS name,
			COALESCE(m.rating_avg, 0) AS rating,
			COALESCE(m.full_address, '') AS address,
			CASE WHEN m.location IS NOT NULL AND ? != 0 THEN
				ROUND((ST_Distance(m.location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0)::numeric, 1)
			ELSE 999 END AS distance_km
		FROM merchants m
		LEFT JOIN products p ON p.merchant_id = m.id AND p.deleted_at IS NULL
		WHERE m.status = 'active' AND m.deleted_at IS NULL
			AND (m.business_name ILIKE ? OR COALESCE(p.name, '') ILIKE ?)
		ORDER BY distance_km ASC
		LIMIT ?
	`, lng, lng, lat, "%"+query+"%", "%"+query+"%", limit).Scan(&rows).Error

	if err != nil {
		return aicore.ToolResult{Name: "search_restaurants", Error: "search failed: " + err.Error()}, nil
	}
	if len(rows) == 0 {
		return aicore.ToolResult{Name: "search_restaurants", Content: "[]"}, nil
	}

	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{
			"id":          r.ID.String(),
			"name":        r.Name,
			"rating":      r.Rating,
			"distance_km": r.DistanceKm,
			"address":     r.Address,
		})
	}
	b, _ := json.Marshal(out)
	return aicore.ToolResult{Name: "search_restaurants", Content: string(b)},
		&ChatAction{Type: "show_restaurants", Payload: out}
}

func (s *AIService) toolGetMenu(ctx context.Context, args map[string]any) (aicore.ToolResult, *ChatAction) {
	merchantIDStr, _ := args["merchant_id"].(string)
	merchantID, err := uuid.Parse(merchantIDStr)
	if err != nil {
		return aicore.ToolResult{Name: "get_menu", Error: "invalid merchant_id"}, nil
	}

	category, _ := args["category"].(string)

	type menuRow struct {
		ID          uuid.UUID `gorm:"column:id"`
		Name        string    `gorm:"column:name"`
		NameBn      string    `gorm:"column:name_bn"`
		Price       int64     `gorm:"column:price"`
		PrepTimeMin int       `gorm:"column:prep_time_min"`
		CategoryID  *string   `gorm:"column:category_id"`
	}

	q := s.db.WithContext(ctx)
	if category != "" {
		q = q.Raw(`
			SELECT p.id, p.name, COALESCE(p.name_bn, '') AS name_bn, p.price, COALESCE(p.prep_time_min, 20) AS prep_time_min,
				p.category_id::text AS category_id
			FROM products p
			LEFT JOIN product_categories c ON c.id = p.category_id
			WHERE p.merchant_id = ? AND p.is_available = true AND p.deleted_at IS NULL
				AND (c.name ILIKE ? OR COALESCE(c.name_bn, '') ILIKE ?)
			ORDER BY p.name ASC LIMIT 20
		`, merchantID, "%"+category+"%", "%"+category+"%")
	} else {
		q = q.Raw(`
			SELECT p.id, p.name, COALESCE(p.name_bn, '') AS name_bn, p.price, COALESCE(p.prep_time_min, 20) AS prep_time_min,
				p.category_id::text AS category_id
			FROM products p
			WHERE p.merchant_id = ? AND p.is_available = true AND p.deleted_at IS NULL
			ORDER BY p.name ASC LIMIT 30
		`, merchantID)
	}

	var rows []menuRow
	if err := q.Scan(&rows).Error; err != nil {
		return aicore.ToolResult{Name: "get_menu", Error: "menu query failed: " + err.Error()}, nil
	}

	items := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		items = append(items, map[string]any{
			"id":            r.ID.String(),
			"name":          r.Name,
			"name_bn":       r.NameBn,
			"price_bdt":     float64(r.Price) / 100.0,
			"prep_time_min": r.PrepTimeMin,
		})
	}
	b, _ := json.Marshal(items)
	return aicore.ToolResult{Name: "get_menu", Content: string(b)},
		&ChatAction{Type: "show_menu", Payload: map[string]any{"merchant_id": merchantIDStr, "items": items}}
}

func (s *AIService) toolGetPreferences(ctx context.Context, state *AgentState) (aicore.ToolResult, *ChatAction) {
	prefs, err := s.GetUserPreferences(ctx, state.UserID)
	if err != nil || prefs == nil {
		return aicore.ToolResult{Name: "get_user_preferences", Content: `{"note":"no preferences found, user is new"}`}, nil
	}
	b, _ := json.Marshal(prefs)
	return aicore.ToolResult{Name: "get_user_preferences", Content: string(b)}, nil
}

func (s *AIService) toolBuildCart(ctx context.Context, state *AgentState, args map[string]any) (aicore.ToolResult, *ChatAction) {
	merchantIDStr, _ := args["merchant_id"].(string)
	merchantID, err := uuid.Parse(merchantIDStr)
	if err != nil {
		return aicore.ToolResult{Name: "build_cart", Error: "invalid merchant_id"}, nil
	}

	itemsRaw, ok := args["items"]
	if !ok {
		return aicore.ToolResult{Name: "build_cart", Error: "items are required"}, nil
	}
	itemsJSON, _ := json.Marshal(itemsRaw)
	var requestItems []struct {
		ProductID string `json:"product_id"`
		Quantity  int    `json:"quantity"`
	}
	if err := json.Unmarshal(itemsJSON, &requestItems); err != nil || len(requestItems) == 0 {
		return aicore.ToolResult{Name: "build_cart", Error: "invalid items format"}, nil
	}

	productIDs := make([]uuid.UUID, 0, len(requestItems))
	qtyMap := make(map[uuid.UUID]int)
	for _, item := range requestItems {
		pid, err := uuid.Parse(item.ProductID)
		if err != nil {
			continue
		}
		productIDs = append(productIDs, pid)
		qty := item.Quantity
		if qty <= 0 {
			qty = 1
		}
		qtyMap[pid] = qty
	}

	type productRow struct {
		ID    uuid.UUID `gorm:"column:id"`
		Name  string    `gorm:"column:name"`
		Price int64     `gorm:"column:price"`
	}
	var products []productRow
	if err := s.db.WithContext(ctx).Raw(
		"SELECT id, name, price FROM products WHERE id IN ? AND is_available = true AND deleted_at IS NULL",
		productIDs,
	).Scan(&products).Error; err != nil {
		return aicore.ToolResult{Name: "build_cart", Error: "product lookup failed"}, nil
	}

	var merchantName string
	s.db.WithContext(ctx).Raw("SELECT business_name FROM merchants WHERE id = ?", merchantID).Scan(&merchantName)

	var subtotalPaisa int64
	cartItems := make([]aicore.OrderCartItem, 0, len(products))
	for _, p := range products {
		qty := qtyMap[p.ID]
		if qty <= 0 {
			qty = 1
		}
		subtotalPaisa += p.Price * int64(qty)
		cartItems = append(cartItems, aicore.OrderCartItem{
			ProductID:    p.ID.String(),
			ProductName:  p.Name,
			Quantity:     qty,
			UnitPrice:    float64(p.Price) / 100.0,
			MerchantID:   merchantIDStr,
			MerchantName: merchantName,
		})
	}

	subtotalBDT := float64(subtotalPaisa) / 100.0
	deliveryBDT := float64(defaultDeliveryFee) / 100.0
	totalBDT := subtotalBDT + deliveryBDT

	if totalBDT > maxOrderAmountBDT {
		return aicore.ToolResult{
			Name:  "build_cart",
			Error: fmt.Sprintf("Order total ৳%.0f exceeds the AI ordering limit of ৳%d. Please reduce items.", totalBDT, maxOrderAmountBDT),
		}, nil
	}

	addr := s.getDefaultAddress(ctx, state.UserID)

	cart := &aicore.CartPreview{
		MerchantID:   merchantIDStr,
		MerchantName: merchantName,
		Items:        cartItems,
		Subtotal:     subtotalBDT,
		DeliveryFee:  deliveryBDT,
		Total:        totalBDT,
		Address:      addr,
	}
	state.PendingCart = cart
	state.AwaitingConfirm = true

	b, _ := json.Marshal(cart)
	return aicore.ToolResult{Name: "build_cart", Content: string(b)},
		&ChatAction{Type: "cart_preview", Payload: cart}
}

func (s *AIService) toolGetAddress(ctx context.Context, state *AgentState) (aicore.ToolResult, *ChatAction) {
	type addrRow struct {
		ID          uuid.UUID `gorm:"column:id"`
		Label       string    `gorm:"column:label"`
		FullAddress string    `gorm:"column:full_address"`
		IsDefault   bool      `gorm:"column:is_default"`
		Lat         float64   `gorm:"column:lat"`
		Lng         float64   `gorm:"column:lng"`
	}

	var rows []addrRow
	if err := s.db.WithContext(ctx).Raw(`
		SELECT id, COALESCE(label, '') AS label, full_address,
			is_default,
			ST_Y(location::geometry) AS lat, ST_X(location::geometry) AS lng
		FROM user_addresses
		WHERE user_id = ? AND deleted_at IS NULL
		ORDER BY is_default DESC, created_at DESC
		LIMIT 3
	`, state.UserID).Scan(&rows).Error; err != nil || len(rows) == 0 {
		return aicore.ToolResult{Name: "get_user_address", Content: "[]"}, nil
	}

	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{
			"id":           r.ID.String(),
			"label":        r.Label,
			"full_address": r.FullAddress,
			"is_default":   r.IsDefault,
			"lat":          r.Lat,
			"lng":          r.Lng,
		})
	}
	b, _ := json.Marshal(out)
	return aicore.ToolResult{Name: "get_user_address", Content: string(b)}, nil
}

// ── Order Placement ─────────────────────────────────────────────────

func (s *AIService) executePlaceOrder(ctx context.Context, state *AgentState) (*ChatResponse, error) {
	cart := state.PendingCart
	if cart == nil {
		return &ChatResponse{
			ConversationID: state.ConversationID.String(),
			Reply:          "কোনো কার্ট পাওয়া যায়নি। আবার শুরু করুন।",
			Intent:         "order_error",
		}, nil
	}

	if cart.Total > maxOrderAmountBDT {
		state.PendingCart = nil
		state.AwaitingConfirm = false
		reply := fmt.Sprintf("অর্ডারের মোট ৳%.0f সর্বোচ্চ সীমা ৳%d এর বেশি। অনুগ্রহ করে ম্যানুয়ালি অর্ডার করুন।", cart.Total, maxOrderAmountBDT)
		if state.Lang == "en" {
			reply = fmt.Sprintf("Order total ৳%.0f exceeds the AI limit of ৳%d. Please order manually.", cart.Total, maxOrderAmountBDT)
		}
		return &ChatResponse{
			ConversationID: state.ConversationID.String(),
			Reply:          reply,
			Intent:         "order_limit_exceeded",
			Action:         &ChatAction{Type: "navigate", Payload: map[string]string{"route": "/"}},
		}, nil
	}

	merchantID, err := uuid.Parse(cart.MerchantID)
	if err != nil {
		return nil, fmt.Errorf("invalid merchant id in cart: %w", err)
	}

	orderID := uuid.New()
	orderNumber := fmt.Sprintf("KZ%d%04d", time.Now().Unix()%100000, time.Now().Nanosecond()%10000)
	subtotalPaisa := int64(math.Round(cart.Subtotal * 100))
	deliveryPaisa := int64(math.Round(cart.DeliveryFee * 100))
	totalPaisa := subtotalPaisa + deliveryPaisa
	now := time.Now().UTC()

	err = s.db.WithContext(ctx).Exec(`
		INSERT INTO orders (
			id, created_at, order_number, user_id, merchant_id,
			status, order_type, payment_status, payment_method,
			delivery_address,
			subtotal, delivery_fee, service_fee, tax_amount, discount_amount, tip_amount, total_amount,
			metadata, updated_at
		) VALUES (
			?, ?, ?, ?, ?,
			'pending', 'delivery', 'pending', 'cod',
			?,
			?, ?, 0, 0, 0, 0, ?,
			?::jsonb, ?
		)`,
		orderID, now, orderNumber, state.UserID, merchantID,
		cart.Address,
		subtotalPaisa, deliveryPaisa, totalPaisa,
		`{"source":"ai_agent","conversation_id":"`+state.ConversationID.String()+`"}`,
		now,
	).Error
	if err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	for _, item := range cart.Items {
		productID, _ := uuid.Parse(item.ProductID)
		unitPaisa := int64(math.Round(item.UnitPrice * 100))
		totalItemPaisa := unitPaisa * int64(item.Quantity)
		_ = s.db.WithContext(ctx).Exec(`
			INSERT INTO order_items (id, order_id, product_id, product_name, quantity, unit_price, total_price, status, created_at)
			VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, 'pending', ?)`,
			orderID, productID, item.ProductName, item.Quantity, unitPaisa, totalItemPaisa, now,
		).Error
	}

	_ = s.db.WithContext(ctx).Exec(`
		INSERT INTO order_status_history (id, order_id, status, note, created_at)
		VALUES (gen_random_uuid(), ?, 'pending', 'Order placed by AI Agent', ?)`,
		orderID, now,
	).Error

	s.recordOrderAudit(ctx, state, orderID, orderNumber, cart)

	state.PendingCart = nil
	state.AwaitingConfirm = false
	state.TotalSpent += cart.Total

	reply := fmt.Sprintf(
		"আপনার অর্ডার সফলভাবে দেওয়া হয়েছে! 🎉\n\nঅর্ডার নম্বর: **%s**\nমোট: **৳%.0f**\nপেমেন্ট: ক্যাশ অন ডেলিভারি\n\nঅর্ডার ট্র্যাক করতে পারবেন।",
		orderNumber, cart.Total,
	)
	if state.Lang == "en" {
		reply = fmt.Sprintf(
			"Your order has been placed successfully! 🎉\n\nOrder #: **%s**\nTotal: **৳%.0f**\nPayment: Cash on Delivery\n\nYou can track your order.",
			orderNumber, cart.Total,
		)
	}

	return &ChatResponse{
		ConversationID: state.ConversationID.String(),
		Reply:          reply,
		Intent:         "order_placed",
		Action:         &ChatAction{Type: "order_confirmed", Payload: map[string]any{"order_id": orderID.String(), "order_number": orderNumber, "total": cart.Total}},
		Suggestions:    []string{"অর্ডার ট্র্যাক করো", "আরেকটা অর্ডার দিতে চাই"},
	}, nil
}

// ── Helper Functions ────────────────────────────────────────────────

func (s *AIService) getDefaultAddress(ctx context.Context, userID uuid.UUID) string {
	var addr string
	s.db.WithContext(ctx).Raw(
		"SELECT full_address FROM user_addresses WHERE user_id = ? AND deleted_at IS NULL ORDER BY is_default DESC, created_at DESC LIMIT 1",
		userID,
	).Scan(&addr)
	return addr
}

func isConfirmation(msg string) bool {
	lower := strings.ToLower(msg)
	keywords := []string{
		"হ্যাঁ", "হা", "yes", "confirm", "কনফার্ম", "অর্ডার দাও", "দাও", "করো",
		"ঠিক আছে", "ok", "okay", "sure", "yeah", "yep", "place order", "place it",
		"অর্ডার করো", "দে", "go ahead",
	}
	for _, kw := range keywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func isRejection(msg string) bool {
	lower := strings.ToLower(msg)
	keywords := []string{
		"না", "no", "cancel", "বাতিল", "থাক", "দরকার নাই", "নাহ", "nah", "nope",
		"don't", "stop", "বাদ দাও", "চাই না", "রদ",
	}
	for _, kw := range keywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

var toolCallRe = regexp.MustCompile("(?s)```(?:tool|json)\\s*\\n(\\{.*?\\})\\s*\\n```")

func extractToolCalls(text string) []aicore.ToolCall {
	matches := toolCallRe.FindAllStringSubmatch(text, maxAgentIterations)
	var calls []aicore.ToolCall
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		var tc aicore.ToolCall
		if err := json.Unmarshal([]byte(m[1]), &tc); err == nil && tc.Name != "" {
			calls = append(calls, tc)
		}
	}

	if len(calls) == 0 {
		var tc aicore.ToolCall
		trimmed := strings.TrimSpace(text)
		if strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}") {
			if err := json.Unmarshal([]byte(trimmed), &tc); err == nil && tc.Name != "" {
				calls = append(calls, tc)
			}
		}
	}

	return calls
}

func (s *AIService) buildFallbackResponse(state *AgentState, results []aicore.ToolResult, action *ChatAction) *ChatResponse {
	var sb strings.Builder
	for _, r := range results {
		if r.Error != "" {
			continue
		}
		if r.Name == "search_restaurants" {
			if state.Lang == "en" {
				sb.WriteString("Here are the restaurants I found:\n")
			} else {
				sb.WriteString("এই রেস্তোরাঁগুলো পেয়েছি:\n")
			}
			sb.WriteString(r.Content)
			sb.WriteString("\n")
		} else if r.Name == "get_menu" {
			if state.Lang == "en" {
				sb.WriteString("Menu items:\n")
			} else {
				sb.WriteString("মেনু আইটেম:\n")
			}
			sb.WriteString(r.Content)
			sb.WriteString("\n")
		} else if r.Name == "build_cart" {
			if state.Lang == "en" {
				sb.WriteString("Cart preview:\n")
			} else {
				sb.WriteString("কার্ট প্রিভিউ:\n")
			}
			sb.WriteString(r.Content)
			sb.WriteString("\n")
		}
	}

	if sb.Len() == 0 {
		if state.Lang == "en" {
			sb.WriteString("I found some results. How would you like to proceed?")
		} else {
			sb.WriteString("কিছু ফলাফল পেয়েছি। কীভাবে এগোতে চান?")
		}
	}

	return &ChatResponse{
		ConversationID: state.ConversationID.String(),
		Reply:          sb.String(),
		Intent:         "agent_fallback",
		Action:         action,
	}
}

func (s *AIService) recordToolAudit(ctx context.Context, state *AgentState, tc aicore.ToolCall, result aicore.ToolResult) {
	status := "success"
	if result.Error != "" {
		status = "error"
	}
	argsJSON, _ := json.Marshal(tc.Args)
	s.RecordAuditLog(ctx, AIAuditEntry{
		UserID:  state.UserID,
		Feature: "agent_tool_" + tc.Name,
		Prompt:  string(argsJSON),
		Response: TruncateRunes(result.Content, 300),
		Status:  status,
		Note:    fmt.Sprintf("tool=%s conv=%s", tc.Name, state.ConversationID),
	})
}

func (s *AIService) recordOrderAudit(ctx context.Context, state *AgentState, orderID uuid.UUID, orderNumber string, cart *aicore.CartPreview) {
	cartJSON, _ := json.Marshal(cart)
	_ = s.db.WithContext(ctx).Exec(`
		INSERT INTO ai_audit_logs (
			id, user_id, user_role, feature, provider, model,
			prompt_preview, response_preview, tokens_in, tokens_out,
			latency_ms, cached, flagged, flag_reason, status, created_at
		) VALUES (
			gen_random_uuid(), ?, 'customer', 'ai_order_placed', 'agent', 'agent',
			?, ?, 0, 0,
			0, false, false, NULL, 'success', now()
		)`,
		state.UserID,
		TruncateRunes(string(cartJSON), 300),
		TruncateRunes(fmt.Sprintf("order_id=%s order_number=%s total=%.0f", orderID, orderNumber, cart.Total), 300),
	).Error
}

// ── Argument Helpers ────────────────────────────────────────────────

func floatArg(args map[string]any, key string, fallback float64) float64 {
	if v, ok := args[key]; ok {
		switch n := v.(type) {
		case float64:
			return n
		case int:
			return float64(n)
		case json.Number:
			f, _ := n.Float64()
			return f
		}
	}
	return fallback
}

func intArg(args map[string]any, key string, fallback int) int {
	if v, ok := args[key]; ok {
		switch n := v.(type) {
		case float64:
			return int(n)
		case int:
			return n
		case json.Number:
			i, _ := n.Int64()
			return int(i)
		}
	}
	return fallback
}
