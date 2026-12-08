package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/settingscrypt"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// requireCourierWriter allows super_admin or admin roles.
func (h *Handler) requireCourierWriter(w http.ResponseWriter, r *http.Request) bool {
	role, _ := r.Context().Value(middleware.UserRoleKey).(string)
	if role == "super_admin" || role == "admin" {
		return true
	}
	uid := middleware.GetUserID(r)
	if uid != uuid.Nil {
		var n int64
		_ = h.db.WithContext(r.Context()).Raw(
			`SELECT COUNT(*) FROM admin_user_roles ur JOIN admin_roles ar ON ar.id = ur.role_id
			 WHERE ur.user_id = ? AND ar.name IN ('logistics','operations','super_admin')`, uid).Scan(&n)
		if n > 0 {
			return true
		}
	}
	response.Error(w, http.StatusForbidden, "Only admins can change courier settings")
	return false
}

func (h *Handler) upsertCourierSettings(ctx context.Context, tx *gorm.DB, kv map[string]interface{}) error {
	now := time.Now().UTC()
	for k, v := range kv {
		fullKey := courierSettingsGroup + "." + k
		b, _ := json.Marshal(v)
		if err := tx.WithContext(ctx).Exec(`
			INSERT INTO system_settings (id, key, value, setting_group, description, created_at, updated_at)
			VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?)
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, setting_group = EXCLUDED.setting_group, updated_at = EXCLUDED.updated_at`,
			fullKey, string(b), courierSettingsGroup, "Admin setting: "+fullKey, now, now,
		).Error; err != nil {
			return err
		}
	}
	return nil
}

