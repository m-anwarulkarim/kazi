package sms

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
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
	apiURL  string
	apiKey  string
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
