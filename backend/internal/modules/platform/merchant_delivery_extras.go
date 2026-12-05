package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// Merchant "Deliveries" extras: vehicle choice, scheduled pickups, the saved-address book and the
// list of store orders that can be sent with a rider. Everything the frontend shows comes from here.

const (
	deliveryScheduleMinLead  = 20 * time.Minute
	deliveryScheduleMaxAhead = 14 * 24 * time.Hour
	// A scheduled parcel is offered to riders this long before its pickup time.
	deliveryReleaseLead = 25 * time.Minute
	deliveryAddressCap  = 200
	// Largest batch the bulk-send screen accepts (the client books them one by one).
	deliveryBulkMax = 25
)

// EnsureDeliveryExtrasSchema mirrors migration 000122 so the feature works even when SQL migrations
// have not been run manually.
func EnsureDeliveryExtrasSchema(db *gorm.DB) {
	if db == nil {
		return
	}
	stmts := []string{
		`ALTER TABLE parcel_orders
			ADD COLUMN IF NOT EXISTS vehicle_type VARCHAR(20) NOT NULL DEFAULT 'bike',
			ADD COLUMN IF NOT EXISTS scheduled_at TIMESTAMPTZ,
			ADD COLUMN IF NOT EXISTS dispatch_released_at TIMESTAMPTZ`,
		`CREATE INDEX IF NOT EXISTS idx_parcel_orders_scheduled_pending
			ON parcel_orders (scheduled_at)
			WHERE scheduled_at IS NOT NULL AND dispatch_released_at IS NULL`,
		`CREATE TABLE IF NOT EXISTS merchant_delivery_addresses (
			id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			merchant_id    UUID NOT NULL,
			label          VARCHAR(60) NOT NULL DEFAULT '',
			receiver_name  VARCHAR(120) NOT NULL,
			receiver_phone VARCHAR(20) NOT NULL,
			address        TEXT NOT NULL,
			lat            DOUBLE PRECISION NOT NULL,
			lng            DOUBLE PRECISION NOT NULL,
			created_by     UUID,
			created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (merchant_id, receiver_phone, address)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_mda_merchant ON merchant_delivery_addresses (merchant_id, created_at DESC)`,
	}
	for _, s := range stmts {
		if err := db.Exec(s).Error; err != nil {
			log.Printf("[delivery] ensure schema: %v", err)
		}
	}
}

// ── vehicles ────────────────────────────────────────────────────────

type deliveryVehicle struct {
	Key        string  `json:"key"`
	En         string  `json:"en"`
	Bn         string  `json:"bn"`
	Multiplier float64 `json:"multiplier"`
}

// Keys must match the rider vehicle families the dispatcher understands (bike / car). Admins may
// relabel them or change the multiplier through system_settings key delivery.vehicles.
var defaultDeliveryVehicles = []deliveryVehicle{
	{"bike", "Bike", "বাইক", 1},
	{"car", "Car", "গাড়ি", 2.2},
}

func (h *Handler) deliverySetting(ctx context.Context, key string) string {
	var raw string
	_ = h.db.WithContext(ctx).Raw(`SELECT value FROM system_settings WHERE key = ?`, key).Scan(&raw).Error
	return strings.TrimSpace(raw)
}

func (h *Handler) deliveryVehicles(ctx context.Context) []deliveryVehicle {
	out := append([]deliveryVehicle(nil), defaultDeliveryVehicles...)
	raw := h.deliverySetting(ctx, "delivery.vehicles")
	if raw == "" {
		return out
	}
	var custom []deliveryVehicle
	if json.Unmarshal([]byte(raw), &custom) != nil {
		return out
	}
	valid := make([]deliveryVehicle, 0, len(custom))
	for _, v := range custom {
		v.Key = strings.ToLower(strings.TrimSpace(v.Key))
		if (v.Key != "bike" && v.Key != "car") || v.Multiplier <= 0 || v.Multiplier > 10 || strings.TrimSpace(v.En) == "" {
			continue
		}
		valid = append(valid, v)
	}
	if len(valid) == 0 {
		return out
	}
	return valid
}

