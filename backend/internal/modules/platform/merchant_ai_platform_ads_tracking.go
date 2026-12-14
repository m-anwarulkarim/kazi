package platform

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// ── Targeting definition ────────────────────────────────────────────

type adTargeting struct {
	Countries     []string `json:"countries,omitempty"` // "BD","GB","US","ALL"
	Cities        []string `json:"cities,omitempty"`
	Zones         []string `json:"zones,omitempty"`
	UserSegments  []string `json:"user_segments,omitempty"`
	TimeSlots     []string `json:"time_slots,omitempty"`      // "breakfast","lunch","afternoon","dinner","late_night"
	MinOrderValue int64    `json:"min_order_value,omitempty"` // poisha
	DeviceTypes   []string `json:"device_types,omitempty"`    // "android","ios","web"
	CuisineTypes  []string `json:"cuisine_types,omitempty"`   // "biriyani","pizza" etc.
	DaysOfWeek    []int    `json:"days_of_week,omitempty"`    // 0=Sun..6=Sat
	MaxFrequency  int      `json:"max_frequency,omitempty"`   // max impressions per user per day
	NewUsersOnly  bool     `json:"new_users_only,omitempty"`
	ReturningOnly bool     `json:"returning_only,omitempty"`
}

func parseTargeting(raw json.RawMessage) *adTargeting {
	if len(raw) == 0 || string(raw) == "null" || string(raw) == "{}" {
		return nil
	}
	var t adTargeting
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil
	}
	return &t
}

// currentTimeSlotInLoc returns the time-of-day slot for targeting in the target country's timezone.
func currentTimeSlotInLoc(loc *time.Location) string {
	if loc == nil {
		loc = time.UTC
	}
	h := time.Now().In(loc).Hour()
	switch {
	case h >= 6 && h < 11:
		return "breakfast"
	case h >= 11 && h < 15:
		return "lunch"
	case h >= 15 && h < 17:
		return "afternoon"
	case h >= 17 && h < 22:
		return "dinner"
	default:
		return "late_night"
	}
}

func (h *Handler) resolveCountryIDAndLoc(r *http.Request, countryCode string) (*uuid.UUID, *time.Location) {
	loc := time.UTC
	if countryCode == "" || countryCode == "ALL" || countryCode == "GLOBAL" {
		return nil, loc
	}
	var row struct {
		ID       uuid.UUID `gorm:"column:id"`
		Timezone string    `gorm:"column:timezone"`
	}
	if err := h.db.WithContext(r.Context()).Raw(
		`SELECT id, COALESCE(timezone, 'UTC') AS timezone FROM countries WHERE UPPER(code) = ? LIMIT 1`,
		countryCode,
	).Scan(&row).Error; err == nil && row.ID != uuid.Nil {
		if tz := strings.TrimSpace(row.Timezone); tz != "" {
			if loaded, lErr := time.LoadLocation(tz); lErr == nil {
				loc = loaded
			}
		}
		cid := row.ID
		return &cid, loc
	}
	return nil, loc
}

func containsStr(list []string, val string) bool {
	for _, v := range list {
		if strings.EqualFold(v, val) {
			return true
		}
	}
	return false
}

func containsInt(list []int, val int) bool {
	for _, v := range list {
		if v == val {
			return true
		}
	}
	return false
}

// ── Serve Active Ads (with targeting) ───────────────────────────────

