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

func (h *Handler) RegisterPhase4SubscriptionRoutes(api chi.Router, authMw, optMw func(http.Handler) http.Handler) {
	api.With(optMw).Get("/subscriptions/catalog", h.ListSubscriptionCatalog)

	api.Route("/subscriptions/boxes", func(sub chi.Router) {
		sub.Use(authMw)
		sub.Get("/", h.ListMySubscriptionBoxes)
		sub.Post("/", h.CreateSubscriptionBox)
		sub.Patch("/{id}/status", h.ToggleSubscriptionBoxStatus)
		sub.Post("/{id}/skip", h.ToggleSubscriptionSkipDate)
		sub.Put("/{id}/items", h.SwapSubscriptionBoxItem)
		sub.Post("/{id}/trigger-now", h.TriggerSubscriptionBoxNow)
	})
}

func (h *Handler) RegisterPhase4MerchantSubscriptionRoutes(p chi.Router) {
	p.Get("/my/subscription-boxes", h.MerchantListSubscriptionBoxes)
}

func (h *Handler) RegisterPhase4AdminSubscriptionRoutes(p chi.Router) {
	p.Get("/subscription-boxes", h.AdminListSubscriptionBoxes)
}

func calcNextDelivery(freq string) time.Time {
	now := time.Now().UTC()
	switch strings.ToLower(strings.TrimSpace(freq)) {
	case "weekly":
		return now.AddDate(0, 0, 7)
	case "biweekly":
		return now.AddDate(0, 0, 14)
	case "monthly":
		return now.AddDate(0, 1, 0)
	default:
		return now.AddDate(0, 0, 1)
	}
}

// ── Public Catalog for Subscription Box Builder & Item Swap ─────────

func (h *Handler) ListSubscriptionCatalog(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	merchantID := strings.TrimSpace(r.URL.Query().Get("merchant_id"))
	sql := `
		SELECT p.id, p.merchant_id, COALESCE(m.business_name, 'Store') AS merchant_name,
		       COALESCE(m.business_type, 'grocery') AS business_type,
		       p.name, p.name_bn, p.price, COALESCE(p.image_urls[1], '') AS image_url,
		       COALESCE(array_to_json(p.allergens), '[]')::text AS allergens_json
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id
		WHERE p.deleted_at IS NULL AND COALESCE(p.is_available, true) = true
		  AND m.deleted_at IS NULL`
	args := []interface{}{}
	if merchantID != "" {
		if mid, err := uuid.Parse(merchantID); err == nil {
			sql += ` AND p.merchant_id = ?`
			args = append(args, mid)
		}
	}
	if q != "" {
		like := "%" + q + "%"
		sql += ` AND (p.name ILIKE ? OR COALESCE(p.name_bn,'') ILIKE ? OR m.business_name ILIKE ?)`
		args = append(args, like, like, like)
	}
	sql += ` ORDER BY COALESCE(p.is_featured, false) DESC, p.name ASC LIMIT 60`

	var rows []struct {
		ID            uuid.UUID `json:"id"`
		MerchantID    uuid.UUID `json:"merchant_id"`
		MerchantName  string    `json:"merchant_name"`
		BusinessType  string    `json:"business_type"`
		Name          string    `json:"name"`
		NameBn        *string   `json:"name_bn"`
		Price         int64     `json:"-"`
		PriceBDT      float64   `json:"price_bdt"`
		ImageURL      string    `json:"image_url"`
		AllergensJSON string    `json:"-" gorm:"column:allergens_json"`
		Allergens     []string  `json:"allergens" gorm:"-"`
	}
	_ = h.db.WithContext(r.Context()).Raw(sql, args...).Scan(&rows)
	for i := range rows {
		rows[i].PriceBDT = float64(rows[i].Price) / 100.0
		rows[i].Allergens = parseJSONStringSlice(rows[i].AllergensJSON)
	}
	response.Success(w, http.StatusOK, "Subscription box catalog", rows)
}

