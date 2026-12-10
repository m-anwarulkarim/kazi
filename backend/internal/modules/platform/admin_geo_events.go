package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/notification"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// ensureGeoEventsTable creates the geo_marketing_events table with indexes if not present.
func (h *Handler) ensureGeoEventsTable(ctx context.Context) {
	_ = h.db.WithContext(ctx).AutoMigrate(&models.GeoMarketingEvent{})
}

// GetAdminGeoEventsOverview returns overall statistics, recent events, and live crowd hotspots (Method 1 + 3).
func (h *Handler) GetAdminGeoEventsOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	h.ensureGeoEventsTable(ctx)

	var stats struct {
		TotalEvents int64 `json:"total_events"`
		ActiveToday int64 `json:"active_today"`
		TotalSent   int64 `json:"total_sent"`
	}

	nowLocal := time.Now().In(middleware.GetLocationFromContext(ctx))
	todayStart := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, nowLocal.Location())

	_ = h.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) AS total_events,
			COUNT(*) FILTER (WHERE created_at >= ?) AS active_today,
			COALESCE(SUM(sent_count), 0) AS total_sent
		FROM geo_marketing_events
	`, todayStart).Scan(&stats)

	var events []models.GeoMarketingEvent
	_ = h.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(30).
		Find(&events).Error
	if events == nil {
		events = []models.GeoMarketingEvent{}
	}

	// Method 3: Live Crowd Hotspots across zones computed using PostGIS centroids & active orders
	type CrowdHotspot struct {
		ZoneID         uuid.UUID `json:"zone_id"`
		ZoneName       string    `json:"zone_name"`
		Latitude       float64   `json:"latitude"`
		Longitude      float64   `json:"longitude"`
		ActiveOrders   int       `json:"active_orders"`
		AudienceCount  int       `json:"audience_count"`
		DemandScore    float64   `json:"demand_score"`
		SurgeLevel     string    `json:"surge_level"`
		RecommendedMsg string    `json:"recommended_msg"`
	}

	var rawHotspots []struct {
		ZoneID        uuid.UUID `gorm:"column:zone_id"`
		ZoneName      string    `gorm:"column:zone_name"`
		Lat           float64   `gorm:"column:lat"`
		Lng           float64   `gorm:"column:lng"`
		ActiveOrders  int       `gorm:"column:active_orders"`
		AudienceCount int       `gorm:"column:audience_count"`
	}

	_ = h.db.WithContext(ctx).Raw(`
		WITH zone_centroids AS (
			SELECT
				z.id,
				z.name,
				ST_Y(ST_Centroid(z.boundary::geometry)) AS lat,
				ST_X(ST_Centroid(z.boundary::geometry)) AS lng,
				ST_Centroid(z.boundary::geometry)::geography AS centroid_geog
			FROM zones z
			WHERE z.is_active = true AND z.boundary IS NOT NULL
		)
		SELECT
			zc.id AS zone_id,
			zc.name AS zone_name,
			zc.lat,
			zc.lng,
			(
				SELECT COUNT(*)::int
				FROM orders o
				WHERE o.status IN ('pending', 'confirmed', 'preparing', 'ready', 'picked_up', 'on_the_way')
				  AND o.delivery_location IS NOT NULL
				  AND ST_DWithin(o.delivery_location, zc.centroid_geog, 3500)
			) AS active_orders,
			(
				SELECT COUNT(DISTINCT u.id)::int
				FROM users u
				LEFT JOIN user_taste_profiles tp ON tp.user_id = u.id
				LEFT JOIN user_addresses ua ON ua.user_id = u.id AND ua.is_default = true
				WHERE u.deleted_at IS NULL
				  AND (
					(tp.last_lat IS NOT NULL AND ST_DWithin(ST_SetSRID(ST_MakePoint(tp.last_lng, tp.last_lat), 4326)::geography, zc.centroid_geog, 3500))
					OR
					(ua.location IS NOT NULL AND ST_DWithin(ua.location, zc.centroid_geog, 3500))
				  )
			) AS audience_count
		FROM zone_centroids zc
		ORDER BY active_orders DESC
		LIMIT 8
	`).Scan(&rawHotspots)

	hotspots := make([]CrowdHotspot, 0, len(rawHotspots))
	for _, rh := range rawHotspots {
		score := float64(rh.ActiveOrders*15 + rh.AudienceCount*2)
		if score > 99.0 {
			score = 99.0
		}
		surgeLevel := "Normal"
		recMsg := fmt.Sprintf("Special hot food deals in %s! Order now for 30-minute delivery.", rh.ZoneName)
		if rh.ActiveOrders >= 4 || score >= 50 {
			surgeLevel = "High Surge"
			recMsg = fmt.Sprintf("Busy crowd in %s! Order your favorite food now.", rh.ZoneName)
		} else if rh.ActiveOrders >= 2 {
			surgeLevel = "Moderate"
		}

		hotspots = append(hotspots, CrowdHotspot{
			ZoneID:         rh.ZoneID,
			ZoneName:       rh.ZoneName,
			Latitude:       rh.Lat,
			Longitude:      rh.Lng,
			ActiveOrders:   rh.ActiveOrders,
			AudienceCount:  rh.AudienceCount,
			DemandScore:    score,
			SurgeLevel:     surgeLevel,
			RecommendedMsg: recMsg,
		})
	}

	response.Success(w, http.StatusOK, "Geo-events overview fetched", map[string]interface{}{
		"stats":    stats,
		"events":   events,
		"hotspots": hotspots,
	})
}

// EstimateGeoEventAudience calculates distinct users and devices within the given radius (Method 1).
func (h *Handler) EstimateGeoEventAudience(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req struct {
		Latitude     float64 `json:"latitude"`
		Longitude    float64 `json:"longitude"`
		RadiusMeters float64 `json:"radius_meters"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if req.Latitude == 0 && req.Longitude == 0 {
		req.Latitude = 23.8103
		req.Longitude = 90.4125
	}
	if req.RadiusMeters <= 0 {
		req.RadiusMeters = 2000 // default 2km
	}

	var res struct {
		TotalUsers  int64 `gorm:"column:total_users"`
		TotalTokens int64 `gorm:"column:total_tokens"`
	}

	_ = h.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(DISTINCT u.id) AS total_users,
			COUNT(DISTINCT pt.token) AS total_tokens
		FROM users u
		LEFT JOIN push_tokens pt ON pt.user_id = u.id AND pt.is_active = true
		LEFT JOIN user_taste_profiles tp ON tp.user_id = u.id
		LEFT JOIN user_addresses ua ON ua.user_id = u.id AND ua.is_default = true
		WHERE u.deleted_at IS NULL
		  AND (
			(tp.last_lat IS NOT NULL AND tp.last_lng IS NOT NULL AND ST_DWithin(ST_SetSRID(ST_MakePoint(tp.last_lng, tp.last_lat), 4326)::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?))
			OR
			(ua.location IS NOT NULL AND ST_DWithin(ua.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?))
		  )
	`, req.Longitude, req.Latitude, req.RadiusMeters, req.Longitude, req.Latitude, req.RadiusMeters).Scan(&res)

	// Fetch top restaurants in this radius to give smart context
	var nearbyMerchants []struct {
		ID   uuid.UUID `json:"id"`
		Name string    `json:"name"`
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT m.id, m.business_name AS name
		FROM merchants m
		WHERE m.status = 'active'
		  AND m.deleted_at IS NULL
		  AND m.location IS NOT NULL
		  AND ST_DWithin(m.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?)
		LIMIT 5
	`, req.Longitude, req.Latitude, req.RadiusMeters).Scan(&nearbyMerchants)

	response.Success(w, http.StatusOK, "Audience estimated", map[string]interface{}{
		"estimated_users":  res.TotalUsers,
		"active_devices":   res.TotalTokens,
		"radius_meters":    req.RadiusMeters,
		"nearby_merchants": nearbyMerchants,
	})
}

