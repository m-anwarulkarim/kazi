package admin

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"gorm.io/gorm"
)

const liveOrderStatuses = "orders.status NOT IN ('cancelled', 'refunded')"

func formatPctChange(current, previous float64) (string, bool) {
	if previous <= 0 {
		if current <= 0 {
			return "0%", true
		}
		return "+100%", true
	}
	pct := ((current - previous) / previous) * 100.0
	if pct >= 0 {
		return fmt.Sprintf("+%.1f%%", pct), true
	}
	return fmt.Sprintf("%.1f%%", pct), false
}

func resolveRangeBounds(rangeFilter string) (time.Time, time.Time) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	switch strings.ToLower(strings.TrimSpace(rangeFilter)) {
	case "today":
		return todayStart, now.Add(time.Minute)
	case "yesterday":
		return todayStart.AddDate(0, 0, -1), todayStart
	case "7days", "7d":
		return todayStart.AddDate(0, 0, -6), now.Add(time.Minute)
	case "30days", "30d":
		return todayStart.AddDate(0, 0, -29), now.Add(time.Minute)
	case "this_month", "month":
		return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()), now.Add(time.Minute)
	default:
		return todayStart, now.Add(time.Minute)
	}
}

func (r *adminRepo) platformEarningsForCountry(ctx context.Context, countryID uuid.UUID, from, to time.Time) (int64, error) {
	fromUTC := from.UTC()
	toUTC := to.UTC()
	lo := time.Date(fromUTC.Year(), fromUTC.Month(), fromUTC.Day(), 0, 0, 0, 0, time.UTC)
	hi := time.Date(toUTC.Year(), toUTC.Month(), toUTC.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1)

	var journal, legacy int64
	if err := r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(CASE
			WHEN fl.account IN ('platform_revenue_commission','platform_revenue_fees','platform_revenue_payout_fees')
			     THEN (CASE WHEN fl.direction = 'C' THEN fl.amount ELSE -fl.amount END)
			WHEN fl.account IN ('platform_subsidy','platform_promo_expense')
			     THEN (CASE WHEN fl.direction = 'D' THEN -fl.amount ELSE fl.amount END)
			ELSE 0 END), 0)::bigint
		FROM fin_journal_lines fl
		JOIN orders o ON o.id = fl.order_id
		LEFT JOIN merchants m ON m.id = o.merchant_id
		WHERE fl.period_date >= ? AND fl.period_date < ?
		  AND COALESCE(o.country_id, m.country_id) = ?`,
		lo, hi, countryID).Scan(&journal).Error; err != nil {
		return 0, err
	}
	if err := r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(l.commission_amt), 0)::bigint
		FROM merchant_commission_ledger l
		JOIN orders o ON o.id = l.order_id
		LEFT JOIN merchants m ON m.id = o.merchant_id
		WHERE l.created_at >= ? AND l.created_at < ?
		  AND COALESCE(o.country_id, m.country_id) = ?
		  AND NOT EXISTS (SELECT 1 FROM fin_journal_entries e WHERE e.idempotency_key = 'order_settle:' || l.order_id::text)`,
		lo, hi, countryID).Scan(&legacy).Error; err != nil {
		return 0, err
	}
	return journal + legacy, nil
}

// overviewWindow carries the time anchors shared by every dashboard section.
type overviewWindow struct {
	loc        *time.Location
	currCode   string
	todayStart time.Time
	last7Start time.Time
	prev7Start time.Time
}

// runParallel runs independent dashboard sections concurrently. A panic in one section is logged
// and isolated so it cannot take the API process down from a goroutine the router does not guard.
func runParallel(label string, fns ...func()) {
	var wg sync.WaitGroup
	for i, fn := range fns {
		wg.Add(1)
		go func(i int, fn func()) {
			defer wg.Done()
			defer func() {
				if rec := recover(); rec != nil {
					log.Printf("admin %s: task %d panicked: %v", label, i, rec)
				}
			}()
			fn()
		}(i, fn)
	}
	wg.Wait()
}

// logAdminErr records a failed dashboard query that is deliberately non-fatal (the widget degrades
// to zero instead of failing the whole page) so the failure is still visible in server logs.
func logAdminErr(section string, err error) {
	if err != nil {
		log.Printf("admin: %s failed: %v", section, err)
	}
}

