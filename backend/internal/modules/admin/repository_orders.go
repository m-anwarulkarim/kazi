package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

const (
	whereTabPlaced        = "(orders.status = 'pending' OR (orders.status = 'confirmed' AND orders.driver_id IS NULL))"
	whereTabRiderAssigned = "(orders.status = 'confirmed' AND orders.driver_id IS NOT NULL)"
	whereTabPreparing     = "orders.status = 'preparing'"
	whereTabReady         = "orders.status = 'ready'"
	whereTabPickedUp      = "orders.status IN ('picked_up', 'on_the_way')"
	whereTabDelivered     = "orders.status = 'delivered'"
	whereTabCancelled     = "orders.status IN ('cancelled', 'refunded')"
)

func NormalizeOrderStatus(status string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "placed", "pending":
		return "pending", nil
	case "accepted_by_restaurant", "accepted", "confirmed", "rider_assigned", "assigned":
		return "confirmed", nil
	case "preparing":
		return "preparing", nil
	case "ready", "ready_for_pickup":
		return "ready", nil
	case "picked_up":
		return "picked_up", nil
	case "on_the_way":
		return "on_the_way", nil
	case "delivered":
		return "delivered", nil
	case "cancelled", "canceled":
		return "cancelled", nil
	case "refunded":
		return "refunded", nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidOrderStatus, status)
	}
}

func NormalizePaymentStatus(paymentStatus string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(paymentStatus)) {
	case "pending", "paid", "failed", "refunded", "partially_refunded":
		return strings.ToLower(strings.TrimSpace(paymentStatus)), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidPaymentStatus, paymentStatus)
	}
}

func formatOrderItemAddons(selectedVariants, selectedAddons models.JSON, specialInstructions *string) string {
	var parts []string

	extractLabels := func(raw models.JSON) {
		trimmed := strings.TrimSpace(string(raw))
		if trimmed == "" || trimmed == "null" || trimmed == "[]" || trimmed == "{}" {
			return
		}
		var arr []interface{}
		if err := json.Unmarshal([]byte(trimmed), &arr); err == nil {
			for _, elem := range arr {
				switch v := elem.(type) {
				case string:
					if s := strings.TrimSpace(v); s != "" {
						parts = append(parts, s)
					}
				case map[string]interface{}:
					label := ""
					for _, key := range []string{"name", "title", "label", "option_name", "value"} {
						if s, ok := v[key].(string); ok && strings.TrimSpace(s) != "" {
							label = strings.TrimSpace(s)
							break
						}
					}
					if label != "" {
						parts = append(parts, label)
					}
				}
			}
			return
		}
		var obj map[string]interface{}
		if err := json.Unmarshal([]byte(trimmed), &obj); err == nil {
			for k, val := range obj {
				valStr := strings.TrimSpace(fmt.Sprintf("%v", val))
				if valStr != "" && valStr != "<nil>" {
					parts = append(parts, fmt.Sprintf("%s: %s", k, valStr))
				}
			}
		}
	}

	extractLabels(selectedVariants)
	extractLabels(selectedAddons)

	if specialInstructions != nil {
		if note := strings.TrimSpace(*specialInstructions); note != "" {
			parts = append(parts, "Note: "+note)
		}
	}

	return strings.Join(parts, " • ")
}

