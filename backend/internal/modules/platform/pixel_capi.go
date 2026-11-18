package platform

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/kazi/delivery-platform/internal/shared/response"
)

type ServerTrackingEventRequest struct {
	EventName      string   `json:"event_name"`
	EventID        string   `json:"event_id"`
	EventSourceURL string   `json:"event_source_url"`
	Currency       string   `json:"currency"`
	Value          float64  `json:"value"`
	ContentIDs     []string `json:"content_ids"`
	ContentName    string   `json:"content_name"`
	ContentType    string   `json:"content_type"`
	NumItems       int      `json:"num_items"`
	SearchString   string   `json:"search_string"`
	Email          string   `json:"email"`
	Phone          string   `json:"phone"`
	FBP            string   `json:"fbp"`
	FBC            string   `json:"fbc"`
}

func sha256LowerTrim(s string) string {
	cleaned := strings.ToLower(strings.TrimSpace(s))
	if cleaned == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(cleaned))
	return hex.EncodeToString(sum[:])
}

func (h *Handler) loadSettingGroupMap(ctx context.Context, group string) map[string]interface{} {
	var rows []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	_ = h.db.WithContext(ctx).Raw(
		`SELECT key, value FROM system_settings WHERE setting_group = ? OR key LIKE ?`,
		group, group+".%",
	).Scan(&rows)

	cfg := make(map[string]interface{}, len(rows))
	prefix := group + "."
	for _, row := range rows {
		shortKey := strings.TrimPrefix(row.Key, prefix)
		var parsed interface{}
		if err := json.Unmarshal([]byte(row.Value), &parsed); err == nil {
			cfg[shortKey] = parsed
		} else {
			cfg[shortKey] = row.Value
		}
	}
	return cfg
}

func cfgBool(cfg map[string]interface{}, key string) bool {
	if v, ok := cfg[key].(bool); ok {
		return v
	}
	if s, ok := cfg[key].(string); ok {
		return strings.EqualFold(strings.TrimSpace(s), "true")
	}
	return false
}

