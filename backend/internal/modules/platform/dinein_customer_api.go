package platform

// Customer-facing dine-in booking APIs:
//   GET  /dine-in/restaurants              — discover restaurants with dine-in
//   POST /dine-in/notify-me                — join waitlist for a slot
//   DEL  /dine-in/notify-me/{id}           — cancel waitlist entry
//   POST /dine-in/reservations/{id}/preorder — add advance food order to booking
//   POST /dine-in/group-order              — create group order for a booking
//   GET  /dine-in/group-order/{code}       — join a group order by share code
//   POST /dine-in/group-order/{code}/items — add items as a member
//   POST /dine-in/group-order/{id}/lock    — host locks group order
//   POST /dine-in/qr/start                — start QR session at table
//   GET  /dine-in/qr/{token}              — get current QR session state
//   POST /dine-in/qr/{token}/order        — add a round of items
//   POST /dine-in/qr/{token}/done         — request the bill
//   POST /dine-in/qr/{token}/unlock       — waiter PIN unlock a served round
//   POST /dine-in/reservations/{id}/review — post-dining review

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// Routes are registered in phase3_dinein_returns.go → RegisterPhase3DineInAndReturnRoutes

// ── 1. Restaurant Discovery ──

func (h *Handler) DineInDiscoverRestaurants(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	search := strings.TrimSpace(q.Get("q"))
	cuisine := strings.TrimSpace(q.Get("cuisine"))
	area := strings.TrimSpace(q.Get("area"))
	date := strings.TrimSpace(q.Get("date"))
	party := intOr(q.Get("party"), 2)
	page := intOr(q.Get("page"), 1)
	limit := intOr(q.Get("limit"), 20)
	if limit > 50 {
		limit = 50
	}
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit

	where := []string{"mbs.enabled = TRUE"}
	args := []interface{}{}

	if search != "" {
		where = append(where, "(LOWER(m.business_name) LIKE ? OR LOWER(m.full_address) LIKE ?)")
		s := "%" + strings.ToLower(search) + "%"
		args = append(args, s, s)
	}
	if cuisine != "" {
		where = append(where, "LOWER(mc.name) = ?")
		args = append(args, strings.ToLower(cuisine))
	}
	if area != "" {
		where = append(where, "LOWER(m.full_address) LIKE ?")
		args = append(args, "%"+strings.ToLower(area)+"%")
	}

	whereClause := strings.Join(where, " AND ")

	type RestaurantRow struct {
		ID               uuid.UUID `json:"id"`
		BusinessName     string    `json:"business_name"`
		Logo             *string   `json:"logo"`
		CoverImage       *string   `json:"cover_image"`
		FullAddress      string    `json:"full_address"`
		CategoryName     *string   `json:"category_name"`
		Rating           *float64  `json:"rating"`
		ReviewCount      int       `json:"review_count"`
		AllowTableChoice bool      `json:"allow_table_choice"`
		MaxPartySize     int       `json:"max_party_size"`
		HasFloorPlan     bool      `json:"has_floor_plan"`
		AreaCount        int       `json:"area_count"`
		TableCount       int       `json:"table_count"`
	}

	var rows []RestaurantRow
	sql := `
		SELECT m.id, m.business_name, m.logo, m.cover_image, COALESCE(m.full_address, '') AS full_address,
		       mc.name AS category_name,
		       (SELECT ROUND(AVG(overall_rating)::numeric, 1) FROM dinein_reviews WHERE merchant_id = m.id) AS rating,
		       (SELECT COUNT(*) FROM dinein_reviews WHERE merchant_id = m.id) AS review_count,
		       mbs.allow_table_choice, mbs.max_party_size,
		       EXISTS(SELECT 1 FROM dining_tables dt WHERE dt.merchant_id = m.id AND dt.is_active) AS has_floor_plan,
		       (SELECT COUNT(*) FROM floor_areas fa WHERE fa.merchant_id = m.id AND fa.is_active) AS area_count,
		       (SELECT COUNT(*) FROM dining_tables dt WHERE dt.merchant_id = m.id AND dt.is_active AND dt.is_reservable) AS table_count
		FROM merchants m
		JOIN merchant_booking_settings mbs ON mbs.merchant_id = m.id
		LEFT JOIN merchant_categories mc ON mc.id = m.category_id
		WHERE ` + whereClause + `
		ORDER BY rating DESC NULLS LAST, review_count DESC
		LIMIT ? OFFSET ?`

	args = append(args, limit, offset)
	if err := h.db.WithContext(r.Context()).Raw(sql, args...).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not list restaurants")
		return
	}
	if rows == nil {
		rows = []RestaurantRow{}
	}

	// Count available slots for the requested date if provided
	type RestaurantResult struct {
		RestaurantRow
		AvailableSlots int `json:"available_slots"`
	}

	results := make([]RestaurantResult, 0, len(rows))
	for _, row := range rows {
		result := RestaurantResult{RestaurantRow: row}

		if date != "" && row.HasFloorPlan {
			// Quick availability count
			s, err := h.fpLoadSettings(r.Context(), row.ID)
			if err == nil && s.Enabled {
				loc := s.location()
				parsed, err := time.ParseInLocation("2006-01-02", date, loc)
				if err == nil {
					now := time.Now().In(loc)
					dur := time.Duration(60) * time.Minute
					slots := fpSlotsFor(s, loc, parsed, dur, now.Add(time.Duration(s.MinLeadMin)*time.Minute))
					layout, err := h.fpLoadLayout(r.Context(), h.db, row.ID, true)
					if err == nil {
						bookings, err := fpLoadBookings(r.Context(), h.db, row.ID, parsed.Add(-12*time.Hour), parsed.Add(36*time.Hour), "")
						if err == nil {
							avail := fpSlotAvailability(s, layout, bookings, slots, party, "", "")
							for _, sl := range avail {
								if sl.Available {
									result.AvailableSlots++
								}
							}
						}
					}
				}
			}
		}

		results = append(results, result)
	}

	var total int64
	countSQL := `SELECT COUNT(*) FROM merchants m
		JOIN merchant_booking_settings mbs ON mbs.merchant_id = m.id
		LEFT JOIN merchant_categories mc ON mc.id = m.category_id
		WHERE ` + whereClause
	h.db.WithContext(r.Context()).Raw(countSQL, args[:len(args)-2]...).Scan(&total)

	response.Success(w, http.StatusOK, "Restaurants with dine-in", map[string]interface{}{
		"restaurants": results,
		"total":       total,
		"page":        page,
		"limit":       limit,
	})
}

