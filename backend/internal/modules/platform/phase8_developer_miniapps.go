package platform

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

func (h *Handler) RegisterPhase8DeveloperRoutes(api chi.Router, authMw, optMw func(http.Handler) http.Handler) {
	// Developer Portal: API Keys & Webhooks
	api.Route("/developer", func(dev chi.Router) {
		dev.Use(authMw)
		dev.Get("/keys", h.ListMyAPIKeys)
		dev.Post("/keys", h.CreateAPIKey)
		dev.Delete("/keys/{id}", h.RevokeAPIKey)
		dev.Get("/webhooks", h.ListMyWebhooks)
		dev.Post("/webhooks", h.CreateWebhook)
		dev.Post("/webhooks/{id}/test", h.TestWebhookDelivery)
	})

	// POS API Key-Authenticated Endpoint
	api.Get("/pos/ping", h.POSPingWithAPIKey)

	// Mini-App Store & Sandbox Runtime
	api.Route("/mini-apps", func(ma chi.Router) {
		ma.With(optMw).Get("/", h.ListMiniApps)
		ma.Group(func(p chi.Router) {
			p.Use(authMw)
			p.Post("/", h.SubmitMiniApp)
			p.Post("/{id}/install", h.InstallMiniApp)
		})
	})
}

func (h *Handler) RegisterPhase8AdminDeveloperRoutes(p chi.Router) {
	p.Get("/mini-apps", h.AdminListMiniApps)
	p.Put("/mini-apps/{id}/review", h.AdminReviewMiniApp)
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func randomAPIKey() (plaintext, prefix, hash string) {
	b := make([]byte, 20)
	_, _ = rand.Read(b)
	plaintext = "kz_live_" + hex.EncodeToString(b)
	prefix = plaintext[:10]
	hash = sha256Hex(plaintext)
	return
}

func (h *Handler) resolveMiniAppMerchantID(r *http.Request, uid uuid.UUID) string {
	if managedID, ok := middleware.GetManagedMerchantID(r.Context()); ok {
		return managedID.String()
	}
	var midStr string
	_ = h.db.Raw(`SELECT id::text FROM merchants WHERE user_id = ? LIMIT 1`, uid).Scan(&midStr).Error
	return midStr
}

func (h *Handler) ListMyAPIKeys(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	midStr := h.resolveMiniAppMerchantID(r, uid)

	var rows []struct {
		ID              uuid.UUID  `json:"id"`
		Name            string     `json:"name"`
		KeyPrefix       string     `json:"key_prefix"`
		PermissionsJSON string     `json:"-"`
		RateLimit       int        `json:"rate_limit"`
		IsActive        bool       `json:"is_active"`
		LastUsedAt      *time.Time `json:"last_used_at"`
		CreatedAt       time.Time  `json:"created_at"`
	}
	_ = h.db.Raw(`
		SELECT id, COALESCE(name, 'API Key') AS name, key_prefix,
		       COALESCE(array_to_json(permissions), '[]')::text AS permissions_json,
		       COALESCE(rate_limit, 1000) AS rate_limit, is_active, last_used_at, created_at
		FROM api_keys
		WHERE (user_id = ? OR (? <> '' AND merchant_id::text = ?)) AND is_active = true
		ORDER BY created_at DESC LIMIT 30
	`, uid, midStr, midStr).Scan(&rows).Error

	type keyResp struct {
		ID          uuid.UUID  `json:"id"`
		Name        string     `json:"name"`
		KeyPrefix   string     `json:"key_prefix"`
		Permissions []string   `json:"permissions"`
		RateLimit   int        `json:"rate_limit"`
		IsActive    bool       `json:"is_active"`
		LastUsedAt  *time.Time `json:"last_used_at"`
		CreatedAt   time.Time  `json:"created_at"`
	}
	out := make([]keyResp, 0, len(rows))
	for _, row := range rows {
		var perms []string
		_ = json.Unmarshal([]byte(row.PermissionsJSON), &perms)
		out = append(out, keyResp{
			ID:          row.ID,
			Name:        row.Name,
			KeyPrefix:   row.KeyPrefix,
			Permissions: perms,
			RateLimit:   row.RateLimit,
			IsActive:    row.IsActive,
			LastUsedAt:  row.LastUsedAt,
			CreatedAt:   row.CreatedAt,
		})
	}
	response.Success(w, http.StatusOK, "", map[string]interface{}{"keys": out})
}

func (h *Handler) CreateAPIKey(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		Name        string   `json:"name"`
		Permissions []string `json:"permissions"`
		RateLimit   int      `json:"rate_limit"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "name is required")
		return
	}
	if len(req.Permissions) == 0 {
		req.Permissions = []string{"orders:read", "pos:sync", "webhooks:write"}
	}
	if req.RateLimit <= 0 {
		req.RateLimit = 1000
	}

	var midPtr *uuid.UUID
	midStr := h.resolveMiniAppMerchantID(r, uid)
	if mid, err := uuid.Parse(midStr); err == nil {
		midPtr = &mid
	}

	plain, prefix, hash := randomAPIKey()
	id := uuid.New()
	if err := h.db.Exec(`
		INSERT INTO api_keys (id, user_id, merchant_id, name, key_hash, key_prefix, permissions, rate_limit, is_active)
		VALUES (?, ?, ?, ?, ?, ?, COALESCE(string_to_array(NULLIF(CAST(? AS text), ''), ','), '{}'::varchar[]), ?, true)
	`, id, uid, midPtr, strings.TrimSpace(req.Name), hash, prefix, strings.Join(req.Permissions, ","), req.RateLimit).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to create API key")
		return
	}

	response.Success(w, http.StatusCreated, "", map[string]interface{}{
		"id":          id,
		"name":        strings.TrimSpace(req.Name),
		"key_prefix":  prefix,
		"secret_key":  plain,
		"permissions": req.Permissions,
		"rate_limit":  req.RateLimit,
	})
}

func (h *Handler) RevokeAPIKey(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid key id")
		return
	}
	_ = h.db.Exec(`UPDATE api_keys SET is_active = false WHERE id = ? AND user_id = ?`, id, uid).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"revoked": true})
}

func (h *Handler) POSPingWithAPIKey(w http.ResponseWriter, r *http.Request) {
	rawKey := strings.TrimSpace(r.Header.Get("X-API-Key"))
	if rawKey == "" {
		response.Error(w, http.StatusUnauthorized, "X-API-Key header required")
		return
	}
	hash := sha256Hex(rawKey)
	var row struct {
		ID         uuid.UUID
		Name       string
		MerchantID *uuid.UUID
		RateLimit  int
	}
	if err := h.db.Raw(`
		SELECT id, COALESCE(name,'') AS name, merchant_id, COALESCE(rate_limit, 1000) AS rate_limit
		FROM api_keys WHERE key_hash = ? AND is_active = true LIMIT 1
	`, hash).Scan(&row).Error; err != nil || row.ID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "invalid or revoked API key")
		return
	}
	_ = h.db.Exec(`UPDATE api_keys SET last_used_at = now() WHERE id = ?`, row.ID).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"authenticated": true,
		"key_name":      row.Name,
		"merchant_id":   row.MerchantID,
		"rate_limit":    row.RateLimit,
		"pos_status":    "online",
	})
}

func (h *Handler) ListMyWebhooks(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	midStr := h.resolveMiniAppMerchantID(r, uid)
	if midStr == "" {
		response.Success(w, http.StatusOK, "", map[string]interface{}{"webhooks": []interface{}{}, "logs": []interface{}{}})
		return
	}

	var hooks []struct {
		ID            uuid.UUID  `json:"id"`
		URL           string     `json:"url"`
		EventsJSON    string     `json:"-"`
		IsActive      bool       `json:"is_active"`
		FailureCount  int        `json:"failure_count"`
		LastTriggered *time.Time `json:"last_triggered"`
	}
	_ = h.db.Raw(`
		SELECT id, url, COALESCE(array_to_json(events), '[]')::text AS events_json, is_active, failure_count, last_triggered
		FROM webhooks WHERE merchant_id::text = ? ORDER BY created_at DESC
	`, midStr).Scan(&hooks).Error

	var logs []struct {
		ID             uuid.UUID `json:"id"`
		WebhookID      uuid.UUID `json:"webhook_id"`
		EventType      string    `json:"event_type"`
		ResponseStatus int       `json:"response_status"`
		ResponseBody   string    `json:"response_body"`
		DeliveredAt    time.Time `json:"delivered_at"`
	}
	_ = h.db.Raw(`
		SELECT l.id, l.webhook_id, l.event_type, l.response_status, l.response_body, l.delivered_at
		FROM webhook_delivery_logs l
		JOIN webhooks wh ON wh.id = l.webhook_id
		WHERE wh.merchant_id::text = ?
		ORDER BY l.delivered_at DESC LIMIT 25
	`, midStr).Scan(&logs).Error

	type hookResp struct {
		ID            uuid.UUID  `json:"id"`
		URL           string     `json:"url"`
		Events        []string   `json:"events"`
		IsActive      bool       `json:"is_active"`
		FailureCount  int        `json:"failure_count"`
		LastTriggered *time.Time `json:"last_triggered"`
	}
	out := make([]hookResp, 0, len(hooks))
	for _, hk := range hooks {
		var ev []string
		_ = json.Unmarshal([]byte(hk.EventsJSON), &ev)
		out = append(out, hookResp{
			ID: hk.ID, URL: hk.URL, Events: ev, IsActive: hk.IsActive, FailureCount: hk.FailureCount, LastTriggered: hk.LastTriggered,
		})
	}
	response.Success(w, http.StatusOK, "", map[string]interface{}{"webhooks": out, "logs": logs})
}

func (h *Handler) CreateWebhook(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	midStr := h.resolveMiniAppMerchantID(r, uid)
	mid, err := uuid.Parse(midStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "merchant profile required for webhooks")
		return
	}
	var req struct {
		URL    string   `json:"url"`
		Events []string `json:"events"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.URL) == "" {
		response.Error(w, http.StatusBadRequest, "url is required")
		return
	}
	if len(req.Events) == 0 {
		req.Events = []string{"order.created", "order.delivered"}
	}
	id := uuid.New()
	secret := sha256Hex(id.String() + time.Now().String())[:32]
	if err := h.db.Exec(`
		INSERT INTO webhooks (id, merchant_id, url, events, secret_hash, is_active)
		VALUES (?, ?, ?, COALESCE(string_to_array(NULLIF(CAST(? AS text), ''), ','), '{}'::varchar[]), ?, true)
	`, id, mid, strings.TrimSpace(req.URL), strings.Join(req.Events, ","), secret).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to register webhook")
		return
	}
	response.Success(w, http.StatusCreated, "", map[string]interface{}{"id": id, "url": strings.TrimSpace(req.URL), "secret": secret})
}