func (h *Handler) ServeActiveAds(w http.ResponseWriter, r *http.Request) {
	placementParam := strings.TrimSpace(r.URL.Query().Get("type"))
	if placementParam == "" {
		placementParam = strings.TrimSpace(r.URL.Query().Get("placement"))
	}
	filterType := ""
	if placementParam != "" {
		norm, ok := normalizeAdType(placementParam)
		if !ok {
			response.Error(w, http.StatusBadRequest, "Invalid ad type filter")
			return
		}
		filterType = norm
	}

	limit := 10
	if rawLim := strings.TrimSpace(r.URL.Query().Get("limit")); rawLim != "" {
		if n, err := strconv.Atoi(rawLim); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > 25 {
		limit = 25
	}

	// Optional targeting context from query params or headers
	qCountry := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("country")))
	if qCountry == "" {
		qCountry = strings.ToUpper(strings.TrimSpace(r.Header.Get("X-Country-Code")))
	}
	if qCountry == "" {
		qCountry = strings.ToUpper(strings.TrimSpace(r.Header.Get("CF-IPCountry")))
	}
	if qCountry == "" {
		if gc := middleware.GetGeoContext(r); gc != nil && !gc.IsGlobal && gc.Source == "header" && gc.CountryCode != "" {
			qCountry = strings.ToUpper(strings.TrimSpace(gc.CountryCode))
		}
	}
	qCity := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("city")))
	qZone := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("zone")))
	qDevice := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("device")))
	qVertical := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("vertical")))
	if qVertical == "" {
		qVertical = strings.ToLower(strings.TrimSpace(r.URL.Query().Get("service")))
	}
	qLat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	qLng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	resolvedCountryID, countryLoc := h.resolveCountryIDAndLoc(r, qCountry)

	// Read admin-configured delivery radius for location filtering
	var adRadiusKm float64 = 15.0
	if qLat != 0 || qLng != 0 {
		var raw string
		if err := h.db.WithContext(r.Context()).Raw(
			"SELECT value FROM system_settings WHERE key = 'delivery-charge.max_delivery_radius_km'",
		).Scan(&raw).Error; err == nil && raw != "" {
			if v, e := strconv.ParseFloat(strings.Trim(raw, "\""), 64); e == nil && v > 0 {
				adRadiusKm = v
			}
		}
	}

	// Identify user for frequency capping
	var userID *uuid.UUID
	if uid := middleware.GetUserID(r); uid != uuid.Nil {
		u := uid
		userID = &u
	}

	type servedAd struct {
		ID                  uuid.UUID       `json:"id" gorm:"column:id"`
		AdSetID             *uuid.UUID      `json:"ad_set_id,omitempty" gorm:"column:ad_set_id"`
		AdID                *uuid.UUID      `json:"ad_id,omitempty" gorm:"column:ad_id"`
		MerchantID          *uuid.UUID      `json:"merchant_id,omitempty" gorm:"column:merchant_id"`
		MerchantName        string          `json:"merchant_name" gorm:"column:merchant_name"`
		MerchantSlug        string          `json:"merchant_slug" gorm:"column:merchant_slug"`
		LogoURL             string          `json:"logo_url" gorm:"column:logo_url"`
		BannerURL           string          `json:"banner_url" gorm:"column:banner_url"`
		RatingAvg           float64         `json:"rating_avg" gorm:"column:rating_avg"`
		RatingCount         int64           `json:"rating_count" gorm:"column:rating_count"`
		Name                string          `json:"name" gorm:"column:name"`
		Type                string          `json:"type" gorm:"column:type"`
		BidAmount           int64           `json:"bid_amount" gorm:"column:bid_amount"`
		Format              *string         `json:"format,omitempty" gorm:"column:format"`
		StylePreset         *string         `json:"style_preset,omitempty" gorm:"column:style_preset"`
		Placements          json.RawMessage `json:"placements,omitempty" gorm:"column:placements"`
		CarouselCards       json.RawMessage `json:"carousel_cards,omitempty" gorm:"column:carousel_cards"`
		Headline            *string         `json:"headline,omitempty" gorm:"column:headline"`
		Body                *string         `json:"body,omitempty" gorm:"column:body"`
		MediaURL            *string         `json:"media_url,omitempty" gorm:"column:media_url"`
		CTAText             *string         `json:"cta_text,omitempty" gorm:"column:cta_text"`
		CTALink             *string         `json:"cta_link,omitempty" gorm:"column:cta_link"`
		CurrencyCode        string          `json:"currency_code,omitempty" gorm:"column:currency_code"`
		EndsAt              *time.Time      `json:"ends_at,omitempty" gorm:"column:ends_at"`
		Targeting           json.RawMessage `json:"-" gorm:"column:targeting"`
		MerchantCountryID   *uuid.UUID      `json:"-" gorm:"column:merchant_country_id"`
		MerchantCountryCode *string         `json:"merchant_country_code,omitempty" gorm:"column:merchant_country_code"`
	}

	ads := []servedAd{}
	q := h.db.WithContext(r.Context()).Table("ad_campaigns c").
		Select(`c.id, ad.ad_set_id, ad.ad_id, c.merchant_id,
			COALESCE(m.business_name, 'KAZI SuperApp') AS merchant_name,
			COALESCE(m.slug, '') AS merchant_slug,
			COALESCE(m.logo_url, '') AS logo_url,
			COALESCE(m.cover_image_url, '') AS banner_url,
			COALESCE(m.rating_avg, 0) AS rating_avg,
			COALESCE(m.rating_count, 0) AS rating_count,
			COALESCE(c.name, '') AS name,
			COALESCE(c.type, 'sponsored_search') AS type,
			COALESCE(c.bid_amount, 0) AS bid_amount,
			ad.format, ad.style_preset, ad.placements, ad.carousel_cards, ad.headline, ad.body, ad.media_url, ad.cta_text, ad.cta_link,
			COALESCE(NULLIF(c.currency_code, ''), 'BDT') AS currency_code,
			COALESCE(ad.set_ends_at, c.ends_at) AS ends_at,
			COALESCE(ad.targeting, c.targeting) AS targeting,
			m.country_id AS merchant_country_id,
			cntry.code AS merchant_country_code`).
		Joins("LEFT JOIN merchants m ON m.id = c.merchant_id").
		Joins("LEFT JOIN countries cntry ON cntry.id = m.country_id").
		Joins(`LEFT JOIN LATERAL (
			SELECT a.id AS ad_id, a.ad_set_id, s.placements, a.format, a.style_preset, a.carousel_cards, a.headline, a.body, a.media_url, a.cta_text, a.cta_link,
			       s.targeting AS targeting, s.service_slug AS set_service_slug, s.ends_at AS set_ends_at
			FROM ads a
			LEFT JOIN ad_sets s ON s.id = a.ad_set_id
			WHERE a.campaign_id = c.id
			  AND a.status = 'active'
			  AND (s.id IS NULL OR (
			       s.status = 'active'
			       AND (
			           s.budget IS NULL OR s.budget <= 0
			           OR (COALESCE(s.budget_type, 'daily') = 'daily' AND COALESCE((SELECT ds.spent FROM ad_daily_spend ds WHERE ds.ad_set_id = s.id AND ds.spend_date = CURRENT_DATE), 0) < s.budget)
			           OR (COALESCE(s.budget_type, 'daily') <> 'daily' AND s.spent < s.budget)
			       )
			       AND (s.starts_at IS NULL OR s.starts_at <= now())
			       AND (s.ends_at IS NULL OR s.ends_at >= now())
			  ))
			ORDER BY a.created_at DESC LIMIT 1
		) ad ON true`).
		Where("c.status = 'active' AND COALESCE(c.approval_status, 'approved') = 'approved' AND (c.budget_total IS NULL OR c.budget_total = 0 OR c.spent_total < c.budget_total)").
		Where("(c.starts_at IS NULL OR c.starts_at <= now()) AND (c.ends_at IS NULL OR c.ends_at >= now())")

	if resolvedCountryID != nil {
		q = q.Where("(c.country_id IS NULL OR c.country_id = ?)", *resolvedCountryID)
	}
	if qVertical != "" {
		q = q.Where("(COALESCE(NULLIF(ad.set_service_slug, ''), NULLIF(c.service_slug, '')) IS NULL OR LOWER(COALESCE(NULLIF(ad.set_service_slug, ''), c.service_slug)) = ?)", qVertical)
	}
	if filterType != "" {
		q = q.Where("(c.type = ? OR (ad.placements IS NOT NULL AND jsonb_exists(ad.placements, ?)))", filterType, filterType)
	}

	// Fetch more than limit so we can filter by targeting in-memory
	fetchLimit := limit * 3
	if fetchLimit > 75 {
		fetchLimit = 75
	}
	if err := q.Order("c.bid_amount DESC, c.created_at DESC").Limit(fetchLimit).Scan(&ads).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load active ads")
		return
	}
	if ads == nil {
		ads = []servedAd{}
	}

	// Build frequency cap map: campaign_id -> impressions today for this user
	freqMap := map[uuid.UUID]int64{}
	if userID != nil && len(ads) > 0 {
		type freqRow struct {
			CampaignID uuid.UUID `gorm:"column:campaign_id"`
			Cnt        int64     `gorm:"column:cnt"`
		}
		var rows []freqRow
		campIDs := make([]uuid.UUID, len(ads))
		for i, a := range ads {
			campIDs[i] = a.ID
		}
		_ = h.db.WithContext(r.Context()).Raw(`
			SELECT campaign_id, COUNT(*) AS cnt
			FROM ad_impressions
			WHERE user_id = ? AND campaign_id IN ? AND created_at >= CURRENT_DATE
			GROUP BY campaign_id`, *userID, campIDs).Scan(&rows).Error
		for _, row := range rows {
			freqMap[row.CampaignID] = row.Cnt
		}
	}

	// Apply targeting filter using the resolved country's IANA timezone
	now := time.Now().In(countryLoc)
	slot := currentTimeSlotInLoc(countryLoc)
	weekday := int(now.Weekday()) // 0=Sun..6=Sat

	type outputAd struct {
		ID            uuid.UUID       `json:"id"`
		AdSetID       *uuid.UUID      `json:"ad_set_id,omitempty"`
		AdID          *uuid.UUID      `json:"ad_id,omitempty"`
		MerchantID    *uuid.UUID      `json:"merchant_id,omitempty"`
		MerchantName  string          `json:"merchant_name"`
		MerchantSlug  string          `json:"merchant_slug"`
		LogoURL       string          `json:"logo_url"`
		BannerURL     string          `json:"banner_url"`
		RatingAvg     float64         `json:"rating_avg"`
		RatingCount   int64           `json:"rating_count"`
		Name          string          `json:"name"`
		Type          string          `json:"type"`
		BidAmount     int64           `json:"bid_amount"`
		Format        *string         `json:"format,omitempty"`
		StylePreset   *string         `json:"style_preset,omitempty"`
		Placements    []string        `json:"placements,omitempty"`
		CarouselCards json.RawMessage `json:"carousel_cards,omitempty"`
		Headline      *string         `json:"headline,omitempty"`
		Body          *string         `json:"body,omitempty"`
		MediaURL      *string         `json:"media_url,omitempty"`
		CTAText       *string         `json:"cta_text,omitempty"`
		CTALink       *string         `json:"cta_link,omitempty"`
		CurrencyCode  string          `json:"currency_code,omitempty"`
		EndsAt        *time.Time      `json:"ends_at,omitempty"`
	}

	type fallbackAd struct {
		ad     outputAd
		distKm float64
	}
	primary := make([]outputAd, 0, limit)
	fallback := make([]fallbackAd, 0)

	for _, a := range ads {
		if len(primary) >= limit {
			break
		}

		tgt := parseTargeting(a.Targeting)
		if tgt != nil {
			// Country filter (explicit targeting)
			if len(tgt.Countries) > 0 && !containsStr(tgt.Countries, "ALL") && !containsStr(tgt.Countries, "GLOBAL") {
				if qCountry == "" || !containsStr(tgt.Countries, qCountry) {
					continue
				}
			} else if len(tgt.Countries) == 0 && a.MerchantCountryCode != nil && *a.MerchantCountryCode != "" {
				// Implicit merchant country fallback: lock store ads to store's country
				if qCountry != "" && !strings.EqualFold(*a.MerchantCountryCode, qCountry) {
					continue
				}
			}
			// City filter (strict: city-targeted ads never leak when city is missing or mismatched)
			if len(tgt.Cities) > 0 && !containsStr(tgt.Cities, "ALL") {
				if qCity == "" || !containsStr(tgt.Cities, qCity) {
					continue
				}
			}
			// Zone filter (strict: zone-targeted ads never leak when zone is missing or mismatched)
			if len(tgt.Zones) > 0 && !containsStr(tgt.Zones, "ALL") {
				if qZone == "" || !containsStr(tgt.Zones, qZone) {
					continue
				}
			}
			// Device filter
			if len(tgt.DeviceTypes) > 0 && qDevice != "" && !containsStr(tgt.DeviceTypes, qDevice) {
				continue
			}
			// Time slot filter
			if len(tgt.TimeSlots) > 0 && !containsStr(tgt.TimeSlots, slot) {
				continue
			}
			// Day of week filter
			if len(tgt.DaysOfWeek) > 0 && !containsInt(tgt.DaysOfWeek, weekday) {
				continue
			}
			// Frequency cap
			if tgt.MaxFrequency > 0 && userID != nil {
				if cnt, ok := freqMap[a.ID]; ok && cnt >= int64(tgt.MaxFrequency) {
					continue
				}
			}
		} else if a.MerchantCountryCode != nil && *a.MerchantCountryCode != "" {
			// No targeting JSON provided: default to merchant's country
			if qCountry != "" && !strings.EqualFold(*a.MerchantCountryCode, qCountry) {
				continue
			}
		}

		// Location-based filter: prioritize merchant ads within adRadiusKm, but if the merchant
		// belongs to the requested country, retain it as a country-scoped fallback when < 4 ads
		// are within the strict radius (e.g. London -> Romford 25.8km, Dhaka -> Domar).
		isFallback := false
		var merchantDist float64 = -1
		if a.MerchantID != nil && (qLat != 0 || qLng != 0) {
			err := h.db.WithContext(r.Context()).Raw(`
				SELECT CASE WHEN location IS NOT NULL THEN
					ST_Distance(location::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography) / 1000.0
				ELSE -1 END FROM merchants WHERE id = ?`, qLng, qLat, *a.MerchantID).Scan(&merchantDist).Error
			if err == nil && (merchantDist < 0 || merchantDist > adRadiusKm) {
				matchesCountry := (resolvedCountryID != nil && a.MerchantCountryID != nil && *a.MerchantCountryID == *resolvedCountryID) ||
					(qCountry != "" && a.MerchantCountryCode != nil && strings.EqualFold(*a.MerchantCountryCode, qCountry))
				if !matchesCountry {
					continue
				}
				isFallback = true
			}
		}

		var placements []string
		if len(a.Placements) > 0 && string(a.Placements) != "null" {
			_ = json.Unmarshal(a.Placements, &placements)
		}

		outAd := outputAd{
			ID:            a.ID,
			AdSetID:       a.AdSetID,
			AdID:          a.AdID,
			MerchantID:    a.MerchantID,
			MerchantName:  a.MerchantName,
			MerchantSlug:  a.MerchantSlug,
			LogoURL:       a.LogoURL,
			BannerURL:     a.BannerURL,
			RatingAvg:     a.RatingAvg,
			RatingCount:   a.RatingCount,
			Name:          a.Name,
			Type:          a.Type,
			BidAmount:     a.BidAmount,
			Format:        a.Format,
			StylePreset:   a.StylePreset,
			Placements:    placements,
			CarouselCards: a.CarouselCards,
			Headline:      a.Headline,
			Body:          a.Body,
			MediaURL:      a.MediaURL,
			CTAText:       a.CTAText,
			CTALink:       a.CTALink,
			CurrencyCode:  a.CurrencyCode,
			EndsAt:        a.EndsAt,
		}
		if isFallback {
			fallback = append(fallback, fallbackAd{ad: outAd, distKm: merchantDist})
		} else {
			primary = append(primary, outAd)
		}
	}

	result := primary
	if len(result) < 4 && len(result) < limit && len(fallback) > 0 {
		sort.SliceStable(fallback, func(i, j int) bool {
			di, dj := fallback[i].distKm, fallback[j].distKm
			if di < 0 && dj < 0 {
				return false
			}
			if di < 0 {
				return false
			}
			if dj < 0 {
				return true
			}
			return di < dj
		})
		for _, fb := range fallback {
			if len(result) >= limit {
				break
			}
			result = append(result, fb.ad)
		}
	}
	response.Success(w, http.StatusOK, "Active ad campaigns", result)
}