// deliveryVehicleFor resolves a requested vehicle key to its canonical key and fare multiplier.
// An empty key means the first (default) vehicle.
func (h *Handler) deliveryVehicleFor(ctx context.Context, key string) (string, float64, bool) {
	list := h.deliveryVehicles(ctx)
	key = strings.ToLower(strings.TrimSpace(key))
	if key == "" {
		return list[0].Key, list[0].Multiplier, true
	}
	for _, v := range list {
		if v.Key == key {
			return v.Key, v.Multiplier, true
		}
	}
	return "", 0, false
}

// ── address book ────────────────────────────────────────────────────

type deliveryAddress struct {
	ID            uuid.UUID `json:"id" gorm:"column:id"`
	Label         string    `json:"label" gorm:"column:label"`
	ReceiverName  string    `json:"receiver_name" gorm:"column:receiver_name"`
	ReceiverPhone string    `json:"receiver_phone" gorm:"column:receiver_phone"`
	Address       string    `json:"address" gorm:"column:address"`
	Lat           float64   `json:"lat" gorm:"column:lat"`
	Lng           float64   `json:"lng" gorm:"column:lng"`
	CreatedAt     time.Time `json:"created_at" gorm:"column:created_at"`
}

var deliveryAddressGate = []string{merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleCashier, merchantFixRoleAdmin}

