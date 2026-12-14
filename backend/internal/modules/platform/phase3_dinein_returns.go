package platform

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/restaurant"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/tablebooking"
	"gorm.io/gorm"
)

func (h *Handler) RegisterPhase3DineInAndReturnRoutes(api chi.Router, authMw func(http.Handler) http.Handler, optionalAuth ...func(http.Handler) http.Handler) {
	var optAuth func(http.Handler) http.Handler
	if len(optionalAuth) > 0 {
		optAuth = optionalAuth[0]
	}

	api.Route("/dine-in", func(sub chi.Router) {
		// public: lets guests see free times / tables before signing in
		sub.Get("/merchants/{id}/availability", h.DineInAvailability)
		sub.Get("/merchants/{id}/floor", h.DineInPublicFloor)
		sub.Get("/merchants/{id}/table-by-code", h.DineInTableByCode)

		// customer restaurant discovery (works without login, shows more with login)
		if optAuth != nil {
			sub.Group(func(pub chi.Router) {
				pub.Use(optAuth)
				pub.Get("/restaurants", h.DineInDiscoverRestaurants)
			})
		} else {
			sub.Get("/restaurants", h.DineInDiscoverRestaurants)
		}

		sub.Group(func(a chi.Router) {
			a.Use(authMw)
			a.Get("/reservations", h.ListMyReservations)
			a.Post("/reservations", h.CreateReservation)
			a.Post("/reservations/{id}/cancel", h.CancelReservation)

			// Notify Me / Waitlist
			a.Post("/notify-me", h.DineInCreateNotify)
			a.Delete("/notify-me/{id}", h.DineInCancelNotify)

			// Pre-order with booking
			a.Post("/reservations/{id}/preorder", h.DineInCreatePreorder)

			// Group Order
			a.Post("/group-order", h.DineInCreateGroupOrder)
			a.Get("/group-order/{code}", h.DineInJoinGroupOrder)
			a.Post("/group-order/{code}/items", h.DineInAddGroupItems)
			a.Post("/group-order/{gid}/lock", h.DineInLockGroupOrder)

			// QR Session Ordering
			a.Post("/qr/start", h.DineInQRStart)
			a.Get("/qr/{token}", h.DineInQRSession)
			a.Post("/qr/{token}/order", h.DineInQROrder)
			a.Post("/qr/{token}/done", h.DineInQRDone)
			a.Post("/qr/{token}/unlock", h.DineInQRUnlock)

			// Reviews
			a.Post("/reservations/{id}/review", h.DineInCreateReview)
		})
	})

	api.Route("/returns", func(sub chi.Router) {
		sub.Use(authMw)
		sub.Get("/", h.ListMyReturns)
		sub.Post("/", h.CreateReturnShipment)
	})
}

func (h *Handler) RegisterPhase3MerchantRoutes(p chi.Router) {
	p.Group(func(di chi.Router) {
		di.Use(restaurant.RequireMerchantFeature(h.db, "dine_in"))
		di.Get("/my/reservations", h.MerchantListReservations)
		di.Put("/my/reservations/{id}/status", h.MerchantUpdateReservationStatus)
		di.Get("/my/dine-in/tables", h.MerchantGetDineInTables)
		h.RegisterMerchantDineInEnhancedRoutes(di)
	})
	h.RegisterFloorPlanMerchantRoutes(p)

	p.Get("/my/returns", h.MerchantListReturns)
	p.Put("/my/returns/{id}/inspect", h.MerchantInspectReturn)
}

func (h *Handler) RegisterPhase3DriverReturnRoutes(d chi.Router) {
	d.Get("/drivers/returns", h.DriverListReturns)
	d.Put("/drivers/returns/{id}/status", h.DriverUpdateReturnStatus)
}

func shortToken(prefix string) string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return prefix + "-" + strings.ToUpper(hex.EncodeToString(b))
}

// ── 1. Dine-In Table Reservations, QR Table Links & Curbside Pickup ──

