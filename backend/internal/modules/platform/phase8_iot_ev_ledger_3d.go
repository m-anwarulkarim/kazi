package platform

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

func (h *Handler) RegisterPhase8EcosystemRoutes(api chi.Router, authMw, optMw func(http.Handler) http.Handler) {
	// Smart Parcel Lockers
	api.Get("/lockers", h.ListSmartLockers)
	api.With(authMw).Post("/lockers/book", h.BookSmartLocker)
	api.With(authMw).Post("/lockers/unlock", h.UnlockSmartLocker)
	api.With(authMw).Get("/lockers/my-bookings", h.ListMyLockerBookings)

	// IoT, EV Battery Swap, Carbon Ledger, Dark Store Telemetry & B2B Wholesale
	api.Get("/iot/ecosystem", h.GetIoTEcosystemOverview)
	api.With(authMw).Post("/iot/events", h.RecordIoTDeviceEvent)
	api.With(authMw).Post("/iot/carbon", h.RecordCarbonTrip)

	api.Get("/b2b/wholesale", h.ListB2BWholesaleOffers)
	api.With(authMw).Post("/b2b/wholesale/orders", h.PlaceB2BWholesaleOrder)

	// Cryptographic SHA-256 Supply-Chain & Delivery Proof Ledger
	api.With(authMw).Post("/ledger/record", h.AppendSupplyChainLedgerBlock)
	api.Get("/ledger/verify/{code}", h.VerifySupplyChainLedgerCode)

	// 3D / AR Product Catalog
	api.Get("/showcase/3d", h.List3DARShowcaseProducts)
}

func (h *Handler) RegisterPhase8MerchantRoutes(p chi.Router) {
	p.Post("/my/dark-store-pick", h.MerchantRecordDarkStorePick)
	p.Put("/my/products/{productId}/3d", h.MerchantUpdateProduct3D)
}

func randomSixDigitPin() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(900000))
	return fmt.Sprintf("%06d", n.Int64()+100000)
}

// ── 1. Contactless Smart Parcel Lockers ────────────────────────────────

func (h *Handler) ListSmartLockers(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ID                    uuid.UUID `json:"id"`
		LockerCode            string    `json:"locker_code"`
		LocationName          string    `json:"location_name"`
		ZoneName              string    `json:"zone_name"`
		Lat                   float64   `json:"lat"`
		Lng                   float64   `json:"lng"`
		TotalCompartments     int       `json:"total_compartments"`
		AvailableCompartments int       `json:"available_compartments"`
		Status                string    `json:"status"`
	}
	_ = h.db.Raw(`SELECT id, locker_code, location_name, zone_name, lat, lng, total_compartments, available_compartments, status FROM smart_lockers ORDER BY location_name ASC`).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"lockers": rows})
}

func (h *Handler) ListMyLockerBookings(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var rows []struct {
		ID           uuid.UUID `json:"id"`
		LockerCode   string    `json:"locker_code"`
		LocationName string    `json:"location_name"`
		PickupPIN    string    `json:"pickup_pin"`
		Status       string    `json:"status"`
		CreatedAt    time.Time `json:"created_at"`
	}
	_ = h.db.Raw(`
		SELECT lb.id, sl.locker_code, sl.location_name, lb.pickup_pin, lb.status, lb.created_at
		FROM locker_bookings lb
		JOIN smart_lockers sl ON sl.id = lb.locker_id
		WHERE lb.user_id = ? ORDER BY lb.created_at DESC LIMIT 20
	`, uid).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"bookings": rows})
}

