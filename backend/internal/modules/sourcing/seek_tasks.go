package sourcing

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type MerchantSeekTask struct {
	ID           uuid.UUID                   `json:"id"`
	MerchantID   uuid.UUID                   `json:"merchant_id"`
	UserID       uuid.UUID                   `json:"user_id"`
	CountryID    *uuid.UUID                  `json:"country_id,omitempty"`
	Query        string                      `json:"query"`
	IsBulk       bool                        `json:"is_bulk"`
	BulkQty      int                         `json:"bulk_qty"`
	Status       string                      `json:"status"`
	AttemptCount int                         `json:"attempt_count"`
	MaxAttempts  int                         `json:"max_attempts"`
	NextRetryAt  *time.Time                  `json:"next_retry_at,omitempty"`
	LastRunAt    *time.Time                  `json:"last_run_at,omitempty"`
	MatchedCount int                         `json:"matched_count"`
	ResultsRaw   []byte                      `json:"-" gorm:"column:results_json"`
	Results      []MerchantSourcingCandidate `json:"results" gorm:"-"`
	NotifiedAt   *time.Time                  `json:"notified_at,omitempty"`
	EndedAt      *time.Time                  `json:"ended_at,omitempty"`
	CreatedAt    time.Time                   `json:"created_at"`
	UpdatedAt    time.Time                   `json:"updated_at"`
}

type SeekItemInput struct {
	Query   string `json:"query"`
	IsBulk  bool   `json:"is_bulk"`
	BulkQty int    `json:"bulk_qty"`
}

// ValidateSeekBatch ensures 1..20 valid non-empty product queries for Merchant Seek Product.
func ValidateSeekBatch(items []SeekItemInput) ([]SeekItemInput, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("at least one product query is required")
	}
	if len(items) > 20 {
		return nil, fmt.Errorf("maximum 20 products per Seek batch")
	}
	out := make([]SeekItemInput, 0, len(items))
	for _, it := range items {
		q := strings.TrimSpace(it.Query)
		if q == "" {
			continue
		}
		if len(q) > 230 {
			q = q[:230]
		}
		qty := it.BulkQty
		if qty < 0 {
			qty = 0
		}
		out = append(out, SeekItemInput{Query: q, IsBulk: it.IsBulk, BulkQty: qty})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("at least one non-empty product query is required")
	}
	return out, nil
}

// NextSeekStatus determines the next watchdog state after an execution pass.
func NextSeekStatus(matchedCount, attemptCount, maxAttempts int) string {
	if matchedCount > 0 {
		return "matched"
	}
	if attemptCount >= maxAttempts {
		return "expired"
	}
	return "seeking"
}

