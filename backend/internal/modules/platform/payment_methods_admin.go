package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/payment/bkash"
	"github.com/kazi/delivery-platform/internal/payment/sslcommerz"
	"github.com/kazi/delivery-platform/internal/settingscrypt"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// requirePaymentWriter allows super_admin, or admins holding the 'finance' admin role.
func (h *Handler) requirePaymentWriter(w http.ResponseWriter, r *http.Request) bool {
	role, _ := r.Context().Value(middleware.UserRoleKey).(string)
	if role == "super_admin" {
		return true
	}
	uid := middleware.GetUserID(r)
	if uid != uuid.Nil {
		var n int64
		_ = h.db.WithContext(r.Context()).Raw(
			`SELECT COUNT(*) FROM admin_user_roles ur JOIN admin_roles ar ON ar.id = ur.role_id
			 WHERE ur.user_id = ? AND ar.name IN ('finance','super_admin')`, uid).Scan(&n)
		if n > 0 {
			return true
		}
	}
	response.Error(w, http.StatusForbidden, "শুধু সুপার অ্যাডমিন বা ফাইন্যান্স ভূমিকা পেমেন্ট সেটিংস বদলাতে পারে | Only super admins or the finance role can change payment settings")
	return false
}

func (h *Handler) upsertPaymentSettings(ctx context.Context, tx *gorm.DB, kv map[string]interface{}) error {
	now := time.Now().UTC()
	for k, v := range kv {
		fullKey := paymentSettingsGroup + "." + k
		b, _ := json.Marshal(v)
		if err := tx.WithContext(ctx).Exec(`
			INSERT INTO system_settings (id, key, value, setting_group, description, created_at, updated_at)
			VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?)
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, setting_group = EXCLUDED.setting_group, updated_at = EXCLUDED.updated_at`,
			fullKey, string(b), paymentSettingsGroup, "Admin setting: "+fullKey, now, now,
		).Error; err != nil {
			return err
		}
	}
	return nil
}

// GET /admin/system-settings/payment-methods — secrets are never returned.
func (h *Handler) GetPaymentMethodsSettings(w http.ResponseWriter, r *http.Request) {
	cfg := h.loadGroupConfig(r.Context(), paymentSettingsGroup)
	response.Success(w, http.StatusOK, "Settings loaded", maskItem(cfg))
}

func (h *Handler) savePaymentSettings(w http.ResponseWriter, r *http.Request, gateway string, payload map[string]interface{}) {
	existing := h.loadGroupConfig(r.Context(), paymentSettingsGroup)
	prepared := prepareSecretsForSave(payload, existing)
	if leavesNoActiveMethod(existing, prepared) {
		response.Error(w, http.StatusConflict, "অন্তত একটি পেমেন্ট মেথড চালু থাকতে হবে | At least one payment method must stay enabled")
		return
	}
	changes := diffSettings(existing, prepared)
	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		return h.upsertPaymentSettings(r.Context(), tx, prepared)
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "সেটিংস সংরক্ষণ ব্যর্থ | Could not save settings")
		return
	}
	if len(changes) > 0 {
		h.writeAudit(r, "payment_settings_update", paymentSettingsGroup, gateway, map[string]interface{}{"gateway": gateway, "changes": changes})
	}
	response.Success(w, http.StatusOK, "Settings saved successfully", maskItem(h.loadGroupConfig(r.Context(), paymentSettingsGroup)))
}

// PUT /admin/system-settings/payment-methods — full save; never overwrites a secret with empty/masked values.
func (h *Handler) SavePaymentMethodsSettings(w http.ResponseWriter, r *http.Request) {
	if !h.requirePaymentWriter(w, r) {
		return
	}
	var payload map[string]interface{}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	h.savePaymentSettings(w, r, "all", payload)
}

// PATCH /admin/system-settings/payment-methods/{gateway} — only the changed fields.
func (h *Handler) PatchPaymentMethod(w http.ResponseWriter, r *http.Request) {
	if !h.requirePaymentWriter(w, r) {
		return
	}
	gw := strings.ToLower(chi.URLParam(r, "gateway"))
	var in map[string]interface{}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	kv, err := normalizeGatewayInput(gw, in)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	h.savePaymentSettings(w, r, gw, kv)
}

type gatewayTestResult struct {
	OK        bool   `json:"ok"`
	Message   string `json:"message"`
	LatencyMs int64  `json:"latency_ms"`
	Mode      string `json:"mode"`
}

func (h *Handler) publicBaseURL(r *http.Request) string {
	if v := strings.TrimRight(os.Getenv("CLIENT_URL"), "/"); v != "" {
		return v
	}
	proto := r.Header.Get("X-Forwarded-Proto")
	if proto == "" {
		proto = "https"
	}
	host := r.Header.Get("X-Forwarded-Host")
	if host == "" {
		host = r.Host
	}
	return proto + "://" + host
}

