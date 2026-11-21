package importexport

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Hard caps so one request can never walk a whole table.
const (
	maxCSVRows  = 200_000
	maxXLSXRows = 50_000
)

// scope says whose data a request may touch. For merchants MerchantID always comes from the
// authenticated user's merchant row, never from the request.
type scope struct {
	Admin      bool
	MerchantID uuid.UUID
}

// exportFilter is the validated filter set for one export.
type exportFilter struct {
	From            time.Time
	To              time.Time // exclusive
	Status          string
	MerchantID      uuid.UUID // admin only
	IncludeArchived bool      // admin only
}

// querySpec describes one export as pieces of SQL, so the same pieces build both the
// streaming query and the row-count query.
type querySpec struct {
	Select      string
	From        string
	Base        string // fixed predicates, always applied
	MerchantCol string
	DateCol     string
	StatusCol   string
	ArchiveCol  string
	GroupBy     string
	OrderBy     string
}

// DatasetInfo is what the UI lists for a role.
type DatasetInfo struct {
	Key      string `json:"key"`
	TitleEn  string `json:"title_en"`
	TitleBn  string `json:"title_bn"`
	HasDates bool   `json:"has_dates"`
	HasState bool   `json:"has_status"`
	HasShop  bool   `json:"has_merchant"`
	Archive  bool   `json:"has_archive"`
}

type exportDataset struct {
	key, titleEn, titleBn string
	admin, merchant       bool
}

var exportDatasets = []exportDataset{
	{"orders", "Orders", "অর্ডার", true, true},
	{"customers", "Customers", "কাস্টমার", true, true},
	{"products", "Products", "পণ্য", true, true},
	{"categories", "Categories", "ক্যাটাগরি", true, true},
	{"payouts", "Payouts", "পেআউট", true, true},
	{"merchants", "Merchants", "মার্চেন্ট", true, false},
	{"riders", "Riders", "রাইডার", true, false},
	{"coupons", "Coupons", "কুপন", true, false},
	{"wallet", "Wallet transactions", "ওয়ালেট লেনদেন", true, false},
	{"rides", "Ride trips", "রাইড ট্রিপ", true, false},
	{"parcels", "Parcel orders", "পার্সেল অর্ডার", true, false},
}

func findExportDataset(key string, admin bool) (exportDataset, bool) {
	for _, d := range exportDatasets {
		if d.key == key && ((admin && d.admin) || (!admin && d.merchant)) {
			return d, true
		}
	}
	return exportDataset{}, false
}

// listExportDatasets returns the datasets a role may export.
func listExportDatasets(admin bool) []DatasetInfo {
	out := make([]DatasetInfo, 0, len(exportDatasets))
	for _, d := range exportDatasets {
		if (admin && !d.admin) || (!admin && !d.merchant) {
			continue
		}
		spec, _ := datasetSpec(d.key, admin)
		out = append(out, DatasetInfo{
			Key: d.key, TitleEn: d.titleEn, TitleBn: d.titleBn,
			HasDates: spec.DateCol != "", HasState: spec.StatusCol != "",
			HasShop: admin && spec.MerchantCol != "", Archive: admin && spec.ArchiveCol != "",
		})
	}
	return out
}

const moneyOf = "(%s/100.0)::float8"

func money(col string) string { return fmt.Sprintf(moneyOf, "COALESCE("+col+",0)") }