// CreateAdminGeoEvent handles creating a new event and optionally immediately dispatching it.
func (h *Handler) CreateAdminGeoEvent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	h.ensureGeoEventsTable(ctx)

	var req struct {
		Title          string  `json:"title"`
		Body           string  `json:"body"`
		ImageURL       *string `json:"image_url"`
		Latitude       float64 `json:"latitude"`
		Longitude      float64 `json:"longitude"`
		RadiusMeters   float64 `json:"radius_meters"`
		TargetAudience string  `json:"target_audience"`
		CouponCode     *string `json:"coupon_code"`
		DispatchNow    bool    `json:"dispatch_now"`
		StartsAt       *string `json:"starts_at"`
		EndsAt         *string `json:"ends_at"`
		Source         string  `json:"source"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Body = strings.TrimSpace(req.Body)
	if req.Title == "" || req.Body == "" {
		response.Error(w, http.StatusBadRequest, "Title and Body are required")
		return
	}
	if req.Latitude == 0 && req.Longitude == 0 {
		req.Latitude = 23.8103
		req.Longitude = 90.4125
	}
	if req.RadiusMeters <= 0 {
		req.RadiusMeters = 2000
	}
	if req.TargetAudience == "" {
		req.TargetAudience = "all"
	}
	if req.Source == "" {
		req.Source = "manual_admin"
	}

	adminID := middleware.GetUserID(r)
	var adminPtr *uuid.UUID
	if adminID != uuid.Nil {
		adminPtr = &adminID
	}

	status := "draft"
	if req.DispatchNow {
		status = "active"
	}

	evt := models.GeoMarketingEvent{
		ID:             uuid.New(),
		Title:          req.Title,
		Body:           req.Body,
		ImageURL:       req.ImageURL,
		Latitude:       req.Latitude,
		Longitude:      req.Longitude,
		RadiusMeters:   req.RadiusMeters,
		TargetAudience: req.TargetAudience,
		CouponCode:     req.CouponCode,
		Source:         req.Source,
		Status:         status,
		CreatedBy:      adminPtr,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := h.db.WithContext(ctx).Create(&evt).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save geo event: "+err.Error())
		return
	}

	h.writeAudit(r, "admin.geo_event.create", "geo_marketing_event", evt.ID.String(), map[string]interface{}{
		"title":        evt.Title,
		"radius":       evt.RadiusMeters,
		"dispatch_now": req.DispatchNow,
	})

	if req.DispatchNow {
		go func() {
			_, _, _ = h.executeGeoEventDispatch(context.Background(), evt.ID)
		}()
	}

	response.Success(w, http.StatusCreated, "Geo-marketing event created successfully", evt)
}

// DispatchAdminGeoEvent executes immediate broadcast delivery for an existing event.
func (h *Handler) DispatchAdminGeoEvent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	eventIDStr := chi.URLParam(r, "id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid event ID")
		return
	}

	sentCount, targetCount, err := h.executeGeoEventDispatch(ctx, eventID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Dispatch failed: "+err.Error())
		return
	}

	h.writeAudit(r, "admin.geo_event.dispatch", "geo_marketing_event", eventID.String(), map[string]interface{}{
		"sent_count":   sentCount,
		"target_count": targetCount,
	})

	response.Success(w, http.StatusOK, fmt.Sprintf("Notification dispatch complete! Targeted: %d, Sent: %d", targetCount, sentCount), map[string]interface{}{
		"event_id":     eventID,
		"target_count": targetCount,
		"sent_count":   sentCount,
	})
}

// TriggerCrowdSpikePromo allows 1-click broadcast on detected hotspots (Method 3).
func (h *Handler) TriggerCrowdSpikePromo(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	h.ensureGeoEventsTable(ctx)

	var req struct {
		ZoneName     string  `json:"zone_name"`
		Latitude     float64 `json:"latitude"`
		Longitude    float64 `json:"longitude"`
		RadiusMeters float64 `json:"radius_meters"`
		Title        string  `json:"title"`
		Body         string  `json:"body"`
		CouponCode   *string `json:"coupon_code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if req.Title == "" {
		req.Title = fmt.Sprintf("Special crowd deal in %s!", req.ZoneName)
	}
	if req.Body == "" {
		req.Body = "Great food deals are available near you right now. Order now for the fastest delivery!"
	}
	if req.RadiusMeters <= 0 {
		req.RadiusMeters = 3000
	}

	adminID := middleware.GetUserID(r)
	var adminPtr *uuid.UUID
	if adminID != uuid.Nil {
		adminPtr = &adminID
	}

	evt := models.GeoMarketingEvent{
		ID:             uuid.New(),
		Title:          req.Title,
		Body:           req.Body,
		Latitude:       req.Latitude,
		Longitude:      req.Longitude,
		RadiusMeters:   req.RadiusMeters,
		TargetAudience: "all",
		CouponCode:     req.CouponCode,
		Source:         "crowd_spike_auto",
		Status:         "active",
		CreatedBy:      adminPtr,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := h.db.WithContext(ctx).Create(&evt).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create hotspot event")
		return
	}

	sent, targeted, dispErr := h.executeGeoEventDispatch(ctx, evt.ID)
	if dispErr != nil {
		response.Error(w, http.StatusInternalServerError, "Dispatched with partial error: "+dispErr.Error())
		return
	}

	response.Success(w, http.StatusOK, fmt.Sprintf("Hotspot event broadcast complete! Push notifications sent to %d users.", sent), map[string]interface{}{
		"event_id":     evt.ID,
		"sent_count":   sent,
		"target_count": targeted,
	})
}