func (h *Handler) ListMySubscriptionBoxes(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var boxes []struct {
		ID                     uuid.UUID       `json:"id"`
		MerchantID             *uuid.UUID      `json:"merchant_id"`
		MerchantName           string          `json:"merchant_name"`
		Name                   string          `json:"name"`
		BoxType                string          `json:"box_type"`
		Frequency              string          `json:"frequency"`
		DeliveryAddress        *string         `json:"delivery_address"`
		DeliverySlot           *string         `json:"delivery_slot"`
		PricePerDelivery       int64           `json:"-"`
		PricePerDeliveryBDT    float64         `json:"price_per_delivery_bdt"`
		PaymentMethod          *string         `json:"payment_method"`
		IsActive               bool            `json:"is_active"`
		NextDeliveryAt         *time.Time      `json:"next_delivery_at"`
		SkippedDates           json.RawMessage `json:"skipped_dates"`
		AutoReplenishThreshold int             `json:"auto_replenish_threshold"`
		PausedReason           *string         `json:"paused_reason"`
		TotalDeliveries        int             `json:"total_deliveries"`
		CreatedAt              time.Time       `json:"created_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT sb.id, sb.merchant_id, COALESCE(m.business_name, 'KAZI Essentials') AS merchant_name,
		       sb.name, sb.box_type, sb.frequency, sb.delivery_address, sb.delivery_slot,
		       sb.price_per_delivery, sb.payment_method, sb.is_active, sb.next_delivery_at,
		       COALESCE(sb.skipped_dates, '[]'::jsonb) AS skipped_dates,
		       COALESCE(sb.auto_replenish_threshold, 0) AS auto_replenish_threshold,
		       sb.paused_reason, sb.total_deliveries, sb.created_at
		FROM subscription_boxes sb
		LEFT JOIN merchants m ON m.id = sb.merchant_id
		WHERE sb.user_id = ?
		ORDER BY sb.is_active DESC, sb.created_at DESC`, uid,
	).Scan(&boxes)

	type boxItem struct {
		ID          uuid.UUID  `json:"id"`
		ProductID   *uuid.UUID `json:"product_id"`
		ProductName string     `json:"product_name"`
		Quantity    int        `json:"quantity"`
		UnitPrice   int64      `json:"-"`
		UnitBDT     float64    `json:"unit_price_bdt"`
		IsSwappable bool       `json:"is_swappable"`
	}

	out := make([]map[string]interface{}, 0, len(boxes))
	for _, b := range boxes {
		var items []boxItem
		_ = h.db.WithContext(r.Context()).Raw(`
			SELECT id, product_id, product_name, quantity, unit_price, is_swappable
			FROM subscription_box_items WHERE subscription_box_id = ? ORDER BY created_at ASC`, b.ID,
		).Scan(&items)
		for i := range items {
			items[i].UnitBDT = float64(items[i].UnitPrice) / 100.0
		}
		out = append(out, map[string]interface{}{
			"id":                       b.ID,
			"merchant_id":              b.MerchantID,
			"merchant_name":            b.MerchantName,
			"name":                     b.Name,
			"box_type":                 b.BoxType,
			"frequency":                b.Frequency,
			"delivery_address":         b.DeliveryAddress,
			"delivery_slot":            b.DeliverySlot,
			"price_per_delivery_bdt":   float64(b.PricePerDelivery) / 100.0,
			"payment_method":           b.PaymentMethod,
			"is_active":                b.IsActive,
			"next_delivery_at":         b.NextDeliveryAt,
			"skipped_dates":            b.SkippedDates,
			"auto_replenish_threshold": b.AutoReplenishThreshold,
			"paused_reason":            b.PausedReason,
			"total_deliveries":         b.TotalDeliveries,
			"created_at":               b.CreatedAt,
			"items":                    items,
		})
	}
	response.Success(w, http.StatusOK, "My subscription boxes", out)
}

