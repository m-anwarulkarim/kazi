package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/middleware"
)

// CopilotHistoryMessage is a prior chat turn sent by the frontend drawer.
type CopilotHistoryMessage struct {
	Role    string `json:"role"` // "user" | "assistant"
	Content string `json:"content"`
}

// CopilotChatRequest is the payload for POST /api/v1/ai/copilot/chat.
type CopilotChatRequest struct {
	Message        string                  `json:"message"`
	Portal         string                  `json:"portal"` // "customer" | "merchant" | "rider" | "admin"
	CurrentPath    string                  `json:"current_path,omitempty"`
	ConversationID string                  `json:"conversation_id,omitempty"`
	SessionKey     string                  `json:"session_key,omitempty"`
	History        []CopilotHistoryMessage `json:"history,omitempty"`
	ImageURL       string                  `json:"image_url,omitempty"`
}

// CopilotChatResponse is returned by POST /api/v1/ai/copilot/chat.
type CopilotChatResponse struct {
	Reply             string             `json:"reply"`
	ConversationID    string             `json:"conversation_id"`
	Portal            string             `json:"portal"`
	AIEnabled         bool               `json:"ai_enabled"`
	HandledBy         string             `json:"handled_by,omitempty"`
	AssignedAdminName string             `json:"assigned_admin_name,omitempty"`
	SkipAutoBubble    bool               `json:"skip_auto_bubble,omitempty"`
	NavChips          []NavChip          `json:"nav_chips,omitempty"`
	ConfirmationCards []ConfirmationCard `json:"confirmation_cards,omitempty"`
	ToolsUsed         []string           `json:"tools_used,omitempty"`
	Model             string             `json:"model,omitempty"`
}

