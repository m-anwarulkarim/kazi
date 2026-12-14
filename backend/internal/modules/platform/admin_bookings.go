package platform

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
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
// orders, group_orders, external_sourcing_orders, ride_trips, parcel_orders,
// and service_bookings each use their own status words ('pending' vs 'requested'
// vs 'placed', 'delivered' vs 'completed', ...). The bookings feed maps every
// raw status onto ONE vocabulary so that filters, counters and UI badges can
// never disagree. This table is the single source of truth: the SQL CASE
// expression is generated from it and unifiedBookingStatus (used by the detail
// endpoint and the tests) reads the same table.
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
	{bkTransit, []string{"on_the_way", "in_transit", "in_progress", "out_for_delivery"}},
	{bkDelivered, []string{"delivered", "completed"}},
	{bkCancelled, []string{"cancelled", "canceled"}},
	{bkRefunded, []string{"refunded"}},
}

// 'confirmed' is special: a confirmed food order that already has a rider is "assigned".
var validUnifiedStatuses = map[string]bool{
	bkPlaced: true, bkConfirmed: true, bkPrepare: true, bkReady: true, bkAssigned: true,
	bkPickedUp: true, bkTransit: true, bkDelivered: true, bkCancelled: true, bkRefunded: true,
	// Group order lifecycle statuses
	"open": true, "locked": true, "submitted": true,
	// External sourcing lifecycle statuses
	"quoted": true, "advance_paid": true, "purchasing": true, "inbound_transit": true, "arrived_hub": true,
}