func (h *Handler) ListMyReservations(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var rows []struct {
		ID              uuid.UUID `json:"id"`
		MerchantID      uuid.UUID `json:"merchant_id"`
		MerchantName    string    `json:"merchant_name"`
		MerchantAddress string    `json:"merchant_address"`
		MerchantLogo    *string   `json:"merchant_logo"`
		GuestName       string    `json:"guest_name"`
		GuestPhone      string    `json:"guest_phone"`
		PartySize       int       `json:"party_size"`
		ReservationTime time.Time `json:"reservation_time"`
		DurationMin     *int      `json:"duration_min"`
		TableCode       *string   `json:"table_code"`
		AreaName        *string   `json:"area_name"`
		BookingType     string    `json:"booking_type"`
		VehicleInfo     *string   `json:"vehicle_info"`
		Notes           *string   `json:"notes"`
		SpecialRequests *string   `json:"special_requests"`
		BillSplitMode   *string   `json:"bill_split_mode"`
		Status          string    `json:"status"`
		QRToken         string    `json:"qr_token"`
		HasPreorder     bool      `json:"has_preorder"`
		HasGroupOrder   bool      `json:"has_group_order"`
		ReviewRequested bool      `json:"review_requested"`
		CreatedAt       time.Time `json:"created_at"`
	}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT tr.id, tr.merchant_id, COALESCE(m.business_name, 'Restaurant') AS merchant_name,
		       COALESCE(m.full_address, '') AS merchant_address, m.logo AS merchant_logo,
		       tr.guest_name, COALESCE(tr.guest_phone, '') AS guest_phone, tr.party_size,
		       tr.reservation_time, tr.duration_min, tr.table_code,
		       (SELECT fa.name FROM floor_areas fa WHERE fa.id = tr.area_id) AS area_name,
		       tr.booking_type, tr.vehicle_info, tr.notes, tr.special_requests, tr.bill_split_mode,
		       tr.status, tr.qr_token,
		       (tr.preorder_id IS NOT NULL) AS has_preorder,
		       (tr.group_order_id IS NOT NULL) AS has_group_order,
		       COALESCE(tr.review_requested, FALSE) AS review_requested,
		       tr.created_at
		FROM table_reservations tr
		JOIN merchants m ON m.id = tr.merchant_id
		WHERE tr.user_id = ?
		ORDER BY tr.reservation_time DESC LIMIT 40`, uid,
	).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "My reservations", rows)
}

func (h *Handler) CreateReservation(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		MerchantID      string `json:"merchant_id"`
		BookingType     string `json:"booking_type"` // dine_in | curbside
		GuestName       string `json:"guest_name"`
		GuestPhone      string `json:"guest_phone"`
		PartySize       int    `json:"party_size"`
		ReservationTime string `json:"reservation_time"`
		VehicleInfo     string `json:"vehicle_info"`
		Notes           string `json:"notes"`
		// floor-plan booking (optional)
		AreaID     string   `json:"area_id"`
		Preference string   `json:"seating_preference"`
		TableIDs   []string `json:"table_ids"`
		// enhanced booking fields
		SpecialRequests string `json:"special_requests"`
		BillSplitMode   string `json:"bill_split_mode"` // single | equal | per_item | custom
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	mid, err := uuid.Parse(strings.TrimSpace(req.MerchantID))
	if err != nil {
		// Fallback to slug lookup if merchant_id is a slug
		var midStr string
		if err := h.db.WithContext(r.Context()).Raw(`SELECT id::text FROM merchants WHERE slug = ? LIMIT 1`, strings.TrimSpace(req.MerchantID)).Row().Scan(&midStr); err == nil && midStr != "" {
			mid, _ = uuid.Parse(midStr)
		}
		if mid == uuid.Nil {
			response.Error(w, http.StatusBadRequest, "Valid merchant_id is required")
			return
		}
	}
	bType := strings.ToLower(strings.TrimSpace(req.BookingType))
	if bType != "curbside" {
		bType = "dine_in"
	}
	if req.PartySize < 1 || req.PartySize > 30 {
		req.PartySize = 2
	}
	resTime := time.Now().Add(1 * time.Hour)
	if strings.TrimSpace(req.ReservationTime) != "" {
		if parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(req.ReservationTime)); err == nil {
			resTime = parsed
		} else if parsedLocal, err2 := time.Parse("2006-01-02T15:04", strings.TrimSpace(req.ReservationTime)); err2 == nil {
			resTime = parsedLocal
		}
	}

	var user struct {
		FullName string
		Phone    string
	}
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COALESCE(full_name, 'Guest') AS full_name, COALESCE(phone, '') AS phone FROM users WHERE id = ?`, uid).Scan(&user)
	guestName := strings.TrimSpace(req.GuestName)
	if guestName == "" {
		guestName = user.FullName
	}
	guestPhone := strings.TrimSpace(req.GuestPhone)
	if guestPhone == "" {
		guestPhone = user.Phone
	}
	if bType == "curbside" && strings.TrimSpace(req.VehicleInfo) == "" {
		response.Error(w, http.StatusBadRequest, "Vehicle details required for curbside pickup")
		return
	}

	if bType == "dine_in" {
		dineInState, stErr := tablebooking.ResolveMerchantDineInState(r.Context(), h.db, mid)
		if stErr == nil && !dineInState.Enabled {
			response.Error(w, http.StatusForbidden, "Dine-in table booking is not enabled for this store")
			return
		}
		// Merchants with a floor plan get real table assignment + availability checks.
		result, handled, ferr := h.fpReserve(r.Context(), mid, fpReserveInput{
			UserID: uid, GuestName: guestName, GuestPhone: guestPhone, PartySize: req.PartySize, Time: resTime,
			Notes: strings.TrimSpace(req.Notes), AreaID: strings.TrimSpace(req.AreaID),
			Preference: strings.ToLower(strings.TrimSpace(req.Preference)), TableIDs: req.TableIDs,
		})
		if ferr != nil {
			ferr.write(w)
			return
		}
		if handled {
			response.Success(w, http.StatusCreated, "Reservation submitted", result)
			return
		}
	}

	id := uuid.New()
	qr := shortToken("RES")
	splitMode := strings.TrimSpace(req.BillSplitMode)
	if splitMode == "" {
		splitMode = "single"
	}
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO table_reservations
			(id, merchant_id, user_id, guest_name, guest_phone, party_size, reservation_time, booking_type, vehicle_info, notes, special_requests, bill_split_mode, status, qr_token)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), ?, 'pending', ?)`,
		id, mid, uid, guestName, guestPhone, req.PartySize, resTime, bType,
		strings.TrimSpace(req.VehicleInfo), strings.TrimSpace(req.Notes),
		strings.TrimSpace(req.SpecialRequests), splitMode, qr,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Reservation submitted", map[string]interface{}{
		"id":       id,
		"qr_token": qr,
		"status":   "pending",
	})
}

func (h *Handler) CancelReservation(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid reservation ID")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE table_reservations SET status = 'cancelled', updated_at = now()
		WHERE id = ? AND user_id = ? AND status IN ('pending', 'confirmed')`, id, uid)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusBadRequest, "Reservation cannot be cancelled")
		return
	}
	response.Success(w, http.StatusOK, "Reservation cancelled", nil)
}

