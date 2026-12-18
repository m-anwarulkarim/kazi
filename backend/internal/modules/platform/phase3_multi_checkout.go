// phase3_multi_checkout.go handles automatic coupon discovery, multi-merchant checkout, and post-order quick edits.
package platform

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/auth"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

func (h *Handler) FindBestCoupon(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		Subtotal    float64  `json:"subtotal"`
		DeliveryFee float64  `json:"delivery_fee"`
		MerchantIDs []string `json:"merchant_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Subtotal <= 0 {
		response.Error(w, http.StatusBadRequest, "Valid subtotal required")
		return
	}
	subtotalPaisa := int64(math.Round(req.Subtotal * 100))
	deliveryPaisa := int64(math.Round(math.Max(0, req.DeliveryFee) * 100))

	var rows []struct {
		ID             uuid.UUID
		Code           string
		Title          string
		TitleBn        *string
		Type           string
		Value          int64
		MaxDiscount    *int64
		MinOrderAmount *int64
		MaxUsesTotal   *int
		MaxUsesPerUser *int
		UsedCount      int
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT id, code, title, title_bn, COALESCE(type, 'fixed') AS type, value,
		       max_discount, min_order_amount, max_uses_total, max_uses_per_user, COALESCE(used_count, 0) AS used_count
		FROM coupons
		WHERE COALESCE(is_active, true) = true
		  AND starts_at <= now()
		  AND expires_at >= now()`).Scan(&rows)

	type candidate struct {
		ID         uuid.UUID `json:"id"`
		Code       string    `json:"code"`
		Title      string    `json:"title"`
		TitleBn    *string   `json:"title_bn,omitempty"`
		Type       string    `json:"type"`
		SavingsBDT float64   `json:"savings_bdt"`
	}
	eligible := make([]candidate, 0)
	for _, c := range rows {
		if c.MaxUsesTotal != nil && c.UsedCount >= *c.MaxUsesTotal {
			continue
		}
		if c.MinOrderAmount != nil && subtotalPaisa < *c.MinOrderAmount {
			continue
		}
		if uid != uuid.Nil && c.MaxUsesPerUser != nil && *c.MaxUsesPerUser > 0 {
			var myUses int64
			_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM coupon_usages WHERE coupon_id = ? AND user_id = ?`, c.ID, uid).Scan(&myUses)
			if int(myUses) >= *c.MaxUsesPerUser {
				continue
			}
		}

		var savPaisa int64
		switch c.Type {
		case "percentage":
			// Support both basis-point values (e.g. 1500 = 15%) and legacy plain percent (e.g. 15 = 15%).
			if c.Value > 100 {
				savPaisa = (subtotalPaisa * c.Value) / 10000
			} else {
				savPaisa = (subtotalPaisa * c.Value) / 100
			}
			if c.MaxDiscount != nil && *c.MaxDiscount > 0 && savPaisa > *c.MaxDiscount {
				savPaisa = *c.MaxDiscount
			}
		case "fixed":
			savPaisa = minInt64(subtotalPaisa, c.Value)
		case "free_delivery":
			savPaisa = deliveryPaisa
		}
		if savPaisa <= 0 {
			continue
		}
		eligible = append(eligible, candidate{
			ID:         c.ID,
			Code:       c.Code,
			Title:      c.Title,
			TitleBn:    c.TitleBn,
			Type:       c.Type,
			SavingsBDT: math.Round(float64(savPaisa)) / 100.0,
		})
	}
	sort.Slice(eligible, func(i, j int) bool {
		return eligible[i].SavingsBDT > eligible[j].SavingsBDT
	})
	var best interface{}
	bestSavings := 0.0
	if len(eligible) > 0 {
		best = eligible[0]
		bestSavings = eligible[0].SavingsBDT
	}
	response.Success(w, http.StatusOK, "Best coupon computed", map[string]interface{}{
		"best_coupon":      best,
		"savings_bdt":      bestSavings,
		"eligible_coupons": eligible,
	})
}

// â”€â”€ 3. Multi-Merchant Unified Checkout â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€

func nextOrderCode() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return fmt.Sprintf("KZ-%s-%s", time.Now().Format("0102"), strings.ToUpper(hex.EncodeToString(b)))
}

func (h *Handler) MultiMerchantCheckout(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		Merchants []struct {
			MerchantID      string  `json:"merchant_id"`
			OrderType       string  `json:"order_type"` // delivery | pickup | dine_in
			DeliveryFeeBDT  float64 `json:"delivery_fee_bdt"`
			TipBDT          float64 `json:"tip_bdt"`
			DeliveryNote    string  `json:"delivery_note"`
			TableNumber     string  `json:"table_number"`
			CurbsideVehicle string  `json:"curbside_vehicle"`
			Items           []struct {
				ProductID string `json:"product_id"`
				Quantity  int    `json:"quantity"`
			} `json:"items"`
		} `json:"merchants"`
		DeliveryAddress string  `json:"delivery_address"`
		DeliveryLat     float64 `json:"delivery_lat"`
		DeliveryLng     float64 `json:"delivery_lng"`
		PaymentMethod   string  `json:"payment_method"` // cod | wallet | bkash | nagad | card | stripe | apple_pay | google_pay
		CouponCode      string  `json:"coupon_code"`
		CustomerName    string  `json:"customer_name"`
		CustomerPhone   string  `json:"customer_phone"`
		CustomerEmail   string  `json:"customer_email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Merchants) == 0 {
		response.Error(w, http.StatusBadRequest, "At least one merchant basket is required")
		return
	}
	// Server-side hard guard: restaurant food orders can never be combined with another restaurant or non-food store.
	if len(req.Merchants) > 1 {
		mids := make([]string, 0, len(req.Merchants))
		for _, m := range req.Merchants {
			mids = append(mids, m.MerchantID)
		}
		if blockMsg := CheckMultiCheckoutFoodIsolation(r.Context(), h.db, mids); blockMsg != "" {
			response.Error(w, http.StatusBadRequest, blockMsg)
			return
		}
	}
	payMethod := strings.ToLower(strings.TrimSpace(req.PaymentMethod))
	switch payMethod {
	case "wallet", "bkash", "nagad", "card", "bnpl", "stripe", "apple_pay", "google_pay":
	default:
		payMethod = "cod"
	}

	var authResp *auth.AuthResponse
	if uid == uuid.Nil {
		// The phone number is unverified: a guest must never spend or borrow against its owner's account.
		if payMethod == "wallet" || payMethod == "bnpl" {
			response.Error(w, http.StatusUnauthorized, "Sign in to pay with wallet or pay later")
			return
		}
		cleanPhone := strings.TrimSpace(req.CustomerPhone)
		if cleanPhone == "" {
			response.Error(w, http.StatusBadRequest, "Phone number is required for guest checkout")
			return
		}
		cleanName := strings.TrimSpace(req.CustomerName)
		if cleanName == "" {
			cleanName = "Guest Customer"
		}
		if h.authService == nil {
			response.Error(w, http.StatusUnauthorized, "Authentication required to place order")
			return
		}
		visitorIP := r.Header.Get("X-Forwarded-For")
		if visitorIP == "" {
			visitorIP = r.RemoteAddr
		}
		guestUser, aResp, gErr := h.authService.GetOrCreateGuestUser(r.Context(), cleanPhone, cleanName, r.UserAgent(), visitorIP)
		if gErr != nil {
			response.Error(w, http.StatusBadRequest, "Could not create guest account: "+gErr.Error())
			return
		}
		uid = guestUser.ID
		authResp = aResp
	}

	groupID := uuid.New()
	type createdOrderSummary struct {
		ID           uuid.UUID `json:"id"`
		OrderNumber  string    `json:"order_number"`
		MerchantID   uuid.UUID `json:"merchant_id"`
		MerchantName string    `json:"merchant_name"`
		TotalBDT     float64   `json:"total_bdt"`
		Status       string    `json:"status"`
	}
	created := make([]createdOrderSummary, 0, len(req.Merchants))
	var grandTotalPaisa int64

	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		type builtItem struct {
			ProductID   uuid.UUID
			ProductName string
			Quantity    int
			UnitPaisa   int64
			TotalPaisa  int64
		}
		type builtMerchantOrder struct {
			MerchantID      uuid.UUID
			MerchantName    string
			CountryCode     string
			Currency        string
			OrderType       string
			SubtotalPaisa   int64
			DeliveryPaisa   int64
			TipPaisa        int64
			DiscountPaisa   int64
			TotalPaisa      int64
			DeliveryNote    string
			TableNumber     string
			CurbsideVehicle string
			Items           []builtItem
		}

		ordersToBuild := make([]builtMerchantOrder, 0, len(req.Merchants))
		allProductIDs := make([]uuid.UUID, 0, 8)
		var combinedSubPaisa int64

		for _, mReq := range req.Merchants {
			mid, err := uuid.Parse(strings.TrimSpace(mReq.MerchantID))
			if err != nil || len(mReq.Items) == 0 {
				return fmt.Errorf("à¦…à¦¬à§ˆà¦§ à¦®à¦¾à¦°à§à¦šà§‡à¦¨à§à¦Ÿ à¦…à¦¥à¦¬à¦¾ à¦–à¦¾à¦²à¦¿ à¦†à¦‡à¦Ÿà§‡à¦® à¦¤à¦¾à¦²à¦¿à¦•à¦¾")
			}
			var mRow struct {
				ID           uuid.UUID
				BusinessName string
				CountryCode  string
				Currency     string
			}
			if err := tx.Raw(`
				SELECT m.id, COALESCE(m.business_name, 'Store') AS business_name,
				       COALESCE(c.code, 'BD') AS country_code, COALESCE(c.currency, 'BDT') AS currency
				FROM merchants m
				LEFT JOIN countries c ON c.id = m.country_id
				WHERE m.id = ? LIMIT 1`, mid).Scan(&mRow).Error; err != nil || mRow.ID == uuid.Nil {
				return fmt.Errorf("à¦®à¦¾à¦°à§à¦šà§‡à¦¨à§à¦Ÿ à¦–à§à¦à¦œà§‡ à¦ªà¦¾à¦“à§Ÿà¦¾ à¦¯à¦¾à§Ÿà¦¨à¦¿")
			}

			oType := strings.ToLower(strings.TrimSpace(mReq.OrderType))
			if oType != "pickup" && oType != "dine_in" {
				oType = "delivery"
			}
			if oType == "delivery" && strings.TrimSpace(req.DeliveryAddress) == "" {
				return fmt.Errorf("à¦¡à§‡à¦²à¦¿à¦­à¦¾à¦°à¦¿ à¦ à¦¿à¦•à¦¾à¦¨à¦¾ à¦†à¦¬à¦¶à§à¦¯à¦•")
			}

			var subPaisa int64
			items := make([]builtItem, 0, len(mReq.Items))
			for _, it := range mReq.Items {
				pid, err := uuid.Parse(strings.TrimSpace(it.ProductID))
				if err != nil || it.Quantity <= 0 {
					return fmt.Errorf("à¦…à¦¬à§ˆà¦§ à¦ªà§à¦°à§‹à¦¡à¦¾à¦•à§à¦Ÿ à¦¬à¦¾ à¦ªà¦°à¦¿à¦®à¦¾à¦£")
				}
				var pRow struct {
					ID          uuid.UUID
					Name        string
					Price       int64
					IsAvailable bool
				}
				if err := tx.Raw(`
					SELECT id, name, price, COALESCE(is_available, true) AS is_available
					FROM products WHERE id = ? AND merchant_id = ? LIMIT 1`, pid, mid,
				).Scan(&pRow).Error; err != nil || pRow.ID == uuid.Nil {
					return fmt.Errorf("à¦ªà§à¦°à§‹à¦¡à¦¾à¦•à§à¦Ÿ %s à¦à¦‡ à¦¦à§‹à¦•à¦¾à¦¨à§‡ à¦ªà¦¾à¦“à§Ÿà¦¾ à¦¯à¦¾à§Ÿà¦¨à¦¿", it.ProductID)
				}
				if !pRow.IsAvailable {
					return fmt.Errorf("%s à¦¬à¦°à§à¦¤à¦®à¦¾à¦¨à§‡ à¦¸à§à¦Ÿà¦•à§‡ à¦¨à§‡à¦‡", pRow.Name)
				}
				lineTotal := pRow.Price * int64(it.Quantity)
				subPaisa += lineTotal
				items = append(items, builtItem{
					ProductID:   pRow.ID,
					ProductName: pRow.Name,
					Quantity:    it.Quantity,
					UnitPaisa:   pRow.Price,
					TotalPaisa:  lineTotal,
				})
				allProductIDs = append(allProductIDs, pRow.ID)
			}

			delPaisa := int64(math.Round(math.Max(0, mReq.DeliveryFeeBDT) * 100))
			if oType != "delivery" {
				delPaisa = 0
			}
			tipPaisa := int64(math.Round(math.Max(0, mReq.TipBDT) * 100))
			combinedSubPaisa += subPaisa

			ordersToBuild = append(ordersToBuild, builtMerchantOrder{
				MerchantID:      mid,
				MerchantName:    mRow.BusinessName,
				CountryCode:     mRow.CountryCode,
				Currency:        mRow.Currency,
				OrderType:       oType,
				SubtotalPaisa:   subPaisa,
				DeliveryPaisa:   delPaisa,
				TipPaisa:        tipPaisa,
				DeliveryNote:    strings.TrimSpace(mReq.DeliveryNote),
				TableNumber:     strings.TrimSpace(mReq.TableNumber),
				CurbsideVehicle: strings.TrimSpace(mReq.CurbsideVehicle),
				Items:           items,
			})
		}

		// Phase 4 Allergen AI Guard server-side hard-block check
		if hardBlock, conflicts, _ := CheckUserAllergenConflicts(r.Context(), tx, uid, allProductIDs); hardBlock && len(conflicts) > 0 {
			parts := make([]string, 0, len(conflicts))
			for _, c := range conflicts {
				parts = append(parts, fmt.Sprintf("%s (%s)", c.ProductName, strings.Join(c.MatchedAllergens, ", ")))
			}
			return fmt.Errorf("ALLERGEN_GUARD_BLOCKED: à¦…à§à¦¯à¦¾à¦²à¦¾à¦°à§à¦œà§‡à¦¨ à¦¸à¦¤à¦°à§à¦•à¦¤à¦¾! à¦†à¦ªà¦¨à¦¾à¦° à¦ªà§à¦°à§‹à¦«à¦¾à¦‡à¦² à¦…à¦¨à§à¦¯à¦¾à§Ÿà§€ à¦¨à¦¿à¦šà§‡à¦° à¦†à¦‡à¦Ÿà§‡à¦®à¦—à§à¦²à§‹à¦¤à§‡ à¦…à§à¦¯à¦¾à¦²à¦¾à¦°à§à¦œà§‡à¦¨ à¦°à§Ÿà§‡à¦›à§‡: %s", strings.Join(parts, "; "))
		}

		// Optional Coupon resolution across combined cart
		var couponID *uuid.UUID
		var couponCode string
		var totalDiscountPaisa int64
		if code := strings.ToUpper(strings.TrimSpace(req.CouponCode)); code != "" {
			var cRow struct {
				ID             uuid.UUID
				Type           string
				Value          int64
				MaxDiscount    *int64
				MinOrderAmount *int64
			}
			if err := tx.Raw(`
				SELECT id, COALESCE(type, 'fixed') AS type, value, max_discount, min_order_amount
				FROM coupons
				WHERE UPPER(code) = ? AND COALESCE(is_active, true) = true AND starts_at <= now() AND expires_at >= now()
				LIMIT 1`, code,
			).Scan(&cRow).Error; err == nil && cRow.ID != uuid.Nil {
				if cRow.MinOrderAmount == nil || combinedSubPaisa >= *cRow.MinOrderAmount {
					switch cRow.Type {
					case "percentage":
						totalDiscountPaisa = (combinedSubPaisa * cRow.Value) / 100
						if cRow.MaxDiscount != nil && *cRow.MaxDiscount > 0 && totalDiscountPaisa > *cRow.MaxDiscount {
							totalDiscountPaisa = *cRow.MaxDiscount
						}
					case "fixed":
						totalDiscountPaisa = minInt64(combinedSubPaisa, cRow.Value)
					}
					cid := cRow.ID
					couponID = &cid
					couponCode = code
				}
			}
		}

		// Distribute coupon discount proportionally & compute totals
		remDisc := totalDiscountPaisa
		for i := range ordersToBuild {
			if totalDiscountPaisa > 0 && combinedSubPaisa > 0 {
				var share int64
				if i == len(ordersToBuild)-1 {
					share = remDisc
				} else {
					share = (totalDiscountPaisa * ordersToBuild[i].SubtotalPaisa) / combinedSubPaisa
					remDisc -= share
				}
				ordersToBuild[i].DiscountPaisa = minInt64(ordersToBuild[i].SubtotalPaisa, share)
			}
			ordersToBuild[i].TotalPaisa = maxInt64(0, ordersToBuild[i].SubtotalPaisa+ordersToBuild[i].DeliveryPaisa+ordersToBuild[i].TipPaisa-ordersToBuild[i].DiscountPaisa)
			grandTotalPaisa += ordersToBuild[i].TotalPaisa
		}

		payStatus := "pending"
		if payMethod == "wallet" {
			walID, walBal, err := ensureWalletRowTx(tx, uid)
			if err != nil {
				return err
			}
			if walBal < grandTotalPaisa {
				return fmt.Errorf("à¦“à§Ÿà¦¾à¦²à§‡à¦Ÿà§‡ à¦ªà¦°à§à¦¯à¦¾à¦ªà§à¦¤ à¦¬à§à¦¯à¦¾à¦²à§‡à¦¨à§à¦¸ à¦¨à§‡à¦‡ (à¦ªà§à¦°à§Ÿà§‹à¦œà¦¨ à§³%.2f)", float64(grandTotalPaisa)/100.0)
			}
			newBal := walBal - grandTotalPaisa
			if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newBal, walID).Error; err != nil {
				return err
			}
			if err := tx.Exec(`
				INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
				VALUES (gen_random_uuid(), ?, 'debit', ?, ?, 'multi_checkout', ?, ?, now())`,
				walID, grandTotalPaisa, newBal, groupID, fmt.Sprintf("Multi-Store Checkout (%d stores)", len(ordersToBuild)),
			).Error; err != nil {
				return err
			}
			payStatus = "paid"
		}

		for _, mo := range ordersToBuild {
			oid := uuid.New()
			ordNum := nextOrderCode()
			if err := tx.Exec(`
				INSERT INTO orders
					(id, order_number, user_id, merchant_id, status, order_type, payment_status, payment_method,
					 country_code, currency, delivery_address, delivery_note, subtotal, delivery_fee, discount_amount, tip_amount, total_amount,
					 coupon_id, promo_code, table_number, curbside_vehicle, checkout_group_id, created_at, updated_at)
				VALUES (?, ?, ?, ?, 'pending', ?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), ?, now(), now())`,
				oid, ordNum, uid, mo.MerchantID, mo.OrderType, payStatus, payMethod,
				mo.CountryCode, mo.Currency, strings.TrimSpace(req.DeliveryAddress), mo.DeliveryNote, mo.SubtotalPaisa, mo.DeliveryPaisa, mo.DiscountPaisa, mo.TipPaisa, mo.TotalPaisa,
				couponID, couponCode, mo.TableNumber, mo.CurbsideVehicle, groupID,
			).Error; err != nil {
				return err
			}
			for _, it := range mo.Items {
				if err := tx.Exec(`
					INSERT INTO order_items (id, order_id, product_id, product_name, quantity, unit_price, total_price)
					VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?)`,
					oid, it.ProductID, it.ProductName, it.Quantity, it.UnitPaisa, it.TotalPaisa,
				).Error; err != nil {
					return err
				}
			}
			if err := tx.Exec(`
				INSERT INTO order_status_history (id, order_id, status, changed_by, changed_by_role, note, created_at)
				VALUES (gen_random_uuid(), ?, 'pending', ?, 'customer', 'Placed via Multi-Merchant Checkout', now())`,
				oid, uid,
			).Error; err != nil {
				return err
			}

			created = append(created, createdOrderSummary{
				ID:           oid,
				OrderNumber:  ordNum,
				MerchantID:   mo.MerchantID,
				MerchantName: mo.MerchantName,
				TotalBDT:     float64(mo.TotalPaisa) / 100.0,
				Status:       "pending",
			})
		}

		if couponID != nil && len(created) > 0 {
			if err := tx.Exec(`UPDATE coupons SET used_count = COALESCE(used_count, 0) + 1 WHERE id = ?`, *couponID).Error; err != nil {
				return err
			}
			if err := tx.Exec(`
				INSERT INTO coupon_usages (id, coupon_id, user_id, order_id, discount_amount, created_at)
				VALUES (gen_random_uuid(), ?, ?, ?, ?, now())`,
				*couponID, uid, created[0].ID, totalDiscountPaisa,
			).Error; err != nil {
				return err
			}
		}

		if err := awardOrderLoyaltyTx(tx, uid, float64(grandTotalPaisa)/100.0, "multi_checkout", groupID, fmt.Sprintf("Multi-Store Order (%d shops)", len(created))); err != nil {
			return err
		}
		if err := advanceChallengesTx(tx, uid, []string{"orders", "order"}, len(created)); err != nil {
			return err
		}
		return nil
	})

	if txErr != nil {
		if strings.HasPrefix(txErr.Error(), "ALLERGEN_GUARD_BLOCKED:") {
			response.Error(w, http.StatusConflict, strings.TrimSpace(strings.TrimPrefix(txErr.Error(), "ALLERGEN_GUARD_BLOCKED:")))
			return
		}
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	if h.notifier != nil {
		for _, ord := range created {
			data := map[string]interface{}{
				"entity_type": "order",
				"order_id":    ord.ID.String(),
				"link_url":    "/orders/track/" + ord.ID.String(),
			}
			h.notifier.Notify(r.Context(), uid, "ORDER",
				"à¦…à¦°à§à¦¡à¦¾à¦° à¦—à§à¦°à¦¹à¦£ à¦•à¦°à¦¾ à¦¹à¦¯à¦¼à§‡à¦›à§‡! | Order Received!",
				fmt.Sprintf("à¦†à¦ªà¦¨à¦¾à¦° à¦…à¦°à§à¦¡à¦¾à¦° #%s à¦—à§ƒà¦¹à§€à¦¤ à¦¹à¦¯à¦¼à§‡à¦›à§‡à¥¤ à¦°à§‡à¦¸à§à¦¤à§‹à¦°à¦¾à¦ à¦•à¦¨à¦«à¦¾à¦°à§à¦®à§‡à¦¶à¦¨à§‡à¦° à¦…à¦ªà§‡à¦•à§à¦·à¦¾à¦¯à¦¼à¥¤ | Your order #%s has been placed.", ord.OrderNumber, ord.OrderNumber),
				data)
			h.notifier.NotifyMany(r.Context(), h.notifier.MerchantRecipients(r.Context(), ord.MerchantID),
				"ORDER", "à¦¨à¦¤à§à¦¨ à¦…à¦°à§à¦¡à¦¾à¦° à¦à¦¸à§‡à¦›à§‡! | New Order!",
				fmt.Sprintf("à¦¨à¦¤à§à¦¨ à¦…à¦°à§à¦¡à¦¾à¦° #%s à¦à¦¸à§‡à¦›à§‡à¥¤ à¦¦à§à¦°à§à¦¤ à¦•à¦¨à¦«à¦¾à¦°à§à¦® à¦•à¦°à§à¦¨à¥¤ | New order #%s arrived.", ord.OrderNumber, ord.OrderNumber),
				map[string]interface{}{"entity_type": "order", "order_id": ord.ID.String(), "link_url": "/merchant/orders"})
			h.notifier.NotifyMany(r.Context(), h.notifier.AdminRecipients(r.Context()),
				"ORDER", "New Order Placed",
				fmt.Sprintf("à¦…à¦°à§à¦¡à¦¾à¦° #%s (à¦®à§‹à¦Ÿ: à§³%.2f) | Order #%s placed (Total: à§³%.2f)", ord.OrderNumber, ord.TotalBDT, ord.OrderNumber, ord.TotalBDT),
				map[string]interface{}{"entity_type": "order", "order_id": ord.ID.String(), "link_url": "/admin/orders"})
		}
	}

	payload := map[string]interface{}{
		"checkout_group_id": groupID,
		"grand_total_bdt":   float64(grandTotalPaisa) / 100.0,
		"orders":            created,
	}
	if authResp != nil {
		payload["access_token"] = authResp.AccessToken
		payload["refresh_token"] = authResp.RefreshToken
		payload["user"] = authResp.User
	}
	response.Success(w, http.StatusCreated, "Multi-merchant order placed successfully", payload)
}

