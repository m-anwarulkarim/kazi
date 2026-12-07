package platform

// Enhanced merchant-side dine-in management APIs:
//   GET  /restaurants/my/reservations/stats       — today's reservation stats
//   GET  /restaurants/my/reservations/{id}/detail  — full reservation detail (preorder, group, qr, review)
//   GET  /restaurants/my/preorders                — list pre-orders
//   PUT  /restaurants/my/preorders/{id}/status     — accept/reject preorder
//   GET  /restaurants/my/group-orders             — list group orders
//   GET  /restaurants/my/qr-sessions              — list active QR sessions
//   PUT  /restaurants/my/qr-rounds/{id}/status     — progress a round: preparing/served/locked
//   GET  /restaurants/my/staff-pins               — list staff PINs
//   POST /restaurants/my/staff-pins               — create staff PIN
//   DELETE /restaurants/my/staff-pins/{id}         — delete staff PIN
//   GET  /restaurants/my/dinein-reviews            — list dine-in reviews
//   POST /restaurants/my/dinein-reviews/{id}/reply — reply to a review

import (
	"encoding/json"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

func (h *Handler) RegisterMerchantDineInEnhancedRoutes(p chi.Router) {
	p.Get("/my/reservations/stats", h.MerchantReservationStats)
	p.Get("/my/reservations/{id}/detail", h.MerchantReservationDetail)
	p.Get("/my/preorders", h.MerchantListPreorders)
	p.Put("/my/preorders/{id}/status", h.MerchantUpdatePreorderStatus)
	p.Get("/my/group-orders", h.MerchantListGroupOrders)
	p.Get("/my/qr-sessions", h.MerchantListQRSessions)
	p.Put("/my/qr-rounds/{id}/status", h.MerchantUpdateQRRoundStatus)
	p.Get("/my/staff-pins", h.MerchantListStaffPins)
	p.Post("/my/staff-pins", h.MerchantCreateStaffPin)
	p.Delete("/my/staff-pins/{id}", h.MerchantDeleteStaffPin)
	p.Get("/my/dinein-reviews", h.MerchantListDineInReviews)
	p.Post("/my/dinein-reviews/{id}/reply", h.MerchantReplyReview)
}

// ── 1. Reservation Stats ──

func (h *Handler) MerchantReservationStats(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpFloorStaff(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	settings, err := h.fpLoadSettings(ctx, acc.MerchantID)
	if err != nil {
		merchantFixInternal(w, "dinein.stats.settings", err)
		return
	}
	loc := settings.location()
	now := time.Now().In(loc)
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	dayEnd := dayStart.AddDate(0, 0, 1)

	var stats struct {
		TotalToday       int     `json:"total_today"`
		Pending          int     `json:"pending"`
		Confirmed        int     `json:"confirmed"`
		Seated           int     `json:"seated"`
		Completed        int     `json:"completed"`
		Cancelled        int     `json:"cancelled"`
		NoShow           int     `json:"no_show"`
		TotalCovers      int     `json:"total_covers"`
		UpcomingCovers   int     `json:"upcoming_covers"`
		PreorderCount    int     `json:"preorder_count"`
		GroupOrderCount  int     `json:"group_order_count"`
		ActiveQRSessions int     `json:"active_qr_sessions"`
		TodayReviews     int     `json:"today_reviews"`
		AvgRating        float64 `json:"avg_rating"`
	}

	h.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) AS total_today,
			COUNT(*) FILTER (WHERE status = 'pending') AS pending,
			COUNT(*) FILTER (WHERE status = 'confirmed') AS confirmed,
			COUNT(*) FILTER (WHERE status = 'seated') AS seated,
			COUNT(*) FILTER (WHERE status = 'completed') AS completed,
			COUNT(*) FILTER (WHERE status = 'cancelled') AS cancelled,
			COUNT(*) FILTER (WHERE status = 'no_show') AS no_show,
			COALESCE(SUM(party_size), 0) AS total_covers,
			COALESCE(SUM(party_size) FILTER (WHERE status IN ('pending', 'confirmed')), 0) AS upcoming_covers,
			COUNT(*) FILTER (WHERE preorder_id IS NOT NULL) AS preorder_count,
			COUNT(*) FILTER (WHERE group_order_id IS NOT NULL) AS group_order_count
		FROM table_reservations
		WHERE merchant_id = ? AND booking_type = 'dine_in'
		AND reservation_time >= ? AND reservation_time < ?`,
		acc.MerchantID, dayStart, dayEnd).Scan(&stats)

	h.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM dinein_qr_sessions
		WHERE merchant_id = ? AND status = 'active'`, acc.MerchantID).Scan(&stats.ActiveQRSessions)

	h.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM dinein_reviews
		WHERE merchant_id = ? AND created_at >= ? AND created_at < ?`,
		acc.MerchantID, dayStart, dayEnd).Scan(&stats.TodayReviews)

	h.db.WithContext(ctx).Raw(`
		SELECT COALESCE(AVG(overall_rating), 0) FROM dinein_reviews
		WHERE merchant_id = ?`, acc.MerchantID).Scan(&stats.AvgRating)

	stats.AvgRating = math.Round(stats.AvgRating*10) / 10

	response.Success(w, http.StatusOK, "Reservation stats", stats)
}

// ── 2. Reservation Detail ──

func (h *Handler) MerchantReservationDetail(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpFloorStaff(w, r)
	if !ok {
		return
	}
	rid := chi.URLParam(r, "id")
	if !fpIsUUID(rid) {
		response.Error(w, http.StatusBadRequest, "Invalid reservation ID")
		return
	}
	ctx := r.Context()

	var res struct {
		ID              string     `json:"id"`
		GuestName       string     `json:"guest_name"`
		GuestPhone      string     `json:"guest_phone"`
		PartySize       int        `json:"party_size"`
		ReservationTime time.Time  `json:"reservation_time"`
		DurationMin     int        `json:"duration_min"`
		Status          string     `json:"status"`
		TableCode       *string    `json:"table_code"`
		TableIDsRaw     string     `json:"-" gorm:"column:table_ids_raw"`
		TableIDs        []string   `json:"table_ids" gorm:"-"`
		AreaName        *string    `json:"area_name"`
		Notes           *string    `json:"notes"`
		SpecialRequests *string    `json:"special_requests"`
		BillSplitMode   *string    `json:"bill_split_mode"`
		Preference      string     `json:"seating_preference" gorm:"column:seating_preference"`
		SeatedAt        *time.Time `json:"seated_at"`
		QRToken         string     `json:"qr_token"`
		PreorderID      *string    `json:"preorder_id"`
		GroupOrderID    *string    `json:"group_order_id"`
		ReviewRequested bool       `json:"review_requested"`
		CreatedAt       time.Time  `json:"created_at"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT tr.id::text, tr.guest_name, COALESCE(tr.guest_phone, '') AS guest_phone, tr.party_size,
		       tr.reservation_time, tr.duration_min, tr.status, tr.table_code,
		       array_to_string(tr.table_ids, ',') AS table_ids_raw,
		       (SELECT fa.name FROM floor_areas fa WHERE fa.id = tr.area_id) AS area_name,
		       tr.notes, tr.special_requests, tr.bill_split_mode,
		       COALESCE(tr.seating_preference, '') AS seating_preference,
		       tr.seated_at, tr.qr_token,
		       tr.preorder_id::text, tr.group_order_id::text,
		       COALESCE(tr.review_requested, FALSE) AS review_requested,
		       tr.created_at
		FROM table_reservations tr
		WHERE tr.id = ?::uuid AND tr.merchant_id = ?`,
		rid, acc.MerchantID).Scan(&res).Error; err != nil || res.ID == "" {
		response.Error(w, http.StatusNotFound, "Reservation not found")
		return
	}
	res.TableIDs = fpSplit(res.TableIDsRaw, ",")

	detail := map[string]interface{}{
		"reservation": res,
	}

	// Fetch preorder if exists
	if res.PreorderID != nil && *res.PreorderID != "" {
		var preorder struct {
			ID       string          `json:"id"`
			Items    json.RawMessage `json:"items"`
			Subtotal float64         `json:"subtotal"`
			Status   string          `json:"status"`
		}
		h.db.WithContext(ctx).Raw(`
			SELECT id::text, items, subtotal, status FROM dinein_preorders
			WHERE id = ?::uuid AND merchant_id = ?`,
			*res.PreorderID, acc.MerchantID).Scan(&preorder)
		if preorder.ID != "" {
			detail["preorder"] = preorder
		}
	}

	// Fetch group order if exists
	if res.GroupOrderID != nil && *res.GroupOrderID != "" {
		var grp struct {
			ID        string     `json:"id"`
			ShareCode string     `json:"share_code"`
			Status    string     `json:"status"`
			Deadline  *time.Time `json:"deadline"`
		}
		h.db.WithContext(ctx).Raw(`
			SELECT id::text, share_code, status, deadline FROM dinein_group_orders
			WHERE id = ?::uuid AND merchant_id = ?`,
			*res.GroupOrderID, acc.MerchantID).Scan(&grp)
		if grp.ID != "" {
			var members []struct {
				ID        string          `json:"id"`
				UserID    *string         `json:"user_id"`
				GuestName string          `json:"guest_name"`
				Items     json.RawMessage `json:"items"`
				Subtotal  float64         `json:"subtotal"`
			}
			h.db.WithContext(ctx).Raw(`
				SELECT id::text, user_id::text, COALESCE(guest_name, 'Guest') AS guest_name, items, subtotal
				FROM dinein_group_members WHERE group_order_id = ?::uuid ORDER BY created_at`,
				*res.GroupOrderID).Scan(&members)
			detail["group_order"] = grp
			detail["group_members"] = members
		}
	}

	// Fetch QR session if exists
	var qrs struct {
		ID     string  `json:"id"`
		Token  string  `json:"session_token"`
		Status string  `json:"status"`
		Total  float64 `json:"running_total"`
	}
	h.db.WithContext(ctx).Raw(`
		SELECT qs.id::text, qs.session_token, qs.status,
		       COALESCE((SELECT SUM(qr.subtotal) FROM dinein_qr_rounds qr WHERE qr.session_id = qs.id), 0) AS running_total
		FROM dinein_qr_sessions qs
		WHERE qs.reservation_id = ?::uuid AND qs.merchant_id = ? ORDER BY qs.started_at DESC LIMIT 1`,
		rid, acc.MerchantID).Scan(&qrs)
	if qrs.ID != "" {
		var rounds []struct {
			ID          string          `json:"id"`
			RoundNumber int             `json:"round_number"`
			Items       json.RawMessage `json:"items"`
			Subtotal    float64         `json:"subtotal"`
			Status      string          `json:"status"`
		}
		h.db.WithContext(ctx).Raw(`
			SELECT id::text, round_number, items, subtotal, status FROM dinein_qr_rounds
			WHERE session_id = ?::uuid ORDER BY round_number`, qrs.ID).Scan(&rounds)
		detail["qr_session"] = qrs
		detail["qr_rounds"] = rounds
	}

	// Fetch review if exists
	var review struct {
		ID             string  `json:"id"`
		OverallRating  float64 `json:"overall_rating"`
		FoodRating     float64 `json:"food_rating"`
		ServiceRating  float64 `json:"service_rating"`
		AmbienceRating float64 `json:"ambience_rating"`
		Comment        *string `json:"comment"`
		MerchantReply  *string `json:"merchant_reply"`
	}
	h.db.WithContext(ctx).Raw(`
		SELECT id::text, overall_rating, COALESCE(food_rating, 0) AS food_rating,
		       COALESCE(service_rating, 0) AS service_rating, COALESCE(ambience_rating, 0) AS ambience_rating,
		       comment, merchant_reply
		FROM dinein_reviews WHERE reservation_id = ?::uuid AND merchant_id = ?`,
		rid, acc.MerchantID).Scan(&review)
	if review.ID != "" {
		detail["review"] = review
	}

	response.Success(w, http.StatusOK, "Reservation detail", detail)
}

// ── 3. Pre-orders Management ──

func (h *Handler) MerchantListPreorders(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpFloorStaff(w, r)
	if !ok {
		return
	}
	status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))

	sql := `
		SELECT po.id::text, po.reservation_id::text, po.items, po.subtotal, po.status, po.created_at,
		       tr.guest_name, tr.party_size, tr.reservation_time, tr.table_code
		FROM dinein_preorders po
		JOIN table_reservations tr ON tr.id = po.reservation_id
		WHERE po.merchant_id = ?`
	args := []interface{}{acc.MerchantID}

	if status != "" && status != "all" {
		sql += ` AND po.status = ?`
		args = append(args, status)
	}
	sql += ` ORDER BY tr.reservation_time ASC LIMIT 50`

	var rows []struct {
		ID              string          `json:"id"`
		ReservationID   string          `json:"reservation_id"`
		Items           json.RawMessage `json:"items"`
		Subtotal        float64         `json:"subtotal"`
		Status          string          `json:"status"`
		CreatedAt       time.Time       `json:"created_at"`
		GuestName       string          `json:"guest_name"`
		PartySize       int             `json:"party_size"`
		ReservationTime time.Time       `json:"reservation_time"`
		TableCode       *string         `json:"table_code"`
	}
	h.db.WithContext(r.Context()).Raw(sql, args...).Scan(&rows)
	if rows == nil {
		rows = []struct {
			ID              string          `json:"id"`
			ReservationID   string          `json:"reservation_id"`
			Items           json.RawMessage `json:"items"`
			Subtotal        float64         `json:"subtotal"`
			Status          string          `json:"status"`
			CreatedAt       time.Time       `json:"created_at"`
			GuestName       string          `json:"guest_name"`
			PartySize       int             `json:"party_size"`
			ReservationTime time.Time       `json:"reservation_time"`
			TableCode       *string         `json:"table_code"`
		}{}
	}
	response.Success(w, http.StatusOK, "Pre-orders", rows)
}

func (h *Handler) MerchantUpdatePreorderStatus(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpFloorStaff(w, r)
	if !ok {
		return
	}
	pid := chi.URLParam(r, "id")
	if !fpIsUUID(pid) {
		response.Error(w, http.StatusBadRequest, "Invalid preorder ID")
		return
	}
	var req struct {
		Status string `json:"status"` // confirmed | preparing | ready | cancelled
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	st := strings.ToLower(strings.TrimSpace(req.Status))
	switch st {
	case "confirmed", "preparing", "ready", "cancelled":
	default:
		response.Error(w, http.StatusBadRequest, "Invalid status. Use: confirmed, preparing, ready, cancelled")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE dinein_preorders SET status = ?, updated_at = now()
		WHERE id = ?::uuid AND merchant_id = ?`, st, pid, acc.MerchantID)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Pre-order not found")
		return
	}
	response.Success(w, http.StatusOK, "Pre-order updated", map[string]string{"status": st})
}