// POST /admin/system-settings/payment-methods/{gateway}/test — credential check, no money moves.
func (h *Handler) TestPaymentMethod(w http.ResponseWriter, r *http.Request) {
	if !h.requirePaymentWriter(w, r) {
		return
	}
	gw := strings.ToLower(chi.URLParam(r, "gateway"))
	if !isPaymentGateway(gw) {
		response.Error(w, http.StatusBadRequest, "অজানা গেটওয়ে | Unknown gateway")
		return
	}
	cfg := h.loadGroupConfig(r.Context(), paymentSettingsGroup)
	mode := "sandbox"
	if gatewayIsLive(cfg, gw) {
		mode = "live"
	}
	started := time.Now()
	res := gatewayTestResult{Mode: mode}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	switch gw {
	case "cod", "wallet":
		res.OK, res.Message = true, "কোনো বাইরের credential লাগে না | No external credentials required"
	case "nagad", "rocket":
		res.Message = "এই গেটওয়ের API এখনও যুক্ত হয়নি | This gateway has no API integration yet"
	case "bkash":
		res = h.testBkash(ctx, r, cfg, mode)
	case "sslcommerz", "card":
		res = h.testSSL(ctx, r, cfg, mode)
	}
	res.Mode = mode
	res.LatencyMs = time.Since(started).Milliseconds()

	probe := gw
	if gw == "card" {
		probe = "sslcommerz"
	}
	now := time.Now().UTC().Format(time.RFC3339)
	rec := map[string]interface{}{
		probe + "_last_test_ok":      res.OK,
		probe + "_last_test_at":      now,
		probe + "_last_test_mode":    mode,
		probe + "_last_test_message": res.Message,
	}
	if res.OK {
		rec[probe+"_last_test_ok_at"] = now
	}
	_ = h.upsertPaymentSettings(r.Context(), h.db, rec)
	h.writeAudit(r, "payment_settings_test", paymentSettingsGroup, gw, map[string]interface{}{
		"gateway": gw, "changes": []settingChange{{Field: "connection_test", Old: nil, New: map[string]interface{}{"ok": res.OK, "mode": mode}}},
	})
	response.Success(w, http.StatusOK, "Test complete", res)
}

func (h *Handler) testBkash(ctx context.Context, r *http.Request, cfg map[string]interface{}, mode string) gatewayTestResult {
	res := gatewayTestResult{Mode: mode}
	key, secret := cfgString(cfg, "bkash_app_key"), settingscrypt.MustDecrypt(cfgString(cfg, "bkash_app_secret"))
	user, pass := settingscrypt.MustDecrypt(cfgString(cfg, "bkash_username")), settingscrypt.MustDecrypt(cfgString(cfg, "bkash_password"))
	if key == "" || secret == "" || user == "" || pass == "" {
		res.Message = "bKash-এর App Key, App Secret, Username ও Password সবকটি দিন | Provide the bKash app key, app secret, username and password"
		return res
	}
	base := cfgString(cfg, "bkash_base_url")
	if base == "" {
		if mode == "live" {
			base = "https://tokenized.pay.bka.sh/v1.2.0-beta"
		} else {
			base = "https://tokenized.sandbox.bka.sh/v1.2.0-beta"
		}
	}
	if !validBaseURLForGateway("bkash", base) {
		res.Message = "bKash base URL অনুমোদিত ডোমেইনের বাইরে | bKash base URL is not an allowed domain"
		return res
	}
	// nil Redis: a test token must never enter the shared production token cache.
	client := bkash.NewClient(bkash.Config{BaseURL: base, AppKey: key, AppSecret: secret, Username: user, Password: pass,
		CallbackURL: h.publicBaseURL(r) + "/api/v1/payments/bkash/callback"}, nil, zap.NewNop())
	if _, err := client.GrantToken(ctx); err != nil {
		res.Message = "bKash credential যাচাই ব্যর্থ | bKash credential check failed: " + truncateMsg(err.Error())
		return res
	}
	res.OK, res.Message = true, "bKash টোকেন সফলভাবে পাওয়া গেছে | bKash token grant succeeded"
	return res
}

