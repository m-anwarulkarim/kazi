package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/middleware"
	aimod "github.com/kazi/delivery-platform/internal/modules/ai"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ── Experiments (A/B Testing) ───────────────────────────────────────

func (h *Handler) ListExperiments(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ID          uuid.UUID       `json:"id"`
		Name        string          `json:"name"`
		Description *string         `json:"description,omitempty"`
		Type        string          `json:"type"`
		Variants    json.RawMessage `json:"variants"`
		Status      string          `json:"status"`
		CreatedAt   time.Time       `json:"created_at"`
	}
	if err := h.db.WithContext(r.Context()).Raw(
		`SELECT id, name, description, COALESCE(type, 'ab_test') AS type, COALESCE(variants, '[]'::jsonb) AS variants, status, created_at FROM experiments ORDER BY created_at DESC`,
	).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Experiments list", rows)
}

func (h *Handler) CreateExperiment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string      `json:"name"`
		Description string      `json:"description"`
		Type        string      `json:"type"`
		Variants    interface{} `json:"variants"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "Experiment name required")
		return
	}
	if req.Type == "" {
		req.Type = "ab_test"
	}
	vBytes, _ := json.Marshal(req.Variants)
	if len(vBytes) == 0 || string(vBytes) == "null" {
		vBytes = []byte(`[{"name":"control","weight":50},{"name":"variant_a","weight":50}]`)
	}
	id := uuid.New()
	uid := middleware.GetUserID(r)
	if err := h.db.WithContext(r.Context()).Exec(
		`INSERT INTO experiments (id, name, description, type, variants, status, created_by, created_at) VALUES (?, ?, ?, ?, ?::jsonb, 'running', ?, now())`,
		id, req.Name, req.Description, req.Type, string(vBytes), uid,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Experiment created", map[string]interface{}{"id": id, "name": req.Name, "status": "running"})
}

func (h *Handler) UpdateExperiment(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid experiment ID")
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if err := h.db.WithContext(r.Context()).Exec(`UPDATE experiments SET status = ? WHERE id = ?`, req.Status, id).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Experiment updated", nil)
}

// ── AI Governance ───────────────────────────────────────────────────

func (h *Handler) loadAIGovernancePolicy(ctx context.Context) *aimod.GovernancePolicy {
	if h.ai != nil {
		if policy, err := h.ai.LoadGovernancePolicy(ctx); err == nil && policy != nil {
			return policy
		}
	}

	policy := &aimod.GovernancePolicy{
		DailyBudget:        1500,
		ContentFilterMode:  "balanced",
		HumanOverrideAlert: true,
		FeatureFlags:       aicore.DefaultFeatureFlags(),
		UpdatedAt:          time.Now().UTC(),
	}
	if h.db == nil {
		return policy
	}

	var row struct {
		DailyBudget        int        `gorm:"column:daily_budget"`
		ContentFilterMode  string     `gorm:"column:content_filter_mode"`
		HumanOverrideAlert bool       `gorm:"column:human_override_alert"`
		FeatureFlagsRaw    []byte     `gorm:"column:feature_flags"`
		UpdatedBy          *uuid.UUID `gorm:"column:updated_by"`
		UpdatedAt          time.Time  `gorm:"column:updated_at"`
	}
	res := h.db.WithContext(ctx).Raw(`
		SELECT daily_budget, content_filter_mode, human_override_alert,
		       COALESCE(feature_flags, '{}'::jsonb) AS feature_flags,
		       updated_by, updated_at
		FROM ai_governance_policies
		WHERE id = 1
		LIMIT 1`,
	).Scan(&row)
	if res.Error == nil && res.RowsAffected > 0 {
		if row.DailyBudget >= 10 && row.DailyBudget <= 1000000 {
			policy.DailyBudget = row.DailyBudget
		}
		if row.ContentFilterMode == "strict" || row.ContentFilterMode == "balanced" || row.ContentFilterMode == "relaxed" {
			policy.ContentFilterMode = row.ContentFilterMode
		}
		policy.HumanOverrideAlert = row.HumanOverrideAlert
		if len(row.FeatureFlagsRaw) > 0 {
			var dbFlags map[string]bool
			if err := json.Unmarshal(row.FeatureFlagsRaw, &dbFlags); err == nil {
				for k, v := range dbFlags {
					policy.FeatureFlags[k] = v
				}
			}
		}
		policy.UpdatedBy = row.UpdatedBy
		if !row.UpdatedAt.IsZero() {
			policy.UpdatedAt = row.UpdatedAt
		}
	}
	return policy
}

func (h *Handler) GetAIGovernanceStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var agg struct {
		TotalCalls     int64   `gorm:"column:total_calls"`
		CallsToday     int64   `gorm:"column:calls_today"`
		FlaggedCalls   int64   `gorm:"column:flagged_calls"`
		ErrorCalls     int64   `gorm:"column:error_calls"`
		CachedCalls    int64   `gorm:"column:cached_calls"`
		AvgLatencyMs   float64 `gorm:"column:avg_latency_ms"`
		TotalTokensIn  int64   `gorm:"column:total_tokens_in"`
		TotalTokensOut int64   `gorm:"column:total_tokens_out"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) AS total_calls,
		       COUNT(*) FILTER (WHERE created_at >= (date_trunc('day', NOW() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC')) AS calls_today,
		       COUNT(*) FILTER (WHERE flagged = true) AS flagged_calls,
		       COUNT(*) FILTER (WHERE status IN ('error', 'blocked', 'rate_limited')) AS error_calls,
		       COUNT(*) FILTER (WHERE cached = true) AS cached_calls,
		       COALESCE(AVG(latency_ms), 0) AS avg_latency_ms,
		       COALESCE(SUM(tokens_in), 0) AS total_tokens_in,
		       COALESCE(SUM(tokens_out), 0) AS total_tokens_out
		FROM ai_audit_logs`).Scan(&agg).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load AI governance stats: "+err.Error())
		return
	}

	policy := h.loadAIGovernancePolicy(ctx)

	type featureBreakdownRow struct {
		Feature      string  `gorm:"column:feature" json:"feature"`
		Calls        int64   `gorm:"column:calls" json:"calls"`
		AvgLatencyMs float64 `gorm:"column:avg_latency_ms" json:"avg_latency_ms"`
		Tokens       int64   `gorm:"column:tokens" json:"tokens"`
		Flagged      int64   `gorm:"column:flagged" json:"flagged"`
		Cached       int64   `gorm:"column:cached" json:"cached"`
		Enabled      bool    `gorm:"-" json:"enabled"`
	}
	breakdown := make([]featureBreakdownRow, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT feature,
		       COUNT(*) AS calls,
		       COALESCE(AVG(latency_ms), 0) AS avg_latency_ms,
		       COALESCE(SUM(tokens_in + tokens_out), 0) AS tokens,
		       COUNT(*) FILTER (WHERE flagged = true) AS flagged,
		       COUNT(*) FILTER (WHERE cached = true) AS cached
		FROM ai_audit_logs
		GROUP BY feature
		ORDER BY calls DESC, feature ASC`).Scan(&breakdown)
	if breakdown == nil {
		breakdown = make([]featureBreakdownRow, 0)
	}
	for i := range breakdown {
		breakdown[i].AvgLatencyMs = math.Round(breakdown[i].AvgLatencyMs*10) / 10
		enabled := true
		if policy != nil && policy.FeatureFlags != nil {
			if val, ok := policy.FeatureFlags[breakdown[i].Feature]; ok {
				enabled = val
			}
		}
		breakdown[i].Enabled = enabled
	}

	cacheHitRatePct := 0.0
	if agg.TotalCalls > 0 {
		cacheHitRatePct = math.Round((float64(agg.CachedCalls)/float64(agg.TotalCalls)*100.0)*10) / 10
	}
	totalTokens := agg.TotalTokensIn + agg.TotalTokensOut
	estimatedCostUSD := (float64(agg.TotalTokensIn)*0.075 + float64(agg.TotalTokensOut)*0.30) / 1_000_000.0
	estimatedCostUSD = math.Round(estimatedCostUSD*1_000_000) / 1_000_000

	providerName := "mock"
	modelName := "mock"
	providerReady := false
	if h.ai != nil && h.ai.Provider() != nil {
		providerName = aicore.ResolveProviderName(h.ai.Provider())
		modelName = h.ai.Provider().ModelName()
		providerReady = h.ai.Provider().IsAvailable()
	}

	response.Success(w, http.StatusOK, "AI governance stats", map[string]interface{}{
		"total_calls":        agg.TotalCalls,
		"calls_today":        agg.CallsToday,
		"flagged_calls":      agg.FlaggedCalls,
		"error_calls":        agg.ErrorCalls,
		"cached_calls":       agg.CachedCalls,
		"cache_hit_rate_pct": cacheHitRatePct,
		"avg_latency_ms":     math.Round(agg.AvgLatencyMs*10) / 10,
		"total_tokens_in":    agg.TotalTokensIn,
		"total_tokens_out":   agg.TotalTokensOut,
		"total_tokens":       totalTokens,
		"estimated_cost_usd": estimatedCostUSD,
		"feature_breakdown":  breakdown,
		"provider_name":      providerName,
		"model_name":         modelName,
		"provider_ready":     providerReady,
		"policy": map[string]interface{}{
			"daily_budget":         policy.DailyBudget,
			"content_filter_mode":  policy.ContentFilterMode,
			"human_override_alert": policy.HumanOverrideAlert,
			"feature_flags":        policy.FeatureFlags,
			"updated_at":           policy.UpdatedAt,
		},
	})
}

func (h *Handler) GetAIGovernanceLogs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()

	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 {
		limit = 25
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	conditions := []string{"1=1"}
	args := make([]interface{}, 0, 8)

	if feature := strings.TrimSpace(q.Get("feature")); feature != "" {
		conditions = append(conditions, "l.feature = ?")
		args = append(args, feature)
	}
	if userRole := strings.TrimSpace(q.Get("user_role")); userRole != "" {
		conditions = append(conditions, "l.user_role = ?")
		args = append(args, userRole)
	}
	if status := strings.TrimSpace(q.Get("status")); status != "" {
		conditions = append(conditions, "l.status = ?")
		args = append(args, status)
	}
	if flaggedStr := strings.ToLower(strings.TrimSpace(q.Get("flagged"))); flaggedStr == "true" || flaggedStr == "false" {
		conditions = append(conditions, "l.flagged = ?")
		args = append(args, flaggedStr == "true")
	}
	if cachedStr := strings.ToLower(strings.TrimSpace(q.Get("cached"))); cachedStr == "true" || cachedStr == "false" {
		conditions = append(conditions, "l.cached = ?")
		args = append(args, cachedStr == "true")
	}
	if search := strings.TrimSpace(q.Get("search")); search != "" {
		like := "%" + search + "%"
		conditions = append(conditions, "(COALESCE(l.prompt_preview, '') ILIKE ? OR COALESCE(l.response_preview, '') ILIKE ? OR l.feature ILIKE ? OR l.model ILIKE ?)")
		args = append(args, like, like, like, like)
	}

	whereClause := strings.Join(conditions, " AND ")

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM ai_audit_logs l WHERE %s", whereClause)
	if err := h.db.WithContext(ctx).Raw(countSQL, args...).Scan(&total).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to count AI audit logs: "+err.Error())
		return
	}

	type aiAuditLogRow struct {
		ID              uuid.UUID  `gorm:"column:id" json:"id"`
		UserID          *uuid.UUID `gorm:"column:user_id" json:"user_id"`
		UserName        *string    `gorm:"column:user_name" json:"user_name"`
		UserPhone       *string    `gorm:"column:user_phone" json:"user_phone"`
		UserRole        string     `gorm:"column:user_role" json:"user_role"`
		Feature         string     `gorm:"column:feature" json:"feature"`
		Provider        string     `gorm:"column:provider" json:"provider"`
		Model           string     `gorm:"column:model" json:"model"`
		PromptPreview   string     `gorm:"column:prompt_preview" json:"prompt_preview"`
		ResponsePreview string     `gorm:"column:response_preview" json:"response_preview"`
		TokensIn        int        `gorm:"column:tokens_in" json:"tokens_in"`
		TokensOut       int        `gorm:"column:tokens_out" json:"tokens_out"`
		LatencyMs       int        `gorm:"column:latency_ms" json:"latency_ms"`
		Cached          bool       `gorm:"column:cached" json:"cached"`
		Flagged         bool       `gorm:"column:flagged" json:"flagged"`
		FlagReason      string     `gorm:"column:flag_reason" json:"flag_reason"`
		Status          string     `gorm:"column:status" json:"status"`
		CreatedAt       time.Time  `gorm:"column:created_at" json:"created_at"`
	}

	logs := make([]aiAuditLogRow, 0)
	queryArgs := append(append([]interface{}{}, args...), limit, offset)
	querySQL := fmt.Sprintf(`
		SELECT l.id, l.user_id, u.full_name AS user_name, u.phone AS user_phone,
		       l.user_role, l.feature, l.provider, l.model,
		       COALESCE(l.prompt_preview, '') AS prompt_preview,
		       COALESCE(l.response_preview, '') AS response_preview,
		       l.tokens_in, l.tokens_out, l.latency_ms, l.cached, l.flagged,
		       COALESCE(l.flag_reason, '') AS flag_reason,
		       l.status, l.created_at
		FROM ai_audit_logs l
		LEFT JOIN users u ON u.id = l.user_id
		WHERE %s
		ORDER BY l.created_at DESC
		LIMIT ? OFFSET ?`, whereClause)
	if err := h.db.WithContext(ctx).Raw(querySQL, queryArgs...).Scan(&logs).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load AI audit logs: "+err.Error())
		return
	}
	if logs == nil {
		logs = make([]aiAuditLogRow, 0)
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	response.Success(w, http.StatusOK, "AI audit logs", map[string]interface{}{
		"logs":        logs,
		"total":       total,
		"page":        page,
		"limit":       limit,
		"total_pages": totalPages,
	})
}

