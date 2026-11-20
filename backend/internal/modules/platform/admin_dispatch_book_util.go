package platform

import (
	"context"
	crand "crypto/rand"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// ── Order lifecycle wiring ──────────────────────────────────────────

// DispatchOrderLifecycle is the validated order lifecycle owned by the order module
// (order.OrderService satisfies it). Dispatch status changes for food orders MUST go through it so
// transitions, history rows, events, stock and refunds behave exactly like /admin/orders.
type DispatchOrderLifecycle interface {
	AdminUpdateStatus(ctx context.Context, orderID uuid.UUID, status string, actorID *uuid.UUID, notes string, externalCarrier bool) error
}

// dispatchBookOrderSvc holds the lifecycle service per handler (the Handler struct itself belongs
// to another file, so the dependency is kept here).
var dispatchBookOrderSvc sync.Map // *Handler -> DispatchOrderLifecycle

// DispatchTripIncentiveRecorder allows recording driver incentive quests on completed trips.
type DispatchTripIncentiveRecorder interface {
	RecordTripIncentives(ctx context.Context, driverID uuid.UUID, earnedPaisa int64)
}

var dispatchBookIncentiveRecorder sync.Map // *Handler -> DispatchTripIncentiveRecorder

// SetLogisticsService wires logistics trip incentives recording used on trip completion.
func (h *Handler) SetLogisticsService(svc DispatchTripIncentiveRecorder) {
	if svc == nil {
		dispatchBookIncentiveRecorder.Delete(h)
		return
	}
	dispatchBookIncentiveRecorder.Store(h, svc)
}

func (h *Handler) dispatchBookIncentiveService() DispatchTripIncentiveRecorder {
	if v, ok := dispatchBookIncentiveRecorder.Load(h); ok {
		return v.(DispatchTripIncentiveRecorder)
	}
	return nil
}

// SetOrderService wires the order lifecycle used by PUT /admin/dispatch/status.
func (h *Handler) SetOrderService(svc DispatchOrderLifecycle) {
	if svc == nil {
		dispatchBookOrderSvc.Delete(h)
		return
	}
	dispatchBookOrderSvc.Store(h, svc)
}

func (h *Handler) dispatchBookOrderService() DispatchOrderLifecycle {
	if v, ok := dispatchBookOrderSvc.Load(h); ok {
		return v.(DispatchOrderLifecycle)
	}
	return nil
}

// ── Structured errors ───────────────────────────────────────────────

// dispatchBookError is a client-facing failure: HTTP status, machine code and a bilingual message.
type dispatchBookError struct {
	Status int
	Code   string
	Msg    string
	Extra  map[string]interface{}
}

func (e *dispatchBookError) Error() string { return e.Code + ": " + e.Msg }

func dispatchBookErr(status int, code, msg string, extra ...map[string]interface{}) *dispatchBookError {
	e := &dispatchBookError{Status: status, Code: code, Msg: msg}
	if len(extra) > 0 {
		e.Extra = extra[0]
	}
	return e
}

// dispatchBookInternal logs the real error and returns a generic bilingual 500.
func dispatchBookInternal(op string, err error) *dispatchBookError {
	log.Printf("[dispatch] %s: %v", op, err)
	return dispatchBookErr(http.StatusInternalServerError, "internal_error",
		"Something went wrong, please try again | কিছু সমস্যা হয়েছে, আবার চেষ্টা করুন")
}

func writeDispatchBookErr(w http.ResponseWriter, e *dispatchBookError) {
	detail := map[string]interface{}{"code": e.Code}
	for k, v := range e.Extra {
		detail[k] = v
	}
	response.Error(w, e.Status, e.Msg, detail)
}

// dispatchBookAsErr unwraps a *dispatchBookError from err, logging and wrapping anything else.
func dispatchBookAsErr(op string, err error) *dispatchBookError {
	var be *dispatchBookError
	if errors.As(err, &be) {
		return be
	}
	return dispatchBookInternal(op, err)
}

func dispatchBookIsUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	m := err.Error()
	return strings.Contains(m, "SQLSTATE 23505") || strings.Contains(m, "duplicate key value")
}

// ── Phone + coordinates ─────────────────────────────────────────────

// dispatchBookNormalizePhone canonicalises a Bangladeshi mobile number to 01XXXXXXXXX and returns
// every variant that may be stored in users.phone (01…, 8801…, +8801…).
func dispatchBookNormalizePhone(raw string) (canonical string, variants []string, ok bool) {
	s := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "").Replace(strings.TrimSpace(raw))
	switch {
	case strings.HasPrefix(s, "+880"):
		s = "0" + s[4:]
	case strings.HasPrefix(s, "880"):
		s = "0" + s[3:]
	}
	if len(s) != 11 || !strings.HasPrefix(s, "01") || s[2] < '3' || s[2] > '9' {
		return "", nil, false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return "", nil, false
		}
	}
	return s, []string{s, "88" + s, "+88" + s}, true
}

