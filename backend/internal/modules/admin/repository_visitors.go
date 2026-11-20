package admin

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
	"math"
	"strings"
	"time"
)

// Activity Logs, Visitor Analytics & Bot Intelligence (100% Real DB Telemetry)

func (r *adminRepo) GetActivities(ctx context.Context, rangeFilter, scope string, userID uuid.UUID, search string, page, limit int) (*ActivityResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit
	rangeStart, rangeEnd := resolveRangeBounds(rangeFilter)

	query := r.db.WithContext(ctx).Model(&ActivityLog{}).
		Where("created_at >= ? AND created_at < ?", rangeStart, rangeEnd)

	if strings.EqualFold(strings.TrimSpace(scope), "my") && userID != uuid.Nil {
		query = query.Where("user_id = ?", userID)
	}

	if search != "" {
		s := "%" + strings.ToLower(strings.TrimSpace(search)) + "%"
		query = query.Where("LOWER(action) LIKE ? OR LOWER(details) LIKE ? OR LOWER(user_name) LIKE ? OR LOWER(entity_id) LIKE ?", s, s, s, s)
	}

	var total int64
	query.Count(&total)

	var activities []ActivityLog
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&activities).Error; err != nil {
		return nil, err
	}
	if activities == nil {
		activities = []ActivityLog{}
	}

	// Real order & activity summary for the selected date range
	var summary ActivitySummary
	summary.TotalActivities = total

	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("created_at >= ? AND created_at < ?", rangeStart, rangeEnd).
		Count(&summary.OrdersCreated)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("created_at >= ? AND created_at < ? AND status IN ('confirmed', 'preparing', 'ready', 'assigned', 'picked_up', 'on_the_way', 'delivered')", rangeStart, rangeEnd).
		Count(&summary.OrdersConfirmed)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("created_at >= ? AND created_at < ? AND status = 'delivered'", rangeStart, rangeEnd).
		Count(&summary.OrdersDelivered)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("created_at >= ? AND created_at < ? AND status = 'cancelled'", rangeStart, rangeEnd).
		Count(&summary.OrdersCancelled)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("created_at >= ? AND created_at < ? AND status = 'refunded'", rangeStart, rangeEnd).
		Count(&summary.OrdersReturned)

	var revPaisa int64
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("created_at >= ? AND created_at < ? AND status NOT IN ('cancelled', 'refunded')", rangeStart, rangeEnd).
		Select("COALESCE(SUM(total_amount), 0)").
		Scan(&revPaisa)
	summary.TotalRevenue = FromPaisa(revPaisa)

	callQuery := r.db.WithContext(ctx).Model(&ActivityLog{}).
		Where("created_at >= ? AND created_at < ? AND (UPPER(entity_type) = 'CALL' OR LOWER(action) LIKE '%call%')", rangeStart, rangeEnd)
	if strings.EqualFold(strings.TrimSpace(scope), "my") && userID != uuid.Nil {
		callQuery = callQuery.Where("user_id = ?", userID)
	}
	callQuery.Count(&summary.CallsVerified)

	// Real 14-day timeline backed strictly by orders & activity_logs
	timeline := make([]ActivityTimelinePoint, 0, 14)
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	for i := 13; i >= 0; i-- {
		dayStart := todayStart.AddDate(0, 0, -i)
		dayEnd := dayStart.AddDate(0, 0, 1)

		var orderCount, dayRevPaisa int64
		r.db.WithContext(ctx).Model(&models.Order{}).
			Where("created_at >= ? AND created_at < ? AND status NOT IN ('cancelled', 'refunded')", dayStart, dayEnd).
			Select("COUNT(*), COALESCE(SUM(total_amount), 0)").
			Row().Scan(&orderCount, &dayRevPaisa)

		var actCount int64
		actDayQ := r.db.WithContext(ctx).Model(&ActivityLog{}).
			Where("created_at >= ? AND created_at < ?", dayStart, dayEnd)
		if strings.EqualFold(strings.TrimSpace(scope), "my") && userID != uuid.Nil {
			actDayQ = actDayQ.Where("user_id = ?", userID)
		}
		actDayQ.Count(&actCount)

		dayRev := FromPaisa(dayRevPaisa)
		amtStr := ""
		if dayRev > 0 {
			amtStr = fmt.Sprintf("৳%.0f", dayRev)
		}

		timeline = append(timeline, ActivityTimelinePoint{
			Date:        dayStart.Format("Jan 2"),
			Count:       orderCount,
			Orders:      orderCount,
			Activities:  actCount,
			Revenue:     dayRev,
			IsHighlight: orderCount > 0 || actCount > 0,
			Amount:      amtStr,
		})
	}

	return &ActivityResponse{
		Activities: activities,
		Timeline:   timeline,
		Summary:    summary,
		Total:      total,
	}, nil
}