// datasetSpec returns the SQL pieces for a dataset. Column aliases double as CSV headers; the
// products and categories headers match the import template so an export can be edited and
// imported back.
func datasetSpec(key string, admin bool) (querySpec, bool) {
	switch key {
	case "orders":
		sel := []string{"o.order_number", "o.status", "o.order_type", "o.payment_status", "o.payment_method"}
		if admin {
			sel = append(sel, "COALESCE(u.full_name,'') AS customer_name", "COALESCE(u.phone,'') AS customer_phone",
				"COALESCE(m.business_name,'') AS merchant")
		} else {
			sel = append(sel, "COALESCE(u.full_name,'') AS customer_name")
		}
		sel = append(sel,
			money("o.subtotal")+" AS subtotal_bdt", money("o.delivery_fee")+" AS delivery_fee_bdt",
			money("o.discount_amount")+" AS discount_bdt", money("o.total_amount")+" AS total_bdt",
			"COALESCE(o.promo_code,'') AS promo_code", "COALESCE(o.delivery_address,'') AS delivery_address",
			"o.created_at", "o.delivered_at", "COALESCE(o.cancel_reason,'') AS cancel_reason")
		return querySpec{
			Select: strings.Join(sel, ", "),
			From:   "orders o LEFT JOIN users u ON u.id = o.user_id LEFT JOIN merchants m ON m.id = o.merchant_id",
			Base:   "1=1", MerchantCol: "o.merchant_id", DateCol: "o.created_at", StatusCol: "o.status",
			ArchiveCol: "o.archived_at", OrderBy: "o.created_at DESC, o.id",
		}, true

	case "customers":
		if admin {
			return querySpec{
				Select: "COALESCE(u.full_name,'') AS full_name, COALESCE(u.phone,'') AS phone, COALESCE(u.email,'') AS email, " +
					"u.status, u.created_at, (SELECT COUNT(*) FROM orders o WHERE o.user_id = u.id)::bigint AS orders_count",
				From: "users u", Base: "u.role = 'customer' AND u.deleted_at IS NULL",
				DateCol: "u.created_at", StatusCol: "u.status", OrderBy: "u.created_at DESC, u.id",
			}, true
		}
		return querySpec{
			Select: "COALESCE(u.full_name,'') AS customer_name, COUNT(*)::bigint AS orders_count, " +
				money("SUM(o.total_amount)") + " AS total_spent_bdt, MAX(o.created_at) AS last_order_at",
			From: "orders o JOIN users u ON u.id = o.user_id", Base: "1=1", MerchantCol: "o.merchant_id",
			DateCol: "o.created_at", ArchiveCol: "o.archived_at", GroupBy: "u.id, u.full_name",
			OrderBy: "MAX(o.created_at) DESC, u.id",
		}, true

	case "products":
		sel := []string{}
		if admin {
			sel = append(sel, "COALESCE(m.business_name,'') AS merchant")
		}
		sel = append(sel,
			"COALESCE(p.sku,'') AS sku", "p.name", "COALESCE(p.name_bn,'') AS name_bn", "COALESCE(c.name,'') AS category",
			money("p.price")+" AS price", money("p.compare_at_price")+" AS compare_at_price",
			"p.stock_quantity AS stock", "COALESCE(p.unit,'') AS unit", "COALESCE(p.description,'') AS description",
			"COALESCE(p.is_available,true) AS is_available", "COALESCE(p.image_urls[1],'') AS image_url",
			"p.status", "p.created_at")
		return querySpec{
			Select: strings.Join(sel, ", "),
			From: "products p LEFT JOIN product_categories c ON c.id = p.category_id " +
				"LEFT JOIN merchants m ON m.id = p.merchant_id",
			Base: "p.deleted_at IS NULL", MerchantCol: "p.merchant_id", DateCol: "p.created_at", StatusCol: "p.status",
			OrderBy: "p.created_at DESC, p.id",
		}, true

	case "categories":
		sel := []string{}
		if admin {
			sel = append(sel, "COALESCE(m.business_name,'') AS merchant")
		}
		sel = append(sel, "c.name", "COALESCE(c.name_bn,'') AS name_bn", "COALESCE(c.sort_order,0) AS sort_order",
			"COALESCE(c.is_active,true) AS is_active",
			"(SELECT COUNT(*) FROM products p WHERE p.category_id = c.id AND p.deleted_at IS NULL)::bigint AS product_count")
		return querySpec{
			Select: strings.Join(sel, ", "),
			From:   "product_categories c LEFT JOIN merchants m ON m.id = c.merchant_id",
			Base:   "1=1", MerchantCol: "c.merchant_id", OrderBy: "c.merchant_id, c.sort_order, c.name, c.id",
		}, true

	case "payouts":
		sel := []string{}
		if admin {
			sel = append(sel, "COALESCE(m.business_name,'') AS merchant")
		}
		sel = append(sel, money("mp.amount")+" AS amount_bdt", money("mp.fee")+" AS fee_bdt",
			money("mp.net_amount")+" AS net_amount_bdt", "COALESCE(mp.method,'') AS method", "mp.status",
			"mp.period_start", "mp.period_end", "mp.settled_at", "mp.created_at")
		return querySpec{
			Select: strings.Join(sel, ", "),
			From:   "merchant_payouts mp LEFT JOIN merchants m ON m.id = mp.merchant_id",
			Base:   "1=1", MerchantCol: "mp.merchant_id", DateCol: "mp.created_at", StatusCol: "mp.status",
			OrderBy: "mp.created_at DESC, mp.id",
		}, true
	}
	if !admin {
		return querySpec{}, false
	}
	return adminOnlySpec(key)
}