func (h *Handler) MerchantListReservations(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	// cashiers run the front desk, so they see and update reservations like the live floor view
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleStaff, merchantFixRoleCashier, merchantFixRoleAdmin) {
		return
	}
	status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	sql := `
		SELECT id, merchant_id, user_id, guest_name, COALESCE(guest_phone, '') AS guest_phone,
		       party_size, reservation_time, table_code, booking_type, vehicle_info, notes,
		       status, qr_token, created_at, array_to_string(table_ids, ',') AS table_ids_raw, duration_min,
		       COALESCE(seating_preference, '') AS seating_preference, seated_at
		FROM table_reservations WHERE merchant_id = ?`
	args := []interface{}{acc.MerchantID}
	if status != "" && status != "all" {
		sql += ` AND status = ?`
		args = append(args, status)
	}
	sql += ` ORDER BY CASE WHEN status = 'pending' THEN 0 WHEN status = 'confirmed' THEN 1 ELSE 2 END, reservation_time ASC LIMIT 100`

	var rows []struct {
		ID              uuid.UUID  `json:"id"`
		MerchantID      uuid.UUID  `json:"merchant_id"`
		UserID          uuid.UUID  `json:"user_id"`
		GuestName       string     `json:"guest_name"`
		GuestPhone      string     `json:"guest_phone"`
		PartySize       int        `json:"party_size"`
		ReservationTime time.Time  `json:"reservation_time"`
		TableCode       *string    `json:"table_code"`
		BookingType     string     `json:"booking_type"`
		VehicleInfo     *string    `json:"vehicle_info"`
		Notes           *string    `json:"notes"`
		Status          string     `json:"status"`
		QRToken         string     `json:"qr_token"`
		CreatedAt       time.Time  `json:"created_at"`
		TableIDsRaw     string     `json:"-" gorm:"column:table_ids_raw"`
		TableIDs        []string   `json:"table_ids" gorm:"-"`
		DurationMin     int        `json:"duration_min"`
		Preference      string     `json:"seating_preference" gorm:"column:seating_preference"`
		SeatedAt        *time.Time `json:"seated_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(sql, args...).Scan(&rows)
	for i := range rows {
		rows[i].TableIDs = fpSplit(rows[i].TableIDsRaw, ",")
	}
	response.Success(w, http.StatusOK, "Merchant reservations", rows)
}

func (h *Handler) MerchantUpdateReservationStatus(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleStaff, merchantFixRoleCashier, merchantFixRoleAdmin) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid reservation ID")
		return
	}
	var req struct {
		Status          string `json:"status"`
		TableCode       string `json:"table_code"`
		Force           bool   `json:"force"`
		ReservationTime string `json:"reservation_time"` // RFC3339 optional reschedule
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	st := strings.ToLower(strings.TrimSpace(req.Status))
	switch st {
	case "pending", "confirmed", "seated", "completed", "cancelled", "no_show":
	default:
		response.Error(w, http.StatusBadRequest, "Invalid status")
		return
	}
	if st == "seated" && !req.Force {
		if busy := h.fpOccupiedBy(r.Context(), acc.MerchantID, id); busy != "" {
			(&fpError{Status: http.StatusConflict, Code: "table_busy",
				En: fmt.Sprintf("Table %s still has guests seated", busy), Bn: ""}).write(w)
			return
		}
	}
	var newTime *time.Time
	if strings.TrimSpace(req.ReservationTime) != "" {
		t, err := time.Parse(time.RFC3339, req.ReservationTime)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid reservation_time")
			return
		}
		newTime = &t
	}
	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE table_reservations
		SET status = ?, table_code = COALESCE(NULLIF(?, ''), table_code),
		    reservation_time = COALESCE(?, reservation_time), updated_at = now()
		WHERE id = ? AND merchant_id = ?`,
		st, strings.TrimSpace(req.TableCode), newTime, id, acc.MerchantID,
	)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Reservation not found")
		return
	}
	h.fpSyncReservationStatus(r.Context(), acc.MerchantID, id, st)
	response.Success(w, http.StatusOK, "Reservation updated", map[string]string{"status": st})
}

