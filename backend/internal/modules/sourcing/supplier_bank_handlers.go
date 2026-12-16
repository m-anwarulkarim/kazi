package sourcing

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

func (h *Handler) AdminListSuppliers(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil || h.engine.db == nil {
		response.Error(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}
	db := h.engine.db.WithContext(r.Context())
	q := r.URL.Query()
	var conds []string
	var args []interface{}
	if st := strings.TrimSpace(q.Get("status")); st != "" && st != "all" {
		conds = append(conds, "s.status = ?")
		args = append(args, st)
	}
	if cc := strings.ToUpper(strings.TrimSpace(q.Get("country_code"))); cc != "" && cc != "ALL" {
		conds = append(conds, "(UPPER(s.country_code) = ? OR s.country_code = '')")
		args = append(args, cc)
	}
	if search := strings.TrimSpace(q.Get("q")); search != "" {
		like := "%" + strings.ToLower(search) + "%"
		conds = append(conds, "(LOWER(s.domain) LIKE ? OR LOWER(s.display_name) LIKE ?)")
		args = append(args, like, like)
	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}
	var rows []SupplierWebsite
	_ = db.Raw(`
		SELECT s.*, COALESCE(u.full_name, '') AS added_by_name
		FROM sourcing_supplier_websites s
		LEFT JOIN users u ON u.id = s.added_by`+where+`
		ORDER BY (s.status = 'temporary_active') DESC, (s.status = 'active') DESC, s.priority DESC, s.created_at DESC
		LIMIT 200`, args...).Scan(&rows).Error
	if rows == nil {
		rows = []SupplierWebsite{}
	}
	var counts struct {
		Pending int `gorm:"column:pending"`
		Lapsed  int `gorm:"column:lapsed"`
		Active  int `gorm:"column:active"`
	}
	_ = db.Raw(`
		SELECT
			COUNT(*) FILTER (WHERE status = 'temporary_active') AS pending,
			COUNT(*) FILTER (WHERE status = 'lapsed_inactive') AS lapsed,
			COUNT(*) FILTER (WHERE status = 'active') AS active
		FROM sourcing_supplier_websites
	`).Scan(&counts).Error

	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"suppliers":              rows,
		"pending_scrutiny_count": counts.Pending,
		"lapsed_count":           counts.Lapsed,
		"active_count":           counts.Active,
		"automation_settings":    LoadAutomationSettings(r.Context(), h.engine.db),
	})
}