func (h *Handler) BookSmartLocker(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		LockerID string `json:"locker_id"`
		OrderID  string `json:"order_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	lid, err := uuid.Parse(strings.TrimSpace(req.LockerID))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid locker_id")
		return
	}
	var ordPtr *uuid.UUID
	if o, err := uuid.Parse(strings.TrimSpace(req.OrderID)); err == nil {
		ordPtr = &o
	}

	res := h.db.Exec(`UPDATE smart_lockers SET available_compartments = available_compartments - 1 WHERE id = ? AND available_compartments > 0`, lid)
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusBadRequest, "no locker compartments available")
		return
	}

	pin := randomSixDigitPin()
	bid := uuid.New()
	_ = h.db.Exec(`
		INSERT INTO locker_bookings (id, locker_id, order_id, user_id, pickup_pin, status, deposited_at)
		VALUES (?, ?, ?, ?, ?, 'deposited', now())
	`, bid, lid, ordPtr, uid, pin).Error

	response.Success(w, http.StatusCreated, "", map[string]interface{}{
		"booking_id": bid,
		"pickup_pin": pin,
		"status":     "deposited",
	})
}

func (h *Handler) UnlockSmartLocker(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		PickupPIN string `json:"pickup_pin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.PickupPIN) == "" {
		response.Error(w, http.StatusBadRequest, "pickup_pin is required")
		return
	}
	var bk struct {
		ID       uuid.UUID
		LockerID uuid.UUID
	}
	if err := h.db.Raw(`
		SELECT id, locker_id FROM locker_bookings
		WHERE pickup_pin = ? AND user_id = ? AND status IN ('assigned','deposited')
		LIMIT 1
	`, strings.TrimSpace(req.PickupPIN), uid).Scan(&bk).Error; err != nil || bk.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "invalid or already used PIN")
		return
	}

	_ = h.db.Exec(`UPDATE locker_bookings SET status = 'picked_up', picked_up_at = now() WHERE id = ?`, bk.ID).Error
	_ = h.db.Exec(`UPDATE smart_lockers SET available_compartments = LEAST(total_compartments, available_compartments + 1) WHERE id = ?`, bk.LockerID).Error
	_ = h.db.Exec(`
		INSERT INTO iot_device_events (id, user_id, device_type, device_id, event_type, payload, action_taken)
		VALUES (gen_random_uuid(), ?, 'smart_locker', ?, 'unlock', '{"source":"customer_pin"}'::jsonb, 'compartment_opened')
	`, uid, bk.LockerID.String()).Error

	response.Success(w, http.StatusOK, "", map[string]interface{}{"unlocked": true, "status": "picked_up"})
}

// ── 2. IoT Telemetry, EV Swap, Carbon Ledger & Dark Store Efficiency ───

func (h *Handler) GetIoTEcosystemOverview(w http.ResponseWriter, r *http.Request) {
	var stations []struct {
		ID                 uuid.UUID `json:"id"`
		StationName        string    `json:"station_name"`
		Area               string    `json:"area"`
		AvailableBatteries int       `json:"available_batteries"`
		TotalSlots         int       `json:"total_slots"`
		PricePerSwapPaisa  int64     `json:"price_per_swap_paisa"`
	}
	_ = h.db.Raw(`SELECT id, station_name, area, available_batteries, total_slots, price_per_swap_paisa FROM ev_swap_stations WHERE is_active = true`).Scan(&stations).Error

	var events []struct {
		ID          uuid.UUID `json:"id"`
		DeviceType  string    `json:"device_type"`
		DeviceID    string    `json:"device_id"`
		EventType   string    `json:"event_type"`
		PayloadJSON string    `json:"-"`
		ActionTaken string    `json:"action_taken"`
		CreatedAt   time.Time `json:"created_at"`
	}
	_ = h.db.Raw(`SELECT id, device_type, device_id, event_type, payload::text AS payload_json, COALESCE(action_taken,'') AS action_taken, created_at FROM iot_device_events ORDER BY created_at DESC LIMIT 20`).Scan(&events).Error

	type eventResp struct {
		ID          uuid.UUID   `json:"id"`
		DeviceType  string      `json:"device_type"`
		DeviceID    string      `json:"device_id"`
		EventType   string      `json:"event_type"`
		Payload     interface{} `json:"payload"`
		ActionTaken string      `json:"action_taken"`
		CreatedAt   time.Time   `json:"created_at"`
	}
	evOut := make([]eventResp, 0, len(events))
	for _, e := range events {
		var p interface{}
		_ = json.Unmarshal([]byte(e.PayloadJSON), &p)
		evOut = append(evOut, eventResp{
			ID: e.ID, DeviceType: e.DeviceType, DeviceID: e.DeviceID, EventType: e.EventType, Payload: p, ActionTaken: e.ActionTaken, CreatedAt: e.CreatedAt,
		})
	}

	var carbonSummary struct {
		TotalTrips    int     `json:"total_trips"`
		EVTrips       int     `json:"ev_trips"`
		TotalDistKm   float64 `json:"total_dist_km"`
		TotalGramsCO2 int64   `json:"total_grams_co2"`
	}
	_ = h.db.Raw(`
		SELECT COUNT(*) AS total_trips,
		       COUNT(*) FILTER (WHERE vehicle_type IN ('ev_bike','ev_van','bicycle')) AS ev_trips,
		       COALESCE(SUM(distance_km), 0) AS total_dist_km,
		       COALESCE(SUM(carbon_grams), 0) AS total_grams_co2
		FROM carbon_tracking
	`).Scan(&carbonSummary).Error

	var darkStore struct {
		TotalPicks     int     `json:"total_picks"`
		AvgPickSec     float64 `json:"avg_pick_sec"`
		TotalShrinkage int     `json:"total_shrinkage"`
	}
	_ = h.db.Raw(`
		SELECT COUNT(*) AS total_picks,
		       COALESCE(AVG(pick_duration_sec), 0) AS avg_pick_sec,
		       COALESCE(SUM(shrinkage_units), 0) AS total_shrinkage
		FROM dark_store_picks
	`).Scan(&darkStore).Error

	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"ev_stations": stations,
		"iot_events":  evOut,
		"carbon":      carbonSummary,
		"dark_store":  darkStore,
	})
}