func (h *Handler) MerchantGetDineInTables(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleStaff, merchantFixRoleCashier, merchantFixRoleAdmin) {
		return
	}
	var m struct {
		ID           uuid.UUID `json:"id"`
		BusinessName string    `json:"business_name"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`SELECT id, COALESCE(business_name, 'Restaurant') AS business_name FROM merchants WHERE id = ?`, acc.MerchantID).Scan(&m)

	var codes []string
	_ = h.db.WithContext(r.Context()).Raw(`SELECT code FROM dining_tables WHERE merchant_id = ? AND is_active
		ORDER BY length(code), code`, acc.MerchantID).Scan(&codes)
	tables := make([]map[string]interface{}, 0, 8)
	for _, code := range codes {
		tables = append(tables, map[string]interface{}{
			"table_code": code,
			"qr_path":    fmt.Sprintf("/restaurants/%s?table=%s&mode=dine_in", acc.MerchantID.String(), url.QueryEscape(code)),
		})
	}
	for i := 1; len(codes) == 0 && i <= 8; i++ {
		code := fmt.Sprintf("T-%02d", i)
		tables = append(tables, map[string]interface{}{
			"table_code": code,
			"qr_path":    fmt.Sprintf("/restaurants/%s?table=%s&mode=dine_in", acc.MerchantID.String(), code),
		})
	}
	response.Success(w, http.StatusOK, "Dine-in table QR codes", map[string]interface{}{
		"merchant_id":   acc.MerchantID,
		"merchant_name": m.BusinessName,
		"curbside_path": fmt.Sprintf("/restaurants/%s?mode=curbside", acc.MerchantID.String()),
		"tables":        tables,
	})
}

// ── 2. Reverse Logistics (Return Pickup Requests -> Rider -> Merchant Inspect & Refund) ──

func (h *Handler) ListMyReturns(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var rows []struct {
		ID               uuid.UUID  `json:"id"`
		OrderID          uuid.UUID  `json:"order_id"`
		OrderNumber      string     `json:"order_number"`
		MerchantName     string     `json:"merchant_name"`
		ReasonCategory   *string    `json:"reason_category"`
		Reason           *string    `json:"reason"`
		PickupAddress    *string    `json:"pickup_address"`
		PickupSlot       *string    `json:"pickup_slot"`
		RefundAmount     int64      `json:"-"`
		RefundAmountBDT  float64    `json:"refund_amount_bdt"`
		RefundMethod     *string    `json:"refund_method"`
		Status           string     `json:"status"`
		TrackingCode     *string    `json:"tracking_code"`
		InspectionResult *string    `json:"inspection_result"`
		InspectionNotes  *string    `json:"inspection_notes"`
		PickedUpAt       *time.Time `json:"picked_up_at"`
		ReceivedAt       *time.Time `json:"received_at"`
		InspectedAt      *time.Time `json:"inspected_at"`
		CreatedAt        time.Time  `json:"created_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT rs.id, rs.order_id, COALESCE(o.order_number, '') AS order_number,
		       COALESCE(m.business_name, 'Store') AS merchant_name,
		       rs.reason_category, rs.reason, rs.pickup_address, rs.pickup_slot,
		       rs.refund_amount, rs.refund_method, rs.status, rs.tracking_code,
		       rs.inspection_result, rs.inspection_notes, rs.picked_up_at, rs.received_at, rs.inspected_at, rs.created_at
		FROM return_shipments rs
		LEFT JOIN orders o ON o.id = rs.order_id
		LEFT JOIN merchants m ON m.id = rs.merchant_id
		WHERE rs.user_id = ?
		ORDER BY rs.created_at DESC LIMIT 40`, uid,
	).Scan(&rows)
	for i := range rows {
		rows[i].RefundAmountBDT = float64(rows[i].RefundAmount) / 100.0
	}
	response.Success(w, http.StatusOK, "My return shipments", rows)
}

func (h *Handler) CreateReturnShipment(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		OrderID        string   `json:"order_id"`
		ReasonCategory string   `json:"reason_category"` // damaged | wrong_item | missing_item | quality_issue | other
		Reason         string   `json:"reason"`
		Items          []string `json:"items"`
		PickupAddress  string   `json:"pickup_address"`
		PickupSlot     string   `json:"pickup_slot"`
		RefundMethod   string   `json:"refund_method"` // wallet | original
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	oid, err := uuid.Parse(strings.TrimSpace(req.OrderID))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Valid order_id is required")
		return
	}
	if strings.TrimSpace(req.Reason) == "" {
		response.Error(w, http.StatusBadRequest, "Reason is required")
		return
	}
	refMethod := strings.ToLower(strings.TrimSpace(req.RefundMethod))
	if refMethod != "original" {
		refMethod = "wallet"
	}

	var ord struct {
		ID              uuid.UUID
		UserID          uuid.UUID
		MerchantID      uuid.UUID
		Status          string
		TotalAmount     int64
		DeliveryAddress *string
	}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT id, user_id, merchant_id, status, total_amount, delivery_address
		FROM orders WHERE id = ? LIMIT 1`, oid,
	).Scan(&ord).Error; err != nil || ord.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Order not found")
		return
	}
	if ord.UserID != uid {
		response.Error(w, http.StatusForbidden, "Permission denied")
		return
	}
	if ord.Status != "delivered" {
		response.Error(w, http.StatusBadRequest, "Return requests can only be submitted for delivered orders")
		return
	}

	var dupCnt int64
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM return_shipments WHERE order_id = ? AND status NOT IN ('rejected', 'cancelled')`, oid).Scan(&dupCnt)
	if dupCnt > 0 {
		response.Error(w, http.StatusConflict, "A return pickup request already exists for this order")
		return
	}

	pickupAddr := strings.TrimSpace(req.PickupAddress)
	if pickupAddr == "" && ord.DeliveryAddress != nil {
		pickupAddr = *ord.DeliveryAddress
	}
	itemsJSON, _ := json.Marshal(req.Items)
	if len(itemsJSON) == 0 || string(itemsJSON) == "null" {
		itemsJSON = []byte("[]")
	}
	id := uuid.New()
	tracking := shortToken("RET")

	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO return_shipments
			(id, order_id, user_id, merchant_id, pickup_address, pickup_slot, reason, reason_category, items, refund_amount, refund_method, pickup_scheduled_at, tracking_code, status)
		VALUES (?, ?, ?, ?, ?, NULLIF(?, ''), ?, NULLIF(?, ''), ?::jsonb, ?, ?, now() + interval '4 hours', ?, 'requested')`,
		id, oid, uid, ord.MerchantID, pickupAddr, strings.TrimSpace(req.PickupSlot), strings.TrimSpace(req.Reason),
		strings.TrimSpace(req.ReasonCategory), string(itemsJSON), ord.TotalAmount, refMethod, tracking,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Return pickup requested", map[string]interface{}{
		"id":            id,
		"tracking_code": tracking,
		"status":        "requested",
	})
}