// GET /restaurants/my/delivery-addresses
func (h *Handler) ListDeliveryAddresses(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, deliveryAddressGate...) {
		return
	}
	rows := []deliveryAddress{}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT id, label, receiver_name, receiver_phone, address, lat, lng, created_at
		FROM merchant_delivery_addresses WHERE merchant_id = ?
		ORDER BY created_at DESC LIMIT ?`, acc.MerchantID, deliveryAddressCap).Scan(&rows).Error; err != nil {
		merchantFixInternal(w, "delivery-addresses list", err)
		return
	}
	response.Success(w, http.StatusOK, "Saved addresses", rows)
}

// POST /restaurants/my/delivery-addresses (upsert by merchant + phone + address)
func (h *Handler) SaveDeliveryAddress(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Label         string  `json:"label"`
		ReceiverName  string  `json:"receiver_name"`
		ReceiverPhone string  `json:"receiver_phone"`
		Address       string  `json:"address"`
		Lat           float64 `json:"lat"`
		Lng           float64 `json:"lng"`
	}
	if !dispatchCoreDecode(w, r, &req) {
		return
	}
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, deliveryAddressGate...) {
		return
	}
	name := truncateRunes(strings.TrimSpace(req.ReceiverName), 120)
	addr := truncateRunes(strings.TrimSpace(req.Address), 500)
	label := truncateRunes(strings.TrimSpace(req.Label), 60)
	if name == "" || addr == "" {
		merchantFixFail(w, http.StatusBadRequest, "receiver_required",
			"Customer name and address are required", "কাস্টমারের নাম ও ঠিকানা আবশ্যক")
		return
	}
	phone, _, ok := dispatchBookNormalizePhone(req.ReceiverPhone)
	if !ok {
		merchantFixFail(w, http.StatusBadRequest, "invalid_phone",
			"Enter a valid mobile number", "সঠিক মোবাইল নম্বর দিন")
		return
	}
	if !dispatchBookValidCoords(req.Lat, req.Lng) {
		merchantFixFail(w, http.StatusBadRequest, "invalid_coordinates",
			"Pick the exact location on the map", "ম্যাপে সঠিক লোকেশন বাছাই করুন")
		return
	}

	ctx := r.Context()
	var total int64
	_ = h.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM merchant_delivery_addresses WHERE merchant_id = ?`, acc.MerchantID).Scan(&total).Error
	var exists int64
	_ = h.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM merchant_delivery_addresses WHERE merchant_id = ? AND receiver_phone = ? AND address = ?`,
		acc.MerchantID, phone, addr).Scan(&exists).Error
	if exists == 0 && total >= deliveryAddressCap {
		merchantFixFail(w, http.StatusConflict, "address_limit",
			fmt.Sprintf("You can save up to %d addresses. Remove an old one first.", deliveryAddressCap),
			fmt.Sprintf("সর্বোচ্চ %dটি ঠিকানা সেভ করা যায়। আগে পুরোনো একটি সরান।", deliveryAddressCap))
		return
	}

	var saved deliveryAddress
	if err := h.db.WithContext(ctx).Raw(`
		INSERT INTO merchant_delivery_addresses (merchant_id, label, receiver_name, receiver_phone, address, lat, lng, created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (merchant_id, receiver_phone, address)
		DO UPDATE SET label = EXCLUDED.label, receiver_name = EXCLUDED.receiver_name, lat = EXCLUDED.lat, lng = EXCLUDED.lng
		RETURNING id, label, receiver_name, receiver_phone, address, lat, lng, created_at`,
		acc.MerchantID, label, name, phone, addr, req.Lat, req.Lng, middleware.GetUserID(r)).Scan(&saved).Error; err != nil {
		merchantFixInternal(w, "delivery-addresses save", err)
		return
	}
	response.Success(w, http.StatusCreated, "Address saved", saved)
}

// DELETE /restaurants/my/delivery-addresses/{id}
func (h *Handler) RemoveDeliveryAddress(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, deliveryAddressGate...) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		merchantFixFail(w, http.StatusBadRequest, "invalid_id", "Invalid address", "ঠিকানা সঠিক নয়")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`DELETE FROM merchant_delivery_addresses WHERE id = ? AND merchant_id = ?`, id, acc.MerchantID)
	if res.Error != nil {
		merchantFixInternal(w, "delivery-addresses remove", res.Error)
		return
	}
	if res.RowsAffected == 0 {
		merchantFixFail(w, http.StatusNotFound, "not_found", "Address not found", "ঠিকানা পাওয়া যায়নি")
		return
	}
	response.Success(w, http.StatusOK, "Address removed", map[string]interface{}{"id": id})
}

// ── store orders that can be sent with a rider ──────────────────────

type deliveryOrderRow struct {
	ID            uuid.UUID `json:"id" gorm:"column:id"`
	OrderNumber   string    `json:"order_number" gorm:"column:order_number"`
	Status        string    `json:"status" gorm:"column:status"`
	ReceiverName  string    `json:"receiver_name" gorm:"column:receiver_name"`
	ReceiverPhone string    `json:"receiver_phone" gorm:"column:receiver_phone"`
	Address       string    `json:"address" gorm:"column:address"`
	Lat           *float64  `json:"lat" gorm:"column:lat"`
	Lng           *float64  `json:"lng" gorm:"column:lng"`
	CODBDT        float64   `json:"cod_amount_bdt" gorm:"column:cod_bdt"`
	CreatedAt     time.Time `json:"created_at" gorm:"column:created_at"`
}

// GET /restaurants/my/delivery-orders: the store's open delivery orders, ready to turn into a delivery.
func (h *Handler) ListDeliveryOrders(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, deliveryAddressGate...) {
		return
	}
	rows := []deliveryOrderRow{}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT o.id, o.order_number, o.status,
		       COALESCE(u.full_name, '') AS receiver_name, COALESCE(u.phone, '') AS receiver_phone,
		       COALESCE(o.delivery_address, '') AS address,
		       ST_Y(o.delivery_location::geometry) AS lat, ST_X(o.delivery_location::geometry) AS lng,
		       CASE WHEN o.payment_method = 'cod' AND COALESCE(o.payment_status, 'pending') <> 'paid'
		            THEN o.total_amount / 100.0 ELSE 0 END AS cod_bdt,
		       o.created_at
		FROM orders o JOIN users u ON u.id = o.user_id
		WHERE o.merchant_id = ? AND o.driver_id IS NULL
		  AND o.order_type IN ('delivery', 'scheduled')
		  AND o.status IN ('confirmed', 'preparing', 'ready')
		  AND o.created_at > now() - interval '2 days'
		ORDER BY o.created_at DESC LIMIT 30`, acc.MerchantID).Scan(&rows).Error; err != nil {
		merchantFixInternal(w, "delivery-orders", err)
		return
	}
	response.Success(w, http.StatusOK, "Open orders", rows)
}

// ── scheduled release ───────────────────────────────────────────────

