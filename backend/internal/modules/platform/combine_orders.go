package platform

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

type CombineOrder struct {
	ID                 uuid.UUID          `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OrderNumber        string             `gorm:"size:40;uniqueIndex;not null" json:"order_number"`
	UserID             uuid.UUID          `gorm:"type:uuid;not null;index" json:"user_id"`
	DriverID           *uuid.UUID         `gorm:"type:uuid" json:"driver_id,omitempty"`
	Currency           string             `gorm:"size:3;default:'BDT'" json:"currency"`
	EstimatedSubtotal  int64              `json:"estimated_subtotal"`
	PreAuthBufferPct   float64            `json:"pre_auth_buffer_pct"`
	PreAuthHoldTotal   int64              `json:"pre_auth_hold_total"`
	FinalSubtotal      int64              `json:"final_subtotal"`
	BaseDeliveryFee    int64              `json:"base_delivery_fee"`
	MileageFee         int64              `json:"mileage_fee"`
	TotalDistanceKm    float64            `json:"total_distance_km"`
	EstimatedMinutes   int                `json:"estimated_minutes"`
	DeliveryAddress    string             `json:"delivery_address"`
	DeliveryLat        float64            `json:"delivery_lat"`
	DeliveryLng        float64            `json:"delivery_lng"`
	SendDigitalReceipt bool               `json:"send_digital_receipt"`
	Status             string             `gorm:"size:30;default:'confirmed'" json:"status"`
	Notes              string             `json:"notes,omitempty"`
	Stops              []CombineOrderStop `gorm:"foreignKey:CombineOrderID" json:"stops"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`
}

func (CombineOrder) TableName() string { return "combine_orders" }

type CombineOrderStop struct {
	ID                uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CombineOrderID    uuid.UUID       `gorm:"type:uuid;not null;index" json:"combine_order_id"`
	MerchantID        uuid.UUID       `gorm:"type:uuid;not null" json:"merchant_id"`
	MerchantName      string          `gorm:"size:200;not null" json:"merchant_name"`
	BusinessType      string          `gorm:"size:50;default:'restaurant'" json:"business_type"`
	IsHotFood         bool            `json:"is_hot_food"`
	StopSequence      int             `json:"stop_sequence"`
	PickupLat         float64         `json:"pickup_lat"`
	PickupLng         float64         `json:"pickup_lng"`
	ItemsJSON         json.RawMessage `gorm:"column:items_json;type:jsonb" json:"items"`
	EstimatedSubtotal int64           `json:"estimated_subtotal"`
	ActualSubtotal    int64           `json:"actual_subtotal"`
	ReceiptImageURL   string          `json:"receipt_image_url,omitempty"`
	Status            string          `gorm:"size:30;default:'pending'" json:"status"`
	PickedUpAt        *time.Time      `json:"picked_up_at,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
}

func (CombineOrderStop) TableName() string { return "combine_order_stops" }

type combineStopItemInput struct {
	ProductID string `json:"product_id"`
	Name      string `json:"name"`
	Quantity  int    `json:"quantity"`
	UnitPrice int64  `json:"unit_price"` // minor units
}

type combineStopInput struct {
	MerchantID uuid.UUID              `json:"merchant_id"`
	Items      []combineStopItemInput `json:"items"`
}

type combineQuoteRequest struct {
	Stops           []combineStopInput `json:"stops"`
	DeliveryAddress string             `json:"delivery_address"`
	DeliveryLat     float64            `json:"delivery_lat"`
	DeliveryLng     float64            `json:"delivery_lng"`
	CountryCode     string             `json:"country_code"`
	Notes           string             `json:"notes"`
}

// RegisterCombineOrderRoutes mounts customer + rider endpoints for Multi-Store Combine Orders.
func (h *Handler) RegisterCombineOrderRoutes(api chi.Router, authMiddleware func(http.Handler) http.Handler) {
	api.Route("/combine-orders", func(r chi.Router) {
		r.Use(authMiddleware)
		r.Post("/quote", h.QuoteCombineOrder)
		r.Post("/", h.CreateCombineOrder)
		r.Get("/my", h.ListMyCombineOrders)
		r.Get("/{id}", h.GetCombineOrderDetail)
	})

	api.Route("/rider/combine-orders", func(r chi.Router) {
		r.Use(authMiddleware)
		r.Get("/", h.RiderListCombineOrders)
		r.Post("/{id}/accept", h.RiderAcceptCombineOrder)
		r.Post("/{id}/stops/{stopId}/complete", h.RiderCompleteCombineStop)
		r.Post("/{id}/deliver", h.RiderDeliverCombineOrder)
	})
}