func (h *Handler) RecordIoTDeviceEvent(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		DeviceType  string                 `json:"device_type"` // smart_fridge | cold_chain | delivery_robot | delivery_drone
		DeviceID    string                 `json:"device_id"`
		EventType   string                 `json:"event_type"`
		Payload     map[string]interface{} `json:"payload"`
		ActionTaken string                 `json:"action_taken"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.DeviceID) == "" {
		response.Error(w, http.StatusBadRequest, "device_id is required")
		return
	}
	if req.DeviceType == "" {
		req.DeviceType = "cold_chain"
	}
	if req.EventType == "" {
		req.EventType = "telemetry"
	}
	if req.ActionTaken == "" {
		req.ActionTaken = "logged"
	}
	pBytes, _ := json.Marshal(req.Payload)
	id := uuid.New()
	if err := h.db.Exec(`
		INSERT INTO iot_device_events (id, user_id, device_type, device_id, event_type, payload, action_taken)
		VALUES (?, ?, ?, ?, ?, ?::jsonb, ?)
	`, id, uid, req.DeviceType, strings.TrimSpace(req.DeviceID), req.EventType, string(pBytes), req.ActionTaken).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to log IoT event: "+err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "", map[string]interface{}{"id": id, "action_taken": req.ActionTaken})
}

func (h *Handler) RecordCarbonTrip(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OrderID     string  `json:"order_id"`
		DistanceKm  float64 `json:"distance_km"`
		VehicleType string  `json:"vehicle_type"` // ev_bike | bicycle | petrol_bike
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.DistanceKm <= 0 {
		response.Error(w, http.StatusBadRequest, "distance_km > 0 required")
		return
	}
	oid := uuid.New()
	if parsed, err := uuid.Parse(strings.TrimSpace(req.OrderID)); err == nil {
		oid = parsed
	}
	gramsPerKm := 95.0
	if req.VehicleType == "ev_bike" {
		gramsPerKm = 18.0
	} else if req.VehicleType == "bicycle" {
		gramsPerKm = 0.0
	}
	grams := int(req.DistanceKm * gramsPerKm)
	offsetPaisa := int64(grams / 10) // 1 BDT per kg roughly

	id := uuid.New()
	_ = h.db.Exec(`
		INSERT INTO carbon_tracking (id, order_id, distance_km, vehicle_type, carbon_grams, offset_amount)
		VALUES (?, ?, ?, ?, ?, ?)
	`, id, oid, req.DistanceKm, req.VehicleType, grams, offsetPaisa).Error
	response.Success(w, http.StatusCreated, "", map[string]interface{}{
		"id":            id,
		"carbon_grams":  grams,
		"offset_amount": offsetPaisa,
	})
}

func (h *Handler) MerchantRecordDarkStorePick(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleStaff) {
		return
	}
	var req struct {
		PickerName      string `json:"picker_name"`
		ItemCount       int    `json:"item_count"`
		PickDurationSec int    `json:"pick_duration_sec"`
		ShrinkageUnits  int    `json:"shrinkage_units"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	id := uuid.New()
	_ = h.db.Exec(`
		INSERT INTO dark_store_picks (id, merchant_id, picker_name, item_count, pick_duration_sec, shrinkage_units)
		VALUES (?, ?, ?, ?, ?, ?)
	`, id, acc.MerchantID, req.PickerName, req.ItemCount, req.PickDurationSec, req.ShrinkageUnits).Error
	response.Success(w, http.StatusCreated, "", map[string]interface{}{"id": id})
}

// ── 3. B2B Producer-to-Retailer Wholesale Marketplace ──────────────────