// ReleaseDueScheduledParcels offers scheduled parcels to the rider pool shortly before their pickup
// time (auto-assigning the nearest rider). If nobody is free the parcel simply stays "placed" and the
// normal unassigned-parcel alerts take over. Safe to run concurrently: rows are claimed atomically.
func (h *Handler) ReleaseDueScheduledParcels(ctx context.Context) (int, error) {
	type due struct {
		ID            uuid.UUID `gorm:"column:id"`
		Code          string    `gorm:"column:tracking_code"`
		UserID        uuid.UUID `gorm:"column:user_id"`
		SenderName    string    `gorm:"column:sender_name"`
		PickupAddress string    `gorm:"column:pickup_address"`
		Dropoff       string    `gorm:"column:dropoff_address"`
		PickupPin     string    `gorm:"column:pickup_pin"`
	}
	var list []due
	if err := h.db.WithContext(ctx).Raw(`
		SELECT id, tracking_code, user_id, COALESCE(sender_name, '') AS sender_name,
		       COALESCE(pickup_address, '') AS pickup_address, COALESCE(dropoff_address, '') AS dropoff_address,
		       COALESCE(pickup_pin, '') AS pickup_pin
		FROM parcel_orders
		WHERE scheduled_at IS NOT NULL AND dispatch_released_at IS NULL AND status = 'placed' AND driver_id IS NULL
		  AND scheduled_at <= now() + make_interval(secs => ?)
		ORDER BY scheduled_at LIMIT 100`, int(deliveryReleaseLead.Seconds())).Scan(&list).Error; err != nil {
		return 0, fmt.Errorf("list due scheduled parcels: %w", err)
	}

	released := 0
	for _, p := range list {
		var assigned *dispatchCoreAutoResult
		claimed := false
		err := h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			assigned, claimed = nil, false
			res := tx.Exec(`UPDATE parcel_orders SET dispatch_released_at = now(), updated_at = now()
				WHERE id = ? AND dispatch_released_at IS NULL AND status = 'placed' AND driver_id IS NULL`, p.ID)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected != 1 {
				return nil // another worker or a cancellation got there first
			}
			claimed = true
			a, aerr := dispatchCoreAutoAssignTx(tx, "parcel", p.ID)
			if aerr != nil {
				var ce *dispatchCoreError
				if errors.As(aerr, &ce) && ce.Code == "no_driver_available" {
					return nil
				}
				return aerr
			}
			assigned = a
			return nil
		})
		if err != nil {
			log.Printf("[delivery] release scheduled parcel %s: %v", p.Code, err)
			continue
		}
		if !claimed {
			continue
		}
		released++
		if assigned == nil || assigned.Driver == nil {
			continue
		}
		drv := assigned.Driver
		h.syncDriverBusyStatus(ctx, drv.ID)
		h.sendDispatchNotification(ctx, drv.UserID, "parcel_assigned",
			dispatchCoreBi("New scheduled pickup", "নতুন শিডিউল্ড পিকআপ"),
			dispatchCoreBi(
				fmt.Sprintf("Parcel from %s to %s. Tracking #%s, pickup PIN %s.", p.SenderName, p.Dropoff, p.Code, p.PickupPin),
				fmt.Sprintf("স্টোর %s থেকে পার্সেল (গন্তব্য: %s)। ট্র্যাকিং #%s · Pickup PIN: %s", p.SenderName, p.Dropoff, p.Code, p.PickupPin)),
			map[string]interface{}{"entity_type": "parcel", "entity_id": p.ID.String(), "tracking_code": p.Code,
				"pickup_pin": p.PickupPin, "pickup_address": p.PickupAddress, "dropoff_address": p.Dropoff})
		h.sendDispatchNotification(ctx, p.UserID, "parcel_update",
			dispatchCoreBi("Rider confirmed", "রাইডার নিশ্চিত হয়েছে"),
			dispatchCoreBi(
				fmt.Sprintf("%s is on the way to pick up #%s.", drv.FullName, p.Code),
				fmt.Sprintf("আপনার ট্র্যাকিং #%s-এর জন্য %s Pickupে আসছেন।", p.Code, drv.FullName)),
			map[string]interface{}{"entity_type": "parcel", "entity_id": p.ID.String(), "driver_name": drv.FullName})
	}
	return released, nil
}

func truncateRunes(s string, max int) string {
	if rs := []rune(s); len(rs) > max {
		return string(rs[:max])
	}
	return s
}