// legacy / alias values the API still accepts for ?status=
var bookingStatusAliases = map[string]string{
	"new": bkPlaced, "pending": bkPlaced, "requested": bkPlaced,
	"rider_assigned": bkAssigned, "accepted": bkAssigned,
	"in_progress": bkTransit, "active": bkTransit, "transit": bkTransit, "on_the_way": bkTransit, "out_for_delivery": bkTransit,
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

// ── 6-Way Unified Bookings Feed SQL ─────────────────────────────────────────
//
// Every branch MUST project the exact same column names and PostgreSQL types in
// the exact same order so UNION ALL never hits type-mismatch errors.
const (
	bookingsFoodSQL = `
		SELECT 'food'::text AS kind,
		       o.id::uuid AS id,
		       COALESCE(o.order_number, '')::text AS ref,
		       COALESCE(o.status, '')::text AS raw_status,
		       COALESCE(o.total_amount, 0)::bigint AS amount,
		       COALESCE(NULLIF(UPPER(o.currency), ''), 'BDT')::text AS currency,
		       COALESCE(o.payment_method, '')::text AS payment_method,
		       COALESCE(o.payment_status, '')::text AS payment_status,
		       COALESCE(m.business_name, '')::text AS pickup,
		       COALESCE(o.delivery_address, '')::text AS dropoff,
		       o.user_id::uuid AS customer_id,
		       o.driver_id::uuid AS driver_id,
		       o.created_at::timestamptz AS created_at,
		       (o.archived_at IS NOT NULL)::boolean AS archived,
		       COALESCE(NULLIF(o.customer_name_override, ''), cu.full_name, '')::text AS customer_name,
		       COALESCE(NULLIF(o.customer_phone_override, ''), cu.phone, '')::text AS customer_phone,
		       COALESCE(o.order_type, 'delivery')::text AS order_type,
		       (COALESCE(o.order_type, 'delivery') IN ('delivery', 'scheduled'))::boolean AS requires_rider,
		       COALESCE(m.business_name, '')::text AS provider_name,
		       o.merchant_id::uuid AS merchant_id,
		       COALESCE(NULLIF(UPPER(o.country_code), ''), 'BD')::text AS country_code,
		       o.zone_id::uuid AS zone_id,
		       COALESCE(NULLIF(m.city_name, ''), ct.name, '')::text AS city,
		       (o.promo_code IS NOT NULL OR COALESCE(o.discount_amount, 0) > 0)::boolean AS has_promo,
		       CASE
		           WHEN LOWER(COALESCE(m.business_type, '')) IN ('grocery_mart', 'grocery', 'supermarket') THEN 'grocery_mart'
		           WHEN LOWER(COALESCE(m.business_type, '')) = 'pharmacy' THEN 'pharmacy'
		           WHEN LOWER(COALESCE(m.business_type, '')) IN ('retail', 'convenience', 'fashion', 'electronics') THEN 'retail'
		           ELSE 'food'
		       END::text AS vertical,
		       COALESCE(NULLIF(o.metadata->>'call_status', ''), '')::text AS call_status,
		       (COALESCE(o.order_type, 'delivery') = 'scheduled' OR o.scheduled_at IS NOT NULL)::boolean AS is_scheduled,
		       COALESCE(o.delivery_lat, CASE WHEN o.delivery_location IS NOT NULL THEN ST_Y(o.delivery_location::geometry) END)::double precision AS dropoff_lat,
		       COALESCE(o.delivery_lng, CASE WHEN o.delivery_location IS NOT NULL THEN ST_X(o.delivery_location::geometry) END)::double precision AS dropoff_lng,
		       ''::text AS items_summary,
		       ''::text AS share_code,
		       ''::text AS bill_split_mode,
		       0::integer AS member_count,
		       0::integer AS max_members,
		       NULL::timestamptz AS deadline_at,
		       ''::text AS origin_country,
		       ''::text AS delivery_method,
		       ''::text AS eta_label,
		       0::double precision AS advance_pct,
		       FALSE::boolean AS requires_admin_quote
		FROM orders o
		LEFT JOIN merchants m ON m.id = o.merchant_id
		LEFT JOIN cities ct ON ct.id = m.city_id
		LEFT JOIN users cu ON cu.id = o.user_id`

	bookingsGroupSQL = `
		SELECT 'group'::text AS kind,
		       g.id::uuid AS id,
		       ('GRP-' || COALESCE(NULLIF(g.share_code, ''), UPPER(LEFT(g.id::text, 8))))::text AS ref,
		       COALESCE(g.status, 'open')::text AS raw_status,
		       COALESCE(g.total_amount, 0)::bigint AS amount,
		       COALESCE(NULLIF(UPPER(gc.currency_code), ''), NULLIF(UPPER(gc.currency), ''), 'BDT')::text AS currency,
		       ''::text AS payment_method,
		       CASE WHEN g.status = 'completed' THEN 'paid' ELSE 'pending' END::text AS payment_status,
		       COALESCE(m.business_name, '')::text AS pickup,
		       COALESCE(g.delivery_address, '')::text AS dropoff,
		       g.master_user_id::uuid AS customer_id,
		       NULL::uuid AS driver_id,
		       g.created_at::timestamptz AS created_at,
		       (g.deleted_at IS NOT NULL)::boolean AS archived,
		       COALESCE(cu.full_name, '')::text AS customer_name,
		       COALESCE(cu.phone, '')::text AS customer_phone,
		       COALESCE(g.order_type, 'delivery')::text AS order_type,
		       FALSE::boolean AS requires_rider,
		       COALESCE(m.business_name, '')::text AS provider_name,
		       g.merchant_id::uuid AS merchant_id,
		       COALESCE(NULLIF(UPPER(gc.code), ''), 'BD')::text AS country_code,
		       m.zone_id::uuid AS zone_id,
		       COALESCE(NULLIF(m.city_name, ''), ct.name, '')::text AS city,
		       (COALESCE(g.discount_amount, 0) > 0)::boolean AS has_promo,
		       'group'::text AS vertical,
		       ''::text AS call_status,
		       FALSE::boolean AS is_scheduled,
		       CASE WHEN g.delivery_location IS NOT NULL THEN ST_Y(g.delivery_location::geometry) END::double precision AS dropoff_lat,
		       CASE WHEN g.delivery_location IS NOT NULL THEN ST_X(g.delivery_location::geometry) END::double precision AS dropoff_lng,
		       ''::text AS items_summary,
		       COALESCE(g.share_code, '')::text AS share_code,
		       COALESCE(g.bill_split_mode, 'single')::text AS bill_split_mode,
		       (SELECT COUNT(*)::integer FROM group_order_members gm WHERE gm.group_order_id = g.id AND gm.status <> 'removed') AS member_count,
		       COALESCE(g.max_members, 0)::integer AS max_members,
		       g.deadline::timestamptz AS deadline_at,
		       ''::text AS origin_country,
		       ''::text AS delivery_method,
		       ''::text AS eta_label,
		       0::double precision AS advance_pct,
		       FALSE::boolean AS requires_admin_quote
		FROM group_orders g
		LEFT JOIN merchants m ON m.id = g.merchant_id
		LEFT JOIN countries gc ON gc.id = m.country_id
		LEFT JOIN cities ct ON ct.id = m.city_id
		LEFT JOIN users cu ON cu.id = g.master_user_id`

	bookingsSourcingSQL = `
		SELECT 'sourcing'::text AS kind,
		       so.id::uuid AS id,
		       COALESCE(NULLIF(so.order_code, ''), 'SRC-' || UPPER(LEFT(so.id::text, 8)))::text AS ref,
		       COALESCE(so.status, 'quoted')::text AS raw_status,
		       COALESCE(so.total_price_minor, 0)::bigint AS amount,
		       COALESCE(NULLIF(UPPER(so.currency), ''), 'BDT')::text AS currency,
		       COALESCE(so.payment_method, '')::text AS payment_method,
		       CASE
		           WHEN so.status = 'delivered' THEN 'paid'
		           WHEN so.status = 'refunded' THEN 'refunded'
		           WHEN COALESCE(so.advance_paid_minor, 0) > 0 THEN 'paid'
		           ELSE 'pending'
		       END::text AS payment_status,
		       COALESCE(NULLIF(so.source_domain, ''), NULLIF(so.origin_country, ''), 'External Sourcing')::text AS pickup,
		       COALESCE(so.delivery_address, '')::text AS dropoff,
		       so.customer_id::uuid AS customer_id,
		       so.driver_id::uuid AS driver_id,
		       so.created_at::timestamptz AS created_at,
		       FALSE::boolean AS archived,
		       COALESCE(NULLIF(cu.full_name, ''), NULLIF(so.guest_name, ''), '')::text AS customer_name,
		       COALESCE(NULLIF(so.customer_phone, ''), NULLIF(so.guest_phone, ''), cu.phone, '')::text AS customer_phone,
		       COALESCE(so.delivery_method, 'own_fleet')::text AS order_type,
		       (COALESCE(so.delivery_method, 'own_fleet') = 'own_fleet' AND so.status IN ('arrived_hub', 'out_for_delivery'))::boolean AS requires_rider,
		       COALESCE(NULLIF(m.business_name, ''), NULLIF(so.source_domain, ''), '')::text AS provider_name,
		       so.merchant_id::uuid AS merchant_id,
		       COALESCE(NULLIF(UPPER(sc.code), ''), 'BD')::text AS country_code,
		       NULL::uuid AS zone_id,
		       ''::text AS city,
		       FALSE::boolean AS has_promo,
		       'sourcing'::text AS vertical,
		       ''::text AS call_status,
		       FALSE::boolean AS is_scheduled,
		       NULL::double precision AS dropoff_lat,
		       NULL::double precision AS dropoff_lng,
		       COALESCE(so.product_snapshot->>'title', '')::text AS items_summary,
		       ''::text AS share_code,
		       ''::text AS bill_split_mode,
		       0::integer AS member_count,
		       0::integer AS max_members,
		       NULL::timestamptz AS deadline_at,
		       COALESCE(so.origin_country, '')::text AS origin_country,
		       COALESCE(so.delivery_method, 'own_fleet')::text AS delivery_method,
		       COALESCE(so.eta_label, '')::text AS eta_label,
		       COALESCE(so.advance_pct, 0)::double precision AS advance_pct,
		       COALESCE(so.requires_admin_quote, false)::boolean AS requires_admin_quote
		FROM external_sourcing_orders so
		LEFT JOIN merchants m ON m.id = so.merchant_id
		LEFT JOIN countries sc ON sc.id = so.country_id
		LEFT JOIN users cu ON cu.id = so.customer_id`

	bookingsRideSQL = `
		SELECT 'ride'::text AS kind,
		       rt.id::uuid AS id,
		       ('RID-' || UPPER(LEFT(rt.id::text, 8)))::text AS ref,
		       COALESCE(rt.status, '')::text AS raw_status,
		       COALESCE(rt.total_fare, 0)::bigint AS amount,
		       COALESCE(NULLIF(UPPER(rt.currency), ''), 'BDT')::text AS currency,
		       COALESCE(rt.payment_method, '')::text AS payment_method,
		       ''::text AS payment_status,
		       COALESCE(rt.pickup_address, '')::text AS pickup,
		       COALESCE(rt.dropoff_address, '')::text AS dropoff,
		       rt.rider_id::uuid AS customer_id,
		       rt.driver_id::uuid AS driver_id,
		       rt.created_at::timestamptz AS created_at,
		       (rt.archived_at IS NOT NULL)::boolean AS archived,
		       COALESCE(cu.full_name, rt.metadata->>'customer_name', '')::text AS customer_name,
		       COALESCE(cu.phone, rt.metadata->>'customer_phone', '')::text AS customer_phone,
		       'ride'::text AS order_type,
		       TRUE::boolean AS requires_rider,
		       ''::text AS provider_name,
		       NULL::uuid AS merchant_id,
		       COALESCE(NULLIF(UPPER(rt.country_code), ''), 'BD')::text AS country_code,
		       NULL::uuid AS zone_id,
		       ''::text AS city,
		       FALSE::boolean AS has_promo,
		       'ride'::text AS vertical,
		       ''::text AS call_status,
		       FALSE::boolean AS is_scheduled,
		       CASE WHEN rt.dropoff_location IS NOT NULL THEN ST_Y(rt.dropoff_location::geometry) END::double precision AS dropoff_lat,
		       CASE WHEN rt.dropoff_location IS NOT NULL THEN ST_X(rt.dropoff_location::geometry) END::double precision AS dropoff_lng,
		       COALESCE(rt.vehicle_type, '')::text AS items_summary,
		       ''::text AS share_code,
		       ''::text AS bill_split_mode,
		       0::integer AS member_count,
		       0::integer AS max_members,
		       NULL::timestamptz AS deadline_at,
		       ''::text AS origin_country,
		       ''::text AS delivery_method,
		       ''::text AS eta_label,
		       0::double precision AS advance_pct,
		       FALSE::boolean AS requires_admin_quote
		FROM ride_trips rt
		LEFT JOIN users cu ON cu.id = rt.rider_id`

	bookingsParcelSQL = `
		SELECT 'parcel'::text AS kind,
		       p.id::uuid AS id,
		       COALESCE(p.tracking_code, '')::text AS ref,
		       COALESCE(p.status, '')::text AS raw_status,
		       COALESCE(p.delivery_fee, 0)::bigint AS amount,
		       'BDT'::text AS currency,
		       COALESCE(p.payment_method, '')::text AS payment_method,
		       ''::text AS payment_status,
		       COALESCE(p.pickup_address, '')::text AS pickup,
		       COALESCE(p.dropoff_address, '')::text AS dropoff,
		       p.user_id::uuid AS customer_id,
		       p.driver_id::uuid AS driver_id,
		       p.created_at::timestamptz AS created_at,
		       (p.archived_at IS NOT NULL)::boolean AS archived,
		       COALESCE(NULLIF(p.sender_name, ''), cu.full_name, '')::text AS customer_name,
		       COALESCE(NULLIF(p.sender_phone, ''), cu.phone, '')::text AS customer_phone,
		       'parcel'::text AS order_type,
		       TRUE::boolean AS requires_rider,
		       ''::text AS provider_name,
		       p.merchant_id::uuid AS merchant_id,
		       'BD'::text AS country_code,
		       NULL::uuid AS zone_id,
		       ''::text AS city,
		       FALSE::boolean AS has_promo,
		       'parcel'::text AS vertical,
		       ''::text AS call_status,
		       (p.scheduled_at IS NOT NULL)::boolean AS is_scheduled,
		       p.dropoff_lat::double precision AS dropoff_lat,
		       p.dropoff_lng::double precision AS dropoff_lng,
		       COALESCE(p.parcel_category, '')::text AS items_summary,
		       ''::text AS share_code,
		       ''::text AS bill_split_mode,
		       0::integer AS member_count,
		       0::integer AS max_members,
		       NULL::timestamptz AS deadline_at,
		       ''::text AS origin_country,
		       ''::text AS delivery_method,
		       ''::text AS eta_label,
		       0::double precision AS advance_pct,
		       FALSE::boolean AS requires_admin_quote
		FROM parcel_orders p
		LEFT JOIN users cu ON cu.id = p.user_id`

	bookingsServiceSQL = `
		SELECT 'service'::text AS kind,
		       sb.id::uuid AS id,
		       COALESCE(sb.booking_number, '')::text AS ref,
		       COALESCE(sb.status, '')::text AS raw_status,
		       COALESCE(sb.amount_paisa, 0)::bigint AS amount,
		       'BDT'::text AS currency,
		       COALESCE(sb.payment_method, '')::text AS payment_method,
		       COALESCE(sb.payment_status, '')::text AS payment_status,
		       COALESCE(sb.service_title, '')::text AS pickup,
		       COALESCE(NULLIF(sb.address, ''), sb.provider_name, '')::text AS dropoff,
		       sb.user_id::uuid AS customer_id,
		       sb.driver_id::uuid AS driver_id,
		       sb.created_at::timestamptz AS created_at,
		       (sb.archived_at IS NOT NULL)::boolean AS archived,
		       COALESCE(cu.full_name, '')::text AS customer_name,
		       COALESCE(cu.phone, '')::text AS customer_phone,
		       COALESCE(sb.vertical, 'home')::text AS order_type,
		       (COALESCE(sb.vertical, '') = 'laundry')::boolean AS requires_rider,
		       COALESCE(sb.provider_name, '')::text AS provider_name,
		       NULL::uuid AS merchant_id,
		       'BD'::text AS country_code,
		       NULL::uuid AS zone_id,
		       ''::text AS city,
		       FALSE::boolean AS has_promo,
		       COALESCE(sb.vertical, 'home')::text AS vertical,
		       ''::text AS call_status,
		       (sb.scheduled_at IS NOT NULL)::boolean AS is_scheduled,
		       NULL::double precision AS dropoff_lat,
		       NULL::double precision AS dropoff_lng,
		       COALESCE(sb.service_title, '')::text AS items_summary,
		       ''::text AS share_code,
		       ''::text AS bill_split_mode,
		       0::integer AS member_count,
		       0::integer AS max_members,
		       NULL::timestamptz AS deadline_at,
		       ''::text AS origin_country,
		       ''::text AS delivery_method,
		       ''::text AS eta_label,
		       0::double precision AS advance_pct,
		       FALSE::boolean AS requires_admin_quote
		FROM service_bookings sb
		LEFT JOIN users cu ON cu.id = sb.user_id`
)

var validServiceVerticals = map[string]bool{
	"home": true, "beauty": true, "laundry": true, "telehealth": true,
	"travel": true, "transport": true, "events": true, "charity": true,
}

// storeVerticalKinds are top-level ?kind= values that resolve to orders + normalized vertical.
var storeVerticalKinds = map[string]bool{
	"food": true, "grocery_mart": true, "pharmacy": true, "retail": true,
}

// normalizeStoreVertical maps raw merchant business_type slugs to the 4 canonical store verticals.
func normalizeStoreVertical(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "restaurant", "food", "cloud_kitchen", "cafe", "bakery":
		return "food"
	case "grocery_mart", "grocery", "supermarket":
		return "grocery_mart"
	case "pharmacy":
		return "pharmacy"
	case "retail", "convenience", "fashion", "electronics":
		return "retail"
	default:
		return strings.ToLower(strings.TrimSpace(v))
	}
}

