package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/kazi/delivery-platform/internal/events"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// BizmationWebhookHandler forwards order lifecycle Kafka events to the
// admin-configured Bizmation ERP webhook URL (system_settings group
// "bizmation"). It is intentionally self-contained: it reads its own
// settings directly from the system_settings table on every event rather
// than depending on any other module, since the admin can change the
// webhook URL/enabled flag at any time without restarting the worker.
type BizmationWebhookHandler struct {
	db     *gorm.DB
	log    *zap.Logger
	client *http.Client
}

func NewBizmationWebhookHandler(db *gorm.DB, log *zap.Logger) *BizmationWebhookHandler {
	return &BizmationWebhookHandler{
		db:  db,
		log: log,
		client: &http.Client{
			Timeout: 8 * time.Second,
		},
	}
}

type bizmationSettings struct {
	Enabled    bool
	WebhookURL string
}

func (h *BizmationWebhookHandler) loadSettings(ctx context.Context) bizmationSettings {
	var rows []struct {
		Key   string
		Value string
	}
	_ = h.db.WithContext(ctx).Raw(
		`SELECT key, value FROM system_settings WHERE key IN ('bizmation.enabled', 'bizmation.webhook_url')`,
	).Scan(&rows)

	var out bizmationSettings
	for _, row := range rows {
		switch row.Key {
		case "bizmation.enabled":
			var v bool
			if json.Unmarshal([]byte(row.Value), &v) == nil {
				out.Enabled = v
			}
		case "bizmation.webhook_url":
			var v string
			if json.Unmarshal([]byte(row.Value), &v) == nil {
				out.WebhookURL = v
			} else {
				out.WebhookURL = row.Value
			}
		}
	}
	return out
}

// HandleEvent is registered for both order.placed and order.status_changed.
// It fires a single best-effort HTTP POST to the configured webhook; it
// never retries and never returns an error that would crash the consumer
// loop — a webhook delivery failure is logged and dropped.
func (h *BizmationWebhookHandler) HandleEvent(ctx context.Context, event events.Event) error {
	settings := h.loadSettings(ctx)
	if !settings.Enabled {
		return nil
	}
	url := strings.TrimSpace(settings.WebhookURL)
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return nil
	}

	body, err := json.Marshal(event)
	if err != nil {
		h.log.Warn("bizmation: failed to marshal event", zap.Error(err))
		return nil
	}

	reqCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		h.log.Warn("bizmation: failed to build webhook request", zap.Error(err))
		return nil
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "KAZI-Bizmation-Sync/1.0")

	resp, err := h.client.Do(req)
	if err != nil {
		h.log.Warn("bizmation: webhook delivery failed", zap.String("topic", event.Topic), zap.Error(err))
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		h.log.Warn("bizmation: webhook returned error status",
			zap.String("topic", event.Topic),
			zap.Int("status", resp.StatusCode),
		)
		return nil
	}

	h.log.Info("bizmation: webhook delivered", zap.String("topic", event.Topic), zap.String("key", event.Key))
	return nil
}
