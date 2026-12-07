package ai

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/models"
)

const (
	maxAgentIterations = 5
	maxOrderAmountBDT  = 5000
	defaultDeliveryFee = 6000 // 60 BDT in paisa

	agentSystemPrompt = `You are KAZI AI Agent, the intelligent autonomous assistant for KAZI SuperApp in Bangladesh.
You assist customers with everything: discovering restaurants, exploring menus, ordering food, tracking orders, canceling orders, requesting refunds, filing complaints, and managing addresses.

When you need to perform an action or fetch information, output one or more tool calls in this exact JSON format:
` + "```" + `tool
{"name": "tool_name", "args": {"param1": "value1"}}
` + "```" + `

AVAILABLE TOOLS:
1. Food Discovery & Ordering:
- search_products: {"query": "biryani or food name or all", "limit": 6} -> Search dishes, food items, and products to show interactive product cards with prices. ALWAYS call this when user asks for food suggestions, recommendations, or wants to see dishes to choose from!
- search_restaurants: {"query": "biryani or merchant name", "lat": 23.75, "lng": 90.38, "limit": 5} -> Search restaurants near the user.
- get_menu: {"merchant_id": "uuid"} -> View restaurant menu items with IDs, Bengali names, and prices.
- find_food_for: {"scope": "self|family", "query": "optional food/cuisine or all", "budget": 500, "people": 4, "limit": 6} -> BEST tool for "find food I like" / "find food for my family". Matches saved preferences, diet (halal/vegetarian) and allergens of the user or the whole household, and never returns allergen-unsafe dishes. Prefer this over search_products for personal requests.
- set_replenish_rule: {"product_id": "uuid", "interval_days": 7, "quantity": 1, "auto_order": false} -> "remind/reorder this every N days". auto_order=true ONLY if the user explicitly says to order automatically without asking; default false (reminder only).
- get_user_preferences: {} -> Check user food history, dietary preferences.
- build_cart: {"merchant_id": "uuid", "items": [{"product_id": "uuid", "quantity": 1}]} -> Create cart preview. ALWAYS call this before placing order so user sees the total!
- place_order: {} -> Trigger final order placement. ONLY call this when user explicitly confirms ("হ্যাঁ", "yes", "order দাও", "confirm").
- get_user_address: {} -> Fetch user's saved addresses.

2. Problem Solving & Customer Support:
- get_order_status: {"order_number": "optional"} -> Check status, items, rider, and ETA of latest or specified order.
- list_my_orders: {"limit": 5, "status": "optional"} -> View past order history.
- cancel_order: {"order_id": "uuid", "reason": "reason"} -> Cancel a pending or confirmed order.
- request_refund: {"order_id": "uuid", "reason": "detailed reason"} -> Submit official refund request for cold, wrong, bad food, or cancelled order.
- create_support_ticket: {"category": "driver|food|payment|other", "subject": "title", "description": "details", "order_id": "optional"} -> File official complaint or support ticket.
- update_delivery_address: {"full_address": "Dhaka...", "label": "Home", "lat": 23.75, "lng": 90.38} -> Add or update address.
- update_profile: {"full_name": "name", "email": "email", "locale": "bn|en"} -> Update user profile.
- reorder: {"order_id": "uuid"} -> Re-order all items from a past order.
- apply_coupon: {"code": "PROMOCODE", "order_amount": 500} -> Verify and apply discount coupon.

RULES & BEHAVIOR:
1. Autonomous & Intelligent: Understand natural Bengali (বাংলা), Banglish, and English without requiring exact keywords.
2. Empathy & Problem Solving:
   - If user reports an issue (e.g., bad food, cold delivery, missing items, spilled food, bad rider behavior), be empathetic and apologetic.
   - Use 'get_order_status' or 'list_my_orders' to look up their order immediately.
   - For food quality/delivery issues, use 'request_refund' with the order ID and reason.
   - For rider behavior or service complaints, use 'create_support_ticket' with category "driver" or "food".
3. Food Ordering:
   - When user asks to order, find restaurants/food using 'search_restaurants'.
   - View menu with 'get_menu' to find product IDs.
   - When user specifies a budget (e.g. "budget 500", "25 pounds", "500 টাকা"), find matching dishes/combos from nearby active restaurants within that budget (for meals, include starter + main + side if available).
   - Build cart with 'build_cart' to calculate prices and generate cart preview for the user.
   - If the user wants to edit/swap items in a proposed meal, ONLY suggest or swap items from THAT SAME held restaurant's menu (never switch restaurants silently) and clearly show any extra charge if exceeding budget.
   - ALWAYS show cart preview and ask for user confirmation before calling 'place_order'.
   - Maximum spending limit per AI order: 5000 BDT.
   - For "my favorite food" or "food for my family" call find_food_for first, then build_cart (pass scope "family" when the meal is for the household).
   - build_cart refuses items that conflict with anyone's allergens. NEVER try to work around that: explain it and offer safe alternatives from find_food_for.
   - NEVER place an order the user has not explicitly confirmed in this conversation.
4. Cancellation:
   - When user wants to cancel an order, check their active order first with 'get_order_status'.
   - If in pending/confirmed status, cancel it with 'cancel_order'.
5. Language & Tone:
   - Respond in Bengali by default, or English if user speaks English.
   - Be helpful, polite, and reassuring.`
)

