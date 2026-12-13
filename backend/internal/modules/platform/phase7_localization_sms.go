package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

func (h *Handler) RegisterPhase7Routes(api chi.Router, authMw, optMw func(http.Handler) http.Handler) {
	// Multi-Currency FX & Geo Tax Rules
	api.Route("/localization", func(loc chi.Router) {
		loc.Get("/currencies", h.ListCurrencyRates)
		loc.Get("/quote", h.QuoteCurrencyAmount)

		loc.Group(func(p chi.Router) {
			p.Use(authMw)
			p.Get("/preferences", h.GetMyAccessibilityPrefs)
			p.Put("/preferences", h.SaveMyAccessibilityPrefs)
		})
	})

	// AI Real-Time Translation for Menu Items & Rider/Customer Chat
	api.With(optMw).Post("/ai/translate", h.AITranslateText)

	// Feature-Phone Inbound SMS Ordering Webhook
	api.Post("/webhooks/sms/inbound", h.HandleInboundSMSOrder)
}

func (h *Handler) RegisterPhase7AdminRoutes(p chi.Router) {
	p.Get("/localization/currencies", h.AdminListCurrencyRates)
	p.Post("/localization/currencies/sync", h.AdminSyncCurrencyRates)
	p.Put("/localization/currencies/{code}", h.AdminUpdateCurrencyRate)
	p.Get("/sms-orders", h.AdminListSMSOrders)
}

// ── 1. Multi-Currency FX Rates & Regional Tax/Commission ───────────────

