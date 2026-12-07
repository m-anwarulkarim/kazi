package calling

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/phone"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

var nonDigitsRe = regexp.MustCompile(`[^0-9]`)

type CallerUserSummary struct {
	ID             uuid.UUID  `json:"id"`
	FullName       string     `json:"full_name"`
	Phone          string     `json:"phone"`
	Email          string     `json:"email"`
	Role           string     `json:"role"`
	AvatarURL      string     `json:"avatar_url"`
	Status         string     `json:"status"`
	IsActive       bool       `json:"is_active"`
	DefaultAddress string     `json:"default_address"`
	CreatedAt      *time.Time `json:"created_at"`
}

type CallerOrderSummary struct {
	ID            uuid.UUID `json:"id"`
	OrderNumber   string    `json:"order_number"`
	Status        string    `json:"status"`
	TotalAmount   int64     `json:"total_amount"`
	Currency      string    `json:"currency"`
	PaymentMethod string    `json:"payment_method"`
	MerchantName  string    `json:"merchant_name"`
	CustomerName  string    `json:"customer_name"`
	CreatedAt     time.Time `json:"created_at"`
}

type CallerCustomerStats struct {
	WalletBalancePaisa  int64                `json:"wallet_balance_paisa"`
	WalletCurrency      string               `json:"wallet_currency"`
	LoyaltyTier         string               `json:"loyalty_tier"`
	LoyaltyAvailablePts int                  `json:"loyalty_available_points"`
	LoyaltyLifetimePts  int                  `json:"loyalty_lifetime_points"`
	TotalOrders         int64                `json:"total_orders"`
	CompletedOrders     int64                `json:"completed_orders"`
	CancelledOrders     int64                `json:"cancelled_orders"`
	TotalSpentPaisa     int64                `json:"total_spent_paisa"`
	ActiveOrders        []CallerOrderSummary `json:"active_orders"`
	RecentOrders        []CallerOrderSummary `json:"recent_orders"`
}

type CallerMerchantSummary struct {
	ID                uuid.UUID            `json:"id"`
	BusinessName      string               `json:"business_name"`
	Slug              string               `json:"slug"`
	BusinessType      string               `json:"business_type"`
	Phone             string               `json:"phone"`
	FullAddress       string               `json:"full_address"`
	LogoURL           string               `json:"logo_url"`
	Status            string               `json:"status"`
	IsBusy            bool                 `json:"is_busy"`
	RatingAvg         float64              `json:"rating_avg"`
	RatingCount       int                  `json:"rating_count"`
	CommissionRate    float64              `json:"commission_rate"`
	TotalOrders       int64                `json:"total_orders"`
	ActiveOrdersCount int64                `json:"active_orders_count"`
	TotalSalesPaisa   int64                `json:"total_sales_paisa"`
	RecentOrders      []CallerOrderSummary `json:"recent_orders"`
}

type CallerDriverSummary struct {
	ID              uuid.UUID `json:"id"`
	Status          string    `json:"status"`
	VehicleType     string    `json:"vehicle_type"`
	VehicleNumber   string    `json:"vehicle_number"`
	RatingAvg       float64   `json:"rating_avg"`
	TotalDeliveries int       `json:"total_deliveries"`
	IsVerified      bool      `json:"is_verified"`
}

type CallerCallLog struct {
	ID          uuid.UUID `json:"id"`
	CallerName  string    `json:"caller_name"`
	CallerPhone string    `json:"caller_phone"`
	Topic       string    `json:"topic"`
	Status      string    `json:"status"`
	DurationSec int       `json:"duration_sec"`
	OrderRef    string    `json:"order_ref"`
	QATag       string    `json:"qa_tag"`
	QANotes     string    `json:"qa_notes"`
	StartedAt   time.Time `json:"started_at"`
}

type CallerLookupResponse struct {
	Found       bool                    `json:"found"`
	Query       string                  `json:"query"`
	MatchedKind string                  `json:"matched_kind"` // customer | merchant | rider | multi | unknown
	User        *CallerUserSummary      `json:"user,omitempty"`
	Customer    *CallerCustomerStats    `json:"customer,omitempty"`
	Merchants   []CallerMerchantSummary `json:"merchants"`
	Driver      *CallerDriverSummary    `json:"driver,omitempty"`
	RecentCalls []CallerCallLog         `json:"recent_calls"`
}

