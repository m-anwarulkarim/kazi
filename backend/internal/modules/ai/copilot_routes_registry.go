package ai

import (
	"fmt"
	"strings"
)

// NavChip is a verified deep-link or quick-reply button rendered inside the KAZI AI Copilot drawer.
type NavChip struct {
	Label  string `json:"label"`
	Href   string `json:"href,omitempty"`
	Prompt string `json:"prompt,omitempty"`
	Icon   string `json:"icon,omitempty"` // Lucide icon key
}

type routeGuideEntry struct {
	Label    string
	Href     string
	Icon     string
	Keywords []string
	Summary  string
}

var copilotRouteRegistry = map[string][]routeGuideEntry{
	"admin": {
		{Label: "Dashboard Overview", Href: "/admin", Icon: "layout-dashboard", Keywords: []string{"overview", "dashboard", "kpi", "sales", "summary"}, Summary: "Live platform KPIs, sales trend, and status breakdown"},
		{Label: "Orders", Href: "/admin/orders", Icon: "shopping-bag", Keywords: []string{"order", "orders", "cancel", "status", "delivery"}, Summary: "Manage all food, grocery, pharmacy, and retail orders"},
		{Label: "All Bookings", Href: "/admin/bookings", Icon: "calendar", Keywords: []string{"booking", "bookings", "ride", "parcel", "service"}, Summary: "Unified bookings across orders, rides, parcels, and services"},
		{Label: "Dispatch Center", Href: "/admin/dispatch", Icon: "map-pin", Keywords: []string{"dispatch", "live map", "assign", "rider", "fleet"}, Summary: "3-color live rider map and smart dispatch cascade"},
		{Label: "Merchant Stores", Href: "/admin/stores", Icon: "store", Keywords: []string{"store", "stores", "merchant", "restaurant", "shop"}, Summary: "View, inline-edit, suspend, or activate stores"},
		{Label: "Add New Store", Href: "/admin/stores/new", Icon: "plus", Keywords: []string{"new store", "add store", "create store", "register store"}, Summary: "Create a new multi-vertical store"},
		{Label: "Merchant Applications", Href: "/admin/merchant-applications", Icon: "file-check", Keywords: []string{"application", "onboarding", "kyb", "approve merchant"}, Summary: "Review and approve new partner onboarding applications"},
		{Label: "Merchant Change Requests", Href: "/admin/merchant-changes", Icon: "git-pull-request", Keywords: []string{"change request", "cod", "cuisine change", "service change"}, Summary: "Approve or reject verified store profile, service, or COD changes"},
		{Label: "Commission Rules", Href: "/admin/commission-rules", Icon: "percent", Keywords: []string{"commission", "fee", "rate", "negotiation", "tier"}, Summary: "3-level hybrid commission rules and merchant rate requests"},
		{Label: "Finance & Payouts", Href: "/admin/finance", Icon: "wallet", Keywords: []string{"payout", "finance", "settlement", "cashout", "ledger"}, Summary: "Merchant settlements, rider cashouts, and commission ledger"},
		{Label: "Add New Product", Href: "/admin/catalog/products/create", Icon: "plus", Keywords: []string{"add product", "product add", "new product", "create product", "add item", "প্রোডাক্ট", "পণ্য"}, Summary: "Create a new product for a specific merchant store"},
		{Label: "Master Catalog", Href: "/admin/catalog/master-products", Icon: "layers", Keywords: []string{"master product", "master catalog", "global product", "add product", "product add", "প্রোডাক্ট", "পণ্য"}, Summary: "Create or manage store-independent global master products"},
		{Label: "Products Catalog", Href: "/admin/catalog/products", Icon: "package", Keywords: []string{"product", "catalog", "item", "menu"}, Summary: "Browse and manage marketplace products"},
		{Label: "Verticals & Services", Href: "/admin/verticals-tree", Icon: "layers", Keywords: []string{"vertical", "service", "zone service", "settings module"}, Summary: "Configure verticals, services, zones, and merchant settings modules"},
		{Label: "Riders Fleet", Href: "/admin/riders", Icon: "bike", Keywords: []string{"rider", "driver", "fleet", "vehicle"}, Summary: "Manage riders, zones, and vehicle capacity"},
		{Label: "Approval Workflows", Href: "/admin/approvals", Icon: "shield-check", Keywords: []string{"approval", "maker", "checker", "governance"}, Summary: "Multi-admin Maker-Checker approval queue"},
		{Label: "Ads Manager", Href: "/admin/ads", Icon: "megaphone", Keywords: []string{"ad", "ads", "sponsored", "campaign", "banner"}, Summary: "Manage 3-level ad campaigns, ad sets, and creatives"},
	},
	"merchant": {
		{Label: "Live Orders", Href: "/merchant", Icon: "flame", Keywords: []string{"live", "order", "orders", "incoming", "accept", "reject"}, Summary: "Accept, prepare, and hand off live incoming orders"},
		{Label: "Kitchen Display (KDS)", Href: "/merchant/kds", Icon: "chef-hat", Keywords: []string{"kds", "kitchen", "ticket", "prep", "cook"}, Summary: "Kitchen display board with live prep timers"},
		{Label: "Order History", Href: "/merchant/orders", Icon: "shopping-bag", Keywords: []string{"history", "past order", "receipt", "kot"}, Summary: "Search past orders and print KOT/receipts"},
		{Label: "Catalog & Menu", Href: "/merchant/menu", Icon: "package", Keywords: []string{"menu", "product", "item", "catalog", "dish", "medicine"}, Summary: "Manage products, prices, modifiers, and availability"},
		{Label: "Add New Product", Href: "/merchant/menu/new", Icon: "plus", Keywords: []string{"add product", "product add", "new product", "create product", "add item", "add dish", "প্রোডাক্ট", "পণ্য"}, Summary: "Create a new product with AI Catalog Assist"},
		{Label: "Master Catalog", Href: "/merchant/menu/master-catalog", Icon: "layers", Keywords: []string{"master catalog", "master product", "import product", "pre-made", "মাস্টার ক্যাটালগ"}, Summary: "Import pre-made vertical-matched products into your store"},
		{Label: "Inventory & Stock", Href: "/merchant/inventory", Icon: "boxes", Keywords: []string{"stock", "inventory", "out of stock", "low stock"}, Summary: "Adjust stock quantities and low-stock thresholds"},
		{Label: "Promotions & Vouchers", Href: "/merchant/promotions", Icon: "tag", Keywords: []string{"promo", "voucher", "coupon", "discount", "bogo", "offer"}, Summary: "Create store discounts, vouchers, and BOGO deals"},
		{Label: "Payouts & Commission", Href: "/merchant/payouts", Icon: "wallet", Keywords: []string{"payout", "balance", "earning", "withdraw", "commission", "statement"}, Summary: "View balance, request payout, and check commission rates"},
		{Label: "Customer Reviews", Href: "/merchant/reviews", Icon: "star", Keywords: []string{"review", "rating", "feedback", "reply"}, Summary: "Read customer reviews and post replies"},
		{Label: "Prescription Vault", Href: "/merchant/prescription-vault", Icon: "file-text", Keywords: []string{"rx", "prescription", "pharmacy", "medicine"}, Summary: "Verify customer prescriptions for pharmacy orders"},
		{Label: "Store Settings", Href: "/merchant/settings", Icon: "settings", Keywords: []string{"setting", "hours", "pause", "busy", "cod", "delivery", "address", "cuisine"}, Summary: "Store hours, pause/busy mode, COD request, and delivery radius"},
		{Label: "Staff & Permissions", Href: "/merchant/staff", Icon: "users", Keywords: []string{"staff", "team", "cashier", "manager", "role"}, Summary: "Invite staff and configure role permissions"},
		{Label: "Analytics", Href: "/merchant/analytics", Icon: "bar-chart-3", Keywords: []string{"analytics", "report", "revenue", "sales", "top"}, Summary: "Revenue trends and top-selling items"},
		{Label: "Merchant Support", Href: "/merchant/support", Icon: "life-buoy", Keywords: []string{"support", "help", "dispute", "ticket", "issue", "problem", "policy", "সাপোর্ট", "সাহায্য", "সমস্যা"}, Summary: "Contact Merchant Support for payout, order, or policy issues"},
	},
	"rider": {
		{Label: "Rider Dashboard", Href: "/rider", Icon: "bike", Keywords: []string{"dashboard", "home", "online", "offline", "active", "delivery", "job"}, Summary: "Go online/offline and manage active deliveries"},
		{Label: "Request Cashout", Href: "/rider/cashout", Icon: "banknote", Keywords: []string{"cashout", "withdraw", "payout", "ক্যাশআউট", "টাকা তোলা"}, Summary: "Request a payout or withdraw your rider wallet balance"},
		{Label: "Earnings & COD", Href: "/rider/earnings", Icon: "wallet", Keywords: []string{"earning", "earnings", "wallet", "cod", "cash", "আয়", "আয়"}, Summary: "View daily earnings and COD cash-in-hand"},
		{Label: "Delivery History", Href: "/rider/history", Icon: "clock", Keywords: []string{"history", "past", "completed", "trip"}, Summary: "Browse completed deliveries and rides"},
		{Label: "AI Demand Heatmap", Href: "/rider/heatmap", Icon: "flame", Keywords: []string{"heatmap", "demand", "busy", "surge", "zone", "hot"}, Summary: "Live high-demand delivery zones near you"},
		{Label: "Rider Profile & Docs", Href: "/rider/profile", Icon: "user", Keywords: []string{"profile", "vehicle", "license", "nid", "document", "bank"}, Summary: "Update vehicle details, documents, and payout account"},
		{Label: "Incidents & Support", Href: "/rider/incidents", Icon: "alert-triangle", Keywords: []string{"incident", "support", "help", "dispute", "issue", "complaint", "penalty", "সাপোর্ট", "সমস্যা", "অভিযোগ"}, Summary: "Report delivery incidents, disputes, or contact Rider Support"},
		{Label: "Emergency SOS", Href: "/rider/sos", Icon: "shield-alert", Keywords: []string{"sos", "emergency", "accident", "danger", "urgent", "জরুরি", "দুর্ঘটনা"}, Summary: "Trigger immediate rider emergency SOS assistance"},
	},
	"customer": {
		{Label: "Home", Href: "/", Icon: "home", Keywords: []string{"home", "discover", "explore"}, Summary: "SuperApp homepage with live offers and stores"},
		{Label: "Food Delivery", Href: "/food", Icon: "utensils", Keywords: []string{"food", "restaurant", "biryani", "burger", "pizza", "dinner", "lunch", "eat"}, Summary: "Browse restaurants and food deals"},
		{Label: "Grocery", Href: "/grocery", Icon: "shopping-basket", Keywords: []string{"grocery", "vegetable", "fruit", "market", "milk", "rice"}, Summary: "Fresh groceries and daily essentials"},
		{Label: "Turbo Mart", Href: "/turbo-mart", Icon: "zap", Keywords: []string{"mart", "turbo", "convenience", "snack", "instant"}, Summary: "Fast convenience store delivery"},
		{Label: "Pharmacy", Href: "/pharmacy", Icon: "pill", Keywords: []string{"pharmacy", "medicine", "rx", "prescription", "health"}, Summary: "Order medicines and upload prescriptions"},
		{Label: "My Orders", Href: "/orders", Icon: "shopping-bag", Keywords: []string{"order", "orders", "track", "status", "reorder", "past"}, Summary: "Track active orders or 1-tap reorder"},
		{Label: "Offers & Voucher Wallet", Href: "/offers", Icon: "tag", Keywords: []string{"offer", "voucher", "coupon", "discount", "mystery", "deal", "promo"}, Summary: "Claim offers and view your Voucher Wallet"},
		{Label: "Cart & Checkout", Href: "/cart", Icon: "shopping-cart", Keywords: []string{"cart", "checkout", "pay", "schedule"}, Summary: "Review cart, apply vouchers, and place order"},
		{Label: "Search", Href: "/search", Icon: "search", Keywords: []string{"search", "find"}, Summary: "Search stores and items across all verticals"},
		{Label: "Reviews", Href: "/reviews", Icon: "star", Keywords: []string{"review", "rate", "rating"}, Summary: "Rate your delivered orders"},
		{Label: "Help & Support", Href: "/support", Icon: "life-buoy", Keywords: []string{"support", "help", "refund", "cancel", "complaint", "missing", "damaged", "wrong item", "সাপোর্ট", "রিফান্ড", "অভিযোগ", "সাহায্য"}, Summary: "Get help with refunds, cancellations, or missing items"},
	},
}

// MatchNavChipsForQuery returns up to 3 verified navigation chips matching the portal and user query.
func MatchNavChipsForQuery(portal, query string) []NavChip {
	entries := copilotRouteRegistry[portal]
	if len(entries) == 0 {
		return nil
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}
	chips := make([]NavChip, 0, 3)
	seen := map[string]bool{}
	for _, e := range entries {
		for _, kw := range e.Keywords {
			if strings.Contains(q, kw) && !seen[e.Href] {
				seen[e.Href] = true
				chips = append(chips, NavChip{Label: e.Label, Href: e.Href, Icon: e.Icon})
				break
			}
		}
		if len(chips) >= 3 {
			break
		}
	}
	return chips
}

// SystemRouteGuide formats the verified route directory for inclusion in the system prompt.
func SystemRouteGuide(portal string) string {
	entries := copilotRouteRegistry[portal]
	if len(entries) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Verified KAZI portal pages (refer to them by label only; NEVER print raw paths in your reply):\n")
	for _, e := range entries {
		fmt.Fprintf(&b, "- %s: %s\n", e.Label, e.Summary)
	}
	return b.String()
}