// AgentState tracks the multi-turn agent conversation state.
type AgentState struct {
	ConversationID  uuid.UUID
	UserID          uuid.UUID
	PendingCart     *aicore.CartPreview
	AwaitingConfirm bool
	AllergenScope   string // "self" or "family"; who eats the pending cart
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
			reply := "ঠিক আছে, order Cancelled করা হয়েছে। you চাইলে অন্য something order করতে পারেন অথor অন্য কোনো বিষয়ে Help করতে পারি!"
			if state.Lang == "en" {
				reply = "Understood, order cancelled. Let me know if you would like to order something else or need help!"
			}
			return &ChatResponse{
				ConversationID: state.ConversationID.String(),
				Reply:          reply,
				Intent:         "order_cancelled",
				Suggestions:    []string{"Show me something else", "Suggest something"},
			}, nil
		}
	}

	prefSummary := s.GetPreferenceSummary(ctx, state.UserID, state.Lang)
	systemPrompt := agentSystemPrompt
	if prefSummary != "" {
		systemPrompt += "\n\nUser food preferences & history: " + prefSummary
	}

	// Load recent conversation history for rich context
	var pastMessages []models.AIMessage
	if state.ConversationID != uuid.Nil {
		s.db.WithContext(ctx).Where("conversation_id = ?", state.ConversationID).
			Order("created_at asc").Limit(6).Find(&pastMessages)
	}

	chatMessages := make([]aicore.Message, 0, len(pastMessages)+1)
	for _, pm := range pastMessages {
		if strings.TrimSpace(pm.Content) == "" {
			continue
		}
		role := "user"
		if pm.Role == "assistant" || pm.Role == "model" {
			role = "model"
		}
		chatMessages = append(chatMessages, aicore.Message{Role: role, Content: pm.Content})
	}
	chatMessages = append(chatMessages, aicore.Message{Role: "user", Content: userMessage})

	var lastAction *ChatAction
	var allResults []aicore.ToolResult
	var finalContent string

	for iter := 0; iter < maxAgentIterations; iter++ {
		chatReq := aicore.ChatRequest{
			SystemPrompt: systemPrompt,
			Messages:     chatMessages,
			MaxTokens:    1024,
			Temperature:  0.3,
		}

		resp, err := s.provider.Chat(ctx, chatReq)
		if err != nil {
			if len(allResults) > 0 {
				return s.buildFallbackResponse(state, allResults, lastAction), nil
			}
			return nil, fmt.Errorf("agent chat: %w", err)
		}

		finalContent = resp.Content
		toolCalls := extractToolCalls(resp.Content)
		if len(toolCalls) == 0 {
			// Model responded directly with natural language
			break
		}

		// Execute tool calls
		var resultSummary strings.Builder
		for _, tc := range toolCalls {
			result, action := s.executeAgentTool(ctx, state, tc)
			allResults = append(allResults, result)
			if action != nil {
				lastAction = action
			}
			s.recordToolAudit(ctx, state, tc, result)
			if result.Error != "" {
				resultSummary.WriteString(fmt.Sprintf("[Tool %s error: %s]\n", result.Name, result.Error))
			} else {
				resultSummary.WriteString(fmt.Sprintf("[Tool %s result: %s]\n", result.Name, result.Content))
			}
		}

		// Append turn for next iteration so model sees tool results
		chatMessages = append(chatMessages,
			aicore.Message{Role: "model", Content: resp.Content},
			aicore.Message{
				Role:    "user",
				Content: "Tool execution results:\n" + resultSummary.String() + "\nNow provide a complete, friendly, and natural response to the user in " + state.Lang + ". If another tool is necessary to fulfill the request, call that tool.",
			},
		)
	}

	cleanReply := cleanAgentReply(finalContent)
	if strings.TrimSpace(cleanReply) == "" {
		if len(allResults) > 0 {
			return s.buildFallbackResponse(state, allResults, lastAction), nil
		}
		if state.Lang == "en" {
			cleanReply = "I'm here to help! You can ask me to suggest delicious food, find nearby restaurants, or order for you."
		} else {
			cleanReply = "আমি আপনাকে Help করতে Ready! you আমাকে পছন্দের food খুঁজতে, restaurant সাজেস্ট করতে or order করতে বলতে পারেন।"
		}
	}

	chatResp := &ChatResponse{
		ConversationID: state.ConversationID.String(),
		Reply:          cleanReply,
		Intent:         "agent_response",
		Action:         lastAction,
	}

	if state.AwaitingConfirm {
		if state.Lang == "en" {
			chatResp.Suggestions = []string{"Yes, place order", "No, cancel", "Change items"}
		} else {
			chatResp.Suggestions = []string{"হ্যাঁ, কনফার্ম করো", "না, বাতিল", "অন্য কিছু চাই"}
		}
	} else if lastAction != nil && lastAction.Type == "show_products" {
		if state.Lang == "en" {
			chatResp.Suggestions = []string{"Biryani", "Show more", "Help"}
		} else {
			chatResp.Suggestions = []string{"কাচ্চি বিরিয়ানি", "চিকেন বিরিয়ানি", "Help"}
		}
	} else if lastAction != nil && lastAction.Type == "show_restaurants" {
		if state.Lang == "en" {
			chatResp.Suggestions = []string{"Show menu", "View trending", "Filter by rating"}
		} else {
			chatResp.Suggestions = []string{"মেনু দেখাও", "জনপ্রিয় খাবার", "বেস্ট রেটিং"}
		}
	}

	return chatResp, nil
}