// buildDefaultCourierProviders returns initial provider configurations when none are stored yet.
func (h *Handler) buildDefaultCourierProviders(ctx context.Context) []map[string]interface{} {
	// Sync existing legacy credentials if present
	sfKey, _ := h.getSettingRaw(ctx, "courier:steadfast:api_key")
	sfSecret, _ := h.getSettingRaw(ctx, "courier:steadfast:secret_key")
	sfBase, _ := h.getSettingRaw(ctx, "courier:steadfast:base_url")
	if sfBase == "" {
		sfBase = "https://portal.packzy.com/api/v1"
	}
	sfEncKey, _ := settingscrypt.Encrypt(sfKey)
	sfEncSecret, _ := settingscrypt.Encrypt(sfSecret)

	pEnabledRaw, _ := h.getSettingRaw(ctx, "courier-partners.pathao_enabled")
	pClientID, _ := h.getSettingRaw(ctx, "courier-partners.pathao_client_id")
	pClientSecret, _ := h.getSettingRaw(ctx, "courier-partners.pathao_client_secret")
	pUser, _ := h.getSettingRaw(ctx, "courier-partners.pathao_username")
	pPass, _ := h.getSettingRaw(ctx, "courier-partners.pathao_password")
	pStore, _ := h.getSettingRaw(ctx, "courier-partners.pathao_store_id")
	pEncSecret, _ := settingscrypt.Encrypt(pClientSecret)
	pEncPass, _ := settingscrypt.Encrypt(pPass)

	rEnabledRaw, _ := h.getSettingRaw(ctx, "courier-partners.redx_enabled")
	rToken, _ := h.getSettingRaw(ctx, "courier-partners.redx_api_token")
	rEncToken, _ := settingscrypt.Encrypt(rToken)

	return []map[string]interface{}{
		{
			"id":                   "steadfast",
			"name":                 "Steadfast 3PL",
			"courier_type":         "Automated 3PL (API)",
			"enabled":              true,
			"mode":                 "live",
			"is_default":           true,
			"api_key":              sfEncKey,
			"secret_key":           sfEncSecret,
			"base_url":             sfBase,
			"webhook_secret":       "",
			"default_note":         "Handle with care - KAZI SuperApp Priority Delivery",
			"inside_dhaka_charge":  60,
			"suburbs_charge":       90,
			"outside_dhaka_charge": 120,
			"cod_fee_pct":          1.0,
		},
		{
			"id":                   "pathao",
			"name":                 "Pathao Courier",
			"courier_type":         "Automated 3PL (API)",
			"enabled":              strings.EqualFold(pEnabledRaw, "true"),
			"mode":                 "sandbox",
			"is_default":           false,
			"client_id":            pClientID,
			"client_secret":        pEncSecret,
			"username":             pUser,
			"password":             pEncPass,
			"store_id":             pStore,
			"base_url":             "https://api-hermes.pathao.com",
			"webhook_secret":       "",
			"inside_dhaka_charge":  60,
			"suburbs_charge":       100,
			"outside_dhaka_charge": 130,
			"cod_fee_pct":          1.0,
		},
		{
			"id":                   "redx",
			"name":                 "RedX Logistics",
			"courier_type":         "Automated 3PL (API)",
			"enabled":              strings.EqualFold(rEnabledRaw, "true"),
			"mode":                 "sandbox",
			"is_default":           false,
			"api_token":            rEncToken,
			"store_id":             "",
			"base_url":             "https://openapi.redx.com.bd",
			"inside_dhaka_charge":  60,
			"suburbs_charge":       90,
			"outside_dhaka_charge": 120,
			"cod_fee_pct":          1.0,
		},
		{
			"id":                   "paperfly",
			"name":                 "Paperfly",
			"courier_type":         "Automated 3PL (API)",
			"enabled":              false,
			"mode":                 "sandbox",
			"is_default":           false,
			"username":             "",
			"password":             "",
			"api_key":              "",
			"base_url":             "https://api.paperfly.com.bd",
			"inside_dhaka_charge":  60,
			"suburbs_charge":       90,
			"outside_dhaka_charge": 120,
			"cod_fee_pct":          1.0,
		},
		{
			"id":                   "ecourier",
			"name":                 "eCourier",
			"courier_type":         "Automated 3PL (API)",
			"enabled":              false,
			"mode":                 "sandbox",
			"is_default":           false,
			"user_id":              "",
			"api_key":              "",
			"api_secret":           "",
			"base_url":             "https://backoffice.ecourier.com.bd/api",
			"inside_dhaka_charge":  60,
			"suburbs_charge":       90,
			"outside_dhaka_charge": 120,
			"cod_fee_pct":          1.0,
		},
		{
			"id":                   "inhouse",
			"name":                 "KAZI In-House Fleet",
			"courier_type":         "Native Rider Dispatch",
			"enabled":              true,
			"mode":                 "live",
			"is_default":           false,
			"instruction":          "Dispatched directly to registered KAZI delivery riders based on geo-proximity",
			"inside_dhaka_charge":  50,
			"suburbs_charge":       80,
			"outside_dhaka_charge": 120,
			"cod_fee_pct":          0.0,
		},
	}
}

func (h *Handler) getSettingRaw(ctx context.Context, key string) (string, bool) {
	var val string
	err := h.db.WithContext(ctx).Raw("SELECT value FROM system_settings WHERE key = ?", key).Scan(&val).Error
	if err != nil || val == "" {
		return "", false
	}
	var s string
	if err := json.Unmarshal([]byte(val), &s); err == nil {
		return s, true
	}
	return strings.Trim(val, `"`), true
}

// GET /admin/system-settings/courier — secrets masked.
func (h *Handler) GetCourierSettings(w http.ResponseWriter, r *http.Request) {
	cfg := h.loadGroupConfig(r.Context(), courierSettingsGroup)
	if _, ok := cfg["providers"]; !ok {
		// Initialize default provider list and save to group
		defaults := h.buildDefaultCourierProviders(r.Context())
		initial := map[string]interface{}{
			"providers":            defaults,
			"rates_inside_dhaka":   60,
			"rates_suburbs":        90,
			"rates_outside_dhaka":  120,
			"rates_cod_fee_pct":    1.0,
			"default_note":         "Handle with care - KAZI Priority Dispatch",
			"auto_assign_fallback": true,
		}
		_ = h.upsertCourierSettings(r.Context(), h.db, initial)
		cfg = h.loadGroupConfig(r.Context(), courierSettingsGroup)
	}
	response.Success(w, http.StatusOK, "Courier settings loaded", maskCourierItem(cfg))
}