func (r *adminRepo) fetchOrderItemsWithDetails(ctx context.Context, tx *gorm.DB) ([]RecentOrderItem, error) {
	type ResultRow struct {
		ID            uuid.UUID
		OrderNumber   string
		CustomerName  string
		CustomerPhone string
		MerchantName  string
		TotalAmount   int64
		PaymentMethod *string
		PaymentStatus string
		Status        string
		OrderType     string
		CallStatus    string
		DriverID      *uuid.UUID
		DriverName    string
		CreatedAt     time.Time

		DeliveryLat         *float64
		DeliveryLng         *float64
		RiderLat            *float64
		RiderLng            *float64
		RiderLocationUpdate *time.Time
	}

	var rows []ResultRow
	err := tx.
		Select(`orders.id, orders.order_number, users.full_name as customer_name, users.phone as customer_phone, COALESCE(merchants.business_name, '') as merchant_name, orders.total_amount, orders.payment_method, orders.payment_status, orders.status, orders.order_type, COALESCE(NULLIF(orders.metadata->>'call_status', ''), 'PENDING') as call_status, orders.driver_id, COALESCE(du.full_name, '') as driver_name, orders.created_at,
			CASE WHEN orders.delivery_location IS NOT NULL THEN ST_Y(orders.delivery_location::geometry) END AS delivery_lat,
			CASE WHEN orders.delivery_location IS NOT NULL THEN ST_X(orders.delivery_location::geometry) END AS delivery_lng,
			CASE WHEN orders.driver_id IS NOT NULL AND drivers.current_location IS NOT NULL THEN ST_Y(drivers.current_location::geometry) END AS rider_lat,
			CASE WHEN orders.driver_id IS NOT NULL AND drivers.current_location IS NOT NULL THEN ST_X(drivers.current_location::geometry) END AS rider_lng,
			CASE WHEN orders.driver_id IS NOT NULL AND drivers.current_location IS NOT NULL THEN drivers.last_location_update END AS rider_location_update`).
		Scan(&rows).Error

	if err != nil {
		return nil, err
	}

	items := make([]RecentOrderItem, len(rows))
	for i, row := range rows {
		merchantName := row.MerchantName
		if merchantName == "" {
			if strings.EqualFold(row.OrderType, "parcel") {
				merchantName = "Parcel Delivery"
			} else {
				merchantName = "Direct Order"
			}
		}
		pm := ""
		if row.PaymentMethod != nil {
			pm = *row.PaymentMethod
		}
		cs := row.CallStatus
		if cs == "" {
			cs = "PENDING"
		}
		items[i] = RecentOrderItem{
			ID:             row.ID,
			OrderNumber:    row.OrderNumber,
			CustomerName:   row.CustomerName,
			CustomerPhone:  row.CustomerPhone,
			MerchantName:   merchantName,
			RestaurantName: merchantName,
			TotalAmount:    FromPaisa(row.TotalAmount),
			GrandTotal:     FromPaisa(row.TotalAmount),
			PaymentMethod:  pm,
			PaymentStatus:  row.PaymentStatus,
			Status:         row.Status,
			OrderType:      row.OrderType,
			CallStatus:     cs,
			DriverID:       row.DriverID,
			DriverName:     row.DriverName,
			CreatedAt:      row.CreatedAt,

			DeliveryLat:         row.DeliveryLat,
			DeliveryLng:         row.DeliveryLng,
			RiderLat:            row.RiderLat,
			RiderLng:            row.RiderLng,
			RiderLocationUpdate: row.RiderLocationUpdate,
		}
	}

	if len(rows) > 0 {
		orderIDs := make([]uuid.UUID, len(rows))
		for i, r := range rows {
			orderIDs[i] = r.ID
		}
		type itemSummaryRow struct {
			OrderID     uuid.UUID `gorm:"column:order_id"`
			ProductName string    `gorm:"column:product_name"`
			Quantity    int       `gorm:"column:quantity"`
			ImageURL    string    `gorm:"column:image_url"`
		}
		var itemRows []itemSummaryRow
		_ = r.db.WithContext(ctx).Raw(`
			SELECT oi.order_id, oi.product_name, oi.quantity,
			       COALESCE(p.image_urls[1], '') as image_url
			FROM order_items oi
			LEFT JOIN products p ON p.id = oi.product_id
			WHERE oi.order_id IN ?
			ORDER BY oi.created_at ASC
		`, orderIDs).Scan(&itemRows)

		itemsByOrder := make(map[uuid.UUID][]itemSummaryRow)
		for _, it := range itemRows {
			itemsByOrder[it.OrderID] = append(itemsByOrder[it.OrderID], it)
		}
		for i := range items {
			orderItems := itemsByOrder[items[i].ID]
			var names []string
			var images []string
			for _, it := range orderItems {
				names = append(names, fmt.Sprintf("%dx %s", it.Quantity, it.ProductName))
				if it.ImageURL != "" {
					images = append(images, it.ImageURL)
				}
			}
			items[i].ItemsSummary = strings.Join(names, ", ")
			items[i].ItemImages = images
		}
	}

	return items, nil
}

var (
	ErrInvalidDateRange  = errors.New("date_from cannot be after date_to")
	ErrInvalidDateFormat = errors.New("invalid date format (expected YYYY-MM-DD)")
)

func normalizeOrderTab(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "", "all":
		return "all"
	case "placed", "new", "pending":
		return "placed"
	case "assigned", "rider_assigned":
		return "rider_assigned"
	case "preparing":
		return "preparing"
	case "ready", "ready_for_pickup":
		return "ready"
	case "picked_up", "on_the_way":
		return "picked_up"
	case "delivered":
		return "delivered"
	case "cancelled", "canceled":
		return "cancelled"
	default:
		return strings.ToLower(strings.TrimSpace(status))
	}
}