func (h *Handler) FlagAIGovernanceLog(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid AI audit log ID")
		return
	}

	var req struct {
		Flagged    bool   `json:"flagged"`
		FlagReason string `json:"flag_reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	reason := aicore.TruncateRunes(strings.TrimSpace(req.FlagReason), 500)
	res := h.db.WithContext(r.Context()).Exec(
		`UPDATE ai_audit_logs SET flagged = ?, flag_reason = NULLIF(?, '') WHERE id = ?`,
		req.Flagged, reason, id,
	)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update AI audit log flag: "+res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "AI audit log not found")
		return
	}

	h.writeAudit(r, "admin.ai_governance.flag_log", "ai_audit_log", id.String(), req)
	response.Success(w, http.StatusOK, "AI audit log flag updated", map[string]interface{}{
		"id":          id,
		"flagged":     req.Flagged,
		"flag_reason": reason,
	})
}

func (h *Handler) GetAIGovernancePolicy(w http.ResponseWriter, r *http.Request) {
	policy := h.loadAIGovernancePolicy(r.Context())
	response.Success(w, http.StatusOK, "AI governance policy", policy)
}

func (h *Handler) UpdateAIGovernancePolicy(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DailyBudget        *int            `json:"daily_budget"`
		ContentFilterMode  *string         `json:"content_filter_mode"`
		HumanOverrideAlert *bool           `json:"human_override_alert"`
		FeatureFlags       map[string]bool `json:"feature_flags"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	current := h.loadAIGovernancePolicy(r.Context())
	cfg := aicore.GovernanceConfig{
		DailyBudget:        current.DailyBudget,
		ContentFilterMode:  current.ContentFilterMode,
		HumanOverrideAlert: current.HumanOverrideAlert,
		FeatureFlags:       make(map[string]bool, len(current.FeatureFlags)),
	}
	for k, v := range current.FeatureFlags {
		cfg.FeatureFlags[k] = v
	}

	if req.DailyBudget != nil {
		if *req.DailyBudget < 10 || *req.DailyBudget > 1000000 {
			response.Error(w, http.StatusBadRequest, "daily_budget must be between 10 and 1000000")
			return
		}
		cfg.DailyBudget = *req.DailyBudget
	}
	if req.ContentFilterMode != nil {
		mode := strings.ToLower(strings.TrimSpace(*req.ContentFilterMode))
		if mode != "strict" && mode != "balanced" && mode != "relaxed" {
			response.Error(w, http.StatusBadRequest, "content_filter_mode must be one of: strict, balanced, relaxed")
			return
		}
		cfg.ContentFilterMode = mode
	}
	if req.HumanOverrideAlert != nil {
		cfg.HumanOverrideAlert = *req.HumanOverrideAlert
	}
	if req.FeatureFlags != nil {
		for k, v := range req.FeatureFlags {
			key := strings.TrimSpace(k)
			if key != "" {
				cfg.FeatureFlags[key] = v
			}
		}
	}

	uid := middleware.GetUserID(r)
	var saved *aimod.GovernancePolicy
	if h.ai != nil {
		var err error
		saved, err = h.ai.SaveGovernancePolicy(r.Context(), cfg, uid)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to persist AI governance policy: "+err.Error())
			return
		}
	} else {
		now := time.Now().UTC()
		flagsJSON, _ := json.Marshal(cfg.FeatureFlags)
		var updatedByPtr *uuid.UUID
		if uid != uuid.Nil {
			u := uid
			updatedByPtr = &u
		}
		if err := h.db.WithContext(r.Context()).Exec(`
			INSERT INTO ai_governance_policies (
				id, daily_budget, content_filter_mode, human_override_alert,
				feature_flags, updated_by, updated_at
			) VALUES (1, ?, ?, ?, ?::jsonb, ?, ?)
			ON CONFLICT (id) DO UPDATE SET
				daily_budget = EXCLUDED.daily_budget,
				content_filter_mode = EXCLUDED.content_filter_mode,
				human_override_alert = EXCLUDED.human_override_alert,
				feature_flags = EXCLUDED.feature_flags,
				updated_by = EXCLUDED.updated_by,
				updated_at = EXCLUDED.updated_at`,
			cfg.DailyBudget, cfg.ContentFilterMode, cfg.HumanOverrideAlert, string(flagsJSON), updatedByPtr, now,
		).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to persist AI governance policy: "+err.Error())
			return
		}
		saved = &aimod.GovernancePolicy{
			DailyBudget:        cfg.DailyBudget,
			ContentFilterMode:  cfg.ContentFilterMode,
			HumanOverrideAlert: cfg.HumanOverrideAlert,
			FeatureFlags:       cfg.FeatureFlags,
			UpdatedBy:          updatedByPtr,
			UpdatedAt:          now,
		}
	}

	h.writeAudit(r, "admin.ai_governance.update_policy", "ai_governance_policy", "1", saved)
	response.Success(w, http.StatusOK, "AI governance policy updated", saved)
}