func (h *Handler) LookupCallerProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rawPhone := strings.TrimSpace(r.URL.Query().Get("phone"))
	rawUserID := strings.TrimSpace(r.URL.Query().Get("user_id"))
	rawMerchantID := strings.TrimSpace(r.URL.Query().Get("merchant_id"))

	if rawPhone == "" && rawUserID == "" && rawMerchantID == "" {
		response.Error(w, http.StatusBadRequest, "phone, user_id, or merchant_id is required")
		return
	}

	out := CallerLookupResponse{
		Query:       rawPhone,
		MatchedKind: "unknown",
		Merchants:   []CallerMerchantSummary{},
		RecentCalls: []CallerCallLog{},
	}

	variants := []string{}
	digits := ""
	if rawPhone != "" {
		variants = phone.LookupVariants(rawPhone)
		digits = nonDigitsRe.ReplaceAllString(rawPhone, "")
		if len(digits) > 10 {
			digits = digits[len(digits)-10:]
		}
	}

	var matchedUserID uuid.UUID
	if uid, err := uuid.Parse(rawUserID); err == nil {
		matchedUserID = uid
	}

	// 1. Try finding user directly by user_id or phone variants / trailing digits
	var userRow CallerUserSummary
	if matchedUserID != uuid.Nil {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT id, COALESCE(full_name, '') AS full_name, COALESCE(phone, '') AS phone,
			       COALESCE(email, '') AS email, COALESCE(role, 'customer') AS role,
			       COALESCE(avatar_url, '') AS avatar_url, COALESCE(status, 'active') AS status,
			       COALESCE(is_active, true) AS is_active, created_at
			FROM users WHERE id = ? AND deleted_at IS NULL LIMIT 1`, matchedUserID,
		).Scan(&userRow)
	} else if len(variants) > 0 {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT id, COALESCE(full_name, '') AS full_name, COALESCE(phone, '') AS phone,
			       COALESCE(email, '') AS email, COALESCE(role, 'customer') AS role,
			       COALESCE(avatar_url, '') AS avatar_url, COALESCE(status, 'active') AS status,
			       COALESCE(is_active, true) AS is_active, created_at
			FROM users
			WHERE deleted_at IS NULL AND (phone IN ? OR (? <> '' AND RIGHT(REGEXP_REPLACE(COALESCE(phone, ''), '[^0-9]', '', 'g'), 10) = ?))
			ORDER BY (phone IN ?) DESC, created_at ASC
			LIMIT 1`, variants, digits, digits, variants,
		).Scan(&userRow)
		if userRow.ID != uuid.Nil {
			matchedUserID = userRow.ID
		}
	}

	// 2. Find merchants matching merchant_id, owner user_id, or store phone number
	type merchantBase struct {
		ID             uuid.UUID
		UserID         uuid.UUID
		BusinessName   string
		Slug           string
		BusinessType   string
		Phone          string
		FullAddress    string
		LogoURL        string
		Status         string
		IsBusy         bool
		RatingAvg      float64
		RatingCount    int
		CommissionRate float64
	}
	var mRows []merchantBase
	if mid, err := uuid.Parse(rawMerchantID); err == nil {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT id, user_id, COALESCE(business_name, '') AS business_name, COALESCE(slug, '') AS slug,
			       COALESCE(business_type, 'restaurant') AS business_type, COALESCE(phone, '') AS phone,
			       COALESCE(full_address, '') AS full_address, COALESCE(logo_url, '') AS logo_url,
			       COALESCE(status, 'active') AS status, COALESCE(is_busy, false) AS is_busy,
			       COALESCE(rating_avg, 0)::float8 AS rating_avg, COALESCE(rating_count, 0) AS rating_count,
			       COALESCE(commission_rate, 0)::float8 AS commission_rate
			FROM merchants WHERE id = ? AND deleted_at IS NULL LIMIT 1`, mid,
		).Scan(&mRows)
	} else {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT id, user_id, COALESCE(business_name, '') AS business_name, COALESCE(slug, '') AS slug,
			       COALESCE(business_type, 'restaurant') AS business_type, COALESCE(phone, '') AS phone,
			       COALESCE(full_address, '') AS full_address, COALESCE(logo_url, '') AS logo_url,
			       COALESCE(status, 'active') AS status, COALESCE(is_busy, false) AS is_busy,
			       COALESCE(rating_avg, 0)::float8 AS rating_avg, COALESCE(rating_count, 0) AS rating_count,
			       COALESCE(commission_rate, 0)::float8 AS commission_rate
			FROM merchants
			WHERE deleted_at IS NULL AND (
				(? <> '00000000-0000-0000-0000-000000000000'::uuid AND user_id = ?)
				OR (? <> '' AND (phone IN ? OR RIGHT(REGEXP_REPLACE(COALESCE(phone, ''), '[^0-9]', '', 'g'), 10) = ?))
			)
			ORDER BY created_at DESC LIMIT 5`,
			matchedUserID, matchedUserID, digits, variants, digits,
		).Scan(&mRows)
	}

	// If merchant matched by store phone but user was not found yet, hydrate owner user!
	if userRow.ID == uuid.Nil && len(mRows) > 0 && mRows[0].UserID != uuid.Nil {
		matchedUserID = mRows[0].UserID
		_ = h.db.WithContext(ctx).Raw(`
			SELECT id, COALESCE(full_name, '') AS full_name, COALESCE(phone, '') AS phone,
			       COALESCE(email, '') AS email, COALESCE(role, 'merchant') AS role,
			       COALESCE(avatar_url, '') AS avatar_url, COALESCE(status, 'active') AS status,
			       COALESCE(is_active, true) AS is_active, created_at
			FROM users WHERE id = ? AND deleted_at IS NULL LIMIT 1`, matchedUserID,
		).Scan(&userRow)
	}

	if userRow.ID != uuid.Nil {
		var defAddr string
		_ = h.db.WithContext(ctx).Raw(`
			SELECT COALESCE(full_address, '') FROM user_addresses
			WHERE user_id = ? ORDER BY is_default DESC, created_at DESC LIMIT 1`, userRow.ID,
		).Scan(&defAddr)
		userRow.DefaultAddress = defAddr
		out.User = &userRow
		out.Found = true
		out.Customer = h.loadCallerCustomerStats(ctx, userRow.ID)

		var drv CallerDriverSummary
		_ = h.db.WithContext(ctx).Raw(`
			SELECT id, COALESCE(status, 'offline') AS status, COALESCE(vehicle_type, '') AS vehicle_type,
			       COALESCE(vehicle_number, '') AS vehicle_number, COALESCE(rating_avg, 0)::float8 AS rating_avg,
			       COALESCE(total_deliveries, 0) AS total_deliveries, COALESCE(is_verified, false) AS is_verified
			FROM drivers WHERE user_id = ? LIMIT 1`, userRow.ID,
		).Scan(&drv)
		if drv.ID != uuid.Nil {
			out.Driver = &drv
		}
	}

	// Hydrate merchant summaries
	for _, m := range mRows {
		out.Found = true
		ms := CallerMerchantSummary{
			ID:             m.ID,
			BusinessName:   m.BusinessName,
			Slug:           m.Slug,
			BusinessType:   m.BusinessType,
			Phone:          m.Phone,
			FullAddress:    m.FullAddress,
			LogoURL:        m.LogoURL,
			Status:         m.Status,
			IsBusy:         m.IsBusy,
			RatingAvg:      m.RatingAvg,
			RatingCount:    m.RatingCount,
			CommissionRate: m.CommissionRate,
			RecentOrders:   []CallerOrderSummary{},
		}
		var mAgg struct {
			TotalOrders  int64
			ActiveOrders int64
			TotalSales   int64
		}
		_ = h.db.WithContext(ctx).Raw(`
			SELECT COUNT(*) AS total_orders,
			       COUNT(*) FILTER (WHERE status NOT IN ('delivered','completed','cancelled','refunded')) AS active_orders,
			       COALESCE(SUM(CASE WHEN status IN ('delivered','completed') THEN total_amount ELSE 0 END), 0) AS total_sales
			FROM orders WHERE merchant_id = ?`, m.ID,
		).Scan(&mAgg)
		ms.TotalOrders = mAgg.TotalOrders
		ms.ActiveOrdersCount = mAgg.ActiveOrders
		ms.TotalSalesPaisa = mAgg.TotalSales

		_ = h.db.WithContext(ctx).Raw(`
			SELECT o.id, COALESCE(o.order_number, '') AS order_number, COALESCE(o.status, '') AS status,
			       COALESCE(o.total_amount, 0) AS total_amount, COALESCE(o.currency, 'BDT') AS currency,
			       COALESCE(o.payment_method, '') AS payment_method,
			       COALESCE(u.full_name, 'Customer') AS customer_name, o.created_at
			FROM orders o
			LEFT JOIN users u ON u.id = o.customer_id
			WHERE o.merchant_id = ?
			ORDER BY o.created_at DESC LIMIT 8`, m.ID,
		).Scan(&ms.RecentOrders)
		out.Merchants = append(out.Merchants, ms)
	}

	// 3. Recent call logs for this user / phone
	_ = h.db.WithContext(ctx).Raw(`
		SELECT id, COALESCE(caller_name, '') AS caller_name, COALESCE(caller_phone, '') AS caller_phone,
		       COALESCE(topic, '') AS topic, COALESCE(status, '') AS status,
		       COALESCE(duration_sec, 0) AS duration_sec, COALESCE(order_ref, '') AS order_ref,
		       COALESCE(qa_tag, '') AS qa_tag, COALESCE(qa_notes, '') AS qa_notes, started_at
		FROM call_sessions
		WHERE (? <> '00000000-0000-0000-0000-000000000000'::uuid AND (caller_id = ? OR target_user_id = ?))
		   OR (? <> '' AND (caller_phone IN ? OR RIGHT(REGEXP_REPLACE(COALESCE(caller_phone, ''), '[^0-9]', '', 'g'), 10) = ?))
		ORDER BY started_at DESC LIMIT 10`,
		matchedUserID, matchedUserID, matchedUserID, digits, variants, digits,
	).Scan(&out.RecentCalls)
	if len(out.RecentCalls) > 0 && !out.Found {
		out.Found = true
	}

	// Determine primary matched kind
	hasMerch := len(out.Merchants) > 0
	hasDriver := out.Driver != nil
	if hasMerch && hasDriver {
		out.MatchedKind = "multi"
	} else if hasMerch {
		out.MatchedKind = "merchant"
	} else if hasDriver {
		out.MatchedKind = "rider"
	} else if out.User != nil {
		out.MatchedKind = "customer"
	}

	response.Success(w, http.StatusOK, "Caller profile lookup", out)
}