func (r *adminRepo) GetOrders(ctx context.Context, q OrderListQuery) (*OrderListResponse, error) {
	if q.IsExport {
		if q.Limit <= 0 || q.Limit > 5000 {
			q.Limit = 5000
		}
	} else {
		if q.Limit <= 0 {
			q.Limit = 15
		} else if q.Limit > 100 {
			q.Limit = 100
		}
	}
	if q.Page <= 0 {
		q.Page = 1
	}

	if st := strings.ToLower(strings.TrimSpace(q.Status)); st != "" && st != "all" {
		switch normalizeOrderTab(st) {
		case "placed", "rider_assigned", "preparing", "ready", "picked_up", "delivered", "cancelled":
		default:
			if _, err := NormalizeOrderStatus(st); err != nil {
				return nil, err
			}
		}
	}

	loc := middleware.GetLocationFromContext(ctx)

	var parsedFrom, parsedTo *time.Time
	if df := strings.TrimSpace(q.DateFrom); df != "" {
		t, err := time.ParseInLocation("2006-01-02", df, loc)
		if err != nil {
			return nil, fmt.Errorf("%w: %q", ErrInvalidDateFormat, df)
		}
		parsedFrom = &t
	}
	if dt := strings.TrimSpace(q.DateTo); dt != "" {
		t, err := time.ParseInLocation("2006-01-02", dt, loc)
		if err != nil {
			return nil, fmt.Errorf("%w: %q", ErrInvalidDateFormat, dt)
		}
		parsedTo = &t
	}
	if parsedFrom != nil && parsedTo != nil && parsedFrom.After(*parsedTo) {
		return nil, fmt.Errorf("%w: date_from (%s) cannot be after date_to (%s)", ErrInvalidDateRange, q.DateFrom, q.DateTo)
	}

	newBaseQuery := func(includeDriverJoin bool) *gorm.DB {
		tx := r.db.WithContext(ctx).Table("orders").
			Joins("JOIN users ON users.id = orders.user_id").
			Joins("LEFT JOIN merchants ON merchants.id = orders.merchant_id")
		if q.Archived {
			tx = tx.Where("orders.archived_at IS NOT NULL")
		} else {
			tx = tx.Where("orders.archived_at IS NULL")
		}

		if q.CountryID != nil && *q.CountryID != uuid.Nil {
			tx = tx.Where("COALESCE(orders.country_id, merchants.country_id) = ?", *q.CountryID)
		}

		if includeDriverJoin {
			tx = tx.Joins("LEFT JOIN drivers ON drivers.id = orders.driver_id").
				Joins("LEFT JOIN users du ON du.id = drivers.user_id")
		}

		if search := strings.TrimSpace(q.Search); search != "" {
			searchPattern := "%" + search + "%"
			cleanSearch := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(search, "INV-KZ-"), "INV-"), "inv-")
			cleanPattern := "%" + cleanSearch + "%"
			tx = tx.Where(
				"(orders.order_number ILIKE ? OR orders.order_number ILIKE ? OR users.phone ILIKE ? OR users.full_name ILIKE ? OR COALESCE(merchants.business_name, '') ILIKE ?)",
				searchPattern, cleanPattern, searchPattern, searchPattern, searchPattern,
			)
		}

		if pm := strings.ToLower(strings.TrimSpace(q.PaymentMethod)); pm != "" && pm != "all" {
			tx = tx.Where("LOWER(COALESCE(orders.payment_method, '')) = ?", pm)
		}

		if ps := strings.ToLower(strings.TrimSpace(q.PaymentStatus)); ps != "" && ps != "all" {
			tx = tx.Where("LOWER(orders.payment_status) = ?", ps)
		}

		if mid := strings.TrimSpace(q.MerchantID); mid != "" && strings.ToLower(mid) != "all" {
			if parsed, err := uuid.Parse(mid); err == nil {
				tx = tx.Where("orders.merchant_id = ?", parsed)
			}
		}

		if parsedFrom != nil {
			tx = tx.Where("orders.created_at >= ?", *parsedFrom)
		}

		if parsedTo != nil {
			tx = tx.Where("orders.created_at < ?", parsedTo.AddDate(0, 0, 1))
		}

		return tx
	}

	applyStatusTab := func(tx *gorm.DB, status string) *gorm.DB {
		tab := normalizeOrderTab(status)
		switch tab {
		case "all":
			return tx
		case "placed":
			return tx.Where(whereTabPlaced)
		case "rider_assigned":
			return tx.Where(whereTabRiderAssigned)
		case "preparing":
			return tx.Where(whereTabPreparing)
		case "ready":
			return tx.Where(whereTabReady)
		case "picked_up":
			return tx.Where(whereTabPickedUp)
		case "delivered":
			return tx.Where(whereTabDelivered)
		case "cancelled":
			return tx.Where(whereTabCancelled)
		default:
			return tx.Where("orders.status = ?", tab)
		}
	}

	type countRow struct {
		AllCount           int64 `gorm:"column:all_count"`
		PlacedCount        int64 `gorm:"column:placed_count"`
		RiderAssignedCount int64 `gorm:"column:rider_assigned_count"`
		PreparingCount     int64 `gorm:"column:preparing_count"`
		ReadyCount         int64 `gorm:"column:ready_count"`
		PickedUpCount      int64 `gorm:"column:picked_up_count"`
		DeliveredCount     int64 `gorm:"column:delivered_count"`
		CancelledCount     int64 `gorm:"column:cancelled_count"`
	}

	var cr countRow
	countErr := newBaseQuery(false).Select(`
		COUNT(*) AS all_count,
		COUNT(*) FILTER (WHERE ` + whereTabPlaced + `) AS placed_count,
		COUNT(*) FILTER (WHERE ` + whereTabRiderAssigned + `) AS rider_assigned_count,
		COUNT(*) FILTER (WHERE ` + whereTabPreparing + `) AS preparing_count,
		COUNT(*) FILTER (WHERE ` + whereTabReady + `) AS ready_count,
		COUNT(*) FILTER (WHERE ` + whereTabPickedUp + `) AS picked_up_count,
		COUNT(*) FILTER (WHERE ` + whereTabDelivered + `) AS delivered_count,
		COUNT(*) FILTER (WHERE ` + whereTabCancelled + `) AS cancelled_count
	`).Scan(&cr).Error
	if countErr != nil {
		return nil, countErr
	}

	tabCounts := map[string]int64{
		"ALL":              cr.AllCount,
		"all":              cr.AllCount,
		"PLACED":           cr.PlacedCount,
		"placed":           cr.PlacedCount,
		"pending":          cr.PlacedCount,
		"RIDER_ASSIGNED":   cr.RiderAssignedCount,
		"rider_assigned":   cr.RiderAssignedCount,
		"assigned":         cr.RiderAssignedCount,
		"PREPARING":        cr.PreparingCount,
		"preparing":        cr.PreparingCount,
		"READY_FOR_PICKUP": cr.ReadyCount,
		"ready_for_pickup": cr.ReadyCount,
		"ready":            cr.ReadyCount,
		"PICKED_UP":        cr.PickedUpCount,
		"picked_up":        cr.PickedUpCount,
		"on_the_way":       cr.PickedUpCount,
		"DELIVERED":        cr.DeliveredCount,
		"delivered":        cr.DeliveredCount,
		"CANCELLED":        cr.CancelledCount,
		"cancelled":        cr.CancelledCount,
	}

	var total int64
	switch normalizeOrderTab(q.Status) {
	case "all":
		total = cr.AllCount
	case "placed":
		total = cr.PlacedCount
	case "rider_assigned":
		total = cr.RiderAssignedCount
	case "preparing":
		total = cr.PreparingCount
	case "ready":
		total = cr.ReadyCount
	case "picked_up":
		total = cr.PickedUpCount
	case "delivered":
		total = cr.DeliveredCount
	case "cancelled":
		total = cr.CancelledCount
	default:
		if err := applyStatusTab(newBaseQuery(false), q.Status).Count(&total).Error; err != nil {
			return nil, err
		}
	}

	offset := (q.Page - 1) * q.Limit
	listTx := applyStatusTab(newBaseQuery(true), q.Status).
		Order("orders.created_at DESC, orders.id DESC").
		Offset(offset).
		Limit(q.Limit)

	items, err := r.fetchOrderItemsWithDetails(ctx, listTx)
	if err != nil {
		return nil, err
	}

	totalPages := int((total + int64(q.Limit) - 1) / int64(q.Limit))

	return &OrderListResponse{
		Orders:      items,
		Total:       total,
		Page:        q.Page,
		Limit:       q.Limit,
		TotalPages:  totalPages,
		CountsByTab: tabCounts,
	}, nil
}