func (h *Handler) insertSupplierWebsite(ctx context.Context, r *http.Request, addedByRole string, allowImmediateConfirm bool) (SupplierWebsite, int, string) {
	var req struct {
		URL         string `json:"url"`
		Domain      string `json:"domain"`
		DisplayName string `json:"display_name"`
		CountryCode string `json:"country_code"`
		Priority    int    `json:"priority"`
		Notes       string `json:"notes"`
		ConfirmNow  bool   `json:"confirm_now"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return SupplierWebsite{}, http.StatusBadRequest, "invalid JSON payload"
	}
	raw := strings.TrimSpace(req.URL)
	if raw == "" {
		raw = strings.TrimSpace(req.Domain)
	}
	domain, err := NormalizeAndValidateSupplierHost(raw)
	if err != nil {
		return SupplierWebsite{}, http.StatusBadRequest, err.Error()
	}
	display := strings.TrimSpace(req.DisplayName)
	if display == "" {
		display = domain
	}
	cc := strings.ToUpper(strings.TrimSpace(req.CountryCode))
	if cc == "ALL" || cc == "GLOBAL" {
		cc = ""
	} else if cc == "" {
		cc = InferCountryCodeFromSupplierDomain(domain)
	}
	prio := req.Priority
	if prio <= 0 {
		prio = 50
	}
	uid := middleware.GetUserID(r)
	cfg := LoadAutomationSettings(ctx, h.engine.db)
	now := time.Now().UTC()

	status := "temporary_active"
	var confirmedBy *uuid.UUID
	var confirmedAt, expiresAt *time.Time
	if allowImmediateConfirm && req.ConfirmNow && middleware.GetUserRole(r) == "super_admin" {
		status = "active"
		confirmedBy = &uid
		confirmedAt = &now
	} else {
		exp := now.Add(time.Duration(cfg.SupplierScrutinyDays) * 24 * time.Hour)
		expiresAt = &exp
	}

	var countryID *uuid.UUID
	if cc != "" {
		var cidStr string
		if err := h.engine.db.WithContext(ctx).Raw(`SELECT id::text FROM countries WHERE UPPER(code) = ? LIMIT 1`, cc).Scan(&cidStr).Error; err == nil {
			if parsed, pErr := uuid.Parse(strings.TrimSpace(cidStr)); pErr == nil && parsed != uuid.Nil {
				countryID = &parsed
			}
		}
	}

	id := uuid.New()
	if err := h.engine.db.WithContext(ctx).Exec(`
		INSERT INTO sourcing_supplier_websites (
			id, domain, display_name, country_id, country_code, priority, status,
			added_by, added_by_role, confirmed_by, confirmed_at, expires_unconfirmed_at, notes
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (domain) DO UPDATE SET
			display_name = EXCLUDED.display_name,
			country_code = CASE WHEN EXCLUDED.country_code <> '' THEN EXCLUDED.country_code ELSE sourcing_supplier_websites.country_code END,
			priority = GREATEST(sourcing_supplier_websites.priority, EXCLUDED.priority),
			status = CASE WHEN sourcing_supplier_websites.status = 'active' THEN 'active' ELSE EXCLUDED.status END,
			expires_unconfirmed_at = CASE WHEN sourcing_supplier_websites.status = 'active' THEN NULL ELSE EXCLUDED.expires_unconfirmed_at END,
			lapsed_at = NULL,
			updated_at = now()
	`, id, domain, display, countryID, cc, prio, status, uid, addedByRole, confirmedBy, confirmedAt, expiresAt, strings.TrimSpace(req.Notes)).Error; err != nil {
		return SupplierWebsite{}, http.StatusInternalServerError, "failed to save supplier website"
	}

	if status == "temporary_active" {
		h.notifyAdmins(ctx, "New Supplier Website Awaiting Scrutiny",
			fmt.Sprintf("%s was added to the Supplier Bank (auto-lapses in %d days unless confirmed).", domain, cfg.SupplierScrutinyDays),
			"/admin/sourcing")
	}

	var out SupplierWebsite
	_ = h.engine.db.WithContext(ctx).Raw(`SELECT * FROM sourcing_supplier_websites WHERE domain = ? LIMIT 1`, domain).Scan(&out).Error
	return out, http.StatusCreated, ""
}

func (h *Handler) AdminAddSupplier(w http.ResponseWriter, r *http.Request) {
	role := middleware.GetUserRole(r)
	out, code, errMsg := h.insertSupplierWebsite(r.Context(), r, role, true)
	if errMsg != "" {
		response.Error(w, code, errMsg)
		return
	}
	response.Success(w, http.StatusCreated, "Supplier website added", out)
}

func (h *Handler) SuggestSupplier(w http.ResponseWriter, r *http.Request) {
	cfg := LoadAutomationSettings(r.Context(), h.engine.db)
	if !cfg.AllowUserSupplierSubmit {
		response.Error(w, http.StatusForbidden, "Supplier website suggestions are currently disabled by Admin")
		return
	}
	out, code, errMsg := h.insertSupplierWebsite(r.Context(), r, middleware.GetUserRole(r), false)
	if errMsg != "" {
		response.Error(w, code, errMsg)
		return
	}
	response.Success(w, http.StatusCreated, "Supplier website submitted for review", out)
}

func (h *Handler) AdminConfirmSupplier(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid supplier id")
		return
	}
	uid := middleware.GetUserID(r)
	_ = h.engine.db.WithContext(r.Context()).Exec(`
		UPDATE sourcing_supplier_websites
		SET status = 'active', confirmed_by = ?, confirmed_at = now(), expires_unconfirmed_at = NULL, lapsed_at = NULL, updated_at = now()
		WHERE id = ?`, uid, id).Error
	response.Success(w, http.StatusOK, "Supplier confirmed permanently", map[string]interface{}{"id": id, "status": "active"})
}

func (h *Handler) AdminRejectSupplier(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid supplier id")
		return
	}
	_ = h.engine.db.WithContext(r.Context()).Exec(`
		UPDATE sourcing_supplier_websites
		SET status = 'rejected', expires_unconfirmed_at = NULL, updated_at = now()
		WHERE id = ?`, id).Error
	response.Success(w, http.StatusOK, "Supplier rejected", map[string]interface{}{"id": id, "status": "rejected"})
}

func (h *Handler) AdminReactivateSupplier(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid supplier id")
		return
	}
	uid := middleware.GetUserID(r)
	_ = h.engine.db.WithContext(r.Context()).Exec(`
		UPDATE sourcing_supplier_websites
		SET status = 'active', confirmed_by = ?, confirmed_at = now(), expires_unconfirmed_at = NULL, lapsed_at = NULL, updated_at = now()
		WHERE id = ?`, uid, id).Error
	response.Success(w, http.StatusOK, "Supplier reactivated", map[string]interface{}{"id": id, "status": "active"})
}

func (h *Handler) AdminDeleteSupplier(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid supplier id")
		return
	}
	_ = h.engine.db.WithContext(r.Context()).Exec(`DELETE FROM sourcing_supplier_websites WHERE id = ?`, id).Error
	response.Success(w, http.StatusOK, "Supplier deleted", map[string]interface{}{"deleted": true})
}

func (h *Handler) AdminGetAutomationSettings(w http.ResponseWriter, r *http.Request) {
	response.Success(w, http.StatusOK, "", LoadAutomationSettings(r.Context(), h.engine.db))
}

func (h *Handler) AdminUpdateAutomationSettings(w http.ResponseWriter, r *http.Request) {
	var req AutomationSettings
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.SupplierScrutinyDays < 1 || req.SupplierScrutinyDays > 30 {
		req.SupplierScrutinyDays = 3
	}
	if req.SearchCacheTTLMinutes < 5 || req.SearchCacheTTLMinutes > 180 {
		req.SearchCacheTTLMinutes = 30
	}
	if req.SeekRetryIntervalMinutes < 5 || req.SeekRetryIntervalMinutes > 120 {
		req.SeekRetryIntervalMinutes = 15
	}
	if req.SeekMaxAttempts < 1 || req.SeekMaxAttempts > 96 {
		req.SeekMaxAttempts = 24
	}
	allowStr := "false"
	if req.AllowUserSupplierSubmit {
		allowStr = "true"
	}
	pairs := [][2]string{
		{"sourcing.supplier_scrutiny_days", strconv.Itoa(req.SupplierScrutinyDays)},
		{"sourcing.allow_user_supplier_submit", allowStr},
		{"sourcing.search_cache_ttl_minutes", strconv.Itoa(req.SearchCacheTTLMinutes)},
		{"sourcing.seek_retry_interval_minutes", strconv.Itoa(req.SeekRetryIntervalMinutes)},
		{"sourcing.seek_max_attempts", strconv.Itoa(req.SeekMaxAttempts)},
	}
	for _, kv := range pairs {
		_ = h.engine.db.WithContext(r.Context()).Exec(`
			INSERT INTO system_settings (key, value, setting_group, updated_at)
			VALUES (?, ?, 'sourcing', now())
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()
		`, kv[0], kv[1]).Error
	}
	response.Success(w, http.StatusOK, "Automation settings saved", LoadAutomationSettings(r.Context(), h.engine.db))
}