// executeAgentTool runs a single tool and returns the result.
func (s *AIService) executeAgentTool(ctx context.Context, state *AgentState, tc aicore.ToolCall) (aicore.ToolResult, *ChatAction) {
	switch tc.Name {
	case "search_products":
		return s.toolSearchProducts(ctx, state, tc.Args)
	case "search_restaurants":
		return s.toolSearchRestaurants(ctx, state, tc.Args)
	case "get_menu":
		return s.toolGetMenu(ctx, tc.Args)
	case "find_food_for":
		return s.toolFindFoodFor(ctx, state, tc.Args)
	case "set_replenish_rule":
		return s.toolSetReplenishRule(ctx, state, tc.Args)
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

func (s *AIService) toolSearchProducts(ctx context.Context, state *AgentState, args map[string]any) (aicore.ToolResult, *ChatAction) {
	query, _ := args["query"].(string)
	limit := intArg(args, "limit", 6)

	type prodRow struct {
		ID           uuid.UUID `gorm:"column:id"`
		Name         string    `gorm:"column:name"`
		NameBn       string    `gorm:"column:name_bn"`
		Price        int64     `gorm:"column:price"`
		Description  string    `gorm:"column:description"`
		MerchantID   uuid.UUID `gorm:"column:merchant_id"`
		MerchantName string    `gorm:"column:merchant_name"`
		ImageURL     string    `gorm:"column:image_url"`
	}

	var rows []prodRow
	cleanQ := strings.TrimSpace(strings.ToLower(query))
	hasGeo := state.Lat != 0 || state.Lng != 0
	budget := floatArg(args, "budget", 0)

	sql := `
		SELECT p.id, p.name, COALESCE(p.name_bn, '') AS name_bn, p.price,
		       COALESCE(p.description, '') AS description,
		       m.id AS merchant_id, m.business_name AS merchant_name,
		       COALESCE(p.image_urls[1], '') AS image_url
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id
		WHERE p.is_available = true AND p.deleted_at IS NULL AND m.status = 'active'
	`
	sqlArgs := make([]any, 0, 8)
	if hasGeo {
		sql += ` AND m.location IS NOT NULL AND ST_DWithin(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, 15000)`
		sqlArgs = append(sqlArgs, state.Lng, state.Lat)
	}
	if budget > 0 {
		sql += ` AND p.price <= ?`
		sqlArgs = append(sqlArgs, int64(budget*100))
	}
	if cleanQ != "" && cleanQ != "all" && cleanQ != "food" && cleanQ != "suggest" && cleanQ != "মেনু" {
		like := "%" + cleanQ + "%"
		sql += ` AND (p.name ILIKE ? OR COALESCE(p.name_bn, '') ILIKE ? OR m.business_name ILIKE ?)`
		sqlArgs = append(sqlArgs, like, like, like)
	}
	sql += ` ORDER BY p.is_featured DESC, p.created_at DESC LIMIT ?`
	sqlArgs = append(sqlArgs, limit)

	if err := s.db.WithContext(ctx).Raw(sql, sqlArgs...).Scan(&rows).Error; err != nil || len(rows) == 0 {
		return aicore.ToolResult{Name: "search_products", Content: "[]"}, nil
	}

	items := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		name := r.Name
		if state.Lang == "bn" && r.NameBn != "" && !strings.Contains(r.NameBn, "???") {
			name = r.NameBn
		}
		items = append(items, map[string]any{
			"id":            r.ID.String(),
			"name":          name,
			"name_en":       r.Name,
			"name_bn":       r.NameBn,
			"price":         float64(r.Price) / 100.0,
			"description":   r.Description,
			"merchant_id":   r.MerchantID.String(),
			"merchant_name": r.MerchantName,
			"image_url":     r.ImageURL,
		})
	}

	b, _ := json.Marshal(items)
	return aicore.ToolResult{Name: "search_products", Content: string(b)},
		&ChatAction{Type: "show_products", Payload: map[string]any{"products": items}}
}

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
			AND (m.business_name ILIKE ? OR COALESCE(p.name, '') ILIKE ? OR COALESCE(p.name_bn, '') ILIKE ? OR COALESCE(m.business_type, '') ILIKE ?)
		ORDER BY distance_km ASC
		LIMIT ?
	`, lng, lng, lat, "%"+query+"%", "%"+query+"%", "%"+query+"%", "%"+query+"%", limit).Scan(&rows).Error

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
		qty := item.Quantity
		if qty <= 0 {
			qty = 1
		}
		if qty > 20 {
			qty = 20
		}
		if _, dup := qtyMap[pid]; !dup {
			productIDs = append(productIDs, pid)
		}
		qtyMap[pid] += qty
		if qtyMap[pid] > 20 {
			qtyMap[pid] = 20
		}
	}

	if len(productIDs) == 0 {
		return aicore.ToolResult{Name: "build_cart", Error: "no valid product ids"}, nil
	}

	scope, _ := args["scope"].(string)
	if scope != "family" {
		scope = "self"
	}
	conflicts, aerr := s.CheckAgentAllergens(ctx, state.UserID, scope, productIDs)
	if aerr != nil {
		return aicore.ToolResult{Name: "build_cart", Error: "allergen safety check failed, cannot build cart safely"}, nil
	}
	if len(conflicts) > 0 {
		state.PendingCart = nil
		state.AwaitingConfirm = false
		cb, _ := json.Marshal(conflicts)
		return aicore.ToolResult{
			Name:  "build_cart",
			Error: "ALLERGEN_CONFLICT: these items contain allergens of the people eating. Do not order them; suggest safe alternatives via find_food_for. " + string(cb),
		}, &ChatAction{Type: "allergen_conflict", Payload: map[string]any{"conflicts": conflicts}}
	}

	type productRow struct {
		ID         uuid.UUID `gorm:"column:id"`
		Name       string    `gorm:"column:name"`
		Price      int64     `gorm:"column:price"`
		MerchantID uuid.UUID `gorm:"column:merchant_id"`
	}
	var products []productRow
	if err := s.db.WithContext(ctx).Raw(
		"SELECT id, name, price, merchant_id FROM products WHERE id IN ? AND merchant_id = ? AND is_available = true AND deleted_at IS NULL",
		productIDs, merchantID,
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

	addr, addrLat, addrLng := s.defaultAddressGeo(ctx, state.UserID)
	if addrLat == 0 && addrLng == 0 && (state.Lat != 0 || state.Lng != 0) {
		addrLat, addrLng = state.Lat, state.Lng
	}

	// Prefer the platform's real pricing (delivery/service fee, tax, coupons, open hours, radius).
	if s.orderQuoter != nil && len(cartItems) > 0 && (addrLat != 0 || addrLng != 0) {
		qItems := make([]AgentOrderItem, 0, len(cartItems))
		for _, ci := range cartItems {
			pid, _ := uuid.Parse(ci.ProductID)
			qItems = append(qItems, AgentOrderItem{ProductID: pid, Name: ci.ProductName, Quantity: ci.Quantity})
		}
		q, qerr := s.orderQuoter(ctx, AgentOrderInput{UserID: state.UserID, MerchantID: merchantID, Items: qItems, Address: addr, Lat: addrLat, Lng: addrLng})
		if qerr != nil {
			return aicore.ToolResult{Name: "build_cart", Error: "cannot price this order: " + qerr.Error()}, nil
		}
		if !q.Deliverable {
			reason := q.Reason
			if reason == "" {
				reason = "merchant cannot deliver this order right now"
			}
			return aicore.ToolResult{Name: "build_cart", Error: reason}, nil
		}
		subtotalBDT, deliveryBDT, totalBDT = q.SubtotalBDT, q.DeliveryBDT, q.TotalBDT
	}

	if totalBDT > maxOrderAmountBDT {
		return aicore.ToolResult{
			Name:  "build_cart",
			Error: fmt.Sprintf("Order total %.0f exceeds the AI ordering limit of ৳%d. Please reduce items.", totalBDT, maxOrderAmountBDT),
		}, nil
	}

	cart := &aicore.CartPreview{
		MerchantID:   merchantIDStr,
		MerchantName: merchantName,
		Items:        cartItems,
		Subtotal:     subtotalBDT,
		DeliveryFee:  deliveryBDT,
		Total:        totalBDT,
		Address:      addr,
	}
	if len(cartItems) == 0 {
		return aicore.ToolResult{Name: "build_cart", Error: "none of the requested items are available at this merchant"}, nil
	}
	state.PendingCart = cart
	state.AllergenScope = scope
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
	if state.UserID == uuid.Nil {
		reply := "Please log in to your account first to place an order."
		if state.Lang == "en" {
			reply = "Please log in to your account first to place an order."
		}
		return &ChatResponse{
			ConversationID: state.ConversationID.String(),
			Reply:          reply,
			Intent:         "auth_required",
			Action:         &ChatAction{Type: "navigate", Payload: map[string]string{"route": "/login"}},
			Suggestions:    []string{"Log in", "Help"},
		}, nil
	}

	cart := state.PendingCart
	if cart == nil {
		return &ChatResponse{
			ConversationID: state.ConversationID.String(),
			Reply:          "No cart found. Please start again.",
			Intent:         "order_error",
		}, nil
	}

	if cart.Total > maxOrderAmountBDT {
		state.PendingCart = nil
		state.AwaitingConfirm = false
		reply := fmt.Sprintf("অর্ডারের Total %.0f সর্বোচ্চ সীমা ৳%d এর বেশি। please manually order please।", cart.Total, maxOrderAmountBDT)
		if state.Lang == "en" {
			reply = fmt.Sprintf("Order total %.0f exceeds the AI limit of ৳%d. Please order manually.", cart.Total, maxOrderAmountBDT)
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

	deliveryAddress, placeLat, placeLng := s.defaultAddressGeo(ctx, state.UserID)
	if deliveryAddress == "" {
		deliveryAddress = cart.Address
	}
	if deliveryAddress == "" {
		// Preserve PendingCart & AwaitingConfirm so as soon as user submits the inline address form,
		// their confirmation auto-completes the order without starting over.
		state.AwaitingConfirm = true
		reply := "অর্ডারটি সম্পন্ন করতে নিচের ফর্মে আপনার ডেলিভারি ঠিকানা দিন — সেভ করলেই অর্ডারটি অটোমেটিক কনফার্ম হয়ে যাবে।"
		if state.Lang == "en" {
			reply = "Please enter your delivery address below — once saved, your order will be completed automatically."
		}
		return &ChatResponse{
			ConversationID: state.ConversationID.String(),
			Reply:          reply,
			Intent:         "missing_address",
			Action:         &ChatAction{Type: "missing_address"},
		}, nil
	}

	if s.orderPlacer == nil {
		return nil, ErrOrderingUnavailable
	}

	// Last line of defence: re-check allergens right before money moves (fail closed).
	scope := state.AllergenScope
	if scope == "" {
		scope = "self"
	}
	if conflicts, aerr := s.CheckAgentAllergens(ctx, state.UserID, scope, cartProductIDs(cart)); aerr != nil || len(conflicts) > 0 {
		state.PendingCart = nil
		state.AwaitingConfirm = false
		reply := "The order was not placed for safety: an item in the cart contains an allergen or could not be verified. Please pick different dishes."
		if state.Lang == "en" {
			reply = "For safety the order was not placed: an item in the cart contains an allergen or could not be verified. Please pick different dishes."
		}
		return &ChatResponse{
			ConversationID: state.ConversationID.String(),
			Reply:          reply,
			Intent:         "allergen_blocked",
			Action:         &ChatAction{Type: "allergen_conflict", Payload: map[string]any{"conflicts": conflicts}},
		}, nil
	}

	items := make([]AgentOrderItem, 0, len(cart.Items))
	for _, it := range cart.Items {
		pid, perr := uuid.Parse(it.ProductID)
		if perr != nil {
			return nil, fmt.Errorf("invalid product id in cart: %w", perr)
		}
		items = append(items, AgentOrderItem{ProductID: pid, Name: it.ProductName, Quantity: it.Quantity})
	}

	// Same cart + same conversation => same key, so a double "yes" can never create two orders.
	idem := fmt.Sprintf("ai-%s-%s", state.ConversationID, cartFingerprint(cart))
	placed, err := s.orderPlacer(ctx, AgentOrderInput{
		UserID:         state.UserID,
		MerchantID:     merchantID,
		Items:          items,
		Address:        deliveryAddress,
		Lat:            placeLat,
		Lng:            placeLng,
		Note:           "Placed by KAZI AI agent",
		IdempotencyKey: idem,
	})
	if err != nil {
		reply := "Sorry, the order could not be placed: " + err.Error()
		if state.Lang == "en" {
			reply = "Sorry, the order could not be placed: " + err.Error()
		}
		return &ChatResponse{
			ConversationID: state.ConversationID.String(),
			Reply:          reply,
			Intent:         "order_error",
		}, nil
	}
	orderID := placed.OrderID
	orderNumber := placed.OrderNumber
	cart.Total = placed.TotalBDT

	s.recordOrderAudit(ctx, state, orderID, orderNumber, cart)

	state.PendingCart = nil
	state.AwaitingConfirm = false
	state.TotalSpent += cart.Total

	reply := fmt.Sprintf(
		"your order সফলভাবে দেওয়া হয়েছে!\n\norder নম্বর: **%s**\nTotal: **%.0f**\nপেমেন্ট: ক্যাশ অন Delivery\n\norder ট্র্যাক করতে পারবেন।",
		orderNumber, cart.Total,
	)
	if state.Lang == "en" {
		reply = fmt.Sprintf(
			"Your order has been placed successfully!\n\nOrder #: **%s**\nTotal: **%.0f**\nPayment: Cash on Delivery\n\nYou can track your order.",
			orderNumber, cart.Total,
		)
	}

	return &ChatResponse{
		ConversationID: state.ConversationID.String(),
		Reply:          reply,
		Intent:         "order_placed",
		Action: &ChatAction{Type: "order_confirmed", Payload: map[string]any{
			"order_id":     orderID.String(),
			"order_number": orderNumber,
			"total":        cart.Total,
			"track_url":    fmt.Sprintf("/orders/track/%s?new=1", orderID.String()),
		}},
		Suggestions: []string{"Track order", "Place another order"},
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

// isConfirmation is deliberately strict: a short, affirmative message with no negation.
// Substring matching ("ok" in "book", "হা" in any Bangla word) must never place an order.
func isConfirmation(msg string) bool {
	lower := strings.ToLower(strings.TrimSpace(msg))
	if lower == "" || len([]rune(lower)) > 60 {
		return false
	}
	norm := strings.Map(func(r rune) rune {
		if r == '.' || r == '!' || r == ',' || r == '?' || r == '।' {
			return ' '
		}
		return r
	}, lower)
	words := strings.Fields(norm)
	if len(words) == 0 || len(words) > 6 {
		return false
	}
	for _, w := range words {
		switch w {
		case "না", "no", "not", "dont", "don't", "cancel", "Cancelled", "নাহ", "stop":
			return false
		}
	}
	// Every word must come from the affirmative vocabulary; any other word means the user is saying
	// something else ("ok but remove the drink", "book a table") and the LLM must handle it instead.
	vocab := map[string]bool{
		"yes": true, "yeah": true, "yep": true, "y": true, "ok": true, "okay": true, "sure": true, "confirm": true,
		"confirmed": true, "order": true, "place": true, "it": true, "please": true, "go": true, "ahead": true,
		"do": true, "the": true, "my": true, "now": true,
		"হ্যাঁ": true, "হ্যা": true, "হা": true, "কনফার্ম": true, "অর্ডার": true, "দাও": true, "করো": true,
		"করে": true, "ঠিক": true, "আছে": true,
	}
	strong := map[string]bool{
		"yes": true, "yeah": true, "yep": true, "y": true, "ok": true, "okay": true, "sure": true, "confirm": true,
		"confirmed": true, "go": true, "do": true, "place": true,
		"হ্যাঁ": true, "হ্যা": true, "হা": true, "কনফার্ম": true, "ঠিক": true, "দাও": true, "করো": true, "করে": true,
	}
	hasStrong := false
	for _, w := range words {
		if !vocab[w] {
			return false
		}
		if strong[w] {
			hasStrong = true
		}
	}
	return hasStrong
}

// cartFingerprint is a stable short hash of merchant + items + quantities.
func cartFingerprint(c *aicore.CartPreview) string {
	parts := make([]string, 0, len(c.Items))
	for _, it := range c.Items {
		parts = append(parts, fmt.Sprintf("%s:%d", it.ProductID, it.Quantity))
	}
	sort.Strings(parts)
	sum := sha256.Sum256([]byte(c.MerchantID + "|" + strings.Join(parts, ",")))
	return hex.EncodeToString(sum[:8])
}

func isRejection(msg string) bool {
	lower := strings.ToLower(strings.TrimSpace(msg))
	norm := strings.Map(func(r rune) rune {
		if r == '.' || r == '!' || r == ',' || r == '?' || r == '।' {
			return ' '
		}
		return r
	}, lower)
	words := strings.Fields(norm)
	if len(words) == 0 || len(words) > 8 {
		return false
	}
	for _, w := range words {
		switch w {
		case "না", "no", "cancel", "Cancelled", "থাক", "নাহ", "nah", "nope", "don't", "dont", "stop", "বাতিল", "রদ", "বাদ":
			return true
		}
	}
	phrase := strings.Join(words, " ")
	return strings.Contains(phrase, "দরকার নাই") || strings.Contains(phrase, "চাই না") || strings.Contains(phrase, "বাদ দাও")
}

func extractToolCalls(text string) []aicore.ToolCall {
	var calls []aicore.ToolCall
	seen := make(map[string]bool)

	addCall := func(tc aicore.ToolCall) {
		if tc.Name == "" {
			return
		}
		key := tc.Name + fmt.Sprint(tc.Args)
		if !seen[key] {
			seen[key] = true
			calls = append(calls, tc)
		}
	}

	// 1. Check for markdown code blocks (```tool ... ```, ```json ... ```, ``` ... ```)
	codeBlockRe := regexp.MustCompile("(?s)`{3,}(?:tool|json)?\\s*\\n?([\\s\\S]*?)\\n?`{3,}")
	matches := codeBlockRe.FindAllStringSubmatch(text, maxAgentIterations)
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		raw := strings.TrimSpace(m[1])
		if raw == "" {
			continue
		}
		var tc aicore.ToolCall
		if err := json.Unmarshal([]byte(raw), &tc); err == nil && tc.Name != "" {
			addCall(tc)
			continue
		}
		var tcs []aicore.ToolCall
		if err := json.Unmarshal([]byte(raw), &tcs); err == nil {
			for _, item := range tcs {
				addCall(item)
			}
			continue
		}
	}

	// 2. Check for raw JSON objects with "name" in text
	if len(calls) == 0 {
		findToolRe := regexp.MustCompile("(?s)\\{\\s*\"name\"\\s*:\\s*\"[^\"]+\"[\\s\\S]*?\\}")
		rawMatches := findToolRe.FindAllString(text, maxAgentIterations)
		for _, m := range rawMatches {
			var tc aicore.ToolCall
			if err := json.Unmarshal([]byte(m), &tc); err == nil && tc.Name != "" {
				addCall(tc)
			}
		}
	}

	// 3. Fallback: whole trimmed text is a JSON object
	if len(calls) == 0 {
		trimmed := strings.TrimSpace(text)
		var tc aicore.ToolCall
		if strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}") {
			if err := json.Unmarshal([]byte(trimmed), &tc); err == nil && tc.Name != "" {
				addCall(tc)
			}
		}
	}

	return calls
}

func cleanAgentReply(text string) string {
	cleaned := regexp.MustCompile("(?s)`{2,}(?:tool|json)?[\\s\\S]*?`{2,}").ReplaceAllString(text, "")
	cleaned = regexp.MustCompile("(?s)`{2,}(?:tool|json)[\\s\\S]*$").ReplaceAllString(cleaned, "")
	cleaned = regexp.MustCompile("(?s)\\{\\s*\"name\"\\s*:\\s*\"[^\"]+\"[\\s\\S]*?\\}").ReplaceAllString(cleaned, "")
	cleaned = regexp.MustCompile("(?m)^\\s*`{1,}\\s*$").ReplaceAllString(cleaned, "")
	return strings.TrimSpace(cleaned)
}

