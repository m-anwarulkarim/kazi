package admin

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"gorm.io/gorm"
)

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
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	last7Start := now.AddDate(0, 0, -7)
	prev7Start := now.AddDate(0, 0, -14)

	orderBase := func() *gorm.DB {
		tx := r.db.WithContext(ctx).Table("orders")
		if scope.CountryID != nil {
			tx = tx.Joins("LEFT JOIN merchants m ON m.id = orders.merchant_id").
				Where("COALESCE(orders.country_id, m.country_id) = ?", *scope.CountryID)
		}
		return tx
	}

	var totalRevPaisa, revLast7, revPrev7 int64
	orderBase().
		Where("orders.status NOT IN ('cancelled', 'refunded')").
		Select("COALESCE(SUM(orders.total_amount), 0)").
		Scan(&totalRevPaisa)
	orderBase().
		Where("orders.status NOT IN ('cancelled', 'refunded') AND orders.created_at >= ?", last7Start).
		Select("COALESCE(SUM(orders.total_amount), 0)").
		Scan(&revLast7)
	orderBase().
		Where("orders.status NOT IN ('cancelled', 'refunded') AND orders.created_at >= ? AND orders.created_at < ?", prev7Start, last7Start).
		Select("COALESCE(SUM(orders.total_amount), 0)").
		Scan(&revPrev7)

	totalRev := FromPaisa(totalRevPaisa)
	revChangeText, revPositive := formatPctChange(float64(revLast7), float64(revPrev7))
	resp.TotalRevenue = MetricStat{
		Value:      fmt.Sprintf("%s %.0f", currCode, totalRev),
		Label:      "Total Sales (GMV)",
		ChangeText: revChangeText,
		IsPositive: revPositive,
		RawNumber:  totalRev,
	}

	// Real platform earnings from the finance journal (commission + fees - subsidies - promos),
	// plus the commission ledger for orders that pre-date the journal. No flat-rate estimate.
	nowUTC := time.Now().UTC()
	var commissionPaisa, commLast7, commPrev7 int64
	if scope.CountryID != nil {
		commissionPaisa, _ = r.platformEarningsForCountry(ctx, *scope.CountryID, time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), nowUTC)
		commLast7, _ = r.platformEarningsForCountry(ctx, *scope.CountryID, last7Start, nowUTC)
		commPrev7, _ = r.platformEarningsForCountry(ctx, *scope.CountryID, prev7Start, last7Start.AddDate(0, 0, -1))
	} else {
		commissionPaisa, _ = finance.PlatformEarnings(ctx, r.db, time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), nowUTC)
		commLast7, _ = finance.PlatformEarnings(ctx, r.db, last7Start, nowUTC)
		commPrev7, _ = finance.PlatformEarnings(ctx, r.db, prev7Start, last7Start.AddDate(0, 0, -1))
	}

	commission := FromPaisa(commissionPaisa)
	commChangeText, commPositive := formatPctChange(float64(commLast7), float64(commPrev7))
	resp.PlatformCommission = MetricStat{
		Value:      fmt.Sprintf("%s %.0f", currCode, commission),
		Label:      "Platform Commission",
		ChangeText: commChangeText,
		IsPositive: commPositive,
		RawNumber:  commission,
	}

	merchantBase := func() *gorm.DB {
		tx := r.db.WithContext(ctx).Model(&models.Merchant{})
		if scope.CountryID != nil {
			tx = tx.Where("country_id = ?", *scope.CountryID)
		}
		return tx
	}
	var storeCount, newStoresLast7 int64
	merchantBase().
		Where("status = 'active'").
		Count(&storeCount)
	merchantBase().
		Where("status = 'active' AND created_at >= ?", last7Start).
		Count(&newStoresLast7)

	storeChange := fmt.Sprintf("+%d (7d)", newStoresLast7)
	resp.ActiveStores = MetricStat{
		Value:      fmt.Sprintf("%d", storeCount),
		Label:      "Active Merchants",
		ChangeText: storeChange,
		IsPositive: true,
		RawNumber:  float64(storeCount),
	}

	driverBase := func() *gorm.DB {
		tx := r.db.WithContext(ctx).Model(&models.Driver{})
		if scope.CountryID != nil {
			tx = tx.Where("country_id = ?", *scope.CountryID)
		}
		return tx
	}
	var activeDriverCount, totalVerifiedDrivers int64
	driverBase().
		Where("status IN ('online', 'busy')").
		Count(&activeDriverCount)
	driverBase().
		Where("is_verified = true").
		Count(&totalVerifiedDrivers)

	resp.OnlineDrivers = MetricStat{
		Value:      fmt.Sprintf("%d", activeDriverCount),
		Label:      "Online Riders",
		ChangeText: fmt.Sprintf("%d/%d", activeDriverCount, totalVerifiedDrivers),
		IsPositive: activeDriverCount > 0,
		RawNumber:  float64(activeDriverCount),
	}
	resp.OnlineRiders = resp.OnlineDrivers

	consignmentBase := func() *gorm.DB {
		tx := r.db.WithContext(ctx).Table("courier_consignments")
		if scope.CountryID != nil {
			tx = tx.Joins("JOIN orders o ON o.id = courier_consignments.order_id").
				Joins("LEFT JOIN merchants m ON m.id = o.merchant_id").
				Where("COALESCE(o.country_id, m.country_id) = ?", *scope.CountryID)
		}
		return tx
	}

	var todayBookings, inTransit, deliveredToday int64
	var netCODPaisa, deliveredChargesPaisa int64

	consignmentBase().
		Where("courier_consignments.created_at >= ?", todayStart).Count(&todayBookings)
	consignmentBase().
		Where("courier_consignments.courier_status IN ('in_transit', 'picked_up', 'placed')").Count(&inTransit)
	consignmentBase().
		Where("courier_consignments.courier_status = 'delivered' AND courier_consignments.updated_at >= ?", todayStart).Count(&deliveredToday)
	consignmentBase().
		Where("courier_consignments.courier_status = 'delivered'").
		Select("COALESCE(SUM(courier_consignments.cod_amount), 0), COALESCE(SUM(courier_consignments.courier_charge), 0)").
		Row().Scan(&netCODPaisa, &deliveredChargesPaisa)

	availableBalPaisa := netCODPaisa - deliveredChargesPaisa
	if availableBalPaisa < 0 {
		availableBalPaisa = 0
	}

	lastSyncedAt, _ := r.GetSetting(ctx, "courier:last_synced_at")
	if lastSyncedAt == "" {
		var latestConsignment CourierConsignment
		if err := consignmentBase().Select("courier_consignments.*").Order("courier_consignments.updated_at DESC").First(&latestConsignment).Error; err == nil {
			lastSyncedAt = latestConsignment.UpdatedAt.In(loc).Format("03:04 PM, 02 Jan")
		}
	}

	sfKey, _ := r.GetSetting(ctx, "courier:steadfast:api_key")
	sfSecret, _ := r.GetSetting(ctx, "courier:steadfast:secret_key")
	sfLive := isRealCredential(sfKey) && isRealCredential(sfSecret)
	pEnabledRaw, _ := r.GetSetting(ctx, "courier-partners.pathao_enabled")
	pClientRaw, _ := r.GetSetting(ctx, "courier-partners.pathao_client_id")
	pSecretRaw, _ := r.GetSetting(ctx, "courier-partners.pathao_client_secret")
	pLive := parseJSONBoolSetting(pEnabledRaw) && isRealCredential(parseJSONStringSetting(pClientRaw)) && isRealCredential(parseJSONStringSetting(pSecretRaw))
	rEnabledRaw, _ := r.GetSetting(ctx, "courier-partners.redx_enabled")
	rTokenRaw, _ := r.GetSetting(ctx, "courier-partners.redx_api_token")
	rSandboxRaw, _ := r.GetSetting(ctx, "courier-partners.redx_sandbox")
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
		TodayBookings:   todayBookings,
		InTransit:       inTransit,
		DeliveredToday:  deliveredToday,
		NetCODAmount:    FromPaisa(netCODPaisa),
		LastSyncedAt:    lastSyncedAt,
		APIConnected:    courierAPIConnected,
		Mode:            courierMode,
		ActiveProviders: activeProviders,
	}

	var trend []DailySalesPoint
	for i := 6; i >= 0; i-- {
		targetDate := todayStart.AddDate(0, 0, -i)
		start := targetDate
		end := start.AddDate(0, 0, 1)

		var daySalesPaisa int64
		var dayOrders int64
		orderBase().
			Where("orders.created_at >= ? AND orders.created_at < ? AND orders.status NOT IN ('cancelled', 'refunded')", start, end).
			Select("COALESCE(SUM(orders.total_amount), 0) as day_sales, COUNT(*) as day_orders").
			Row().Scan(&daySalesPaisa, &dayOrders)

		trend = append(trend, DailySalesPoint{
			Date:   targetDate.Format("02 Jan"),
			Day:    targetDate.Format("Mon"),
			Sales:  FromPaisa(daySalesPaisa),
			Orders: dayOrders,
		})
	}
	resp.SalesTrend = trend

	type statusDef struct {
		Status string
		Color  string
		Where  string
	}
	statuses := []statusDef{
		{"pending", "#3B82F6", "orders.status IN ('pending', 'confirmed')"},
		{"preparing", "#8B5CF6", "orders.status = 'preparing'"},
		{"ready", "#F59E0B", "orders.status = 'ready'"},
		{"on_the_way", "#06B6D4", "orders.status IN ('picked_up', 'on_the_way', 'assigned')"},
		{"delivered", "#10B981", "orders.status = 'delivered'"},
		{"cancelled", "#EF4444", "orders.status IN ('cancelled', 'refunded')"},
	}

	for _, s := range statuses {
		var cnt int64
		orderBase().Where(s.Where).Count(&cnt)
		resp.StatusBreakdown = append(resp.StatusBreakdown, StatusCount{
			Status: s.Status,
			Count:  cnt,
			Color:  s.Color,
		})
	}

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
	if err == nil {
		resp.RecentOrders = orders
	}

	return resp, nil
}