// executeGeoEventDispatch queries users within proximity and sends FCM + In-App notifications.
func (h *Handler) executeGeoEventDispatch(ctx context.Context, eventID uuid.UUID) (int, int, error) {
	var evt models.GeoMarketingEvent
	if err := h.db.WithContext(ctx).First(&evt, "id = ?", eventID).Error; err != nil {
		return 0, 0, err
	}

	// 1. PostGIS proximity query: find all matching user IDs and active FCM push tokens
	type MatchedRecipient struct {
		UserID    uuid.UUID `gorm:"column:user_id"`
		FullName  string    `gorm:"column:full_name"`
		PushToken *string   `gorm:"column:push_token"`
	}

	var rows []MatchedRecipient
	_ = h.db.WithContext(ctx).Raw(`
		SELECT DISTINCT
			u.id AS user_id,
			COALESCE(u.full_name, 'Customer') AS full_name,
			pt.token AS push_token
		FROM users u
		LEFT JOIN push_tokens pt ON pt.user_id = u.id AND pt.is_active = true
		LEFT JOIN user_taste_profiles tp ON tp.user_id = u.id
		LEFT JOIN user_addresses ua ON ua.user_id = u.id AND ua.is_default = true
		WHERE u.deleted_at IS NULL
		  AND (
			(tp.last_lat IS NOT NULL AND tp.last_lng IS NOT NULL AND ST_DWithin(ST_SetSRID(ST_MakePoint(tp.last_lng, tp.last_lat), 4326)::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?))
			OR
			(ua.location IS NOT NULL AND ST_DWithin(ua.location, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?))
		  )
		LIMIT 1500
	`, evt.Longitude, evt.Latitude, evt.RadiusMeters, evt.Longitude, evt.Latitude, evt.RadiusMeters).Scan(&rows)

	if len(rows) == 0 {
		now := time.Now()
		_ = h.db.WithContext(ctx).Model(&evt).Updates(map[string]interface{}{
			"status":        "completed",
			"target_count":  0,
			"sent_count":    0,
			"dispatched_at": &now,
		})
		return 0, 0, nil
	}

	targetUsers := make(map[uuid.UUID]string)
	var tokens []string
	seenTokens := make(map[string]bool)

	for _, r := range rows {
		targetUsers[r.UserID] = r.FullName
		if r.PushToken != nil && strings.TrimSpace(*r.PushToken) != "" && !seenTokens[*r.PushToken] {
			seenTokens[*r.PushToken] = true
			tokens = append(tokens, *r.PushToken)
		}
	}

	targetCount := len(targetUsers)
	sentCount := 0

	// 2. Multicast FCM push via push.Sender
	dataPayload := map[string]string{
		"type":     "geo_event",
		"event_id": evt.ID.String(),
		"link_url": "/food",
		"title":    evt.Title,
		"body":     evt.Body,
	}
	if evt.CouponCode != nil && *evt.CouponCode != "" {
		dataPayload["coupon_code"] = *evt.CouponCode
		dataPayload["link_url"] = "/food?coupon=" + *evt.CouponCode
	}

	if h.pusher != nil && len(tokens) > 0 {
		// FCM v1 batch chunks of 500
		chunkSize := 450
		for i := 0; i < len(tokens); i += chunkSize {
			end := i + chunkSize
			if end > len(tokens) {
				end = len(tokens)
			}
			chunk := tokens[i:end]
			if err := h.pusher.SendMulti(ctx, chunk, evt.Title, evt.Body, dataPayload); err == nil {
				sentCount += len(chunk)
			}
		}
	} else {
		// Development fallback or when tokens count is users with in-app
		sentCount = targetCount
	}

	// 3. Insert in-app notifications
	now := time.Now()
	channel := "in_app"
	jsonBytes, _ := json.Marshal(dataPayload)

	for uID := range targetUsers {
		notif := models.Notification{
			ID:        uuid.New(),
			UserID:    uID,
			Type:      "geo_event",
			Title:     evt.Title,
			Body:      evt.Body,
			Data:      models.JSON(jsonBytes),
			Channel:   &channel,
			IsRead:    false,
			SentAt:    &now,
			CreatedAt: now,
		}
		_ = h.db.WithContext(ctx).Create(&notif)

		// 4. Send via Realtime WebSocket Hub if user is connected
		if h.notifHub != nil {
			h.notifHub.SendNotifMessage(uID, notification.NotifWSMessage{
				Type:      "notification",
				ID:        notif.ID.String(),
				NotifType: "geo_event",
				Title:     evt.Title,
				Body:      evt.Body,
				Timestamp: now.Unix(),
			})
		}
	}

	// 5. Update event record
	_ = h.db.WithContext(ctx).Model(&evt).Updates(map[string]interface{}{
		"status":        "completed",
		"target_count":  targetCount,
		"sent_count":    sentCount,
		"dispatched_at": &now,
		"updated_at":    now,
	})

	return sentCount, targetCount, nil
}