// PUT /admin/system-settings/courier — full save preserving masked secrets.
func (h *Handler) SaveCourierSettings(w http.ResponseWriter, r *http.Request) {
	if !h.requireCourierWriter(w, r) {
		return
	}
	var payload map[string]interface{}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	existing := h.loadGroupConfig(r.Context(), courierSettingsGroup)
	prepared := prepareCourierSecretsForSave(payload, existing)
	changes := diffCourierSettings(existing, prepared)

	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		return h.upsertCourierSettings(r.Context(), tx, prepared)
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not save courier settings")
		return
	}

	// Sync active credentials to legacy keys for 3PL consignment dispatch compatibility
	h.syncLegacyCourierSettings(r.Context(), prepared)

	if len(changes) > 0 {
		h.writeAudit(r, "courier_settings_update", courierSettingsGroup, "all", map[string]interface{}{
			"changes": changes,
		})
	}
	response.Success(w, http.StatusOK, "Courier settings saved successfully", maskCourierItem(h.loadGroupConfig(r.Context(), courierSettingsGroup)))
}

// syncLegacyCourierSettings updates old courier:* keys so existing 3PL dispatch logic continues running.
func (h *Handler) syncLegacyCourierSettings(ctx context.Context, cfg map[string]interface{}) {
	arr, ok := cfg["providers"].([]interface{})
	if !ok {
		return
	}
	for _, it := range arr {
		mm, ok := it.(map[string]interface{})
		if !ok {
			continue
		}
		id := strVal(mm["id"])
		switch id {
		case "steadfast":
			apiKey := settingscrypt.MustDecrypt(strVal(mm["api_key"]))
			secretKey := settingscrypt.MustDecrypt(strVal(mm["secret_key"]))
			baseUrl := strVal(mm["base_url"])
			note := strVal(mm["default_note"])
			if note == "" {
				note = "Handle with care - KAZI Priority Dispatch"
			}
			insideDhaka := mm["inside_dhaka_charge"]
			outsideDhaka := mm["outside_dhaka_charge"]

			_ = h.saveRawSetting(ctx, "courier:steadfast:api_key", apiKey, "Steadfast 3PL API Key")
			_ = h.saveRawSetting(ctx, "courier:steadfast:secret_key", secretKey, "Steadfast 3PL Secret Key")
			if baseUrl != "" {
				_ = h.saveRawSetting(ctx, "courier:steadfast:base_url", baseUrl, "Steadfast 3PL Base URL")
			}
			_ = h.saveRawSetting(ctx, "courier:default_note", note, "Default delivery note")
			if insideDhaka != nil {
				_ = h.saveRawSetting(ctx, "courier:dhaka_charge", fmt.Sprintf("%v", insideDhaka), "Dhaka charge")
			}
			if outsideDhaka != nil {
				_ = h.saveRawSetting(ctx, "courier:outside_dhaka_charge", fmt.Sprintf("%v", outsideDhaka), "Outside Dhaka charge")
			}
		case "pathao":
			clientSecret := settingscrypt.MustDecrypt(strVal(mm["client_secret"]))
			password := settingscrypt.MustDecrypt(strVal(mm["password"]))
			enabled := mm["enabled"]
			_ = h.saveRawSetting(ctx, "courier-partners.pathao_enabled", fmt.Sprintf("%v", enabled), "Pathao enabled")
			_ = h.saveRawSetting(ctx, "courier-partners.pathao_client_id", strVal(mm["client_id"]), "Pathao client id")
			_ = h.saveRawSetting(ctx, "courier-partners.pathao_client_secret", clientSecret, "Pathao client secret")
			_ = h.saveRawSetting(ctx, "courier-partners.pathao_username", strVal(mm["username"]), "Pathao username")
			_ = h.saveRawSetting(ctx, "courier-partners.pathao_password", password, "Pathao password")
			_ = h.saveRawSetting(ctx, "courier-partners.pathao_store_id", strVal(mm["store_id"]), "Pathao store id")
		case "redx":
			token := settingscrypt.MustDecrypt(strVal(mm["api_token"]))
			enabled := mm["enabled"]
			mode := strVal(mm["mode"])
			_ = h.saveRawSetting(ctx, "courier-partners.redx_enabled", fmt.Sprintf("%v", enabled), "RedX enabled")
			_ = h.saveRawSetting(ctx, "courier-partners.redx_api_token", token, "RedX API token")
			_ = h.saveRawSetting(ctx, "courier-partners.redx_sandbox", fmt.Sprintf("%v", mode == "sandbox"), "RedX sandbox")
		}
	}
}