// ResolveCopilotCaller validates portal access and enriches caller with GeoContext, MerchantID, DriverID, or AdminAccess.
func (s *AIService) ResolveCopilotCaller(ctx context.Context, userID uuid.UUID, userRole, portal, currentPath, imageURL string, gc *middleware.GeoContext, adminAccess *middleware.AdminAccess) (CopilotCallerContext, error) {
	p := strings.ToLower(strings.TrimSpace(portal))
	if p == "" {
		switch strings.ToLower(userRole) {
		case "admin", "super_admin":
			p = "admin"
		case "merchant":
			p = "merchant"
		case "driver", "rider":
			p = "rider"
		default:
			p = "customer"
		}
	}

	caller := CopilotCallerContext{
		UserID:         userID,
		Role:           strings.ToLower(strings.TrimSpace(userRole)),
		Portal:         p,
		CurrentPath:    currentPath,
		CountryCode:    "BD",
		CurrencyCode:   "BDT",
		CurrencySymbol: "৳",
		Timezone:       "UTC",
		AdminAccess:    adminAccess,
		ImageURL:       strings.TrimSpace(imageURL),
	}

	if gc != nil {
		if !gc.IsGlobal && gc.CountryID != uuid.Nil {
			cid := gc.CountryID
			caller.CountryID = &cid
		}
		if gc.CountryCode != "" {
			caller.CountryCode = gc.CountryCode
		}
		if gc.Country != nil {
			if c := strings.ToUpper(strings.TrimSpace(gc.Country.CurrencyCode)); c != "" {
				caller.CurrencyCode = c
			} else if c := strings.ToUpper(strings.TrimSpace(gc.Country.Currency)); c != "" {
				caller.CurrencyCode = c
			}
			if sym := strings.TrimSpace(gc.Country.CurrencySymbol); sym != "" {
				caller.CurrencySymbol = sym
			}
			if gc.Country.Timezone != nil && strings.TrimSpace(*gc.Country.Timezone) != "" {
				caller.Timezone = strings.TrimSpace(*gc.Country.Timezone)
			}
		}
	}

	// Enforce portal authorization
	switch p {
	case "admin":
		if userID == uuid.Nil || (caller.Role != "admin" && caller.Role != "super_admin") {
			return caller, &CopilotActionError{Status: 403, Message: "Admin authentication required for Admin Copilot"}
		}
	case "merchant":
		if userID == uuid.Nil || (caller.Role != "merchant" && caller.Role != "admin" && caller.Role != "super_admin") {
			return caller, &CopilotActionError{Status: 403, Message: "Merchant authentication required for Merchant Copilot"}
		}
		if s.db != nil {
			var m struct {
				ID           uuid.UUID `gorm:"column:id"`
				BusinessName string    `gorm:"column:business_name"`
			}
			_ = s.db.WithContext(ctx).Raw(`
				SELECT id, business_name FROM merchants
				WHERE user_id = ? AND deleted_at IS NULL
				ORDER BY created_at DESC LIMIT 1
			`, userID).Scan(&m).Error
			if m.ID == uuid.Nil {
				_ = s.db.WithContext(ctx).Raw(`
					SELECT m.id, m.business_name
					FROM merchant_staff ms
					JOIN merchants m ON m.id = ms.merchant_id
					WHERE ms.user_id = ? AND ms.is_active = true AND m.deleted_at IS NULL
					ORDER BY ms.created_at DESC LIMIT 1
				`, userID).Scan(&m).Error
			}
			caller.MerchantID = m.ID
			caller.MerchantName = m.BusinessName
		}
	case "rider":
		if userID == uuid.Nil || (caller.Role != "driver" && caller.Role != "rider" && caller.Role != "admin" && caller.Role != "super_admin") {
			return caller, &CopilotActionError{Status: 403, Message: "Rider authentication required for Rider Copilot"}
		}
		if s.db != nil {
			var d struct {
				ID uuid.UUID `gorm:"column:id"`
			}
			_ = s.db.WithContext(ctx).Raw(`
				SELECT id FROM drivers WHERE user_id = ? AND deleted_at IS NULL ORDER BY created_at DESC LIMIT 1
			`, userID).Scan(&d).Error
			caller.DriverID = d.ID
		}
	case "customer":
		// Guests allowed for read/discovery; confirm requires auth.
	default:
		return caller, &CopilotActionError{Status: 400, Message: "Invalid portal; must be customer, merchant, rider, or admin"}
	}

	return caller, nil
}