func (h *Handler) loadCallerCustomerStats(ctx context.Context, userID uuid.UUID) *CallerCustomerStats {
	stats := &CallerCustomerStats{
		WalletCurrency: "BDT",
		LoyaltyTier:    "Bronze",
		ActiveOrders:   []CallerOrderSummary{},
		RecentOrders:   []CallerOrderSummary{},
	}

	var walletRow struct {
		Balance  int64
		Currency string
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT COALESCE(balance, 0) AS balance, COALESCE(currency, 'BDT') AS currency
		FROM wallets WHERE user_id = ? ORDER BY updated_at DESC LIMIT 1`, userID,
	).Scan(&walletRow)
	stats.WalletBalancePaisa = walletRow.Balance
	if walletRow.Currency != "" {
		stats.WalletCurrency = walletRow.Currency
	}

	var loyRow struct {
		TierName  string
		Available int
		Lifetime  int
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT COALESCE(lt.name, 'Bronze') AS tier_name,
		       COALESCE(la.available_points, 0) AS available,
		       COALESCE(la.lifetime_points, 0) AS lifetime
		FROM loyalty_accounts la
		LEFT JOIN loyalty_tiers lt ON lt.id = la.tier_id
		WHERE la.user_id = ? LIMIT 1`, userID,
	).Scan(&loyRow)
	if loyRow.TierName != "" {
		stats.LoyaltyTier = loyRow.TierName
	}
	stats.LoyaltyAvailablePts = loyRow.Available
	stats.LoyaltyLifetimePts = loyRow.Lifetime

	var ordAgg struct {
		TotalOrders     int64
		CompletedOrders int64
		CancelledOrders int64
		TotalSpent      int64
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) AS total_orders,
		       COUNT(*) FILTER (WHERE status IN ('delivered','completed')) AS completed_orders,
		       COUNT(*) FILTER (WHERE status IN ('cancelled','refunded')) AS cancelled_orders,
		       COALESCE(SUM(CASE WHEN status IN ('delivered','completed') THEN total_amount ELSE 0 END), 0) AS total_spent
		FROM orders WHERE customer_id = ?`, userID,
	).Scan(&ordAgg)
	stats.TotalOrders = ordAgg.TotalOrders
	stats.CompletedOrders = ordAgg.CompletedOrders
	stats.CancelledOrders = ordAgg.CancelledOrders
	stats.TotalSpentPaisa = ordAgg.TotalSpent

	_ = h.db.WithContext(ctx).Raw(`
		SELECT o.id, COALESCE(o.order_number, '') AS order_number, COALESCE(o.status, '') AS status,
		       COALESCE(o.total_amount, 0) AS total_amount, COALESCE(o.currency, 'BDT') AS currency,
		       COALESCE(o.payment_method, '') AS payment_method,
		       COALESCE(m.business_name, 'Store') AS merchant_name, o.created_at
		FROM orders o
		LEFT JOIN merchants m ON m.id = o.merchant_id
		WHERE o.customer_id = ? AND o.status NOT IN ('delivered','completed','cancelled','refunded')
		ORDER BY o.created_at DESC LIMIT 5`, userID,
	).Scan(&stats.ActiveOrders)

	_ = h.db.WithContext(ctx).Raw(`
		SELECT o.id, COALESCE(o.order_number, '') AS order_number, COALESCE(o.status, '') AS status,
		       COALESCE(o.total_amount, 0) AS total_amount, COALESCE(o.currency, 'BDT') AS currency,
		       COALESCE(o.payment_method, '') AS payment_method,
		       COALESCE(m.business_name, 'Store') AS merchant_name, o.created_at
		FROM orders o
		LEFT JOIN merchants m ON m.id = o.merchant_id
		WHERE o.customer_id = ?
		ORDER BY o.created_at DESC LIMIT 10`, userID,
	).Scan(&stats.RecentOrders)

	return stats
}