func (h *Handler) DriverListReturns(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var rows []struct {
		ID              uuid.UUID  `json:"id"`
		OrderID         uuid.UUID  `json:"order_id"`
		OrderNumber     string     `json:"order_number"`
		CustomerName    string     `json:"customer_name"`
		CustomerPhone   string     `json:"customer_phone"`
		MerchantName    string     `json:"merchant_name"`
		MerchantAddress string     `json:"merchant_address"`
		PickupAddress   *string    `json:"pickup_address"`
		PickupSlot      *string    `json:"pickup_slot"`
		ReasonCategory  *string    `json:"reason_category"`
		Status          string     `json:"status"`
		TrackingCode    *string    `json:"tracking_code"`
		CourierID       *uuid.UUID `json:"courier_id"`
		CreatedAt       time.Time  `json:"created_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT rs.id, rs.order_id, COALESCE(o.order_number, '') AS order_number,
		       COALESCE(u.full_name, 'Customer') AS customer_name,
		       COALESCE(u.phone, '') AS customer_phone,
		       COALESCE(m.business_name, 'Store') AS merchant_name,
		       COALESCE(m.full_address, '') AS merchant_address,
		       rs.pickup_address, rs.pickup_slot, rs.reason_category, rs.status, rs.tracking_code, rs.courier_id, rs.created_at
		FROM return_shipments rs
		LEFT JOIN orders o ON o.id = rs.order_id
		LEFT JOIN users u ON u.id = rs.user_id
		LEFT JOIN merchants m ON m.id = rs.merchant_id
		WHERE rs.status IN ('requested', 'pickup_scheduled', 'picked_up')
		   OR rs.courier_id = ?
		ORDER BY CASE WHEN rs.status = 'requested' THEN 0 ELSE 1 END, rs.created_at DESC LIMIT 60`, uid,
	).Scan(&rows)
	response.Success(w, http.StatusOK, "Rider reverse pickup queue", rows)
}