// adminOnlySpec holds the datasets merchants can never export.
func adminOnlySpec(key string) (querySpec, bool) {
	switch key {
	case "merchants":
		return querySpec{
			Select: "m.business_name, m.slug, COALESCE(m.business_type,'') AS business_type, m.status, " +
				"COALESCE(m.is_verified,false) AS is_verified, COALESCE(m.phone,'') AS phone, COALESCE(m.email,'') AS email, " +
				"COALESCE(m.full_address,'') AS address, COALESCE(m.commission_rate,0)::float8 AS commission_rate, " +
				"COALESCE(m.rating_avg,0)::float8 AS rating_avg, COALESCE(m.rating_count,0) AS rating_count, m.created_at",
			From: "merchants m", Base: "m.deleted_at IS NULL", DateCol: "m.created_at", StatusCol: "m.status",
			OrderBy: "m.created_at DESC, m.id",
		}, true
	case "riders":
		return querySpec{
			Select: "COALESCE(u.full_name,'') AS full_name, COALESCE(u.phone,'') AS phone, COALESCE(d.vehicle_type,'') AS vehicle_type, " +
				"COALESCE(d.vehicle_number,'') AS vehicle_number, d.status, COALESCE(d.is_verified,false) AS is_verified, " +
				"COALESCE(d.rating_avg,0)::float8 AS rating_avg, COALESCE(d.total_deliveries,0) AS total_deliveries, " +
				money("d.total_earnings") + " AS total_earnings_bdt, d.created_at",
			From: "drivers d JOIN users u ON u.id = d.user_id", Base: "d.deleted_at IS NULL",
			DateCol: "d.created_at", StatusCol: "d.status", OrderBy: "d.created_at DESC, d.id",
		}, true
	case "coupons":
		return querySpec{
			Select: "c.code, c.title, COALESCE(c.title_bn,'') AS title_bn, COALESCE(c.description,'') AS description, c.type, " +
				money("c.value") + " AS value, " + money("c.max_discount") + " AS max_discount, " +
				money("c.min_order_amount") + " AS min_order_amount, c.max_uses_total, c.max_uses_per_user, " +
				"COALESCE(c.used_count,0) AS used_count, COALESCE(c.applicable_to,'all') AS applicable_to, " +
				"c.starts_at, c.expires_at, COALESCE(c.is_active,true) AS is_active",
			From: "coupons c", Base: "1=1", DateCol: "c.created_at", OrderBy: "c.created_at DESC, c.id",
		}, true
	case "wallet":
		return querySpec{
			Select: "wt.created_at, COALESCE(u.full_name,'') AS full_name, COALESCE(u.phone,'') AS phone, wt.type, " +
				money("wt.amount") + " AS amount_bdt, " + money("wt.balance_after") + " AS balance_after_bdt, " +
				"COALESCE(wt.reference_type,'') AS reference_type, COALESCE(wt.description,'') AS description",
			From: "wallet_transactions wt JOIN wallets w ON w.id = wt.wallet_id JOIN users u ON u.id = w.user_id",
			Base: "1=1", DateCol: "wt.created_at", StatusCol: "wt.type", OrderBy: "wt.created_at DESC, wt.id",
		}, true
	case "rides":
		return querySpec{
			Select: "t.created_at, t.status, COALESCE(t.vehicle_type,'') AS vehicle_type, COALESCE(u.full_name,'') AS rider_name, " +
				"COALESCE(t.pickup_address,'') AS pickup_address, COALESCE(t.dropoff_address,'') AS dropoff_address, " +
				"COALESCE(t.distance_meters,0) AS distance_meters, " + money("t.total_fare") + " AS total_fare_bdt, " +
				"COALESCE(t.payment_method,'') AS payment_method, t.completed_at, t.cancelled_at, COALESCE(t.cancel_reason,'') AS cancel_reason",
			From: "ride_trips t LEFT JOIN users u ON u.id = t.rider_id", Base: "1=1",
			DateCol: "t.created_at", StatusCol: "t.status", ArchiveCol: "t.archived_at", OrderBy: "t.created_at DESC, t.id",
		}, true
	case "parcels":
		return querySpec{
			Select: "po.tracking_code, po.status, COALESCE(po.sender_name,'') AS sender_name, COALESCE(po.receiver_name,'') AS receiver_name, " +
				"COALESCE(po.pickup_address,'') AS pickup_address, COALESCE(po.dropoff_address,'') AS dropoff_address, " +
				"COALESCE(po.parcel_category,'') AS parcel_category, COALESCE(po.weight_kg,0)::float8 AS weight_kg, " +
				money("po.delivery_fee") + " AS delivery_fee_bdt, " + money("po.cod_amount") + " AS cod_amount_bdt, " +
				"COALESCE(po.payment_method,'') AS payment_method, po.created_at, po.delivered_at",
			From: "parcel_orders po", Base: "1=1", MerchantCol: "po.merchant_id", DateCol: "po.created_at",
			StatusCol: "po.status", ArchiveCol: "po.archived_at", OrderBy: "po.created_at DESC, po.id",
		}, true
	}
	return querySpec{}, false
}

