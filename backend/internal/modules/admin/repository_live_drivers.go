package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/logistics"
)

type liveDriverZoneRow struct {
	DriverID  uuid.UUID `gorm:"column:driver_id"`
	ZoneID    uuid.UUID `gorm:"column:zone_id"`
	ZoneName  string    `gorm:"column:zone_name"`
	CityName  string    `gorm:"column:city_name"`
	IsPrimary bool      `gorm:"column:is_primary"`
}

type liveDriverWaypointRow struct {
	DriverID      uuid.UUID  `gorm:"column:driver_id"`
	ID            uuid.UUID  `gorm:"column:id"`
	ZoneID        *uuid.UUID `gorm:"column:zone_id"`
	Label         string     `gorm:"column:label"`
	Note          string     `gorm:"column:note"`
	Lat           float64    `gorm:"column:lat"`
	Lng           float64    `gorm:"column:lng"`
	SequenceOrder int        `gorm:"column:sequence_order"`
	Status        string     `gorm:"column:status"`
}

type liveDriverJobRow struct {
	DriverID        uuid.UUID  `gorm:"column:driver_id"`
	ID              uuid.UUID  `gorm:"column:id"`
	Kind            string     `gorm:"column:kind"`
	Ref             string     `gorm:"column:ref"`
	Status          string     `gorm:"column:status"`
	RouteSequence   int        `gorm:"column:route_sequence"`
	MerchantID      *uuid.UUID `gorm:"column:merchant_id"`
	MerchantName    string     `gorm:"column:merchant_name"`
	BusinessType    string     `gorm:"column:business_type"`
	PickupLabel     string     `gorm:"column:pickup_label"`
	PickupAddress   string     `gorm:"column:pickup_address"`
	CustomerName    string     `gorm:"column:customer_name"`
	CustomerPhone   string     `gorm:"column:customer_phone"`
	DropoffLabel    string     `gorm:"column:dropoff_label"`
	DropoffAddress  string     `gorm:"column:dropoff_address"`
	PickupLat       *float64   `gorm:"column:pickup_lat"`
	PickupLng       *float64   `gorm:"column:pickup_lng"`
	DropoffLat      *float64   `gorm:"column:dropoff_lat"`
	DropoffLng      *float64   `gorm:"column:dropoff_lng"`
	TotalAmount     int64      `gorm:"column:total_amount"`
	Currency        string     `gorm:"column:currency"`
	PaymentMethod   string     `gorm:"column:payment_method"`
	PaymentStatus   string     `gorm:"column:payment_status"`
	ParcelCategory  string     `gorm:"column:parcel_category"`
	ParcelNotes     string     `gorm:"column:parcel_notes"`
	ParcelWeightKg  float64    `gorm:"column:parcel_weight_kg"`
	ParcelIsFragile bool       `gorm:"column:parcel_is_fragile"`
	Href            string     `gorm:"column:href"`
}

type liveOrderItemRow struct {
	OrderID       uuid.UUID `gorm:"column:order_id"`
	Name          string    `gorm:"column:name"`
	Quantity      int       `gorm:"column:quantity"`
	VariantOrUnit string    `gorm:"column:variant_or_unit"`
}

func normalizeLiveJobType(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "parcel":
		return "parcel"
	case "ride":
		return "ride"
	default:
		return "delivery"
	}
}

func normalizeLiveJobVertical(kind, businessType string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "parcel":
		return "parcel"
	case "ride":
		return "ride"
	}
	switch strings.ToLower(strings.TrimSpace(businessType)) {
	case "grocery", "grocery_mart", "mart", "supermarket", "superstore", "convenience", "fresh_market":
		return "grocery_mart"
	case "pharmacy", "medicine", "drugstore", "medical", "health":
		return "pharmacy"
	case "retail", "ecommerce", "shop", "fashion", "electronics", "general", "department_store", "hardware", "stationery":
		return "retail"
	default:
		return "food"
	}
}

func aggregateLiveOrderItems(rows []liveOrderItemRow) (map[uuid.UUID][]LiveJobItem, map[uuid.UUID]int) {
	itemsByOrder := make(map[uuid.UUID][]LiveJobItem)
	countByOrder := make(map[uuid.UUID]int)
	for _, row := range rows {
		qty := row.Quantity
		if qty <= 0 {
			qty = 1
		}
		name := strings.TrimSpace(row.Name)
		if name == "" {
			name = "Item"
		}
		itemsByOrder[row.OrderID] = append(itemsByOrder[row.OrderID], LiveJobItem{
			Name:          name,
			Quantity:      qty,
			VariantOrUnit: strings.TrimSpace(row.VariantOrUnit),
		})
		countByOrder[row.OrderID] += qty
	}
	return itemsByOrder, countByOrder
}