// bookingsFeedSQL returns the unified 6-way feed for the requested vertical(s).
// Only the requested tables are touched, so ?kind=ride never scans orders,
// group_orders, external_sourcing_orders, parcels, or services.
func bookingsFeedSQL(kind string) string {
	k := strings.ToLower(strings.TrimSpace(kind))
	var parts []string
	switch k {
	case "food", "order", "grocery_mart", "pharmacy", "retail":
		parts = append(parts, bookingsFoodSQL)
	case "group":
		parts = append(parts, bookingsGroupSQL)
	case "sourcing":
		parts = append(parts, bookingsSourcingSQL)
	case "ride":
		parts = append(parts, bookingsRideSQL)
	case "parcel":
		parts = append(parts, bookingsParcelSQL)
	case "service":
		parts = append(parts, bookingsServiceSQL)
	default:
		parts = append(parts,
			bookingsFoodSQL,
			bookingsGroupSQL,
			bookingsSourcingSQL,
			bookingsRideSQL,
			bookingsParcelSQL,
			bookingsServiceSQL,
		)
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

func stripBookingSearchPrefix(term string) string {
	lower := strings.ToLower(strings.TrimSpace(term))
	prefixes := []string{"inv-kz-", "inv-", "grp-", "src-", "rid-", "ord-", "prc-", "srv-"}
	for _, p := range prefixes {
		if strings.HasPrefix(lower, p) {
			return strings.TrimSpace(term[len(p):])
		}
	}
	return strings.TrimSpace(term)
}

// ── Strictly Parameterized, DRY Shared Filter Builder ───────────────────────

var validBookingKinds = map[string]bool{
	"all": true, "food": true, "order": true,
	"grocery_mart": true, "pharmacy": true, "retail": true,
	"group": true, "sourcing": true,
	"ride": true, "parcel": true, "service": true,
}

var validOrderVerticals = map[string]bool{
	"food": true, "grocery_mart": true, "pharmacy": true, "retail": true,
	"restaurant": true, "cloud_kitchen": true, "cafe": true, "bakery": true,
	"grocery": true, "supermarket": true, "convenience": true, "fashion": true, "electronics": true,
}

var validPaymentMethods = map[string]bool{
	"cod": true, "cash": true, "wallet": true, "card": true,
	"bkash": true, "nagad": true, "rocket": true,
	"cod_advance_pending": true, "manual_bank": true,
}

var validPaymentStatuses = map[string]bool{
	"paid": true, "pending": true, "unpaid": true, "failed": true,
	"refunded": true, "partially_refunded": true, "partial_advance": true,
}

var validDispatchStates = map[string]bool{
	"unassigned": true, "assigned": true, "overdue": true, "scheduled": true, "instant": true,
}

// bookingFilterParams holds all 16 parsed & validated server-side filters plus
// sorting and pagination parameters, shared by GET /admin/bookings and
// GET /admin/bookings/export.
type bookingFilterParams struct {
	Kind          string // all | food | order | grocery_mart | pharmacy | retail | group | sourcing | ride | parcel | service
	Vertical      string // optional sub-vertical (service vertical or normalized store vertical)
	Status        string // unified or raw status
	PaymentStatus string // paid | pending | failed | refunded | partially_refunded | ...
	PaymentMethod string // cod | cash | wallet | card | bkash | nagad | rocket | cod_advance_pending | ...
	DispatchState string // unassigned | assigned | overdue | scheduled | instant
	DriverID      string // UUID
	MerchantID    string // UUID
	CountryCode   string // uppercase ISO2 or "" for all
	City          string // case-insensitive ILIKE match
	ZoneID        string // UUID
	DateFrom      *time.Time
	DateTo        *time.Time // inclusive date (filter uses < DateTo + 1 day)
	MinAmount     *int64     // minor units (major * 100)
	MaxAmount     *int64     // minor units (major * 100)
	HasPromo      *bool
	Archived      bool
	Search        string // q or search
	Sort          string // newest | oldest | amount_desc | amount_asc | sla_wait_desc
	Page          int
	Limit         int
	Offset        int
}

// parseBookingFilterParams parses and validates all query parameters from r.
func parseBookingFilterParams(r *http.Request) (bookingFilterParams, error) {
	q := r.URL.Query()
	p := bookingFilterParams{
		Kind:  "all",
		Sort:  "newest",
		Page:  1,
		Limit: 50,
	}

	// 1. kind (or type alias)
	rawKind := strings.ToLower(strings.TrimSpace(q.Get("kind")))
	if rawKind == "" {
		rawKind = strings.ToLower(strings.TrimSpace(q.Get("type")))
	}
	if rawKind != "" && validBookingKinds[rawKind] {
		p.Kind = rawKind
	}

	// 2. vertical (optional sub-vertical)
	if v := strings.ToLower(strings.TrimSpace(q.Get("vertical"))); v != "" && v != "all" {
		if p.Kind == "service" {
			if !validServiceVerticals[v] {
				return p, errors.New("Invalid vertical filter")
			}
			p.Vertical = v
		} else if p.Kind == "all" || p.Kind == "order" || storeVerticalKinds[p.Kind] {
			if validOrderVerticals[v] {
				p.Vertical = normalizeStoreVertical(v)
			} else if validServiceVerticals[v] && p.Kind == "all" {
				p.Vertical = v
			} else {
				return p, errors.New("Invalid vertical filter")
			}
		}
	}

	// 3. status (unified, alias, group/sourcing, or raw fallback)
	if st := strings.ToLower(strings.TrimSpace(q.Get("status"))); st != "" && st != "all" {
		if len(st) > 48 {
			return p, errors.New("Invalid status filter")
		}
		if alias, ok := bookingStatusAliases[st]; ok {
			st = alias
		}
		p.Status = st
	}

	// 4. payment_status
	if ps := strings.ToLower(strings.TrimSpace(q.Get("payment_status"))); ps != "" && ps != "all" {
		if !validPaymentStatuses[ps] {
			return p, errors.New("Invalid payment_status filter")
		}
		p.PaymentStatus = ps
	}

	// 5. payment_method
	if pm := strings.ToLower(strings.TrimSpace(q.Get("payment_method"))); pm != "" && pm != "all" {
		if !validPaymentMethods[pm] {
			return p, errors.New("Invalid payment_method filter")
		}
		p.PaymentMethod = pm
	}

	// 6. dispatch_state (with legacy assigned=yes|no alias)
	if ds := strings.ToLower(strings.TrimSpace(q.Get("dispatch_state"))); ds != "" && ds != "all" {
		if !validDispatchStates[ds] {
			return p, errors.New("Invalid dispatch_state filter")
		}
		p.DispatchState = ds
	} else if assigned := strings.ToLower(strings.TrimSpace(q.Get("assigned"))); assigned != "" {
		switch assigned {
		case "no", "false", "0":
			p.DispatchState = "unassigned"
		case "yes", "true", "1":
			p.DispatchState = "assigned"
		}
	}

	// 7. driver_id
	if did := strings.TrimSpace(q.Get("driver_id")); did != "" {
		if _, err := uuid.Parse(did); err != nil {
			return p, errors.New("Invalid driver_id")
		}
		p.DriverID = did
	}

	// 8. merchant_id
	if mid := strings.TrimSpace(q.Get("merchant_id")); mid != "" {
		if _, err := uuid.Parse(mid); err != nil {
			return p, errors.New("Invalid merchant_id")
		}
		p.MerchantID = mid
	}

	// 9. country_code (with GeoContext fallback if omitted and non-global)
	rawCC := strings.ToUpper(strings.TrimSpace(q.Get("country_code")))
	if rawCC == "ALL" {
		p.CountryCode = ""
	} else if len(rawCC) == 2 {
		p.CountryCode = rawCC
	} else if rawCC == "" {
		if gc := middleware.GetGeoContext(r); gc != nil && !gc.IsGlobal {
			gcCC := strings.ToUpper(strings.TrimSpace(gc.CountryCode))
			if len(gcCC) == 2 && gcCC != "ALL" {
				p.CountryCode = gcCC
			}
		}
	}

	// 10. city
	if city := strings.TrimSpace(q.Get("city")); city != "" {
		if len(city) > 100 {
			city = city[:100]
		}
		p.City = city
	}

	// 11. zone_id
	if zid := strings.TrimSpace(q.Get("zone_id")); zid != "" {
		if _, err := uuid.Parse(zid); err != nil {
			return p, errors.New("Invalid zone_id")
		}
		p.ZoneID = zid
	}

	// 12. date_from & date_to (YYYY-MM-DD, inclusive end-of-day)
	loc := requestLocation(r.Context())
	if df := strings.TrimSpace(q.Get("date_from")); df != "" {
		t, err := time.ParseInLocation("2006-01-02", df, loc)
		if err != nil {
			return p, errors.New("date_from must be YYYY-MM-DD")
		}
		p.DateFrom = &t
	}
	if dt := strings.TrimSpace(q.Get("date_to")); dt != "" {
		t, err := time.ParseInLocation("2006-01-02", dt, loc)
		if err != nil {
			return p, errors.New("date_to must be YYYY-MM-DD")
		}
		p.DateTo = &t
	}
	if p.DateFrom != nil && p.DateTo != nil && p.DateFrom.After(*p.DateTo) {
		return p, errors.New("date_from cannot be after date_to")
	}

	// 13. min_amount & max_amount (major currency units -> minor units * 100)
	if minStr := strings.TrimSpace(q.Get("min_amount")); minStr != "" {
		v, err := strconv.ParseFloat(minStr, 64)
		if err != nil || v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return p, errors.New("Invalid min_amount")
		}
		minor := int64(math.Round(v * 100))
		p.MinAmount = &minor
	}
	if maxStr := strings.TrimSpace(q.Get("max_amount")); maxStr != "" {
		v, err := strconv.ParseFloat(maxStr, 64)
		if err != nil || v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return p, errors.New("Invalid max_amount")
		}
		minor := int64(math.Round(v * 100))
		p.MaxAmount = &minor
	}

	// 14. has_promo
	switch strings.ToLower(strings.TrimSpace(q.Get("has_promo"))) {
	case "1", "true":
		t := true
		p.HasPromo = &t
	case "0", "false":
		f := false
		p.HasPromo = &f
	}

	// 15. archived
	arch := strings.ToLower(strings.TrimSpace(q.Get("archived")))
	p.Archived = arch == "1" || arch == "true"

	// 16. q (or search alias)
	term := strings.TrimSpace(q.Get("q"))
	if term == "" {
		term = strings.TrimSpace(q.Get("search"))
	}
	if len(term) > 100 {
		term = term[:100]
	}
	p.Search = term

	// Sort (sort or sort_by alias)
	sortKey := strings.ToLower(strings.TrimSpace(q.Get("sort")))
	if sortKey == "" {
		sortKey = strings.ToLower(strings.TrimSpace(q.Get("sort_by")))
	}
	if _, ok := bookingSortSQL[sortKey]; ok {
		p.Sort = sortKey
	}

	// Pagination (limit + page or offset)
	if lim, err := strconv.Atoi(strings.TrimSpace(q.Get("limit"))); err == nil && lim > 0 {
		if lim > 200 {
			lim = 200
		}
		p.Limit = lim
	}
	if pg, err := strconv.Atoi(strings.TrimSpace(q.Get("page"))); err == nil && pg > 0 {
		p.Page = pg
		p.Offset = (pg - 1) * p.Limit
	} else if off, err := strconv.Atoi(strings.TrimSpace(q.Get("offset"))); err == nil && off >= 0 {
		p.Offset = off
		p.Page = (off / p.Limit) + 1
	}

	return p, nil
}