func (h *Handler) CreateSubscriptionBox(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		Name                   string `json:"name"`
		BoxType                string `json:"box_type"`  // daily_milk | grocery | water | meal_box | essentials
		Frequency              string `json:"frequency"` // daily | weekly | biweekly | monthly
		DeliveryAddress        string `json:"delivery_address"`
		DeliverySlot           string `json:"delivery_slot"`
		PaymentMethod          string `json:"payment_method"` // wallet | cod
		AutoReplenishThreshold int    `json:"auto_replenish_threshold"`
		Items                  []struct {
			ProductID string `json:"product_id"`
			Quantity  int    `json:"quantity"`
		} `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" || len(req.Items) == 0 {
		response.Error(w, http.StatusBadRequest, "বক্সের নাম ও অন্তত ১টি প্রোডাক্ট নির্বাচন করুন")
		return
	}
	freq := strings.ToLower(strings.TrimSpace(req.Frequency))
	switch freq {
	case "daily", "weekly", "biweekly", "monthly":
	default:
		freq = "weekly"
	}
	pay := strings.ToLower(strings.TrimSpace(req.PaymentMethod))
	if pay != "cod" {
		pay = "wallet"
	}
	boxType := strings.TrimSpace(req.BoxType)
	if boxType == "" {
		boxType = freq
	}

	var boxID uuid.UUID
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var merchantID *uuid.UUID
		var totalPaisa int64
		type resolvedItem struct {
			ProductID uuid.UUID
			Name      string
			Price     int64
			Qty       int
		}
		resolved := make([]resolvedItem, 0, len(req.Items))
		for _, it := range req.Items {
			pid, err := uuid.Parse(strings.TrimSpace(it.ProductID))
			if err != nil || it.Quantity <= 0 {
				return fmt.Errorf("অবৈধ প্রোডাক্ট বা পরিমাণ")
			}
			var prod struct {
				ID         uuid.UUID
				MerchantID uuid.UUID
				Name       string
				Price      int64
			}
			if err := tx.Raw(`SELECT id, merchant_id, name, price FROM products WHERE id = ? LIMIT 1`, pid).Scan(&prod).Error; err != nil || prod.ID == uuid.Nil {
				return fmt.Errorf("প্রোডাক্ট পাওয়া যায়নি")
			}
			if merchantID == nil {
				m := prod.MerchantID
				merchantID = &m
			}
			totalPaisa += prod.Price * int64(it.Quantity)
			resolved = append(resolved, resolvedItem{ProductID: prod.ID, Name: prod.Name, Price: prod.Price, Qty: it.Quantity})
		}

		boxID = uuid.New()
		nextAt := calcNextDelivery(freq)
		if err := tx.Exec(`
			INSERT INTO subscription_boxes
				(id, user_id, merchant_id, name, box_type, frequency, delivery_address, delivery_slot, price_per_delivery, payment_method, is_active, next_delivery_at, auto_replenish_threshold)
			VALUES (?, ?, ?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), ?, ?, true, ?, ?)`,
			boxID, uid, merchantID, strings.TrimSpace(req.Name), boxType, freq,
			strings.TrimSpace(req.DeliveryAddress), strings.TrimSpace(req.DeliverySlot),
			totalPaisa, pay, nextAt, req.AutoReplenishThreshold,
		).Error; err != nil {
			return err
		}

		for _, ri := range resolved {
			if err := tx.Exec(`
				INSERT INTO subscription_box_items (id, subscription_box_id, product_id, product_name, quantity, unit_price, is_swappable)
				VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, true)`,
				boxID, ri.ProductID, ri.Name, ri.Qty, ri.Price,
			).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if txErr != nil {
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Subscription box activated!", map[string]interface{}{"id": boxID})
}

func (h *Handler) ToggleSubscriptionBoxStatus(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid box ID")
		return
	}
	var req struct {
		IsActive     bool   `json:"is_active"`
		PausedReason string `json:"paused_reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE subscription_boxes
		SET is_active = ?, paused_reason = CASE WHEN ? = false THEN NULLIF(?, '') ELSE NULL END, updated_at = now()
		WHERE id = ? AND user_id = ?`,
		req.IsActive, req.IsActive, strings.TrimSpace(req.PausedReason), id, uid,
	)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Subscription box not found")
		return
	}
	response.Success(w, http.StatusOK, "Subscription status updated", nil)
}

func (h *Handler) ToggleSubscriptionSkipDate(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid box ID")
		return
	}
	var req struct {
		SkipDate string `json:"skip_date"` // YYYY-MM-DD
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.SkipDate) == "" {
		response.Error(w, http.StatusBadRequest, "Valid skip_date (YYYY-MM-DD) required")
		return
	}
	dStr := strings.TrimSpace(req.SkipDate)
	if _, err := time.Parse("2006-01-02", dStr); err != nil {
		response.Error(w, http.StatusBadRequest, "Date must be YYYY-MM-DD")
		return
	}

	var updatedList []string
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var box struct {
			ID           uuid.UUID
			SkippedDates json.RawMessage
		}
		if err := tx.Raw(`SELECT id, COALESCE(skipped_dates, '[]'::jsonb) AS skipped_dates FROM subscription_boxes WHERE id = ? AND user_id = ? FOR UPDATE`, id, uid).Scan(&box).Error; err != nil || box.ID == uuid.Nil {
			return fmt.Errorf("subscription box not found")
		}
		var dates []string
		_ = json.Unmarshal(box.SkippedDates, &dates)
		foundIdx := -1
		for i, existing := range dates {
			if existing == dStr {
				foundIdx = i
				break
			}
		}
		if foundIdx >= 0 {
			dates = append(dates[:foundIdx], dates[foundIdx+1:]...)
		} else {
			dates = append(dates, dStr)
		}
		b, _ := json.Marshal(dates)
		updatedList = dates
		return tx.Exec(`UPDATE subscription_boxes SET skipped_dates = ?::jsonb, updated_at = now() WHERE id = ?`, string(b), id).Error
	})
	if txErr != nil {
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusOK, "Delivery calendar updated", map[string]interface{}{"skipped_dates": updatedList})
}

func (h *Handler) SwapSubscriptionBoxItem(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	boxID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid box ID")
		return
	}
	var req struct {
		BoxItemID    string `json:"box_item_id"`
		SwapItemID   string `json:"swap_item_id"`
		NewProductID string `json:"new_product_id"`
		Quantity     int    `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	rawItemID := strings.TrimSpace(req.BoxItemID)
	if rawItemID == "" {
		rawItemID = strings.TrimSpace(req.SwapItemID)
	}
	itemID, err1 := uuid.Parse(rawItemID)
	newProdID, err2 := uuid.Parse(strings.TrimSpace(req.NewProductID))
	if err1 != nil || err2 != nil {
		response.Error(w, http.StatusBadRequest, "Valid box_item_id and new_product_id required")
		return
	}
	if req.Quantity <= 0 {
		req.Quantity = 1
	}

	var newTotalBDT float64
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var box struct {
			ID uuid.UUID
		}
		if err := tx.Raw(`SELECT id FROM subscription_boxes WHERE id = ? AND user_id = ? FOR UPDATE`, boxID, uid).Scan(&box).Error; err != nil || box.ID == uuid.Nil {
			return fmt.Errorf("subscription box not found")
		}
		var prod struct {
			ID    uuid.UUID
			Name  string
			Price int64
		}
		if err := tx.Raw(`SELECT id, name, price FROM products WHERE id = ? LIMIT 1`, newProdID).Scan(&prod).Error; err != nil || prod.ID == uuid.Nil {
			return fmt.Errorf("replacement product not found")
		}
		res := tx.Exec(`
			UPDATE subscription_box_items
			SET product_id = ?, product_name = ?, quantity = ?, unit_price = ?
			WHERE id = ? AND subscription_box_id = ?`,
			prod.ID, prod.Name, req.Quantity, prod.Price, itemID, boxID,
		)
		if res.Error != nil || res.RowsAffected == 0 {
			return fmt.Errorf("subscription item not found")
		}
		var sumPaisa int64
		_ = tx.Raw(`SELECT COALESCE(SUM(unit_price * quantity), 0) FROM subscription_box_items WHERE subscription_box_id = ?`, boxID).Scan(&sumPaisa)
		newTotalBDT = float64(sumPaisa) / 100.0
		return tx.Exec(`UPDATE subscription_boxes SET price_per_delivery = ?, updated_at = now() WHERE id = ?`, sumPaisa, boxID).Error
	})
	if txErr != nil {
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusOK, "Box item swapped successfully", map[string]interface{}{"price_per_delivery_bdt": newTotalBDT})
}