func synthesizeParcelCargoItem(category, notes string, weightKg float64, isFragile bool) []LiveJobItem {
	cat, desc := strings.TrimSpace(category), strings.TrimSpace(notes)
	label := "Parcel"
	if cat != "" {
		label = strings.ToUpper(cat[:1]) + strings.ToLower(cat[1:]) + " parcel"
	}
	if desc != "" {
		if len(desc) > 60 {
			desc = desc[:60] + "..."
		}
		label = fmt.Sprintf("%s — %s", label, desc)
	}
	var parts []string
	if weightKg > 0 {
		parts = append(parts, fmt.Sprintf("%.1f kg", weightKg))
	}
	if isFragile {
		parts = append(parts, "Fragile")
	}
	return []LiveJobItem{{Name: label, Quantity: 1, VariantOrUnit: strings.Join(parts, " · ")}}
}

const liveDriverActiveJobsSQL = `
	SELECT o.driver_id, o.id, 'order' AS kind,
		COALESCE(NULLIF(o.order_number, ''), 'ORD-' || UPPER(LEFT(o.id::text, 6))) AS ref,
		o.status, COALESCE(o.route_sequence, 0) AS route_sequence,
		o.merchant_id, COALESCE(NULLIF(m.business_name, ''), '') AS merchant_name,
		COALESCE(m.business_type, '') AS business_type,
		COALESCE(NULLIF(m.business_name, ''), 'Store') AS pickup_label,
		COALESCE(NULLIF(m.full_address, ''), NULLIF(m.business_name, ''), '') AS pickup_address,
		COALESCE(NULLIF(o.customer_name_override, ''), NULLIF(cu.full_name, ''), '') AS customer_name,
		COALESCE(NULLIF(o.customer_phone_override, ''), NULLIF(cu.phone, ''), '') AS customer_phone,
		COALESCE(NULLIF(o.delivery_address, ''), NULLIF(cu.full_name, ''), 'Customer') AS dropoff_label,
		COALESCE(NULLIF(o.delivery_address, ''), '') AS dropoff_address,
		CASE WHEN m.location IS NOT NULL THEN ST_Y(m.location::geometry) END AS pickup_lat,
		CASE WHEN m.location IS NOT NULL THEN ST_X(m.location::geometry) END AS pickup_lng,
		COALESCE(o.delivery_lat, CASE WHEN o.delivery_location IS NOT NULL THEN ST_Y(o.delivery_location::geometry) END) AS dropoff_lat,
		COALESCE(o.delivery_lng, CASE WHEN o.delivery_location IS NOT NULL THEN ST_X(o.delivery_location::geometry) END) AS dropoff_lng,
		COALESCE(o.total_amount, 0)::bigint AS total_amount,
		COALESCE(NULLIF(o.currency, ''), NULLIF(m_country.currency_code, ''), '') AS currency,
		COALESCE(o.payment_method, '') AS payment_method, COALESCE(o.payment_status, '') AS payment_status,
		'' AS parcel_category, '' AS parcel_notes, 0::float8 AS parcel_weight_kg, false AS parcel_is_fragile,
		'/admin/orders/' || o.id::text AS href, o.created_at
	FROM orders o
	LEFT JOIN merchants m ON m.id = o.merchant_id
	LEFT JOIN countries m_country ON m_country.id = COALESCE(o.country_id, m.country_id)
	LEFT JOIN users cu ON cu.id = o.user_id
	WHERE o.driver_id IN ? AND o.status NOT IN ('delivered','cancelled','refunded')

	UNION ALL

	SELECT rt.driver_id, rt.id, 'ride' AS kind,
		'RID-' || UPPER(LEFT(rt.id::text, 6)) AS ref, rt.status, 0 AS route_sequence,
		NULL::uuid AS merchant_id, '' AS merchant_name, 'ride' AS business_type,
		COALESCE(NULLIF(rt.pickup_address, ''), 'Pickup') AS pickup_label,
		COALESCE(NULLIF(rt.pickup_address, ''), '') AS pickup_address,
		COALESCE(NULLIF(ru.full_name, ''), '') AS customer_name,
		COALESCE(NULLIF(ru.phone, ''), '') AS customer_phone,
		COALESCE(NULLIF(rt.dropoff_address, ''), 'Dropoff') AS dropoff_label,
		COALESCE(NULLIF(rt.dropoff_address, ''), '') AS dropoff_address,
		CASE WHEN rt.pickup_location IS NOT NULL THEN ST_Y(rt.pickup_location::geometry) END AS pickup_lat,
		CASE WHEN rt.pickup_location IS NOT NULL THEN ST_X(rt.pickup_location::geometry) END AS pickup_lng,
		CASE WHEN rt.dropoff_location IS NOT NULL THEN ST_Y(rt.dropoff_location::geometry) END AS dropoff_lat,
		CASE WHEN rt.dropoff_location IS NOT NULL THEN ST_X(rt.dropoff_location::geometry) END AS dropoff_lng,
		COALESCE(rt.total_fare, 0)::bigint AS total_amount,
		COALESCE(NULLIF(rt.currency, ''), NULLIF(rdc.currency_code, ''), '') AS currency,
		COALESCE(rt.payment_method, '') AS payment_method, '' AS payment_status,
		'' AS parcel_category, '' AS parcel_notes, 0::float8 AS parcel_weight_kg, false AS parcel_is_fragile,
		'/admin/dispatch' || chr(63) || 'search=' || rt.id::text AS href, rt.created_at
	FROM ride_trips rt
	LEFT JOIN users ru ON ru.id = rt.rider_id
	LEFT JOIN drivers rd ON rd.id = rt.driver_id
	LEFT JOIN countries rdc ON rdc.id = rd.country_id
	WHERE rt.driver_id IN ? AND rt.status NOT IN ('completed','cancelled')

	UNION ALL

	SELECT p.driver_id, p.id, 'parcel' AS kind,
		COALESCE(NULLIF(p.tracking_code, ''), 'PRC-' || UPPER(LEFT(p.id::text, 6))) AS ref,
		p.status, 0 AS route_sequence, p.merchant_id,
		COALESCE(NULLIF(pm.business_name, ''), NULLIF(p.sender_name, ''), '') AS merchant_name,
		'parcel' AS business_type,
		COALESCE(NULLIF(p.pickup_address, ''), NULLIF(p.sender_name, ''), 'Pickup') AS pickup_label,
		COALESCE(NULLIF(p.pickup_address, ''), '') AS pickup_address,
		COALESCE(NULLIF(p.receiver_name, ''), '') AS customer_name,
		COALESCE(NULLIF(p.receiver_phone, ''), '') AS customer_phone,
		COALESCE(NULLIF(p.dropoff_address, ''), NULLIF(p.receiver_name, ''), 'Dropoff') AS dropoff_label,
		COALESCE(NULLIF(p.dropoff_address, ''), '') AS dropoff_address,
		p.pickup_lat::float8 AS pickup_lat, p.pickup_lng::float8 AS pickup_lng,
		p.dropoff_lat::float8 AS dropoff_lat, p.dropoff_lng::float8 AS dropoff_lng,
		COALESCE(NULLIF(p.cod_amount, 0), p.delivery_fee, 0)::bigint AS total_amount,
		COALESCE(NULLIF(pmc.currency_code, ''), NULLIF(pdc.currency_code, ''), '') AS currency,
		COALESCE(p.payment_method, '') AS payment_method, '' AS payment_status,
		COALESCE(p.parcel_category, '') AS parcel_category, COALESCE(p.notes, '') AS parcel_notes,
		COALESCE(p.weight_kg, 0)::float8 AS parcel_weight_kg, COALESCE(p.is_fragile, false) AS parcel_is_fragile,
		'/admin/dispatch' || chr(63) || 'search=' || COALESCE(NULLIF(p.tracking_code, ''), p.id::text) AS href, p.created_at
	FROM parcel_orders p
	LEFT JOIN merchants pm ON pm.id = p.merchant_id
	LEFT JOIN countries pmc ON pmc.id = pm.country_id
	LEFT JOIN drivers pd ON pd.id = p.driver_id
	LEFT JOIN countries pdc ON pdc.id = pd.country_id
	WHERE p.driver_id IN ? AND p.status NOT IN ('delivered','cancelled')

	ORDER BY route_sequence ASC, created_at ASC`

