package sms

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Provider interface {
	Send(phone, message string) error
}

// LogProvider logs OTP to stdout (development mode).
type LogProvider struct{}

func NewLogProvider() *LogProvider {
	return &LogProvider{}
}

func (p *LogProvider) Send(phone, message string) error {
	log.Printf("[SMS-DEV] → %s: %s", phone, message)
	return nil
}

// HTTPProvider sends SMS via an external HTTP API (production).
// Compatible with BulkSMSBD, SSL Wireless, and similar Bangladesh SMS gateways.
type HTTPProvider struct {
	apiURL   string
	apiKey   string
	senderID string
	client   *http.Client
}

func NewHTTPProvider(apiURL, apiKey, senderID string) *HTTPProvider {
	return &HTTPProvider{
		apiURL:   apiURL,
		apiKey:   apiKey,
		senderID: senderID,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (p *HTTPProvider) Send(phone, message string) error {
	payload := map[string]string{
		"api_key":   p.apiKey,
		"sender_id": p.senderID,
		"phone":     phone,
		"message":   message,
		"type":      "text",
	}

	body, _ := json.Marshal(payload)
	resp, err := p.client.Post(p.apiURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("sms gateway request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("sms gateway returned %d: %s", resp.StatusCode, string(respBody))
	}

	log.Printf("[SMS] sent to %s via %s", phone, p.apiURL)
	return nil
}

// DynamicProvider wraps an underlying Provider behind a mutex so it can be
// swapped at runtime (e.g. when an admin saves new SMS gateway settings)
// without restarting the server. It implements Provider itself, so it can
// be injected anywhere a Provider is expected.
type DynamicProvider struct {
	mu      sync.RWMutex
	current Provider
}

// NewDynamicProvider wraps an initial provider (e.g. built from .env at boot).
func NewDynamicProvider(initial Provider) *DynamicProvider {
	if initial == nil {
		initial = NewLogProvider()
	}
	return &DynamicProvider{current: initial}
}

func (d *DynamicProvider) Send(phone, message string) error {
	d.mu.RLock()
	p := d.current
	d.mu.RUnlock()
	return p.Send(phone, message)
}

// UpdateConfig swaps the live provider based on freshly saved admin settings.
// Disabled, a "mock" provider selection, or a missing API endpoint all fall
// back to the safe LogProvider so OTP/notification sends never hard-fail —
// they just get logged instead of delivered, exactly like the unconfigured
// boot-time default.
func (d *DynamicProvider) UpdateConfig(provider, apiURL, apiKey, senderID string, enabled bool) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !enabled || strings.ToLower(strings.TrimSpace(provider)) == "mock" || strings.TrimSpace(apiURL) == "" {
		d.current = NewLogProvider()
		return
	}
	d.current = NewHTTPProvider(strings.TrimSpace(apiURL), apiKey, strings.TrimSpace(senderID))
}