func (r *adminRepo) CreateActivity(ctx context.Context, act *ActivityLog) error {
	return r.db.WithContext(ctx).Create(act).Error
}

func (r *adminRepo) RecordVisitorEvent(ctx context.Context, log *VisitorLog) error {
	if log.EventType == "" {
		log.EventType = "PAGEVIEW"
	}
	if log.TrafficSource == "" {
		log.TrafficSource = "Direct"
	}
	if log.DeviceType == "" {
		log.DeviceType = "Desktop"
	}
	if log.Location == "" {
		log.Location = "Unknown"
	}
	if log.Country == "" {
		log.Country = "Unknown"
	}
	if log.CreatedAt.IsZero() {
		log.CreatedAt = time.Now()
	}
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *adminRepo) GetVisitorStats(ctx context.Context, rangeFilter string) (*VisitorStatsResponse, error) {
	rangeStart, rangeEnd := resolveRangeBounds(rangeFilter)

	base := func() *gorm.DB {
		return r.db.WithContext(ctx).Model(&VisitorLog{}).
			Where("is_bot = false AND created_at >= ? AND created_at < ?", rangeStart, rangeEnd)
	}

	var totalPV int64
	base().Where("COALESCE(event_type, 'PAGEVIEW') = 'PAGEVIEW'").Count(&totalPV)

	var uniqueVisitors int64
	base().Distinct("session_id").Count(&uniqueVisitors)

	var liveCount int64
	r.db.WithContext(ctx).Model(&VisitorLog{}).
		Where("is_bot = false AND created_at >= NOW() - INTERVAL '5 minutes'").
		Distinct("session_id").Count(&liveCount)

	var contentRaw, cartRaw, checkoutRaw, orderRaw int64
	base().Where("event_type = 'VIEW_CONTENT' OR (COALESCE(event_type, 'PAGEVIEW') = 'PAGEVIEW' AND (path_url LIKE '/restaurants/%' OR path_url LIKE '/product/%'))").
		Count(&contentRaw)
	base().Where("event_type = 'ADD_TO_CART' OR (COALESCE(event_type, 'PAGEVIEW') = 'PAGEVIEW' AND path_url LIKE '/cart%')").
		Count(&cartRaw)
	base().Where("event_type = 'INITIATE_CHECKOUT' OR (COALESCE(event_type, 'PAGEVIEW') = 'PAGEVIEW' AND path_url LIKE '%checkout%')").
		Count(&checkoutRaw)
	r.db.WithContext(ctx).Model(&models.Order{}).
		Where("created_at >= ? AND created_at < ? AND status NOT IN ('cancelled', 'refunded')", rangeStart, rangeEnd).
		Count(&orderRaw)

	conversionPct := 0.0
	if uniqueVisitors > 0 && orderRaw > 0 {
		conversionPct = math.Round((float64(orderRaw)/float64(uniqueVisitors))*1000) / 10
		if conversionPct > 100 {
			conversionPct = 100
		}
	}

	// Real Device Breakdown
	type deviceRow struct {
		DeviceType string
		Cnt        int64
	}
	var deviceRows []deviceRow
	base().Select("COALESCE(NULLIF(device_type, ''), 'Desktop') AS device_type, COUNT(DISTINCT session_id) AS cnt").
		Group("COALESCE(NULLIF(device_type, ''), 'Desktop')").
		Scan(&deviceRows)

	var devStat DeviceBreakdownStat
	for _, dr := range deviceRows {
		switch strings.ToLower(dr.DeviceType) {
		case "mobile":
			devStat.Mobile += dr.Cnt
		case "tablet":
			devStat.Tablet += dr.Cnt
		default:
			devStat.Desktop += dr.Cnt
		}
	}
	devTotal := devStat.Desktop + devStat.Mobile + devStat.Tablet
	if devTotal > 0 {
		devStat.DesktopPct = int(math.Round(float64(devStat.Desktop) * 100.0 / float64(devTotal)))
		devStat.MobilePct = int(math.Round(float64(devStat.Mobile) * 100.0 / float64(devTotal)))
		devStat.TabletPct = int(math.Round(float64(devStat.Tablet) * 100.0 / float64(devTotal)))
	}

	// Real Traffic Sources
	type sourceRow struct {
		Name string
		Cnt  int64
	}
	var sourceRows []sourceRow
	base().Where("COALESCE(event_type, 'PAGEVIEW') = 'PAGEVIEW'").
		Select("COALESCE(NULLIF(traffic_source, ''), 'Direct') AS name, COUNT(*) AS cnt").
		Group("COALESCE(NULLIF(traffic_source, ''), 'Direct')").
		Order("cnt DESC").
		Limit(6).
		Scan(&sourceRows)

	sourceColors := []string{"bg-[#5B4DFF]", "bg-indigo-500", "bg-violet-500", "bg-blue-500", "bg-emerald-500", "bg-slate-400"}
	trafficSources := make([]TrafficSourceStat, 0, len(sourceRows))
	for i, sr := range sourceRows {
		pct := 0
		if totalPV > 0 {
			pct = int(math.Round(float64(sr.Cnt) * 100.0 / float64(totalPV)))
		}
		trafficSources = append(trafficSources, TrafficSourceStat{
			Name:       sr.Name,
			Count:      sr.Cnt,
			Percentage: pct,
			Color:      sourceColors[i%len(sourceColors)],
		})
	}

	// Real Popular Pages
	type pageRow struct {
		PathName string
		PathURL  string
		Views    int64
	}
	var pageRows []pageRow
	base().Where("COALESCE(event_type, 'PAGEVIEW') = 'PAGEVIEW'").
		Select("MAX(COALESCE(NULLIF(path_name, ''), path_url)) AS path_name, path_url, COUNT(*) AS views").
		Group("path_url").
		Order("views DESC").
		Limit(8).
		Scan(&pageRows)

	popularPages := make([]PopularPageStat, 0, len(pageRows))
	for _, pr := range pageRows {
		name := pr.PathName
		if name == "" {
			name = pr.PathURL
		}
		popularPages = append(popularPages, PopularPageStat{
			Name:  name,
			Path:  pr.PathURL,
			Views: pr.Views,
		})
	}

	// Real Geo Locations
	type geoRow struct {
		Location string
		Country  string
		Visitors int64
	}
	var geoRows []geoRow
	base().Select("COALESCE(NULLIF(location, ''), 'Unknown') AS location, COALESCE(NULLIF(country, ''), 'Unknown') AS country, COUNT(DISTINCT session_id) AS visitors").
		Group("COALESCE(NULLIF(location, ''), 'Unknown'), COALESCE(NULLIF(country, ''), 'Unknown')").
		Order("visitors DESC").
		Limit(8).
		Scan(&geoRows)

	geoLocations := make([]GeoLocationStat, 0, len(geoRows))
	for _, gr := range geoRows {
		pct := 0
		if uniqueVisitors > 0 {
			pct = int(math.Round(float64(gr.Visitors) * 100.0 / float64(uniqueVisitors)))
		}
		geoLocations = append(geoLocations, GeoLocationStat{
			Name:       gr.Location,
			Country:    gr.Country,
			Visitors:   gr.Visitors,
			Percentage: pct,
		})
	}

	return &VisitorStatsResponse{
		LiveOnlineCount:     liveCount,
		UniqueVisitorsCount: uniqueVisitors,
		PageviewsCount:      totalPV,
		ConversionRatePct:   conversionPct,
		UniqueVisitors:      fmt.Sprintf("%d", uniqueVisitors),
		Pageviews:           fmt.Sprintf("%d", totalPV),
		ConversionRate:      fmt.Sprintf("%.1f%%", conversionPct),
		DeviceBreakdown:     devStat,
		Funnel: FunnelStats{
			PVRaw:       totalPV,
			ContentRaw:  contentRaw,
			CartRaw:     cartRaw,
			CheckoutRaw: checkoutRaw,
			OrderRaw:    orderRaw,
		},
		TrafficSources: trafficSources,
		PopularPages:   popularPages,
		GeoLocations:   geoLocations,
	}, nil
}