func (h *Handler) TriggerSubscriptionBoxNow(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	boxID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid box ID")
		return
	}
	var createdOrderID uuid.UUID
	var orderNumber string
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var box struct {
			ID               uuid.UUID
			MerchantID       *uuid.UUID
			Name             string
			Frequency        string
			DeliveryAddress  *string
			PricePerDelivery int64
			PaymentMethod    *string
		}
		if err := tx.Raw(`
			SELECT id, merchant_id, name, frequency, delivery_address, price_per_delivery, payment_method
			FROM subscription_boxes WHERE id = ? AND user_id = ? FOR UPDATE`, boxID, uid,
		).Scan(&box).Error; err != nil || box.ID == uuid.Nil || box.MerchantID == nil {
			return fmt.Errorf("সাবস্ক্রিপশন বক্স পাওয়া যায়নি")
		}
		var items []struct {
			ProductID   uuid.UUID
			ProductName string
			Quantity    int
			UnitPrice   int64
		}
		_ = tx.Raw(`
			SELECT product_id, product_name, quantity, unit_price
			FROM subscription_box_items WHERE subscription_box_id = ? AND product_id IS NOT NULL`, box.ID,
		).Scan(&items)
		if len(items) == 0 {
			return fmt.Errorf("বক্সে কোনো ভ্যালিড প্রোডাক্ট নেই")
		}

		var totalPaisa int64
		for _, it := range items {
			totalPaisa += it.UnitPrice * int64(it.Quantity)
		}
		payMethod := "wallet"
		if box.PaymentMethod != nil && *box.PaymentMethod == "cod" {
			payMethod = "cod"
		}
		payStatus := "pending"
		if payMethod == "wallet" {
			walID, walBal, err := ensureWalletRowTx(tx, uid)
			if err != nil {
				return err
			}
			if walBal < totalPaisa {
				return fmt.Errorf("অটো-রিপ্লেনিশের জন্য ওয়ালেটে পর্যাপ্ত ব্যালেন্স নেই (প্রয়োজন ৳%.2f)", float64(totalPaisa)/100.0)
			}
			newBal := walBal - totalPaisa
			if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newBal, walID).Error; err != nil {
				return err
			}
			if err := tx.Exec(`
				INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
				VALUES (gen_random_uuid(), ?, 'debit', ?, ?, 'subscription_box', ?, ?, now())`,
				walID, totalPaisa, newBal, box.ID, fmt.Sprintf("Auto-Replenish Box: %s", box.Name),
			).Error; err != nil {
				return err
			}
			payStatus = "paid"
		}

		createdOrderID = uuid.New()
		orderNumber = nextOrderCode()
		addr := "Dhaka Delivery Address"
		if box.DeliveryAddress != nil && strings.TrimSpace(*box.DeliveryAddress) != "" {
			addr = strings.TrimSpace(*box.DeliveryAddress)
		}
		if err := tx.Exec(`
			INSERT INTO orders (id, order_number, user_id, merchant_id, status, order_type, payment_status, payment_method, delivery_address, delivery_note, subtotal, delivery_fee, total_amount, created_at, updated_at)
			VALUES (?, ?, ?, ?, 'pending', 'delivery', ?, ?, ?, ?, ?, 0, ?, now(), now())`,
			createdOrderID, orderNumber, uid, *box.MerchantID, payStatus, payMethod, addr,
			fmt.Sprintf("Subscription Box: %s", box.Name), totalPaisa, totalPaisa,
		).Error; err != nil {
			return err
		}
		for _, it := range items {
			if err := tx.Exec(`
				INSERT INTO order_items (id, order_id, product_id, product_name, quantity, unit_price, total_price)
				VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?)`,
				createdOrderID, it.ProductID, it.ProductName, it.Quantity, it.UnitPrice, it.UnitPrice*int64(it.Quantity),
			).Error; err != nil {
				return err
			}
		}
		if err := awardOrderLoyaltyTx(tx, uid, float64(totalPaisa)/100.0, "subscription_box", createdOrderID, "Subscription Box Replenishment"); err != nil {
			return err
		}
		return tx.Exec(`
			UPDATE subscription_boxes
			SET total_deliveries = total_deliveries + 1, next_delivery_at = ?, updated_at = now()
			WHERE id = ?`, calcNextDelivery(box.Frequency), box.ID,
		).Error
	})
	if txErr != nil {
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusCreated, fmt.Sprintf("অটো-রিপ্লেনিশ অর্ডার #%s পাঠানো হয়েছে!", orderNumber), map[string]interface{}{
		"order_id":     createdOrderID,
		"order_number": orderNumber,
	})
}

