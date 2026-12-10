package platform

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// ── Unified status vocabulary ───────────────────────────────────────────────
//
// orders, ride_trips and parcel_orders each use their own status words
// ('pending' vs 'requested' vs 'placed', 'delivered' vs 'completed', ...).
// The bookings feed maps every raw status onto ONE vocabulary so that filters,
// counters and UI badges can never disagree. This table is the single source of
// truth: the SQL CASE expression is generated from it and unifiedBookingStatus
// (used by the detail endpoint and the tests) reads the same table.
const (
	bkPlaced    = "placed"
	bkConfirmed = "confirmed"
	bkPrepare   = "preparing"
	bkReady     = "ready"
	bkAssigned  = "assigned"
	bkPickedUp  = "picked_up"
	bkTransit   = "in_transit"
	bkDelivered = "delivered"
	bkCancelled = "cancelled"
	bkRefunded  = "refunded"
)

var bookingStatusGroups = []struct {
	unified string
	raw     []string
}{
	{bkPlaced, []string{"pending", "placed", "requested"}},
	{bkAssigned, []string{"accepted", "rider_assigned", "assigned", "driver_arriving", "arriving"}},
	{bkPrepare, []string{"preparing"}},
	{bkReady, []string{"ready", "ready_for_pickup"}},
	{bkPickedUp, []string{"picked_up"}},
	{bkTransit, []string{"on_the_way", "in_transit", "in_progress"}},
	{bkDelivered, []string{"delivered", "completed"}},
	{bkCancelled, []string{"cancelled", "canceled"}},
	{bkRefunded, []string{"refunded"}},
}

// 'confirmed' is special: a confirmed food order that already has a rider is "assigned".
var validUnifiedStatuses = map[string]bool{
	bkPlaced: true, bkConfirmed: true, bkPrepare: true, bkReady: true, bkAssigned: true,
	bkPickedUp: true, bkTransit: true, bkDelivered: true, bkCancelled: true, bkRefunded: true,
}

// legacy / alias values the API still accepts for ?status=
var bookingStatusAliases = map[string]string{
	"new": bkPlaced, "pending": bkPlaced, "requested": bkPlaced,
	"rider_assigned": bkAssigned, "accepted": bkAssigned,
	"in_progress": bkTransit, "active": bkTransit, "transit": bkTransit, "on_the_way": bkTransit,
	"completed": bkDelivered, "done": bkDelivered,
	"canceled": bkCancelled, "ready_for_pickup": bkReady,
}

// unifiedBookingStatus maps a raw per-vertical status onto the unified vocabulary.
func unifiedBookingStatus(raw string, hasDriver bool) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == bkConfirmed {
		if hasDriver {
			return bkAssigned
		}
		return bkConfirmed
	}
	for _, g := range bookingStatusGroups {
		for _, r := range g.raw {
			if r == s {
				return g.unified
			}
		}
	}
	return s
}

func quoteList(vals []string) string {
	q := make([]string, len(vals))
	for i, v := range vals {
		q[i] = "'" + v + "'"
	}
	return strings.Join(q, ", ")
}

// bookingUnifiedStatusCase builds the SQL CASE expression from bookingStatusGroups.
func bookingUnifiedStatusCase() string {
	var b strings.Builder
	b.WriteString("CASE\n")
	b.WriteString("WHEN LOWER(u.raw_status) = 'confirmed' THEN CASE WHEN u.driver_id IS NOT NULL THEN 'assigned' ELSE 'confirmed' END\n")
	for _, g := range bookingStatusGroups {
		fmt.Fprintf(&b, "WHEN LOWER(u.raw_status) IN (%s) THEN '%s'\n", quoteList(g.raw), g.unified)
	}
	b.WriteString("ELSE LOWER(u.raw_status) END")
	return b.String()
}