// ── 4. Group Orders ──

func (h *Handler) MerchantListGroupOrders(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpFloorStaff(w, r)
	if !ok {
		return
	}
	var rows []struct {
		ID              string     `json:"id"`
		ReservationID   string     `json:"reservation_id"`
		ShareCode       string     `json:"share_code"`
		Status          string     `json:"status"`
		Deadline        *time.Time `json:"deadline"`
		MemberCount     int        `json:"member_count"`
		TotalSubtotal   float64    `json:"total_subtotal"`
		GuestName       string     `json:"guest_name"`
		ReservationTime time.Time  `json:"reservation_time"`
		TableCode       *string    `json:"table_code"`
	}
	h.db.WithContext(r.Context()).Raw(`
		SELECT go2.id::text, go2.reservation_id::text, go2.share_code, go2.status, go2.deadline,
		       (SELECT COUNT(*) FROM dinein_group_members gm WHERE gm.group_order_id = go2.id) AS member_count,
		       (SELECT COALESCE(SUM(gm.subtotal), 0) FROM dinein_group_members gm WHERE gm.group_order_id = go2.id) AS total_subtotal,
		       tr.guest_name, tr.reservation_time, tr.table_code
		FROM dinein_group_orders go2
		JOIN table_reservations tr ON tr.id = go2.reservation_id
		WHERE go2.merchant_id = ?
		ORDER BY go2.created_at DESC LIMIT 50`, acc.MerchantID).Scan(&rows)
	if rows == nil {
		rows = []struct {
			ID              string     `json:"id"`
			ReservationID   string     `json:"reservation_id"`
			ShareCode       string     `json:"share_code"`
			Status          string     `json:"status"`
			Deadline        *time.Time `json:"deadline"`
			MemberCount     int        `json:"member_count"`
			TotalSubtotal   float64    `json:"total_subtotal"`
			GuestName       string     `json:"guest_name"`
			ReservationTime time.Time  `json:"reservation_time"`
			TableCode       *string    `json:"table_code"`
		}{}
	}
	response.Success(w, http.StatusOK, "Group orders", rows)
}