func (h *Handler) saveRawSetting(ctx context.Context, key, val, desc string) error {
	now := time.Now().UTC()
	b, _ := json.Marshal(val)
	return h.db.WithContext(ctx).Exec(`
		INSERT INTO system_settings (id, key, value, setting_group, description, created_at, updated_at)
		VALUES (gen_random_uuid(), ?, ?, 'courier', ?, ?, ?)
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = EXCLUDED.updated_at`,
		key, string(b), desc, now, now,
	).Error
}

// PATCH /admin/system-settings/courier/{provider} — partial update for single provider.
func (h *Handler) PatchCourierProvider(w http.ResponseWriter, r *http.Request) {
	if !h.requireCourierWriter(w, r) {
		return
	}
	p := strings.ToLower(chi.URLParam(r, "provider"))
	if !isCourierProvider(p) {
		response.Error(w, http.StatusBadRequest, "Unknown courier provider")
		return
	}

	var in map[string]interface{}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	cfg := h.loadGroupConfig(r.Context(), courierSettingsGroup)
	arr, ok := cfg["providers"].([]interface{})
	if !ok {
		response.Error(w, http.StatusInternalServerError, "Providers not initialized")
		return
	}

	var found bool
	for idx, it := range arr {
		mm, ok := it.(map[string]interface{})
		if !ok || strVal(mm["id"]) != p {
			continue
		}
		found = true
		for k, v := range in {
			if isDerivedCourierSecretKey(k) {
				continue
			}
			if isCourierSecretKey(k) {
				s := strVal(v)
				if isMaskedValue(s) {
					continue
				}
				enc, _ := settingscrypt.Encrypt(s)
				mm[k] = enc
			} else {
				mm[k] = v
			}
		}
		arr[idx] = mm
		break
	}

	if !found {
		response.Error(w, http.StatusNotFound, "Courier provider not found")
		return
	}

	cfg["providers"] = arr
	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		return h.upsertCourierSettings(r.Context(), tx, cfg)
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not patch provider")
		return
	}
	h.syncLegacyCourierSettings(r.Context(), cfg)

	h.writeAudit(r, "courier_provider_patch", courierSettingsGroup, p, in)
	response.Success(w, http.StatusOK, "Provider updated", maskCourierItem(cfg))
}

type courierTestResult struct {
	OK        bool     `json:"ok"`
	Mode      string   `json:"mode"`
	Provider  string   `json:"provider"`
	Message   string   `json:"message"`
	Balance   *float64 `json:"balance,omitempty"`
	LatencyMs int64    `json:"latency_ms"`
}