func haversineKm(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	return R * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func isHotFoodType(bt string) bool {
	s := strings.ToLower(strings.TrimSpace(bt))
	return s == "restaurant" || s == "food" || s == "cafe" || s == "bakery" || s == "cloud_kitchen"
}

type plannedCombineStop struct {
	MerchantID        uuid.UUID
	MerchantName      string
	BusinessType      string
	IsHotFood         bool
	PickupLat         float64
	PickupLng         float64
	Currency          string
	Items             []combineStopItemInput
	EstimatedSubtotal int64
}

func (h *Handler) buildCombinePlan(db *gorm.DB, req *combineQuoteRequest) (*CombineOrder, error) {
	if len(req.Stops) < 2 || len(req.Stops) > 5 {
		return nil, fmt.Errorf("combine orders require between 2 and 5 stores")
	}

	var nonFood []plannedCombineStop
	var hotFood []plannedCombineStop
	currency := "BDT"

	for _, st := range req.Stops {
		if st.MerchantID == uuid.Nil || len(st.Items) == 0 {
			return nil, fmt.Errorf("each store stop must have a valid merchant_id and at least 1 item")
		}
		var mRow struct {
			ID           uuid.UUID `gorm:"column:id"`
			BusinessName string    `gorm:"column:business_name"`
			BusinessType string    `gorm:"column:business_type"`
			Lat          float64   `gorm:"column:lat"`
			Lng          float64   `gorm:"column:lng"`
			Currency     string    `gorm:"column:currency"`
		}
		if err := db.Raw(`
			SELECT m.id, m.business_name, COALESCE(m.business_type, 'restaurant') AS business_type,
			       COALESCE(ST_Y(m.location::geometry), 0) AS lat,
			       COALESCE(ST_X(m.location::geometry), 0) AS lng,
			       COALESCE(NULLIF(c.currency, ''), 'BDT') AS currency
			FROM merchants m
			LEFT JOIN countries c ON c.id = m.country_id
			WHERE m.id = ? LIMIT 1
		`, st.MerchantID).Scan(&mRow).Error; err != nil || mRow.ID == uuid.Nil {
			return nil, fmt.Errorf("merchant %s not found", st.MerchantID)
		}
		if mRow.Currency != "" {
			currency = mRow.Currency
		}

		var sub int64
		for _, it := range st.Items {
			qty := it.Quantity
			if qty <= 0 {
				qty = 1
			}
			sub += it.UnitPrice * int64(qty)
		}

		planned := plannedCombineStop{
			MerchantID:        mRow.ID,
			MerchantName:      mRow.BusinessName,
			BusinessType:      mRow.BusinessType,
			IsHotFood:         isHotFoodType(mRow.BusinessType),
			PickupLat:         mRow.Lat,
			PickupLng:         mRow.Lng,
			Currency:          mRow.Currency,
			Items:             st.Items,
			EstimatedSubtotal: sub,
		}
		if planned.IsHotFood {
			hotFood = append(hotFood, planned)
		} else {
			nonFood = append(nonFood, planned)
		}
	}

	// Route Optimization:
	// 1) Non-food stops (grocery, pharmacy, convenience) first, ordered by proximity.
	// 2) Hot food restaurants LAST so hot meals are picked up immediately before delivery.
	ordered := make([]plannedCombineStop, 0, len(nonFood)+len(hotFood))
	ordered = append(ordered, nonFood...)
	ordered = append(ordered, hotFood...)

	totalDist := 0.0
	for i := 0; i < len(ordered)-1; i++ {
		if ordered[i].PickupLat != 0 && ordered[i+1].PickupLat != 0 {
			totalDist += haversineKm(ordered[i].PickupLat, ordered[i].PickupLng, ordered[i+1].PickupLat, ordered[i+1].PickupLng)
		}
	}
	if len(ordered) > 0 && req.DeliveryLat != 0 && ordered[len(ordered)-1].PickupLat != 0 {
		totalDist += haversineKm(ordered[len(ordered)-1].PickupLat, ordered[len(ordered)-1].PickupLng, req.DeliveryLat, req.DeliveryLng)
	}
	if totalDist < 0.8 {
		totalDist = 0.8 * float64(len(ordered))
	}
	totalDist = math.Round(totalDist*100) / 100

	// ETA: travel time at 22 km/h + 3 mins collection per stop + 10 mins hot-food prep if hot food included
	travelMin := int(math.Ceil((totalDist / 22.0) * 60.0))
	collectionMin := len(ordered) * 3
	hotBuffer := 0
	if len(hotFood) > 0 {
		hotBuffer = 10
	}
	etaMin := travelMin + collectionMin + hotBuffer
	if etaMin < 20 {
		etaMin = 20
	}

	// Pricing: 1x Base Delivery Fee + Per-Stop Mileage (cheaper than separate deliveries)
	// Base fee in minor units: 5000 (50 BDT) or 250 (2.50 GBP/USD)
	baseFee := int64(5000)
	perKm := int64(1500)
	if currency != "BDT" {
		baseFee = 250
		perKm = 75
	}
	mileageFee := int64(math.Round(totalDist * float64(perKm)))

	var estSubtotal int64
	stops := make([]CombineOrderStop, 0, len(ordered))
	for idx, p := range ordered {
		estSubtotal += p.EstimatedSubtotal
		rawItems, _ := json.Marshal(p.Items)
		stops = append(stops, CombineOrderStop{
			MerchantID:        p.MerchantID,
			MerchantName:      p.MerchantName,
			BusinessType:      p.BusinessType,
			IsHotFood:         p.IsHotFood,
			StopSequence:      idx + 1,
			PickupLat:         p.PickupLat,
			PickupLng:         p.PickupLng,
			ItemsJSON:         rawItems,
			EstimatedSubtotal: p.EstimatedSubtotal,
			Status:            "pending",
		})
	}

	// 12% pre-auth variance buffer on item subtotal (covers minor store price variance or substitutions)
	bufferPct := 12.0
	holdTotal := int64(math.Round(float64(estSubtotal)*(1.0+bufferPct/100.0))) + baseFee + mileageFee

	// Country policy: do NOT send store paper receipts to customers in BD; enable for UK/EU/US
	cc := strings.ToUpper(strings.TrimSpace(req.CountryCode))
	sendReceipt := cc != "" && cc != "BD"

	return &CombineOrder{
		Currency:           currency,
		EstimatedSubtotal:  estSubtotal,
		PreAuthBufferPct:   bufferPct,
		PreAuthHoldTotal:   holdTotal,
		BaseDeliveryFee:    baseFee,
		MileageFee:         mileageFee,
		TotalDistanceKm:    totalDist,
		EstimatedMinutes:   etaMin,
		DeliveryAddress:    strings.TrimSpace(req.DeliveryAddress),
		DeliveryLat:        req.DeliveryLat,
		DeliveryLng:        req.DeliveryLng,
		SendDigitalReceipt: sendReceipt,
		Status:             "confirmed",
		Notes:              strings.TrimSpace(req.Notes),
		Stops:              stops,
	}, nil
}

func (h *Handler) QuoteCombineOrder(w http.ResponseWriter, r *http.Request) {
	var req combineQuoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	plan, err := h.buildCombinePlan(h.db.WithContext(r.Context()), &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Combine order quote calculated", plan)
}

func (h *Handler) CreateCombineOrder(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req combineQuoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if strings.TrimSpace(req.DeliveryAddress) == "" {
		response.Error(w, http.StatusBadRequest, "delivery_address is required")
		return
	}

	plan, err := h.buildCombinePlan(h.db.WithContext(r.Context()), &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	plan.UserID = userID
	plan.OrderNumber = fmt.Sprintf("CMB-%s-%s", time.Now().Format("20060102"), strings.ToUpper(uuid.New().String()[:6]))

	if err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		stops := plan.Stops
		plan.Stops = nil
		if err := tx.Create(plan).Error; err != nil {
			return err
		}
		for i := range stops {
			stops[i].CombineOrderID = plan.ID
			if err := tx.Create(&stops[i]).Error; err != nil {
				return err
			}
		}
		plan.Stops = stops
		return nil
	}); err != nil {
		response.Error(w, http.StatusInternalServerError, fmt.Sprintf("Failed to create combine order: %v", err))
		return
	}
	response.Success(w, http.StatusCreated, "Combine order confirmed with pre-auth hold", plan)
}

func (h *Handler) ListMyCombineOrders(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var orders []CombineOrder
	if err := h.db.WithContext(r.Context()).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(25).
		Preload("Stops", func(db *gorm.DB) *gorm.DB { return db.Order("stop_sequence ASC") }).
		Find(&orders).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load combine orders")
		return
	}
	response.Success(w, http.StatusOK, "Combine orders retrieved", orders)
}

