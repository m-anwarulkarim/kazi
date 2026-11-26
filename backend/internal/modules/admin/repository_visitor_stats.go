package admin

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

// Visitor analytics. Every SQL fragment below that is concatenated is a compile-time constant or
// a column expression chosen inside this file; request values only ever travel as bind args.

const (
	vlPageviewPred = `COALESCE(event_type, 'PAGEVIEW') = 'PAGEVIEW'`
	vlContentPred  = `(event_type = 'VIEW_CONTENT' OR (COALESCE(event_type, 'PAGEVIEW') = 'PAGEVIEW' AND (path_url LIKE '/restaurants/%' OR path_url LIKE '/product/%')))`
	vlCartPred     = `(event_type = 'ADD_TO_CART' OR (COALESCE(event_type, 'PAGEVIEW') = 'PAGEVIEW' AND path_url LIKE '/cart%'))`
	vlCheckoutPred = `(event_type = 'INITIATE_CHECKOUT' OR (COALESCE(event_type, 'PAGEVIEW') = 'PAGEVIEW' AND path_url LIKE '%checkout%'))`
)

type vlCore struct {
	Pv       int64
	Sessions int64
	Content  int64
	Cart     int64
	Checkout int64
}

// visitorCore returns pageviews, sessions and the cumulative "furthest step reached" session funnel
// in ONE scan. Cumulative means a session that checked out also counts as having added to cart and
// viewed content, so the funnel can never increase from one step to the next.
func (r *adminRepo) visitorCore(ctx context.Context, start, end time.Time) (vlCore, error) {
	var c vlCore
	err := r.db.WithContext(ctx).Model(&VisitorLog{}).
		Select(`COUNT(*) FILTER (WHERE `+vlPageviewPred+`) AS pv,
			COUNT(DISTINCT session_id) AS sessions,
			COUNT(DISTINCT session_id) FILTER (WHERE `+vlContentPred+` OR `+vlCartPred+` OR `+vlCheckoutPred+`) AS content,
			COUNT(DISTINCT session_id) FILTER (WHERE `+vlCartPred+` OR `+vlCheckoutPred+`) AS cart,
			COUNT(DISTINCT session_id) FILTER (WHERE `+vlCheckoutPred+`) AS checkout`).
		Where("is_bot = false AND created_at >= ? AND created_at < ?", start, end).
		Scan(&c).Error
	if err != nil {
		return c, fmt.Errorf("visitor core: %w", err)
	}
	return c, nil
}

func (r *adminRepo) visitorOrders(ctx context.Context, start, end time.Time) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.Order{}).
		Where("created_at >= ? AND created_at < ? AND status NOT IN ('cancelled', 'refunded')", start, end).
		Count(&n).Error
	return n, err
}

func visitorConversion(orders, sessions int64) float64 {
	if sessions <= 0 || orders <= 0 {
		return 0
	}
	pct := math.Round((float64(orders)/float64(sessions))*1000) / 10
	if pct > 100 {
		pct = 100
	}
	return pct
}

func (r *adminRepo) visitorTrend(ctx context.Context, start, end time.Time) ([]VisitorTrendPoint, error) {
	span := end.Sub(start)
	bucket := 24 * time.Hour
	if span <= 36*time.Hour {
		bucket = time.Hour
	}
	n := int((span + bucket - 1) / bucket)
	if n < 1 {
		n = 1
	}
	type row struct {
		B         int
		Pv        int64
		Sessions  int64
	}
	var rows []row
	err := r.db.WithContext(ctx).Model(&VisitorLog{}).
		Select(`CAST(FLOOR((EXTRACT(EPOCH FROM created_at) - ?) / ?) AS integer) AS b,
			COUNT(*) FILTER (WHERE `+vlPageviewPred+`) AS pv,
			COUNT(DISTINCT session_id) AS sessions`, start.Unix(), int64(bucket/time.Second)).
		Where("is_bot = false AND created_at >= ? AND created_at < ?", start, end).
		Group("b").Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("visitor trend: %w", err)
	}
	pts := make([]VisitorTrendPoint, n)
	for i := range pts {
		pts[i].TS = start.Add(time.Duration(i) * bucket).Format(time.RFC3339)
	}
	for _, rw := range rows {
		if rw.B >= 0 && rw.B < n {
			pts[rw.B].Pageviews = rw.Pv
			pts[rw.B].Sessions = rw.Sessions
		}
	}
	return pts, nil
}

