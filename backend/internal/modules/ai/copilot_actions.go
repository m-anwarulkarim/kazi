package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/models"
)

// CopilotField is one human-readable key/value row inside a ConfirmationCard.
type CopilotField struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// ConfirmationCard is returned by any prepare_* tool so the user can review and explicitly Confirm/Cancel.
type ConfirmationCard struct {
	ActionID    string         `json:"action_id"`
	ActionType  string         `json:"action_type"` // product_draft | pause_store | voucher_draft | rider_status | admin_order_status | admin_store_status | add_to_cart
	Title       string         `json:"title"`
	Summary     string         `json:"summary"`
	Fields      []CopilotField `json:"fields"`
	SideEffects []string       `json:"side_effects,omitempty"`
	EditHref    string         `json:"edit_href,omitempty"`
	DangerLevel string         `json:"danger_level"` // "low" | "medium" | "high"
	ClientData  map[string]any `json:"client_data,omitempty"`
	ExpiresAt   time.Time      `json:"expires_at"`
}

// PendingCopilotAction is stored server-side with a 10-min TTL and bound to the caller's UserID + Portal.
type PendingCopilotAction struct {
	ActionID   string
	ActionType string
	UserID     uuid.UUID
	Portal     string
	MerchantID uuid.UUID
	DriverID   uuid.UUID
	Payload    map[string]any
	Card       ConfirmationCard
	ExpiresAt  time.Time
}

// CopilotConfirmResult is returned after a user clicks Confirm on a pending action.
type CopilotConfirmResult struct {
	Success    bool           `json:"success"`
	ActionID   string         `json:"action_id"`
	ActionType string         `json:"action_type"`
	Message    string         `json:"message"`
	DeepLink   string         `json:"deep_link,omitempty"`
	Data       map[string]any `json:"data,omitempty"`
}

// CopilotActionError carries an explicit HTTP status code (e.g. 400, 403, 404, 410).
type CopilotActionError struct {
	Status  int
	Message string
}

func (e *CopilotActionError) Error() string { return e.Message }

const copilotPendingTTL = 10 * time.Minute

type copilotPendingStore struct {
	mu    sync.Mutex
	items map[string]*PendingCopilotAction
}

var globalCopilotPending = &copilotPendingStore{
	items: make(map[string]*PendingCopilotAction),
}

func (p *copilotPendingStore) put(act *PendingCopilotAction) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := time.Now().UTC()
	for k, v := range p.items {
		if now.After(v.ExpiresAt) {
			delete(p.items, k)
		}
	}
	p.items[act.ActionID] = act
}

// consume atomically validates ownership & expiration and removes the action so it is strictly single-use.
func (p *copilotPendingStore) consume(actionID string, userID uuid.UUID) (*PendingCopilotAction, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	act, ok := p.items[actionID]
	if !ok {
		return nil, &CopilotActionError{Status: http.StatusNotFound, Message: "Pending action not found or already used"}
	}
	if time.Now().UTC().After(act.ExpiresAt) {
		delete(p.items, actionID)
		return nil, &CopilotActionError{Status: http.StatusGone, Message: "This confirmation card has expired. Please ask Copilot again."}
	}
	if act.UserID != userID {
		return nil, &CopilotActionError{Status: http.StatusForbidden, Message: "You are not authorized to confirm another user's action"}
	}
	delete(p.items, actionID)
	return act, nil
}

func (p *copilotPendingStore) cancel(actionID string, userID uuid.UUID) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	act, ok := p.items[actionID]
	if !ok {
		return nil
	}
	if act.UserID != userID {
		return &CopilotActionError{Status: http.StatusForbidden, Message: "You are not authorized to cancel another user's action"}
	}
	delete(p.items, actionID)
	return nil
}

func copilotWriteToolDeclarations(portal string) []aicore.ToolDeclaration {
	switch portal {
	case "merchant":
		return []aicore.ToolDeclaration{
			{
				Name:        "prepare_product_draft",
				Description: "Prepare a new product draft preview card for merchant confirmation. Price is optional and defaults to 0. NEVER creates the product until confirmed.",
				Properties: map[string]aicore.ToolProperty{
					"name":         {Type: "string", Description: "Product name"},
					"description":  {Type: "string", Description: "Short appetizing or clear product description"},
					"price":        {Type: "number", Description: "Optional selling price in major currency units (e.g. 12.50 or 350; defaults to 0)"},
					"unit_code":    {Type: "string", Description: "Measurement unit code, default 'POR' for Portion"},
					"spice_level":  {Type: "string", Description: "Spice level for food items", Enum: []string{"none", "mild", "medium", "hot", "extra_hot"}},
					"allergens":    {Type: "array", ItemType: "string", Description: "Optional allergen warnings (e.g. dairy, nuts, gluten)"},
					"dietary_tags": {Type: "array", ItemType: "string", Description: "Optional dietary tags (e.g. halal, veg, vegan)"},
					"image_url":    {Type: "string", Description: "Optional product image URL"},
				},
				Required: []string{"name"},
			},
			{
				Name:        "prepare_pause_store",
				Description: "Prepare a confirmation card to pause incoming orders (15m, 30m, 60m, or rest of today) or resume normal pace.",
				Properties: map[string]aicore.ToolProperty{
					"mode": {Type: "string", Description: "Pause duration or resume", Enum: []string{"15m", "30m", "60m", "eod", "busy", "resume"}},
				},
				Required: []string{"mode"},
			},
			{
				Name:        "prepare_voucher_draft",
				Description: "Prepare a store discount voucher draft for merchant confirmation.",
				Properties: map[string]aicore.ToolProperty{
					"code":          {Type: "string", Description: "Uppercase promo code (e.g. SAVE20)"},
					"discount_type": {Type: "string", Description: "Discount type", Enum: []string{"percentage", "flat"}},
					"value":         {Type: "number", Description: "Percentage (1-90) or flat amount in major currency units"},
					"min_order":     {Type: "number", Description: "Optional minimum order amount in major currency units"},
				},
				Required: []string{"code", "discount_type", "value"},
			},
		}
	case "rider":
		return []aicore.ToolDeclaration{
			{
				Name:        "prepare_rider_status_toggle",
				Description: "Prepare a confirmation card to switch the rider's availability status online or offline.",
				Properties: map[string]aicore.ToolProperty{
					"status": {Type: "string", Description: "Target rider status", Enum: []string{"online", "offline"}},
				},
				Required: []string{"status"},
			},
		}
	case "admin":
		return []aicore.ToolDeclaration{
			{
				Name:        "prepare_admin_order_status",
				Description: "Prepare a confirmation card for an admin to change an order's status (requires orders.edit permission).",
				Properties: map[string]aicore.ToolProperty{
					"order_id_or_number": {Type: "string", Description: "Order UUID or order number (e.g. ORD-...)"},
					"new_status":         {Type: "string", Description: "Target order status", Enum: []string{"confirmed", "preparing", "ready", "picked_up", "delivered", "cancelled"}},
					"reason":             {Type: "string", Description: "Optional audit reason"},
				},
				Required: []string{"order_id_or_number", "new_status"},
			},
			{
				Name:        "prepare_admin_store_status",
				Description: "Prepare a confirmation card for an admin to activate or suspend a merchant store (requires merchants.edit permission).",
				Properties: map[string]aicore.ToolProperty{
					"store_id_or_name": {Type: "string", Description: "Store UUID or business name"},
					"new_status":       {Type: "string", Description: "Target store status", Enum: []string{"active", "suspended"}},
					"reason":           {Type: "string", Description: "Optional audit reason"},
				},
				Required: []string{"store_id_or_name", "new_status"},
			},
			{
				Name:        "prepare_admin_product_draft",
				Description: "Prepare a confirmation card for an admin to add a new product (requires catalog.create permission). If store_id_or_name is provided, drafts a store product; if omitted, drafts a store-independent Master Catalog product (assignable to merchants later). Price is optional and defaults to 0. NEVER creates the product until confirmed.",
				Properties: map[string]aicore.ToolProperty{
					"store_id_or_name": {Type: "string", Description: "Optional target store UUID or business name (e.g. 'Bento & Box'). Omit to create a store-independent Master Catalog product."},
					"name":             {Type: "string", Description: "Product name"},
					"price":            {Type: "number", Description: "Optional selling price in major currency units (e.g. 12.50 or 350; defaults to 0)"},
					"description":      {Type: "string", Description: "Short clear product description"},
					"unit_code":        {Type: "string", Description: "Measurement unit code, default 'POR' for Portion"},
					"spice_level":      {Type: "string", Description: "Spice level for food items", Enum: []string{"none", "mild", "medium", "hot", "extra_hot"}},
					"allergens":        {Type: "array", ItemType: "string", Description: "Optional allergen warnings"},
					"dietary_tags":     {Type: "array", ItemType: "string", Description: "Optional dietary tags"},
					"image_url":        {Type: "string", Description: "Optional product image URL"},
				},
				Required: []string{"name"},
			},
		}
	case "customer":
		return []aicore.ToolDeclaration{
			{
				Name:        "prepare_add_to_cart",
				Description: "Prepare a confirmation card to add a specific product to the customer's cart. Pass product_id (UUID from search_stores_and_items) or product_name (exact dish/product name).",
				Properties: map[string]aicore.ToolProperty{
					"product_id":   {Type: "string", Description: "Product UUID from search_stores_and_items (or product name fallback)"},
					"product_name": {Type: "string", Description: "Optional exact product or dish name if product_id UUID is not available"},
					"quantity":     {Type: "integer", Description: "Quantity to add (default 1)"},
					"modifiers":    {Type: "string", Description: "Optional comma-separated chosen option names for required modifiers (e.g. 'Large, Extra Spicy')"},
				},
			},
		}
	default:
		return nil
	}
}