func (h *Handler) DriverUpdateReturnStatus(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid return ID")
		return
	}
	var req struct {
		Action string `json:"action"` // accept_pickup | picked_up | delivered_to_merchant
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	act := strings.ToLower(strings.TrimSpace(req.Action))
	var res *gorm.DB
	switch act {
	case "accept_pickup":
		res = h.db.WithContext(r.Context()).Exec(`
			UPDATE return_shipments SET status = 'pickup_scheduled', courier_id = ?, updated_at = now()
			WHERE id = ? AND status = 'requested'`, uid, id)
	case "picked_up":
		res = h.db.WithContext(r.Context()).Exec(`
			UPDATE return_shipments SET status = 'picked_up', courier_id = COALESCE(courier_id, ?), picked_up_at = now(), updated_at = now()
			WHERE id = ? AND ((status = 'requested' AND courier_id IS NULL) OR (status = 'pickup_scheduled' AND courier_id = ?))`, uid, id, uid)
	case "delivered_to_merchant":
		res = h.db.WithContext(r.Context()).Exec(`
			UPDATE return_shipments SET status = 'received_by_merchant', received_at = now(), updated_at = now()
			WHERE id = ? AND courier_id = ? AND status IN ('pickup_scheduled', 'picked_up')`, id, uid)
	default:
		response.Error(w, http.StatusBadRequest, "Invalid action")
		return
	}
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusBadRequest, "Return status transition invalid or not found")
		return
	}
	response.Success(w, http.StatusOK, "Return shipment updated", map[string]string{"action": act})
}