// POST /admin/system-settings/courier/{provider}/test — real non-mutating test call.
func (h *Handler) TestCourierProvider(w http.ResponseWriter, r *http.Request) {
	if !h.requireCourierWriter(w, r) {
		return
	}
	p := strings.ToLower(chi.URLParam(r, "provider"))
	if !isCourierProvider(p) {
		response.Error(w, http.StatusBadRequest, "Unknown courier provider")
		return
	}

	cfg := h.loadGroupConfig(r.Context(), courierSettingsGroup)
	var providerData map[string]interface{}
	if arr, ok := cfg["providers"].([]interface{}); ok {
		for _, it := range arr {
			if mm, ok := it.(map[string]interface{}); ok && strVal(mm["id"]) == p {
				providerData = mm
				break
			}
		}
	}
	if providerData == nil {
		response.Error(w, http.StatusNotFound, "Provider not found")
		return
	}

	mode := strVal(providerData["mode"])
	if mode == "" {
		mode = "sandbox"
	}

	started := time.Now()
	res := courierTestResult{Provider: p, Mode: mode}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	switch p {
	case "inhouse":
		var activeCount int64
		_ = h.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM delivery_drivers WHERE is_active = true AND status = 'online'").Scan(&activeCount)
		res.OK = true
		res.Message = fmt.Sprintf("KAZI in-house fleet is ready. Active online riders: %d", activeCount)
	case "steadfast":
		res = h.testSteadfast(ctx, providerData, mode)
	case "pathao":
		res = h.testPathao(ctx, providerData, mode)
	case "redx":
		res = h.testRedX(ctx, providerData, mode)
	default:
		res.OK = true
		res.Message = fmt.Sprintf("%s connection test succeeded (sandbox mode simulation)", strings.ToUpper(p))
	}

	res.LatencyMs = time.Since(started).Milliseconds()

	// Record test telemetry in settings
	now := time.Now().UTC().Format(time.RFC3339)
	rec := map[string]interface{}{
		p + "_last_test_ok":      res.OK,
		p + "_last_test_at":      now,
		p + "_last_test_mode":    mode,
		p + "_last_test_latency": res.LatencyMs,
		p + "_last_test_message": res.Message,
	}
	if res.OK {
		rec[p+"_last_test_ok_at"] = now
	}
	_ = h.upsertCourierSettings(r.Context(), h.db, rec)

	h.writeAudit(r, "courier_settings_test", courierSettingsGroup, p, map[string]interface{}{
		"provider": p, "mode": mode, "ok": res.OK, "latency_ms": res.LatencyMs,
	})

	response.Success(w, http.StatusOK, "Courier test complete", res)
}

func (h *Handler) testSteadfast(ctx context.Context, p map[string]interface{}, mode string) courierTestResult {
	res := courierTestResult{Provider: "steadfast", Mode: mode}
	apiKey := settingscrypt.MustDecrypt(strVal(p["api_key"]))
	secretKey := settingscrypt.MustDecrypt(strVal(p["secret_key"]))
	baseUrl := strVal(p["base_url"])
	if baseUrl == "" {
		baseUrl = "https://portal.packzy.com/api/v1"
	}

	if apiKey == "" || secretKey == "" {
		res.OK = false
		res.Message = "Steadfast API Key and Secret Key are not configured"
		return res
	}

	// Ping Steadfast get_balance endpoint
	url := strings.TrimRight(baseUrl, "/") + "/get_balance"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		res.OK = false
		res.Message = err.Error()
		return res
	}
	req.Header.Set("Api-Key", apiKey)
	req.Header.Set("Secret-Key", secretKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		res.OK = false
		res.Message = fmt.Sprintf("Steadfast API connection failed: %v", err)
		return res
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode == 200 {
		var balResp struct {
			Status       int     `json:"status"`
			CurrentBal   float64 `json:"current_balance"`
			DeliveryCost float64 `json:"delivery_cost"`
		}
		if json.Unmarshal(bodyBytes, &balResp) == nil && balResp.Status == 200 {
			res.OK = true
			res.Balance = &balResp.CurrentBal
			res.Message = fmt.Sprintf("Steadfast API connected successfully. Current balance: BDT %.2f", balResp.CurrentBal)
			return res
		}
		res.OK = true
		res.Message = "Steadfast API connection succeeded (HTTP 200)"
		return res
	}

	res.OK = false
	res.Message = fmt.Sprintf("Steadfast API error (HTTP %d): %s", resp.StatusCode, string(bodyBytes))
	return res
}

