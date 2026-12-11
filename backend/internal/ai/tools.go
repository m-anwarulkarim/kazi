package ai

// AgentTool defines a function the AI agent can call.
type AgentTool struct {
	Name        string               `json:"name"`
	Description string               `json:"description"`
	Parameters  map[string]ToolParam `json:"parameters"`
	Required    []string             `json:"required,omitempty"`
}

// ToolParam describes a single parameter of an AgentTool.
type ToolParam struct {
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Enum        []string `json:"enum,omitempty"`
}

// ToolCall represents a tool invocation requested by the LLM.
type ToolCall struct {
	ID               string         `json:"id,omitempty"`
	Name             string         `json:"name"`
	Args             map[string]any `json:"args"`
	ThoughtSignature []byte         `json:"thought_signature,omitempty"`
}

// ToolResult holds the output of a tool execution.
type ToolResult struct {
	Name    string `json:"name"`
	Content string `json:"content"`
	Error   string `json:"error,omitempty"`
}

// OrderCartItem represents an item the AI wants to add to the cart.
type OrderCartItem struct {
	ProductID    string  `json:"product_id"`
	ProductName  string  `json:"product_name"`
	Quantity     int     `json:"quantity"`
	UnitPrice    float64 `json:"unit_price"`
	MerchantID   string  `json:"merchant_id"`
	MerchantName string  `json:"merchant_name"`
}

// CartPreview is what the AI presents to the user before confirming an order.
type CartPreview struct {
	MerchantID   string          `json:"merchant_id"`
	MerchantName string          `json:"merchant_name"`
	Items        []OrderCartItem `json:"items"`
	Subtotal     float64         `json:"subtotal"`
	DeliveryFee  float64         `json:"delivery_fee"`
	Total        float64         `json:"total"`
	Address      string          `json:"address"`
}