// buildBookingWhereClause builds a strictly parameterized PostgreSQL WHERE
// clause (no raw user input interpolation) shared by both the list and CSV
// export endpoints.
func buildBookingWhereClause(p bookingFilterParams) (string, []any) {
	where := []string{"1=1"}
	args := []any{}

	// Archived flag (default active only)
	where = append(where, "b.archived = ?")
	args = append(args, p.Archived)

	// Kind & vertical
	switch {
	case storeVerticalKinds[p.Kind]:
		where = append(where, "b.kind = ? AND b.vertical = ?")
		args = append(args, "food", p.Kind)
	case p.Kind == "order":
		where = append(where, "b.kind = ?")
		args = append(args, "food")
		if p.Vertical != "" {
			where = append(where, "b.vertical = ?")
			args = append(args, normalizeStoreVertical(p.Vertical))
		}
	case p.Kind != "" && p.Kind != "all":
		where = append(where, "b.kind = ?")
		args = append(args, p.Kind)
		if p.Vertical != "" {
			where = append(where, "b.vertical = ?")
			args = append(args, p.Vertical)
		}
	default:
		if p.Vertical != "" {
			where = append(where, "b.vertical = ?")
			args = append(args, p.Vertical)
		}
	}

	// Status (unified status or raw status fallback)
	if p.Status != "" {
		if validUnifiedStatuses[p.Status] {
			where = append(where, "(b.unified_status = ? OR LOWER(b.raw_status) = ?)")
			args = append(args, p.Status, p.Status)
		} else {
			where = append(where, "LOWER(b.raw_status) = ?")
			args = append(args, p.Status)
		}
	}

	// Payment status
	if p.PaymentStatus != "" {
		where = append(where, "LOWER(b.payment_status) = ?")
		args = append(args, p.PaymentStatus)
	}

	// Payment method
	if p.PaymentMethod != "" {
		where = append(where, "LOWER(b.payment_method) = ?")
		args = append(args, p.PaymentMethod)
	}

	// Dispatch state
	switch p.DispatchState {
	case "unassigned":
		where = append(where, "b.awaiting_rider = true AND b.driver_id IS NULL")
	case "assigned":
		where = append(where, "b.driver_id IS NOT NULL")
	case "overdue":
		where = append(where, "((b.awaiting_rider = true AND b.created_at < now() - interval '10 minutes') OR (b.kind = 'group' AND b.deadline_at IS NOT NULL AND b.deadline_at < now() AND b.raw_status IN ('open', 'locked')))")
	case "scheduled":
		where = append(where, "b.is_scheduled = true")
	case "instant":
		where = append(where, "b.is_scheduled = false")
	}

	// Driver ID
	if p.DriverID != "" {
		where = append(where, "b.driver_id = ?")
		args = append(args, p.DriverID)
	}

	// Merchant ID
	if p.MerchantID != "" {
		where = append(where, "b.merchant_id = ?")
		args = append(args, p.MerchantID)
	}

	// Country code
	if p.CountryCode != "" {
		where = append(where, "b.country_code = ?")
		args = append(args, p.CountryCode)
	}

	// City (case-insensitive match on city, pickup address, or dropoff address)
	if p.City != "" {
		cityLike := "%" + escapeLike(p.City) + "%"
		where = append(where, `(b.city ILIKE ? ESCAPE '\' OR b.pickup ILIKE ? ESCAPE '\' OR b.dropoff ILIKE ? ESCAPE '\')`)
		args = append(args, cityLike, cityLike, cityLike)
	}

	// Zone ID
	if p.ZoneID != "" {
		where = append(where, "b.zone_id = ?")
		args = append(args, p.ZoneID)
	}

	// Date range (inclusive end-of-day)
	if p.DateFrom != nil {
		where = append(where, "b.created_at >= ?")
		args = append(args, *p.DateFrom)
	}
	if p.DateTo != nil {
		where = append(where, "b.created_at < ?")
		args = append(args, p.DateTo.AddDate(0, 0, 1))
	}

	// Amount range (minor units)
	if p.MinAmount != nil {
		where = append(where, "b.amount >= ?")
		args = append(args, *p.MinAmount)
	}
	if p.MaxAmount != nil {
		where = append(where, "b.amount <= ?")
		args = append(args, *p.MaxAmount)
	}

	// Promo flag
	if p.HasPromo != nil {
		where = append(where, "b.has_promo = ?")
		args = append(args, *p.HasPromo)
	}

	// Full-text search (q / search) with prefix stripping
	if p.Search != "" {
		like := "%" + escapeLike(p.Search) + "%"
		cleanTerm := stripBookingSearchPrefix(p.Search)
		cleanLike := "%" + escapeLike(cleanTerm) + "%"
		where = append(where, `(b.ref ILIKE ? ESCAPE '\' OR b.ref ILIKE ? ESCAPE '\' OR b.share_code ILIKE ? ESCAPE '\' OR b.id::text ILIKE ? ESCAPE '\' OR b.customer_name ILIKE ? ESCAPE '\' OR b.customer_phone ILIKE ? ESCAPE '\' OR b.provider_name ILIKE ? ESCAPE '\' OR du.full_name ILIKE ? ESCAPE '\' OR du.phone ILIKE ? ESCAPE '\' OR b.pickup ILIKE ? ESCAPE '\' OR b.dropoff ILIKE ? ESCAPE '\')`)
		args = append(args, like, cleanLike, cleanLike, cleanLike, like, like, like, like, like, like, like)
	}

	return strings.Join(where, " AND "), args
}