const (
	bookingsFoodSQL = `
		SELECT 'food'::text AS kind, o.id AS id, o.order_number AS ref, o.status AS raw_status, o.total_amount AS amount,
		       COALESCE(o.payment_method, '') AS payment_method, COALESCE(o.payment_status, '') AS payment_status,
		       COALESCE(m.business_name, '') AS pickup, COALESCE(o.delivery_address, '') AS dropoff,
		       o.user_id AS customer_id, o.driver_id AS driver_id, o.created_at AS created_at, (o.archived_at IS NOT NULL) AS archived,
		       COALESCE(cu.full_name, '') AS customer_name,
		       COALESCE(cu.phone, '') AS customer_phone,
		       COALESCE(o.order_type, 'delivery') AS order_type,
		       (COALESCE(o.order_type, 'delivery') IN ('delivery', 'scheduled')) AS requires_rider,
		       COALESCE(m.business_name, '') AS provider_name
		FROM orders o
		LEFT JOIN merchants m ON m.id = o.merchant_id
		LEFT JOIN users cu ON cu.id = o.user_id`
	bookingsRideSQL = `
		SELECT 'ride'::text AS kind, rt.id AS id, 'RID-' || UPPER(LEFT(rt.id::text, 8)) AS ref, rt.status AS raw_status, rt.total_fare AS amount,
		       COALESCE(rt.payment_method, '') AS payment_method, ''::text AS payment_status,
		       COALESCE(rt.pickup_address, '') AS pickup, COALESCE(rt.dropoff_address, '') AS dropoff,
		       rt.rider_id AS customer_id, rt.driver_id AS driver_id, rt.created_at AS created_at, (rt.archived_at IS NOT NULL) AS archived,
		       COALESCE(cu.full_name, rt.metadata->>'customer_name', '') AS customer_name,
		       COALESCE(cu.phone, rt.metadata->>'customer_phone', '') AS customer_phone,
		       'ride'::text AS order_type, TRUE AS requires_rider,
		       ''::text AS provider_name
		FROM ride_trips rt
		LEFT JOIN users cu ON cu.id = rt.rider_id`
	bookingsParcelSQL = `
		SELECT 'parcel'::text AS kind, p.id AS id, p.tracking_code AS ref, p.status AS raw_status, p.delivery_fee AS amount,
		       COALESCE(p.payment_method, '') AS payment_method, ''::text AS payment_status,
		       COALESCE(p.pickup_address, '') AS pickup, COALESCE(p.dropoff_address, '') AS dropoff,
		       p.user_id AS customer_id, p.driver_id AS driver_id, p.created_at AS created_at, (p.archived_at IS NOT NULL) AS archived,
		       COALESCE(NULLIF(p.sender_name, ''), cu.full_name, '') AS customer_name,
		       COALESCE(NULLIF(p.sender_phone, ''), cu.phone, '') AS customer_phone,
		       'parcel'::text AS order_type, TRUE AS requires_rider,
		       ''::text AS provider_name
		FROM parcel_orders p
		LEFT JOIN users cu ON cu.id = p.user_id`
	bookingsServiceSQL = `
		SELECT 'service'::text AS kind, sb.id AS id, sb.booking_number AS ref, sb.status AS raw_status, sb.amount_paisa AS amount,
		       COALESCE(sb.payment_method, '') AS payment_method, COALESCE(sb.payment_status, '') AS payment_status,
		       COALESCE(sb.service_title, '') AS pickup,
		       COALESCE(NULLIF(sb.address, ''), sb.provider_name, '') AS dropoff,
		       sb.user_id AS customer_id, sb.driver_id AS driver_id, sb.created_at AS created_at, (sb.archived_at IS NOT NULL) AS archived,
		       COALESCE(cu.full_name, '') AS customer_name,
		       COALESCE(cu.phone, '') AS customer_phone,
		       COALESCE(sb.vertical, 'home') AS order_type,
		       (COALESCE(sb.vertical, '') = 'laundry') AS requires_rider,
		       COALESCE(sb.provider_name, '') AS provider_name
		FROM service_bookings sb
		LEFT JOIN users cu ON cu.id = sb.user_id`
)

var validServiceVerticals = map[string]bool{
	"home": true, "beauty": true, "laundry": true, "telehealth": true,
	"travel": true, "transport": true, "events": true, "charity": true,
}

// bookingsFeedSQL returns the unified feed for the requested vertical(s). Only the
// requested tables are touched, so ?type=ride never scans orders, parcels or services.
// awaiting_rider = needs a rider, has none, is not finished, and (for food) the
// merchant has already accepted it. Pickup/dine-in orders and non-laundry services never need a rider.
func bookingsFeedSQL(kind string) string {
	var parts []string
	if kind == "all" || kind == "food" {
		parts = append(parts, bookingsFoodSQL)
	}
	if kind == "all" || kind == "ride" {
		parts = append(parts, bookingsRideSQL)
	}
	if kind == "all" || kind == "parcel" {
		parts = append(parts, bookingsParcelSQL)
	}
	if kind == "all" || kind == "service" {
		parts = append(parts, bookingsServiceSQL)
	}
	return `SELECT f.*,
		(f.requires_rider AND f.driver_id IS NULL
		 AND f.unified_status NOT IN ('delivered', 'cancelled', 'refunded')
		 AND NOT (f.kind = 'food' AND f.unified_status = 'placed')) AS awaiting_rider
	FROM (
		SELECT u.*, ` + bookingUnifiedStatusCase() + ` AS unified_status
		FROM (` + strings.Join(parts, "\n UNION ALL ") + `) u
	) f`
}