// ── 5. QR Sessions ──

func (h *Handler) MerchantListQRSessions(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpFloorStaff(w, r)
	if !ok {
		return
	}
	status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	if status == "" {
		status = "active"
	}

	var rows []struct {
		ID            string    `json:"id"`
		SessionToken  string    `json:"session_token"`
		TableCode     string    `json:"table_code"`
		Status        string    `json:"status"`
		RunningTotal  float64   `json:"running_total"`
		RoundCount    int       `json:"round_count"`
		GuestName     string    `json:"guest_name"`
		PartySize     int       `json:"party_size"`
		StartedAt     time.Time `json:"started_at"`
		ReservationID *string   `json:"reservation_id"`
	}
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT qs.id::text, qs.session_token,
		       COALESCE((SELECT dt.code FROM dining_tables dt WHERE dt.id = qs.table_id), '') AS table_code,
		       qs.status,
		       COALESCE((SELECT SUM(qr.subtotal) FROM dinein_qr_rounds qr WHERE qr.session_id = qs.id), 0) AS running_total,
		       (SELECT COUNT(*) FROM dinein_qr_rounds qr WHERE qr.session_id = qs.id) AS round_count,
		       COALESCE(tr.guest_name, 'Walk-in') AS guest_name,
		       COALESCE(tr.party_size, 1) AS party_size,
		       qs.started_at,
		       qs.reservation_id::text
		FROM dinein_qr_sessions qs
		LEFT JOIN table_reservations tr ON tr.id = qs.reservation_id
		WHERE qs.merchant_id = ? AND qs.status = ?
		ORDER BY qs.started_at DESC LIMIT 50`, acc.MerchantID, status).Scan(&rows).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not load QR sessions")
		return
	}
	if rows == nil {
		rows = []struct {
			ID            string    `json:"id"`
			SessionToken  string    `json:"session_token"`
			TableCode     string    `json:"table_code"`
			Status        string    `json:"status"`
			RunningTotal  float64   `json:"running_total"`
			RoundCount    int       `json:"round_count"`
			GuestName     string    `json:"guest_name"`
			PartySize     int       `json:"party_size"`
			StartedAt     time.Time `json:"started_at"`
			ReservationID *string   `json:"reservation_id"`
		}{}
	}
	response.Success(w, http.StatusOK, "QR sessions", rows)
}

// MerchantUpdateQRRoundStatus lets floor staff progress a round through
// sent → preparing → served → locked. Locking a served round is the "boss
// requirement": once food is out, the round is frozen and can only be
// reopened with a waiter PIN via DineInQRUnlock.
func (h *Handler) MerchantUpdateQRRoundStatus(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpFloorStaff(w, r)
	if !ok {
		return
	}
	rid := chi.URLParam(r, "id")
	if !fpIsUUID(rid) {
		response.Error(w, http.StatusBadRequest, "Invalid round ID")
		return
	}
	var req struct {
		Status string `json:"status"` // preparing | served | locked
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	st := strings.ToLower(strings.TrimSpace(req.Status))
	switch st {
	case "preparing", "served", "locked":
	default:
		response.Error(w, http.StatusBadRequest, "Invalid status. Use: preparing, served, locked")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE dinein_qr_rounds SET status = ?,
		       locked_by = CASE WHEN ? = 'locked' THEN 'staff' ELSE locked_by END,
		       locked_at = CASE WHEN ? = 'locked' THEN now() ELSE locked_at END
		WHERE id = ?::uuid AND status != 'locked'
		  AND session_id IN (SELECT id FROM dinein_qr_sessions WHERE merchant_id = ?)`,
		st, st, st, rid, acc.MerchantID)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Round not found or already locked")
		return
	}
	response.Success(w, http.StatusOK, "Round updated", map[string]string{"status": st})
}