var bookingSortSQL = map[string]string{
	"newest":        "b.created_at DESC, b.id DESC",
	"oldest":        "b.created_at ASC, b.id ASC",
	"amount_desc":   "b.amount DESC, b.created_at DESC, b.id DESC",
	"amount_asc":    "b.amount ASC, b.created_at DESC, b.id DESC",
	"sla_wait_desc": "b.awaiting_rider DESC, b.created_at ASC, b.id ASC",
}

// buildBookingOrderBy resolves a sort key to a safe SQL ORDER BY clause.
func buildBookingOrderBy(sort string) string {
	key := strings.ToLower(strings.TrimSpace(sort))
	if sql, ok := bookingSortSQL[key]; ok {
		return sql
	}
	return bookingSortSQL["newest"]
}

// ── Response DTOs & Country-Scoped Headline KPI Cache ───────────────────────

type bookingItem struct {
	Kind               string     `json:"kind" gorm:"column:kind"`
	ID                 uuid.UUID  `json:"id" gorm:"column:id"`
	Ref                string     `json:"ref" gorm:"column:ref"`
	RawStatus          string     `json:"status" gorm:"column:raw_status"`
	UnifiedStatus      string     `json:"unified_status" gorm:"column:unified_status"`
	Amount             int64      `json:"amount" gorm:"column:amount"` // minor units (paisa/pence)
	Currency           string     `json:"currency" gorm:"column:currency"`
	PaymentMethod      string     `json:"payment_method" gorm:"column:payment_method"`
	PaymentStatus      string     `json:"payment_status" gorm:"column:payment_status"`
	Pickup             string     `json:"pickup" gorm:"column:pickup"`
	Dropoff            string     `json:"dropoff" gorm:"column:dropoff"`
	OrderType          string     `json:"order_type" gorm:"column:order_type"`
	ProviderName       string     `json:"provider_name,omitempty" gorm:"column:provider_name"`
	MerchantName       string     `json:"merchant_name,omitempty" gorm:"column:merchant_name"`
	RequiresRider      bool       `json:"requires_rider" gorm:"column:requires_rider"`
	AwaitingRider      bool       `json:"awaiting_rider" gorm:"column:awaiting_rider"`
	Archived           bool       `json:"archived" gorm:"column:archived"`
	CreatedAt          time.Time  `json:"created_at" gorm:"column:created_at"`
	CustomerID         *uuid.UUID `json:"customer_id,omitempty" gorm:"column:customer_id"`
	CustomerName       string     `json:"customer_name" gorm:"column:customer_name"`
	CustomerPhone      string     `json:"customer_phone" gorm:"column:customer_phone"`
	DriverID           *uuid.UUID `json:"driver_id" gorm:"column:driver_id"`
	DriverName         string     `json:"driver_name" gorm:"column:driver_name"`
	DriverPhone        string     `json:"driver_phone" gorm:"column:driver_phone"`
	RiderLat           *float64   `json:"rider_lat,omitempty" gorm:"column:rider_lat"`
	RiderLng           *float64   `json:"rider_lng,omitempty" gorm:"column:rider_lng"`
	DropoffLat         *float64   `json:"dropoff_lat,omitempty" gorm:"column:dropoff_lat"`
	DropoffLng         *float64   `json:"dropoff_lng,omitempty" gorm:"column:dropoff_lng"`
	MerchantID         *uuid.UUID `json:"merchant_id,omitempty" gorm:"column:merchant_id"`
	CountryCode        string     `json:"country_code" gorm:"column:country_code"`
	ZoneID             *uuid.UUID `json:"zone_id,omitempty" gorm:"column:zone_id"`
	City               string     `json:"city,omitempty" gorm:"column:city"`
	HasPromo           bool       `json:"has_promo" gorm:"column:has_promo"`
	Vertical           string     `json:"vertical" gorm:"column:vertical"`
	CallStatus         string     `json:"call_status,omitempty" gorm:"column:call_status"`
	IsScheduled        bool       `json:"is_scheduled" gorm:"column:is_scheduled"`
	ItemsSummary       string     `json:"items_summary,omitempty" gorm:"column:items_summary"`
	ShareCode          string     `json:"share_code,omitempty" gorm:"column:share_code"`
	BillSplitMode      string     `json:"bill_split_mode,omitempty" gorm:"column:bill_split_mode"`
	MemberCount        int        `json:"member_count,omitempty" gorm:"column:member_count"`
	MaxMembers         int        `json:"max_members,omitempty" gorm:"column:max_members"`
	DeadlineAt         *time.Time `json:"deadline_at,omitempty" gorm:"column:deadline_at"`
	OriginCountry      string     `json:"origin_country,omitempty" gorm:"column:origin_country"`
	DeliveryMethod     string     `json:"delivery_method,omitempty" gorm:"column:delivery_method"`
	ETALabel           string     `json:"eta_label,omitempty" gorm:"column:eta_label"`
	AdvancePct         float64    `json:"advance_pct,omitempty" gorm:"column:advance_pct"`
	RequiresAdminQuote bool       `json:"requires_admin_quote,omitempty" gorm:"column:requires_admin_quote"`
}