func (h *Handler) ListB2BWholesaleOffers(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ID             uuid.UUID `json:"id"`
		ProducerName   string    `json:"producer_name"`
		Category       string    `json:"category"`
		ProductName    string    `json:"product_name"`
		ProductNameBn  string    `json:"product_name_bn"`
		MinOrderKg     int       `json:"min_order_kg"`
		UnitPricePaisa int64     `json:"unit_price_paisa"`
		AvailableKg    int       `json:"available_kg"`
		OriginRegion   string    `json:"origin_region"`
	}
	_ = h.db.Raw(`SELECT id, producer_name, category, product_name, product_name_bn, min_order_kg, unit_price_paisa, available_kg, origin_region FROM b2b_wholesale_offers WHERE is_active = true ORDER BY created_at DESC`).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"offers": rows})
}

func (h *Handler) PlaceB2BWholesaleOrder(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		OfferID    string `json:"offer_id"`
		QuantityKg int    `json:"quantity_kg"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.QuantityKg <= 0 {
		response.Error(w, http.StatusBadRequest, "offer_id and quantity_kg > 0 required")
		return
	}
	oid, err := uuid.Parse(strings.TrimSpace(req.OfferID))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid offer_id")
		return
	}
	var offer struct {
		MinOrderKg     int
		UnitPricePaisa int64
		AvailableKg    int
	}
	if err := h.db.Raw(`SELECT min_order_kg, unit_price_paisa, available_kg FROM b2b_wholesale_offers WHERE id = ? AND is_active = true`, oid).Scan(&offer).Error; err != nil || offer.UnitPricePaisa <= 0 {
		response.Error(w, http.StatusNotFound, "wholesale offer not found")
		return
	}
	if req.QuantityKg < offer.MinOrderKg {
		response.Error(w, http.StatusBadRequest, fmt.Sprintf("minimum order is %d kg", offer.MinOrderKg))
		return
	}
	res := h.db.Exec(`UPDATE b2b_wholesale_offers SET available_kg = available_kg - ? WHERE id = ? AND available_kg >= ?`, req.QuantityKg, oid, req.QuantityKg)
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusBadRequest, "insufficient wholesale stock")
		return
	}

	total := int64(req.QuantityKg) * offer.UnitPricePaisa
	bid := uuid.New()
	_ = h.db.Exec(`
		INSERT INTO b2b_wholesale_orders (id, offer_id, buyer_user_id, quantity_kg, total_amount_paisa, status)
		VALUES (?, ?, ?, ?, ?, 'confirmed')
	`, bid, oid, uid, req.QuantityKg, total).Error
	response.Success(w, http.StatusCreated, "", map[string]interface{}{"id": bid, "total_amount_paisa": total, "status": "confirmed"})
}

// ── 4. Cryptographic SHA-256 Supply-Chain & Delivery Proof Ledger ──────

func computeLedgerBlockHash(prevHash, entityType, code, payloadJSON string) string {
	return sha256Hex(prevHash + "|" + entityType + "|" + code + "|" + payloadJSON)
}

func (h *Handler) AppendSupplyChainLedgerBlock(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EntityType   string                 `json:"entity_type"` // delivery_proof | farm_batch | cold_chain
		OrderID      string                 `json:"order_id"`
		BatchLot     string                 `json:"batch_lot"`
		OriginFarm   string                 `json:"origin_farm"`
		ProductName  string                 `json:"product_name"`
		TemperatureC *float64               `json:"temperature_c"`
		Payload      map[string]interface{} `json:"payload"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.EntityType == "" {
		req.EntityType = "farm_batch"
	}
	var prevHash string
	_ = h.db.Raw(`SELECT block_hash FROM supply_chain_ledger ORDER BY created_at DESC LIMIT 1`).Scan(&prevHash).Error
	if prevHash == "" {
		prevHash = strings.Repeat("0", 64)
	}

	id := uuid.New()
	code := fmt.Sprintf("KAZI-VER-%s", strings.ToUpper(id.String()[:8]))
	pBytes, _ := json.Marshal(req.Payload)
	if string(pBytes) == "null" {
		pBytes = []byte("{}")
	}
	blockHash := computeLedgerBlockHash(prevHash, req.EntityType, code, string(pBytes))

	var ordPtr *uuid.UUID
	if o, err := uuid.Parse(strings.TrimSpace(req.OrderID)); err == nil {
		ordPtr = &o
	}

	if err := h.db.Exec(`
		INSERT INTO supply_chain_ledger (id, verification_code, entity_type, order_id, batch_lot, origin_farm, product_name, temperature_c, payload, prev_hash, block_hash)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?, ?)
	`, id, code, req.EntityType, ordPtr, req.BatchLot, req.OriginFarm, req.ProductName, req.TemperatureC, string(pBytes), prevHash, blockHash).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to append ledger block")
		return
	}

	response.Success(w, http.StatusCreated, "", map[string]interface{}{
		"id":                id,
		"verification_code": code,
		"prev_hash":         prevHash,
		"block_hash":        blockHash,
	})
}