func buildCopilotSystemPrompt(caller CopilotCallerContext) string {
	var b strings.Builder
	fmt.Fprintf(&b, "You are Kazi AI — the official multi-vertical SuperApp assistant for the %s portal.\n", strings.ToUpper(caller.Portal))
	fmt.Fprintf(&b, "Active country: %s | Currency: %s (%s) | Timezone: %s\n", caller.CountryCode, caller.CurrencyCode, caller.CurrencySymbol, caller.Timezone)
	if caller.CurrentPath != "" {
		fmt.Fprintf(&b, "User's current page: %s\n", caller.CurrentPath)
	}
	if caller.MerchantName != "" {
		fmt.Fprintf(&b, "Merchant store: %s\n", caller.MerchantName)
	}
	b.WriteString("\nRules:\n")
	b.WriteString("1. Respond in the SAME language as the user (Bengali or English). Be concise, structured, and helpful.\n")
	b.WriteString("2. NEVER use Unicode emojis — use clean plain text or bullet points.\n")
	b.WriteString("3. Always format currency with the active country's currency symbol/code.\n")
	b.WriteString("4. Use read tools to fetch real live data instead of guessing.\n")
	b.WriteString("5. ANTI-HALLUCINATION RULE: NEVER invent, assume, or guarantee payout schedules, commission tiers, refund/cancellation eligibility, COD limits, penalty rules, surge multipliers, or delivery ETAs. If a policy or figure is not returned by a tool, clearly state that you do not have that detail and direct the user to their portal Support page.\n")
	b.WriteString("6. For ANY state-changing action (creating a product, pausing store, creating voucher, toggling rider status, changing order/store status, adding to cart), ALWAYS call the matching `prepare_*` tool so the user gets a Confirmation Card to review and explicitly Confirm. Never claim an action is already executed before the user clicks Confirm.\n")
	b.WriteString("7. Keep replies concise (2–4 short lines max). NEVER print raw URLs or backticked paths like `/admin/...` or `/merchant/...` in your reply text — clickable navigation chips are rendered automatically below your message.\n")
	switch caller.Portal {
	case "admin":
		b.WriteString("8. ADMIN ADD-PRODUCT RULE: Admins do NOT have to select a merchant store before creating a product. They can either (a) create a store-independent Master Product (assignable to any merchant later) using `prepare_admin_product_draft` WITHOUT `store_id_or_name` (or open Master Catalog), OR (b) add directly to a specific store using `prepare_admin_product_draft` WITH `store_id_or_name` (or open Add New Product). Only call `list_active_stores(intent: \"create_product\")` if the user explicitly asks to pick or see stores; if they simply say \"add a product\", briefly ask for the product name (and optional store/price) while letting them click Master Catalog or Add New Product right below. Never link `/admin/stores/<id>` for product creation.\n")
	case "merchant":
		b.WriteString("8. MERCHANT OPERATIONAL RULE: Merchants can either import pre-made vertical-matched items from Master Catalog OR create a new product with just a name (selling price is optional and defaults to 0). Never promise payout release times or commission overrides; direct payout, settlement, or policy disputes to Merchant Support.\n")
	case "rider":
		b.WriteString("8. RIDER OPERATIONAL RULE: Never guess payout arrival times, surge multipliers, or COD block thresholds beyond what `get_my_rider_summary` returns. For any safety emergency or accident, immediately direct the rider to Emergency SOS; for delivery disputes, missing payouts, or policy questions, direct them to Incidents & Support.\n")
	case "customer":
		b.WriteString("8. CUSTOMER OPERATIONAL RULE: Never promise refunds, order cancellations, promo eligibility, or exact delivery times unless returned by a tool. For complaints, missing/damaged items, or refund requests, direct the customer to Help & Support.\n")
	}
	b.WriteString("\n")
	b.WriteString(SystemRouteGuide(caller.Portal))
	return b.String()
}