func (r *adminRepo) visitorEngagement(ctx context.Context, start, end time.Time, pageviews int64) (VisitorEngagement, error) {
	var e struct {
		Sessions int64
		Bounced  int64
		AvgDur   float64
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) AS sessions,
			COUNT(*) FILTER (WHERE pv <= 1) AS bounced,
			CAST(COALESCE(AVG(dur), 0) AS double precision) AS avg_dur
		FROM (
			SELECT session_id,
				COUNT(*) FILTER (WHERE `+vlPageviewPred+`) AS pv,
				COALESCE(SUM(duration_sec), 0) AS dur
			FROM visitor_logs
			WHERE is_bot = false AND created_at >= ? AND created_at < ?
			GROUP BY session_id
		) s`, start, end).Scan(&e).Error
	if err != nil {
		return VisitorEngagement{}, fmt.Errorf("visitor engagement: %w", err)
	}
	out := VisitorEngagement{AvgSessionSec: math.Round(e.AvgDur)}
	if e.Sessions > 0 {
		out.BouncePct = math.Round(float64(e.Bounced)*1000/float64(e.Sessions)) / 10
		out.PagesPerSession = math.Round(float64(pageviews)*10/float64(e.Sessions)) / 10
	}
	return out, nil
}

// visitorShare groups distinct sessions by a trusted column expression (never request input).
func (r *adminRepo) visitorShare(ctx context.Context, start, end time.Time, expr string, limit int, sessions int64) ([]NameShare, error) {
	type row struct {
		K string
		N int64
	}
	var rows []row
	err := r.db.WithContext(ctx).Model(&VisitorLog{}).
		Select(expr+" AS k, COUNT(DISTINCT session_id) AS n").
		Where("is_bot = false AND created_at >= ? AND created_at < ?", start, end).
		Group("k").Order("n DESC").Limit(limit).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("visitor share: %w", err)
	}
	out := make([]NameShare, 0, len(rows))
	for _, rw := range rows {
		pct := 0
		if sessions > 0 {
			pct = int(math.Round(float64(rw.N) * 100.0 / float64(sessions)))
		}
		out = append(out, NameShare{Name: rw.K, Count: rw.N, Percentage: pct})
	}
	return out, nil
}

func (r *adminRepo) visitorEntryPages(ctx context.Context, start, end time.Time) ([]EntryPageStat, error) {
	var rows []struct {
		PathURL string
		N       int64
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT path_url, COUNT(*) AS n FROM (
			SELECT DISTINCT ON (session_id) session_id, path_url
			FROM visitor_logs
			WHERE is_bot = false AND created_at >= ? AND created_at < ? AND `+vlPageviewPred+`
			ORDER BY session_id, created_at ASC
		) e GROUP BY path_url ORDER BY n DESC LIMIT 5`, start, end).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("visitor entry pages: %w", err)
	}
	out := make([]EntryPageStat, 0, len(rows))
	for _, rw := range rows {
		out = append(out, EntryPageStat{Path: rw.PathURL, Sessions: rw.N})
	}
	return out, nil
}