func (h *Handler) MerchantListSubscriptionBoxes(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleStaff, merchantFixRoleAdmin) {
		return
	}
	var rows []struct {
		ID               uuid.UUID  `json:"id"`
		Name             string     `json:"name"`
		Frequency        string     `json:"frequency"`
		CustomerName     string     `json:"customer_name"`
		CustomerPhone    string     `json:"customer_phone"`
		PricePerDelivery int64      `json:"-"`
		PriceBDT         float64    `json:"price_per_delivery_bdt"`
		IsActive         bool       `json:"is_active"`
		TotalDeliveries  int        `json:"total_deliveries"`
		NextDeliveryAt   *time.Time `json:"next_delivery_at"`
		PausedReason     *string    `json:"paused_reason"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT sb.id, sb.name, sb.frequency, COALESCE(u.full_name, 'Subscriber') AS customer_name,
		       COALESCE(u.phone, '') AS customer_phone, sb.price_per_delivery, sb.is_active,
		       sb.total_deliveries, sb.next_delivery_at, sb.paused_reason
		FROM subscription_boxes sb
		JOIN users u ON u.id = sb.user_id
		WHERE sb.merchant_id = ?
		ORDER BY sb.is_active DESC, sb.created_at DESC LIMIT 80`, acc.MerchantID,
	).Scan(&rows)
	mrr := 0.0
	activeCnt := 0
	for i := range rows {
		rows[i].PriceBDT = float64(rows[i].PricePerDelivery) / 100.0
		if rows[i].IsActive {
			activeCnt++
			mult := 4.0
			switch rows[i].Frequency {
			case "daily":
				mult = 30.0
			case "biweekly":
				mult = 2.0
			case "monthly":
				mult = 1.0
			}
			mrr += rows[i].PriceBDT * mult
		}
	}
	response.Success(w, http.StatusOK, "Merchant subscriber boxes", map[string]interface{}{
		"active_count":      activeCnt,
		"estimated_mrr_bdt": math.Round(mrr*100) / 100,
		"boxes":             rows,
	})
}