// â”€â”€ 4. Post-Checkout 2-Minute Quick Edit â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€

const quickEditWindowSeconds = 120

func (h *Handler) GetQuickEditStatus(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	oid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var ord struct {
		ID              uuid.UUID `json:"id"`
		UserID          uuid.UUID `json:"-"`
		MerchantID      uuid.UUID `json:"merchant_id"`
		Status          string    `json:"status"`
		OrderType       string    `json:"order_type"`
		DeliveryNote    *string   `json:"delivery_note"`
		TableNumber     *string   `json:"table_number"`
		CurbsideVehicle *string   `json:"curbside_vehicle"`
		CreatedAt       time.Time `json:"created_at"`
	}
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT id, user_id, merchant_id, status, COALESCE(order_type, 'delivery') AS order_type,
		       delivery_note, table_number, curbside_vehicle, created_at
		FROM orders WHERE id = ? LIMIT 1`, oid,
	).Scan(&ord).Error; err != nil || ord.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Order not found")
		return
	}
	if ord.UserID != uid {
		response.Error(w, http.StatusForbidden, "Permission denied")
		return
	}
	elapsed := int(time.Since(ord.CreatedAt).Seconds())
	rem := quickEditWindowSeconds - elapsed
	if rem < 0 {
		rem = 0
	}
	canEdit := rem > 0 && (ord.Status == "pending" || ord.Status == "confirmed")

	var menu []struct {
		ID    uuid.UUID `json:"id"`
		Name  string    `json:"name"`
		Price int64     `json:"-"`
		BDT   float64   `json:"price_bdt"`
	}
	if canEdit {
		_ = h.db.WithContext(r.Context()).Raw(`
			SELECT id, name, price FROM products
			WHERE merchant_id = ? AND COALESCE(is_available, true) = true
			ORDER BY name ASC LIMIT 25`, ord.MerchantID,
		).Scan(&menu)
		for i := range menu {
			menu[i].BDT = float64(menu[i].Price) / 100.0
		}
	}

	response.Success(w, http.StatusOK, "Quick edit status", map[string]interface{}{
		"can_edit":             canEdit,
		"remaining_seconds":    rem,
		"delivery_note":        ord.DeliveryNote,
		"table_number":         ord.TableNumber,
		"curbside_vehicle":     ord.CurbsideVehicle,
		"order_type":           ord.OrderType,
		"quick_add_candidates": menu,
	})
}

func (h *Handler) QuickEditOrder(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	oid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req struct {
		DeliveryNote    *string `json:"delivery_note"`
		TableNumber     *string `json:"table_number"`
		CurbsideVehicle *string `json:"curbside_vehicle"`
		AddItems        []struct {
			ProductID string `json:"product_id"`
			Quantity  int    `json:"quantity"`
		} `json:"add_items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	var addedTotalBDT float64
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var ord struct {
			ID            uuid.UUID
			UserID        uuid.UUID
			MerchantID    uuid.UUID
			Status        string
			PaymentMethod *string
			PaymentStatus string
			Subtotal      int64
			TotalAmount   int64
			CreatedAt     time.Time
		}
		if err := tx.Raw(`
			SELECT id, user_id, merchant_id, status, payment_method, payment_status, subtotal, total_amount, created_at
			FROM orders WHERE id = ? FOR UPDATE`, oid,
		).Scan(&ord).Error; err != nil || ord.ID == uuid.Nil {
			return fmt.Errorf("à¦…à¦°à§à¦¡à¦¾à¦° à¦ªà¦¾à¦“à§Ÿà¦¾ à¦¯à¦¾à§Ÿà¦¨à¦¿")
		}
		if ord.UserID != uid {
			return fmt.Errorf("à¦…à¦¨à§à¦®à¦¤à¦¿ à¦¨à§‡à¦‡")
		}
		if ord.Status != "pending" && ord.Status != "confirmed" {
			return fmt.Errorf("à¦…à¦°à§à¦¡à¦¾à¦°à¦Ÿà¦¿ à¦‡à¦¤à¦¿à¦®à¦§à§à¦¯à§‡ à¦°à¦¾à¦¨à§à¦¨à¦¾à¦˜à¦°à§‡/à¦ªà§à¦°à¦¸à§à¦¤à§à¦¤ à¦ªà¦°à§à¦¯à¦¾à§Ÿà§‡ à¦†à¦›à§‡, à¦¤à¦¾à¦‡ à¦à¦–à¦¨ à¦ªà¦°à¦¿à¦¬à¦°à§à¦¤à¦¨ à¦•à¦°à¦¾ à¦¯à¦¾à¦¬à§‡ à¦¨à¦¾")
		}
		if time.Since(ord.CreatedAt).Seconds() > quickEditWindowSeconds {
			return fmt.Errorf("à¦…à¦°à§à¦¡à¦¾à¦° à¦¦à§‡à¦“à§Ÿà¦¾à¦° à§¨ à¦®à¦¿à¦¨à¦¿à¦Ÿ à¦¸à¦®à§Ÿà¦¸à§€à¦®à¦¾ à¦¶à§‡à¦· à¦¹à§Ÿà§‡ à¦—à§‡à¦›à§‡")
		}

		if req.DeliveryNote != nil {
			_ = tx.Exec(`UPDATE orders SET delivery_note = NULLIF(?, ''), updated_at = now() WHERE id = ?`, strings.TrimSpace(*req.DeliveryNote), oid).Error
		}
		if req.TableNumber != nil {
			_ = tx.Exec(`UPDATE orders SET table_number = NULLIF(?, ''), updated_at = now() WHERE id = ?`, strings.TrimSpace(*req.TableNumber), oid).Error
		}
		if req.CurbsideVehicle != nil {
			_ = tx.Exec(`UPDATE orders SET curbside_vehicle = NULLIF(?, ''), updated_at = now() WHERE id = ?`, strings.TrimSpace(*req.CurbsideVehicle), oid).Error
		}

		var deltaPaisa int64
		for _, it := range req.AddItems {
			if it.Quantity <= 0 {
				continue
			}
			pid, err := uuid.Parse(strings.TrimSpace(it.ProductID))
			if err != nil {
				return fmt.Errorf("à¦…à¦¬à§ˆà¦§ à¦†à¦‡à¦Ÿà§‡à¦®")
			}
			var prod struct {
				ID          uuid.UUID
				Name        string
				Price       int64
				IsAvailable bool
			}
			if err := tx.Raw(`
				SELECT id, name, price, COALESCE(is_available, true) AS is_available
				FROM products WHERE id = ? AND merchant_id = ? LIMIT 1`, pid, ord.MerchantID,
			).Scan(&prod).Error; err != nil || prod.ID == uuid.Nil {
				return fmt.Errorf("à¦ªà§à¦°à§‹à¦¡à¦¾à¦•à§à¦Ÿ à¦à¦‡ à¦¦à§‹à¦•à¦¾à¦¨à§‡ à¦ªà¦¾à¦“à§Ÿà¦¾ à¦¯à¦¾à§Ÿà¦¨à¦¿")
			}
			if !prod.IsAvailable {
				return fmt.Errorf("%s à¦¬à¦°à§à¦¤à¦®à¦¾à¦¨à§‡ à¦‰à¦ªà¦²à¦¬à§à¦§ à¦¨à§Ÿ", prod.Name)
			}
			linePaisa := prod.Price * int64(it.Quantity)
			deltaPaisa += linePaisa
			if err := tx.Exec(`
				INSERT INTO order_items (id, order_id, product_id, product_name, quantity, unit_price, total_price)
				VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?)`,
				oid, prod.ID, prod.Name, it.Quantity, prod.Price, linePaisa,
			).Error; err != nil {
				return err
			}
		}

		if deltaPaisa > 0 {
			if ord.PaymentMethod != nil && *ord.PaymentMethod == "wallet" && ord.PaymentStatus == "paid" {
				walID, walBal, err := ensureWalletRowTx(tx, uid)
				if err != nil {
					return err
				}
				if walBal < deltaPaisa {
					return fmt.Errorf("à¦…à¦¤à¦¿à¦°à¦¿à¦•à§à¦¤ à¦†à¦‡à¦Ÿà§‡à¦® à¦¯à§‹à¦— à¦•à¦°à¦¤à§‡ à¦“à§Ÿà¦¾à¦²à§‡à¦Ÿà§‡ à¦ªà¦°à§à¦¯à¦¾à¦ªà§à¦¤ à¦¬à§à¦¯à¦¾à¦²à§‡à¦¨à§à¦¸ à¦¨à§‡à¦‡")
				}
				newBal := walBal - deltaPaisa
				if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newBal, walID).Error; err != nil {
					return err
				}
				_ = tx.Exec(`
					INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
					VALUES (gen_random_uuid(), ?, 'debit', ?, ?, 'order_quick_edit', ?, 'Quick Edit Add-On Item', now())`,
					walID, deltaPaisa, newBal, oid,
				).Error
			}
			if err := tx.Exec(`
				UPDATE orders SET subtotal = subtotal + ?, total_amount = total_amount + ?, quick_edited_at = now(), updated_at = now()
				WHERE id = ?`, deltaPaisa, deltaPaisa, oid,
			).Error; err != nil {
				return err
			}
			addedTotalBDT = float64(deltaPaisa) / 100.0
		} else {
			_ = tx.Exec(`UPDATE orders SET quick_edited_at = now(), updated_at = now() WHERE id = ?`, oid).Error
		}
		return nil
	})

	if txErr != nil {
		if strings.HasPrefix(txErr.Error(), "ALLERGEN_GUARD_BLOCKED:") {
			response.Error(w, http.StatusConflict, strings.TrimSpace(strings.TrimPrefix(txErr.Error(), "ALLERGEN_GUARD_BLOCKED:")))
			return
		}
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusOK, "à¦…à¦°à§à¦¡à¦¾à¦° à¦•à§à¦‡à¦•-à¦à¦¡à¦¿à¦Ÿ à¦¸à¦®à§à¦ªà¦¨à§à¦¨ à¦¹à§Ÿà§‡à¦›à§‡!", map[string]interface{}{
		"added_amount_bdt": addedTotalBDT,
	})
}