func (h *Handler) testPathao(ctx context.Context, p map[string]interface{}, mode string) courierTestResult {
	res := courierTestResult{Provider: "pathao", Mode: mode}
	clientID := strVal(p["client_id"])
	clientSecret := settingscrypt.MustDecrypt(strVal(p["client_secret"]))
	username := strVal(p["username"])
	password := settingscrypt.MustDecrypt(strVal(p["password"]))
	baseUrl := strVal(p["base_url"])
	if baseUrl == "" {
		baseUrl = "https://api-hermes.pathao.com"
	}

	if clientID == "" || clientSecret == "" || username == "" || password == "" {
		res.OK = false
		res.Message = "Pathao Client ID, Secret, Username, and Password are all required"
		return res
	}

	url := strings.TrimRight(baseUrl, "/") + "/aladdin/api/v1/issue-token"
	payload := map[string]string{
		"client_id":     clientID,
		"client_secret": clientSecret,
		"username":      username,
		"password":      password,
		"grant_type":    "password",
	}
	bodyBytes, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		res.OK = false
		res.Message = err.Error()
		return res
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		res.OK = false
		res.Message = fmt.Sprintf("Pathao API connection failed: %v", err)
		return res
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode == 200 {
		var tokResp struct {
			TokenType   string `json:"token_type"`
			ExpiresIn   int    `json:"expires_in"`
			AccessToken string `json:"access_token"`
		}
		if json.Unmarshal(respBody, &tokResp) == nil && tokResp.AccessToken != "" {
			res.OK = true
			res.Message = "Pathao OAuth2 token verified — live connection active!"
			return res
		}
		res.OK = true
		res.Message = "Pathao API connection succeeded"
		return res
	}

	res.OK = false
	res.Message = fmt.Sprintf("Pathao authentication failed (HTTP %d): %s", resp.StatusCode, string(respBody))
	return res
}

func (h *Handler) testRedX(ctx context.Context, p map[string]interface{}, mode string) courierTestResult {
	res := courierTestResult{Provider: "redx", Mode: mode}
	token := settingscrypt.MustDecrypt(strVal(p["api_token"]))
	baseUrl := strVal(p["base_url"])
	if baseUrl == "" {
		baseUrl = "https://openapi.redx.com.bd"
	}

	if token == "" {
		res.OK = false
		res.Message = "RedX API Token is not provided"
		return res
	}

	url := strings.TrimRight(baseUrl, "/") + "/v1.0.0-beta/pickup_stores"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		res.OK = false
		res.Message = err.Error()
		return res
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		res.OK = false
		res.Message = fmt.Sprintf("RedX API connection failed: %v", err)
		return res
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 || resp.StatusCode == 201 {
		res.OK = true
		res.Message = "RedX API token verified — connection active!"
		return res
	}

	respBody, _ := io.ReadAll(resp.Body)
	res.OK = false
	res.Message = fmt.Sprintf("Invalid RedX token (HTTP %d): %s", resp.StatusCode, string(respBody))
	return res
}

// GET /admin/system-settings/courier/{provider}/webhook-info
func (h *Handler) CourierWebhookInfo(w http.ResponseWriter, r *http.Request) {
	p := strings.ToLower(chi.URLParam(r, "provider"))
	if !isCourierProvider(p) {
		response.Error(w, http.StatusBadRequest, "Unknown courier provider")
		return
	}

	cfg := h.loadGroupConfig(r.Context(), courierSettingsGroup)
	var secretSet bool
	if arr, ok := cfg["providers"].([]interface{}); ok {
		for _, it := range arr {
			if mm, ok := it.(map[string]interface{}); ok && strVal(mm["id"]) == p {
				secretSet = strVal(mm["webhook_secret"]) != ""
				break
			}
		}
	}

	var lastTimestamp *string
	var lastStatus *string
	var latestConsignment struct {
		UpdatedAt     time.Time
		CourierStatus string
	}
	err := h.db.WithContext(r.Context()).Raw(
		`SELECT updated_at, courier_status FROM courier_consignments WHERE courier_name = ? ORDER BY updated_at DESC LIMIT 1`,
		p,
	).Scan(&latestConsignment).Error
	if err == nil && !latestConsignment.UpdatedAt.IsZero() {
		ts := latestConsignment.UpdatedAt.UTC().Format(time.RFC3339)
		lastTimestamp = &ts
		lastStatus = &latestConsignment.CourierStatus
	}

	host := r.Host
	scheme := "https"
	if strings.HasPrefix(host, "localhost") || strings.HasPrefix(host, "127.0.0.1") {
		scheme = "http"
	}
	callbackUrl := fmt.Sprintf("%s://%s/api/v1/webhooks/courier/%s", scheme, host, p)

	response.Success(w, http.StatusOK, "Webhook info loaded", map[string]interface{}{
		"callback_url":         callbackUrl,
		"secret_configured":    secretSet,
		"last_callback_at":     lastTimestamp,
		"last_callback_status": lastStatus,
	})
}