// ── 2. Notify Me (Waitlist) ──

func (h *Handler) DineInCreateNotify(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var body struct {
		MerchantID string `json:"merchant_id"`
		PartySize  int    `json:"party_size"`
		Date       string `json:"date"`
		TimeFrom   string `json:"time_from"`
		TimeTo     string `json:"time_to"`
		AreaID     string `json:"area_id"`
		Preference string `json:"preference"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}
	mid, err := uuid.Parse(body.MerchantID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant_id")
		return
	}
	if body.PartySize < 1 {
		body.PartySize = 2
	}
	if body.Date == "" {
		response.Error(w, http.StatusBadRequest, "Date is required")
		return
	}

	// Check for duplicate
	var existing int64
	h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM dinein_notify_requests
		WHERE merchant_id = ? AND user_id = ? AND preferred_date = ? AND status = 'waiting'`,
		mid, uid, body.Date).Scan(&existing)
	if existing > 0 {
		response.Error(w, http.StatusConflict, "You already have a notification set for this date")
		return
	}

	id := uuid.New()
	expires := time.Now().Add(48 * time.Hour)

	err = h.db.WithContext(r.Context()).Exec(`
		INSERT INTO dinein_notify_requests (id, merchant_id, user_id, party_size, preferred_date, time_from, time_to, area_id, preference, expires_at)
		VALUES (?, ?, ?, ?, ?, NULLIF(?, '')::TIME, NULLIF(?, '')::TIME, NULLIF(?, '')::UUID, NULLIF(?, ''), ?)`,
		id, mid, uid, body.PartySize, body.Date, body.TimeFrom, body.TimeTo, body.AreaID, body.Preference, expires).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not create notification request")
		return
	}

	response.Success(w, http.StatusCreated, "You'll be notified when a table opens up!", map[string]interface{}{
		"id":         id,
		"expires_at": expires,
	})
}