func (h *Handler) MerchantListReturns(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleStaff, merchantFixRoleAdmin) {
		return
	}
	var rows []struct {
		ID               uuid.UUID  `json:"id"`
		OrderID          uuid.UUID  `json:"order_id"`
		OrderNumber      string     `json:"order_number"`
		CustomerName     string     `json:"customer_name"`
		CustomerPhone    string     `json:"customer_phone"`
		ReasonCategory   *string    `json:"reason_category"`
		Reason           *string    `json:"reason"`
		PickupAddress    *string    `json:"pickup_address"`
		RefundAmount     int64      `json:"-"`
		RefundAmountBDT  float64    `json:"refund_amount_bdt"`
		RefundMethod     *string    `json:"refund_method"`
		Status           string     `json:"status"`
		TrackingCode     *string    `json:"tracking_code"`
		InspectionResult *string    `json:"inspection_result"`
		InspectionNotes  *string    `json:"inspection_notes"`
		PickedUpAt       *time.Time `json:"picked_up_at"`
		ReceivedAt       *time.Time `json:"received_at"`
		InspectedAt      *time.Time `json:"inspected_at"`
		CreatedAt        time.Time  `json:"created_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT rs.id, rs.order_id, COALESCE(o.order_number, '') AS order_number,
		       COALESCE(u.full_name, 'Customer') AS customer_name, COALESCE(u.phone, '') AS customer_phone,
		       rs.reason_category, rs.reason, rs.pickup_address, rs.refund_amount, rs.refund_method,
		       rs.status, rs.tracking_code, rs.inspection_result, rs.inspection_notes,
		       rs.picked_up_at, rs.received_at, rs.inspected_at, rs.created_at
		FROM return_shipments rs
		LEFT JOIN orders o ON o.id = rs.order_id
		LEFT JOIN users u ON u.id = rs.user_id
		WHERE rs.merchant_id = ?
		ORDER BY CASE WHEN rs.status IN ('received_by_merchant','picked_up','requested') THEN 0 ELSE 1 END, rs.created_at DESC LIMIT 80`, acc.MerchantID,
	).Scan(&rows)
	for i := range rows {
		rows[i].RefundAmountBDT = float64(rows[i].RefundAmount) / 100.0
	}
	response.Success(w, http.StatusOK, "Merchant return shipments", rows)
}

