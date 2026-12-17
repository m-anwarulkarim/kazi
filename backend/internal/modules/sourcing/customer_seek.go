package sourcing

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type customerSeekTaskRow struct {
	ID           uuid.UUID  `json:"id" gorm:"column:id"`
	UserID       *uuid.UUID `json:"user_id,omitempty" gorm:"column:user_id"`
	SessionKey   string     `json:"session_key,omitempty" gorm:"column:session_key"`
	Query        string     `json:"query" gorm:"column:query"`
	SearchScope  string     `json:"search_scope" gorm:"column:search_scope"`
	ImageURL     string     `json:"image_url,omitempty" gorm:"column:image_url"`
	Status       string     `json:"status" gorm:"column:status"`
	AttemptCount int        `json:"attempt_count" gorm:"column:attempt_count"`
	MatchedCount int        `json:"matched_count" gorm:"column:matched_count"`
	ResultsJSON  string     `json:"-" gorm:"column:results_json"`
	CreatedAt    time.Time  `json:"created_at" gorm:"column:created_at"`
	UpdatedAt    time.Time  `json:"updated_at" gorm:"column:updated_at"`
	Results      []CustomerSourcingCard `json:"results" gorm:"-"`
}

// CustomerCreateSeek starts a non-blocking background global search job (< 50ms HTTP return).
func (h *Handler) CustomerCreateSeek(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil || h.engine.db == nil {
		response.Error(w, http.StatusServiceUnavailable, "Sourcing engine unavailable")
		return
	}
	var req struct {
		Query       string `json:"query"`
		Scope       string `json:"scope"`
		ImageURL    string `json:"image_url"`
		SessionKey  string `json:"session_key"`
		CountryCode string `json:"country_code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	q := strings.TrimSpace(req.Query)
	if len(q) < 2 {
		response.Error(w, http.StatusBadRequest, "Search query is required")
		return
	}
	scope := strings.ToLower(strings.TrimSpace(req.Scope))
	if scope != "local" && scope != "global" {
		scope = "global"
	}

	var uidPtr *uuid.UUID
	if uid := middleware.GetUserID(r); uid != uuid.Nil {
		uidPtr = &uid
	}
	sessKey := strings.TrimSpace(req.SessionKey)
	if sessKey == "" && uidPtr == nil {
		sessKey = "guest-" + uuid.NewString()[:12]
	}

	cc := strings.ToUpper(strings.TrimSpace(req.CountryCode))
	if cc == "" {
		cc = "GB"
	}
	var countryID *uuid.UUID
	var cidStr string
	if err := h.engine.db.WithContext(r.Context()).Raw(`SELECT id::text FROM countries WHERE UPPER(code) = ? LIMIT 1`, cc).Scan(&cidStr).Error; err == nil {
		if parsed, pErr := uuid.Parse(strings.TrimSpace(cidStr)); pErr == nil && parsed != uuid.Nil {
			countryID = &parsed
		}
	}

	// Instant < 50ms check against local external_product_cache
	settings, _ := ResolveEffectiveSettings(r.Context(), h.engine.db, nil, nil, countryID)
	targetCur := "GBP"
	if cc == "BD" {
		targetCur = "BDT"
	}
	rates := LoadFXRates(r.Context(), h.engine.db)
	cachedCands := SearchLocalSupplierCache(r.Context(), h.engine.db, q, cc, targetCur, settings, rates, 8)
	cachedCards := make([]CustomerSourcingCard, 0, len(cachedCands))
	for _, c := range cachedCands {
		key := CacheCandidate(r.Context(), h.engine.rdb, &c)
		c.CandidateKey = key
		cachedCards = append(cachedCards, sanitizeForCustomer(c, targetCur))
	}

	taskID := uuid.New()
	initJSON, _ := json.Marshal(cachedCards)
	if err := h.engine.db.WithContext(r.Context()).Exec(`
		INSERT INTO merchant_seek_tasks (
			id, merchant_id, user_id, country_id, query, seeker_role, search_scope,
			image_url, session_key, status, attempt_count, max_attempts,
			matched_count, results_json, created_at, updated_at
		) VALUES (?, NULL, ?, ?, ?, 'customer', ?, ?, ?, 'seeking', 0, 3, ?, ?::jsonb, now(), now())
	`, taskID, uidPtr, countryID, q, scope, strings.TrimSpace(req.ImageURL), sessKey, len(cachedCards), string(initJSON)).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to start background seek")
		return
	}

	// Launch non-blocking background scrape pass
	go h.runCustomerSeekPass(context.Background(), taskID, cc)

	response.Success(w, http.StatusOK, "Global seek started in background", map[string]interface{}{
		"task_id":        taskID,
		"session_key":    sessKey,
		"status":         "seeking",
		"cached_matches": cachedCards,
	})
}

func (h *Handler) runCustomerSeekPass(ctx context.Context, taskID uuid.UUID, countryCode string) {
	if h.engine == nil || h.engine.db == nil {
		return
	}
	runCtx, cancel := context.WithTimeout(ctx, 28*time.Second)
	defer cancel()

	var task struct {
		ID        uuid.UUID  `gorm:"column:id"`
		UserID    *uuid.UUID `gorm:"column:user_id"`
		CountryID *uuid.UUID `gorm:"column:country_id"`
		Query     string     `gorm:"column:query"`
		Status    string     `gorm:"column:status"`
	}
	if err := h.engine.db.WithContext(runCtx).Raw(`
		SELECT id, user_id, country_id, query, status
		FROM merchant_seek_tasks WHERE id = ? AND seeker_role = 'customer' LIMIT 1
	`, taskID).Scan(&task).Error; err != nil || task.ID == uuid.Nil || task.Status != "seeking" {
		return
	}

	resp, err := h.engine.Search(runCtx, SearchRequest{
		Query:        task.Query,
		CountryID:    task.CountryID,
		CountryCode:  countryCode,
		ExternalOnly: true,
		MaxResults:   12,
	})
	cards := make([]CustomerSourcingCard, 0)
	if err == nil && resp != nil {
		for _, c := range resp.Accepted {
			if c.Tier < 2 || c.Pricing == nil {
				continue
			}
			key := CacheCandidate(runCtx, h.engine.rdb, &c)
			c.CandidateKey = key
			cards = append(cards, sanitizeForCustomer(c, resp.TargetCurrency))
		}
	}

	nextStatus := "matched"
	if len(cards) == 0 {
		nextStatus = "expired"
	}
	rawJSON, _ := json.Marshal(cards)
	_ = h.engine.db.WithContext(runCtx).Exec(`
		UPDATE merchant_seek_tasks
		SET status = ?, attempt_count = attempt_count + 1, last_run_at = now(),
		    matched_count = ?, results_json = ?::jsonb, notified_at = CASE WHEN ? = 'matched' THEN now() ELSE notified_at END, updated_at = now()
		WHERE id = ? AND status = 'seeking'
	`, nextStatus, len(cards), string(rawJSON), nextStatus, task.ID).Error

	if nextStatus == "matched" && task.UserID != nil && *task.UserID != uuid.Nil {
		link := fmt.Sprintf("/search?q=%s&scope=global&seek_id=%s", url.QueryEscape(task.Query), task.ID.String())
		h.notifyUserBell(runCtx, *task.UserID, "Global Sourcing Matches Ready",
			fmt.Sprintf("Found %d global supplier option(s) for \"%s\". Tap to view.", len(cards), task.Query),
			link)
	}
}

func (h *Handler) CustomerListSeek(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil || h.engine.db == nil {
		response.Success(w, http.StatusOK, "", []customerSeekTaskRow{})
		return
	}
	uid := middleware.GetUserID(r)
	sessKey := strings.TrimSpace(r.URL.Query().Get("session_key"))
	if uid == uuid.Nil && sessKey == "" {
		response.Success(w, http.StatusOK, "", []customerSeekTaskRow{})
		return
	}
	var rows []customerSeekTaskRow
	if uid != uuid.Nil {
		_ = h.engine.db.WithContext(r.Context()).Raw(`
			SELECT id, user_id, COALESCE(session_key,'') AS session_key, query, search_scope,
			       COALESCE(image_url,'') AS image_url, status, attempt_count, matched_count,
			       COALESCE(results_json::text,'[]') AS results_json, created_at, updated_at
			FROM merchant_seek_tasks
			WHERE seeker_role = 'customer' AND (user_id = ? OR (session_key <> '' AND session_key = ?))
			ORDER BY created_at DESC LIMIT 10
		`, uid, sessKey).Scan(&rows).Error
	} else {
		_ = h.engine.db.WithContext(r.Context()).Raw(`
			SELECT id, user_id, COALESCE(session_key,'') AS session_key, query, search_scope,
			       COALESCE(image_url,'') AS image_url, status, attempt_count, matched_count,
			       COALESCE(results_json::text,'[]') AS results_json, created_at, updated_at
			FROM merchant_seek_tasks
			WHERE seeker_role = 'customer' AND session_key = ?
			ORDER BY created_at DESC LIMIT 10
		`, sessKey).Scan(&rows).Error
	}
	for i := range rows {
		_ = json.Unmarshal([]byte(rows[i].ResultsJSON), &rows[i].Results)
		if rows[i].Results == nil {
			rows[i].Results = []CustomerSourcingCard{}
		}
	}
	if rows == nil {
		rows = []customerSeekTaskRow{}
	}
	response.Success(w, http.StatusOK, "", rows)
}

func (h *Handler) CustomerGetSeek(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid seek task ID")
		return
	}
	var row customerSeekTaskRow
	if err := h.engine.db.WithContext(r.Context()).Raw(`
		SELECT id, user_id, COALESCE(session_key,'') AS session_key, query, search_scope,
		       COALESCE(image_url,'') AS image_url, status, attempt_count, matched_count,
		       COALESCE(results_json::text,'[]') AS results_json, created_at, updated_at
		FROM merchant_seek_tasks
		WHERE id = ? AND seeker_role = 'customer' LIMIT 1
	`, id).Scan(&row).Error; err != nil || row.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Seek task not found")
		return
	}
	_ = json.Unmarshal([]byte(row.ResultsJSON), &row.Results)
	if row.Results == nil {
		row.Results = []CustomerSourcingCard{}
	}
	response.Success(w, http.StatusOK, "", row)
}

func (h *Handler) CustomerEndSeek(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid seek task ID")
		return
	}
	if err := h.engine.db.WithContext(r.Context()).Exec(`
		UPDATE merchant_seek_tasks
		SET status = 'ended', ended_at = now(), updated_at = now()
		WHERE id = ? AND seeker_role = 'customer'
	`, id).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to end seek task")
		return
	}
	response.Success(w, http.StatusOK, "Background seek ended", map[string]interface{}{
		"id":     id,
		"status": "ended",
	})
}

func sanitizeForCustomer(c SourcingCandidate, targetCurrency string) CustomerSourcingCard {
	imgCount := len(c.ImageURLs)
	if imgCount == 0 && strings.TrimSpace(c.ImageURL) != "" {
		imgCount = 1
	}
	proxied := buildProxiedImageURLs(c.CandidateKey, imgCount)
	img := ""
	if len(proxied) > 0 {
		img = proxied[0]
	}
	card := CustomerSourcingCard{
		CandidateKey:             c.CandidateKey,
		Title:                    c.Title,
		Brand:                    c.Brand,
		ImageURL:                 img,
		ImageURLs:                proxied,
		Description:              SanitizeTextForBuyer(c.Description, c.SourceDomain),
		Specs:                    SanitizeSpecsForBuyer(c.Specs, c.SourceDomain),
		Rating:                   c.Rating,
		ReviewCount:              c.ReviewCount,
		InStock:                  c.InStock,
		Badge:                    "Verified Global Sourcing",
		OriginCountry:            c.OriginCountry,
		DeliveryMethod:           c.DeliveryMethod,
		ETALabel:                 c.ETALabel,
		Currency:                 targetCurrency,
		DeliveryPriceUnconfirmed: c.DeliveryPriceUnconfirmed,
	}
	if c.Pricing != nil {
		card.ItemPriceMinor = c.Pricing.ItemPriceMinor
		card.DeliveryChargeMinor = c.Pricing.DeliveryChargeMinor
		card.DeliveryPriceUnconfirmed = card.DeliveryPriceUnconfirmed || c.Pricing.DeliveryPriceUnconfirmed
		card.TotalPriceMinor = c.Pricing.TotalPriceMinor
		card.Currency = c.Pricing.TargetCurrency
		card.AdvanceMode = c.Pricing.AdvanceMode
		card.RequiresAdminQuote = c.Pricing.RequiresAdminQuote
		card.GapSharingApplied = c.Pricing.GapSharingApplied
		card.GapDiscountMinor = c.Pricing.GapDiscountMinor
		card.AdvancePct = c.Pricing.AdvancePct
		card.AdvanceRequiredMinor = c.Pricing.AdvanceRequiredMinor
		card.BalanceOnDeliveryMinor = c.Pricing.BalanceOnDeliveryMinor
	}
	return card
}

func (h *Handler) GetMerchantSourcingTerms(w http.ResponseWriter, r *http.Request) {
	pol := LoadMerchantSourcingPolicy(r.Context(), h.engine.db)
	response.Success(w, http.StatusOK, "", pol)
}