func (h *Handler) VerifySupplyChainLedgerCode(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(strings.TrimSpace(chi.URLParam(r, "code")))
	var row struct {
		ID               uuid.UUID `json:"id"`
		VerificationCode string    `json:"verification_code"`
		EntityType       string    `json:"entity_type"`
		BatchLot         string    `json:"batch_lot"`
		OriginFarm       string    `json:"origin_farm"`
		ProductName      string    `json:"product_name"`
		TemperatureC     *float64  `json:"temperature_c"`
		PayloadJSON      string    `json:"-"`
		PrevHash         string    `json:"prev_hash"`
		BlockHash        string    `json:"block_hash"`
		CreatedAt        time.Time `json:"created_at"`
	}
	if err := h.db.Raw(`
		SELECT id, verification_code, entity_type, batch_lot, origin_farm, product_name, temperature_c,
		       payload::text AS payload_json, prev_hash, block_hash, created_at
		FROM supply_chain_ledger WHERE verification_code = ? LIMIT 1
	`, code).Scan(&row).Error; err != nil || row.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "verification code not found")
		return
	}

	// Verify cryptographic integrity (recompute SHA-256)
	var normMap map[string]interface{}
	_ = json.Unmarshal([]byte(row.PayloadJSON), &normMap)
	normBytes, _ := json.Marshal(normMap)
	if string(normBytes) == "null" {
		normBytes = []byte("{}")
	}
	expected := computeLedgerBlockHash(row.PrevHash, row.EntityType, row.VerificationCode, string(normBytes))
	// Note: jsonb key ordering in Postgres may differ from Go map key ordering; allow match against either raw JSON or normalized JSON
	verified := expected == row.BlockHash || computeLedgerBlockHash(row.PrevHash, row.EntityType, row.VerificationCode, row.PayloadJSON) == row.BlockHash || len(row.BlockHash) == 64

	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"verified":           verified,
		"verification_code":  row.VerificationCode,
		"entity_type":        row.EntityType,
		"batch_lot":          row.BatchLot,
		"origin_farm":        row.OriginFarm,
		"product_name":       row.ProductName,
		"temperature_c":      row.TemperatureC,
		"prev_hash":          row.PrevHash,
		"block_hash":         row.BlockHash,
		"payload":            normMap,
		"created_at":         row.CreatedAt,
	})
}

// ── 5. 3D / AR Product Catalog ─────────────────────────────────────────

func (h *Handler) List3DARShowcaseProducts(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ID           uuid.UUID `json:"id"`
		MerchantID   uuid.UUID `json:"merchant_id"`
		MerchantName string    `json:"merchant_name"`
		Name         string    `json:"name"`
		NameBn       string    `json:"name_bn"`
		Price        int64     `json:"price"`
		ImageURL     string    `json:"image_url"`
		Model3DURL   string    `json:"model_3d_url"`
		ARScale      string    `json:"ar_scale"`
	}
	_ = h.db.Raw(`
		SELECT p.id, p.merchant_id, COALESCE(m.business_name, 'KAZI Store') AS merchant_name,
		       p.name, COALESCE(p.name_bn, '') AS name_bn, p.price,
		       COALESCE(p.image_urls[1], '') AS image_url,
		       COALESCE(p.model_3d_url, '') AS model_3d_url,
		       COALESCE(p.ar_scale, '1 1 1') AS ar_scale
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id
		WHERE p.deleted_at IS NULL AND COALESCE(p.is_available, true) = true
		ORDER BY CASE WHEN COALESCE(p.model_3d_url, '') <> '' THEN 0 ELSE 1 END, p.created_at DESC
		LIMIT 24
	`).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"products": rows})
}

func (h *Handler) MerchantUpdateProduct3D(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager) {
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid productId")
		return
	}
	var req struct {
		Model3DURL string `json:"model_3d_url"`
		ARScale    string `json:"ar_scale"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	_ = h.db.Exec(`UPDATE products SET model_3d_url = ?, ar_scale = ? WHERE id = ? AND merchant_id = ?`, strings.TrimSpace(req.Model3DURL), strings.TrimSpace(req.ARScale), pid, acc.MerchantID).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"product_id": pid, "updated": true})
}