func (h *Handler) MerchantInspectReturn(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleAdmin) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid return ID")
		return
	}
	var req struct {
		InspectionResult string  `json:"inspection_result"` // approved | partial | rejected
		InspectionNotes  string  `json:"inspection_notes"`
		RefundAmountBDT  float64 `json:"refund_amount_bdt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	resType := strings.ToLower(strings.TrimSpace(req.InspectionResult))
	if resType != "approved" && resType != "partial" && resType != "rejected" {
		response.Error(w, http.StatusBadRequest, "inspection_result must be approved, partial, or rejected")
		return
	}

	var refundedBDT float64
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var rs struct {
			ID           uuid.UUID
			OrderID      uuid.UUID
			UserID       uuid.UUID
			MerchantID   uuid.UUID
			RefundAmount int64
			Status       string
			TrackingCode string
		}
		if err := tx.Raw(`
			SELECT id, order_id, user_id, merchant_id, refund_amount, status, COALESCE(tracking_code, '') AS tracking_code
			FROM return_shipments WHERE id = ? AND merchant_id = ? FOR UPDATE`, id, acc.MerchantID,
		).Scan(&rs).Error; err != nil || rs.ID == uuid.Nil {
			return fmt.Errorf("return shipment not found")
		}
		if rs.Status == "completed" || rs.Status == "rejected" {
			return fmt.Errorf("This return has already been finalized")
		}

		finalPaisa := rs.RefundAmount
		if req.RefundAmountBDT > 0 && resType == "partial" {
			finalPaisa = minInt64(rs.RefundAmount, int64(math.Round(req.RefundAmountBDT*100)))
		}
		if resType == "rejected" {
			finalPaisa = 0
		}
		nextStatus := "completed"
		if resType == "rejected" {
			nextStatus = "rejected"
		}

		if err := tx.Exec(`
			UPDATE return_shipments
			SET inspection_result = ?, inspection_notes = NULLIF(?, ''), inspected_at = now(),
			    refund_amount = ?, status = ?, updated_at = now()
			WHERE id = ?`,
			resType, strings.TrimSpace(req.InspectionNotes), finalPaisa, nextStatus, rs.ID,
		).Error; err != nil {
			return err
		}

		if finalPaisa > 0 {
			walID, walBal, err := ensureWalletRowTx(tx, rs.UserID)
			if err != nil {
				return err
			}
			newBal := walBal + finalPaisa
			if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newBal, walID).Error; err != nil {
				return err
			}
			if err := tx.Exec(`
				INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
				VALUES (gen_random_uuid(), ?, 'credit', ?, ?, 'return_refund', ?, ?, now())`,
				walID, finalPaisa, newBal, rs.ID, fmt.Sprintf("Return Refund (%s)", rs.TrackingCode),
			).Error; err != nil {
				return err
			}
			payStatus := "refunded"
			if resType == "partial" {
				payStatus = "partially_refunded"
			}
			_ = tx.Exec(`UPDATE orders SET payment_status = ?, updated_at = now() WHERE id = ?`, payStatus, rs.OrderID).Error
			refundedBDT = float64(finalPaisa) / 100.0
		}
		return nil
	})
	if txErr != nil {
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusOK, fmt.Sprintf("Return inspection saved (Refund BDT %.2f)", refundedBDT), map[string]interface{}{
		"refunded_bdt": refundedBDT,
		"result":       resType,
	})
}