// ── Event Tracking ──────────────────────────────────────────────────

func (h *Handler) RecordMerchantAdEvent(w http.ResponseWriter, r *http.Request) {
	mid := h.resolveMerchantID(r)
	if mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Merchant not found")
		return
	}
	h.handleAdEventTracking(w, r, &mid)
}

func (h *Handler) TrackPublicAdEvent(w http.ResponseWriter, r *http.Request) {
	h.handleAdEventTracking(w, r, nil)
}

func (h *Handler) handleAdEventTracking(w http.ResponseWriter, r *http.Request, ownerMerchantID *uuid.UUID) {
	campaignID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid campaign ID")
		return
	}

	var req struct {
		EventType string     `json:"event_type"`
		Event     string     `json:"event"`
		Type      string     `json:"type"`
		Placement string     `json:"placement"`
		AdSetID   *uuid.UUID `json:"ad_set_id"`
		AdID      *uuid.UUID `json:"ad_id"`
		Count     int        `json:"count"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	evType := strings.ToLower(strings.TrimSpace(req.EventType))
	if evType == "" {
		evType = strings.ToLower(strings.TrimSpace(req.Event))
	}
	if evType == "" {
		evType = strings.ToLower(strings.TrimSpace(req.Type))
	}
	switch evType {
	case "impression", "click", "conversion":
	default:
		response.Error(w, http.StatusBadRequest, "event_type must be one of: impression, click, conversion")
		return
	}

	if ownerMerchantID == nil && evType == "conversion" {
		response.Error(w, http.StatusForbidden, "Public conversion events are not allowed; conversions are attributed server-side on order placement")
		return
	}

	count := req.Count
	if ownerMerchantID == nil {
		// Public tracking always records a single event per request (prevents count-amplification drain)
		count = 1
	} else {
		if count <= 0 {
			count = 1
		}
		if count > 50 {
			count = 50
		}
	}

	var userPtr *uuid.UUID
	if uid := middleware.GetUserID(r); uid != uuid.Nil {
		u := uid
		userPtr = &u
	}

	// Lightweight Redis deduplication for public impression/click tracking (graceful fallback if Redis is nil)
	if ownerMerchantID == nil && h.rdb != nil && (evType == "click" || evType == "impression") {
		actorKey := ""
		if userPtr != nil {
			actorKey = "u:" + userPtr.String()
		} else {
			ip := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-For"), ",")[0])
			if ip == "" {
				ip = strings.TrimSpace(r.Header.Get("X-Real-IP"))
			}
			if ip == "" {
				ip = strings.TrimSpace(r.RemoteAddr)
			}
			actorKey = "ip:" + ip
		}
		ttl := 60 * time.Second
		if evType == "click" {
			ttl = 10 * time.Second
		}
		dedupKey := "ad_evt:" + campaignID.String() + ":" + evType + ":" + actorKey
		if ok, rErr := h.rdb.SetNX(r.Context(), dedupKey, "1", ttl).Result(); rErr == nil && !ok {
			response.Success(w, http.StatusOK, "Ad event deduplicated", map[string]interface{}{
				"campaign_id":  campaignID,
				"event_type":   evType,
				"deduplicated": true,
			})
			return
		}
	}

	var out struct {
		CampaignID  uuid.UUID
		ClickID     *uuid.UUID
		EventType   string
		Count       int
		CostAdded   int64
		SpentTotal  int64
		BudgetTotal int64
		Status      string
		Exhausted   bool
	}

	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var camp struct {
			ID          uuid.UUID  `gorm:"column:id"`
			MerchantID  *uuid.UUID `gorm:"column:merchant_id"`
			Type        string     `gorm:"column:type"`
			BudgetTotal int64      `gorm:"column:budget_total"`
			SpentTotal  int64      `gorm:"column:spent_total"`
			BidAmount   int64      `gorm:"column:bid_amount"`
			Status      string     `gorm:"column:status"`
		}
		lockSQL := `SELECT id, merchant_id, COALESCE(type, 'sponsored_search') AS type,
			COALESCE(budget_total, 0) AS budget_total, COALESCE(spent_total, 0) AS spent_total,
			COALESCE(bid_amount, 0) AS bid_amount, COALESCE(status, 'draft') AS status
			FROM ad_campaigns WHERE id = ?`
		args := []interface{}{campaignID}
		if ownerMerchantID != nil {
			lockSQL += ` AND merchant_id = ?`
			args = append(args, *ownerMerchantID)
		}
		lockSQL += ` FOR UPDATE`
		if err := tx.Raw(lockSQL, args...).Take(&camp).Error; err != nil {
			return err
		}

		// Public tracking only accepts active campaigns
		if ownerMerchantID == nil && camp.Status != "active" {
			return errors.New("campaign_not_active")
		}

		placement := strings.TrimSpace(req.Placement)
		if placement == "" {
			placement = camp.Type
		}
		if len(placement) > 30 {
			placement = placement[:30]
		}

		// Resolve ad_set_id & ad_id when not explicitly provided so Level-2 & Level-3 metrics stay accurate
		adSetPtr := req.AdSetID
		adPtr := req.AdID
		if adPtr == nil || adSetPtr == nil {
			var linked struct {
				AdID    *uuid.UUID `gorm:"column:id"`
				AdSetID *uuid.UUID `gorm:"column:ad_set_id"`
			}
			_ = tx.Table("ads").Select("id, ad_set_id").Where("campaign_id = ?", camp.ID).Order("created_at DESC").Limit(1).Scan(&linked).Error
			if adPtr == nil && linked.AdID != nil {
				adPtr = linked.AdID
			}
			if adSetPtr == nil && linked.AdSetID != nil {
				adSetPtr = linked.AdSetID
			}
		}

		// Lock linked ad_set (if any) to compute bid model & deduct ad_set spend atomically
		var adSet struct {
			ID            uuid.UUID `gorm:"column:id"`
			BidModel      string    `gorm:"column:bid_model"`
			BidAmount     int64     `gorm:"column:bid_amount"`
			BudgetType    string    `gorm:"column:budget_type"`
			Budget        int64     `gorm:"column:budget"`
			Spent         int64     `gorm:"column:spent"`
			CPMAccumMilli int64     `gorm:"column:cpm_accum_milli"`
			Status        string    `gorm:"column:status"`
		}
		hasAdSet := false
		if adSetPtr != nil && *adSetPtr != uuid.Nil {
			if err := tx.Raw(
				`SELECT id, COALESCE(bid_model, 'cpc') AS bid_model, COALESCE(bid_amount, 0) AS bid_amount,
				        COALESCE(budget_type, 'daily') AS budget_type,
				        COALESCE(budget, 0) AS budget, COALESCE(spent, 0) AS spent,
				        COALESCE(cpm_accum_milli, 0) AS cpm_accum_milli,
				        COALESCE(status, 'active') AS status
				 FROM ad_sets WHERE id = ? FOR UPDATE`,
				*adSetPtr,
			).Take(&adSet).Error; err == nil && adSet.ID != uuid.Nil {
				hasAdSet = true
			}
		}

		clicked := evType == "click"
		converted := evType == "conversion"
		effectiveBid := camp.BidAmount
		bidModel := "cpc"
		existingAccum := int64(0)
		if hasAdSet {
			if adSet.BidAmount > 0 {
				effectiveBid = adSet.BidAmount
			}
			if strings.TrimSpace(adSet.BidModel) != "" {
				bidModel = strings.ToLower(strings.TrimSpace(adSet.BidModel))
			}
			existingAccum = adSet.CPMAccumMilli
		}

		totalCostAdded, perEventCost, nextCPMAccum := ComputeAdEventBilling(bidModel, evType, effectiveBid, count, existingAccum)

		var firstClickID *uuid.UUID
		for i := 0; i < count; i++ {
			impID := uuid.New()
			rowCost := perEventCost
			if i == count-1 && totalCostAdded > perEventCost*int64(count) {
				rowCost += totalCostAdded - perEventCost*int64(count)
			}
			if err := tx.Exec(`
				INSERT INTO ad_impressions (id, campaign_id, ad_set_id, ad_id, user_id, placement, clicked, converted, cost, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, now())`,
				impID, camp.ID, adSetPtr, adPtr, userPtr, placement, clicked, converted, rowCost,
			).Error; err != nil {
				return err
			}
			if clicked && firstClickID == nil {
				idCopy := impID
				firstClickID = &idCopy
			}
		}

		newSpent := camp.SpentTotal + totalCostAdded
		newStatus := camp.Status
		exhausted := false

		if totalCostAdded > 0 {
			if camp.BudgetTotal > 0 && newSpent >= camp.BudgetTotal {
				newStatus = "exhausted"
				exhausted = true
			}
			if err := tx.Exec(`
				UPDATE ad_campaigns
				SET spent_total = ?, status = ?, updated_at = now()
				WHERE id = ?`,
				newSpent, newStatus, camp.ID,
			).Error; err != nil {
				return err
			}
		}

		if hasAdSet && (totalCostAdded > 0 || nextCPMAccum != existingAccum) {
			newSetSpent := adSet.Spent + totalCostAdded
			newSetStatus := adSet.Status
			// Only lifetime ad_sets permanently complete when cumulative spend reaches budget;
			// daily ad_sets track per-day spend in ad_daily_spend and reset automatically each day.
			if strings.ToLower(adSet.BudgetType) != "daily" && adSet.Budget > 0 && newSetSpent >= adSet.Budget {
				newSetStatus = "completed"
			}
			if err := tx.Exec(`
				UPDATE ad_sets
				SET spent = ?, cpm_accum_milli = ?, status = ?, updated_at = now()
				WHERE id = ?`,
				newSetSpent, nextCPMAccum, newSetStatus, adSet.ID,
			).Error; err != nil {
				return err
			}
			if totalCostAdded > 0 && strings.ToLower(adSet.BudgetType) == "daily" {
				if err := tx.Exec(`
					INSERT INTO ad_daily_spend (ad_set_id, spend_date, spent, updated_at)
					VALUES (?, CURRENT_DATE, ?, now())
					ON CONFLICT (ad_set_id, spend_date)
					DO UPDATE SET spent = ad_daily_spend.spent + EXCLUDED.spent, updated_at = now()`,
					adSet.ID, totalCostAdded,
				).Error; err != nil {
					return err
				}
			}
		}

		out.CampaignID = camp.ID
		out.ClickID = firstClickID
		out.EventType = evType
		out.Count = count
		out.CostAdded = totalCostAdded
		out.SpentTotal = newSpent
		out.BudgetTotal = camp.BudgetTotal
		out.Status = newStatus
		out.Exhausted = exhausted
		return nil
	})
	if txErr != nil {
		if errors.Is(txErr, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Ad campaign not found")
			return
		}
		if txErr.Error() == "campaign_not_active" {
			response.Error(w, http.StatusConflict, "Ad campaign is not active")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to record ad event: "+txErr.Error())
		return
	}

	resp := map[string]interface{}{
		"campaign_id":  out.CampaignID,
		"event_type":   out.EventType,
		"count":        out.Count,
		"cost_added":   out.CostAdded,
		"spent_total":  out.SpentTotal,
		"budget_total": out.BudgetTotal,
		"status":       out.Status,
		"exhausted":    out.Exhausted,
	}
	if out.ClickID != nil {
		resp["click_id"] = out.ClickID.String()
	}
	response.Success(w, http.StatusCreated, "Ad event recorded", resp)
}

// ComputeAdEventBilling calculates exact minor-unit billing for CPM, CPC, and CPA models.
// - CPM bills ONLY on impressions using milli-paisa accumulation (zero sub-1000 rounding overcharge, never bills clicks).
// - CPC bills ONLY on clicks.
// - CPA bills ONLY on verified conversions.
func ComputeAdEventBilling(bidModel, eventType string, bidAmount int64, count int, existingCPMAccumMilli int64) (totalCost int64, perEventCost int64, nextCPMAccumMilli int64) {
	nextCPMAccumMilli = existingCPMAccumMilli
	if bidAmount <= 0 || count <= 0 {
		return 0, 0, nextCPMAccumMilli
	}
	bm := strings.ToLower(strings.TrimSpace(bidModel))
	ev := strings.ToLower(strings.TrimSpace(eventType))
	switch bm {
	case "cpm":
		if ev != "impression" {
			return 0, 0, nextCPMAccumMilli
		}
		totalMilli := existingCPMAccumMilli + (bidAmount * int64(count))
		totalCost = totalMilli / 1000
		nextCPMAccumMilli = totalMilli % 1000
		if count > 0 {
			perEventCost = totalCost / int64(count)
		}
		return totalCost, perEventCost, nextCPMAccumMilli
	case "cpa":
		if ev != "conversion" {
			return 0, 0, nextCPMAccumMilli
		}
		return bidAmount * int64(count), bidAmount, nextCPMAccumMilli
	default: // "cpc"
		if ev != "click" {
			return 0, 0, nextCPMAccumMilli
		}
		return bidAmount * int64(count), bidAmount, nextCPMAccumMilli
	}
}