func cfgString(cfg map[string]interface{}, key string) string {
	if s, ok := cfg[key].(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

func extractClientIP(r *http.Request) string {
	if cf := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cf != "" {
		return cf
	}
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 && strings.TrimSpace(parts[0]) != "" {
			return strings.TrimSpace(parts[0])
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	return r.RemoteAddr
}

func (h *Handler) TrackServerEvent(w http.ResponseWriter, r *http.Request) {
	var req ServerTrackingEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid tracking payload")
		return
	}
	req.EventName = strings.TrimSpace(req.EventName)
	if req.EventName == "" {
		response.Error(w, http.StatusBadRequest, "event_name is required")
		return
	}
	if req.Currency == "" {
		req.Currency = "BDT"
	}
	if req.ContentType == "" {
		req.ContentType = "product"
	}

	clientIP := extractClientIP(r)
	userAgent := r.UserAgent()

	// Dispatch asynchronously so storefront UX is never blocked
	go func(ev ServerTrackingEventRequest, ip, ua string) {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()

		// 1. Meta Conversions API (CAPI)
		fbCfg := h.loadSettingGroupMap(ctx, "facebook-pixel")
		if cfgBool(fbCfg, "enabled") && cfgBool(fbCfg, "capi_enabled") {
			pixelID := cfgString(fbCfg, "pixel_id")
			token := cfgString(fbCfg, "capi_access_token")
			testCode := cfgString(fbCfg, "test_event_code")
			if pixelID != "" && token != "" {
				_, _ = sendMetaCAPIEvent(ctx, pixelID, token, testCode, ev, ip, ua)
			}
		}

		// 2. TikTok Events API
		ttCfg := h.loadSettingGroupMap(ctx, "tiktok-pixel")
		if cfgBool(ttCfg, "enabled") && cfgBool(ttCfg, "events_api_enabled") {
			pixelID := cfgString(ttCfg, "pixel_id")
			token := cfgString(ttCfg, "access_token")
			testCode := cfgString(ttCfg, "test_event_code")
			if pixelID != "" && token != "" {
				_ = sendTikTokServerEvent(ctx, pixelID, token, testCode, ev, ip, ua)
			}
		}
	}(req, clientIP, userAgent)

	response.Success(w, http.StatusAccepted, "Event queued", map[string]string{
		"event_name": req.EventName,
		"event_id":   req.EventID,
	})
}

func sendMetaCAPIEvent(
	ctx context.Context,
	pixelID, accessToken, testEventCode string,
	ev ServerTrackingEventRequest,
	clientIP, userAgent string,
) (string, error) {
	userData := map[string]interface{}{
		"client_ip_address": clientIP,
		"client_user_agent": userAgent,
	}
	if em := sha256LowerTrim(ev.Email); em != "" {
		userData["em"] = []string{em}
	}
	if ph := sha256LowerTrim(strings.ReplaceAll(ev.Phone, "+", "")); ph != "" {
		userData["ph"] = []string{ph}
	}
	if ev.FBP != "" {
		userData["fbp"] = ev.FBP
	}
	if ev.FBC != "" {
		userData["fbc"] = ev.FBC
	}

	customData := map[string]interface{}{
		"currency":     ev.Currency,
		"content_type": ev.ContentType,
	}
	if ev.Value > 0 {
		customData["value"] = ev.Value
	}
	if len(ev.ContentIDs) > 0 {
		customData["content_ids"] = ev.ContentIDs
	}
	if ev.ContentName != "" {
		customData["content_name"] = ev.ContentName
	}
	if ev.NumItems > 0 {
		customData["num_items"] = ev.NumItems
	}
	if ev.SearchString != "" {
		customData["search_string"] = ev.SearchString
	}

	eventObj := map[string]interface{}{
		"event_name":    ev.EventName,
		"event_time":    time.Now().Unix(),
		"action_source": "website",
		"user_data":     userData,
		"custom_data":   customData,
	}
	if ev.EventID != "" {
		eventObj["event_id"] = ev.EventID
	}
	if ev.EventSourceURL != "" {
		eventObj["event_source_url"] = ev.EventSourceURL
	}

	bodyMap := map[string]interface{}{
		"data": []interface{}{eventObj},
	}
	if testEventCode != "" {
		bodyMap["test_event_code"] = testEventCode
	}

	payload, _ := json.Marshal(bodyMap)
	endpoint := fmt.Sprintf("https://graph.facebook.com/v21.0/%s/events?access_token=%s", pixelID, accessToken)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	if resp.StatusCode >= 300 {
		return string(respBytes), fmt.Errorf("Meta CAPI HTTP %d: %s", resp.StatusCode, string(respBytes))
	}
	return string(respBytes), nil
}

func sendTikTokServerEvent(
	ctx context.Context,
	pixelID, accessToken, testEventCode string,
	ev ServerTrackingEventRequest,
	clientIP, userAgent string,
) error {
	ttEvent := ev.EventName
	if ttEvent == "Purchase" {
		ttEvent = "CompletePayment"
	}

	user := map[string]interface{}{
		"ip":         clientIP,
		"user_agent": userAgent,
	}
	if em := sha256LowerTrim(ev.Email); em != "" {
		user["email"] = em
	}
	if ph := sha256LowerTrim(ev.Phone); ph != "" {
		user["phone"] = ph
	}

	props := map[string]interface{}{
		"currency": ev.Currency,
	}
	if ev.Value > 0 {
		props["value"] = ev.Value
	}
	if ev.ContentName != "" {
		props["content_name"] = ev.ContentName
	}

	eventData := map[string]interface{}{
		"event":      ttEvent,
		"event_time": time.Now().Unix(),
		"event_id":   ev.EventID,
		"user":       user,
		"properties": props,
		"page": map[string]string{
			"url": ev.EventSourceURL,
		},
	}

	bodyMap := map[string]interface{}{
		"event_source":    "web",
		"event_source_id": pixelID,
		"data":            []interface{}{eventData},
	}
	if testEventCode != "" {
		bodyMap["test_event_code"] = testEventCode
	}

	payload, _ := json.Marshal(bodyMap)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://business-api.tiktok.com/open_api/v1.3/event/track/", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Access-Token", accessToken)

	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}