type currencyRateRow struct {
	Currency         string    `json:"currency"`
	Name             string    `json:"name"`
	Symbol           string    `json:"symbol"`
	RateFromBDT      float64   `json:"rate_from_bdt"`
	VatPct           float64   `json:"vat_pct"`
	CommissionPct    float64   `json:"commission_pct"`
	CountryCode      string    `json:"country_code"`
	IsActive         bool      `json:"is_active"`
	IsManualOverride bool      `json:"is_manual_override"`
	Source           string    `json:"source"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (h *Handler) ListCurrencyRates(w http.ResponseWriter, r *http.Request) {
	var rates []currencyRateRow
	_ = h.db.Raw(`
		SELECT currency, name, symbol, rate_from_bdt, vat_pct, commission_pct, country_code, is_active,
		       COALESCE(is_manual_override, false) AS is_manual_override,
		       COALESCE(NULLIF(source, ''), 'seed') AS source,
		       updated_at
		FROM currency_rates
		WHERE is_active = true
		ORDER BY CASE currency WHEN 'BDT' THEN 0 WHEN 'USD' THEN 1 WHEN 'GBP' THEN 2 WHEN 'AED' THEN 3 WHEN 'SAR' THEN 4 ELSE 5 END
	`).Scan(&rates).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"currencies": rates})
}

func (h *Handler) AdminListCurrencyRates(w http.ResponseWriter, r *http.Request) {
	var rates []currencyRateRow
	_ = h.db.Raw(`
		SELECT currency, name, symbol, rate_from_bdt, vat_pct, commission_pct, country_code, is_active,
		       COALESCE(is_manual_override, false) AS is_manual_override,
		       COALESCE(NULLIF(source, ''), 'seed') AS source,
		       updated_at
		FROM currency_rates
		ORDER BY CASE currency WHEN 'BDT' THEN 0 WHEN 'USD' THEN 1 WHEN 'GBP' THEN 2 WHEN 'EUR' THEN 3 WHEN 'AED' THEN 4 WHEN 'SAR' THEN 5 ELSE 6 END, currency ASC
	`).Scan(&rates).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"currencies": rates})
}

func (h *Handler) QuoteCurrencyAmount(w http.ResponseWriter, r *http.Request) {
	cur := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("currency")))
	if cur == "" {
		cur = "BDT"
	}
	amtStr := strings.TrimSpace(r.URL.Query().Get("amount_bdt"))
	amtBDT, err := strconv.ParseFloat(amtStr, 64)
	if err != nil || amtBDT < 0 {
		amtBDT = 0
	}

	var rate struct {
		Currency      string  `json:"currency"`
		Symbol        string  `json:"symbol"`
		RateFromBDT   float64 `json:"rate_from_bdt"`
		VatPct        float64 `json:"vat_pct"`
		CommissionPct float64 `json:"commission_pct"`
	}
	if err := h.db.Raw(`SELECT currency, symbol, rate_from_bdt, vat_pct, commission_pct FROM currency_rates WHERE currency = ?`, cur).Scan(&rate).Error; err != nil || rate.Currency == "" {
		response.Error(w, http.StatusNotFound, "currency not supported")
		return
	}

	rawConverted := amtBDT * rate.RateFromBDT
	baseConverted := math.Round(rawConverted*100) / 100
	// Apply FX buffer (commission_pct) when converting across different currencies (non-BDT)
	if cur != "BDT" && rate.CommissionPct > 0 {
		rawConverted = rawConverted * (1 + rate.CommissionPct/100.0)
	}
	converted := math.Round(rawConverted*100) / 100
	vatAmount := math.Round(converted*rate.VatPct) / 100
	total := math.Round((converted+vatAmount)*100) / 100

	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"currency":         rate.Currency,
		"symbol":           rate.Symbol,
		"rate_from_bdt":    rate.RateFromBDT,
		"vat_pct":          rate.VatPct,
		"commission_pct":   rate.CommissionPct,
		"fx_buffer_pct":    rate.CommissionPct,
		"base_bdt":         amtBDT,
		"base_converted":   baseConverted,
		"converted_amount": converted,
		"vat_amount":       vatAmount,
		"total_with_vat":   total,
	})
}

func (h *Handler) AdminUpdateCurrencyRate(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(strings.TrimSpace(chi.URLParam(r, "code")))
	var req struct {
		RateFromBDT      *float64 `json:"rate_from_bdt"`
		VatPct           *float64 `json:"vat_pct"`
		CommissionPct    *float64 `json:"commission_pct"`
		IsActive         *bool    `json:"is_active"`
		IsManualOverride *bool    `json:"is_manual_override"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.RateFromBDT != nil && *req.RateFromBDT > 0 {
		pinned := true
		if req.IsManualOverride != nil {
			pinned = *req.IsManualOverride
		}
		src := "manual"
		if !pinned {
			src = "open.er-api"
		}
		_ = h.db.Exec(`UPDATE currency_rates SET rate_from_bdt = ?, is_manual_override = ?, source = ?, updated_at = now() WHERE currency = ?`, *req.RateFromBDT, pinned, src, code).Error
	} else if req.IsManualOverride != nil {
		_ = h.db.Exec(`UPDATE currency_rates SET is_manual_override = ?, updated_at = now() WHERE currency = ?`, *req.IsManualOverride, code).Error
	}
	if req.VatPct != nil {
		_ = h.db.Exec(`UPDATE currency_rates SET vat_pct = ?, updated_at = now() WHERE currency = ?`, *req.VatPct, code).Error
	}
	if req.CommissionPct != nil {
		_ = h.db.Exec(`UPDATE currency_rates SET commission_pct = ?, updated_at = now() WHERE currency = ?`, *req.CommissionPct, code).Error
	}
	if req.IsActive != nil {
		_ = h.db.Exec(`UPDATE currency_rates SET is_active = ?, updated_at = now() WHERE currency = ?`, *req.IsActive, code).Error
	}
	response.Success(w, http.StatusOK, "", map[string]interface{}{"currency": code, "updated": true})
}