type bookingHeadline struct {
	Food           int64 `json:"food" gorm:"column:food"`
	GroceryMart    int64 `json:"grocery_mart" gorm:"column:grocery_mart"`
	Pharmacy       int64 `json:"pharmacy" gorm:"column:pharmacy"`
	Retail         int64 `json:"retail" gorm:"column:retail"`
	Group          int64 `json:"group" gorm:"column:group_count"`
	Sourcing       int64 `json:"sourcing" gorm:"column:sourcing"`
	Ride           int64 `json:"ride" gorm:"column:ride"`
	Parcel         int64 `json:"parcel" gorm:"column:parcel"`
	Service        int64 `json:"service" gorm:"column:service"`
	Unassigned     int64 `json:"unassigned" gorm:"column:unassigned"`
	AwaitingRider  int64 `json:"awaiting_rider" gorm:"column:awaiting_rider"`
	Overdue        int64 `json:"overdue" gorm:"column:overdue"`
	GroupActive    int64 `json:"group_active" gorm:"column:group_active"`
	GroupOverdue   int64 `json:"group_overdue" gorm:"column:group_overdue"`
	SourcingActive int64 `json:"sourcing_active" gorm:"column:sourcing_active"`
	TodayTotal     int64 `json:"today_total" gorm:"column:today_total"`
	TodayRevenue   int64 `json:"today_revenue" gorm:"column:today_revenue"`
}

type headlineCacheEntry struct {
	data   bookingHeadline
	expiry time.Time
}

var (
	headlineMu       sync.Mutex
	headlineCacheMap = map[string]headlineCacheEntry{}
)

const headlineTTL = 8 * time.Second

// bookingHeadlineCacheKey returns the country-scoped Redis cache key for KPI
// headline counters (e.g. "admin:bookings:headline:v2:BD" or "...:ALL").
func bookingHeadlineCacheKey(countryCode string) string {
	cc := strings.ToUpper(strings.TrimSpace(countryCode))
	if len(cc) != 2 {
		cc = "ALL"
	}
	return "admin:bookings:headline:v2:" + cc
}