func (h *Handler) testSSL(ctx context.Context, r *http.Request, cfg map[string]interface{}, mode string) gatewayTestResult {
	res := gatewayTestResult{Mode: mode}
	storeID, storePass := cfgString(cfg, "sslcommerz_store_id"), settingscrypt.MustDecrypt(cfgString(cfg, "sslcommerz_store_pass"))
	if storeID == "" || storePass == "" {
		res.Message = "SSLCommerz Store ID ও Store Password দিন | Provide the SSLCommerz store id and store password"
		return res
	}
	base := cfgString(cfg, "sslcommerz_base_url")
	if base == "" {
		if mode == "live" {
			base = "https://securepay.sslcommerz.com"
		} else {
			base = "https://sandbox.sslcommerz.com"
		}
	}
	if !validBaseURLForGateway("sslcommerz", base) {
		res.Message = "SSLCommerz base URL অনুমোদিত ডোমেইনের বাইরে | SSLCommerz base URL is not an allowed domain"
		return res
	}
	pub := h.publicBaseURL(r)
	client := sslcommerz.NewClient(sslcommerz.Config{BaseURL: base, StoreID: storeID, StorePass: storePass, IsSandbox: mode != "live",
		SuccessURL: pub + "/api/v1/payments/ssl/callback", FailURL: pub + "/api/v1/payments/ssl/callback",
		CancelURL: pub + "/api/v1/payments/ssl/callback", IPNURL: pub + "/api/v1/payments/ssl/ipn"}, zap.NewNop())
	resp, err := client.InitSession(ctx, &sslcommerz.InitSessionRequest{
		StoreID: storeID, StorePass: storePass, TotalAmount: 10, Currency: "BDT",
		TranID:          fmt.Sprintf("KAZITEST%d", time.Now().UnixMilli()),
		ProductCategory: "test", ProductName: "Connection test", ProductProfile: "general",
		SuccessURL: pub + "/api/v1/payments/ssl/callback", FailURL: pub + "/api/v1/payments/ssl/callback",
		CancelURL: pub + "/api/v1/payments/ssl/callback", IPNURL: pub + "/api/v1/payments/ssl/ipn",
		CustomerName: "Connection Test", CustomerEmail: "test@kazi.local", CustomerAdd1: "Dhaka", CustomerCity: "Dhaka",
		CustomerPostcode: "1200", CustomerCountry: "Bangladesh", CustomerPhone: "01700000000", ShippingMethod: "NO",
		ValueA: "connection_test",
	})
	if err != nil {
		res.Message = "SSLCommerz যাচাই ব্যর্থ | SSLCommerz check failed: " + truncateMsg(err.Error())
		return res
	}
	if !strings.EqualFold(resp.Status, "SUCCESS") {
		res.Message = "SSLCommerz credential গ্রহণ করেনি | SSLCommerz rejected the credentials: " + truncateMsg(resp.FailedReason)
		return res
	}
	res.OK, res.Message = true, "SSLCommerz সেশন তৈরি হয়েছে (কোনো টাকা কাটা হয়নি) | SSLCommerz session created (no charge)"
	return res
}

func truncateMsg(s string) string {
	if len(s) > 160 {
		return s[:160]
	}
	return s
}

// GET /admin/system-settings/payment-methods/{gateway}/webhook-info
func (h *Handler) PaymentWebhookInfo(w http.ResponseWriter, r *http.Request) {
	gw := strings.ToLower(chi.URLParam(r, "gateway"))
	if !isPaymentGateway(gw) {
		response.Error(w, http.StatusBadRequest, "অজানা গেটওয়ে | Unknown gateway")
		return
	}
	pub := h.publicBaseURL(r)
	callback := ""
	switch gw {
	case "bkash":
		callback = pub + "/api/v1/payments/bkash/callback"
	case "sslcommerz", "card":
		callback = pub + "/api/v1/payments/ssl/callback"
	case "wallet":
		callback = pub + "/api/v1/payments/wallet/topup/callback"
	}
	info := map[string]interface{}{
		"gateway":           gw,
		"callback_url":      callback,
		"secret_configured": os.Getenv("PAYMENT_WEBHOOK_SECRET") != "",
	}
	if gw == "sslcommerz" || gw == "card" {
		info["ipn_url"] = pub + "/api/v1/payments/ssl/ipn"
	}
	var last struct {
		At     *time.Time `gorm:"column:at"`
		Status string     `gorm:"column:status"`
	}
	where, args := paymentGatewayFilter(gw)
	_ = h.db.WithContext(r.Context()).Raw(
		`SELECT updated_at AS at, status FROM payments
		 WHERE created_at > now() - interval '30 days' AND status IN ('completed','failed') AND `+where+`
		 ORDER BY updated_at DESC LIMIT 1`, args...).Scan(&last)
	if last.At != nil {
		info["last_callback_at"] = last.At.UTC().Format(time.RFC3339)
		info["last_callback_status"] = last.Status
	} else {
		info["last_callback_at"] = nil
		info["last_callback_status"] = nil
	}
	response.Success(w, http.StatusOK, "Webhook info", info)
}

func paymentGatewayFilter(gw string) (string, []interface{}) {
	switch gw {
	case "sslcommerz":
		return "(lower(COALESCE(gateway,'')) LIKE 'ssl%')", nil
	case "card":
		return "(method = 'card' OR lower(COALESCE(gateway,'')) LIKE 'ssl%')", nil
	default:
		return "(method = ? OR lower(COALESCE(gateway,'')) = ?)", []interface{}{gw, gw}
	}
}