func (h *Handler) DineInCancelNotify(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`UPDATE dinein_notify_requests SET status = 'cancelled' WHERE id = ? AND user_id = ? AND status = 'waiting'`, id, uid)
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Notification not found")
		return
	}
	response.Success(w, http.StatusOK, "Notification cancelled", nil)
}

// ── 3. Pre-order with Booking ──

func (h *Handler) DineInCreatePreorder(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	resID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid reservation ID")
		return
	}

	var body struct {
		Items           json.RawMessage `json:"items"`
		SpecialRequests string          `json:"special_requests"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Verify reservation belongs to this user and is in bookable state
	var merchantID uuid.UUID
	err = h.db.WithContext(r.Context()).Raw(`SELECT merchant_id FROM table_reservations
		WHERE id = ? AND user_id = ? AND status IN ('pending', 'confirmed')`, resID, uid).Scan(&merchantID).Error
	if err != nil || merchantID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Reservation not found or already started")
		return
	}

	// Calculate subtotal from items
	type Item struct {
		ProductID string  `json:"product_id"`
		Name      string  `json:"name"`
		NameBn    string  `json:"name_bn"`
		Qty       int     `json:"qty"`
		UnitPrice float64 `json:"unit_price"`
	}
	var items []Item
	if err := json.Unmarshal(body.Items, &items); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid items format")
		return
	}
	var subtotal float64
	for _, it := range items {
		subtotal += float64(it.Qty) * it.UnitPrice
	}

	poID := uuid.New()
	err = h.db.WithContext(r.Context()).Exec(`
		INSERT INTO dinein_preorders (id, reservation_id, merchant_id, user_id, items, subtotal, special_requests)
		VALUES (?, ?, ?, ?, ?, ?, NULLIF(?, ''))`,
		poID, resID, merchantID, uid, string(body.Items), subtotal, body.SpecialRequests).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not create pre-order")
		return
	}

	// Link to reservation
	h.db.WithContext(r.Context()).Exec(`UPDATE table_reservations SET preorder_id = ? WHERE id = ?`, poID, resID)

	response.Success(w, http.StatusCreated, "Pre-order added to your booking", map[string]interface{}{
		"id":       poID,
		"subtotal": subtotal,
	})
}

// ── 4. Group Order ──

func genShareCode() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return strings.ToUpper(hex.EncodeToString(b))
}

func (h *Handler) DineInCreateGroupOrder(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var body struct {
		ReservationID string `json:"reservation_id"`
		Deadline      string `json:"deadline"` // RFC3339 optional
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}
	resID, err := uuid.Parse(body.ReservationID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid reservation_id")
		return
	}

	var merchantID uuid.UUID
	err = h.db.WithContext(r.Context()).Raw(`SELECT merchant_id FROM table_reservations
		WHERE id = ? AND user_id = ? AND status IN ('pending', 'confirmed')`, resID, uid).Scan(&merchantID).Error
	if err != nil || merchantID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Reservation not found")
		return
	}

	goID := uuid.New()
	code := genShareCode()
	var deadline *time.Time
	if body.Deadline != "" {
		if t, err := time.Parse(time.RFC3339, body.Deadline); err == nil {
			deadline = &t
		}
	}

	err = h.db.WithContext(r.Context()).Exec(`
		INSERT INTO dinein_group_orders (id, reservation_id, merchant_id, host_user_id, share_code, deadline)
		VALUES (?, ?, ?, ?, ?, ?)`, goID, resID, merchantID, uid, code, deadline).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not create group order")
		return
	}

	// Link to reservation
	h.db.WithContext(r.Context()).Exec(`UPDATE table_reservations SET group_order_id = ? WHERE id = ?`, goID, resID)

	// Add host as first member
	h.db.WithContext(r.Context()).Exec(`
		INSERT INTO dinein_group_members (id, group_order_id, user_id) VALUES (?, ?, ?)`,
		uuid.New(), goID, uid)

	response.Success(w, http.StatusCreated, "Group order created! Share the code with your friends.", map[string]interface{}{
		"id":         goID,
		"share_code": code,
		"share_link": "/dine-in/group-order/" + code,
		"deadline":   deadline,
	})
}

func (h *Handler) DineInJoinGroupOrder(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	code := chi.URLParam(r, "code")

	type GroupOrderInfo struct {
		ID              uuid.UUID `json:"id"`
		MerchantID      uuid.UUID `json:"merchant_id"`
		MerchantName    string    `json:"merchant_name"`
		HostName        string    `json:"host_name"`
		Status          string    `json:"status"`
		Deadline        *string   `json:"deadline"`
		ReservationTime *string   `json:"reservation_time"`
		PartySize       int       `json:"party_size"`
	}
	var info GroupOrderInfo
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT go2.id, go2.merchant_id, COALESCE(m.business_name, '') AS merchant_name,
		       COALESCE(u.full_name, '') AS host_name, go2.status,
		       go2.deadline::TEXT AS deadline,
		       tr.reservation_time::TEXT AS reservation_time, tr.party_size
		FROM dinein_group_orders go2
		JOIN table_reservations tr ON tr.id = go2.reservation_id
		JOIN merchants m ON m.id = go2.merchant_id
		LEFT JOIN users u ON u.id = go2.host_user_id
		WHERE go2.share_code = ?`, code).Scan(&info).Error
	if err != nil || info.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Group order not found")
		return
	}
	if info.Status != "open" {
		response.Error(w, http.StatusConflict, "This group order is no longer accepting members")
		return
	}

	// Check if already a member
	var exists int64
	h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM dinein_group_members WHERE group_order_id = ? AND user_id = ?`, info.ID, uid).Scan(&exists)
	if exists == 0 {
		h.db.WithContext(r.Context()).Exec(`
			INSERT INTO dinein_group_members (id, group_order_id, user_id) VALUES (?, ?, ?)`,
			uuid.New(), info.ID, uid)
	}

	// Get all members
	type Member struct {
		ID       uuid.UUID       `json:"id"`
		UserName string          `json:"user_name"`
		Items    json.RawMessage `json:"items"`
		Subtotal float64         `json:"subtotal"`
		JoinedAt time.Time       `json:"joined_at"`
	}
	var members []Member
	h.db.WithContext(r.Context()).Raw(`
		SELECT gm.id, COALESCE(u.full_name, gm.guest_name, 'Guest') AS user_name, gm.items, gm.subtotal, gm.joined_at
		FROM dinein_group_members gm
		LEFT JOIN users u ON u.id = gm.user_id
		WHERE gm.group_order_id = ?
		ORDER BY gm.joined_at`, info.ID).Scan(&members)

	response.Success(w, http.StatusOK, "Group order", map[string]interface{}{
		"group_order": info,
		"members":     members,
	})
}

func (h *Handler) DineInAddGroupItems(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	code := chi.URLParam(r, "code")

	var body struct {
		Items json.RawMessage `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}

	// Find group order
	var goID uuid.UUID
	var status string
	h.db.WithContext(r.Context()).Raw(`SELECT id, status FROM dinein_group_orders WHERE share_code = ?`, code).Row().Scan(&goID, &status)
	if goID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Group order not found")
		return
	}
	if status != "open" {
		response.Error(w, http.StatusConflict, "Group order is locked — no more changes")
		return
	}

	// Calculate subtotal
	type Item struct {
		Qty       int     `json:"qty"`
		UnitPrice float64 `json:"unit_price"`
	}
	var items []Item
	json.Unmarshal(body.Items, &items)
	var subtotal float64
	for _, it := range items {
		subtotal += float64(it.Qty) * it.UnitPrice
	}

	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE dinein_group_members SET items = ?, subtotal = ?
		WHERE group_order_id = ? AND user_id = ?`,
		string(body.Items), subtotal, goID, uid)
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "You are not a member of this group order")
		return
	}

	response.Success(w, http.StatusOK, "Items updated", map[string]interface{}{"subtotal": subtotal})
}

func (h *Handler) DineInLockGroupOrder(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	gid, err := uuid.Parse(chi.URLParam(r, "gid"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid group order ID")
		return
	}

	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE dinein_group_orders SET status = 'locked', updated_at = now()
		WHERE id = ? AND host_user_id = ? AND status = 'open'`, gid, uid)
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Group order not found or already locked")
		return
	}

	response.Success(w, http.StatusOK, "Group order locked — no more changes", nil)
}