func (r *adminRepo) GetVisitorLogs(ctx context.Context, limit int, search, rangeFilter string) ([]VisitorLog, error) {
	if limit < 1 || limit > 100 {
		limit = 30
	}
	query := r.db.WithContext(ctx).Model(&VisitorLog{}).Where("is_bot = false")
	if rangeFilter != "" {
		rangeStart, rangeEnd := resolveRangeBounds(rangeFilter)
		query = query.Where("created_at >= ? AND created_at < ?", rangeStart, rangeEnd)
	}
	if search != "" {
		s := "%" + strings.ToLower(strings.TrimSpace(search)) + "%"
		query = query.Where("LOWER(ip_address) LIKE ? OR LOWER(path_name) LIKE ? OR LOWER(path_url) LIKE ? OR LOWER(location) LIKE ? OR LOWER(traffic_source) LIKE ?", s, s, s, s, s)
	}
	var logs []VisitorLog
	if err := query.Order("created_at DESC").Limit(limit).Find(&logs).Error; err != nil {
		return nil, err
	}
	if logs == nil {
		return []VisitorLog{}, nil
	}

	// Sync live blocked status against blocked_ips table
	var blockedIPs []string
	_ = r.db.WithContext(ctx).Table("blocked_ips").Pluck("ip_address", &blockedIPs).Error
	blockedMap := make(map[string]bool, len(blockedIPs))
	for _, bip := range blockedIPs {
		blockedMap[bip] = true
	}
	for i := range logs {
		logs[i].IsBlocked = blockedMap[logs[i].IPAddress]
	}

	return logs, nil
}