func (h *Handler) AdminListSubscriptionBoxes(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ID               uuid.UUID  `json:"id"`
		Name             string     `json:"name"`
		MerchantName     string     `json:"merchant_name"`
		CustomerName     string     `json:"customer_name"`
		Frequency        string     `json:"frequency"`
		PricePerDelivery int64      `json:"-"`
		PriceBDT         float64    `json:"price_per_delivery_bdt"`
		IsActive         bool       `json:"is_active"`
		TotalDeliveries  int        `json:"total_deliveries"`
		PausedReason     *string    `json:"paused_reason"`
		NextDeliveryAt   *time.Time `json:"next_delivery_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT sb.id, sb.name, COALESCE(m.business_name, 'Essentials') AS merchant_name,
		       COALESCE(u.full_name, 'User') AS customer_name, sb.frequency, sb.price_per_delivery,
		       sb.is_active, sb.total_deliveries, sb.paused_reason, sb.next_delivery_at
		FROM subscription_boxes sb
		LEFT JOIN merchants m ON m.id = sb.merchant_id
		LEFT JOIN users u ON u.id = sb.user_id
		ORDER BY sb.is_active DESC, sb.created_at DESC LIMIT 120`,
	).Scan(&rows)
	activeCnt := 0
	pausedCnt := 0
	mrr := 0.0
	for i := range rows {
		rows[i].PriceBDT = float64(rows[i].PricePerDelivery) / 100.0
		if rows[i].IsActive {
			activeCnt++
			mult := 4.0
			switch rows[i].Frequency {
			case "daily":
				mult = 30.0
			case "biweekly":
				mult = 2.0
			case "monthly":
				mult = 1.0
			}
			mrr += rows[i].PriceBDT * mult
		} else {
			pausedCnt++
		}
	}
	// Automation analytics from the last 30 days of worker runs (zeros when the table is not migrated yet).
	var runStats struct {
		Ordered int `gorm:"column:ordered"`
		Skipped int `gorm:"column:skipped"`
		Failed  int `gorm:"column:failed"`
		Paused  int `gorm:"column:paused"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT COUNT(*) FILTER (WHERE status = 'ordered') AS ordered,
		       COUNT(*) FILTER (WHERE status = 'skipped') AS skipped,
		       COUNT(*) FILTER (WHERE status = 'failed')  AS failed,
		       COUNT(*) FILTER (WHERE status = 'paused')  AS paused
		FROM subscription_runs WHERE created_at > now() - interval '30 days'`).Scan(&runStats)
	var reasons []struct {
		Reason string `json:"reason" gorm:"column:reason"`
		Count  int    `json:"count" gorm:"column:cnt"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT COALESCE(NULLIF(split_part(paused_reason, ':', 1), ''), 'unknown') AS reason, COUNT(*) AS cnt
		FROM subscription_boxes WHERE is_active = false AND paused_reason IS NOT NULL
		GROUP BY 1 ORDER BY cnt DESC LIMIT 6`).Scan(&reasons)
	attempts := runStats.Ordered + runStats.Failed
	failureRate := 0.0
	if attempts > 0 {
		failureRate = math.Round(float64(runStats.Failed)/float64(attempts)*1000) / 10
	}
	churnBase := activeCnt + runStats.Paused
	churnRate := 0.0
	if churnBase > 0 {
		churnRate = math.Round(float64(runStats.Paused)/float64(churnBase)*1000) / 10
	}
	response.Success(w, http.StatusOK, "Platform subscription boxes", map[string]interface{}{
		"active_count":      activeCnt,
		"paused_churn_risk": pausedCnt,
		"estimated_mrr_bdt": math.Round(mrr*100) / 100,
		"analytics": map[string]interface{}{
			"runs_30d":         runStats,
			"failure_rate_pct": failureRate,
			"churn_rate_pct":   churnRate,
			"pause_reasons":    reasons,
		},
		"boxes": rows,
	})
}