func (h *Handler) TestWebhookDelivery(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid webhook id")
		return
	}
	logID := uuid.New()
	payload, _ := json.Marshal(map[string]interface{}{"event": "order.created", "test": true, "timestamp": time.Now().UTC()})
	_ = h.db.Exec(`
		INSERT INTO webhook_delivery_logs (id, webhook_id, event_type, payload, response_status, response_body)
		VALUES (?, ?, 'order.created', ?::jsonb, 200, 'OK (simulated sandbox delivery)')
	`, logID, id, string(payload)).Error
	_ = h.db.Exec(`UPDATE webhooks SET last_triggered = now() WHERE id = ?`, id).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"log_id": logID, "status": 200})
}

// ── Mini-App Store ─────────────────────────────────────────────────────

func (h *Handler) ListMiniApps(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var rows []struct {
		ID           uuid.UUID `json:"id"`
		DeveloperID  uuid.UUID `json:"developer_id"`
		Name         string    `json:"name"`
		Slug         string    `json:"slug"`
		Description  string    `json:"description"`
		IconURL      string    `json:"icon_url"`
		AppURL       string    `json:"app_url"`
		Category     string    `json:"category"`
		Version      string    `json:"version"`
		Status       string    `json:"status"`
		InstallCount int       `json:"install_count"`
		Installed    bool      `json:"installed"`
	}
	_ = h.db.Raw(`
		SELECT m.id, m.developer_id, m.name, m.slug, COALESCE(m.description, '') AS description,
		       COALESCE(m.icon_url, '') AS icon_url, COALESCE(m.app_url, '') AS app_url,
		       COALESCE(m.category, 'utility') AS category, COALESCE(m.version, '1.0.0') AS version,
		       m.status, m.install_count,
		       CASE WHEN ? <> '00000000-0000-0000-0000-000000000000'::uuid
		            THEN EXISTS(SELECT 1 FROM mini_app_installs mi WHERE mi.mini_app_id = m.id AND mi.user_id = ?)
		            ELSE false END AS installed
		FROM mini_apps m
		WHERE m.status = 'approved' OR m.developer_id = ?
		ORDER BY m.install_count DESC, m.created_at DESC
	`, uid, uid, uid).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"mini_apps": rows})
}