func (h *Handler) MerchantCreateSeekTasks(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil || h.engine.db == nil {
		response.Error(w, http.StatusServiceUnavailable, "Sourcing engine unavailable")
		return
	}
	userID := middleware.GetUserID(r)
	merchant, err := h.resolveMerchantForActor(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}
	var req struct {
		Items []SeekItemInput `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	items, err := ValidateSeekBatch(req.Items)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	cfg := LoadAutomationSettings(r.Context(), h.engine.db)
	created := make([]MerchantSeekTask, 0, len(items))
	for _, it := range items {
		tid := uuid.New()
		now := time.Now().UTC()
		nextRetry := now.Add(time.Duration(cfg.SeekRetryIntervalMinutes) * time.Minute)
		if err := h.engine.db.WithContext(r.Context()).Exec(`
			INSERT INTO merchant_seek_tasks (
				id, merchant_id, user_id, country_id, query, is_bulk, bulk_qty,
				status, attempt_count, max_attempts, next_retry_at
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, 'seeking', 0, ?, ?)
		`, tid, merchant.ID, userID, merchant.CountryID, it.Query, it.IsBulk, it.BulkQty, cfg.SeekMaxAttempts, nextRetry).Error; err != nil {
			continue
		}
		task := MerchantSeekTask{
			ID: tid, MerchantID: merchant.ID, UserID: userID, CountryID: merchant.CountryID,
			Query: it.Query, IsBulk: it.IsBulk, BulkQty: it.BulkQty, Status: "seeking",
			MaxAttempts: cfg.SeekMaxAttempts, NextRetryAt: &nextRetry, Results: []MerchantSourcingCandidate{},
			CreatedAt: now, UpdatedAt: now,
		}
		created = append(created, task)
		go h.runSeekTaskPass(context.Background(), tid)
	}

	response.Success(w, http.StatusCreated,
		"We're seeking your product(s) — feel free to step away, we'll ring your notification bell as soon as matches arrive!",
		map[string]interface{}{
			"tasks":                  created,
			"retry_interval_minutes": cfg.SeekRetryIntervalMinutes,
		})
}

func (h *Handler) MerchantListSeekTasks(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil || h.engine.db == nil {
		response.Error(w, http.StatusServiceUnavailable, "Sourcing engine unavailable")
		return
	}
	merchant, err := h.resolveMerchantForActor(r.Context(), middleware.GetUserID(r))
	if err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}
	var rows []MerchantSeekTask
	_ = h.engine.db.WithContext(r.Context()).Raw(`
		SELECT id, merchant_id, user_id, country_id, query, is_bulk, bulk_qty,
		       status, attempt_count, max_attempts, next_retry_at, last_run_at,
		       matched_count, results_json, notified_at, ended_at, created_at, updated_at
		FROM merchant_seek_tasks
		WHERE merchant_id = ?
		ORDER BY (status = 'seeking') DESC, (status = 'matched') DESC, created_at DESC
		LIMIT 60
	`, merchant.ID).Scan(&rows).Error
	for i := range rows {
		var res []MerchantSourcingCandidate
		_ = json.Unmarshal(rows[i].ResultsRaw, &res)
		if res == nil {
			res = []MerchantSourcingCandidate{}
		}
		rows[i].Results = res
	}
	if rows == nil {
		rows = []MerchantSeekTask{}
	}
	response.Success(w, http.StatusOK, "", map[string]interface{}{"tasks": rows})
}

func (h *Handler) MerchantEndSeekTask(w http.ResponseWriter, r *http.Request) {
	merchant, err := h.resolveMerchantForActor(r.Context(), middleware.GetUserID(r))
	if err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid task id")
		return
	}
	_ = h.engine.db.WithContext(r.Context()).Exec(`
		UPDATE merchant_seek_tasks
		SET status = 'ended', ended_at = now(), next_retry_at = NULL, updated_at = now()
		WHERE id = ? AND merchant_id = ?
	`, id, merchant.ID).Error
	response.Success(w, http.StatusOK, "Seek task ended", map[string]interface{}{"id": id, "status": "ended"})
}

func (h *Handler) MerchantRetrySeekTask(w http.ResponseWriter, r *http.Request) {
	merchant, err := h.resolveMerchantForActor(r.Context(), middleware.GetUserID(r))
	if err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid task id")
		return
	}
	_ = h.engine.db.WithContext(r.Context()).Exec(`
		UPDATE merchant_seek_tasks
		SET status = 'seeking', ended_at = NULL, next_retry_at = now(), updated_at = now()
		WHERE id = ? AND merchant_id = ?
	`, id, merchant.ID).Error
	go h.runSeekTaskPass(context.Background(), id)
	response.Success(w, http.StatusOK, "Seek retry started", map[string]interface{}{"id": id, "status": "seeking"})
}

func (h *Handler) MerchantRequestSeekBulkQuote(w http.ResponseWriter, r *http.Request) {
	merchant, err := h.resolveMerchantForActor(r.Context(), middleware.GetUserID(r))
	if err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid task id")
		return
	}
	var task MerchantSeekTask
	if err := h.engine.db.WithContext(r.Context()).Raw(
		`SELECT id, query, bulk_qty FROM merchant_seek_tasks WHERE id = ? AND merchant_id = ? LIMIT 1`,
		id, merchant.ID,
	).Scan(&task).Error; err != nil || task.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "seek task not found")
		return
	}
	h.notifyAdmins(r.Context(),
		"Priority Bulk (Wholesale) Sourcing Request",
		fmt.Sprintf("Merchant requested a B2B bulk quote for \"%s\" (qty: %d).", task.Query, task.BulkQty),
		"/admin/sourcing")
	response.Success(w, http.StatusOK, "Bulk wholesale quote request sent to KAZI Admin & Call Center", map[string]interface{}{"requested": true})
}