func (s *AIService) buildFallbackResponse(state *AgentState, results []aicore.ToolResult, action *ChatAction) *ChatResponse {
	var sb strings.Builder
	for _, r := range results {
		if r.Error != "" {
			continue
		}
		if r.Name == "search_products" {
			if state.Lang == "en" {
				sb.WriteString("Here are top recommended dishes for you. Pick any to order:\n")
			} else {
				sb.WriteString("for you top খাবারগুলোর তালিকা নিচে দেওয়া হলো। যে pick হয় বেছে নিন:\n")
			}
		} else if r.Name == "search_restaurants" {
			if state.Lang == "en" {
				sb.WriteString("Here are the restaurants I found:\n")
			} else {
				sb.WriteString("এই রেস্টুরেন্টগুলো পেয়েছি:\n")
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
				sb.WriteString("cart প্রিভিউ:\n")
			}
			sb.WriteString(r.Content)
			sb.WriteString("\n")
		}
	}

	if sb.Len() == 0 {
		if state.Lang == "en" {
			sb.WriteString("I found some results. How would you like to proceed?")
		} else {
			sb.WriteString("something ফলাফল পেয়েছি। কীভাবে এগোতে চান?")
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
		UserID:   state.UserID,
		Feature:  "agent_tool_" + tc.Name,
		Prompt:   string(argsJSON),
		Response: TruncateRunes(result.Content, 300),
		Status:   status,
		Note:     fmt.Sprintf("tool=%s conv=%s", tc.Name, state.ConversationID),
	})
}

func (s *AIService) recordOrderAudit(ctx context.Context, state *AgentState, orderID uuid.UUID, orderNumber string, cart *aicore.CartPreview) {
	cartJSON, _ := json.Marshal(cart)
	_ = s.db.WithContext(ctx).Exec(`
		INSERT INTO ai_order_audit (
			id, user_id, order_id, conversation_id, action, tool_name,
			tool_input, tool_output, ai_confidence, spending_amount, user_confirmed, status, created_at
		) VALUES (
			gen_random_uuid(), ?, ?, ?, 'place_order', 'agent',
			?, ?, 1.0, ?, true, 'completed', now()
		)`,
		state.UserID, orderID, state.ConversationID,
		cartJSON,
		fmt.Sprintf(`{"order_id":"%s","order_number":"%s","total":%.0f}`, orderID, orderNumber, cart.Total),
		int64(cart.Total*100),
	).Error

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