func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

type bookingItem struct {
	Kind          string     `json:"kind" gorm:"column:kind"`
	ID            uuid.UUID  `json:"id" gorm:"column:id"`
	Ref           string     `json:"ref" gorm:"column:ref"`
	RawStatus     string     `json:"status" gorm:"column:raw_status"`
	UnifiedStatus string     `json:"unified_status" gorm:"column:unified_status"`
	Amount        int64      `json:"amount" gorm:"column:amount"` // paisa
	PaymentMethod string     `json:"payment_method" gorm:"column:payment_method"`
	PaymentStatus string     `json:"payment_status" gorm:"column:payment_status"`
	Pickup        string     `json:"pickup" gorm:"column:pickup"`
	Dropoff       string     `json:"dropoff" gorm:"column:dropoff"`
	OrderType     string     `json:"order_type" gorm:"column:order_type"`
	ProviderName  string     `json:"provider_name,omitempty" gorm:"column:provider_name"`
	RequiresRider bool       `json:"requires_rider" gorm:"column:requires_rider"`
	AwaitingRider bool       `json:"awaiting_rider" gorm:"column:awaiting_rider"`
	Archived      bool       `json:"archived" gorm:"column:archived"`
	CreatedAt     time.Time  `json:"created_at" gorm:"column:created_at"`
	CustomerID    *uuid.UUID `json:"customer_id,omitempty" gorm:"column:customer_id"`
	CustomerName  string     `json:"customer_name" gorm:"column:customer_name"`
	CustomerPhone string     `json:"customer_phone" gorm:"column:customer_phone"`
	DriverID      *uuid.UUID `json:"driver_id" gorm:"column:driver_id"`
	DriverName    string     `json:"driver_name" gorm:"column:driver_name"`
	DriverPhone   string     `json:"driver_phone" gorm:"column:driver_phone"`
}

type bookingHeadline struct {
	Food         int64 `json:"food" gorm:"column:food"`
	Ride         int64 `json:"ride" gorm:"column:ride"`
	Parcel       int64 `json:"parcel" gorm:"column:parcel"`
	Service      int64 `json:"service" gorm:"column:service"`
	Unassigned   int64 `json:"unassigned" gorm:"column:unassigned"`
	TodayTotal   int64 `json:"today_total" gorm:"column:today_total"`
	TodayRevenue int64 `json:"today_revenue" gorm:"column:today_revenue"`
}

// Headline (30-day) counters are identical for every admin and every filter, so a
// short in-process cache keeps the 20s dashboard polling from hammering three tables.
var (
	headlineMu     sync.Mutex
	headlineCache  bookingHeadline
	headlineExpiry time.Time
)

const headlineTTL = 8 * time.Second