// HandleCopilotChat runs a bounded native Gemini function-calling loop (max 4 rounds) for the caller's portal.
func (s *AIService) HandleCopilotChat(ctx context.Context, caller CopilotCallerContext, req CopilotChatRequest) (*CopilotChatResponse, error) {
	msg := strings.TrimSpace(req.Message)
	if msg == "" {
		return nil, errors.New("message is required")
	}
	convID := strings.TrimSpace(req.ConversationID)
	if convID == "" {
		convID = "cop_" + uuid.NewString()
	}

	started := time.Now()
	systemPrompt := buildCopilotSystemPrompt(caller)
	tools := append(copilotReadToolDeclarations(caller.Portal), copilotWriteToolDeclarations(caller.Portal)...)

	turns := make([]aicore.ToolTurn, 0, len(req.History)+2)
	startIdx := 0
	if len(req.History) > 8 {
		startIdx = len(req.History) - 8
	}
	for _, h := range req.History[startIdx:] {
		if strings.TrimSpace(h.Content) == "" {
			continue
		}
		r := "user"
		if h.Role == "assistant" || h.Role == "model" {
			r = "model"
		}
		turns = append(turns, aicore.ToolTurn{Role: r, Text: h.Content})
	}
	turns = append(turns, aicore.ToolTurn{Role: "user", Text: msg})

	navChips := MatchNavChipsForQuery(caller.Portal, msg)
	chipSeen := map[string]bool{}
	for _, c := range navChips {
		chipSeen[c.Href+"|"+c.Prompt] = true
	}
	addChips := func(incoming []NavChip) {
		for _, c := range incoming {
			key := c.Href + "|" + c.Prompt
			if !chipSeen[key] && len(navChips) < 6 {
				chipSeen[key] = true
				navChips = append(navChips, c)
			}
		}
	}

	var confirmCards []ConfirmationCard
	var toolsUsed []string
	var finalReply string
	var totalIn, totalOut int
	modelName := s.provider.ModelName()

	toolCaller, supportsTools := s.provider.(aicore.ToolCaller)
	if supportsTools {
		const maxRounds = 4
		for round := 0; round < maxRounds; round++ {
			resp, err := toolCaller.ChatWithTools(ctx, aicore.ToolChatRequest{
				SystemPrompt: systemPrompt,
				Turns:        turns,
				Tools:        tools,
				MaxTokens:    1024,
				Temperature:  0.3,
			})
			if err != nil {
				return nil, fmt.Errorf("copilot model error: %w", err)
			}
			totalIn += resp.TokensUsed.PromptTokens
			totalOut += resp.TokensUsed.CompletionTokens
			if resp.Model != "" {
				modelName = resp.Model
			}

			if len(resp.ToolCalls) == 0 {
				finalReply = strings.TrimSpace(resp.Content)
				break
			}

			turns = append(turns, aicore.ToolTurn{
				Role:       "model",
				Text:       resp.Content,
				ToolCalls:  resp.ToolCalls,
				RawContent: resp.RawContent,
			})

			for _, tc := range resp.ToolCalls {
				toolsUsed = append(toolsUsed, tc.Name)
				var toolRes map[string]any
				if isPrepareTool(tc.Name) {
					rMap, card, tErr := s.executeCopilotPrepareTool(ctx, caller, tc.Name, tc.Args)
					if tErr != nil {
						toolRes = map[string]any{"error": tErr.Error()}
					} else {
						toolRes = rMap
						if card != nil {
							confirmCards = append(confirmCards, *card)
						}
					}
				} else {
					rMap, chips, tErr := s.executeCopilotReadTool(ctx, caller, tc.Name, tc.Args)
					if tErr != nil {
						toolRes = map[string]any{"error": tErr.Error()}
					} else {
						toolRes = rMap
						addChips(chips)
					}
				}
				turns = append(turns, aicore.ToolTurn{
					Role:       "tool",
					ToolCallID: tc.ID,
					ToolName:   tc.Name,
					ToolResult: toolRes,
				})
			}
		}
	} else {
		// Graceful fallback for providers without ToolCaller
		resp, err := s.provider.Chat(ctx, aicore.ChatRequest{
			SystemPrompt: systemPrompt,
			Messages:     []aicore.Message{{Role: "user", Content: msg}},
			MaxTokens:    1024,
			Temperature:  0.3,
		})
		if err != nil {
			return nil, err
		}
		finalReply = strings.TrimSpace(resp.Content)
		totalIn = resp.TokensUsed.PromptTokens
		totalOut = resp.TokensUsed.CompletionTokens
	}

	if finalReply == "" {
		if len(confirmCards) > 0 {
			finalReply = "I have prepared the action preview below. Please review the details and click Confirm to proceed."
		} else {
			finalReply = "Here is what I found for you."
		}
	}

	s.RecordAuditLog(ctx, AIAuditEntry{
		UserID:    caller.UserID,
		UserRole:  caller.Role,
		Feature:   "copilot_" + caller.Portal,
		Provider:  "gemini",
		Model:     modelName,
		Prompt:    TruncateRunes(msg, 300),
		Response:  TruncateRunes(finalReply, 500),
		TokensIn:  totalIn,
		TokensOut: totalOut,
		LatencyMs: time.Since(started).Milliseconds(),
		Status:    "success",
	})

	return &CopilotChatResponse{
		Reply:             finalReply,
		ConversationID:    convID,
		Portal:            caller.Portal,
		NavChips:          navChips,
		ConfirmationCards: confirmCards,
		ToolsUsed:         toolsUsed,
		Model:             modelName,
	}, nil
}
