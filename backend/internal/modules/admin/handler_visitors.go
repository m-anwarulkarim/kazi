package admin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func (h *AdminHandler) GetActivities(w http.ResponseWriter, r *http.Request) {
	qp := r.URL.Query()
	rangeFilter := qp.Get("range")
	if rangeFilter == "" {
		rangeFilter = "today"
	}
	page, _ := strconv.Atoi(qp.Get("page"))
	limit, _ := strconv.Atoi(qp.Get("limit"))

	data, err := h.service.GetActivities(r.Context(), ActivityQuery{
		Range:      rangeFilter,
		From:       qp.Get("from"),
		To:         qp.Get("to"),
		Scope:      qp.Get("scope"),
		UserID:     middleware.GetUserID(r),
		Actor:      qp.Get("actor"),
		EntityType: qp.Get("type"),
		Search:     qp.Get("search"),
		Page:       page,
		Limit:      limit,
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch activities", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Activities loaded", data)
}

func (h *AdminHandler) GetVisitorStats(w http.ResponseWriter, r *http.Request) {
	rangeFilter := r.URL.Query().Get("range")
	if rangeFilter == "" {
		rangeFilter = "today"
	}
	stats, err := dashboardCache.get(r.Context(), "visitor-stats:"+rangeFilter, visitorStatsCacheTTL, func(ctx context.Context) (any, error) {
		return h.service.GetVisitorStats(ctx, rangeFilter)
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch visitor stats", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Visitor stats loaded", stats)
}

// GetVisitorLiveCount returns only the live-visitor figure, so dashboards that need one number do
// not pay for the full analytics aggregate in GetVisitorStats.
func (h *AdminHandler) GetVisitorLiveCount(w http.ResponseWriter, r *http.Request) {
	data, err := dashboardCache.get(r.Context(), "visitor-live-count", visitorLiveCountTTL, func(ctx context.Context) (any, error) {
		db := h.service.GetDB()
		if db == nil {
			return nil, errors.New("database unavailable")
		}
		var live int64
		if err := db.WithContext(ctx).Model(&VisitorLog{}).
			Where("is_bot = false AND created_at >= NOW() - INTERVAL '5 minutes'").
			Distinct("session_id").Count(&live).Error; err != nil {
			return nil, err
		}
		return map[string]int64{"live_online_count": live}, nil
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch live visitor count", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Live visitor count loaded", data)
}

func (h *AdminHandler) GetVisitorEvents(w http.ResponseWriter, r *http.Request) {
	qp := r.URL.Query()
	page, _ := strconv.Atoi(qp.Get("page"))
	limit, _ := strconv.Atoi(qp.Get("limit"))
	rangeFilter := qp.Get("range")
	if rangeFilter == "" {
		rangeFilter = "today"
	}
	data, err := h.service.GetVisitorEvents(r.Context(), VisitorLogQuery{
		Range:   rangeFilter,
		Search:  qp.Get("search"),
		Device:  qp.Get("device"),
		Source:  qp.Get("source"),
		Blocked: qp.Get("blocked"),
		Page:    page,
		Limit:   limit,
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch visitor events", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Visitor events loaded", data)
}

func (h *AdminHandler) GetVisitorLogs(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 30
	}
	search := r.URL.Query().Get("search")
	rangeFilter := r.URL.Query().Get("range")
	logs, err := h.service.GetVisitorLogs(r.Context(), limit, search, rangeFilter)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch visitor logs", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Visitor logs loaded", logs)
}

// TrackVisitorEvent ingests real first-party storefront pageview & conversion funnel telemetry.
func (h *AdminHandler) TrackVisitorEvent(w http.ResponseWriter, r *http.Request) {
	var req TrackAnalyticsRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid analytics payload")
		return
	}

	ua := r.UserAgent()
	if isBot, _, _, _ := middleware.DetectBot(ua); isBot {
		response.Success(w, http.StatusAccepted, "Ignored bot traffic", nil)
		return
	}

	pathURL := strings.TrimSpace(req.PathURL)
	if pathURL == "" {
		pathURL = "/"
	}
	if len(pathURL) > 250 {
		pathURL = pathURL[:250]
	}
	// Never track admin/merchant/rider portal pages in public visitor analytics
	if strings.HasPrefix(pathURL, "/admin") || strings.HasPrefix(pathURL, "/merchant") || strings.HasPrefix(pathURL, "/rider") {
		response.Success(w, http.StatusAccepted, "Portal path excluded", nil)
		return
	}

	clientIP := middleware.ExtractClientIP(r)
	sessionID := strings.TrimSpace(req.SessionID)
	if sessionID == "" {
		sum := sha256.Sum256([]byte(clientIP + "|" + ua + "|" + time.Now().Format("2006-01-02")))
		sessionID = "s_" + hex.EncodeToString(sum[:8])
	}
	if len(sessionID) > 96 {
		sessionID = sessionID[:96]
	}

	eventType := strings.ToUpper(strings.TrimSpace(req.EventType))
	switch eventType {
	case "PAGEVIEW", "VIEW_CONTENT", "ADD_TO_CART", "INITIATE_CHECKOUT", "PURCHASE":
	default:
		eventType = "PAGEVIEW"
	}

	deviceType, browser, osName := parseUserAgent(ua)
	trafficSource := classifyTrafficSource(req.TrafficSource, req.Referrer, pathURL)
	location, country, isBD := resolveVisitorGeo(r, clientIP)
	pathName := strings.TrimSpace(req.PathName)
	if pathName == "" {
		pathName = humanizePathName(pathURL)
	}
	if len(pathName) > 96 {
		pathName = pathName[:96]
	}
	referrer := strings.TrimSpace(req.Referrer)
	if len(referrer) > 480 {
		referrer = referrer[:480]
	}

	entry := &VisitorLog{
		SessionID:     sessionID,
		IPAddress:     clientIP,
		PathName:      pathName,
		PathURL:       pathURL,
		EventType:     eventType,
		Referrer:      referrer,
		TrafficSource: trafficSource,
		DeviceType:    deviceType,
		Browser:       browser,
		OS:            osName,
		Location:      location,
		Country:       country,
		IsBD:          isBD,
		IsBot:         false,
		IsBlocked:     false,
		DurationSec:   req.DurationSec,
		CreatedAt:     time.Now(),
	}

	go func(ev *VisitorLog) {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = h.service.RecordVisitorEvent(ctx, ev)
	}(entry)

	response.Success(w, http.StatusAccepted, "Tracked", map[string]string{
		"session_id": sessionID,
		"event_type": eventType,
	})
}

func parseUserAgent(ua string) (deviceType, browser, osName string) {
	lower := strings.ToLower(ua)
	deviceType = "Desktop"
	if strings.Contains(lower, "ipad") || strings.Contains(lower, "tablet") {
		deviceType = "Tablet"
	} else if strings.Contains(lower, "mobile") || strings.Contains(lower, "android") || strings.Contains(lower, "iphone") || strings.Contains(lower, "ipod") {
		deviceType = "Mobile"
	}

	switch {
	case strings.Contains(lower, "edg/"):
		browser = "Edge"
	case strings.Contains(lower, "opr/") || strings.Contains(lower, "opera"):
		browser = "Opera"
	case strings.Contains(lower, "chrome/") && !strings.Contains(lower, "chromium"):
		browser = "Chrome"
	case strings.Contains(lower, "firefox/"):
		browser = "Firefox"
	case strings.Contains(lower, "safari/") && !strings.Contains(lower, "chrome/"):
		browser = "Safari"
	default:
		browser = "Other"
	}

	switch {
	case strings.Contains(lower, "windows"):
		osName = "Windows"
	case strings.Contains(lower, "android"):
		osName = "Android"
	case strings.Contains(lower, "iphone") || strings.Contains(lower, "ipad") || strings.Contains(lower, "ios"):
		osName = "iOS"
	case strings.Contains(lower, "mac os x") || strings.Contains(lower, "macintosh"):
		osName = "macOS"
	case strings.Contains(lower, "linux"):
		osName = "Linux"
	default:
		osName = "Other"
	}
	return deviceType, browser, osName
}

func classifyTrafficSource(explicit, referrer, pathURL string) string {
	if s := strings.TrimSpace(explicit); s != "" {
		return s
	}
	lowerPath := strings.ToLower(pathURL)
	if strings.Contains(lowerPath, "utm_source=facebook") || strings.Contains(lowerPath, "fbclid=") {
		return "Facebook"
	}
	if strings.Contains(lowerPath, "utm_source=google") || strings.Contains(lowerPath, "gclid=") {
		return "Google Search"
	}
	if strings.Contains(lowerPath, "utm_source=instagram") {
		return "Instagram"
	}
	if strings.Contains(lowerPath, "utm_source=tiktok") {
		return "TikTok"
	}

	ref := strings.TrimSpace(referrer)
	if ref == "" {
		return "Direct"
	}
	parsed, err := url.Parse(ref)
	if err != nil || parsed.Host == "" {
		return "Direct"
	}
	host := strings.ToLower(parsed.Host)
	switch {
	case strings.Contains(host, "localhost") || strings.Contains(host, "127.0.0.1") || strings.Contains(host, "kazi"):
		return "Direct"
	case strings.Contains(host, "facebook.com") || strings.Contains(host, "fb.com") || strings.Contains(host, "m.facebook"):
		return "Facebook"
	case strings.Contains(host, "google."):
		return "Google Search"
	case strings.Contains(host, "instagram.com"):
		return "Instagram"
	case strings.Contains(host, "tiktok.com"):
		return "TikTok"
	case strings.Contains(host, "youtube.com") || strings.Contains(host, "youtu.be"):
		return "YouTube"
	case strings.Contains(host, "bing.com") || strings.Contains(host, "duckduckgo.com"):
		return "Organic Search"
	default:
		return "Referral (" + host + ")"
	}
}

func resolveVisitorGeo(r *http.Request, clientIP string) (location, country string, isBD bool) {
	cfCountry := strings.ToUpper(strings.TrimSpace(r.Header.Get("CF-IPCountry")))
	cfCity := strings.TrimSpace(r.Header.Get("CF-IPCity"))
	if cfCountry != "" && cfCountry != "XX" && cfCountry != "T1" {
		country = cfCountry
		if cfCountry == "BD" {
			country = "Bangladesh"
			isBD = true
		}
		if cfCity != "" {
			location = cfCity
		} else {
			location = country
		}
		return location, country, isBD
	}

	parsedIP := net.ParseIP(clientIP)
	if parsedIP != nil && (parsedIP.IsLoopback() || parsedIP.IsPrivate()) {
		return "Local Network", "Local", false
	}
	return "Unknown", "Unknown", false
}

func humanizePathName(pathURL string) string {
	clean := pathURL
	if idx := strings.Index(clean, "?"); idx != -1 {
		clean = clean[:idx]
	}
	switch {
	case clean == "/" || clean == "":
		return "Home"
	case strings.HasPrefix(clean, "/restaurants"):
		return "Restaurants & Menu"
	case strings.HasPrefix(clean, "/mart"):
		return "Turbo Mart"
	case strings.HasPrefix(clean, "/rides"):
		return "Rides"
	case strings.HasPrefix(clean, "/parcel"):
		return "Parcel Delivery"
	case strings.HasPrefix(clean, "/cart"):
		return "Cart & Checkout"
	case strings.HasPrefix(clean, "/track"):
		return "Order Tracking"
	case strings.HasPrefix(clean, "/orders"):
		return "My Orders"
	case strings.HasPrefix(clean, "/prime"):
		return "KAZI Prime"
	case strings.HasPrefix(clean, "/offers"):
		return "Offers & Deals"
	default:
		return clean
	}
}