// GET /admin/system-settings/payment-methods/health — last 24h per gateway.
func (h *Handler) PaymentMethodsHealth(w http.ResponseWriter, r *http.Request) {
	out := map[string]interface{}{}
	for _, gw := range paymentGateways {
		where, args := paymentGatewayFilter(gw)
		var row struct {
			Success int64    `gorm:"column:success"`
			Failed  int64    `gorm:"column:failed"`
			AvgMs   *float64 `gorm:"column:avg_ms"`
		}
		_ = h.db.WithContext(r.Context()).Raw(
			`SELECT COUNT(*) FILTER (WHERE status = 'completed') AS success,
			        COUNT(*) FILTER (WHERE status = 'failed') AS failed,
			        AVG(EXTRACT(EPOCH FROM (paid_at - created_at)) * 1000) FILTER (WHERE status = 'completed' AND paid_at IS NOT NULL) AS avg_ms
			 FROM payments WHERE created_at > now() - interval '24 hours' AND `+where, args...).Scan(&row)
		item := map[string]interface{}{"success": row.Success, "failed": row.Failed, "success_rate_24h": nil, "avg_ms": nil}
		if total := row.Success + row.Failed; total > 0 {
			item["success_rate_24h"] = float64(row.Success) * 100 / float64(total)
		}
		if row.AvgMs != nil {
			item["avg_ms"] = *row.AvgMs
		}
		out[gw] = item
	}
	response.Success(w, http.StatusOK, "Payment health", out)
}

// GET /admin/system-settings/payment-methods/history?limit=
func (h *Handler) PaymentMethodsHistory(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if n, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && n > 0 {
		limit = n
	}
	if limit > 200 {
		limit = 200
	}
	var rows []struct {
		ID        uuid.UUID  `gorm:"column:id"`
		UserID    *uuid.UUID `gorm:"column:user_id"`
		AdminName *string    `gorm:"column:admin_name"`
		At        time.Time  `gorm:"column:created_at"`
		NewValue  *string    `gorm:"column:new_value"`
	}
	if err := h.db.WithContext(r.Context()).Raw(
		`SELECT a.id, a.user_id, u.full_name AS admin_name, a.created_at, a.new_value::text AS new_value
		 FROM audit_logs a LEFT JOIN users u ON u.id = a.user_id
		 WHERE a.resource_type = ? ORDER BY a.created_at DESC LIMIT ?`, paymentSettingsGroup, limit).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "ইতিহাস লোড ব্যর্থ | Could not load history")
		return
	}
	out := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		item := map[string]interface{}{"id": row.ID, "admin_id": row.UserID, "admin_name": row.AdminName,
			"at": row.At.UTC().Format(time.RFC3339), "gateway": "", "changes": []settingChange{}}
		if row.NewValue != nil {
			var payload struct {
				Gateway string          `json:"gateway"`
				Changes []settingChange `json:"changes"`
			}
			if json.Unmarshal([]byte(*row.NewValue), &payload) == nil {
				item["gateway"] = payload.Gateway
				if payload.Changes != nil {
					item["changes"] = payload.Changes
				}
			}
		}
		out = append(out, item)
	}
	response.Success(w, http.StatusOK, "Payment settings history", out)
}

// migratePaymentSecretsToEncrypted encrypts any plaintext secret still stored. Idempotent.
func (h *Handler) migratePaymentSecretsToEncrypted(ctx context.Context) {
	if h.db == nil {
		return
	}
	existing := h.loadGroupConfig(ctx, paymentSettingsGroup)
	if len(existing) == 0 {
		return
	}
	upd := map[string]interface{}{}
	for k, v := range existing {
		if k == "methods" || !isSecretSettingKey(k) {
			continue
		}
		if s := strVal(v); s != "" && !settingscrypt.IsEncrypted(s) {
			if enc, err := settingscrypt.Encrypt(s); err == nil {
				upd[k] = enc
			}
		}
	}
	if arr, ok := existing["methods"].([]interface{}); ok {
		changed := false
		for _, it := range arr {
			mm, ok := it.(map[string]interface{})
			if !ok {
				continue
			}
			for fk, fv := range mm {
				if isSecretSettingKey(fk) {
					if s := strVal(fv); s != "" && !settingscrypt.IsEncrypted(s) {
						if enc, err := settingscrypt.Encrypt(s); err == nil {
							mm[fk] = enc
							changed = true
						}
					}
				}
			}
		}
		if changed {
			upd["methods"] = arr
		}
	}
	if len(upd) > 0 {
		_ = h.upsertPaymentSettings(ctx, h.db, upd)
	}
}