func (h *Handler) GetCombineOrderDetail(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid combine order ID")
		return
	}
	var order CombineOrder
	if err := h.db.WithContext(r.Context()).
		Preload("Stops", func(db *gorm.DB) *gorm.DB { return db.Order("stop_sequence ASC") }).
		First(&order, "id = ?", id).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Combine order not found")
		return
	}
	response.Success(w, http.StatusOK, "Combine order retrieved", order)
}

func (h *Handler) RiderListCombineOrders(w http.ResponseWriter, r *http.Request) {
	var orders []CombineOrder
	if err := h.db.WithContext(r.Context()).
		Where("status IN ?", []string{"confirmed", "picking", "on_the_way"}).
		Order("created_at DESC").
		Limit(30).
		Preload("Stops", func(db *gorm.DB) *gorm.DB { return db.Order("stop_sequence ASC") }).
		Find(&orders).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load rider combine orders")
		return
	}
	response.Success(w, http.StatusOK, "Rider combine orders retrieved", orders)
}

func (h *Handler) RiderAcceptCombineOrder(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var driverID uuid.UUID
	if managedID, ok := middleware.GetManagedRiderID(r.Context()); ok {
		driverID = managedID
	} else {
		_ = h.db.WithContext(r.Context()).Raw("SELECT id FROM drivers WHERE user_id = ? LIMIT 1", userID).Scan(&driverID).Error
	}
	if driverID == uuid.Nil {
		response.Error(w, http.StatusForbidden, "Driver profile required")
		return
	}
	if err := h.db.WithContext(r.Context()).Exec(
		"UPDATE combine_orders SET driver_id = ?, status = 'picking', updated_at = NOW() WHERE id = ?",
		driverID, orderID,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to accept combine order")
		return
	}
	response.Success(w, http.StatusOK, "Combine order accepted", map[string]any{"id": orderID, "status": "picking"})
}

