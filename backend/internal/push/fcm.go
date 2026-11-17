package push

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type Sender interface {
	Send(ctx context.Context, token, title, body string, data map[string]string) error
	SendMulti(ctx context.Context, tokens []string, title, body string, data map[string]string) error
}

type FCMSender struct {
	serverKey string
	client    *http.Client
}

func NewFCMSender(serverKey string) *FCMSender {
	return &FCMSender{
		serverKey: serverKey,
		client:    &http.Client{Timeout: 10 * time.Second},
	}
}

type fcmRequest struct {
	To           string            `json:"to,omitempty"`
	RegIDs       []string          `json:"registration_ids,omitempty"`
	Notification *fcmNotification  `json:"notification"`
	Data         map[string]string `json:"data,omitempty"`
	Priority     string            `json:"priority"`
}

type fcmNotification struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Sound string `json:"sound"`
}

func (s *FCMSender) Send(ctx context.Context, token, title, body string, data map[string]string) error {
	req := &fcmRequest{
		To: token,
		Notification: &fcmNotification{
			Title: title,
			Body:  body,
			Sound: "default",
		},
		Data:     data,
		Priority: "high",
	}
	return s.send(ctx, req)
}

func (s *FCMSender) SendMulti(ctx context.Context, tokens []string, title, body string, data map[string]string) error {
	if len(tokens) == 0 {
		return nil
	}

	for i := 0; i < len(tokens); i += 1000 {
		end := i + 1000
		if end > len(tokens) {
			end = len(tokens)
		}

		req := &fcmRequest{
			RegIDs: tokens[i:end],
			Notification: &fcmNotification{
				Title: title,
				Body:  body,
				Sound: "default",
			},
			Data:     data,
			Priority: "high",
		}
		if err := s.send(ctx, req); err != nil {
			return err
		}
	}
	return nil
}

func (s *FCMSender) send(ctx context.Context, payload *fcmRequest) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("fcm marshal error: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://fcm.googleapis.com/fcm/send", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("fcm request error: %w", err)
	}
	req.Header.Set("Authorization", "key="+s.serverKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("fcm send error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("fcm returned %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

type LogSender struct{}

func NewLogSender() *LogSender {
	return &LogSender{}
}

func (s *LogSender) Send(_ context.Context, token, title, body string, data map[string]string) error {
	log.Printf("[PUSH-DEV] → token=%s title=%q body=%q data=%v", token[:min(len(token), 20)], title, body, data)
	return nil
}

func (s *LogSender) SendMulti(_ context.Context, tokens []string, title, body string, data map[string]string) error {
	log.Printf("[PUSH-DEV] → %d tokens, title=%q body=%q", len(tokens), title, body)
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