// ── 5. QR Session Ordering ──

func qrToken() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return strings.ToUpper(hex.EncodeToString(b))
}

func (h *Handler) DineInQRStart(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var body struct {
		TableID    string `json:"table_id"`
		MerchantID string `json:"merchant_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}
	tableID, err := uuid.Parse(body.TableID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid table_id")
		return
	}
	merchantID, err := uuid.Parse(body.MerchantID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant_id")
		return
	}

	// Verify table exists and merchant has QR ordering enabled
	var qrEnabled bool
	h.db.WithContext(r.Context()).Raw(`SELECT COALESCE(qr_ordering_enabled, FALSE)
		FROM merchant_booking_settings WHERE merchant_id = ?`, merchantID).Scan(&qrEnabled)
	if !qrEnabled {
		response.Error(w, http.StatusForbidden, "QR ordering is not enabled for this restaurant")
		return
	}

	// Check for existing active session on this table
	var existingToken string
	h.db.WithContext(r.Context()).Raw(`SELECT session_token FROM dinein_qr_sessions
		WHERE table_id = ? AND status = 'active' LIMIT 1`, tableID).Scan(&existingToken)
	if existingToken != "" {
		// Return existing session
		response.Success(w, http.StatusOK, "Session already active", map[string]interface{}{
			"session_token": existingToken,
			"existing":      true,
		})
		return
	}

	token := qrToken()
	sessionID := uuid.New()

	// Try to find matching reservation
	var resID *uuid.UUID
	var matchedResID uuid.UUID
	h.db.WithContext(r.Context()).Raw(`SELECT id FROM table_reservations
		WHERE merchant_id = ? AND user_id = ? AND status IN ('confirmed', 'seated')
		AND ? = ANY(table_ids)
		ORDER BY reservation_time DESC LIMIT 1`,
		merchantID, uid, tableID).Scan(&matchedResID)
	if matchedResID != uuid.Nil {
		resID = &matchedResID
	}

	err = h.db.WithContext(r.Context()).Exec(`
		INSERT INTO dinein_qr_sessions (id, merchant_id, table_id, reservation_id, user_id, session_token)
		VALUES (?, ?, ?, ?, ?, ?)`, sessionID, merchantID, tableID, resID, uid, token).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not start session")
		return
	}

	// Update table live status
	h.db.WithContext(r.Context()).Exec(`UPDATE dining_tables SET live_status = 'seated', live_since = now(),
		live_reservation_id = ? WHERE id = ?`, resID, tableID)

	response.Success(w, http.StatusCreated, "QR session started", map[string]interface{}{
		"session_token": token,
		"session_id":    sessionID,
	})
}

func (h *Handler) DineInQRSession(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")

	type SessionInfo struct {
		ID           uuid.UUID `json:"id"`
		MerchantID   uuid.UUID `json:"merchant_id"`
		MerchantName string    `json:"merchant_name"`
		TableID      uuid.UUID `json:"table_id"`
		TableCode    string    `json:"table_code"`
		AreaName     string    `json:"area_name"`
		Status       string    `json:"status"`
		StartedAt    time.Time `json:"started_at"`
	}
	var session SessionInfo
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT qs.id, qs.merchant_id, COALESCE(m.business_name, '') AS merchant_name,
		       qs.table_id, dt.code AS table_code, COALESCE(fa.name, '') AS area_name,
		       qs.status, qs.started_at
		FROM dinein_qr_sessions qs
		JOIN merchants m ON m.id = qs.merchant_id
		JOIN dining_tables dt ON dt.id = qs.table_id
		LEFT JOIN floor_areas fa ON fa.id = dt.area_id
		WHERE qs.session_token = ?`, token).Scan(&session).Error
	if err != nil || session.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Session not found")
		return
	}

	// Get all rounds
	type Round struct {
		ID          uuid.UUID       `json:"id"`
		RoundNumber int             `json:"round_number"`
		Items       json.RawMessage `json:"items"`
		Subtotal    float64         `json:"subtotal"`
		Status      string          `json:"status"`
		LockedBy    *string         `json:"locked_by"`
		CreatedAt   time.Time       `json:"created_at"`
	}
	var rounds []Round
	h.db.WithContext(r.Context()).Raw(`
		SELECT id, round_number, items, subtotal, status, locked_by, created_at
		FROM dinein_qr_rounds WHERE session_id = ? ORDER BY round_number`, session.ID).Scan(&rounds)
	if rounds == nil {
		rounds = []Round{}
	}

	var total float64
	for _, rd := range rounds {
		total += rd.Subtotal
	}

	response.Success(w, http.StatusOK, "QR session", map[string]interface{}{
		"session":       session,
		"rounds":        rounds,
		"running_total": total,
	})
}