// visitorLiveNow lists the most recent page of each session seen in the last 5 minutes.
// Session ids and IPs are deliberately not returned.
func (r *adminRepo) visitorLiveNow(ctx context.Context) ([]LiveVisitor, error) {
	var rows []struct {
		PathURL    string
		PathName   string
		DeviceType string
		Location   string
		CreatedAt  time.Time
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT path_url, path_name, device_type, location, created_at FROM (
			SELECT DISTINCT ON (session_id) session_id, path_url, path_name, device_type, location, created_at
			FROM visitor_logs
			WHERE is_bot = false AND created_at >= NOW() - INTERVAL '5 minutes'
			ORDER BY session_id, created_at DESC
		) l ORDER BY created_at DESC LIMIT 8`).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("visitor live: %w", err)
	}
	out := make([]LiveVisitor, 0, len(rows))
	for _, rw := range rows {
		name := rw.PathName
		if name == "" {
			name = rw.PathURL
		}
		out = append(out, LiveVisitor{Path: rw.PathURL, Name: name, Device: rw.DeviceType, Location: rw.Location, SeenAt: rw.CreatedAt.Format(time.RFC3339)})
	}
	return out, nil
}

func (r *adminRepo) GetVisitorStats(ctx context.Context, rangeFilter string) (*VisitorStatsResponse, error) {
	rangeStart, rangeEnd := resolveRangeBounds(rangeFilter)

	base := func() *gorm.DB {
		return r.db.WithContext(ctx).Model(&VisitorLog{}).
			Where("is_bot = false AND created_at >= ? AND created_at < ?", rangeStart, rangeEnd)
	}

	core, err := r.visitorCore(ctx, rangeStart, rangeEnd)
	if err != nil {
		return nil, err
	}
	totalPV := core.Pv
	uniqueVisitors := core.Sessions
	orderRaw, err := r.visitorOrders(ctx, rangeStart, rangeEnd)
	if err != nil {
		return nil, fmt.Errorf("visitor orders: %w", err)
	}
	conversionPct := visitorConversion(orderRaw, uniqueVisitors)

	var liveCount int64
	if err := r.db.WithContext(ctx).Model(&VisitorLog{}).
		Where("is_bot = false AND created_at >= NOW() - INTERVAL '5 minutes'").
		Distinct("session_id").Count(&liveCount).Error; err != nil {
		return nil, fmt.Errorf("visitor live count: %w", err)
	}

	// Previous period of the same length, for change indicators.
	span := rangeEnd.Sub(rangeStart)
	prevCore, err := r.visitorCore(ctx, rangeStart.Add(-span), rangeStart)
	if err != nil {
		return nil, err
	}
	prevOrders, err := r.visitorOrders(ctx, rangeStart.Add(-span), rangeStart)
	if err != nil {
		return nil, fmt.Errorf("visitor prev orders: %w", err)
	}

	trend, err := r.visitorTrend(ctx, rangeStart, rangeEnd)
	if err != nil {
		return nil, err
	}
	engagement, err := r.visitorEngagement(ctx, rangeStart, rangeEnd, totalPV)
	if err != nil {
		return nil, err
	}
	browsers, err := r.visitorShare(ctx, rangeStart, rangeEnd, "COALESCE(NULLIF(browser, ''), 'Unknown')", 5, uniqueVisitors)
	if err != nil {
		return nil, err
	}
	osList, err := r.visitorShare(ctx, rangeStart, rangeEnd, "COALESCE(NULLIF(os, ''), 'Unknown')", 5, uniqueVisitors)
	if err != nil {
		return nil, err
	}
	entryPages, err := r.visitorEntryPages(ctx, rangeStart, rangeEnd)
	if err != nil {
		return nil, err
	}
	liveNow, err := r.visitorLiveNow(ctx)
	if err != nil {
		return nil, err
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
		// Deprecated: kept for older clients. pv_raw counts pageviews; the other steps are sessions.
		Funnel: FunnelStats{
			PVRaw:       totalPV,
			ContentRaw:  core.Content,
			CartRaw:     core.Cart,
			CheckoutRaw: core.Checkout,
			OrderRaw:    orderRaw,
		},
		SessionFunnel: SessionFunnel{Visit: uniqueVisitors, Content: core.Content, Cart: core.Cart, Checkout: core.Checkout},
		OrdersPlaced:  orderRaw,
		Previous: &VisitorPrevious{
			UniqueVisitors:    prevCore.Sessions,
			Pageviews:         prevCore.Pv,
			Orders:            prevOrders,
			ConversionRatePct: visitorConversion(prevOrders, prevCore.Sessions),
		},
		Trend:          trend,
		Engagement:     engagement,
		Browsers:       browsers,
		OSList:         osList,
		EntryPages:     entryPages,
		LiveNow:        liveNow,
		TrafficSources: trafficSources,
		PopularPages:   popularPages,
		GeoLocations:   geoLocations,
		RangeFrom:      rangeStart.Format(time.RFC3339),
		RangeTo:        rangeEnd.Format(time.RFC3339),
	}, nil
}

// visitorDeviceFilter maps the whitelisted device values to the stored (capitalised) values.
var visitorDevices = map[string]struct{}{"mobile": {}, "desktop": {}, "tablet": {}}

// GetVisitorEvents is the paginated, filterable log behind /admin/visitors/events.
// Search/filters are bind parameters; the search pattern is LIKE-escaped and length-capped.
func (r *adminRepo) GetVisitorEvents(ctx context.Context, q VisitorLogQuery) (*VisitorLogsPage, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.Limit < 1 || q.Limit > 100 {
		q.Limit = 25
	}
	start, end := resolveRangeBounds(q.Range)

	db := r.db.WithContext(ctx).Model(&VisitorLog{}).
		Where("is_bot = false AND created_at >= ? AND created_at < ?", start, end)

	if s := strings.TrimSpace(q.Search); s != "" {
		p := activityLikePattern(s)
		db = db.Where(
			`LOWER(ip_address) LIKE ? ESCAPE '\' OR LOWER(path_name) LIKE ? ESCAPE '\' OR LOWER(path_url) LIKE ? ESCAPE '\' OR LOWER(location) LIKE ? ESCAPE '\' OR LOWER(traffic_source) LIKE ? ESCAPE '\'`,
			p, p, p, p, p)
	}
	if d := strings.ToLower(strings.TrimSpace(q.Device)); d != "" {
		if _, ok := visitorDevices[d]; ok {
			db = db.Where("LOWER(COALESCE(NULLIF(device_type, ''), 'Desktop')) = ?", d)
		}
	}
	if src := strings.TrimSpace(q.Source); src != "" && len(src) <= 50 {
		db = db.Where("COALESCE(NULLIF(traffic_source, ''), 'Direct') = ?", src)
	}
	switch q.Blocked {
	case "yes":
		db = db.Where("ip_address IN (SELECT ip_address FROM blocked_ips)")
	case "no":
		db = db.Where("ip_address NOT IN (SELECT ip_address FROM blocked_ips)")
	}

	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("visitor events count: %w", err)
	}
	offset := (q.Page - 1) * q.Limit
	var items []VisitorLog
	if err := db.Order("created_at DESC").Limit(q.Limit).Offset(offset).Find(&items).Error; err != nil {
		return nil, fmt.Errorf("visitor events: %w", err)
	}
	if items == nil {
		items = []VisitorLog{}
	}

	var blocked []string
	_ = r.db.WithContext(ctx).Table("blocked_ips").Pluck("ip_address", &blocked).Error
	blockedSet := make(map[string]bool, len(blocked))
	for _, ip := range blocked {
		blockedSet[ip] = true
	}
	for i := range items {
		items[i].IsBlocked = blockedSet[items[i].IPAddress]
	}

	return &VisitorLogsPage{
		Items:   items,
		Total:   total,
		Page:    q.Page,
		Limit:   q.Limit,
		HasMore: int64(offset+len(items)) < total,
	}, nil
}