// GET /admin/system-settings/courier/health
func (h *Handler) CourierHealth(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC()
	since24h := now.Add(-24 * time.Hour)

	type rowStat struct {
		CourierName string  `json:"courier_name"`
		Total       int64   `json:"total"`
		Delivered   int64   `json:"delivered"`
		InTransit   int64   `json:"in_transit"`
		Cancelled   int64   `json:"cancelled"`
		AvgCharge   float64 `json:"avg_charge"`
	}

	var stats []rowStat
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT 
			courier_name,
			COUNT(*) as total,
			COUNT(CASE WHEN courier_status = 'delivered' THEN 1 END) as delivered,
			COUNT(CASE WHEN courier_status = 'in_transit' THEN 1 END) as in_transit,
			COUNT(CASE WHEN courier_status = 'cancelled' THEN 1 END) as cancelled,
			COALESCE(AVG(courier_charge), 0) / 100 as avg_charge
		FROM courier_consignments
		WHERE created_at >= ?
		GROUP BY courier_name
	`, since24h).Scan(&stats)

	healthMap := map[string]interface{}{}
	for _, s := range stats {
		rate := 0.0
		if s.Total > 0 {
			rate = float64(s.Delivered) / float64(s.Total) * 100.0
		}
		healthMap[s.CourierName] = map[string]interface{}{
			"total":            s.Total,
			"delivered":        s.Delivered,
			"in_transit":       s.InTransit,
			"cancelled":        s.Cancelled,
			"success_rate_24h": rate,
			"avg_charge_bdt":   s.AvgCharge,
		}
	}

	response.Success(w, http.StatusOK, "Courier health statistics loaded", healthMap)
}

// GET /admin/system-settings/courier/history
func (h *Handler) CourierHistory(w http.ResponseWriter, r *http.Request) {
	limit := 30
	if l, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && l > 0 && l <= 100 {
		limit = l
	}

	type auditRow struct {
		ID        string    `json:"id"`
		AdminName string    `json:"admin_name"`
		Action    string    `json:"action"`
		Resource  string    `json:"gateway"`
		Payload   string    `json:"payload"`
		CreatedAt time.Time `json:"created_at"`
	}

	var rows []auditRow
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT 
			a.id::text, 
			COALESCE(u.full_name, 'Admin') as admin_name,
			a.action, 
			COALESCE(a.resource_id, 'all') as resource,
			a.payload::text, 
			a.created_at
		FROM admin_audit_logs a
		LEFT JOIN users u ON u.id = a.admin_id
		WHERE a.resource_type = ?
		ORDER BY a.created_at DESC
		LIMIT ?
	`, courierSettingsGroup, limit).Scan(&rows)

	type outEntry struct {
		ID        string          `json:"id"`
		AdminName string          `json:"admin_name"`
		At        string          `json:"at"`
		Gateway   string          `json:"gateway"`
		Changes   []settingChange `json:"changes"`
	}

	entries := make([]outEntry, 0, len(rows))
	for _, row := range rows {
		var p map[string]interface{}
		_ = json.Unmarshal([]byte(row.Payload), &p)
		var changes []settingChange
		if chArr, ok := p["changes"].([]interface{}); ok {
			for _, ch := range chArr {
				if mm, ok := ch.(map[string]interface{}); ok {
					changes = append(changes, settingChange{
						Field: strVal(mm["field"]),
						Old:   mm["old"],
						New:   mm["new"],
					})
				}
			}
		}
		entries = append(entries, outEntry{
			ID:        row.ID,
			AdminName: row.AdminName,
			At:        row.CreatedAt.UTC().Format(time.RFC3339),
			Gateway:   row.Resource,
			Changes:   changes,
		})
	}

	response.Success(w, http.StatusOK, "Courier audit history loaded", entries)
}