func isPrepareTool(name string) bool {
	return strings.HasPrefix(name, "prepare_")
}

func argFloat(args map[string]any, key string) float64 {
	v, ok := args[key]
	if !ok || v == nil {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case json.Number:
		f, _ := n.Float64()
		return f
	default:
		var f float64
		_, _ = fmt.Sscanf(fmt.Sprint(v), "%f", &f)
		return f
	}
}

func argStringSlice(args map[string]any, key string) []string {
	v, ok := args[key]
	if !ok || v == nil {
		return nil
	}
	switch arr := v.(type) {
	case []string:
		return arr
	case []any:
		out := make([]string, 0, len(arr))
		for _, item := range arr {
			s := strings.TrimSpace(fmt.Sprint(item))
			if s != "" {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

func (s *AIService) executeCopilotPrepareTool(ctx context.Context, caller CopilotCallerContext, name string, args map[string]any) (map[string]any, *ConfirmationCard, error) {
	actionID := "act_" + uuid.NewString()
	expiresAt := time.Now().UTC().Add(copilotPendingTTL)

	switch name {
	case "prepare_product_draft":
		if caller.Portal != "merchant" || caller.MerchantID == uuid.Nil {
			return map[string]any{"error": "Merchant store context required to draft a product."}, nil, nil
		}
		pName := strings.TrimSpace(fmt.Sprint(args["name"]))
		if pName == "<nil>" {
			pName = ""
		}
		priceMajor := argFloat(args, "price")
		if pName == "" || priceMajor < 0 {
			return map[string]any{"error": "Product name is required (price must be >= 0)."}, nil, nil
		}
		desc := strings.TrimSpace(fmt.Sprint(args["description"]))
		if desc == "<nil>" {
			desc = ""
		}
		unitCode := strings.ToUpper(strings.TrimSpace(fmt.Sprint(args["unit_code"])))
		if unitCode == "" || unitCode == "<NIL>" {
			unitCode = "POR"
		}
		spice := strings.ToLower(strings.TrimSpace(fmt.Sprint(args["spice_level"])))
		if spice == "" || spice == "<nil>" {
			spice = "none"
		}
		allergens := argStringSlice(args, "allergens")
		dietary := argStringSlice(args, "dietary_tags")
		imgURL := strings.TrimSpace(fmt.Sprint(args["image_url"]))
		if imgURL == "" || imgURL == "<nil>" {
			imgURL = caller.ImageURL
		}

		// Resolve valid category_id & unit_id if DB available
		var categoryID, unitID uuid.UUID
		var categoryName, unitLabel string
		unitLabel = "Portion (POR)"
		if s.db != nil {
			var cat struct {
				ID   uuid.UUID `gorm:"column:id"`
				Name string    `gorm:"column:name"`
			}
			_ = s.db.WithContext(ctx).Raw(`
				SELECT id, name FROM product_categories
				WHERE merchant_id = ? AND COALESCE(is_active, true) = true
				ORDER BY sort_order ASC, created_at ASC LIMIT 1
			`, caller.MerchantID).Scan(&cat).Error
			categoryID = cat.ID
			categoryName = cat.Name

			var u struct {
				ID    uuid.UUID `gorm:"column:id"`
				Code  string    `gorm:"column:code"`
				Label string    `gorm:"column:label"`
			}
			_ = s.db.WithContext(ctx).Raw(`
				SELECT id, code, label FROM product_units
				WHERE UPPER(code) = ? AND COALESCE(is_active, true) = true LIMIT 1
			`, unitCode).Scan(&u).Error
			if u.ID != uuid.Nil {
				unitID = u.ID
				unitLabel = fmt.Sprintf("%s (%s)", u.Label, u.Code)
			}
		}

		priceMinor := int64(math.Round(priceMajor * 100))
		fields := []CopilotField{
			{Label: "Product Name", Value: pName},
			{Label: "Selling Price", Value: formatMinorCurrency(priceMinor, caller.CurrencySymbol, caller.CurrencyCode)},
			{Label: "Unit", Value: unitLabel},
		}
		if categoryName != "" {
			fields = append(fields, CopilotField{Label: "Category", Value: categoryName})
		}
		if spice != "none" {
			fields = append(fields, CopilotField{Label: "Spice Level", Value: strings.ReplaceAll(spice, "_", " ")})
		}
		if len(dietary) > 0 {
			fields = append(fields, CopilotField{Label: "Dietary Tags", Value: strings.Join(dietary, ", ")})
		}
		if len(allergens) > 0 {
			fields = append(fields, CopilotField{Label: "Allergens", Value: strings.Join(allergens, ", ")})
		}
		if desc != "" {
			fields = append(fields, CopilotField{Label: "Description", Value: TruncateRunes(desc, 140)})
		}

		card := ConfirmationCard{
			ActionID:    actionID,
			ActionType:  "product_draft",
			Title:       "Create New Product",
			Summary:     fmt.Sprintf("Add \"%s\" to %s catalog for %s", pName, caller.MerchantName, formatMinorCurrency(priceMinor, caller.CurrencySymbol, caller.CurrencyCode)),
			Fields:      fields,
			SideEffects: []string{"Publishes this item as available on your storefront immediately after confirmation."},
			EditHref:    "/merchant/menu/new",
			DangerLevel: "low",
			ExpiresAt:   expiresAt,
		}
		globalCopilotPending.put(&PendingCopilotAction{
			ActionID:   actionID,
			ActionType: "product_draft",
			UserID:     caller.UserID,
			Portal:     caller.Portal,
			MerchantID: caller.MerchantID,
			Payload: map[string]any{
				"name":         pName,
				"description":  desc,
				"price_minor":  priceMinor,
				"category_id":  categoryID.String(),
				"unit_id":      unitID.String(),
				"unit_code":    unitCode,
				"spice_level":  spice,
				"allergens":    allergens,
				"dietary_tags": dietary,
				"image_url":    imgURL,
			},
			Card:      card,
			ExpiresAt: expiresAt,
		})
		return map[string]any{"prepared": true, "action_id": actionID, "requires_confirmation": true}, &card, nil

	case "prepare_pause_store":
		if caller.Portal != "merchant" || caller.MerchantID == uuid.Nil {
			return map[string]any{"error": "Merchant store context required."}, nil, nil
		}
		mode := strings.ToLower(strings.TrimSpace(fmt.Sprint(args["mode"])))
		modeLabels := map[string]string{
			"15m":    "Pause Orders for 15 Minutes",
			"30m":    "Pause Orders for 30 Minutes",
			"60m":    "Pause Orders for 1 Hour",
			"eod":    "Pause Orders for Rest of Today",
			"busy":   "Enable Busy Mode (+15m ETA)",
			"resume": "Resume Normal Order Acceptance",
		}
		label, ok := modeLabels[mode]
		if !ok {
			return map[string]any{"error": "Invalid pause mode. Choose 15m, 30m, 60m, eod, busy, or resume."}, nil, nil
		}
		sideEffect := "Customers will temporarily be blocked from placing new immediate orders until the timer ends."
		danger := "medium"
		if mode == "resume" {
			sideEffect = "Your store will immediately resume accepting new orders at normal pace."
			danger = "low"
		} else if mode == "busy" {
			sideEffect = "Customers can still order, with a +15 minute Busy Mode ETA buffer."
			danger = "low"
		}
		card := ConfirmationCard{
			ActionID:   actionID,
			ActionType: "pause_store",
			Title:      label,
			Summary:    fmt.Sprintf("Update live availability for %s", caller.MerchantName),
			Fields: []CopilotField{
				{Label: "Store", Value: caller.MerchantName},
				{Label: "New Mode", Value: label},
			},
			SideEffects: []string{sideEffect},
			EditHref:    "/merchant/settings",
			DangerLevel: danger,
			ExpiresAt:   expiresAt,
		}
		globalCopilotPending.put(&PendingCopilotAction{
			ActionID:   actionID,
			ActionType: "pause_store",
			UserID:     caller.UserID,
			Portal:     caller.Portal,
			MerchantID: caller.MerchantID,
			Payload:    map[string]any{"mode": mode, "timezone": caller.Timezone},
			Card:       card,
			ExpiresAt:  expiresAt,
		})
		return map[string]any{"prepared": true, "action_id": actionID, "requires_confirmation": true}, &card, nil

	case "prepare_voucher_draft":
		if caller.Portal != "merchant" || caller.MerchantID == uuid.Nil {
			return map[string]any{"error": "Merchant store context required."}, nil, nil
		}
		code := strings.ToUpper(strings.TrimSpace(fmt.Sprint(args["code"])))
		dtype := strings.ToLower(strings.TrimSpace(fmt.Sprint(args["discount_type"])))
		val := argFloat(args, "value")
		minOrder := argFloat(args, "min_order")
		if code == "" || val <= 0 || (dtype != "percentage" && dtype != "flat") {
			return map[string]any{"error": "Valid code, discount_type (percentage|flat), and positive value are required."}, nil, nil
		}
		valDisplay := fmt.Sprintf("%.0f%% OFF", val)
		valStored := int64(math.Round(val))
		if dtype == "flat" {
			valStored = int64(math.Round(val * 100))
			valDisplay = formatMinorCurrency(valStored, caller.CurrencySymbol, caller.CurrencyCode) + " OFF"
		}
		minMinor := int64(math.Round(minOrder * 100))
		card := ConfirmationCard{
			ActionID:   actionID,
			ActionType: "voucher_draft",
			Title:      "Create Store Voucher",
			Summary:    fmt.Sprintf("Create promo code %s (%s) for %s", code, valDisplay, caller.MerchantName),
			Fields: []CopilotField{
				{Label: "Promo Code", Value: code},
				{Label: "Discount", Value: valDisplay},
				{Label: "Minimum Order", Value: formatMinorCurrency(minMinor, caller.CurrencySymbol, caller.CurrencyCode)},
			},
			SideEffects: []string{"Customers will be able to apply this voucher at checkout for your store."},
			EditHref:    "/merchant/promotions/new",
			DangerLevel: "medium",
			ExpiresAt:   expiresAt,
		}
		globalCopilotPending.put(&PendingCopilotAction{
			ActionID:   actionID,
			ActionType: "voucher_draft",
			UserID:     caller.UserID,
			Portal:     caller.Portal,
			MerchantID: caller.MerchantID,
			Payload: map[string]any{
				"code":          code,
				"discount_type": dtype,
				"value":         valStored,
				"min_order":     minMinor,
			},
			Card:      card,
			ExpiresAt: expiresAt,
		})
		return map[string]any{"prepared": true, "action_id": actionID, "requires_confirmation": true}, &card, nil

	case "prepare_rider_status_toggle":
		if caller.Portal != "rider" || caller.DriverID == uuid.Nil {
			return map[string]any{"error": "Rider profile required."}, nil, nil
		}
		st := strings.ToLower(strings.TrimSpace(fmt.Sprint(args["status"])))
		if st != "online" && st != "offline" {
			return map[string]any{"error": "status must be online or offline"}, nil, nil
		}
		card := ConfirmationCard{
			ActionID:   actionID,
			ActionType: "rider_status",
			Title:      fmt.Sprintf("Switch Rider Status to %s", strings.ToUpper(st)),
			Summary:    fmt.Sprintf("Change your live dispatch availability to %s", st),
			Fields:     []CopilotField{{Label: "Target Status", Value: strings.ToUpper(st)}},
			SideEffects: []string{
				"Going online starts receiving nearby delivery offers; going offline pauses new offers.",
			},
			EditHref:    "/rider",
			DangerLevel: "low",
			ExpiresAt:   expiresAt,
		}
		globalCopilotPending.put(&PendingCopilotAction{
			ActionID:   actionID,
			ActionType: "rider_status",
			UserID:     caller.UserID,
			Portal:     caller.Portal,
			DriverID:   caller.DriverID,
			Payload:    map[string]any{"status": st},
			Card:       card,
			ExpiresAt:  expiresAt,
		})
		return map[string]any{"prepared": true, "action_id": actionID, "requires_confirmation": true}, &card, nil

	case "prepare_admin_order_status":
		if caller.Portal != "admin" {
			return map[string]any{"error": "Admin access required."}, nil, nil
		}
		if !callerHasAdminPerm(caller, "orders.edit") {
			return map[string]any{"error": "Missing orders.edit permission."}, nil, nil
		}
		ref := strings.TrimSpace(fmt.Sprint(args["order_id_or_number"]))
		newStatus := strings.ToLower(strings.TrimSpace(fmt.Sprint(args["new_status"])))
		reason := strings.TrimSpace(fmt.Sprint(args["reason"]))
		if reason == "<nil>" {
			reason = ""
		}
		var ord struct {
			ID          uuid.UUID `gorm:"column:id"`
			OrderNumber string    `gorm:"column:order_number"`
			Status      string    `gorm:"column:status"`
		}
		if s.db != nil {
			_ = s.db.WithContext(ctx).Raw(`
				SELECT id, order_number, status FROM orders
				WHERE LOWER(order_number) = LOWER(?) OR id::text = ?
				LIMIT 1
			`, ref, ref).Scan(&ord).Error
		}
		if ord.ID == uuid.Nil {
			return map[string]any{"error": "Order not found: " + ref}, nil, nil
		}
		danger := "medium"
		if newStatus == "cancelled" {
			danger = "high"
		}
		card := ConfirmationCard{
			ActionID:   actionID,
			ActionType: "admin_order_status",
			Title:      fmt.Sprintf("Update Order #%s Status", ord.OrderNumber),
			Summary:    fmt.Sprintf("Change status from %s → %s", ord.Status, newStatus),
			Fields: []CopilotField{
				{Label: "Order", Value: "#" + ord.OrderNumber},
				{Label: "Current Status", Value: ord.Status},
				{Label: "New Status", Value: newStatus},
			},
			SideEffects: []string{"Updates live order state and logs an admin audit entry."},
			EditHref:    "/admin/orders/" + ord.ID.String(),
			DangerLevel: danger,
			ExpiresAt:   expiresAt,
		}
		globalCopilotPending.put(&PendingCopilotAction{
			ActionID:   actionID,
			ActionType: "admin_order_status",
			UserID:     caller.UserID,
			Portal:     caller.Portal,
			Payload: map[string]any{
				"order_id":     ord.ID.String(),
				"order_number": ord.OrderNumber,
				"new_status":   newStatus,
				"reason":       reason,
			},
			Card:      card,
			ExpiresAt: expiresAt,
		})
		return map[string]any{"prepared": true, "action_id": actionID, "requires_confirmation": true}, &card, nil

	case "prepare_admin_store_status":
		if caller.Portal != "admin" {
			return map[string]any{"error": "Admin access required."}, nil, nil
		}
		if !callerHasAdminPerm(caller, "merchants.edit") {
			return map[string]any{"error": "Missing merchants.edit permission."}, nil, nil
		}
		ref := strings.TrimSpace(fmt.Sprint(args["store_id_or_name"]))
		newStatus := strings.ToLower(strings.TrimSpace(fmt.Sprint(args["new_status"])))
		reason := strings.TrimSpace(fmt.Sprint(args["reason"]))
		if reason == "<nil>" {
			reason = ""
		}
		var st struct {
			ID           uuid.UUID `gorm:"column:id"`
			BusinessName string    `gorm:"column:business_name"`
			Status       string    `gorm:"column:status"`
		}
		if s.db != nil {
			_ = s.db.WithContext(ctx).Raw(`
				SELECT id, business_name, status FROM merchants
				WHERE deleted_at IS NULL AND (id::text = ? OR LOWER(business_name) LIKE ?)
				ORDER BY created_at DESC LIMIT 1
			`, ref, "%"+strings.ToLower(ref)+"%").Scan(&st).Error
		}
		if st.ID == uuid.Nil {
			return map[string]any{"error": "Store not found: " + ref}, nil, nil
		}
		danger := "medium"
		if newStatus == "suspended" {
			danger = "high"
		}
		card := ConfirmationCard{
			ActionID:   actionID,
			ActionType: "admin_store_status",
			Title:      fmt.Sprintf("%s Store: %s", strings.Title(newStatus), st.BusinessName),
			Summary:    fmt.Sprintf("Change store status from %s → %s", st.Status, newStatus),
			Fields: []CopilotField{
				{Label: "Store", Value: st.BusinessName},
				{Label: "Current Status", Value: st.Status},
				{Label: "New Status", Value: newStatus},
			},
			SideEffects: []string{"Immediately changes store visibility and order acceptance on the marketplace."},
			EditHref:    "/admin/stores/" + st.ID.String(),
			DangerLevel: danger,
			ExpiresAt:   expiresAt,
		}
		globalCopilotPending.put(&PendingCopilotAction{
			ActionID:   actionID,
			ActionType: "admin_store_status",
			UserID:     caller.UserID,
			Portal:     caller.Portal,
			Payload: map[string]any{
				"store_id":   st.ID.String(),
				"store_name": st.BusinessName,
				"new_status": newStatus,
				"reason":     reason,
			},
			Card:      card,
			ExpiresAt: expiresAt,
		})
		return map[string]any{"prepared": true, "action_id": actionID, "requires_confirmation": true}, &card, nil

	case "prepare_admin_product_draft":
		if caller.Portal != "admin" || !callerHasAdminPerm(caller, "catalog.create") {
			return map[string]any{"error": "Missing catalog.create permission to add products."}, nil, nil
		}
		storeRef := strings.TrimSpace(fmt.Sprint(args["store_id_or_name"]))
		if storeRef == "<nil>" {
			storeRef = ""
		}
		pName := strings.TrimSpace(fmt.Sprint(args["name"]))
		if pName == "<nil>" {
			pName = ""
		}
		priceMajor := argFloat(args, "price")
		if pName == "" || priceMajor < 0 {
			return map[string]any{"error": "Product name is required (price must be >= 0)."}, nil, nil
		}

		// Store-independent Master Catalog Product when no merchant store is specified
		if storeRef == "" {
			desc := strings.TrimSpace(fmt.Sprint(args["description"]))
			if desc == "<nil>" {
				desc = ""
			}
			unitCode := strings.ToUpper(strings.TrimSpace(fmt.Sprint(args["unit_code"])))
			if unitCode == "" || unitCode == "<NIL>" {
				unitCode = "POR"
			}
			allergens := argStringSlice(args, "allergens")
			dietary := argStringSlice(args, "dietary_tags")
			imgURL := strings.TrimSpace(fmt.Sprint(args["image_url"]))
			if imgURL == "" || imgURL == "<nil>" {
				imgURL = caller.ImageURL
			}
			priceMinor := int64(math.Round(priceMajor * 100))
			fields := []CopilotField{
				{Label: "Catalog", Value: "Master Catalog (Store-Independent)"},
				{Label: "Product Name", Value: pName},
				{Label: "Default Price", Value: formatMinorCurrency(priceMinor, caller.CurrencySymbol, caller.CurrencyCode)},
				{Label: "Unit", Value: unitCode},
			}
			if len(dietary) > 0 {
				fields = append(fields, CopilotField{Label: "Dietary Tags", Value: strings.Join(dietary, ", ")})
			}
			if len(allergens) > 0 {
				fields = append(fields, CopilotField{Label: "Allergens", Value: strings.Join(allergens, ", ")})
			}
			if desc != "" {
				fields = append(fields, CopilotField{Label: "Description", Value: desc})
			}
			card := ConfirmationCard{
				ActionID:    actionID,
				ActionType:  "admin_master_product_draft",
				Title:       "Add Master Product: " + pName,
				Summary:     "Store-independent Master Product — assign to merchants anytime",
				Fields:      fields,
				SideEffects: []string{"Creates a global Master Catalog product that can be assigned to any merchant store later."},
				EditHref:    "/admin/catalog/master-products/create",
				DangerLevel: "low",
				ClientData:  map[string]any{"image_url": imgURL},
				ExpiresAt:   expiresAt,
			}
			globalCopilotPending.put(&PendingCopilotAction{
				ActionID:   actionID,
				ActionType: "admin_master_product_draft",
				UserID:     caller.UserID,
				Portal:     caller.Portal,
				Payload: map[string]any{
					"name":         pName,
					"description":  desc,
					"price_minor":  priceMinor,
					"currency":     caller.CurrencyCode,
					"unit_code":    unitCode,
					"allergens":    allergens,
					"dietary_tags": dietary,
					"image_url":    imgURL,
				},
				Card:      card,
				ExpiresAt: expiresAt,
			})
			return map[string]any{"prepared": true, "action_id": actionID, "catalog": "master_products", "requires_confirmation": true}, &card, nil
		}

		var st struct {
			ID           uuid.UUID `gorm:"column:id"`
			BusinessName string    `gorm:"column:business_name"`
		}
		if s.db != nil {
			pat := "%" + strings.ToLower(storeRef) + "%"
			_ = s.db.WithContext(ctx).Raw(`
				SELECT id, business_name FROM merchants
				WHERE deleted_at IS NULL AND (id::text = ? OR LOWER(business_name) LIKE ?)
				ORDER BY created_at DESC LIMIT 1
			`, storeRef, pat).Scan(&st).Error
		}
		if st.ID == uuid.Nil {
			return map[string]any{"error": "Merchant store not found: " + storeRef}, nil, nil
		}
		desc := strings.TrimSpace(fmt.Sprint(args["description"]))
		if desc == "<nil>" {
			desc = ""
		}
		unitCode := strings.ToUpper(strings.TrimSpace(fmt.Sprint(args["unit_code"])))
		if unitCode == "" || unitCode == "<NIL>" {
			unitCode = "POR"
		}
		spice := strings.ToLower(strings.TrimSpace(fmt.Sprint(args["spice_level"])))
		if spice == "" || spice == "<nil>" {
			spice = "none"
		}
		allergens := argStringSlice(args, "allergens")
		dietary := argStringSlice(args, "dietary_tags")
		imgURL := strings.TrimSpace(fmt.Sprint(args["image_url"]))
		if imgURL == "" || imgURL == "<nil>" {
			imgURL = caller.ImageURL
		}

		var categoryID, unitID uuid.UUID
		var categoryName string
		unitLabel := "Portion (POR)"
		if s.db != nil {
			var cat struct {
				ID   uuid.UUID `gorm:"column:id"`
				Name string    `gorm:"column:name"`
			}
			_ = s.db.WithContext(ctx).Raw(`
				SELECT id, name FROM product_categories
				WHERE merchant_id = ? AND COALESCE(is_active, true) = true
				ORDER BY sort_order ASC, created_at ASC LIMIT 1
			`, st.ID).Scan(&cat).Error
			categoryID = cat.ID
			categoryName = cat.Name

			var u struct {
				ID    uuid.UUID `gorm:"column:id"`
				Code  string    `gorm:"column:code"`
				Label string    `gorm:"column:label"`
			}
			_ = s.db.WithContext(ctx).Raw(`
				SELECT id, code, label FROM product_units
				WHERE UPPER(code) = ? AND COALESCE(is_active, true) = true LIMIT 1
			`, unitCode).Scan(&u).Error
			if u.ID != uuid.Nil {
				unitID = u.ID
				unitLabel = fmt.Sprintf("%s (%s)", u.Label, u.Code)
			}
		}

		priceMinor := int64(math.Round(priceMajor * 100))
		fields := []CopilotField{
			{Label: "Merchant Store", Value: st.BusinessName},
			{Label: "Product Name", Value: pName},
			{Label: "Selling Price", Value: formatMinorCurrency(priceMinor, caller.CurrencySymbol, caller.CurrencyCode)},
			{Label: "Unit", Value: unitLabel},
		}
		if categoryName != "" {
			fields = append(fields, CopilotField{Label: "Category", Value: categoryName})
		}
		if spice != "none" {
			fields = append(fields, CopilotField{Label: "Spice Level", Value: spice})
		}
		if len(dietary) > 0 {
			fields = append(fields, CopilotField{Label: "Dietary Tags", Value: strings.Join(dietary, ", ")})
		}
		if len(allergens) > 0 {
			fields = append(fields, CopilotField{Label: "Allergens", Value: strings.Join(allergens, ", ")})
		}
		if desc != "" {
			fields = append(fields, CopilotField{Label: "Description", Value: desc})
		}

		card := ConfirmationCard{
			ActionID:   actionID,
			ActionType: "admin_product_draft",
			Title:      "Add Product to " + st.BusinessName,
			Summary:    fmt.Sprintf("Create \"%s\" at %s in %s", pName, formatMinorCurrency(priceMinor, caller.CurrencySymbol, caller.CurrencyCode), st.BusinessName),
			Fields:     fields,
			SideEffects: []string{
				"Publishes this product immediately to " + st.BusinessName,
			},
			EditHref:    "/admin/catalog/products/create?merchant_id=" + st.ID.String(),
			DangerLevel: "medium",
			ExpiresAt:   expiresAt,
		}
		globalCopilotPending.put(&PendingCopilotAction{
			ActionID:   actionID,
			ActionType: "admin_product_draft",
			UserID:     caller.UserID,
			Portal:     caller.Portal,
			MerchantID: st.ID,
			Payload: map[string]any{
				"merchant_id":  st.ID.String(),
				"store_name":   st.BusinessName,
				"name":         pName,
				"description":  desc,
				"price_minor":  priceMinor,
				"currency":     caller.CurrencyCode,
				"category_id":  categoryID.String(),
				"unit_id":      unitID.String(),
				"unit_code":    unitCode,
				"spice_level":  spice,
				"allergens":    allergens,
				"dietary_tags": dietary,
				"image_url":    imgURL,
			},
			Card:      card,
			ExpiresAt: expiresAt,
		})
		return map[string]any{
			"prepared":              true,
			"action_id":             actionID,
			"store_name":            st.BusinessName,
			"requires_confirmation": true,
		}, &card, nil

	case "prepare_add_to_cart":
		pidStr := strings.TrimSpace(fmt.Sprint(args["product_id"]))
		if pidStr == "<nil>" {
			pidStr = ""
		}
		pNameRef := strings.TrimSpace(fmt.Sprint(args["product_name"]))
		if pNameRef == "<nil>" {
			pNameRef = ""
		}
		qty := int(argFloat(args, "quantity"))
		if qty <= 0 {
			qty = 1
		}
		var item struct {
			ID           uuid.UUID `gorm:"column:id"`
			Name         string    `gorm:"column:name"`
			Price        int64     `gorm:"column:price"`
			ImageURL     *string   `gorm:"column:image_url"`
			MerchantID   uuid.UUID `gorm:"column:merchant_id"`
			MerchantName string    `gorm:"column:merchant_name"`
		}
		if s.db != nil {
			baseSelect := `
				SELECT p.id, p.name, COALESCE(p.price, 0) AS price,
				       COALESCE(p.image_urls[1], '') AS image_url,
				       m.id AS merchant_id, m.business_name AS merchant_name
				FROM products p JOIN merchants m ON m.id = p.merchant_id
				WHERE p.deleted_at IS NULL AND p.archived_at IS NULL AND p.is_available = true
				  AND m.deleted_at IS NULL AND m.status = 'active'
			`
			countryClause := ""
			var countryArg []any
			if caller.CountryID != nil && *caller.CountryID != uuid.Nil {
				countryClause = " AND m.country_id = ?"
				countryArg = append(countryArg, *caller.CountryID)
			}

			// 1. Try exact UUID lookup if product_id is a valid UUID
			if _, parseErr := uuid.Parse(pidStr); parseErr == nil {
				qParams := append([]any{pidStr}, countryArg...)
				_ = s.db.WithContext(ctx).Raw(baseSelect+" AND p.id::text = ?"+countryClause+" LIMIT 1", qParams...).Scan(&item).Error
			}

			// 2. Fallback: match by product_name or non-UUID product_id (exact match first, then substring)
			if item.ID == uuid.Nil {
				lookupName := pNameRef
				if lookupName == "" {
					lookupName = pidStr
				}
				if lookupName != "" {
					likePat := "%" + strings.ToLower(lookupName) + "%"
					qParams := []any{lookupName, likePat}
					qParams = append(qParams, countryArg...)
					qParams = append(qParams, lookupName)
					_ = s.db.WithContext(ctx).Raw(
						baseSelect+" AND (LOWER(p.name) = LOWER(?) OR LOWER(p.name) LIKE ?)"+countryClause+" ORDER BY (LOWER(p.name) = LOWER(?)) DESC, m.rating_avg DESC LIMIT 1",
						qParams...,
					).Scan(&item).Error
				}
			}
		}
		if item.ID == uuid.Nil {
			return map[string]any{"error": "Product not found or currently unavailable."}, nil, nil
		}

		// Inspect mandatory modifier groups (e.g. Portion Size) so required choices are never silently dropped
		type modGroupRow struct {
			ID          uuid.UUID `gorm:"column:id"`
			Name        string    `gorm:"column:name"`
			IsMandatory bool      `gorm:"column:is_mandatory"`
			MinSelect   int       `gorm:"column:min_select"`
		}
		type modOptRow struct {
			ID         uuid.UUID `gorm:"column:id"`
			GroupID    uuid.UUID `gorm:"column:group_id"`
			Name       string    `gorm:"column:name"`
			PriceDelta int64     `gorm:"column:price_delta"`
			IsDefault  bool      `gorm:"column:is_default"`
		}
		var reqGroups []modGroupRow
		if s.db != nil {
			_ = s.db.WithContext(ctx).Raw(`
				SELECT id, name, is_mandatory, min_select
				FROM product_modifier_groups
				WHERE product_id = ? AND is_active = true AND (is_mandatory = true OR min_select > 0)
				ORDER BY sort_order ASC
			`, item.ID).Scan(&reqGroups).Error
		}

		chosenHints := strings.ToLower(strings.TrimSpace(fmt.Sprint(args["modifiers"])))
		if chosenHints == "<nil>" {
			chosenHints = ""
		}

		var selectedModifiers []map[string]any
		var missingRequired []map[string]any
		var extraUnitPaisa int64
		var modSummaryParts []string

		if len(reqGroups) > 0 && s.db != nil {
			groupIDs := make([]uuid.UUID, len(reqGroups))
			for i, g := range reqGroups {
				groupIDs[i] = g.ID
			}
			var allOpts []modOptRow
			_ = s.db.WithContext(ctx).Raw(`
				SELECT id, group_id, name, COALESCE(price_delta, 0) AS price_delta, is_default
				FROM product_modifier_options
				WHERE group_id IN ? AND is_available = true
				ORDER BY is_default DESC, sort_order ASC
			`, groupIDs).Scan(&allOpts).Error

			optsByGroup := make(map[uuid.UUID][]modOptRow)
			for _, o := range allOpts {
				optsByGroup[o.GroupID] = append(optsByGroup[o.GroupID], o)
			}

			for _, g := range reqGroups {
				opts := optsByGroup[g.ID]
				if len(opts) == 0 {
					continue
				}
				var picked *modOptRow
				if chosenHints != "" {
					for i := range opts {
						if strings.Contains(chosenHints, strings.ToLower(opts[i].Name)) {
							picked = &opts[i]
							break
						}
					}
				}
				if picked == nil {
					for i := range opts {
						if opts[i].IsDefault {
							picked = &opts[i]
							break
						}
					}
				}
				if picked == nil && len(opts) == 1 {
					picked = &opts[0]
				}
				if picked == nil {
					optList := make([]map[string]any, 0, len(opts))
					for _, o := range opts {
						optList = append(optList, map[string]any{
							"name":        o.Name,
							"price_delta": float64(o.PriceDelta) / 100.0,
						})
					}
					missingRequired = append(missingRequired, map[string]any{
						"group_name": g.Name,
						"options":    optList,
					})
					continue
				}
				extraUnitPaisa += picked.PriceDelta
				modSummaryParts = append(modSummaryParts, g.Name+": "+picked.Name)
				selectedModifiers = append(selectedModifiers, map[string]any{
					"group_id":   g.ID.String(),
					"group_name": g.Name,
					"option_ids": []string{picked.ID.String()},
					"options": []map[string]any{{
						"id":    picked.ID.String(),
						"name":  picked.Name,
						"price": float64(picked.PriceDelta) / 100.0,
					}},
				})
			}
		}

		if len(missingRequired) > 0 {
			return map[string]any{
				"needs_selection":    true,
				"product_id":         item.ID.String(),
				"product_name":       item.Name,
				"required_modifiers": missingRequired,
				"instruction":        "Ask the customer to choose one option for each required modifier before calling prepare_add_to_cart again with the 'modifiers' argument.",
			}, nil, nil
		}

		img := ""
		if item.ImageURL != nil {
			img = *item.ImageURL
		}
		unitTotalPaisa := item.Price + extraUnitPaisa
		clientData := map[string]any{
			"product_id":    item.ID.String(),
			"name":          item.Name,
			"price_major":   float64(item.Price) / 100.0,
			"quantity":      qty,
			"restaurant_id": item.MerchantID.String(),
			"restaurant":    item.MerchantName,
			"image":         img,
			"currency":      caller.CurrencyCode,
			"modifiers":     selectedModifiers,
		}
		fields := []CopilotField{
			{Label: "Item", Value: item.Name},
			{Label: "Store", Value: item.MerchantName},
			{Label: "Quantity", Value: fmt.Sprintf("%d", qty)},
		}
		if len(modSummaryParts) > 0 {
			fields = append(fields, CopilotField{Label: "Options", Value: strings.Join(modSummaryParts, ", ")})
		}
		fields = append(fields, CopilotField{
			Label: "Subtotal",
			Value: formatMinorCurrency(unitTotalPaisa*int64(qty), caller.CurrencySymbol, caller.CurrencyCode),
		})
		card := ConfirmationCard{
			ActionID:    actionID,
			ActionType:  "add_to_cart",
			Title:       "Add to Cart",
			Summary:     fmt.Sprintf("Add %d × %s from %s", qty, item.Name, item.MerchantName),
			Fields:      fields,
			EditHref:    "/restaurants/" + item.MerchantID.String(),
			DangerLevel: "low",
			ClientData:  clientData,
			ExpiresAt:   expiresAt,
		}
		globalCopilotPending.put(&PendingCopilotAction{
			ActionID:   actionID,
			ActionType: "add_to_cart",
			UserID:     caller.UserID,
			Portal:     caller.Portal,
			Payload:    clientData,
			Card:       card,
			ExpiresAt:  expiresAt,
		})
		return map[string]any{"prepared": true, "action_id": actionID, "requires_confirmation": true}, &card, nil
	}

	return map[string]any{"error": "unknown prepare tool: " + name}, nil, nil
}

// ConfirmCopilotAction atomically consumes a pending action, re-verifies RBAC/ownership, executes the DB mutation, and logs audit.
func (s *AIService) ConfirmCopilotAction(ctx context.Context, caller CopilotCallerContext, actionID string) (*CopilotConfirmResult, error) {
	act, err := globalCopilotPending.consume(actionID, caller.UserID)
	if err != nil {
		return nil, err
	}
	if act.Portal != "" && caller.Portal != "" && act.Portal != caller.Portal {
		return nil, &CopilotActionError{Status: http.StatusForbidden, Message: "Action must be confirmed from the same portal"}
	}

	var res *CopilotConfirmResult
	switch act.ActionType {
	case "add_to_cart":
		res = &CopilotConfirmResult{
			Success:    true,
			ActionID:   act.ActionID,
			ActionType: act.ActionType,
			Message:    "Item ready to add to your cart.",
			DeepLink:   "/cart",
			Data:       act.Payload,
		}

	case "admin_master_product_draft":
		if s.db == nil {
			return &CopilotConfirmResult{Success: true, ActionID: act.ActionID, ActionType: act.ActionType, Message: "Master product draft confirmed (mock DB)"}, nil
		}
		if caller.Portal != "admin" || !callerHasAdminPerm(caller, "catalog.create") {
			return nil, &CopilotActionError{Status: http.StatusForbidden, Message: "Missing catalog.create permission"}
		}
		pName := strings.TrimSpace(fmt.Sprint(act.Payload["name"]))
		desc := strings.TrimSpace(fmt.Sprint(act.Payload["description"]))
		priceMinor := int64(argFloat(act.Payload, "price_minor"))
		curr := strings.ToUpper(strings.TrimSpace(fmt.Sprint(act.Payload["currency"])))
		if len(curr) != 3 {
			curr = "BDT"
		}
		unitCode := strings.TrimSpace(fmt.Sprint(act.Payload["unit_code"]))
		imgURL := strings.TrimSpace(fmt.Sprint(act.Payload["image_url"]))

		var createdBy *uuid.UUID
		if caller.UserID != uuid.Nil {
			uid := caller.UserID
			createdBy = &uid
		}
		mp := &models.MasterProduct{
			ID:           uuid.New(),
			Vertical:     "grocery_mart",
			Name:         pName,
			DefaultPrice: priceMinor,
			Currency:     curr,
			DietaryTags:  models.StringArr(argStringSlice(act.Payload, "dietary_tags")),
			Allergens:    models.StringArr(argStringSlice(act.Payload, "allergens")),
			IsActive:     true,
			CreatedBy:    createdBy,
			CreatedAt:    time.Now().UTC(),
			UpdatedAt:    time.Now().UTC(),
		}
		if desc != "" && desc != "<nil>" {
			mp.Description = &desc
		}
		if unitCode != "" && unitCode != "<nil>" {
			mp.Unit = &unitCode
		}
		if imgURL != "" && imgURL != "<nil>" {
			mp.Images = models.StringArr{imgURL}
		}
		if err := s.db.WithContext(ctx).Create(mp).Error; err != nil {
			return nil, fmt.Errorf("failed to create master product: %w", err)
		}
		res = &CopilotConfirmResult{
			Success:    true,
			ActionID:   act.ActionID,
			ActionType: act.ActionType,
			Message:    fmt.Sprintf("Master product \"%s\" created. You can assign it to merchants anytime.", pName),
			DeepLink:   "/admin/catalog/master-products",
			Data:       map[string]any{"master_product_id": mp.ID.String()},
		}

	case "admin_product_draft":
		if s.db == nil {
			return &CopilotConfirmResult{Success: true, ActionID: act.ActionID, ActionType: act.ActionType, Message: "Admin product draft confirmed (mock DB)"}, nil
		}
		if caller.Portal != "admin" || !callerHasAdminPerm(caller, "catalog.create") {
			return nil, &CopilotActionError{Status: http.StatusForbidden, Message: "Missing catalog.create permission"}
		}
		merchantID := act.MerchantID
		if merchantID == uuid.Nil {
			merchantID, _ = uuid.Parse(fmt.Sprint(act.Payload["merchant_id"]))
		}
		if merchantID == uuid.Nil {
			return nil, &CopilotActionError{Status: http.StatusBadRequest, Message: "Invalid target store ID"}
		}
		pName := strings.TrimSpace(fmt.Sprint(act.Payload["name"]))
		desc := strings.TrimSpace(fmt.Sprint(act.Payload["description"]))
		priceMinor := int64(argFloat(act.Payload, "price_minor"))
		curr := strings.ToUpper(strings.TrimSpace(fmt.Sprint(act.Payload["currency"])))
		if len(curr) != 3 {
			curr = "BDT"
		}
		unitCode := strings.TrimSpace(fmt.Sprint(act.Payload["unit_code"]))
		spice := strings.TrimSpace(fmt.Sprint(act.Payload["spice_level"]))
		imgURL := strings.TrimSpace(fmt.Sprint(act.Payload["image_url"]))

		prod := &models.Product{
			ID:          uuid.New(),
			MerchantID:  merchantID,
			Name:        pName,
			Price:       priceMinor,
			Currency:    curr,
			IsAvailable: true,
			Status:      "active",
			Allergens:   models.StringArr(argStringSlice(act.Payload, "allergens")),
			DietaryTags: models.StringArr(argStringSlice(act.Payload, "dietary_tags")),
		}
		if desc != "" && desc != "<nil>" {
			prod.Description = &desc
		}
		if unitCode != "" && unitCode != "<nil>" {
			prod.Unit = &unitCode
		}
		if spice != "" && spice != "none" && spice != "<nil>" {
			prod.SpiceLevel = &spice
		}
		if imgURL != "" && imgURL != "<nil>" {
			prod.ImageURLs = models.StringArr{imgURL}
		}
		if cid, err := uuid.Parse(fmt.Sprint(act.Payload["category_id"])); err == nil && cid != uuid.Nil {
			prod.CategoryID = &cid
		}
		if uid, err := uuid.Parse(fmt.Sprint(act.Payload["unit_id"])); err == nil && uid != uuid.Nil {
			prod.UnitID = &uid
		}
		if err := s.db.WithContext(ctx).Create(prod).Error; err != nil {
			return nil, fmt.Errorf("failed to create product: %w", err)
		}
		storeName := fmt.Sprint(act.Payload["store_name"])
		res = &CopilotConfirmResult{
			Success:    true,
			ActionID:   act.ActionID,
			ActionType: act.ActionType,
			Message:    fmt.Sprintf("Product \"%s\" created in %s.", pName, storeName),
			DeepLink:   "/admin/catalog/products/" + prod.ID.String() + "/edit",
			Data:       map[string]any{"product_id": prod.ID.String(), "merchant_id": merchantID.String()},
		}

	case "product_draft":
		if s.db == nil {
			return &CopilotConfirmResult{Success: true, ActionID: act.ActionID, ActionType: act.ActionType, Message: "Product draft confirmed (mock DB)"}, nil
		}
		if caller.MerchantID == uuid.Nil || caller.MerchantID != act.MerchantID {
			return nil, &CopilotActionError{Status: http.StatusForbidden, Message: "Store ownership verification failed"}
		}
		var merch models.Merchant
		curr := "BDT"
		if err := s.db.WithContext(ctx).Select("id, country_id").First(&merch, "id = ?", act.MerchantID).Error; err == nil {
			curr = merch.ResolveCurrency(s.db.WithContext(ctx))
		}
		pName := strings.TrimSpace(fmt.Sprint(act.Payload["name"]))
		desc := strings.TrimSpace(fmt.Sprint(act.Payload["description"]))
		priceMinor := int64(argFloat(act.Payload, "price_minor"))
		unitCode := strings.TrimSpace(fmt.Sprint(act.Payload["unit_code"]))
		spice := strings.TrimSpace(fmt.Sprint(act.Payload["spice_level"]))
		imgURL := strings.TrimSpace(fmt.Sprint(act.Payload["image_url"]))

		prod := &models.Product{
			ID:          uuid.New(),
			MerchantID:  act.MerchantID,
			Name:        pName,
			Price:       priceMinor,
			Currency:    curr,
			IsAvailable: true,
			Status:      "active",
			Allergens:   models.StringArr(argStringSlice(act.Payload, "allergens")),
			DietaryTags: models.StringArr(argStringSlice(act.Payload, "dietary_tags")),
		}
		if desc != "" && desc != "<nil>" {
			prod.Description = &desc
		}
		if unitCode != "" && unitCode != "<nil>" {
			prod.Unit = &unitCode
		}
		if spice != "" && spice != "none" && spice != "<nil>" {
			prod.SpiceLevel = &spice
		}
		if imgURL != "" && imgURL != "<nil>" {
			prod.ImageURLs = models.StringArr{imgURL}
		}
		if cid, err := uuid.Parse(fmt.Sprint(act.Payload["category_id"])); err == nil && cid != uuid.Nil {
			prod.CategoryID = &cid
		}
		if uid, err := uuid.Parse(fmt.Sprint(act.Payload["unit_id"])); err == nil && uid != uuid.Nil {
			prod.UnitID = &uid
		}
		if err := s.db.WithContext(ctx).Create(prod).Error; err != nil {
			return nil, fmt.Errorf("failed to create product: %w", err)
		}
		res = &CopilotConfirmResult{
			Success:    true,
			ActionID:   act.ActionID,
			ActionType: act.ActionType,
			Message:    fmt.Sprintf("Product \"%s\" created and published.", pName),
			DeepLink:   "/merchant/menu/" + prod.ID.String() + "/edit",
			Data:       map[string]any{"product_id": prod.ID.String()},
		}

	case "pause_store":
		if s.db == nil {
			return &CopilotConfirmResult{Success: true, ActionID: act.ActionID, ActionType: act.ActionType, Message: "Store pause updated (mock DB)"}, nil
		}
		if caller.MerchantID == uuid.Nil || caller.MerchantID != act.MerchantID {
			return nil, &CopilotActionError{Status: http.StatusForbidden, Message: "Store ownership verification failed"}
		}
		mode := fmt.Sprint(act.Payload["mode"])
		tzName := fmt.Sprint(act.Payload["timezone"])
		now := time.Now().UTC()
		var isBusy bool
		var pausedUntil *time.Time
		switch mode {
		case "resume":
			isBusy = false
			pausedUntil = nil
		case "busy":
			isBusy = true
			pausedUntil = nil
		case "15m":
			isBusy = true
			t := now.Add(15 * time.Minute)
			pausedUntil = &t
		case "30m":
			isBusy = true
			t := now.Add(30 * time.Minute)
			pausedUntil = &t
		case "60m":
			isBusy = true
			t := now.Add(60 * time.Minute)
			pausedUntil = &t
		case "eod":
			isBusy = true
			loc, err := time.LoadLocation(tzName)
			if err != nil || loc == nil {
				loc = time.UTC
			}
			localNow := now.In(loc)
			eod := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 23, 59, 59, 0, loc).UTC()
			pausedUntil = &eod
		}
		if err := s.db.WithContext(ctx).Model(&models.Merchant{}).Where("id = ?", act.MerchantID).Updates(map[string]any{
			"is_busy":      isBusy,
			"paused_until": pausedUntil,
			"updated_at":   now,
		}).Error; err != nil {
			return nil, fmt.Errorf("failed to update store availability: %w", err)
		}
		res = &CopilotConfirmResult{
			Success:    true,
			ActionID:   act.ActionID,
			ActionType: act.ActionType,
			Message:    act.Card.Title + " applied successfully.",
			DeepLink:   "/merchant/settings",
			Data:       map[string]any{"is_busy": isBusy, "paused_until": pausedUntil},
		}

	case "voucher_draft":
		if s.db == nil {
			return &CopilotConfirmResult{Success: true, ActionID: act.ActionID, ActionType: act.ActionType, Message: "Voucher created (mock DB)"}, nil
		}
		if caller.MerchantID == uuid.Nil || caller.MerchantID != act.MerchantID {
			return nil, &CopilotActionError{Status: http.StatusForbidden, Message: "Store ownership verification failed"}
		}
		newID := uuid.New()
		code := fmt.Sprint(act.Payload["code"])
		dtype := fmt.Sprint(act.Payload["discount_type"])
		val := int64(argFloat(act.Payload, "value"))
		minOrder := int64(argFloat(act.Payload, "min_order"))
		if err := s.db.WithContext(ctx).Exec(`
			INSERT INTO coupons (id, code, title, type, value, min_order_amount, merchant_id, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, true, now(), now())
		`, newID, code, code, dtype, val, minOrder, act.MerchantID).Error; err != nil {
			return nil, fmt.Errorf("failed to create voucher: %w", err)
		}
		res = &CopilotConfirmResult{
			Success:    true,
			ActionID:   act.ActionID,
			ActionType: act.ActionType,
			Message:    fmt.Sprintf("Voucher %s is now live.", code),
			DeepLink:   "/merchant/promotions",
			Data:       map[string]any{"coupon_id": newID.String(), "code": code},
		}

	case "rider_status":
		if s.db == nil {
			return &CopilotConfirmResult{Success: true, ActionID: act.ActionID, ActionType: act.ActionType, Message: "Rider status updated (mock DB)"}, nil
		}
		if caller.DriverID == uuid.Nil || caller.DriverID != act.DriverID {
			return nil, &CopilotActionError{Status: http.StatusForbidden, Message: "Rider ownership verification failed"}
		}
		st := fmt.Sprint(act.Payload["status"])
		if err := s.db.WithContext(ctx).Table("drivers").Where("id = ?", act.DriverID).Updates(map[string]any{
			"status":     st,
			"updated_at": time.Now().UTC(),
		}).Error; err != nil {
			return nil, fmt.Errorf("failed to update rider status: %w", err)
		}
		res = &CopilotConfirmResult{
			Success:    true,
			ActionID:   act.ActionID,
			ActionType: act.ActionType,
			Message:    fmt.Sprintf("Your rider status is now %s.", strings.ToUpper(st)),
			DeepLink:   "/rider",
			Data:       map[string]any{"status": st},
		}

	case "admin_order_status":
		if caller.Portal != "admin" || !callerHasAdminPerm(caller, "orders.edit") {
			return nil, &CopilotActionError{Status: http.StatusForbidden, Message: "Missing orders.edit permission"}
		}
		orderID := fmt.Sprint(act.Payload["order_id"])
		newStatus := fmt.Sprint(act.Payload["new_status"])
		if s.db != nil {
			if err := s.db.WithContext(ctx).Table("orders").Where("id = ?", orderID).Updates(map[string]any{
				"status":     newStatus,
				"updated_at": time.Now().UTC(),
			}).Error; err != nil {
				return nil, fmt.Errorf("failed to update order status: %w", err)
			}
		}
		res = &CopilotConfirmResult{
			Success:    true,
			ActionID:   act.ActionID,
			ActionType: act.ActionType,
			Message:    fmt.Sprintf("Order #%s updated to %s.", fmt.Sprint(act.Payload["order_number"]), newStatus),
			DeepLink:   "/admin/orders/" + orderID,
			Data:       map[string]any{"order_id": orderID, "status": newStatus},
		}

	case "admin_store_status":
		if caller.Portal != "admin" || !callerHasAdminPerm(caller, "merchants.edit") {
			return nil, &CopilotActionError{Status: http.StatusForbidden, Message: "Missing merchants.edit permission"}
		}
		storeID := fmt.Sprint(act.Payload["store_id"])
		newStatus := fmt.Sprint(act.Payload["new_status"])
		if s.db != nil {
			if err := s.db.WithContext(ctx).Table("merchants").Where("id = ?", storeID).Updates(map[string]any{
				"status":     newStatus,
				"updated_at": time.Now().UTC(),
			}).Error; err != nil {
				return nil, fmt.Errorf("failed to update store status: %w", err)
			}
		}
		res = &CopilotConfirmResult{
			Success:    true,
			ActionID:   act.ActionID,
			ActionType: act.ActionType,
			Message:    fmt.Sprintf("Store \"%s\" is now %s.", fmt.Sprint(act.Payload["store_name"]), newStatus),
			DeepLink:   "/admin/stores/" + storeID,
			Data:       map[string]any{"store_id": storeID, "status": newStatus},
		}

	default:
		return nil, &CopilotActionError{Status: http.StatusBadRequest, Message: "Unsupported action type"}
	}

	s.RecordAuditLog(ctx, AIAuditEntry{
		UserID:   caller.UserID,
		UserRole: caller.Role,
		Feature:  "copilot_confirm_" + act.ActionType,
		Provider: "copilot",
		Model:    s.provider.ModelName(),
		Prompt:   act.Card.Summary,
		Response: res.Message,
		Status:   "success",
	})
	return res, nil
}

// CancelCopilotAction discards a pending confirmation card if owned by caller.
func (s *AIService) CancelCopilotAction(caller CopilotCallerContext, actionID string) error {
	if strings.TrimSpace(actionID) == "" {
		return errors.New("action_id is required")
	}
	return globalCopilotPending.cancel(actionID, caller.UserID)
}
