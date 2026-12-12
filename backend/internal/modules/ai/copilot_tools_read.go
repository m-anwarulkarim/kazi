package ai

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/middleware"
)

// CopilotCallerContext carries verified auth, RBAC, ownership, and geo context for a Copilot turn.
type CopilotCallerContext struct {
	UserID         uuid.UUID
	Role           string
	Portal         string // "customer" | "merchant" | "rider" | "admin"
	CurrentPath    string
	MerchantID     uuid.UUID
	MerchantName   string
	DriverID       uuid.UUID
	CountryID      *uuid.UUID
	CountryCode    string
	CurrencyCode   string
	CurrencySymbol string
	Timezone       string
	AdminAccess    *middleware.AdminAccess
	ImageURL       string
}

func callerHasAdminPerm(caller CopilotCallerContext, perm string) bool {
	if caller.Role == "super_admin" {
		return true
	}
	if caller.AdminAccess == nil {
		return caller.Role == "admin"
	}
	return middleware.HasPermissionWithDeny(caller.AdminAccess.Permissions, caller.AdminAccess.DeniedPermissions, perm)
}

func formatMinorCurrency(minor int64, symbol, code string) string {
	major := float64(minor) / 100.0
	if symbol != "" {
		return fmt.Sprintf("%s%.2f", symbol, major)
	}
	if code != "" {
		return fmt.Sprintf("%s %.2f", code, major)
	}
	return fmt.Sprintf("%.2f", major)
}

func copilotReadToolDeclarations(portal string) []aicore.ToolDeclaration {
	switch portal {
	case "customer":
		return []aicore.ToolDeclaration{
			{
				Name:        "get_my_active_orders",
				Description: "Get the logged-in customer's recent and active orders with status, store name, and total.",
			},
			{
				Name:        "get_my_vouchers",
				Description: "List the customer's available claimed vouchers and active public promo codes.",
			},
			{
				Name:        "search_stores_and_items",
				Description: "Search active stores and products in the customer's active country by keyword or vertical.",
				Properties: map[string]aicore.ToolProperty{
					"query":    {Type: "string", Description: "Search keyword (dish, product, medicine, or store name)"},
					"vertical": {Type: "string", Description: "Optional vertical filter: food, grocery, pharmacy, retail"},
				},
				Required: []string{"query"},
			},
		}
	case "merchant":
		return []aicore.ToolDeclaration{
			{
				Name:        "get_my_store_overview",
				Description: "Get the merchant's own store status, busy/paused_until state, pending order count, and today's sales.",
			},
			{
				Name:        "get_my_payout_balance",
				Description: "Get the merchant's current wallet/payout balance and recent settlement requests.",
			},
			{
				Name:        "get_my_top_products",
				Description: "Get the merchant's top-selling products and low-stock items.",
			},
		}
	case "rider":
		return []aicore.ToolDeclaration{
			{
				Name:        "get_my_rider_summary",
				Description: "Get the rider's online/offline status, assigned zone, today's earnings, COD cash-in-hand, and active delivery.",
			},
		}
	case "admin":
		return []aicore.ToolDeclaration{
			{
				Name:        "get_platform_kpis",
				Description: "Get today's country-scoped platform KPIs: order volume, GMV, active stores, online riders, and pending approvals.",
			},
			{
				Name:        "list_active_stores",
				Description: "List active merchant stores (up to 5) so the admin can pick a store. Pass intent='create_product' when the user wants to add a product.",
				Properties: map[string]aicore.ToolProperty{
					"query":  {Type: "string", Description: "Optional store name filter"},
					"limit":  {Type: "integer", Description: "Maximum stores to return (1-5, default 5)"},
					"intent": {Type: "string", Description: "Purpose of listing stores: 'view' (default) or 'create_product'", Enum: []string{"view", "create_product"}},
				},
			},
			{
				Name:        "lookup_entity",
				Description: "Look up an order (by order number or UUID), a store (by name/UUID), or a rider (by name/phone/UUID), gated by admin permissions. Pass intent='create_product' when looking up a store to add a product.",
				Properties: map[string]aicore.ToolProperty{
					"entity_type": {Type: "string", Description: "Type of entity to look up", Enum: []string{"order", "store", "rider"}},
					"query":       {Type: "string", Description: "Order number (e.g. ORD-...), store name, rider name/phone, or UUID"},
					"intent":      {Type: "string", Description: "Optional intent for store lookups: 'view' (default), 'create_product', or 'products'", Enum: []string{"view", "create_product", "products"}},
				},
				Required: []string{"entity_type", "query"},
			},
		}
	default:
		return nil
	}
}