// GetOverviewData builds the dashboard overview. Every section reads its own tables and writes only
// its own response fields, so they run concurrently, each folding what used to be many round trips
// into a single aggregate query.
func (r *adminRepo) GetOverviewData(ctx context.Context, scope OverviewScope) (*AdminOverviewResponse, error) {
	currCode := strings.ToUpper(strings.TrimSpace(scope.CurrencyCode))
	if currCode == "" {
		currCode = "USD"
	}
	tzName := strings.TrimSpace(scope.Timezone)
	if tzName == "" {
		tzName = "UTC"
	}
	loc, err := time.LoadLocation(tzName)
	if err != nil || loc == nil {
		loc = time.UTC
		tzName = "UTC"
	}

	resp := &AdminOverviewResponse{
		CurrencyCode:   currCode,
		CurrencySymbol: scope.CurrencySymbol,
		Timezone:       tzName,
	}

	now := time.Now().In(loc)
	w := overviewWindow{
		loc:        loc,
		currCode:   currCode,
		todayStart: time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc),
		last7Start: now.AddDate(0, 0, -7),
		prev7Start: now.AddDate(0, 0, -14),
	}

	runParallel("overview",
		func() { r.overviewRevenue(ctx, scope, w, resp) },
		func() { r.overviewCommission(ctx, scope, w, resp) },
		func() { r.overviewCounts(ctx, scope, w, resp) },
		func() { r.overviewCourier(ctx, scope, w, resp) },
		func() { r.overviewSalesTrend(ctx, scope, w, resp) },
		func() { r.overviewStatusBreakdown(ctx, scope, resp) },
		func() { r.overviewRecentOrders(ctx, scope, resp) },
	)
	return resp, nil
}

func (r *adminRepo) overviewOrders(ctx context.Context, scope OverviewScope) *gorm.DB {
	tx := r.db.WithContext(ctx).Table("orders")
	if scope.CountryID != nil {
		tx = tx.Joins("LEFT JOIN merchants m ON m.id = orders.merchant_id").
			Where("COALESCE(orders.country_id, m.country_id) = ?", *scope.CountryID)
	}
	return tx
}

func (r *adminRepo) overviewConsignments(ctx context.Context, scope OverviewScope) *gorm.DB {
	tx := r.db.WithContext(ctx).Table("courier_consignments")
	if scope.CountryID != nil {
		tx = tx.Joins("JOIN orders o ON o.id = courier_consignments.order_id").
			Joins("LEFT JOIN merchants m ON m.id = o.merchant_id").
			Where("COALESCE(o.country_id, m.country_id) = ?", *scope.CountryID)
	}
	return tx
}

func (r *adminRepo) overviewRevenue(ctx context.Context, scope OverviewScope, w overviewWindow, resp *AdminOverviewResponse) {
	var agg struct {
		Total int64 `gorm:"column:total"`
		Last7 int64 `gorm:"column:last7"`
		Prev7 int64 `gorm:"column:prev7"`
	}
	logAdminErr("revenue", r.overviewOrders(ctx, scope).
		Where(liveOrderStatuses).
		Select(`COALESCE(SUM(orders.total_amount), 0) AS total,
			COALESCE(SUM(orders.total_amount) FILTER (WHERE orders.created_at >= ?), 0) AS last7,
			COALESCE(SUM(orders.total_amount) FILTER (WHERE orders.created_at >= ? AND orders.created_at < ?), 0) AS prev7`,
			w.last7Start, w.prev7Start, w.last7Start).
		Scan(&agg).Error)

	totalRev := FromPaisa(agg.Total)
	changeText, positive := formatPctChange(float64(agg.Last7), float64(agg.Prev7))
	resp.TotalRevenue = MetricStat{
		Value:      fmt.Sprintf("%s %.0f", w.currCode, totalRev),
		Label:      "Total Sales (GMV)",
		ChangeText: changeText,
		IsPositive: positive,
		RawNumber:  totalRev,
	}
}