func (h *Handler) bookingHeadlineCounts(r *http.Request, countryCode string) (bookingHeadline, error) {
	ctx := r.Context()
	cacheKey := bookingHeadlineCacheKey(countryCode)
	cc := strings.ToUpper(strings.TrimSpace(countryCode))
	if len(cc) != 2 {
		cc = ""
	}

	// 1. Try Redis cache first (shared across API replicas)
	if h.rdb != nil {
		if raw, err := h.rdb.Get(ctx, cacheKey).Bytes(); err == nil && len(raw) > 0 {
			var cached bookingHeadline
			if json.Unmarshal(raw, &cached) == nil {
				return cached, nil
			}
		}
	}

	// 2. Fallback to per-country in-process cache
	headlineMu.Lock()
	if entry, ok := headlineCacheMap[cacheKey]; ok && time.Now().Before(entry.expiry) {
		headlineMu.Unlock()
		return entry.data, nil
	}
	headlineMu.Unlock()

	nowLocal := time.Now().In(requestLocation(ctx))
	startOfToday := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, nowLocal.Location())

	where := "b.created_at > now() - interval '30 days' AND NOT b.archived"
	args := []any{startOfToday, startOfToday}
	if cc != "" {
		where += " AND b.country_code = ?"
		args = append(args, cc)
	}

	var c bookingHeadline
	err := h.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FILTER (WHERE b.kind = 'food' AND b.vertical = 'food') AS food,
		       COUNT(*) FILTER (WHERE b.kind = 'food' AND b.vertical = 'grocery_mart') AS grocery_mart,
		       COUNT(*) FILTER (WHERE b.kind = 'food' AND b.vertical = 'pharmacy') AS pharmacy,
		       COUNT(*) FILTER (WHERE b.kind = 'food' AND b.vertical = 'retail') AS retail,
		       COUNT(*) FILTER (WHERE b.kind = 'group') AS group_count,
		       COUNT(*) FILTER (WHERE b.kind = 'sourcing') AS sourcing,
		       COUNT(*) FILTER (WHERE b.kind = 'ride') AS ride,
		       COUNT(*) FILTER (WHERE b.kind = 'parcel') AS parcel,
		       COUNT(*) FILTER (WHERE b.kind = 'service') AS service,
		       COUNT(*) FILTER (WHERE b.awaiting_rider) AS unassigned,
		       COUNT(*) FILTER (WHERE b.awaiting_rider) AS awaiting_rider,
		       COUNT(*) FILTER (WHERE (b.awaiting_rider AND b.created_at < now() - interval '10 minutes')
		                           OR (b.kind = 'group' AND b.deadline_at IS NOT NULL AND b.deadline_at < now() AND b.raw_status IN ('open', 'locked'))) AS overdue,
		       COUNT(*) FILTER (WHERE b.kind = 'group' AND b.raw_status IN ('open', 'locked')) AS group_active,
		       COUNT(*) FILTER (WHERE b.kind = 'group' AND b.deadline_at IS NOT NULL AND b.deadline_at < now() AND b.raw_status IN ('open', 'locked')) AS group_overdue,
		       COUNT(*) FILTER (WHERE b.kind = 'sourcing' AND b.raw_status NOT IN ('delivered', 'cancelled', 'refunded')) AS sourcing_active,
		       COUNT(*) FILTER (WHERE b.created_at >= ?) AS today_total,
		       COALESCE(SUM(b.amount) FILTER (WHERE b.created_at >= ? AND b.unified_status NOT IN ('cancelled', 'refunded')), 0) AS today_revenue
		FROM (`+bookingsFeedSQL("all")+`) b
		WHERE `+where, args...).Scan(&c).Error
	if err != nil {
		return c, err
	}

	if h.rdb != nil {
		if encoded, mErr := json.Marshal(c); mErr == nil {
			_ = h.rdb.Set(ctx, cacheKey, encoded, headlineTTL).Err()
		}
	}
	headlineMu.Lock()
	headlineCacheMap[cacheKey] = headlineCacheEntry{data: c, expiry: time.Now().Add(headlineTTL)}
	headlineMu.Unlock()

	return c, nil
}

func requestLocation(ctx context.Context) *time.Location {
	return middleware.GetLocationFromContext(ctx)
}

const bookingOuterJoins = `
	LEFT JOIN drivers d ON d.id = b.driver_id
	LEFT JOIN users du ON du.id = d.user_id`

const bookingSelectColumns = `
	b.kind, b.id, b.ref, b.raw_status, b.unified_status, b.amount, b.currency,
	b.payment_method, b.payment_status, b.pickup, b.dropoff,
	b.order_type, b.provider_name, b.provider_name AS merchant_name,
	b.requires_rider, b.awaiting_rider, b.archived, b.created_at,
	b.customer_id, b.customer_name, b.customer_phone,
	b.driver_id, COALESCE(du.full_name, '') AS driver_name, COALESCE(du.phone, '') AS driver_phone,
	CASE WHEN b.driver_id IS NOT NULL AND d.current_location IS NOT NULL THEN ST_Y(d.current_location::geometry) END AS rider_lat,
	CASE WHEN b.driver_id IS NOT NULL AND d.current_location IS NOT NULL THEN ST_X(d.current_location::geometry) END AS rider_lng,
	b.dropoff_lat, b.dropoff_lng,
	b.merchant_id, b.country_code, b.zone_id, b.city, b.has_promo, b.vertical,
	b.call_status, b.is_scheduled, b.items_summary,
	b.share_code, b.bill_split_mode, b.member_count, b.max_members, b.deadline_at,
	b.origin_country, b.delivery_method, b.eta_label, b.advance_pct, b.requires_admin_quote`

// hydrateOrderItemsSummaries batch-fetches item summaries for 'food' rows on
// the current page so we avoid an expensive correlated subquery across the
// entire orders table inside the UNION ALL.
func (h *Handler) hydrateOrderItemsSummaries(ctx context.Context, items []bookingItem) {
	foodIDs := make([]uuid.UUID, 0)
	for i := range items {
		if items[i].Kind == "food" && items[i].ItemsSummary == "" {
			foodIDs = append(foodIDs, items[i].ID)
		}
	}
	if len(foodIDs) == 0 {
		return
	}
	var rows []struct {
		OrderID     uuid.UUID `gorm:"column:order_id"`
		ProductName string    `gorm:"column:product_name"`
		Quantity    int       `gorm:"column:quantity"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT order_id, product_name, quantity
		FROM order_items
		WHERE order_id IN ?
		ORDER BY created_at ASC`, foodIDs).Scan(&rows).Error; err != nil {
		return
	}
	byOrder := make(map[uuid.UUID][]string, len(foodIDs))
	for _, rw := range rows {
		label := rw.ProductName
		if rw.Quantity > 1 {
			label = fmt.Sprintf("%dx %s", rw.Quantity, rw.ProductName)
		}
		byOrder[rw.OrderID] = append(byOrder[rw.OrderID], label)
	}
	for i := range items {
		if items[i].Kind == "food" {
			if parts, ok := byOrder[items[i].ID]; ok && len(parts) > 0 {
				items[i].ItemsSummary = strings.Join(parts, ", ")
			}
		}
	}
}

// GetAdminBookings is the unified 6-way "Orders & Bookings" feed: store orders
// (food/grocery_mart/pharmacy/retail), group orders, external sourcing orders,
// rides, parcels, and services in one filterable, paginated list (amounts in minor units).
//
//	GET /admin/bookings?kind=all|food|grocery_mart|pharmacy|retail|group|sourcing|ride|parcel|service
//	  &vertical=&status=&payment_status=&payment_method=&dispatch_state=&driver_id=&merchant_id=
//	  &country_code=&city=&zone_id=&date_from=YYYY-MM-DD&date_to=YYYY-MM-DD
//	  &min_amount=&max_amount=&has_promo=&archived=&q=&sort=&page=&limit=
func (h *Handler) GetAdminBookings(w http.ResponseWriter, r *http.Request) {
	ensureVerticalsAdminSchema(h.db)
	ctx := r.Context()

	params, err := parseBookingFilterParams(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	// Kind counters apply all active filters EXCEPT kind & vertical so every tab
	// pill displays accurate counts under the current search/date/country filters.
	noKindParams := params
	noKindParams.Kind = "all"
	noKindParams.Vertical = ""
	commonWhere, commonArgs := buildBookingWhereClause(noKindParams)

	var kc struct {
		Food        int64 `gorm:"column:food"`
		GroceryMart int64 `gorm:"column:grocery_mart"`
		Pharmacy    int64 `gorm:"column:pharmacy"`
		Retail      int64 `gorm:"column:retail"`
		Group       int64 `gorm:"column:group_count"`
		Sourcing    int64 `gorm:"column:sourcing"`
		Ride        int64 `gorm:"column:ride"`
		Parcel      int64 `gorm:"column:parcel"`
		Service     int64 `gorm:"column:service"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FILTER (WHERE b.kind = 'food' AND b.vertical = 'food') AS food,
		       COUNT(*) FILTER (WHERE b.kind = 'food' AND b.vertical = 'grocery_mart') AS grocery_mart,
		       COUNT(*) FILTER (WHERE b.kind = 'food' AND b.vertical = 'pharmacy') AS pharmacy,
		       COUNT(*) FILTER (WHERE b.kind = 'food' AND b.vertical = 'retail') AS retail,
		       COUNT(*) FILTER (WHERE b.kind = 'group') AS group_count,
		       COUNT(*) FILTER (WHERE b.kind = 'sourcing') AS sourcing,
		       COUNT(*) FILTER (WHERE b.kind = 'ride') AS ride,
		       COUNT(*) FILTER (WHERE b.kind = 'parcel') AS parcel,
		       COUNT(*) FILTER (WHERE b.kind = 'service') AS service
		FROM (`+bookingsFeedSQL("all")+`) b`+bookingOuterJoins+`
		WHERE `+commonWhere, commonArgs...).Scan(&kc).Error; err != nil {
		log.Printf("[admin_bookings] kind counters failed: %v", err)
		response.Error(w, http.StatusInternalServerError, "Failed to load bookings")
		return
	}

	allTotal := kc.Food + kc.GroceryMart + kc.Pharmacy + kc.Retail + kc.Group + kc.Sourcing + kc.Ride + kc.Parcel + kc.Service

	listWhere, listFilterArgs := buildBookingWhereClause(params)
	orderBy := buildBookingOrderBy(params.Sort)

	var total int64
	switch {
	case params.Vertical != "":
		if err := h.db.WithContext(ctx).Raw(`
			SELECT COUNT(*)
			FROM (`+bookingsFeedSQL(params.Kind)+`) b`+bookingOuterJoins+`
			WHERE `+listWhere, listFilterArgs...).Scan(&total).Error; err != nil {
			log.Printf("[admin_bookings] vertical counter failed: %v", err)
			response.Error(w, http.StatusInternalServerError, "Failed to load bookings")
			return
		}
	case params.Kind == "food":
		total = kc.Food
	case params.Kind == "grocery_mart":
		total = kc.GroceryMart
	case params.Kind == "pharmacy":
		total = kc.Pharmacy
	case params.Kind == "retail":
		total = kc.Retail
	case params.Kind == "order":
		total = kc.Food + kc.GroceryMart + kc.Pharmacy + kc.Retail
	case params.Kind == "group":
		total = kc.Group
	case params.Kind == "sourcing":
		total = kc.Sourcing
	case params.Kind == "ride":
		total = kc.Ride
	case params.Kind == "parcel":
		total = kc.Parcel
	case params.Kind == "service":
		total = kc.Service
	default:
		total = allTotal
	}

	items := []bookingItem{}
	if total > 0 && int64(params.Offset) < total {
		listArgs := append(append([]any{}, listFilterArgs...), params.Limit, params.Offset)
		if err := h.db.WithContext(ctx).Raw(`
			SELECT `+bookingSelectColumns+`
			FROM (`+bookingsFeedSQL(params.Kind)+`) b`+bookingOuterJoins+`
			WHERE `+listWhere+`
			ORDER BY `+orderBy+`
			LIMIT ? OFFSET ?`, listArgs...).Scan(&items).Error; err != nil {
			log.Printf("[admin_bookings] list failed: %v", err)
			response.Error(w, http.StatusInternalServerError, "Failed to load bookings")
			return
		}
		h.hydrateOrderItemsSummaries(ctx, items)
	}

	headline, err := h.bookingHeadlineCounts(r, params.CountryCode)
	if err != nil {
		log.Printf("[admin_bookings] headline counters failed: %v", err)
		response.Error(w, http.StatusInternalServerError, "Failed to load bookings")
		return
	}

	response.Success(w, http.StatusOK, "Bookings", map[string]any{
		"items":   items,
		"total":   total,
		"page":    params.Page,
		"limit":   params.Limit,
		"offset":  params.Offset,
		"summary": headline,
		"counts":  headline,
		"kind_counts": map[string]int64{
			"all":          allTotal,
			"food":         kc.Food,
			"grocery_mart": kc.GroceryMart,
			"pharmacy":     kc.Pharmacy,
			"retail":       kc.Retail,
			"group":        kc.Group,
			"sourcing":     kc.Sourcing,
			"ride":         kc.Ride,
			"parcel":       kc.Parcel,
			"service":      kc.Service,
		},
	})
}

const maxBookingsCSVRows = 5000

// ExportAdminBookingsCSV implements GET /admin/bookings/export — streams a
// UTF-8 BOM CSV of up to 5,000 bookings matching the exact same server-side
// filters and sort order as GET /admin/bookings.
func (h *Handler) ExportAdminBookingsCSV(w http.ResponseWriter, r *http.Request) {
	ensureVerticalsAdminSchema(h.db)
	ctx := r.Context()

	params, err := parseBookingFilterParams(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	whereSQL, args := buildBookingWhereClause(params)
	orderBy := buildBookingOrderBy(params.Sort)
	queryArgs := append(append([]any{}, args...), maxBookingsCSVRows)

	items := []bookingItem{}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT `+bookingSelectColumns+`
		FROM (`+bookingsFeedSQL(params.Kind)+`) b`+bookingOuterJoins+`
		WHERE `+whereSQL+`
		ORDER BY `+orderBy+`
		LIMIT ?`, queryArgs...).Scan(&items).Error; err != nil {
		log.Printf("[admin_bookings] csv export failed: %v", err)
		response.Error(w, http.StatusInternalServerError, "Failed to export bookings")
		return
	}

	filename := fmt.Sprintf("kazi_bookings_%s.csv", time.Now().Format("2006-01-02_150405"))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))

	// UTF-8 BOM so Microsoft Excel renders Unicode Bengali/international text cleanly
	_, _ = w.Write([]byte("\xef\xbb\xbf"))

	writer := csv.NewWriter(w)
	defer writer.Flush()

	header := []string{
		"Ref",
		"Kind",
		"Vertical",
		"Status",
		"Customer",
		"Phone",
		"Merchant/Pickup",
		"Dropoff",
		"Rider",
		"Amount",
		"Currency",
		"Payment Method",
		"Payment Status",
		"Country",
		"Created At",
	}
	_ = writer.Write(header)

	for _, item := range items {
		merchantOrPickup := item.MerchantName
		if merchantOrPickup == "" {
			merchantOrPickup = item.Pickup
		}
		record := []string{
			item.Ref,
			item.Kind,
			item.Vertical,
			item.UnifiedStatus,
			item.CustomerName,
			item.CustomerPhone,
			merchantOrPickup,
			item.Dropoff,
			item.DriverName,
			fmt.Sprintf("%.2f", float64(item.Amount)/100.0),
			item.Currency,
			item.PaymentMethod,
			item.PaymentStatus,
			item.CountryCode,
			item.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		_ = writer.Write(record)
	}
}