func dispatchBookValidCoords(lat, lng float64) bool {
	return isValidBangladeshCoord(lat, lng)
}

// ── Parcel tracking code ────────────────────────────────────────────

const dispatchBookCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // no 0/O/1/I

func dispatchBookTrackingCode() string {
	b := make([]byte, 8)
	max := big.NewInt(int64(len(dispatchBookCodeAlphabet)))
	for i := range b {
		n, err := crand.Int(crand.Reader, max)
		if err != nil {
			// crypto/rand failing is practically impossible; fall back to a UUID derived char.
			b[i] = dispatchBookCodeAlphabet[int(uuid.New()[0])%len(dispatchBookCodeAlphabet)]
			continue
		}
		b[i] = dispatchBookCodeAlphabet[n.Int64()]
	}
	return "KZA-" + string(b)
}

// ── Customers (registered or walk-in) ───────────────────────────────

type dispatchBookCustomer struct {
	ID         uuid.UUID
	Name       string
	Phone      string // canonical 01XXXXXXXXX
	Registered bool
}

const dispatchBookGuestName = "Walk-in Customer"

// dispatchBookResolveCustomer finds the user owning the phone (any stored variant) or creates a
// lightweight guest customer. Design: users.phone is NOT NULL + UNIQUE, password_hash/email are
// nullable and the auth module already auto-creates passwordless customers on first OTP login, so a
// guest is simply a role=customer row with the canonical phone, no password/email and
// phone_verified=false. When the person later signs in with that phone (OTP) they inherit their
// bookings. Never the admin's own user.
func dispatchBookResolveCustomer(tx *gorm.DB, rawPhone, name string) (*dispatchBookCustomer, error) {
	canonical, variants, ok := dispatchBookNormalizePhone(rawPhone)
	if !ok {
		return nil, dispatchBookErr(http.StatusBadRequest, "invalid_phone",
			"Enter a valid Bangladeshi mobile number (e.g. 01712345678) | সঠিক বাংলাদেশি মোবাইল নম্বর দিন (যেমন 01712345678)")
	}
	name = strings.TrimSpace(name)

	type userRow struct {
		ID        uuid.UUID `gorm:"column:id"`
		FullName  string    `gorm:"column:full_name"`
		Status    string    `gorm:"column:status"`
		IsDeleted bool      `gorm:"column:is_deleted"`
		HasLogin  bool      `gorm:"column:has_login"`
	}
	find := func() (*userRow, error) {
		var u userRow
		res := tx.Raw(`
			SELECT id, full_name, COALESCE(status,'active') AS status, (deleted_at IS NOT NULL) AS is_deleted,
			       (password_hash IS NOT NULL OR email IS NOT NULL OR COALESCE(phone_verified,false)) AS has_login
			FROM users WHERE phone IN ?
			ORDER BY (deleted_at IS NULL) DESC, (role = 'customer') DESC, created_at ASC
			LIMIT 1`, variants).Scan(&u)
		if res.Error != nil {
			return nil, res.Error
		}
		if res.RowsAffected == 0 {
			return nil, nil
		}
		return &u, nil
	}

	u, err := find()
	if err != nil {
		return nil, err
	}
	if u == nil {
		gname := name
		if gname == "" {
			gname = dispatchBookGuestName
		}
		if len(gname) > 100 {
			gname = gname[:100]
		}
		if err := tx.Exec(`
			INSERT INTO users (id, phone, full_name, role, status, phone_verified, email_verified, created_at, updated_at)
			VALUES (?, ?, ?, 'customer', 'active', false, false, now(), now())
			ON CONFLICT (phone) DO NOTHING`, uuid.New(), canonical, gname).Error; err != nil {
			return nil, err
		}
		if u, err = find(); err != nil {
			return nil, err
		}
		if u == nil {
			return nil, errors.New("guest customer vanished after insert")
		}
		return &dispatchBookCustomer{ID: u.ID, Name: u.FullName, Phone: canonical, Registered: false}, nil
	}
	if u.IsDeleted || u.Status == "deleted" || u.Status == "banned" || u.Status == "suspended" {
		return nil, dispatchBookErr(http.StatusBadRequest, "customer_unavailable",
			"This phone number belongs to a suspended or deleted account | এই ফোন নম্বরটি একটি স্থগিত বা মুছে ফেলা অ্যাকাউন্টের")
	}
	// A passwordless, unverified, email-less row is a guest created by an earlier walk-in booking.
	display := u.FullName
	if display == "" {
		display = name
	}
	return &dispatchBookCustomer{ID: u.ID, Name: display, Phone: canonical, Registered: u.HasLogin}, nil
}