func (h *Handler) SubmitMiniApp(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		Name        string `json:"name"`
		Slug        string `json:"slug"`
		Description string `json:"description"`
		IconURL     string `json:"icon_url"`
		AppURL      string `json:"app_url"`
		Category    string `json:"category"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.AppURL) == "" {
		response.Error(w, http.StatusBadRequest, "name and app_url are required")
		return
	}
	slug := sanitizeSlug(req.Slug)
	if slug == "" {
		slug = sanitizeSlug(req.Name) + "-" + uid.String()[:4]
	}
	if req.Category == "" {
		req.Category = "utility"
	}
	id := uuid.New()
	if err := h.db.Exec(`
		INSERT INTO mini_apps (id, developer_id, name, slug, description, icon_url, app_url, category, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'review')
	`, id, uid, strings.TrimSpace(req.Name), slug, strings.TrimSpace(req.Description), strings.TrimSpace(req.IconURL), strings.TrimSpace(req.AppURL), req.Category).Error; err != nil {
		response.Error(w, http.StatusBadRequest, "slug already exists or invalid payload")
		return
	}
	response.Success(w, http.StatusCreated, "", map[string]interface{}{"id": id, "slug": slug, "status": "review"})
}

func (h *Handler) InstallMiniApp(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid mini-app id")
		return
	}
	res := h.db.Exec(`
		INSERT INTO mini_app_installs (id, mini_app_id, user_id) VALUES (gen_random_uuid(), ?, ?)
		ON CONFLICT (mini_app_id, user_id) DO NOTHING
	`, id, uid)
	if res.RowsAffected > 0 {
		_ = h.db.Exec(`UPDATE mini_apps SET install_count = install_count + 1 WHERE id = ?`, id).Error
	}
	response.Success(w, http.StatusOK, "", map[string]interface{}{"installed": true})
}

func (h *Handler) AdminListMiniApps(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ID           uuid.UUID `json:"id"`
		Name         string    `json:"name"`
		Slug         string    `json:"slug"`
		AppURL       string    `json:"app_url"`
		Category     string    `json:"category"`
		Status       string    `json:"status"`
		InstallCount int       `json:"install_count"`
		CreatedAt    time.Time `json:"created_at"`
	}
	_ = h.db.Raw(`SELECT id, name, slug, COALESCE(app_url,'') AS app_url, COALESCE(category,'utility') AS category, status, install_count, created_at FROM mini_apps ORDER BY created_at DESC`).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"mini_apps": rows})
}

func (h *Handler) AdminReviewMiniApp(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid mini-app id")
		return
	}
	var req struct {
		Status string `json:"status"` // approved | rejected | suspended
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	_ = h.db.Exec(`UPDATE mini_apps SET status = ? WHERE id = ?`, req.Status, id).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"id": id, "status": req.Status})
}