// overviewCommission reports real platform earnings from the finance journal (commission + fees -
// subsidies - promos) plus the commission ledger for orders that pre-date the journal.
func (r *adminRepo) overviewCommission(ctx context.Context, scope OverviewScope, w overviewWindow, resp *AdminOverviewResponse) {
	nowUTC := time.Now().UTC()
	epoch := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	earnings := func(from, to time.Time) int64 {
		var (
			v   int64
			err error
		)
		if scope.CountryID != nil {
			v, err = r.platformEarningsForCountry(ctx, *scope.CountryID, from, to)
		} else {
			v, err = finance.PlatformEarnings(ctx, r.db, from, to)
		}
		logAdminErr("commission", err)
		return v
	}

	var allTime, last7, prev7 int64
	runParallel("overview commission",
		func() { allTime = earnings(epoch, nowUTC) },
		func() { last7 = earnings(w.last7Start, nowUTC) },
		func() { prev7 = earnings(w.prev7Start, w.last7Start.AddDate(0, 0, -1)) },
	)

	commission := FromPaisa(allTime)
	changeText, positive := formatPctChange(float64(last7), float64(prev7))
	resp.PlatformCommission = MetricStat{
		Value:      fmt.Sprintf("%s %.0f", w.currCode, commission),
		Label:      "Platform Commission",
		ChangeText: changeText,
		IsPositive: positive,
		RawNumber:  commission,
	}
}

func (r *adminRepo) overviewCounts(ctx context.Context, scope OverviewScope, w overviewWindow, resp *AdminOverviewResponse) {
	var stores struct {
		Active int64 `gorm:"column:active"`
		New7   int64 `gorm:"column:new7"`
	}
	var riders struct {
		Active   int64 `gorm:"column:active"`
		Verified int64 `gorm:"column:verified"`
	}

	runParallel("overview counts",
		func() {
			tx := r.db.WithContext(ctx).Model(&models.Merchant{})
			if scope.CountryID != nil {
				tx = tx.Where("country_id = ?", *scope.CountryID)
			}
			logAdminErr("merchant counts", tx.Select(
				`COUNT(*) FILTER (WHERE status = 'active') AS active,
				 COUNT(*) FILTER (WHERE status = 'active' AND created_at >= ?) AS new7`, w.last7Start,
			).Scan(&stores).Error)
		},
		func() {
			tx := r.db.WithContext(ctx).Model(&models.Driver{})
			if scope.CountryID != nil {
				tx = tx.Where("country_id = ?", *scope.CountryID)
			}
			logAdminErr("driver counts", tx.Select(
				`COUNT(*) FILTER (WHERE status IN ('online', 'busy')) AS active,
				 COUNT(*) FILTER (WHERE is_verified = true) AS verified`,
			).Scan(&riders).Error)
		},
	)

	resp.ActiveStores = MetricStat{
		Value:      fmt.Sprintf("%d", stores.Active),
		Label:      "Active Merchants",
		ChangeText: fmt.Sprintf("+%d (7d)", stores.New7),
		IsPositive: true,
		RawNumber:  float64(stores.Active),
	}
	resp.OnlineDrivers = MetricStat{
		Value:      fmt.Sprintf("%d", riders.Active),
		Label:      "Online Riders",
		ChangeText: fmt.Sprintf("%d/%d", riders.Active, riders.Verified),
		IsPositive: riders.Active > 0,
		RawNumber:  float64(riders.Active),
	}
	resp.OnlineRiders = resp.OnlineDrivers
}

var courierSettingKeys = []string{
	"courier:last_synced_at",
	"courier:steadfast:api_key",
	"courier:steadfast:secret_key",
	"courier-partners.pathao_enabled",
	"courier-partners.pathao_client_id",
	"courier-partners.pathao_client_secret",
	"courier-partners.redx_enabled",
	"courier-partners.redx_api_token",
	"courier-partners.redx_sandbox",
}

// getSettings loads several system_settings rows in one query; missing keys read as "".
func (r *adminRepo) getSettings(ctx context.Context, keys ...string) map[string]string {
	out := make(map[string]string, len(keys))
	var rows []SystemSetting
	if err := r.db.WithContext(ctx).Where("key IN ?", keys).Find(&rows).Error; err != nil {
		logAdminErr("settings", err)
		return out
	}
	for _, row := range rows {
		out[row.Key] = row.Value
	}
	return out
}