// ── Drivers ─────────────────────────────────────────────────────────

type dispatchBookDriver struct {
	ID            uuid.UUID `gorm:"column:id"`
	UserID        uuid.UUID `gorm:"column:user_id"`
	Status        string    `gorm:"column:status"`
	FullName      string    `gorm:"column:full_name"`
	Phone         string    `gorm:"column:phone"`
	VehicleType   string    `gorm:"column:vehicle_type"`
	VehicleNumber string    `gorm:"column:vehicle_number"`
}

// dispatchBookLoadDriver validates and row-locks a driver exactly like /dispatch/assign: it must
// exist, be verified, not suspended/deleted; an offline driver needs forceOffline.
func dispatchBookLoadDriver(tx *gorm.DB, rawID string, forceOffline bool) (*dispatchBookDriver, error) {
	unavailable := dispatchBookErr(http.StatusBadRequest, "driver_unavailable",
		"This rider is not available for assignment | এই রাইডারকে অ্যাসাইন করা যাবে না")
	id, err := uuid.Parse(strings.TrimSpace(rawID))
	if err != nil {
		return nil, unavailable
	}
	var d dispatchBookDriver
	res := tx.Raw(`
		SELECT d.id, d.user_id, COALESCE(d.status,'offline') AS status,
		       COALESCE(u.full_name,'') AS full_name, COALESCE(u.phone,'') AS phone,
		       COALESCE(d.vehicle_type,'') AS vehicle_type, COALESCE(d.vehicle_number,'') AS vehicle_number
		FROM drivers d JOIN users u ON u.id = d.user_id
		WHERE d.id = ? AND d.deleted_at IS NULL AND u.deleted_at IS NULL AND COALESCE(d.is_verified,false) = true
		FOR UPDATE OF d`, id).Scan(&d)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 || d.Status == "suspended" {
		return nil, unavailable
	}
	if d.Status == "offline" && !forceOffline {
		return nil, dispatchBookErr(http.StatusConflict, "driver_offline",
			fmt.Sprintf("%s is offline. Assign anyway? | %s অফলাইনে আছেন। তবুও অ্যাসাইন করবেন?", d.FullName, d.FullName),
			map[string]interface{}{"driver_id": d.ID.String(), "driver_name": d.FullName})
	}
	return &d, nil
}

// ── Human readable status labels (bilingual) ────────────────────────

type dispatchBookLabel struct{ BN, EN string }

var dispatchBookStatusLabels = map[string]map[string]dispatchBookLabel{
	"order": {
		"pending":    {"অপেক্ষমাণ", "Pending"},
		"confirmed":  {"নিশ্চিত", "Confirmed"},
		"preparing":  {"প্রস্তুত হচ্ছে", "Being prepared"},
		"ready":      {"পিকআপের জন্য প্রস্তুত", "Ready for pickup"},
		"picked_up":  {"রাইডার সংগ্রহ করেছেন", "Picked up by the rider"},
		"on_the_way": {"পথে আছে", "On the way"},
		"delivered":  {"ডেলিভারি সম্পন্ন", "Delivered"},
		"cancelled":  {"বাতিল", "Cancelled"},
		"refunded":   {"রিফান্ড হয়েছে", "Refunded"},
	},
	"ride": {
		"requested":       {"অনুরোধ করা হয়েছে", "Requested"},
		"accepted":        {"চালক নিশ্চিত হয়েছেন", "Driver confirmed"},
		"driver_arriving": {"চালক আসছেন", "Driver is arriving"},
		"in_progress":     {"যাত্রা চলছে", "Trip in progress"},
		"completed":       {"যাত্রা সম্পন্ন", "Trip completed"},
		"cancelled":       {"বাতিল", "Cancelled"},
	},
	"parcel": {
		"placed":         {"বুকিং হয়েছে", "Booked"},
		"rider_assigned": {"রাইডার নিযুক্ত", "Rider assigned"},
		"picked_up":      {"পিকআপ সম্পন্ন", "Picked up"},
		"in_transit":     {"পথে আছে", "In transit"},
		"delivered":      {"ডেলিভারি সম্পন্ন", "Delivered"},
		"cancelled":      {"বাতিল", "Cancelled"},
	},
}

func dispatchBookLabel2(entity, status string) dispatchBookLabel {
	if m, ok := dispatchBookStatusLabels[entity]; ok {
		if l, ok := m[status]; ok {
			return l
		}
	}
	// Never leak a raw code: prettify it as a last resort.
	p := strings.Title(strings.ReplaceAll(status, "_", " ")) //nolint:staticcheck
	return dispatchBookLabel{BN: p, EN: p}
}