// build assembles the WHERE clause and its args for a scope and filter.
func (q querySpec) where(sc scope, f exportFilter) (string, []any) {
	conds := []string{q.Base}
	args := []any{}
	if q.MerchantCol != "" {
		switch {
		case !sc.Admin:
			conds = append(conds, q.MerchantCol+" = ?")
			args = append(args, sc.MerchantID)
		case f.MerchantID != uuid.Nil:
			conds = append(conds, q.MerchantCol+" = ?")
			args = append(args, f.MerchantID)
		}
	}
	if q.ArchiveCol != "" && !(sc.Admin && f.IncludeArchived) {
		conds = append(conds, q.ArchiveCol+" IS NULL")
	}
	if q.DateCol != "" {
		conds = append(conds, q.DateCol+" >= ? AND "+q.DateCol+" < ?")
		args = append(args, f.From, f.To)
	}
	if q.StatusCol != "" && f.Status != "" {
		conds = append(conds, q.StatusCol+" = ?")
		args = append(args, f.Status)
	}
	return strings.Join(conds, " AND "), args
}

// streamSQL is the full export query (rows streamed by the caller).
func (q querySpec) streamSQL(sc scope, f exportFilter) (string, []any) {
	w, args := q.where(sc, f)
	sql := "SELECT " + q.Select + " FROM " + q.From + " WHERE " + w
	if q.GroupBy != "" {
		sql += " GROUP BY " + q.GroupBy
	}
	return sql + " ORDER BY " + q.OrderBy, args
}

// countSQL counts matching rows, stopping at limit+1 so a huge table is never fully counted.
func (q querySpec) countSQL(sc scope, f exportFilter, limit int) (string, []any) {
	w, args := q.where(sc, f)
	inner := "SELECT 1 FROM " + q.From + " WHERE " + w
	if q.GroupBy != "" {
		inner += " GROUP BY " + q.GroupBy
	}
	return fmt.Sprintf("SELECT COUNT(*) FROM (%s LIMIT %d) x", inner, limit+1), args
}