func (r *adminRepo) overviewCourier(ctx context.Context, scope OverviewScope, w overviewWindow, resp *AdminOverviewResponse) {
	var agg struct {
		TodayBookings  int64 `gorm:"column:today_bookings"`
		InTransit      int64 `gorm:"column:in_transit"`
		DeliveredToday int64 `gorm:"column:delivered_today"`
		NetCOD         int64 `gorm:"column:net_cod"`
		Charges        int64 `gorm:"column:charges"`
	}
	var settings map[string]string

	runParallel("overview courier",
		func() {
			logAdminErr("courier aggregates", r.overviewConsignments(ctx, scope).Select(`
				COUNT(*) FILTER (WHERE courier_consignments.created_at >= ?) AS today_bookings,
				COUNT(*) FILTER (WHERE courier_consignments.courier_status IN ('in_transit', 'picked_up', 'placed')) AS in_transit,
				COUNT(*) FILTER (WHERE courier_consignments.courier_status = 'delivered' AND courier_consignments.updated_at >= ?) AS delivered_today,
				COALESCE(SUM(courier_consignments.cod_amount) FILTER (WHERE courier_consignments.courier_status = 'delivered'), 0) AS net_cod,
				COALESCE(SUM(courier_consignments.courier_charge) FILTER (WHERE courier_consignments.courier_status = 'delivered'), 0) AS charges`,
				w.todayStart, w.todayStart).Scan(&agg).Error)
		},
		func() { settings = r.getSettings(ctx, courierSettingKeys...) },
	)

	availableBalPaisa := agg.NetCOD - agg.Charges
	if availableBalPaisa < 0 {
		availableBalPaisa = 0
	}

	lastSyncedAt := settings["courier:last_synced_at"]
	if lastSyncedAt == "" {
		var latest CourierConsignment
		if err := r.overviewConsignments(ctx, scope).Select("courier_consignments.*").
			Order("courier_consignments.updated_at DESC").First(&latest).Error; err == nil {
			lastSyncedAt = latest.UpdatedAt.In(w.loc).Format("03:04 PM, 02 Jan")
		}
	}

	sfKey := settings["courier:steadfast:api_key"]
	sfSecret := settings["courier:steadfast:secret_key"]
	sfLive := isRealCredential(sfKey) && isRealCredential(sfSecret)
	pEnabledRaw := settings["courier-partners.pathao_enabled"]
	pClientRaw := settings["courier-partners.pathao_client_id"]
	pSecretRaw := settings["courier-partners.pathao_client_secret"]
	pLive := parseJSONBoolSetting(pEnabledRaw) && isRealCredential(parseJSONStringSetting(pClientRaw)) && isRealCredential(parseJSONStringSetting(pSecretRaw))
	rEnabledRaw := settings["courier-partners.redx_enabled"]
	rTokenRaw := settings["courier-partners.redx_api_token"]
	rSandboxRaw := settings["courier-partners.redx_sandbox"]
	rLive := parseJSONBoolSetting(rEnabledRaw) && !parseJSONBoolSetting(rSandboxRaw) && isRealCredential(parseJSONStringSetting(rTokenRaw))

	activeProviders := []string{"Steadfast"}
	if parseJSONBoolSetting(pEnabledRaw) {
		activeProviders = append(activeProviders, "Pathao")
	}
	if parseJSONBoolSetting(rEnabledRaw) {
		activeProviders = append(activeProviders, "RedX")
	}
	courierAPIConnected := sfLive || pLive || rLive
	courierMode := "sandbox"
	if courierAPIConnected {
		courierMode = "live"
	} else if strings.TrimSpace(sfKey) == "" && strings.TrimSpace(sfSecret) == "" && !parseJSONBoolSetting(pEnabledRaw) && !parseJSONBoolSetting(rEnabledRaw) {
		courierMode = "not_configured"
	}
	providerTitle := "Steadfast 3PL Logistics"
	if len(activeProviders) > 1 {
		providerTitle = strings.Join(activeProviders, " • ") + " 3PL"
	}

	resp.CourierBanner = CourierBannerData{
		Provider:        providerTitle,
		AvailableBal:    FromPaisa(availableBalPaisa),
		TodayBookings:   agg.TodayBookings,
		InTransit:       agg.InTransit,
		DeliveredToday:  agg.DeliveredToday,
		NetCODAmount:    FromPaisa(agg.NetCOD),
		LastSyncedAt:    lastSyncedAt,
		APIConnected:    courierAPIConnected,
		Mode:            courierMode,
		ActiveProviders: activeProviders,
	}
}

