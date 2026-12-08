package admin

import (
	"context"
	"fmt"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"strings"
	"time"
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

func (r *adminRepo) GetOverviewData(ctx context.Context) (*AdminOverviewResponse, error) {
	resp := &AdminOverviewResponse{}
	now := time.Now()
	last7Start := now.AddDate(0, 0, -7)
	prev7Start := now.AddDate(0, 0, -14)

	var totalRevPaisa, revLast7, revPrev7 int64
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("status NOT IN ('cancelled', 'refunded')").
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&totalRevPaisa)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("status NOT IN ('cancelled', 'refunded') AND created_at >= ?", last7Start).
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&revLast7)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("status NOT IN ('cancelled', 'refunded') AND created_at >= ? AND created_at < ?", prev7Start, last7Start).
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&revPrev7)

	totalRev := FromPaisa(totalRevPaisa)
	revChangeText, revPositive := formatPctChange(float64(revLast7), float64(revPrev7))
	resp.TotalRevenue = MetricStat{
		Value:      fmt.Sprintf("BDT %.0f", totalRev),
		Label:      "Total Sales (GMV)",
		ChangeText: revChangeText,
		IsPositive: revPositive,
		RawNumber:  totalRev,
	}

	// Real platform earnings from the finance journal (commission + fees - subsidies - promos),
	// plus the commission ledger for orders that pre-date the journal. No flat-rate estimate.
	nowUTC := time.Now().UTC()
	commissionPaisa, _ := finance.PlatformEarnings(ctx, r.db, time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), nowUTC)
	commLast7, _ := finance.PlatformEarnings(ctx, r.db, last7Start, nowUTC)
	commPrev7, _ := finance.PlatformEarnings(ctx, r.db, prev7Start, last7Start.AddDate(0, 0, -1))

	commission := FromPaisa(commissionPaisa)
	commChangeText, commPositive := formatPctChange(float64(commLast7), float64(commPrev7))
	resp.PlatformCommission = MetricStat{
		Value:      fmt.Sprintf("BDT %.0f", commission),
		Label:      "Platform Commission",
		ChangeText: commChangeText,
		IsPositive: commPositive,
		RawNumber:  commission,
	}

	var storeCount, newStoresLast7 int64
	r.db.WithContext(ctx).Model(&models.Merchant{}).
		Where("status = 'active'").
		Count(&storeCount)
	r.db.WithContext(ctx).Model(&models.Merchant{}).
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

	var activeDriverCount, totalVerifiedDrivers int64
	r.db.WithContext(ctx).Model(&models.Driver{}).
		Where("status IN ('online', 'busy')").
		Count(&activeDriverCount)
	r.db.WithContext(ctx).Model(&models.Driver{}).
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

	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var todayBookings, inTransit, deliveredToday int64
	var netCODPaisa, deliveredChargesPaisa int64

	r.db.WithContext(ctx).Model(&CourierConsignment{}).
		Where("created_at >= ?", todayStart).Count(&todayBookings)
	r.db.WithContext(ctx).Model(&CourierConsignment{}).
		Where("courier_status IN ('in_transit', 'picked_up', 'placed')").Count(&inTransit)
	r.db.WithContext(ctx).Model(&CourierConsignment{}).
		Where("courier_status = 'delivered' AND updated_at >= ?", todayStart).Count(&deliveredToday)
	r.db.WithContext(ctx).Model(&CourierConsignment{}).
		Where("courier_status = 'delivered'").
		Select("COALESCE(SUM(cod_amount), 0), COALESCE(SUM(courier_charge), 0)").
		Row().Scan(&netCODPaisa, &deliveredChargesPaisa)

	availableBalPaisa := netCODPaisa - deliveredChargesPaisa
	if availableBalPaisa < 0 {
		availableBalPaisa = 0
	}

	lastSyncedAt, _ := r.GetSetting(ctx, "courier:last_synced_at")
	if lastSyncedAt == "" {
		var latestConsignment CourierConsignment
		if err := r.db.WithContext(ctx).Order("updated_at DESC").First(&latestConsignment).Error; err == nil {
			lastSyncedAt = latestConsignment.UpdatedAt.Format("03:04 PM, 02 Jan")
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
		r.db.WithContext(ctx).Model(&models.Order{}).
			Where("created_at >= ? AND created_at < ? AND status NOT IN ('cancelled', 'refunded')", start, end).
			Select("COALESCE(SUM(total_amount), 0) as day_sales, COUNT(*) as day_orders").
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
		{"pending", "#3B82F6", "status IN ('pending', 'confirmed')"},
		{"preparing", "#8B5CF6", "status = 'preparing'"},
		{"ready", "#F59E0B", "status = 'ready'"},
		{"on_the_way", "#06B6D4", "status IN ('picked_up', 'on_the_way', 'assigned')"},
		{"delivered", "#10B981", "status = 'delivered'"},
		{"cancelled", "#EF4444", "status IN ('cancelled', 'refunded')"},
	}

	for _, s := range statuses {
		var cnt int64
		r.db.WithContext(ctx).Model(&models.Order{}).Where(s.Where).Count(&cnt)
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
		Joins("LEFT JOIN users du ON du.id = drivers.user_id").
		Order("orders.created_at DESC").
		Limit(10)
	orders, err := r.fetchOrderItemsWithDetails(ctx, baseTx)
	if err == nil {
		resp.RecentOrders = orders
	}

	return resp, nil
}
