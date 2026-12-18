package sourcing

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (h *Handler) notifyUserBell(ctx context.Context, userID uuid.UUID, title, body, linkURL string) {
	if h.engine == nil || h.engine.db == nil || userID == uuid.Nil {
		return
	}
	nid := uuid.New()
	dataJSON, _ := json.Marshal(map[string]interface{}{
		"entity_type": "sourcing_seek",
		"link_url":    linkURL,
	})
	_ = h.engine.db.WithContext(ctx).Exec(`
		INSERT INTO notifications (id, user_id, title, body, type, data, is_read, created_at)
		VALUES (?, ?, ?, ?, 'sourcing_seek', ?::jsonb, false, now())
	`, nid, userID, title, body, string(dataJSON)).Error

	if h.notifHub != nil {
		payload, _ := json.Marshal(map[string]interface{}{
			"type":       "notification",
			"notif_type": "sourcing_seek",
			"id":         nid.String(),
			"title":      title,
			"body":       body,
			"link_url":   linkURL,
			"data":       map[string]interface{}{"entity_type": "sourcing_seek", "link_url": linkURL},
			"timestamp":  time.Now().Unix(),
		})
		h.notifHub.SendToUser(userID, payload)
	}
}

func (h *Handler) notifyAdmins(ctx context.Context, title, body, linkURL string) {
	if h.notifHub == nil {
		return
	}
	payload, _ := json.Marshal(map[string]interface{}{
		"type":     "admin_alert",
		"title":    title,
		"body":     body,
		"link_url": linkURL,
	})
	h.notifHub.SendToRole("admin", payload)
}