// AgentToolDefinitions returns the complete set of tools available to the AI ordering agent.
func AgentToolDefinitions() []AgentTool {
	return []AgentTool{
		{
			Name:        "search_restaurants",
			Description: "Search for restaurants by name, cuisine, or food item. Returns matching restaurants with ratings and distance.",
			Parameters: map[string]ToolParam{
				"query": {Type: "string", Description: "Search query - food name, cuisine type, or restaurant name"},
				"lat":   {Type: "number", Description: "User latitude"},
				"lng":   {Type: "number", Description: "User longitude"},
				"limit": {Type: "integer", Description: "Max results (default 5)"},
			},
			Required: []string{"query"},
		},
		{
			Name:        "get_menu",
			Description: "Get the menu items of a specific restaurant. Returns available products with prices.",
			Parameters: map[string]ToolParam{
				"merchant_id": {Type: "string", Description: "Restaurant/merchant UUID"},
				"category":    {Type: "string", Description: "Optional category filter"},
			},
			Required: []string{"merchant_id"},
		},
		{
			Name:        "find_food_for",
			Description: "Find dishes matching the saved preferences, diet (halal, vegetarian) and allergens of the user (scope=self) or the whole household (scope=family), within an optional budget. Never returns dishes that contain someone's allergens.",
			Parameters: map[string]ToolParam{
				"scope":  {Type: "string", Description: "Who is eating", Enum: []string{"self", "family"}},
				"query":  {Type: "string", Description: "Optional food or cuisine, or 'all'"},
				"budget": {Type: "number", Description: "Optional max price per dish in BDT"},
				"people": {Type: "integer", Description: "Number of people eating"},
				"limit":  {Type: "integer", Description: "Max results (default 6, max 12)"},
			},
		},
		{
			Name:        "get_user_preferences",
			Description: "Get the user's food preferences including favorite items, cuisines, dietary restrictions, and order history patterns.",
			Parameters:  map[string]ToolParam{},
		},
		{
			Name:        "build_cart",
			Description: "Build a cart preview with selected items for user confirmation. Does NOT place the order yet.",
			Parameters: map[string]ToolParam{
				"merchant_id": {Type: "string", Description: "Restaurant/merchant UUID"},
				"items":       {Type: "array", Description: "Array of {product_id, quantity} objects"},
				"scope":       {Type: "string", Description: "Who eats this order: self or family (allergens of all are checked)", Enum: []string{"self", "family"}},
			},
			Required: []string{"merchant_id", "items"},
		},
		{
			Name:        "place_order",
			Description: "Place the confirmed order. Only call AFTER the user explicitly confirms the cart preview.",
			Parameters: map[string]ToolParam{
				"merchant_id":      {Type: "string", Description: "Restaurant/merchant UUID"},
				"items":            {Type: "array", Description: "Array of {product_id, item_name, quantity, unit_price} objects"},
				"payment_method":   {Type: "string", Description: "Payment method", Enum: []string{"cod", "bkash", "nagad", "card", "wallet"}},
				"delivery_address": {Type: "string", Description: "Delivery address"},
				"delivery_lat":     {Type: "number", Description: "Delivery latitude"},
				"delivery_lng":     {Type: "number", Description: "Delivery longitude"},
			},
			Required: []string{"merchant_id", "items"},
		},
		{
			Name:        "get_user_address",
			Description: "Get the user's saved delivery addresses to auto-fill the order.",
			Parameters:  map[string]ToolParam{},
		},
		// ── Customer Service Tools ──────────────────────────────────
		{
			Name:        "get_order_status",
			Description: "Get the current status and details of a specific order by order number or the user's most recent order.",
			Parameters: map[string]ToolParam{
				"order_number": {Type: "string", Description: "Order number (e.g. ORD-20241225-XXXX). If empty, returns the latest order."},
			},
		},
		{
			Name:        "list_my_orders",
			Description: "List the user's recent orders with status summary.",
			Parameters: map[string]ToolParam{
				"limit":  {Type: "integer", Description: "Max results (default 5, max 20)"},
				"status": {Type: "string", Description: "Filter by status", Enum: []string{"pending", "confirmed", "preparing", "ready", "picked_up", "on_the_way", "delivered", "cancelled", "refunded"}},
			},
		},
		{
			Name:        "cancel_order",
			Description: "Cancel a pending or confirmed order. Only works within the cancellation window.",
			Parameters: map[string]ToolParam{
				"order_id": {Type: "string", Description: "Order UUID to cancel"},
				"reason":   {Type: "string", Description: "Cancellation reason"},
			},
			Required: []string{"order_id"},
		},
		{
			Name:        "request_refund",
			Description: "Request a refund for a delivered or cancelled order.",
			Parameters: map[string]ToolParam{
				"order_id": {Type: "string", Description: "Order UUID to refund"},
				"reason":   {Type: "string", Description: "Refund reason"},
			},
			Required: []string{"order_id", "reason"},
		},
		{
			Name:        "update_delivery_address",
			Description: "Update or add a delivery address for the user.",
			Parameters: map[string]ToolParam{
				"address_id":   {Type: "string", Description: "Existing address UUID to update. If empty, creates a new address."},
				"label":        {Type: "string", Description: "Address label (e.g. Home, Office)"},
				"full_address": {Type: "string", Description: "Complete address text"},
				"lat":          {Type: "number", Description: "Latitude"},
				"lng":          {Type: "number", Description: "Longitude"},
			},
			Required: []string{"full_address", "lat", "lng"},
		},
		{
			Name:        "update_profile",
			Description: "Update the user's profile information (name, email, locale).",
			Parameters: map[string]ToolParam{
				"full_name": {Type: "string", Description: "New full name"},
				"email":     {Type: "string", Description: "New email address"},
				"locale":    {Type: "string", Description: "Preferred locale (bn or en)", Enum: []string{"bn", "en"}},
			},
		},
		{
			Name:        "create_support_ticket",
			Description: "Create a support ticket for issues that need human agent attention.",
			Parameters: map[string]ToolParam{
				"category":    {Type: "string", Description: "Ticket category", Enum: []string{"order_issue", "payment", "refund", "account", "driver", "merchant", "other"}},
				"subject":     {Type: "string", Description: "Brief subject line"},
				"description": {Type: "string", Description: "Detailed description of the issue"},
				"order_id":    {Type: "string", Description: "Related order UUID (optional)"},
			},
			Required: []string{"category", "subject", "description"},
		},
		{
			Name:        "reorder",
			Description: "Re-create a previous order with the same items and merchant.",
			Parameters: map[string]ToolParam{
				"order_id": {Type: "string", Description: "Previous order UUID to reorder from"},
			},
			Required: []string{"order_id"},
		},
		{
			Name:        "apply_coupon",
			Description: "Check and apply a coupon/promo code. Returns discount details.",
			Parameters: map[string]ToolParam{
				"code":         {Type: "string", Description: "Coupon or promo code"},
				"order_amount": {Type: "number", Description: "Current order amount in BDT for eligibility check"},
			},
			Required: []string{"code"},
		},
	}
}
