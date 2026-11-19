package platform

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/kazi/delivery-platform/internal/shared/response"
)

const bookingsUnionSQL = `
	SELECT 'food' AS kind, o.id AS id, o.order_number AS ref, o.status AS status, o.total_amount AS amount,
	       COALESCE(m.business_name, '') AS pickup, COALESCE(o.delivery_address, '') AS dropoff,
	       o.user_id AS customer_id, o.driver_id AS driver_id, o.created_at AS created_at
	FROM orders o LEFT JOIN merchants m ON m.id = o.merchant_id
	UNION ALL
	SELECT 'ride', rt.id, UPPER(LEFT(rt.id::text, 8)), rt.status, rt.total_fare,
	       COALESCE(rt.pickup_address, ''), COALESCE(rt.dropoff_address, ''),
	       rt.rider_id, rt.driver_id, rt.created_at
	FROM ride_trips rt
	UNION ALL
	SELECT 'parcel', p.id, p.tracking_code, p.status, p.delivery_fee,
	       COALESCE(p.pickup_address, ''), COALESCE(p.dropoff_address, ''),
	       p.user_id, p.driver_id, p.created_at
	FROM parcel_orders p`

// GetAdminBookings is the unified "all bookings" feed: food/grocery orders, rides and
// parcels in one filterable, paginated list (amounts in paisa). The three verticals stay
// separate tables; this only presents them together for the super admin.
//
//	GET /admin/bookings?type=all|food|ride|parcel&status=&assigned=yes|no&q=&limit=&offset=
func (h *Handler) GetAdminBookings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()

	kind := strings.ToLower(strings.TrimSpace(q.Get("type")))
	if kind != "food" && kind != "ride" && kind != "parcel" {
		kind = "all"
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	if offset < 0 {
		offset = 0
	}

	where := []string{"1=1"}
	args := []interface{}{}
	if kind != "all" {
		where = append(where, "b.kind = ?")
		args = append(args, kind)
	}
	if st := strings.ToLower(strings.TrimSpace(q.Get("status"))); st != "" {
		where = append(where, "LOWER(b.status) = ?")
		args = append(args, st)
	}
	switch strings.ToLower(q.Get("assigned")) {
	case "no":
		where = append(where, "b.driver_id IS NULL AND b.status NOT IN ('delivered','completed','cancelled','refunded')")
	case "yes":
		where = append(where, "b.driver_id IS NOT NULL")
	}
	if term := strings.TrimSpace(q.Get("q")); term != "" {
		like := "%" + term + "%"
		where = append(where, "(b.ref ILIKE ? OR cu.full_name ILIKE ? OR cu.phone ILIKE ?)")
		args = append(args, like, like, like)
	}
	whereSQL := strings.Join(where, " AND ")

	var items []map[string]interface{}
	listArgs := append(append([]interface{}{}, args...), limit, offset)
	if err := h.db.WithContext(ctx).Raw(`
		SELECT b.kind, b.id, b.ref, b.status, b.amount, b.pickup, b.dropoff, b.created_at,
		       b.customer_id, COALESCE(cu.full_name, '') AS customer_name, COALESCE(cu.phone, '') AS customer_phone,
		       b.driver_id, COALESCE(du.full_name, '') AS driver_name, COALESCE(du.phone, '') AS driver_phone
		FROM (`+bookingsUnionSQL+`) b
		LEFT JOIN users cu ON cu.id = b.customer_id
		LEFT JOIN drivers d ON d.id = b.driver_id
		LEFT JOIN users du ON du.id = d.user_id
		WHERE `+whereSQL+`
		ORDER BY b.created_at DESC
		LIMIT ? OFFSET ?`, listArgs...).Scan(&items).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load bookings")
		return
	}
	if items == nil {
		items = []map[string]interface{}{}
	}

	var total int64
	_ = h.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FROM (`+bookingsUnionSQL+`) b
		LEFT JOIN users cu ON cu.id = b.customer_id
		WHERE `+whereSQL, args...).Scan(&total).Error

	// Headline counters (independent of the active filters): totals per vertical and
	// bookings still waiting for a rider.
	var counts struct {
		Food       int64 `json:"food"`
		Ride       int64 `json:"ride"`
		Parcel     int64 `json:"parcel"`
		Unassigned int64 `json:"unassigned"`
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) FILTER (WHERE kind = 'food') AS food,
		       COUNT(*) FILTER (WHERE kind = 'ride') AS ride,
		       COUNT(*) FILTER (WHERE kind = 'parcel') AS parcel,
		       COUNT(*) FILTER (WHERE driver_id IS NULL AND status NOT IN ('delivered','completed','cancelled','refunded')) AS unassigned
		FROM (`+bookingsUnionSQL+`) b
		WHERE b.created_at > now() - interval '30 days'`).Scan(&counts).Error

	response.Success(w, http.StatusOK, "Bookings", map[string]interface{}{
		"items":  items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
		"counts": counts,
	})
}