func (r *adminRepo) GetLiveDrivers(ctx context.Context) ([]LiveDriverItem, error) {
	var drivers []models.Driver
	if err := r.db.WithContext(ctx).Preload("User").Preload("City").Preload("Zone").Where("deleted_at IS NULL").Find(&drivers).Error; err != nil {
		return nil, err
	}

	var returningIDs []uuid.UUID
	logAdminErr("returning drivers", r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT driver_id FROM driver_return_assignments WHERE status IN ('assigned','en_route')
	`).Scan(&returningIDs).Error)
	returningMap := make(map[uuid.UUID]bool, len(returningIDs))
	for _, id := range returningIDs {
		returningMap[id] = true
	}

	zonesByDriver := make(map[uuid.UUID][]DriverZoneRef)
	waypointsByDriver := make(map[uuid.UUID][]DriverWaypointRef)
	jobsByDriver := make(map[uuid.UUID][]LiveDriverActiveJob)

	if len(drivers) > 0 {
		driverIDs := make([]uuid.UUID, 0, len(drivers))
		for _, d := range drivers {
			driverIDs = append(driverIDs, d.ID)
		}

		// Batched working zones lookup across all drivers (zero N+1)
		var zoneRows []liveDriverZoneRow
		logAdminErr("fleet working zones", r.db.WithContext(ctx).Raw(`
			SELECT dz.driver_id, z.id AS zone_id, z.name AS zone_name,
			       COALESCE(c.name, '') AS city_name, COALESCE(dz.is_primary, false) AS is_primary
			FROM driver_zones dz
			JOIN zones z ON z.id = dz.zone_id
			LEFT JOIN cities c ON c.id = z.city_id
			WHERE dz.driver_id IN ?
			ORDER BY dz.is_primary DESC, z.name ASC
		`, driverIDs).Scan(&zoneRows).Error)
		for _, zr := range zoneRows {
			zonesByDriver[zr.DriverID] = append(zonesByDriver[zr.DriverID], DriverZoneRef{
				ID: zr.ZoneID, Name: zr.ZoneName, City: zr.CityName, IsPrimary: zr.IsPrimary,
			})
		}

		// Batched planned waypoints lookup across all drivers (zero N+1)
		var waypointRows []liveDriverWaypointRow
		logAdminErr("fleet planned waypoints", r.db.WithContext(ctx).Raw(`
			SELECT driver_id, id, zone_id, label, COALESCE(note, '') AS note,
			       lat, lng, sequence_order, status
			FROM driver_route_waypoints
			WHERE driver_id IN ? AND status = 'pending'
			ORDER BY sequence_order ASC, created_at ASC
		`, driverIDs).Scan(&waypointRows).Error)
		for _, wp := range waypointRows {
			waypointsByDriver[wp.DriverID] = append(waypointsByDriver[wp.DriverID], DriverWaypointRef{
				ID: wp.ID, ZoneID: wp.ZoneID, Label: wp.Label, Note: wp.Note,
				Lat: wp.Lat, Lng: wp.Lng, SequenceOrder: wp.SequenceOrder, Status: wp.Status,
			})
		}

		var jobRows []liveDriverJobRow
		logAdminErr("fleet active jobs", r.db.WithContext(ctx).Raw(liveDriverActiveJobsSQL, driverIDs, driverIDs, driverIDs).Scan(&jobRows).Error)

		activeOrderIDs := make([]uuid.UUID, 0, len(jobRows))
		for _, j := range jobRows {
			if j.Kind == "order" {
				activeOrderIDs = append(activeOrderIDs, j.ID)
			}
		}
		itemsByOrder := make(map[uuid.UUID][]LiveJobItem)
		countByOrder := make(map[uuid.UUID]int)
		if len(activeOrderIDs) > 0 {
			var itemRows []liveOrderItemRow
			logAdminErr("fleet active order items", r.db.WithContext(ctx).Raw(`
				SELECT oi.order_id,
				       COALESCE(NULLIF(oi.product_name, ''), NULLIF(oi.short_name, ''), 'Item') AS name,
				       GREATEST(COALESCE(oi.quantity, 1), 1)::int AS quantity,
				       COALESCE(NULLIF(oi.variant_name, ''), NULLIF(p.unit, ''), '') AS variant_or_unit
				FROM order_items oi
				LEFT JOIN products p ON p.id = oi.product_id
				WHERE oi.order_id IN ?
				ORDER BY oi.created_at ASC, oi.id ASC
			`, activeOrderIDs).Scan(&itemRows).Error)
			itemsByOrder, countByOrder = aggregateLiveOrderItems(itemRows)
		}

		for _, j := range jobRows {
			items, itemCount := []LiveJobItem{}, 0
			if j.Kind == "order" && len(itemsByOrder[j.ID]) > 0 {
				items, itemCount = itemsByOrder[j.ID], countByOrder[j.ID]
			} else if j.Kind == "parcel" {
				items = synthesizeParcelCargoItem(j.ParcelCategory, j.ParcelNotes, j.ParcelWeightKg, j.ParcelIsFragile)
				itemCount = len(items)
			}
			jobsByDriver[j.DriverID] = append(jobsByDriver[j.DriverID], LiveDriverActiveJob{
				ID: j.ID, Kind: j.Kind, JobType: normalizeLiveJobType(j.Kind),
				Vertical: normalizeLiveJobVertical(j.Kind, j.BusinessType),
				Ref: j.Ref, OrderNumber: j.Ref, Status: j.Status, RouteSequence: j.RouteSequence,
				MerchantID: j.MerchantID, MerchantName: j.MerchantName,
				PickupLabel: j.PickupLabel, PickupAddress: j.PickupAddress,
				CustomerName: j.CustomerName, CustomerPhone: j.CustomerPhone,
				DropoffLabel: j.DropoffLabel, DropoffAddress: j.DropoffAddress,
				PickupLat: j.PickupLat, PickupLng: j.PickupLng, DropoffLat: j.DropoffLat, DropoffLng: j.DropoffLng,
				TotalAmount: j.TotalAmount, Currency: j.Currency,
				PaymentMethod: j.PaymentMethod, PaymentStatus: j.PaymentStatus,
				ItemCount: itemCount, Items: items, Href: j.Href,
			})
		}
	}

	out := make([]LiveDriverItem, 0, len(drivers))
	for _, d := range drivers {
		activeJobs := jobsByDriver[d.ID]
		if activeJobs == nil {
			activeJobs = []LiveDriverActiveJob{}
		}
		workingZones := zonesByDriver[d.ID]
		if len(workingZones) == 0 {
			if d.ZoneID != nil && d.Zone != nil {
				cityName := ""
				if d.City != nil {
					cityName = d.City.Name
				}
				workingZones = []DriverZoneRef{{ID: *d.ZoneID, Name: d.Zone.Name, City: cityName, IsPrimary: true}}
			} else {
				workingZones = []DriverZoneRef{}
			}
		}
		plannedWaypoints := waypointsByDriver[d.ID]
		if plannedWaypoints == nil {
			plannedWaypoints = []DriverWaypointRef{}
		}
		activeTotal := len(activeJobs)
		maxCap := d.MaxConcurrentOrders
		if maxCap <= 0 {
			maxCap = 3
		}
		if d.FleetType == "" {
			d.FleetType = logistics.FleetTypeKaziSystem
		}
		if d.MaxWeightKg <= 0 {
			vt := ""
			if d.VehicleType != nil {
				vt = *d.VehicleType
			}
			d.MaxWeightKg = logistics.DefaultMaxWeightKgForVehicle(vt)
		}
		isReturning := returningMap[d.ID] || (d.HomeZoneID != nil && d.CurrentDropoffZoneID != nil && *d.HomeZoneID != *d.CurrentDropoffZoneID)
		out = append(out, LiveDriverItem{
			Driver: d, AvatarURL: resolveLiveDriverAvatarURL(d), WorkingZones: workingZones,
			PlannedWaypoints: plannedWaypoints,
			ActiveTotal: activeTotal, MaxCapacity: maxCap,
			LiveStatus: logistics.ComputeLiveStatus(d.Status, activeTotal),
			IsReturningHome: isReturning, ActiveJobs: activeJobs,
		})
	}
	return out, nil
}

func resolveLiveDriverAvatarURL(d models.Driver) string {
	if d.User != nil && d.User.AvatarURL != nil && strings.TrimSpace(*d.User.AvatarURL) != "" {
		return strings.TrimSpace(*d.User.AvatarURL)
	}
	if len(d.Documents) > 0 {
		var doc struct {
			SelfieURL string `json:"selfie_url"`
		}
		if err := json.Unmarshal(d.Documents, &doc); err == nil && strings.TrimSpace(doc.SelfieURL) != "" {
			return strings.TrimSpace(doc.SelfieURL)
		}
	}
	return ""
}