func (h *Handler) bookingHeadlineCounts(r *http.Request) (bookingHeadline, error) {
	headlineMu.Lock()
	defer headlineMu.Unlock()
	if time.Now().Before(headlineExpiry) {
		return headlineCache, nil
	}
	nowLocal := time.Now().In(requestLocation(r.Context()))
	startOfToday := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, nowLocal.Location())
	var c bookingHeadline
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT COUNT(*) FILTER (WHERE kind = 'food' AND created_at > now() - interval '30 days') AS food,
		       COUNT(*) FILTER (WHERE kind = 'ride' AND created_at > now() - interval '30 days') AS ride,
		       COUNT(*) FILTER (WHERE kind = 'parcel' AND created_at > now() - interval '30 days') AS parcel,
		       COUNT(*) FILTER (WHERE kind = 'service' AND created_at > now() - interval '30 days') AS service,
		       COUNT(*) FILTER (WHERE awaiting_rider) AS unassigned,
		       COUNT(*) FILTER (WHERE created_at >= ?) AS today_total,
		       COALESCE(SUM(amount) FILTER (WHERE created_at >= ? AND unified_status NOT IN ('cancelled', 'refunded')), 0) AS today_revenue
		FROM (`+bookingsFeedSQL("all")+`) b
		WHERE b.created_at > now() - interval '30 days' AND NOT b.archived`, startOfToday, startOfToday).Scan(&c).Error
	if err != nil {
		return c, err
	}
	headlineCache, headlineExpiry = c, time.Now().Add(headlineTTL)
	return c, nil
}

var bookingSortSQL = map[string]string{
	"newest":      "b.created_at DESC, b.id DESC",
	"oldest":      "b.created_at ASC, b.id ASC",
	"amount_desc": "b.amount DESC, b.created_at DESC, b.id DESC",
	"amount_asc":  "b.amount ASC, b.created_at DESC, b.id DESC",
}

func requestLocation(ctx context.Context) *time.Location {
	return middleware.GetLocationFromContext(ctx)
}

// GetAdminBookings is the unified "all bookings" feed: food/grocery orders, rides and
// parcels in one filterable, paginated list (amounts in paisa).
//
//	GET /admin/bookings?type=all|food|ride|parcel&status=<unified>&assigned=yes|no&q=
//	    &date_from=YYYY-MM-DD&date_to=YYYY-MM-DD&sort=newest|oldest|amount_desc|amount_asc&limit=&offset=
func (h *Handler) GetAdminBookings(w http.ResponseWriter, r *http.Request) {
	ensureVerticalsAdminSchema(h.db)
	ctx := r.Context()
	q := r.URL.Query()

	kind := strings.ToLower(strings.TrimSpace(q.Get("type")))
	if kind != "food" && kind != "ride" && kind != "parcel" && kind != "service" {
		kind = "all"
	}
	vertical := strings.ToLower(strings.TrimSpace(q.Get("vertical")))
	if vertical != "" && vertical != "all" {
		if !validServiceVerticals[vertical] {
			response.Error(w, http.StatusBadRequest, "Invalid vertical filter")
			return
		}
	} else {
		vertical = ""
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 {
		limit = 50
	} else if limit > 200 {
		limit = 200
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	if offset < 0 {
		offset = 0
	}

	// Filters that do NOT depend on the vertical (shared by the list and the per-kind counters).
	where := []string{"1=1"}
	args := []interface{}{}

	// Archived records are hidden unless ?archived=1 (then ONLY archived ones are listed).
	showArchived := q.Get("archived") == "1" || q.Get("archived") == "true"
	where = append(where, "b.archived = ?")
	args = append(args, showArchived)

	if st := strings.ToLower(strings.TrimSpace(q.Get("status"))); st != "" && st != "all" {
		if alias, ok := bookingStatusAliases[st]; ok {
			st = alias
		}
		if !validUnifiedStatuses[st] {
			response.Error(w, http.StatusBadRequest, "Invalid status filter")
			return
		}
		where = append(where, "b.unified_status = ?")
		args = append(args, st)
	}
	loc := requestLocation(ctx)
	var from, to *time.Time
	if df := strings.TrimSpace(q.Get("date_from")); df != "" {
		t, err := time.ParseInLocation("2006-01-02", df, loc)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "date_from must be YYYY-MM-DD")
			return
		}
		from = &t
		where = append(where, "b.created_at >= ?")
		args = append(args, t)
	}
	if dt := strings.TrimSpace(q.Get("date_to")); dt != "" {
		t, err := time.ParseInLocation("2006-01-02", dt, loc)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "date_to must be YYYY-MM-DD")
			return
		}
		to = &t
		where = append(where, "b.created_at < ?")
		args = append(args, t.AddDate(0, 0, 1))
	}
	if from != nil && to != nil && from.After(*to) {
		response.Error(w, http.StatusBadRequest, "date_from cannot be after date_to")
		return
	}

	switch strings.ToLower(strings.TrimSpace(q.Get("assigned"))) {
	case "no":
		where = append(where, "b.awaiting_rider")
		if from == nil {
			// Same 30-day window as the "Awaiting Rider" headline card, so the card and the list agree.
			where = append(where, "b.created_at > now() - interval '30 days'")
		}
	case "yes":
		where = append(where, "b.driver_id IS NOT NULL")
	}

	if term := strings.TrimSpace(q.Get("q")); term != "" {
		if len(term) > 100 {
			term = term[:100]
		}
		like := "%" + escapeLike(term) + "%"
		cleanTerm := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(term), "rid-"), "ord-"), "prc-"), "srv-")
		cleanLike := "%" + escapeLike(cleanTerm) + "%"
		where = append(where, `(b.ref ILIKE ? ESCAPE '\' OR b.id::text ILIKE ? ESCAPE '\' OR b.customer_name ILIKE ? ESCAPE '\' OR b.customer_phone ILIKE ? ESCAPE '\' OR b.pickup ILIKE ? ESCAPE '\' OR b.dropoff ILIKE ? ESCAPE '\' OR b.provider_name ILIKE ? ESCAPE '\' OR du.full_name ILIKE ? ESCAPE '\' OR du.phone ILIKE ? ESCAPE '\')`)
		args = append(args, like, cleanLike, like, like, like, like, like, like, like)
	}
	commonWhere := strings.Join(where, " AND ")

	orderBy, ok := bookingSortSQL[strings.ToLower(strings.TrimSpace(q.Get("sort")))]
	if !ok {
		orderBy = bookingSortSQL["newest"]
	}

	const joins = `
		LEFT JOIN drivers d ON d.id = b.driver_id
		LEFT JOIN users du ON du.id = d.user_id`

	// Per-kind counters under the same filters (kind excluded) – one scan also yields the total.
	var kc struct {
		Food    int64 `gorm:"column:food"`
		Ride    int64 `gorm:"column:ride"`
		Parcel  int64 `gorm:"column:parcel"`
		Service int64 `gorm:"column:service"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FILTER (WHERE b.kind = 'food') AS food,
		       COUNT(*) FILTER (WHERE b.kind = 'ride') AS ride,
		       COUNT(*) FILTER (WHERE b.kind = 'parcel') AS parcel,
		       COUNT(*) FILTER (WHERE b.kind = 'service') AS service
		FROM (`+bookingsFeedSQL("all")+`) b`+joins+`
		WHERE `+commonWhere, args...).Scan(&kc).Error; err != nil {
		log.Printf("[admin_bookings] kind counters failed: %v", err)
		response.Error(w, http.StatusInternalServerError, "Failed to load bookings")
		return
	}

	listWhere := commonWhere
	listFilterArgs := append([]interface{}{}, args...)
	var total int64
	switch kind {
	case "food":
		total = kc.Food
	case "ride":
		total = kc.Ride
	case "parcel":
		total = kc.Parcel
	case "service":
		if vertical != "" {
			listWhere += " AND b.order_type = ?"
			listFilterArgs = append(listFilterArgs, vertical)
			if err := h.db.WithContext(ctx).Raw(`
				SELECT COUNT(*)
				FROM (`+bookingsFeedSQL("service")+`) b`+joins+`
				WHERE `+listWhere, listFilterArgs...).Scan(&total).Error; err != nil {
				log.Printf("[admin_bookings] vertical counter failed: %v", err)
				response.Error(w, http.StatusInternalServerError, "Failed to load bookings")
				return
			}
		} else {
			total = kc.Service
		}
	default:
		total = kc.Food + kc.Ride + kc.Parcel + kc.Service
	}

	items := []bookingItem{}
	if total > 0 && int64(offset) < total {
		listArgs := append(append([]interface{}{}, listFilterArgs...), limit, offset)
		if err := h.db.WithContext(ctx).Raw(`
			SELECT b.kind, b.id, b.ref, b.raw_status, b.unified_status, b.amount,
			       b.payment_method, b.payment_status, b.pickup, b.dropoff,
			       b.order_type, b.provider_name, b.requires_rider, b.awaiting_rider, b.archived, b.created_at,
			       b.customer_id, b.customer_name, b.customer_phone,
			       b.driver_id, COALESCE(du.full_name, '') AS driver_name, COALESCE(du.phone, '') AS driver_phone
			FROM (`+bookingsFeedSQL(kind)+`) b`+joins+`
			WHERE `+listWhere+`
			ORDER BY `+orderBy+`
			LIMIT ? OFFSET ?`, listArgs...).Scan(&items).Error; err != nil {
			log.Printf("[admin_bookings] list failed: %v", err)
			response.Error(w, http.StatusInternalServerError, "Failed to load bookings")
			return
		}
	}

	headline, err := h.bookingHeadlineCounts(r)
	if err != nil {
		log.Printf("[admin_bookings] headline counters failed: %v", err)
		response.Error(w, http.StatusInternalServerError, "Failed to load bookings")
		return
	}

	response.Success(w, http.StatusOK, "Bookings", map[string]interface{}{
		"items":  items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
		// 30-day headline numbers incl. "awaiting rider" (filter independent, cached ~8s)
		"counts": headline,
		// counts per vertical under the ACTIVE filters (what the pills show)
		"kind_counts": map[string]int64{"food": kc.Food, "ride": kc.Ride, "parcel": kc.Parcel, "service": kc.Service},
	})
}