// ── 6. Staff PINs ──

func (h *Handler) MerchantListStaffPins(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpEditor(w, r)
	if !ok {
		return
	}
	var rows []struct {
		ID        string    `json:"id"`
		StaffName string    `json:"staff_name"`
		PIN       string    `json:"pin"`
		Role      string    `json:"role"`
		IsActive  bool      `json:"is_active"`
		CreatedAt time.Time `json:"created_at"`
	}
	h.db.WithContext(r.Context()).Raw(`
		SELECT id::text, staff_name, pin, COALESCE(role, 'waiter') AS role, is_active, created_at
		FROM dinein_staff_pins WHERE merchant_id = ? ORDER BY created_at DESC`,
		acc.MerchantID).Scan(&rows)
	if rows == nil {
		rows = []struct {
			ID        string    `json:"id"`
			StaffName string    `json:"staff_name"`
			PIN       string    `json:"pin"`
			Role      string    `json:"role"`
			IsActive  bool      `json:"is_active"`
			CreatedAt time.Time `json:"created_at"`
		}{}
	}
	response.Success(w, http.StatusOK, "Staff PINs", rows)
}

func (h *Handler) MerchantCreateStaffPin(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpEditor(w, r)
	if !ok {
		return
	}
	var req struct {
		StaffName string `json:"staff_name"`
		PIN       string `json:"pin"`
		Role      string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	name := strings.TrimSpace(req.StaffName)
	pin := strings.TrimSpace(req.PIN)
	role := strings.TrimSpace(req.Role)
	if name == "" || pin == "" {
		response.Error(w, http.StatusBadRequest, "Staff name and PIN are required")
		return
	}
	if len(pin) < 4 || len(pin) > 6 {
		response.Error(w, http.StatusBadRequest, "PIN must be 4-6 digits")
		return
	}
	if role == "" {
		role = "waiter"
	}

	// Check duplicate PIN
	var exists int
	h.db.WithContext(r.Context()).Raw(`
		SELECT COUNT(*) FROM dinein_staff_pins WHERE merchant_id = ? AND pin = ? AND is_active`,
		acc.MerchantID, pin).Scan(&exists)
	if exists > 0 {
		response.Error(w, http.StatusConflict, "This PIN is already in use")
		return
	}

	id := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO dinein_staff_pins (id, merchant_id, staff_name, pin, role, is_active)
		VALUES (?, ?, ?, ?, ?, TRUE)`, id, acc.MerchantID, name, pin, role).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Staff PIN created", map[string]interface{}{
		"id": id, "staff_name": name, "pin": pin, "role": role,
	})
}

func (h *Handler) MerchantDeleteStaffPin(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpEditor(w, r)
	if !ok {
		return
	}
	pid := chi.URLParam(r, "id")
	if !fpIsUUID(pid) {
		response.Error(w, http.StatusBadRequest, "Invalid PIN ID")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE dinein_staff_pins SET is_active = FALSE, updated_at = now()
		WHERE id = ?::uuid AND merchant_id = ?`, pid, acc.MerchantID)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "PIN not found")
		return
	}
	response.Success(w, http.StatusOK, "Staff PIN deactivated", nil)
}