func (r *adminRepo) GetOrderDetail(ctx context.Context, id uuid.UUID) (*AdminOrderDetailResponse, error) {
	var ord models.Order
	if err := r.db.WithContext(ctx).
		Preload("Items").
		First(&ord, "id = ?", id).Error; err != nil {
		return nil, err
	}

	var cust models.User
	if err := r.db.WithContext(ctx).First(&cust, "id = ?", ord.UserID).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("[admin_orders] failed to fetch customer %s: %v", ord.UserID, err)
	}

	var merch models.Merchant
	if err := r.db.WithContext(ctx).First(&merch, "id = ?", ord.MerchantID).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("[admin_orders] failed to fetch merchant %s: %v", ord.MerchantID, err)
	}

	var driverSummary *DriverSummary
	if ord.DriverID != nil {
		var drv models.Driver
		if err := r.db.WithContext(ctx).Preload("User").First(&drv, "id = ?", *ord.DriverID).Error; err == nil {
			vt := ""
			if drv.VehicleType != nil {
				vt = *drv.VehicleType
			}
			vn := ""
			if drv.VehicleNumber != nil {
				vn = *drv.VehicleNumber
			}
			dName := ""
			dPhone := ""
			if drv.User != nil {
				dName = drv.User.FullName
				dPhone = drv.User.Phone
			}
			driverSummary = &DriverSummary{
				ID:            drv.ID,
				FullName:      dName,
				Phone:         dPhone,
				VehicleType:   vt,
				VehicleNumber: vn,
				Status:        drv.Status,
				RatingAvg:     drv.RatingAvg,
			}
		}
	}

	var custStats struct {
		OrderCount  int64 `gorm:"column:order_count"`
		ReturnCount int64 `gorm:"column:return_count"`
	}
	_ = r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) AS order_count,
		       COUNT(*) FILTER (WHERE status IN ('cancelled', 'refunded')) AS return_count
		FROM orders
		WHERE user_id = ? AND id != ?
	`, ord.UserID, ord.ID).Scan(&custStats).Error

	returnRate := 0.0
	if custStats.OrderCount > 0 {
		returnRate = (float64(custStats.ReturnCount) / float64(custStats.OrderCount)) * 100.0
	}

	var activeSubCount int64
	_ = r.db.WithContext(ctx).Model(&models.Subscription{}).
		Where("user_id = ? AND status = 'active'", ord.UserID).
		Count(&activeSubCount).Error
	isVIP := activeSubCount > 0 || (custStats.OrderCount >= 5 && returnRate <= 15.0)

	riskLevel := "LOW"
	riskColor := "#10B981"
	if returnRate > 40.0 {
		riskLevel = "HIGH"
		riskColor = "#EF4444"
	} else if returnRate > 15.0 {
		riskLevel = "MEDIUM"
		riskColor = "#F59E0B"
	}

	customerName := cust.FullName
	if customerName == "" {
		customerName = "Customer #" + ord.UserID.String()[:8]
	}
	customerPhone := cust.Phone
	customerEmail := ""
	if cust.Email != nil {
		customerEmail = *cust.Email
	}

	merchantName := merch.BusinessName
	if merchantName == "" {
		if strings.EqualFold(ord.OrderType, "parcel") {
			merchantName = "Parcel Delivery"
		} else {
			merchantName = "Direct Order"
		}
	}
	merchantPhone := ""
	if merch.Phone != nil {
		merchantPhone = *merch.Phone
	}
	merchantAddress := ""
	if merch.FullAddress != nil {
		merchantAddress = *merch.FullAddress
	}

	productIDs := make([]uuid.UUID, 0, len(ord.Items))
	for _, item := range ord.Items {
		if item.ProductID != uuid.Nil {
			productIDs = append(productIDs, item.ProductID)
		}
	}
	imageMap := make(map[uuid.UUID]string)
	if len(productIDs) > 0 {
		var prods []struct {
			ID        uuid.UUID        `gorm:"column:id"`
			ImageURLs models.StringArr `gorm:"column:image_urls;type:text[]"`
		}
		if err := r.db.WithContext(ctx).Table("products").Where("id IN ?", productIDs).Select("id, image_urls").Scan(&prods).Error; err == nil {
			for _, p := range prods {
				if len(p.ImageURLs) > 0 && p.ImageURLs[0] != "" {
					imageMap[p.ID] = p.ImageURLs[0]
				}
			}
		}
	}

	items := make([]OrderItemDetail, len(ord.Items))
	for i, item := range ord.Items {
		pid := item.ProductID
		items[i] = OrderItemDetail{
			ID:         item.ID,
			ProductID:  &pid,
			ItemName:   item.ProductName,
			ImageURL:   imageMap[item.ProductID],
			Quantity:   item.Quantity,
			UnitPrice:  FromPaisa(item.UnitPrice),
			Subtotal:   FromPaisa(item.TotalPrice),
			AddonsText: formatOrderItemAddons(item.SelectedVariants, item.SelectedAddons, item.SpecialInstructions),
		}
	}

	var histModels []models.OrderStatusHistory
	_ = r.db.WithContext(ctx).
		Where("order_id = ?", ord.ID).
		Order("created_at ASC").
		Find(&histModels).Error

	statusHistory := make([]OrderStatusHistoryItem, len(histModels))
	for i, h := range histModels {
		role := ""
		if h.ChangedByRole != nil {
			role = *h.ChangedByRole
		}
		note := ""
		if h.Note != nil {
			note = *h.Note
		}
		statusHistory[i] = OrderStatusHistoryItem{
			ID:            h.ID,
			Status:        h.Status,
			ChangedByRole: role,
			Note:          note,
			CreatedAt:     h.CreatedAt,
		}
	}

	var consignment CourierConsignment
	var consignmentPtr *CourierConsignment
	if err := r.db.WithContext(ctx).Where("order_id = ?", ord.ID).First(&consignment).Error; err == nil {
		consignmentPtr = &consignment
	}

	var metadata map[string]interface{}
	if len(ord.Metadata) > 0 {
		_ = json.Unmarshal([]byte(ord.Metadata), &metadata)
	}

	pm := ""
	if ord.PaymentMethod != nil {
		pm = *ord.PaymentMethod
	}
	deliveryAddr := ""
	if ord.DeliveryAddress != nil {
		deliveryAddr = *ord.DeliveryAddress
	}
	deliveryNotes := ""
	if ord.DeliveryNote != nil {
		deliveryNotes = *ord.DeliveryNote
	}
	promoCode := ""
	if ord.PromoCode != nil {
		promoCode = *ord.PromoCode
	}
	cancelReason := ""
	if ord.CancelReason != nil {
		cancelReason = *ord.CancelReason
	}
	cancelledBy := ""
	if ord.CancelledBy != nil {
		cancelledBy = *ord.CancelledBy
	}

	callStatus := "PENDING"
	staffNotes := ""
	handoverPIN := ""
	deliveryOTP := ""
	visitorIP := ""
	userAgent := ""

	if metadata != nil {
		if cs, ok := metadata["call_status"].(string); ok && cs != "" {
			callStatus = cs
		}
		if sn, ok := metadata["staff_notes"].(string); ok {
			staffNotes = sn
		}
		if hp, ok := metadata["handover_pin"].(string); ok {
			handoverPIN = hp
		}
		if dotp, ok := metadata["delivery_otp"].(string); ok {
			deliveryOTP = dotp
		}
		if ip, ok := metadata["visitor_ip"].(string); ok && ip != "" {
			visitorIP = ip
		} else if ip, ok := metadata["ip_address"].(string); ok && ip != "" {
			visitorIP = ip
		}
		if ua, ok := metadata["user_agent"].(string); ok && ua != "" {
			userAgent = ua
		}
	}

	var isArchived bool
	_ = r.db.WithContext(ctx).Raw(`SELECT (archived_at IS NOT NULL) FROM orders WHERE id = ?`, ord.ID).Scan(&isArchived).Error

	resp := &AdminOrderDetailResponse{
		Archived:        isArchived,
		ID:              ord.ID,
		OrderNumber:     ord.OrderNumber,
		Status:          ord.Status,
		OrderType:       ord.OrderType,
		Subtotal:        FromPaisa(ord.Subtotal),
		ItemsTotal:      FromPaisa(ord.Subtotal),
		DeliveryFee:     FromPaisa(ord.DeliveryFee),
		ServiceFee:      FromPaisa(ord.ServiceFee),
		PlatformFee:     FromPaisa(ord.ServiceFee),
		TaxAmount:       FromPaisa(ord.TaxAmount),
		Discount:        FromPaisa(ord.DiscountAmount),
		DiscountAmount:  FromPaisa(ord.DiscountAmount),
		PromoCode:       promoCode,
		Tip:             FromPaisa(ord.TipAmount),
		RiderTip:        FromPaisa(ord.TipAmount),
		TotalAmount:     FromPaisa(ord.TotalAmount),
		GrandTotal:      FromPaisa(ord.TotalAmount),
		PaymentMethod:   pm,
		PaymentStatus:   ord.PaymentStatus,
		DeliveryAddress: deliveryAddr,
		DeliveryNotes:   deliveryNotes,
		CancelReason:    cancelReason,
		CancelledBy:     cancelledBy,
		DriverID:        ord.DriverID,
		Driver:          driverSummary,
		CallStatus:      callStatus,
		StaffNotes:      staffNotes,
		HandoverPIN:     handoverPIN,
		DeliveryOTP:     deliveryOTP,
		ScheduledAt:     ord.ScheduledAt,
		CreatedAt:       ord.CreatedAt,
		Customer: CustomerFraudProfile{
			TotalOrders: custStats.OrderCount,
			ReturnCount: custStats.ReturnCount,
			ReturnRate:  returnRate,
			RiskLevel:   riskLevel,
			RiskColor:   riskColor,
			IsVIP:       isVIP,
			VisitorIP:   visitorIP,
			UserAgent:   userAgent,
		},
		CustomerName:      customerName,
		CustomerPhone:     customerPhone,
		CustomerEmail:     customerEmail,
		MerchantName:      merchantName,
		RestaurantName:    merchantName,
		MerchantPhone:     merchantPhone,
		RestaurantPhone:   merchantPhone,
		MerchantAddress:   merchantAddress,
		RestaurantAddress: merchantAddress,
		Items:             items,
		StatusHistory:     statusHistory,
		Metadata:          metadata,
		Consignment:       consignmentPtr,
	}

	return resp, nil
}

func (r *adminRepo) UpdateOrderField(ctx context.Context, id uuid.UUID, field, value string, actorID uuid.UUID) (oldValue, newValue string, err error) {
	var ord models.Order
	if err := r.db.WithContext(ctx).First(&ord, "id = ?", id).Error; err != nil {
		return "", "", fmt.Errorf("order not found: %w", err)
	}

	trimmedVal := strings.TrimSpace(value)
	now := time.Now()
	updates := map[string]interface{}{}
	ordStatus := strings.ToLower(strings.TrimSpace(ord.Status))
	isFinalized := ordStatus == "delivered" || ordStatus == "cancelled" || ordStatus == "refunded"

	switch strings.ToLower(strings.TrimSpace(field)) {
	case "customer_name":
		if trimmedVal == "" {
			return "", "", fmt.Errorf("customer name cannot be empty")
		}
		if ord.CustomerNameOverride != nil && *ord.CustomerNameOverride != "" {
			oldValue = *ord.CustomerNameOverride
		} else {
			var cust models.User
			if r.db.WithContext(ctx).Select("full_name").First(&cust, "id = ?", ord.UserID).Error == nil {
				oldValue = cust.FullName
			}
		}
		newValue = trimmedVal
		updates["customer_name_override"] = trimmedVal

	case "customer_phone":
		if trimmedVal == "" {
			return "", "", fmt.Errorf("customer phone cannot be empty")
		}
		if ord.CustomerPhoneOverride != nil && *ord.CustomerPhoneOverride != "" {
			oldValue = *ord.CustomerPhoneOverride
		} else {
			var cust models.User
			if r.db.WithContext(ctx).Select("phone").First(&cust, "id = ?", ord.UserID).Error == nil {
				oldValue = cust.Phone
			}
		}
		newValue = trimmedVal
		updates["customer_phone_override"] = trimmedVal

	case "delivery_address":
		if trimmedVal == "" {
			return "", "", fmt.Errorf("delivery address cannot be empty")
		}
		if ord.DeliveryAddress != nil {
			oldValue = *ord.DeliveryAddress
		}
		newValue = trimmedVal
		updates["delivery_address"] = trimmedVal

	case "delivery_note":
		if len(trimmedVal) > 500 {
			return "", "", fmt.Errorf("delivery note is too long (max 500 chars)")
		}
		if ord.DeliveryNote != nil {
			oldValue = *ord.DeliveryNote
		}
		newValue = trimmedVal
		updates["delivery_note"] = trimmedVal

	case "delivery_fee":
		if isFinalized {
			return "", "", fmt.Errorf("delivery fee is not editable after order is %s", ordStatus)
		}
		oldValue = fmt.Sprintf("%.2f", float64(ord.DeliveryFee)/100.0)
		parsed, parseErr := strconv.ParseFloat(trimmedVal, 64)
		if parseErr != nil || parsed < 0 {
			return "", "", fmt.Errorf("delivery fee must be a non-negative number")
		}
		newFee := int64(math.Round(parsed * 100))
		newTotal := ord.Subtotal + newFee + ord.ServiceFee + ord.TaxAmount + ord.TipAmount - ord.DiscountAmount
		if newTotal < 0 {
			newTotal = 0
		}
		newValue = fmt.Sprintf("%.2f", parsed)
		updates["delivery_fee"] = newFee
		updates["total_amount"] = newTotal
		updates["total_amount_adjusted_at"] = now
		if actorID != uuid.Nil {
			updates["total_amount_adjusted_by"] = actorID
		}

	case "discount_amount":
		if isFinalized {
			return "", "", fmt.Errorf("discount is not editable after order is %s", ordStatus)
		}
		oldValue = fmt.Sprintf("%.2f", float64(ord.DiscountAmount)/100.0)
		parsed, parseErr := strconv.ParseFloat(trimmedVal, 64)
		if parseErr != nil || parsed < 0 {
			return "", "", fmt.Errorf("discount must be a non-negative number")
		}
		newDiscount := int64(math.Round(parsed * 100))
		newTotal := ord.Subtotal + ord.DeliveryFee + ord.ServiceFee + ord.TaxAmount + ord.TipAmount - newDiscount
		if newTotal < 0 {
			newTotal = 0
		}
		newValue = fmt.Sprintf("%.2f", parsed)
		updates["discount_amount"] = newDiscount
		updates["total_amount"] = newTotal
		updates["total_amount_adjusted_at"] = now
		if actorID != uuid.Nil {
			updates["total_amount_adjusted_by"] = actorID
		}

	case "payment_method":
		if isFinalized || strings.EqualFold(ord.PaymentStatus, "paid") || strings.EqualFold(ord.PaymentStatus, "refunded") {
			return "", "", fmt.Errorf("payment method is not editable after payment is settled or order is finalized")
		}
		pm := strings.ToLower(trimmedVal)
		switch pm {
		case "cod", "cash", "bkash", "nagad", "card", "wallet", "online":
		default:
			return "", "", fmt.Errorf("invalid payment method %q", value)
		}
		if ord.PaymentMethod != nil {
			oldValue = *ord.PaymentMethod
		}
		newValue = pm
		updates["payment_method"] = pm

	case "total_amount":
		if isFinalized {
			return "", "", fmt.Errorf("total amount is not editable after order is %s", ordStatus)
		}
		oldValue = fmt.Sprintf("%.2f", float64(ord.TotalAmount)/100.0)
		parsed, parseErr := strconv.ParseFloat(trimmedVal, 64)
		if parseErr != nil || parsed < 0 {
			return "", "", fmt.Errorf("invalid total amount %q", value)
		}
		newPaisa := int64(math.Round(parsed * 100))
		newValue = fmt.Sprintf("%.2f", parsed)
		updates["total_amount"] = newPaisa
		updates["total_amount_adjusted_at"] = now
		if actorID != uuid.Nil {
			updates["total_amount_adjusted_by"] = actorID
		}

	default:
		return "", "", fmt.Errorf("field %q cannot be edited inline", field)
	}

	if len(updates) > 0 {
		updates["updated_at"] = now
		if err := r.db.WithContext(ctx).Model(&models.Order{}).Where("id = ?", id).Updates(updates).Error; err != nil {
			return "", "", fmt.Errorf("failed to update order: %w", err)
		}
	}

	return oldValue, newValue, nil
}

func isOrderItemsEditableStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "pending", "confirmed", "preparing":
		return true
	default:
		return false
	}
}

func (r *adminRepo) recalcOrderTotalsTx(tx *gorm.DB, ord *models.Order) error {
	var subtotal int64
	if err := tx.Model(&models.OrderItem{}).Where("order_id = ?", ord.ID).Select("COALESCE(SUM(total_price), 0)").Scan(&subtotal).Error; err != nil {
		return err
	}
	total := subtotal + ord.DeliveryFee + ord.ServiceFee + ord.TaxAmount + ord.TipAmount - ord.DiscountAmount
	if total < 0 {
		total = 0
	}
	return tx.Model(&models.Order{}).Where("id = ?", ord.ID).Updates(map[string]interface{}{
		"subtotal":     subtotal,
		"total_amount": total,
		"updated_at":   time.Now(),
	}).Error
}

func (r *adminRepo) UpdateOrderItemQuantity(ctx context.Context, orderID, itemID uuid.UUID, quantity int) (string, int, error) {
	if quantity < 1 {
		return "", 0, fmt.Errorf("quantity must be at least 1")
	}
	var itemName string
	var oldQty int
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ord models.Order
		if err := tx.First(&ord, "id = ?", orderID).Error; err != nil {
			return fmt.Errorf("order not found: %w", err)
		}
		if !isOrderItemsEditableStatus(ord.Status) {
			return fmt.Errorf("order items are not editable when status is %s", ord.Status)
		}
		var item models.OrderItem
		if err := tx.First(&item, "id = ? AND order_id = ?", itemID, orderID).Error; err != nil {
			return fmt.Errorf("order item not found: %w", err)
		}
		itemName = item.ProductName
		oldQty = item.Quantity
		newTotalPrice := item.UnitPrice * int64(quantity)
		if err := tx.Model(&models.OrderItem{}).Where("id = ?", item.ID).Updates(map[string]interface{}{
			"quantity":    quantity,
			"total_price": newTotalPrice,
		}).Error; err != nil {
			return err
		}
		return r.recalcOrderTotalsTx(tx, &ord)
	})
	return itemName, oldQty, err
}

func (r *adminRepo) RemoveOrderItem(ctx context.Context, orderID, itemID uuid.UUID) (string, error) {
	var itemName string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ord models.Order
		if err := tx.First(&ord, "id = ?", orderID).Error; err != nil {
			return fmt.Errorf("order not found: %w", err)
		}
		if !isOrderItemsEditableStatus(ord.Status) {
			return fmt.Errorf("order items are not editable when status is %s", ord.Status)
		}
		var count int64
		if err := tx.Model(&models.OrderItem{}).Where("order_id = ?", orderID).Count(&count).Error; err != nil {
			return err
		}
		if count <= 1 {
			return fmt.Errorf("cannot remove the last item — cancel the order instead")
		}
		var item models.OrderItem
		if err := tx.First(&item, "id = ? AND order_id = ?", itemID, orderID).Error; err != nil {
			return fmt.Errorf("order item not found: %w", err)
		}
		itemName = item.ProductName
		if err := tx.Delete(&models.OrderItem{}, "id = ? AND order_id = ?", itemID, orderID).Error; err != nil {
			return err
		}
		return r.recalcOrderTotalsTx(tx, &ord)
	})
	return itemName, err
}