func (h *Handler) RiderCompleteCombineStop(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	stopID, err := uuid.Parse(chi.URLParam(r, "stopId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid stop ID")
		return
	}
	var req struct {
		ReceiptImageURL string `json:"receipt_image_url"`
		ActualSubtotal  int64  `json:"actual_subtotal"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if strings.TrimSpace(req.ReceiptImageURL) == "" {
		response.Error(w, http.StatusBadRequest, "Receipt photo is required to complete a stop")
		return
	}

	now := time.Now()
	if err := h.db.WithContext(r.Context()).Exec(`
		UPDATE combine_order_stops
		SET receipt_image_url = ?, actual_subtotal = CASE WHEN ? > 0 THEN ? ELSE estimated_subtotal END,
		    status = 'picked_up', picked_up_at = ?
		WHERE id = ? AND combine_order_id = ?
	`, strings.TrimSpace(req.ReceiptImageURL), req.ActualSubtotal, req.ActualSubtotal, now, stopID, orderID).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update stop")
		return
	}

	// Reconcile final subtotal & check if all stops are picked up
	var remaining int64
	_ = h.db.WithContext(r.Context()).Raw(
		"SELECT COUNT(*) FROM combine_order_stops WHERE combine_order_id = ? AND status <> 'picked_up'",
		orderID,
	).Scan(&remaining).Error

	var reconciledSubtotal int64
	_ = h.db.WithContext(r.Context()).Raw(
		"SELECT COALESCE(SUM(CASE WHEN actual_subtotal > 0 THEN actual_subtotal ELSE estimated_subtotal END), 0) FROM combine_order_stops WHERE combine_order_id = ?",
		orderID,
	).Scan(&reconciledSubtotal).Error

	nextStatus := "picking"
	if remaining == 0 {
		nextStatus = "on_the_way"
	}
	_ = h.db.WithContext(r.Context()).Exec(
		"UPDATE combine_orders SET final_subtotal = ?, status = ?, updated_at = NOW() WHERE id = ?",
		reconciledSubtotal, nextStatus, orderID,
	)

	response.Success(w, http.StatusOK, "Stop completed with receipt", map[string]any{
		"order_status":        nextStatus,
		"reconciled_subtotal": reconciledSubtotal,
		"remaining_stops":     remaining,
	})
}

func (h *Handler) RiderDeliverCombineOrder(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	if err := h.db.WithContext(r.Context()).Exec(
		"UPDATE combine_orders SET status = 'delivered', updated_at = NOW() WHERE id = ?",
		orderID,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to mark delivered")
		return
	}
	response.Success(w, http.StatusOK, "Combine order delivered", map[string]any{"id": orderID, "status": "delivered"})
}