func (h *Handler) DineInQROrder(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")

	var body struct {
		Items json.RawMessage `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}

	// Find session
	var sessionID uuid.UUID
	var status string
	h.db.WithContext(r.Context()).Raw(`SELECT id, status FROM dinein_qr_sessions WHERE session_token = ?`, token).Row().Scan(&sessionID, &status)
	if sessionID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Session not found")
		return
	}
	if status != "active" {
		response.Error(w, http.StatusConflict, "Session is no longer active — bill has been requested")
		return
	}

	// Get next round number
	var maxRound int
	h.db.WithContext(r.Context()).Raw(`SELECT COALESCE(MAX(round_number), 0) FROM dinein_qr_rounds WHERE session_id = ?`, sessionID).Scan(&maxRound)

	type Item struct {
		Qty       int     `json:"qty"`
		UnitPrice float64 `json:"unit_price"`
	}
	var items []Item
	json.Unmarshal(body.Items, &items)
	var subtotal float64
	for _, it := range items {
		subtotal += float64(it.Qty) * it.UnitPrice
	}

	roundID := uuid.New()
	err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO dinein_qr_rounds (id, session_id, round_number, items, subtotal, status)
		VALUES (?, ?, ?, ?, ?, 'sent')`,
		roundID, sessionID, maxRound+1, string(body.Items), subtotal).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not place order")
		return
	}

	// Update table live status
	h.db.WithContext(r.Context()).Exec(`UPDATE dining_tables SET live_status = 'ordered'
		WHERE id = (SELECT table_id FROM dinein_qr_sessions WHERE id = ?)`, sessionID)

	response.Success(w, http.StatusCreated, "Order sent to kitchen!", map[string]interface{}{
		"round_id":     roundID,
		"round_number": maxRound + 1,
		"subtotal":     subtotal,
	})
}