// ── 7. Dine-In Reviews ──

func (h *Handler) MerchantListDineInReviews(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpFloorStaff(w, r)
	if !ok {
		return
	}
	var rows []struct {
		ID              string    `json:"id"`
		ReservationID   string    `json:"reservation_id"`
		OverallRating   float64   `json:"overall_rating"`
		FoodRating      float64   `json:"food_rating"`
		ServiceRating   float64   `json:"service_rating"`
		AmbienceRating  float64   `json:"ambience_rating"`
		Comment         *string   `json:"comment"`
		MerchantReply   *string   `json:"merchant_reply"`
		GuestName       string    `json:"guest_name"`
		PartySize       int       `json:"party_size"`
		ReservationTime time.Time `json:"reservation_time"`
		CreatedAt       time.Time `json:"created_at"`
	}
	h.db.WithContext(r.Context()).Raw(`
		SELECT dr.id::text, dr.reservation_id::text,
		       dr.overall_rating, COALESCE(dr.food_rating, 0) AS food_rating,
		       COALESCE(dr.service_rating, 0) AS service_rating,
		       COALESCE(dr.ambience_rating, 0) AS ambience_rating,
		       dr.comment, dr.merchant_reply,
		       tr.guest_name, tr.party_size, tr.reservation_time,
		       dr.created_at
		FROM dinein_reviews dr
		JOIN table_reservations tr ON tr.id = dr.reservation_id
		WHERE dr.merchant_id = ?
		ORDER BY dr.created_at DESC LIMIT 50`, acc.MerchantID).Scan(&rows)
	if rows == nil {
		rows = []struct {
			ID              string    `json:"id"`
			ReservationID   string    `json:"reservation_id"`
			OverallRating   float64   `json:"overall_rating"`
			FoodRating      float64   `json:"food_rating"`
			ServiceRating   float64   `json:"service_rating"`
			AmbienceRating  float64   `json:"ambience_rating"`
			Comment         *string   `json:"comment"`
			MerchantReply   *string   `json:"merchant_reply"`
			GuestName       string    `json:"guest_name"`
			PartySize       int       `json:"party_size"`
			ReservationTime time.Time `json:"reservation_time"`
			CreatedAt       time.Time `json:"created_at"`
		}{}
	}
	response.Success(w, http.StatusOK, "Dine-in reviews", rows)
}

func (h *Handler) MerchantReplyReview(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.fpEditor(w, r)
	if !ok {
		return
	}
	rid := chi.URLParam(r, "id")
	if !fpIsUUID(rid) {
		response.Error(w, http.StatusBadRequest, "Invalid review ID")
		return
	}
	var req struct {
		Reply string `json:"reply"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	reply := strings.TrimSpace(req.Reply)
	if reply == "" {
		response.Error(w, http.StatusBadRequest, "Reply is required")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE dinein_reviews SET merchant_reply = ?, replied_at = now(), updated_at = now()
		WHERE id = ?::uuid AND merchant_id = ?`, reply, rid, acc.MerchantID)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Review not found")
		return
	}
	response.Success(w, http.StatusOK, "Reply posted", map[string]string{"reply": reply})
}