// overviewSalesTrend returns the last 7 local days in one scan bounded to that window,
// instead of one query per day.
func (r *adminRepo) overviewSalesTrend(ctx context.Context, scope OverviewScope, w overviewWindow, resp *AdminOverviewResponse) {
	const days = 7
	dates := make([]time.Time, 0, days)
	cols := make([]string, 0, days)
	args := make([]any, 0, days*4)
	for i := days - 1; i >= 0; i-- {
		start := w.todayStart.AddDate(0, 0, -i)
		end := start.AddDate(0, 0, 1)
		dates = append(dates, start)
		cols = append(cols, `COALESCE(SUM(orders.total_amount) FILTER (WHERE orders.created_at >= ? AND orders.created_at < ?), 0),
			COUNT(*) FILTER (WHERE orders.created_at >= ? AND orders.created_at < ?)`)
		args = append(args, start, end, start, end)
	}

	sales := make([]int64, days)
	orders := make([]int64, days)
	dests := make([]any, 0, days*2)
	for i := 0; i < days; i++ {
		dests = append(dests, &sales[i], &orders[i])
	}

	row := r.overviewOrders(ctx, scope).
		Where(liveOrderStatuses+" AND orders.created_at >= ?", dates[0]).
		Select(strings.Join(cols, ", "), args...).
		Row()
	logAdminErr("sales trend", row.Scan(dests...))

	trend := make([]DailySalesPoint, 0, days)
	for i, d := range dates {
		trend = append(trend, DailySalesPoint{
			Date:   d.Format("02 Jan"),
			Day:    d.Format("Mon"),
			Sales:  FromPaisa(sales[i]),
			Orders: orders[i],
		})
	}
	resp.SalesTrend = trend
}

func (r *adminRepo) overviewStatusBreakdown(ctx context.Context, scope OverviewScope, resp *AdminOverviewResponse) {
	var rows []struct {
		Status string `gorm:"column:status"`
		Cnt    int64  `gorm:"column:cnt"`
	}
	logAdminErr("status breakdown", r.overviewOrders(ctx, scope).
		Select("orders.status AS status, COUNT(*) AS cnt").
		Group("orders.status").
		Scan(&rows).Error)

	byStatus := make(map[string]int64, len(rows))
	for _, row := range rows {
		byStatus[row.Status] = row.Cnt
	}

	groups := []struct {
		name     string
		color    string
		statuses []string
	}{
		{"pending", "#3B82F6", []string{"pending", "confirmed"}},
		{"preparing", "#8B5CF6", []string{"preparing"}},
		{"ready", "#F59E0B", []string{"ready"}},
		{"on_the_way", "#06B6D4", []string{"picked_up", "on_the_way", "assigned"}},
		{"delivered", "#10B981", []string{"delivered"}},
		{"cancelled", "#EF4444", []string{"cancelled", "refunded"}},
	}
	breakdown := make([]StatusCount, 0, len(groups))
	for _, g := range groups {
		var total int64
		for _, s := range g.statuses {
			total += byStatus[s]
		}
		breakdown = append(breakdown, StatusCount{Status: g.name, Count: total, Color: g.color})
	}
	resp.StatusBreakdown = breakdown
}

func (r *adminRepo) overviewRecentOrders(ctx context.Context, scope OverviewScope, resp *AdminOverviewResponse) {
	baseTx := r.db.WithContext(ctx).Table("orders").
		Joins("JOIN users ON users.id = orders.user_id").
		Joins("LEFT JOIN merchants ON merchants.id = orders.merchant_id").
		Joins("LEFT JOIN drivers ON drivers.id = orders.driver_id").
		Joins("LEFT JOIN users du ON du.id = drivers.user_id")
	if scope.CountryID != nil {
		baseTx = baseTx.Where("COALESCE(orders.country_id, merchants.country_id) = ?", *scope.CountryID)
	}
	baseTx = baseTx.Order("orders.created_at DESC").Limit(10)
	orders, err := r.fetchOrderItemsWithDetails(ctx, baseTx)
	logAdminErr("recent orders", err)
	if err == nil {
		resp.RecentOrders = orders
	}
}