func (h *Handler) runSeekTaskPass(ctx context.Context, taskID uuid.UUID) {
	if h.engine == nil || h.engine.db == nil {
		return
	}
	runCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	var task MerchantSeekTask
	if err := h.engine.db.WithContext(runCtx).Raw(`
		SELECT id, merchant_id, user_id, country_id, query, is_bulk, bulk_qty, status, attempt_count, max_attempts
		FROM merchant_seek_tasks WHERE id = ? LIMIT 1
	`, taskID).Scan(&task).Error; err != nil || task.ID == uuid.Nil || task.Status != "seeking" {
		return
	}

	var zoneID *uuid.UUID
	var zidStr string
	if err := h.engine.db.WithContext(runCtx).Raw(`SELECT COALESCE(zone_id::text, '') FROM merchants WHERE id = ? LIMIT 1`, task.MerchantID).Scan(&zidStr).Error; err == nil {
		if parsed, pErr := uuid.Parse(strings.TrimSpace(zidStr)); pErr == nil && parsed != uuid.Nil {
			zoneID = &parsed
		}
	}
	settings, _ := ResolveEffectiveSettings(runCtx, h.engine.db, &task.MerchantID, zoneID, task.CountryID)

	resp, err := h.engine.Search(runCtx, SearchRequest{
		Query:        task.Query,
		MerchantID:   &task.MerchantID,
		ZoneID:       zoneID,
		CountryID:    task.CountryID,
		ExternalOnly: true,
		BypassCache:  task.AttemptCount > 0,
		MaxResults:   12,
	})
	attempt := task.AttemptCount + 1
	isAffiliate := IsPlatformAffiliateMerchant(runCtx, h.engine.db, task.MerchantID)
	candidates := make([]MerchantSourcingCandidate, 0)
	if err == nil && resp != nil {
		for _, c := range resp.Accepted {
			if c.Tier < 2 || c.Pricing == nil {
				continue
			}
			candKey := CacheCandidate(runCtx, h.engine.rdb, &c)
			srcCost := ComputeMerchantVisibleSourcePriceMinor(c.Pricing, isAffiliate)
			maxAllowed := int64(float64(srcCost) * (1.0 + settings.MerchantMaxMarkupPct/100.0))
			candidates = append(candidates, MerchantSourcingCandidate{
				CandidateKey: candKey, Tier: c.Tier, Title: c.Title, Brand: c.Brand,
				ImageURL: c.ImageURL, ImageURLs: c.ImageURLs, Description: c.Description,
				Specs: c.Specs, Rating: c.Rating, ReviewCount: c.ReviewCount, InStock: c.InStock,
				ConfidenceScore: c.ConfidenceScore, SourceCostMinor: srcCost,
				DeliveryChargeMinor: c.Pricing.DeliveryChargeMinor,
				DeliveryPriceUnconfirmed: c.DeliveryPriceUnconfirmed || c.Pricing.DeliveryPriceUnconfirmed,
				OriginCountry: c.OriginCountry,
				DeliveryMethod: c.DeliveryMethod, ETALabel: c.ETALabel,
				SuggestedPriceMinor: c.Pricing.TotalPriceMinor, MaxAllowedPriceMinor: maxAllowed,
				Currency: resp.TargetCurrency,
			})
		}
	}

	nextStatus := NextSeekStatus(len(candidates), attempt, task.MaxAttempts)
	cfg := LoadAutomationSettings(runCtx, h.engine.db)
	var nextRetry *time.Time
	var notifiedAt *time.Time
	now := time.Now().UTC()
	if nextStatus == "seeking" {
		t := now.Add(time.Duration(cfg.SeekRetryIntervalMinutes) * time.Minute)
		nextRetry = &t
	}
	if nextStatus == "matched" {
		notifiedAt = &now
	}
	rawJSON, _ := json.Marshal(candidates)
	_ = h.engine.db.WithContext(runCtx).Exec(`
		UPDATE merchant_seek_tasks
		SET status = ?, attempt_count = ?, last_run_at = now(), next_retry_at = ?,
		    matched_count = ?, results_json = ?::jsonb, notified_at = COALESCE(notified_at, ?), updated_at = now()
		WHERE id = ? AND status = 'seeking'
	`, nextStatus, attempt, nextRetry, len(candidates), string(rawJSON), notifiedAt, task.ID).Error

	if nextStatus == "matched" {
		label := "Product Seek Match Ready"
		if task.IsBulk {
			label = "Bulk Wholesale Seek Match Ready"
		}
		h.notifyUserBell(runCtx, task.UserID, label,
			fmt.Sprintf("Found %d match(es) for \"%s\". Open Seek Product to inspect or import.", len(candidates), task.Query),
			"/merchant/menu/sourcing")
	}
}

// RunSeekWatchdogSweep executes due seeking tasks in the background.
func (h *Handler) RunSeekWatchdogSweep(ctx context.Context) int {
	if h.engine == nil || h.engine.db == nil {
		return 0
	}
	var ids []uuid.UUID
	_ = h.engine.db.WithContext(ctx).Raw(`
		SELECT id FROM merchant_seek_tasks
		WHERE status = 'seeking'
		  AND (next_retry_at IS NULL OR next_retry_at <= now())
		ORDER BY next_retry_at ASC NULLS FIRST
		LIMIT 10
	`).Scan(&ids).Error
	for _, id := range ids {
		h.runSeekTaskPass(ctx, id)
	}
	return len(ids)
}

// StartBackgroundWorkers launches the Supplier Bank auto-lapse sweeper and Merchant Seek watchdog.
func (h *Handler) StartBackgroundWorkers(ctx context.Context) {
	if h.engine == nil || h.engine.db == nil {
		return
	}
	go func() {
		lapseTicker := time.NewTicker(10 * time.Minute)
		seekTicker := time.NewTicker(2 * time.Minute)
		defer lapseTicker.Stop()
		defer seekTicker.Stop()
		RunSupplierLapseSweep(ctx, h.engine.db)
		for {
			select {
			case <-ctx.Done():
				return
			case <-lapseTicker.C:
				RunSupplierLapseSweep(ctx, h.engine.db)
			case <-seekTicker.C:
				h.RunSeekWatchdogSweep(ctx)
			}
		}
	}()
}