func (s *AIService) executeCopilotReadTool(ctx context.Context, caller CopilotCallerContext, name string, args map[string]any) (map[string]any, []NavChip, error) {
	if s.db == nil {
		return map[string]any{"status": "unavailable", "message": "Database not connected in test mode"}, nil, nil
	}

	switch name {
	// ── CUSTOMER READ TOOLS ─────────────────────────────────────────────
	case "get_my_active_orders":
		if caller.UserID == uuid.Nil {
			return map[string]any{"authenticated": false, "message": "Please sign in to view your orders."}, []NavChip{{Label: "Sign In", Href: "/login", Icon: "log-in"}}, nil
		}
		var rows []struct {
			ID           uuid.UUID `gorm:"column:id"`
			OrderNumber  string    `gorm:"column:order_number"`
			Status       string    `gorm:"column:status"`
			TotalAmount  int64     `gorm:"column:total_amount"`
			MerchantName string    `gorm:"column:merchant_name"`
			CreatedAt    time.Time `gorm:"column:created_at"`
		}
		_ = s.db.WithContext(ctx).Raw(`
			SELECT o.id, o.order_number, o.status, COALESCE(o.total_amount, 0) AS total_amount,
			       COALESCE(m.business_name, 'Store') AS merchant_name, o.created_at
			FROM orders o
			LEFT JOIN merchants m ON m.id = o.merchant_id
			WHERE o.customer_id = ?
			ORDER BY o.created_at DESC
			LIMIT 5
		`, caller.UserID).Scan(&rows).Error

		out := make([]map[string]any, 0, len(rows))
		chips := []NavChip{{Label: "My Orders", Href: "/orders", Icon: "shopping-bag"}}
		for i, r := range rows {
			out = append(out, map[string]any{
				"id":           r.ID.String(),
				"order_number": r.OrderNumber,
				"status":       r.Status,
				"store":        r.MerchantName,
				"total":        formatMinorCurrency(r.TotalAmount, caller.CurrencySymbol, caller.CurrencyCode),
				"created_at":   r.CreatedAt.Format(time.RFC3339),
			})
			if i == 0 && r.Status != "delivered" && r.Status != "cancelled" {
				chips = append(chips, NavChip{Label: "Track #" + r.OrderNumber, Href: "/orders/track/" + r.ID.String(), Icon: "map-pin"})
			}
		}
		return map[string]any{"orders": out, "count": len(out)}, chips, nil

	case "get_my_vouchers":
		var rows []struct {
			Code      string     `gorm:"column:code"`
			Title     string     `gorm:"column:title"`
			Type      string     `gorm:"column:type"`
			Value     int64      `gorm:"column:value"`
			MinOrder  int64      `gorm:"column:min_order_amount"`
			ExpiresAt *time.Time `gorm:"column:expires_at"`
		}
		if caller.UserID != uuid.Nil {
			_ = s.db.WithContext(ctx).Raw(`
				SELECT c.code, COALESCE(c.title, c.code) AS title, c.type, c.value,
				       COALESCE(c.min_order_amount, 0) AS min_order_amount, c.expires_at
				FROM offer_claims oc
				JOIN coupons c ON c.code = oc.issued_coupon_code
				WHERE oc.user_id = ? AND oc.status != 'redeemed'
				  AND (c.expires_at IS NULL OR c.expires_at > now())
				ORDER BY oc.created_at DESC
				LIMIT 5
			`, caller.UserID).Scan(&rows).Error
		}
		if len(rows) == 0 {
			_ = s.db.WithContext(ctx).Raw(`
				SELECT code, COALESCE(title, code) AS title, type, value,
				       COALESCE(min_order_amount, 0) AS min_order_amount, expires_at
				FROM coupons
				WHERE is_active = true AND code NOT LIKE 'OFR-%'
				  AND (expires_at IS NULL OR expires_at > now())
				ORDER BY created_at DESC
				LIMIT 5
			`).Scan(&rows).Error
		}
		out := make([]map[string]any, 0, len(rows))
		for _, r := range rows {
			out = append(out, map[string]any{
				"code":      r.Code,
				"title":     r.Title,
				"type":      r.Type,
				"value":     r.Value,
				"min_order": formatMinorCurrency(r.MinOrder, caller.CurrencySymbol, caller.CurrencyCode),
			})
		}
		return map[string]any{"vouchers": out, "count": len(out)}, []NavChip{{Label: "Voucher Wallet", Href: "/offers", Icon: "tag"}}, nil

	case "search_stores_and_items":
		q := strings.TrimSpace(fmt.Sprint(args["query"]))
		if q == "<nil>" {
			q = ""
		}
		vertical := strings.ToLower(strings.TrimSpace(fmt.Sprint(args["vertical"])))
		if vertical == "<nil>" {
			vertical = ""
		}
		pat := "%" + strings.ToLower(q) + "%"
		var items []struct {
			ProductID    uuid.UUID `gorm:"column:product_id"`
			ProductName  string    `gorm:"column:product_name"`
			Price        int64     `gorm:"column:price"`
			MerchantID   uuid.UUID `gorm:"column:merchant_id"`
			MerchantName string    `gorm:"column:merchant_name"`
			BusinessType string    `gorm:"column:business_type"`
		}
		sql := `
			SELECT p.id AS product_id, p.name AS product_name, COALESCE(p.price, 0) AS price,
			       m.id AS merchant_id, m.business_name AS merchant_name, COALESCE(m.business_type, 'restaurant') AS business_type
			FROM products p
			JOIN merchants m ON m.id = p.merchant_id
			WHERE p.deleted_at IS NULL AND p.is_available = true
			  AND m.deleted_at IS NULL AND m.status = 'active'
			  AND (LOWER(p.name) LIKE ? OR LOWER(m.business_name) LIKE ?)
		`
		params := []any{pat, pat}
		if caller.CountryID != nil && *caller.CountryID != uuid.Nil {
			sql += " AND m.country_id = ?"
			params = append(params, *caller.CountryID)
		}
		if vertical != "" {
			switch vertical {
			case "food", "restaurant":
				sql += " AND LOWER(COALESCE(m.business_type, '')) IN ('restaurant', 'food', 'bakery', 'cafe', 'cloud_kitchen', 'fast_food')"
			case "grocery", "grocery_mart":
				sql += " AND LOWER(COALESCE(m.business_type, '')) IN ('grocery', 'grocery_mart', 'supermarket', 'fresh_market')"
			case "pharmacy":
				sql += " AND LOWER(COALESCE(m.business_type, '')) IN ('pharmacy', 'medicine', 'health')"
			case "retail", "convenience_store":
				sql += " AND LOWER(COALESCE(m.business_type, '')) IN ('retail', 'convenience_store', 'fashion', 'electronics', 'shop')"
			default:
				sql += " AND LOWER(COALESCE(m.business_type, '')) = ?"
				params = append(params, vertical)
			}
		}
		sql += " ORDER BY m.rating_avg DESC, p.price ASC LIMIT 6"
		_ = s.db.WithContext(ctx).Raw(sql, params...).Scan(&items).Error

		out := make([]map[string]any, 0, len(items))
		chips := []NavChip{{Label: "Search Catalog", Href: "/search?q=" + url.QueryEscape(q), Icon: "search"}}
		seenStore := map[uuid.UUID]bool{}
		for _, it := range items {
			out = append(out, map[string]any{
				"product_id":    it.ProductID.String(),
				"name":          it.ProductName,
				"price":         formatMinorCurrency(it.Price, caller.CurrencySymbol, caller.CurrencyCode),
				"price_minor":   it.Price,
				"merchant_id":   it.MerchantID.String(),
				"merchant_name": it.MerchantName,
				"business_type": it.BusinessType,
			})
			if !seenStore[it.MerchantID] && len(chips) < 3 {
				seenStore[it.MerchantID] = true
				chips = append(chips, NavChip{Label: it.MerchantName, Href: "/restaurants/" + it.MerchantID.String(), Icon: "store"})
			}
		}
		return map[string]any{"results": out, "count": len(out)}, chips, nil

	// ── MERCHANT READ TOOLS ─────────────────────────────────────────────
	case "get_my_store_overview":
		if caller.MerchantID == uuid.Nil {
			return map[string]any{"error": "No merchant store linked to your account."}, nil, nil
		}
		var st struct {
			BusinessName string     `gorm:"column:business_name"`
			Status       string     `gorm:"column:status"`
			IsBusy       bool       `gorm:"column:is_busy"`
			PausedUntil  *time.Time `gorm:"column:paused_until"`
			Commission   float64    `gorm:"column:commission_rate"`
		}
		_ = s.db.WithContext(ctx).Raw(`
			SELECT business_name, status, COALESCE(is_busy, false) AS is_busy, paused_until, COALESCE(commission_rate, 0) AS commission_rate
			FROM merchants WHERE id = ? AND deleted_at IS NULL
		`, caller.MerchantID).Scan(&st).Error

		var stats struct {
			PendingOrders int64 `gorm:"column:pending_orders"`
			TodayOrders   int64 `gorm:"column:today_orders"`
			TodayRevenue  int64 `gorm:"column:today_revenue"`
		}
		_ = s.db.WithContext(ctx).Raw(`
			SELECT
				COUNT(*) FILTER (WHERE status IN ('pending', 'confirmed', 'preparing')) AS pending_orders,
				COUNT(*) FILTER (WHERE created_at >= date_trunc('day', now())) AS today_orders,
				COALESCE(SUM(total_amount) FILTER (WHERE created_at >= date_trunc('day', now()) AND status NOT IN ('cancelled','rejected')), 0) AS today_revenue
			FROM orders WHERE merchant_id = ?
		`, caller.MerchantID).Scan(&stats).Error

		isPaused := st.PausedUntil != nil && st.PausedUntil.After(time.Now().UTC())
		return map[string]any{
			"store_name":      st.BusinessName,
			"status":          st.Status,
			"is_busy":         st.IsBusy,
			"is_paused":       isPaused,
			"paused_until":    st.PausedUntil,
			"commission_rate": st.Commission,
			"pending_orders":  stats.PendingOrders,
			"today_orders":    stats.TodayOrders,
			"today_revenue":   formatMinorCurrency(stats.TodayRevenue, caller.CurrencySymbol, caller.CurrencyCode),
		}, []NavChip{{Label: "Live Orders", Href: "/merchant", Icon: "flame"}, {Label: "Store Settings", Href: "/merchant/settings", Icon: "settings"}}, nil

	case "get_my_payout_balance":
		if caller.MerchantID == uuid.Nil {
			return map[string]any{"error": "No merchant store linked."}, nil, nil
		}
		var bal struct {
			Balance int64 `gorm:"column:balance"`
		}
		_ = s.db.WithContext(ctx).Raw(`
			SELECT COALESCE(w.balance, 0) AS balance
			FROM merchants m
			JOIN wallets w ON w.user_id = m.user_id
			WHERE m.id = ? AND m.deleted_at IS NULL
			LIMIT 1
		`, caller.MerchantID).Scan(&bal).Error

		var pendingPayouts struct {
			Count int64 `gorm:"column:cnt"`
			Total int64 `gorm:"column:total"`
		}
		_ = s.db.WithContext(ctx).Raw(`
			SELECT COUNT(*) AS cnt, COALESCE(SUM(amount), 0) AS total
			FROM merchant_payouts WHERE merchant_id = ? AND status IN ('pending', 'processing', 'awaiting_second_approval')
		`, caller.MerchantID).Scan(&pendingPayouts).Error

		return map[string]any{
			"available_balance":     formatMinorCurrency(bal.Balance, caller.CurrencySymbol, caller.CurrencyCode),
			"pending_payout_count":  pendingPayouts.Count,
			"pending_payout_amount": formatMinorCurrency(pendingPayouts.Total, caller.CurrencySymbol, caller.CurrencyCode),
		}, []NavChip{{Label: "Payouts & Commission", Href: "/merchant/payouts", Icon: "wallet"}}, nil

	case "get_my_top_products":
		if caller.MerchantID == uuid.Nil {
			return map[string]any{"error": "No merchant store linked."}, nil, nil
		}
		var top []struct {
			Name          string `gorm:"column:name"`
			Price         int64  `gorm:"column:price"`
			IsAvailable   bool   `gorm:"column:is_available"`
			StockQuantity *int   `gorm:"column:stock_quantity"`
		}
		_ = s.db.WithContext(ctx).Raw(`
			SELECT name, COALESCE(price, 0) AS price, COALESCE(is_available, true) AS is_available, stock_quantity
			FROM products
			WHERE merchant_id = ? AND deleted_at IS NULL
			ORDER BY is_featured DESC, updated_at DESC
			LIMIT 6
		`, caller.MerchantID).Scan(&top).Error

		out := make([]map[string]any, 0, len(top))
		for _, p := range top {
			out = append(out, map[string]any{
				"name":         p.Name,
				"price":        formatMinorCurrency(p.Price, caller.CurrencySymbol, caller.CurrencyCode),
				"is_available": p.IsAvailable,
				"stock":        p.StockQuantity,
			})
		}
		return map[string]any{"products": out, "count": len(out)}, []NavChip{
			{Label: "+ Add Product", Href: "/merchant/menu/new", Icon: "plus"},
			{Label: "Master Catalog", Href: "/merchant/menu/master-catalog", Icon: "layers"},
			{Label: "Catalog & Menu", Href: "/merchant/menu", Icon: "package"},
		}, nil

	// ── RIDER READ TOOLS ────────────────────────────────────────────────
	case "get_my_rider_summary":
		if caller.DriverID == uuid.Nil {
			return map[string]any{"error": "No rider profile found for your account."}, nil, nil
		}
		var drv struct {
			Status   string `gorm:"column:status"`
			ZoneName string `gorm:"column:zone_name"`
		}
		_ = s.db.WithContext(ctx).Raw(`
			SELECT COALESCE(d.status, 'offline') AS status, COALESCE(z.name, 'Unassigned') AS zone_name
			FROM drivers d
			LEFT JOIN zones z ON z.id = d.zone_id
			WHERE d.id = ?
		`, caller.DriverID).Scan(&drv).Error

		var earn struct {
			TodayDeliveries int64 `gorm:"column:today_deliveries"`
			ActiveJobs      int64 `gorm:"column:active_jobs"`
		}
		_ = s.db.WithContext(ctx).Raw(`
			SELECT
				COUNT(*) FILTER (WHERE status = 'delivered' AND updated_at >= date_trunc('day', now())) AS today_deliveries,
				COUNT(*) FILTER (WHERE status IN ('assigned', 'picked_up', 'on_the_way')) AS active_jobs
			FROM orders WHERE driver_id = ?
		`, caller.DriverID).Scan(&earn).Error

		var cash struct {
			CollectedCash int64 `gorm:"column:collected_cash"`
		}
		_ = s.db.WithContext(ctx).Raw(`
			SELECT COALESCE(collected_cash, 0) AS collected_cash FROM rider_cash_limits WHERE driver_id = ? LIMIT 1
		`, caller.DriverID).Scan(&cash).Error

		var wal struct {
			Balance int64 `gorm:"column:balance"`
		}
		_ = s.db.WithContext(ctx).Raw(`
			SELECT COALESCE(balance, 0) AS balance FROM wallets WHERE user_id = ? LIMIT 1
		`, caller.UserID).Scan(&wal).Error

		return map[string]any{
			"status":           drv.Status,
			"zone":             drv.ZoneName,
			"today_deliveries": earn.TodayDeliveries,
			"active_jobs":      earn.ActiveJobs,
			"wallet_balance":   formatMinorCurrency(wal.Balance, caller.CurrencySymbol, caller.CurrencyCode),
			"cod_cash_in_hand": formatMinorCurrency(cash.CollectedCash, caller.CurrencySymbol, caller.CurrencyCode),
		}, []NavChip{
			{Label: "Request Cashout", Href: "/rider/cashout", Icon: "banknote"},
			{Label: "Earnings & COD", Href: "/rider/earnings", Icon: "wallet"},
			{Label: "Rider Dashboard", Href: "/rider", Icon: "bike"},
		}, nil

	// ── ADMIN READ TOOLS ────────────────────────────────────────────────
	case "get_platform_kpis":
		if caller.Portal != "admin" {
			return map[string]any{"error": "Admin access required"}, nil, nil
		}
		var kpi struct {
			TodayOrders   int64 `gorm:"column:today_orders"`
			TodayGMV      int64 `gorm:"column:today_gmv"`
			ActiveStores  int64 `gorm:"column:active_stores"`
			OnlineRiders  int64 `gorm:"column:online_riders"`
			PendingApps   int64 `gorm:"column:pending_apps"`
			PendingChange int64 `gorm:"column:pending_changes"`
		}
		countryWhere := ""
		var argsList []any
		if caller.CountryID != nil && *caller.CountryID != uuid.Nil {
			countryWhere = " AND m.country_id = ?"
			argsList = append(argsList, *caller.CountryID)
		}
		_ = s.db.WithContext(ctx).Raw(`
			SELECT
				COUNT(*) FILTER (WHERE o.created_at >= date_trunc('day', now())) AS today_orders,
				COALESCE(SUM(o.total_amount) FILTER (WHERE o.created_at >= date_trunc('day', now()) AND o.status NOT IN ('cancelled','rejected')), 0) AS today_gmv
			FROM orders o
			JOIN merchants m ON m.id = o.merchant_id
			WHERE 1=1 `+countryWhere, argsList...).Scan(&kpi).Error

		if caller.CountryID != nil && *caller.CountryID != uuid.Nil {
			_ = s.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM merchants WHERE deleted_at IS NULL AND status = 'active' AND country_id = ?`, *caller.CountryID).Scan(&kpi.ActiveStores).Error
			_ = s.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM drivers WHERE deleted_at IS NULL AND status IN ('online','busy') AND country_id = ?`, *caller.CountryID).Scan(&kpi.OnlineRiders).Error
		} else {
			_ = s.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM merchants WHERE deleted_at IS NULL AND status = 'active'`).Scan(&kpi.ActiveStores).Error
			_ = s.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM drivers WHERE deleted_at IS NULL AND status IN ('online','busy')`).Scan(&kpi.OnlineRiders).Error
		}
		_ = s.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM merchant_onboarding_applications WHERE status IN ('pending','under_review') AND archived_at IS NULL`).Scan(&kpi.PendingApps).Error
		_ = s.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM merchant_change_requests WHERE status = 'pending'`).Scan(&kpi.PendingChange).Error

		return map[string]any{
			"country":          caller.CountryCode,
			"today_orders":     kpi.TodayOrders,
			"today_gmv":        formatMinorCurrency(kpi.TodayGMV, caller.CurrencySymbol, caller.CurrencyCode),
			"active_stores":    kpi.ActiveStores,
			"online_riders":    kpi.OnlineRiders,
			"pending_apps":     kpi.PendingApps,
			"pending_changes":  kpi.PendingChange,
		}, []NavChip{{Label: "Dashboard", Href: "/admin", Icon: "layout-dashboard"}, {Label: "Orders", Href: "/admin/orders", Icon: "shopping-bag"}, {Label: "Dispatch Center", Href: "/admin/dispatch", Icon: "map-pin"}}, nil

	case "list_active_stores":
		if !callerHasAdminPerm(caller, "merchants.view") {
			return map[string]any{"error": "Missing merchants.view permission"}, nil, nil
		}
		q := strings.TrimSpace(fmt.Sprint(args["query"]))
		if q == "<nil>" {
			q = ""
		}
		intent := strings.ToLower(strings.TrimSpace(fmt.Sprint(args["intent"])))
		if intent == "" || intent == "<nil>" {
			intent = "view"
		}
		limit := 5
		if lv, ok := args["limit"]; ok && lv != nil {
			var parsed int
			_, _ = fmt.Sscanf(fmt.Sprint(lv), "%d", &parsed)
			if parsed >= 1 && parsed <= 5 {
				limit = parsed
			}
		}

		where := "deleted_at IS NULL AND status = 'active'"
		qArgs := []any{}
		if caller.CountryID != nil && *caller.CountryID != uuid.Nil {
			where += " AND country_id = ?"
			qArgs = append(qArgs, *caller.CountryID)
		}
		if q != "" {
			where += " AND LOWER(business_name) LIKE ?"
			qArgs = append(qArgs, "%"+strings.ToLower(q)+"%")
		}
		qArgs = append(qArgs, limit)

		var stores []struct {
			ID           uuid.UUID `gorm:"column:id"`
			BusinessName string    `gorm:"column:business_name"`
			BusinessType string    `gorm:"column:business_type"`
		}
		_ = s.db.WithContext(ctx).Raw(`
			SELECT id, business_name, COALESCE(business_type, '') AS business_type
			FROM merchants
			WHERE `+where+`
			ORDER BY created_at DESC
			LIMIT ?
		`, qArgs...).Scan(&stores).Error

		out := make([]map[string]any, 0, len(stores))
		chips := make([]NavChip, 0, len(stores)+1)
		for _, st := range stores {
			out = append(out, map[string]any{
				"id":            st.ID.String(),
				"business_name": st.BusinessName,
				"business_type": st.BusinessType,
			})
			if intent == "create_product" {
				chips = append(chips, NavChip{
					Label: "+ Add to " + st.BusinessName,
					Href:  "/admin/catalog/products/create?merchant_id=" + st.ID.String(),
					Icon:  "plus",
				})
			} else {
				chips = append(chips, NavChip{
					Label: "Open " + st.BusinessName,
					Href:  "/admin/stores/" + st.ID.String(),
					Icon:  "store",
				})
			}
		}
		if intent == "create_product" {
			chips = append(chips, NavChip{
				Label: "Master Catalog (Store-Independent)",
				Href:  "/admin/catalog/master-products",
				Icon:  "layers",
			})
		}
		return map[string]any{"stores": out, "count": len(out), "intent": intent}, chips, nil

	case "lookup_entity":
		etype := strings.ToLower(strings.TrimSpace(fmt.Sprint(args["entity_type"])))
		q := strings.TrimSpace(fmt.Sprint(args["query"]))
		intent := strings.ToLower(strings.TrimSpace(fmt.Sprint(args["intent"])))
		if intent == "" || intent == "<nil>" {
			intent = "view"
		}
		if q == "" {
			return map[string]any{"error": "query is required"}, nil, nil
		}
		pat := "%" + strings.ToLower(q) + "%"
		switch etype {
		case "order":
			if !callerHasAdminPerm(caller, "orders.view") {
				return map[string]any{"error": "Missing orders.view permission"}, nil, nil
			}
			var ord struct {
				ID           uuid.UUID `gorm:"column:id"`
				OrderNumber  string    `gorm:"column:order_number"`
				Status       string    `gorm:"column:status"`
				TotalAmount  int64     `gorm:"column:total_amount"`
				MerchantName string    `gorm:"column:merchant_name"`
			}
			res := s.db.WithContext(ctx).Raw(`
				SELECT o.id, o.order_number, o.status, COALESCE(o.total_amount, 0) AS total_amount, COALESCE(m.business_name, '') AS merchant_name
				FROM orders o LEFT JOIN merchants m ON m.id = o.merchant_id
				WHERE LOWER(o.order_number) LIKE ? OR o.id::text = ?
				ORDER BY o.created_at DESC LIMIT 1
			`, pat, q).Scan(&ord)
			if res.Error != nil || ord.ID == uuid.Nil {
				return map[string]any{"found": false, "query": q}, []NavChip{{Label: "Orders", Href: "/admin/orders", Icon: "shopping-bag"}}, nil
			}
			return map[string]any{
				"found":        true,
				"id":           ord.ID.String(),
				"order_number": ord.OrderNumber,
				"status":       ord.Status,
				"store":        ord.MerchantName,
				"total":        formatMinorCurrency(ord.TotalAmount, caller.CurrencySymbol, caller.CurrencyCode),
			}, []NavChip{{Label: "View Order #" + ord.OrderNumber, Href: "/admin/orders/" + ord.ID.String(), Icon: "shopping-bag"}}, nil

		case "store":
			if !callerHasAdminPerm(caller, "merchants.view") {
				return map[string]any{"error": "Missing merchants.view permission"}, nil, nil
			}
			var st struct {
				ID           uuid.UUID `gorm:"column:id"`
				BusinessName string    `gorm:"column:business_name"`
				Status       string    `gorm:"column:status"`
				BusinessType string    `gorm:"column:business_type"`
				Commission   float64   `gorm:"column:commission_rate"`
			}
			res := s.db.WithContext(ctx).Raw(`
				SELECT id, business_name, status, COALESCE(business_type, '') AS business_type, COALESCE(commission_rate, 0) AS commission_rate
				FROM merchants WHERE deleted_at IS NULL AND (LOWER(business_name) LIKE ? OR id::text = ?)
				ORDER BY created_at DESC LIMIT 1
			`, pat, q).Scan(&st)
			if res.Error != nil || st.ID == uuid.Nil {
				return map[string]any{"found": false, "query": q}, []NavChip{{Label: "All Merchants", Href: "/admin/stores", Icon: "store"}}, nil
			}
			var chips []NavChip
			switch intent {
			case "create_product":
				chips = []NavChip{
					{Label: "+ Add to " + st.BusinessName, Href: "/admin/catalog/products/create?merchant_id=" + st.ID.String(), Icon: "plus"},
					{Label: "Master Catalog (Store-Independent)", Href: "/admin/catalog/master-products", Icon: "layers"},
				}
			case "products":
				chips = []NavChip{
					{Label: st.BusinessName + " Products", Href: "/admin/catalog/products?merchant_id=" + st.ID.String(), Icon: "package"},
					{Label: "+ Add to " + st.BusinessName, Href: "/admin/catalog/products/create?merchant_id=" + st.ID.String(), Icon: "plus"},
				}
			default:
				chips = []NavChip{
					{Label: "Open " + st.BusinessName, Href: "/admin/stores/" + st.ID.String(), Icon: "store"},
					{Label: "+ Add Product", Href: "/admin/catalog/products/create?merchant_id=" + st.ID.String(), Icon: "plus"},
					{Label: "Store Products", Href: "/admin/catalog/products?merchant_id=" + st.ID.String(), Icon: "package"},
				}
			}
			return map[string]any{
				"found":           true,
				"id":              st.ID.String(),
				"business_name":   st.BusinessName,
				"status":          st.Status,
				"business_type":   st.BusinessType,
				"commission_rate": st.Commission,
			}, chips, nil

		case "rider":
			if !callerHasAdminPerm(caller, "drivers.view") {
				return map[string]any{"error": "Missing drivers.view permission"}, nil, nil
			}
			var drv struct {
				ID       uuid.UUID `gorm:"column:id"`
				FullName string    `gorm:"column:full_name"`
				Phone    string    `gorm:"column:phone"`
				Status   string    `gorm:"column:status"`
			}
			res := s.db.WithContext(ctx).Raw(`
				SELECT d.id, COALESCE(u.full_name, '') AS full_name, COALESCE(u.phone, '') AS phone, d.status
				FROM drivers d LEFT JOIN users u ON u.id = d.user_id
				WHERE d.deleted_at IS NULL AND (LOWER(COALESCE(u.full_name,'')) LIKE ? OR COALESCE(u.phone,'') LIKE ? OR d.id::text = ?)
				ORDER BY d.created_at DESC LIMIT 1
			`, pat, pat, q).Scan(&drv)
			if res.Error != nil || drv.ID == uuid.Nil {
				return map[string]any{"found": false, "query": q}, []NavChip{{Label: "Riders Fleet", Href: "/admin/riders", Icon: "bike"}}, nil
			}
			return map[string]any{
				"found":     true,
				"id":        drv.ID.String(),
				"full_name": drv.FullName,
				"phone":     drv.Phone,
				"status":    drv.Status,
			}, []NavChip{{Label: "Open " + drv.FullName, Href: "/admin/riders/" + drv.ID.String(), Icon: "bike"}}, nil
		}
	}

	return map[string]any{"error": "unknown tool: " + name}, nil, nil
}