func (h *Handler) DineInQRDone(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")

	var sessionID uuid.UUID
	h.db.WithContext(r.Context()).Raw(`SELECT id FROM dinein_qr_sessions WHERE session_token = ? AND status = 'active'`, token).Scan(&sessionID)
	if sessionID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Active session not found")
		return
	}

	h.db.WithContext(r.Context()).Exec(`UPDATE dinein_qr_sessions SET status = 'bill_requested' WHERE id = ?`, sessionID)

	// Update table live status to 'bill'
	h.db.WithContext(r.Context()).Exec(`UPDATE dining_tables SET live_status = 'bill'
		WHERE id = (SELECT table_id FROM dinein_qr_sessions WHERE id = ?)`, sessionID)

	// Get total
	var total float64
	h.db.WithContext(r.Context()).Raw(`SELECT COALESCE(SUM(subtotal), 0) FROM dinein_qr_rounds WHERE session_id = ?`, sessionID).Scan(&total)

	response.Success(w, http.StatusOK, "Bill requested — your server will bring it shortly", map[string]interface{}{
		"total":  total,
		"status": "bill_requested",
	})
}

func (h *Handler) DineInQRUnlock(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")

	var body struct {
		RoundID  string `json:"round_id"`
		StaffPIN string `json:"staff_pin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}

	// Find session and merchant
	var merchantID uuid.UUID
	h.db.WithContext(r.Context()).Raw(`SELECT merchant_id FROM dinein_qr_sessions WHERE session_token = ?`, token).Scan(&merchantID)
	if merchantID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Session not found")
		return
	}

	// Verify staff PIN
	var staffName string
	h.db.WithContext(r.Context()).Raw(`SELECT staff_name FROM dinein_staff_pins
		WHERE merchant_id = ? AND pin_code = ? AND is_active = TRUE`, merchantID, body.StaffPIN).Scan(&staffName)
	if staffName == "" {
		response.Error(w, http.StatusForbidden, "Invalid staff PIN")
		return
	}

	roundID, err := uuid.Parse(body.RoundID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid round_id")
		return
	}

	res := h.db.WithContext(r.Context()).Exec(`UPDATE dinein_qr_rounds
		SET status = 'sent', locked_by = NULL, locked_at = NULL
		WHERE id = ? AND status = 'locked'`, roundID)
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Round not found or not locked")
		return
	}

	response.Success(w, http.StatusOK, "Round unlocked by "+staffName, map[string]interface{}{
		"unlocked_by": staffName,
	})
}

// ── 6. Post-Dining Review ──

func (h *Handler) DineInCreateReview(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	resID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid reservation ID")
		return
	}

	var body struct {
		Rating         int    `json:"rating"`
		FoodRating     *int   `json:"food_rating"`
		ServiceRating  *int   `json:"service_rating"`
		AmbienceRating *int   `json:"ambience_rating"`
		Comment        string `json:"comment"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}
	if body.Rating < 1 || body.Rating > 5 {
		response.Error(w, http.StatusBadRequest, "Rating must be 1-5")
		return
	}

	// Verify reservation belongs to user and is completed
	var merchantID uuid.UUID
	err = h.db.WithContext(r.Context()).Raw(`SELECT merchant_id FROM table_reservations
		WHERE id = ? AND user_id = ? AND status = 'completed'`, resID, uid).Scan(&merchantID).Error
	if err != nil || merchantID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Completed reservation not found")
		return
	}

	// Check if already reviewed
	var existing int64
	h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM dinein_reviews WHERE reservation_id = ?`, resID).Scan(&existing)
	if existing > 0 {
		response.Error(w, http.StatusConflict, "You have already reviewed this visit")
		return
	}

	reviewID := uuid.New()
	err = h.db.WithContext(r.Context()).Exec(`
		INSERT INTO dinein_reviews (id, reservation_id, merchant_id, user_id, overall_rating, food_rating, service_rating, ambience_rating, comment)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''))`,
		reviewID, resID, merchantID, uid, body.Rating, body.FoodRating, body.ServiceRating, body.AmbienceRating, body.Comment).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not save review")
		return
	}

	h.db.WithContext(r.Context()).Exec(`UPDATE table_reservations SET review_requested = TRUE WHERE id = ?`, resID)

	response.Success(w, http.StatusCreated, "Thank you for your review!", map[string]interface{}{"id": reviewID})
}

// helper
func intOr(s string, def int) int {
	if s == "" {
		return def
	}
	var n int
	for _, c := range s {
		if c < '0' || c > '9' {
			return def
		}
		n = n*10 + int(c-'0')
	}
	if n == 0 {
		return def
	}
	return n
}