// SyncLiveFXRates fetches market rates from open.er-api.com (base BDT) and updates
// all non-BDT currencies in currency_rates that are not pinned with is_manual_override = true.
func (h *Handler) SyncLiveFXRates(ctx context.Context) (int, error) {
	if h == nil || h.db == nil {
		return 0, fmt.Errorf("db not initialized")
	}
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, "https://open.er-api.com/v6/latest/BDT", nil)
	if err != nil {
		return 0, err
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("fx provider returned HTTP %d", resp.StatusCode)
	}

	var payload struct {
		Result string             `json:"result"`
		Rates  map[string]float64 `json:"rates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return 0, err
	}
	if payload.Result != "success" || len(payload.Rates) == 0 {
		return 0, fmt.Errorf("fx provider returned invalid payload")
	}

	var rows []struct {
		Currency         string `gorm:"column:currency"`
		IsManualOverride bool   `gorm:"column:is_manual_override"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT currency, COALESCE(is_manual_override, false) AS is_manual_override
		FROM currency_rates
		WHERE currency <> 'BDT'
	`).Scan(&rows).Error; err != nil {
		return 0, err
	}

	updated := 0
	for _, row := range rows {
		if row.IsManualOverride {
			continue
		}
		code := strings.ToUpper(strings.TrimSpace(row.Currency))
		marketRate, ok := payload.Rates[code]
		if !ok || marketRate <= 0 {
			continue
		}
		res := h.db.WithContext(ctx).Exec(`
			UPDATE currency_rates
			SET rate_from_bdt = ?, source = 'open.er-api', updated_at = now()
			WHERE currency = ? AND COALESCE(is_manual_override, false) = false
		`, marketRate, code)
		if res.Error == nil && res.RowsAffected > 0 {
			updated++
		}
	}
	return updated, nil
}

func (h *Handler) AdminSyncCurrencyRates(w http.ResponseWriter, r *http.Request) {
	updated, err := h.SyncLiveFXRates(r.Context())
	if err != nil {
		response.Error(w, http.StatusBadGateway, "Live FX sync failed — existing rates preserved")
		return
	}
	response.Success(w, http.StatusOK, fmt.Sprintf("Synced %d currency rate(s) from live market FX", updated), map[string]interface{}{
		"updated": updated,
		"source":  "open.er-api",
	})
}

func (h *Handler) StartFXSyncWorker(ctx context.Context) {
	go func() {
		// Brief delay on startup so Postgres pool & migrations are ready
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
		if n, err := h.SyncLiveFXRates(ctx); err != nil {
			log.Printf("[fx-sync] initial sync skipped (keeping existing DB rates): %v", err)
		} else {
			log.Printf("[fx-sync] initial sync updated %d currency rates", n)
		}

		ticker := time.NewTicker(12 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if n, err := h.SyncLiveFXRates(ctx); err != nil {
					log.Printf("[fx-sync] periodic sync failed (keeping existing DB rates): %v", err)
				} else {
					log.Printf("[fx-sync] periodic sync updated %d currency rates", n)
				}
			}
		}
	}()
}

// ── 2. AI Real-Time Translation (Menu Items & Customer-Rider Chat) ──────

var offlinePhraseMap = map[string]map[string]string{
	"ar": {
		"i am arriving in 5 minutes": "سأصل خلال 5 دقائق",
		"please leave at the door":   "يرجى ترك الطلب عند الباب",
		"where are you?":             "أين أنت الآن؟",
		"on my way with your order":  "في طريقي إليك مع طلبك",
		"thank you":                  "شكراً لك",
		"special kacchi biryani":     "برياني كاتشي خاص",
		"crispy chicken burger":      "برجر دجاج مقرمش",
		"spicy mutton curry":         "كاري لحم ضأن حار",
	},
	"bn": {},
	"en": {
		"سأصل خلال 5 دقائق":             "I am arriving in 5 minutes",
		"أين أنت الآن؟":                 "Where are you?",
	},
}

func (h *Handler) AITranslateText(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text       string `json:"text"`
		SourceLang string `json:"source_lang"`
		TargetLang string `json:"target_lang"` // en | bn | ar
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Text) == "" {
		response.Error(w, http.StatusBadRequest, "text is required")
		return
	}
	target := strings.ToLower(strings.TrimSpace(req.TargetLang))
	if target == "" {
		target = "bn"
	}
	source := strings.ToLower(strings.TrimSpace(req.SourceLang))
	if source == "" {
		source = "auto"
	}

	raw := strings.TrimSpace(req.Text)
	translated := ""
	engine := "glossary_fallback"

	if h.ai != nil && h.ai.Provider() != nil && h.ai.Provider().IsAvailable() {
		if out, err := h.ai.Provider().Translate(r.Context(), raw, source, target); err == nil && strings.TrimSpace(out) != "" {
			translated = strings.TrimSpace(out)
			engine = h.ai.Provider().ModelName()
		}
	}

	if translated == "" {
		lower := strings.ToLower(raw)
		if dict, ok := offlinePhraseMap[target]; ok {
			if match, found := dict[lower]; found {
				translated = match
			} else if match2, found2 := dict[raw]; found2 {
				translated = match2
			}
		}
	}
	if translated == "" {
		// Deterministic bilingual/RTL fallback tag so UI always receives usable output
		switch target {
		case "ar":
			translated = fmt.Sprintf("[AR] %s", raw)
		case "bn":
			translated = fmt.Sprintf("[BN] %s", raw)
		default:
			translated = fmt.Sprintf("[EN] %s", raw)
		}
	}

	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"source_text":     raw,
		"translated_text": translated,
		"source_lang":     source,
		"target_lang":     target,
		"rtl":             target == "ar",
		"engine":          engine,
	})
}

// ── 3. Accessibility & Low-Bandwidth User Preferences ──────────────────

func (h *Handler) GetMyAccessibilityPrefs(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var prefs struct {
		LowBandwidth      bool   `json:"low_bandwidth"`
		SeniorMode        bool   `json:"senior_mode"`
		HighContrast      bool   `json:"high_contrast"`
		PreferredCurrency string `json:"preferred_currency"`
		PreferredLocale   string `json:"preferred_locale"`
	}
	prefs.PreferredCurrency = "BDT"
	prefs.PreferredLocale = "en"
	_ = h.db.Raw(`
		SELECT low_bandwidth, senior_mode, high_contrast, preferred_currency, preferred_locale
		FROM user_accessibility_prefs WHERE user_id = ?
	`, uid).Scan(&prefs).Error
	response.Success(w, http.StatusOK, "", prefs)
}

func (h *Handler) SaveMyAccessibilityPrefs(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		LowBandwidth      bool   `json:"low_bandwidth"`
		SeniorMode        bool   `json:"senior_mode"`
		HighContrast      bool   `json:"high_contrast"`
		PreferredCurrency string `json:"preferred_currency"`
		PreferredLocale   string `json:"preferred_locale"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	if strings.TrimSpace(req.PreferredCurrency) == "" {
		req.PreferredCurrency = "BDT"
	}
	if strings.TrimSpace(req.PreferredLocale) == "" {
		req.PreferredLocale = "en"
	}
	_ = h.db.Exec(`
		INSERT INTO user_accessibility_prefs (user_id, low_bandwidth, senior_mode, high_contrast, preferred_currency, preferred_locale, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, now())
		ON CONFLICT (user_id) DO UPDATE SET
		  low_bandwidth = EXCLUDED.low_bandwidth,
		  senior_mode = EXCLUDED.senior_mode,
		  high_contrast = EXCLUDED.high_contrast,
		  preferred_currency = EXCLUDED.preferred_currency,
		  preferred_locale = EXCLUDED.preferred_locale,
		  updated_at = now()
	`, uid, req.LowBandwidth, req.SeniorMode, req.HighContrast, strings.ToUpper(req.PreferredCurrency), strings.ToLower(req.PreferredLocale)).Error
	response.Success(w, http.StatusOK, "", req)
}

