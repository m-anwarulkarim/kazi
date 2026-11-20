package admin

import (
	"context"
	"github.com/google/uuid"
	"strings"
	"time"
)

func (r *adminRepo) HasCourierConsignment(ctx context.Context, orderID uuid.UUID) bool {
	var n int64
	if err := r.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM courier_consignments WHERE order_id = ?`, orderID).Scan(&n).Error; err != nil {
		return false
	}
	return n > 0
}

func (r *adminRepo) CreateConsignment(ctx context.Context, c *CourierConsignment) error {
	return r.db.WithContext(ctx).Save(c).Error
}

func (r *adminRepo) GetConsignments(ctx context.Context, limit, offset int) ([]CourierConsignment, int64, error) {
	var list []CourierConsignment
	var total int64
	r.db.WithContext(ctx).Model(&CourierConsignment{}).Count(&total)
	err := r.db.WithContext(ctx).Order("created_at DESC").Limit(limit).Offset(offset).Find(&list).Error
	return list, total, err
}

func (r *adminRepo) GetConsignmentByID(ctx context.Context, id uuid.UUID) (*CourierConsignment, error) {
	var c CourierConsignment
	if err := r.db.WithContext(ctx).First(&c, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *adminRepo) GetConsignmentByExternalRef(ctx context.Context, consignmentID, trackingCode string) (*CourierConsignment, error) {
	var c CourierConsignment
	tx := r.db.WithContext(ctx).Model(&CourierConsignment{})
	if consignmentID != "" && trackingCode != "" {
		tx = tx.Where("consignment_id = ? OR tracking_code = ?", consignmentID, trackingCode)
	} else if consignmentID != "" {
		tx = tx.Where("consignment_id = ?", consignmentID)
	} else {
		tx = tx.Where("tracking_code = ?", trackingCode)
	}
	if err := tx.First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *adminRepo) GetConsignmentsEnriched(ctx context.Context, q ConsignmentListQuery) ([]ConsignmentView, int64, CourierHubSummary, error) {
	var summary CourierHubSummary

	// 1. Server-side summary across ALL consignments (consistent with Dashboard Overview Banner)
	var statusRows []struct {
		Status    string
		Cnt       int64
		CODSum    int64
		ChargeSum int64
	}
	_ = r.db.WithContext(ctx).Raw(`
		SELECT LOWER(COALESCE(courier_status, 'placed')) AS status,
		       COUNT(*) AS cnt,
		       COALESCE(SUM(cod_amount), 0) AS cod_sum,
		       COALESCE(SUM(courier_charge), 0) AS charge_sum
		FROM courier_consignments
		GROUP BY LOWER(COALESCE(courier_status, 'placed'))
	`).Scan(&statusRows).Error

	var deliveredCODPaisa, deliveredChargesPaisa, pendingCODPaisa, totalChargesPaisa int64
	for _, row := range statusRows {
		summary.TotalCount += row.Cnt
		switch row.Status {
		case "placed":
			summary.PlacedCount += row.Cnt
			pendingCODPaisa += row.CODSum
			totalChargesPaisa += row.ChargeSum
		case "in_transit", "picked_up":
			summary.InTransitCount += row.Cnt
			pendingCODPaisa += row.CODSum
			totalChargesPaisa += row.ChargeSum
		case "delivered":
			summary.DeliveredCount += row.Cnt
			deliveredCODPaisa += row.CODSum
			deliveredChargesPaisa += row.ChargeSum
			totalChargesPaisa += row.ChargeSum
		case "cancelled":
			summary.CancelledCount += row.Cnt
		}
	}
	netSettlementPaisa := deliveredCODPaisa - deliveredChargesPaisa
	if netSettlementPaisa < 0 {
		netSettlementPaisa = 0
	}
	summary.DeliveredCODTaka = FromPaisa(deliveredCODPaisa)
	summary.PendingCODTaka = FromPaisa(pendingCODPaisa)
	summary.TotalChargesTaka = FromPaisa(totalChargesPaisa)
	summary.NetSettlementTaka = FromPaisa(netSettlementPaisa)
	summary.LastSyncedAt, _ = r.GetSetting(ctx, "courier:last_synced_at")

	// 2. Filtered & paginated list joined with orders, users, merchants
	whereClauses := []string{"1=1"}
	args := []interface{}{}

	if st := strings.ToLower(strings.TrimSpace(q.Status)); st != "" && st != "all" {
		if st == "in_transit" {
			whereClauses = append(whereClauses, "LOWER(c.courier_status) IN ('in_transit', 'picked_up')")
		} else {
			whereClauses = append(whereClauses, "LOWER(c.courier_status) = ?")
			args = append(args, st)
		}
	}
	if prov := strings.ToLower(strings.TrimSpace(q.Provider)); prov != "" && prov != "all" {
		whereClauses = append(whereClauses, "LOWER(c.courier_name) = ?")
		args = append(args, prov)
	}
	if srch := strings.TrimSpace(q.Search); srch != "" {
		like := "%" + strings.ToLower(srch) + "%"
		whereClauses = append(whereClauses, `(
			LOWER(COALESCE(c.tracking_code, '')) LIKE ? OR
			LOWER(COALESCE(c.consignment_id, '')) LIKE ? OR
			LOWER(CAST(c.order_id AS TEXT)) LIKE ? OR
			LOWER(COALESCE(o.order_number, '')) LIKE ? OR
			LOWER(COALESCE(u.full_name, '')) LIKE ? OR
			LOWER(COALESCE(u.phone, '')) LIKE ?
		)`)
		args = append(args, like, like, like, like, like, like)
	}

	whereSQL := strings.Join(whereClauses, " AND ")
	baseFrom := `
		FROM courier_consignments c
		LEFT JOIN orders o ON o.id = c.order_id
		LEFT JOIN users u ON u.id = o.user_id
		LEFT JOIN merchants m ON m.id = o.merchant_id
		WHERE ` + whereSQL

	var total int64
	if err := r.db.WithContext(ctx).Raw("SELECT COUNT(*) "+baseFrom, args...).Scan(&total).Error; err != nil {
		return nil, 0, summary, err
	}

	offset := (q.Page - 1) * q.Limit
	type rawRow struct {
		ID              uuid.UUID
		OrderID         uuid.UUID
		OrderNumber     string
		OrderStatus     string
		PaymentMethod   string
		PaymentStatus   string
		OrderTotalPaisa int64
		CustomerName    string
		CustomerPhone   string
		DeliveryAddress string
		DeliveryNotes   string
		MerchantName    string
		CourierName     string
		ConsignmentID   string
		TrackingCode    string
		CourierStatus   string
		CODAmount       int64
		CourierCharge   int64
		RawResponse     string
		CreatedAt       time.Time
		UpdatedAt       time.Time
	}

	var rows []rawRow
	selectSQL := `
		SELECT c.id, c.order_id,
		       COALESCE(o.order_number, '') AS order_number,
		       COALESCE(o.status, '') AS order_status,
		       COALESCE(o.payment_method, '') AS payment_method,
		       COALESCE(o.payment_status, '') AS payment_status,
		       COALESCE(o.total_amount, 0) AS order_total_paisa,
		       COALESCE(u.full_name, '') AS customer_name,
		       COALESCE(u.phone, '') AS customer_phone,
		       COALESCE(o.delivery_address, '') AS delivery_address,
		       COALESCE(o.delivery_note, '') AS delivery_notes,
		       COALESCE(m.business_name, '') AS merchant_name,
		       c.courier_name, c.consignment_id, c.tracking_code, c.courier_status,
		       c.cod_amount, c.courier_charge, COALESCE(c.raw_response, '') AS raw_response,
		       c.created_at, c.updated_at
	` + baseFrom + ` ORDER BY c.created_at DESC LIMIT ? OFFSET ?`

	queryArgs := append(append([]interface{}{}, args...), q.Limit, offset)
	if err := r.db.WithContext(ctx).Raw(selectSQL, queryArgs...).Scan(&rows).Error; err != nil {
		return nil, 0, summary, err
	}

	views := make([]ConsignmentView, len(rows))
	for i, row := range rows {
		views[i] = ConsignmentView{
			ID:              row.ID,
			OrderID:         row.OrderID,
			OrderNumber:     row.OrderNumber,
			OrderStatus:     row.OrderStatus,
			PaymentMethod:   row.PaymentMethod,
			PaymentStatus:   row.PaymentStatus,
			OrderTotal:      FromPaisa(row.OrderTotalPaisa),
			CustomerName:    row.CustomerName,
			CustomerPhone:   row.CustomerPhone,
			DeliveryAddress: row.DeliveryAddress,
			DeliveryNotes:   row.DeliveryNotes,
			MerchantName:    row.MerchantName,
			CourierName:     row.CourierName,
			ConsignmentID:   row.ConsignmentID,
			TrackingCode:    row.TrackingCode,
			CourierStatus:   row.CourierStatus,
			CODAmount:       row.CODAmount,
			CourierCharge:   row.CourierCharge,
			Mode:            detectConsignmentMode(row.RawResponse),
			RawResponse:     row.RawResponse,
			CreatedAt:       row.CreatedAt,
			UpdatedAt:       row.UpdatedAt,
		}
	}

	return views, total, summary, nil
}

func (r *adminRepo) GetEligibleOrdersForCourier(ctx context.Context, limit int) ([]EligibleCourierOrder, error) {
	type rawEligible struct {
		ID              uuid.UUID
		OrderNumber     string
		Status          string
		CustomerName    string
		CustomerPhone   string
		DeliveryAddress string
		MerchantName    string
		TotalPaisa      int64
		PaymentMethod   string
		CreatedAt       time.Time
	}
	var rows []rawEligible
	err := r.db.WithContext(ctx).Raw(`
		SELECT o.id,
		       COALESCE(o.order_number, '') AS order_number,
		       COALESCE(o.status, '') AS status,
		       COALESCE(u.full_name, 'Guest Customer') AS customer_name,
		       COALESCE(u.phone, '') AS customer_phone,
		       COALESCE(o.delivery_address, '') AS delivery_address,
		       COALESCE(m.business_name, '') AS merchant_name,
		       COALESCE(o.total_amount, 0) AS total_paisa,
		       COALESCE(o.payment_method, 'cod') AS payment_method,
		       o.created_at
		FROM orders o
		LEFT JOIN users u ON u.id = o.user_id
		LEFT JOIN merchants m ON m.id = o.merchant_id
		LEFT JOIN courier_consignments c ON c.order_id = o.id
		WHERE c.id IS NULL
		  AND o.status NOT IN ('delivered', 'cancelled', 'refunded')
		ORDER BY o.created_at DESC
		LIMIT ?
	`, limit).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	out := make([]EligibleCourierOrder, len(rows))
	for i, row := range rows {
		out[i] = EligibleCourierOrder{
			ID:              row.ID,
			OrderNumber:     row.OrderNumber,
			Status:          row.Status,
			CustomerName:    row.CustomerName,
			CustomerPhone:   row.CustomerPhone,
			DeliveryAddress: row.DeliveryAddress,
			MerchantName:    row.MerchantName,
			TotalAmount:     FromPaisa(row.TotalPaisa),
			PaymentMethod:   row.PaymentMethod,
			CreatedAt:       row.CreatedAt,
		}
	}
	return out, nil
}