// ── 4. Feature-Phone Inbound SMS Ordering Webhook ──────────────────────

func (h *Handler) HandleInboundSMSOrder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phone   string `json:"phone"`
		From    string `json:"from"` // Twilio/SSLWireless alias
		Message string `json:"message"`
		Body    string `json:"body"` // Twilio/SSLWireless alias
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	phone := strings.TrimSpace(req.Phone)
	if phone == "" {
		phone = strings.TrimSpace(req.From)
	}
	rawMsg := strings.TrimSpace(req.Message)
	if rawMsg == "" {
		rawMsg = strings.TrimSpace(req.Body)
	}
	if phone == "" || rawMsg == "" {
		response.Error(w, http.StatusBadRequest, "phone and message are required")
		return
	}

	tokens := strings.Fields(rawMsg)
	cmd := strings.ToUpper(tokens[0])
	logID := uuid.New()

	if cmd == "HELP" {
		reply := "KAZI SMS: Send 'ORDER <ITEM> <QTY> <AREA>' (e.g. ORDER BURGER 1 DHAKA) or 'STATUS' for latest order."
		_ = h.db.Exec(`
			INSERT INTO sms_inbound_orders (id, phone, raw_message, parsed_command, status, reply_message)
			VALUES (?, ?, ?, 'HELP', 'status_reply', ?)
		`, logID, phone, rawMsg, reply).Error
		response.Success(w, http.StatusOK, "", map[string]interface{}{"id": logID, "command": "HELP", "reply": reply})
		return
	}

	if cmd == "STATUS" {
		var ord struct {
			OrderNumber string
			Status      string
		}
		_ = h.db.Raw(`
			SELECT o.order_number, o.status
			FROM orders o
			JOIN users u ON u.id = o.user_id
			WHERE u.phone = ?
			ORDER BY o.created_at DESC LIMIT 1
		`, phone).Scan(&ord).Error
		reply := "KAZI: No recent orders found for this number."
		if ord.OrderNumber != "" {
			reply = fmt.Sprintf("KAZI: Order #%s status is %s.", ord.OrderNumber, strings.ToUpper(ord.Status))
		}
		_ = h.db.Exec(`
			INSERT INTO sms_inbound_orders (id, phone, raw_message, parsed_command, status, reply_message)
			VALUES (?, ?, ?, 'STATUS', 'status_reply', ?)
		`, logID, phone, rawMsg, reply).Error
		response.Success(w, http.StatusOK, "", map[string]interface{}{"id": logID, "command": "STATUS", "reply": reply})
		return
	}

	if cmd != "ORDER" || len(tokens) < 2 {
		reply := "KAZI: Invalid format. Use: ORDER <ITEM> <QTY> <AREA>"
		_ = h.db.Exec(`
			INSERT INTO sms_inbound_orders (id, phone, raw_message, parsed_command, status, reply_message)
			VALUES (?, ?, ?, ?, 'failed', ?)
		`, logID, phone, rawMsg, cmd, reply).Error
		response.Success(w, http.StatusOK, "", map[string]interface{}{"id": logID, "status": "failed", "reply": reply})
		return
	}

	itemKeyword := tokens[1]
	qty := 1
	area := "Dhaka"
	if len(tokens) >= 3 {
		if n, err := strconv.Atoi(tokens[2]); err == nil && n > 0 && n <= 20 {
			qty = n
			if len(tokens) >= 4 {
				area = strings.Join(tokens[3:], " ")
			}
		} else {
			area = strings.Join(tokens[2:], " ")
		}
	}

	// Ensure customer user row exists for feature-phone number
	var userIDStr string
	_ = h.db.Raw(`SELECT id::text FROM users WHERE phone = ? LIMIT 1`, phone).Scan(&userIDStr).Error
	var userID uuid.UUID
	if userIDStr != "" {
		userID, _ = uuid.Parse(userIDStr)
	} else {
		userID = uuid.New()
		safeEmail := fmt.Sprintf("sms_%s@featurephone.kazi.local", userID.String()[:8])
		if err := h.db.Exec(`
			INSERT INTO users (id, phone, email, password_hash, full_name, role, status)
			VALUES (?, ?, ?, 'sms_only', ?, 'customer', 'active')
		`, userID, phone, safeEmail, "SMS User "+phone).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to provision SMS user")
			return
		}
	}

	// Find matching product in DB
	var prod struct {
		ID         uuid.UUID
		MerchantID uuid.UUID
		Name       string
		Price      int64
	}
	_ = h.db.Raw(`
		SELECT id, merchant_id, name, price
		FROM products
		WHERE deleted_at IS NULL AND COALESCE(is_available, true) = true
		  AND (name ILIKE ? OR COALESCE(name_bn,'') ILIKE ?)
		ORDER BY created_at DESC LIMIT 1
	`, "%"+itemKeyword+"%", "%"+itemKeyword+"%").Scan(&prod).Error

	if prod.ID == uuid.Nil {
		reply := fmt.Sprintf("KAZI: No active item matching '%s'. Reply HELP for options.", itemKeyword)
		_ = h.db.Exec(`
			INSERT INTO sms_inbound_orders (id, phone, raw_message, parsed_command, item_keyword, quantity, area, status, reply_message)
			VALUES (?, ?, ?, 'ORDER', ?, ?, ?, 'failed', ?)
		`, logID, phone, rawMsg, itemKeyword, qty, area, reply).Error
		response.Success(w, http.StatusOK, "", map[string]interface{}{"id": logID, "status": "failed", "reply": reply})
		return
	}

	subtotal := prod.Price * int64(qty)
	deliveryFee := int64(3000) // 30 BDT
	total := subtotal + deliveryFee
	ordID := uuid.New()
	ordNum := fmt.Sprintf("SMS-%s", strings.ToUpper(ordID.String()[:6]))

	if err := h.db.Exec(`
		INSERT INTO orders (id, order_number, user_id, merchant_id, status, order_type, payment_status, payment_method,
			delivery_address, delivery_note, subtotal, delivery_fee, total_amount, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'pending', 'delivery', 'pending', 'cod', ?, 'Feature-Phone SMS Order', ?, ?, ?, now(), now())
	`, ordID, ordNum, userID, prod.MerchantID, area, subtotal, deliveryFee, total).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to create SMS order: "+err.Error())
		return
	}

	_ = h.db.Exec(`
		INSERT INTO order_items (id, order_id, product_id, product_name, quantity, unit_price, total_price)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?)
	`, ordID, prod.ID, prod.Name, qty, prod.Price, subtotal).Error

	reply := fmt.Sprintf("KAZI: Order #%s confirmed for %dx %s to %s. Total BDT %d (COD).", ordNum, qty, prod.Name, area, total/100)
	_ = h.db.Exec(`
		INSERT INTO sms_inbound_orders (id, phone, raw_message, parsed_command, item_keyword, quantity, area, order_id, status, reply_message)
		VALUES (?, ?, ?, 'ORDER', ?, ?, ?, ?, 'ordered', ?)
	`, logID, phone, rawMsg, itemKeyword, qty, area, ordID, reply).Error

	response.Success(w, http.StatusCreated, "", map[string]interface{}{
		"id":           logID,
		"order_id":     ordID,
		"order_number": ordNum,
		"status":       "ordered",
		"reply":        reply,
		"total_paisa":  total,
	})
}

func (h *Handler) AdminListSMSOrders(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ID            uuid.UUID  `json:"id"`
		Phone         string     `json:"phone"`
		RawMessage    string     `json:"raw_message"`
		ParsedCommand string     `json:"parsed_command"`
		ItemKeyword   string     `json:"item_keyword"`
		Quantity      int        `json:"quantity"`
		Area          string     `json:"area"`
		OrderID       *uuid.UUID `json:"order_id"`
		Status        string     `json:"status"`
		ReplyMessage  string     `json:"reply_message"`
		CreatedAt     time.Time  `json:"created_at"`
	}
	_ = h.db.Raw(`
		SELECT id, phone, raw_message, parsed_command, item_keyword, quantity, area, order_id, status, reply_message, created_at
		FROM sms_inbound_orders ORDER BY created_at DESC LIMIT 50
	`).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"sms_orders": rows})
}
