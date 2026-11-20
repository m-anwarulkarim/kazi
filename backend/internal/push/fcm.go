package push

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type Sender interface {
	Send(ctx context.Context, token, title, body string, data map[string]string) error
	SendMulti(ctx context.Context, tokens []string, title, body string, data map[string]string) error
}

// FCMSender sends push notifications via the FCM HTTP v1 API using
// OAuth2 service-account authentication. The legacy server-key API
// (fcm.googleapis.com/fcm/send) was shut down by Google in June 2024.
type FCMSender struct {
	projectID string
	client    *http.Client
}

// NewFCMSender builds an FCM v1 sender from a Firebase service-account JSON
// credential. The returned *http.Client automatically attaches and refreshes
// OAuth2 access tokens scoped to the firebase.messaging API.
func NewFCMSender(ctx context.Context, projectID string, serviceAccountJSON []byte) (*FCMSender, error) {
	if projectID == "" {
		return nil, fmt.Errorf("fcm: project id is required")
	}

	creds, err := google.CredentialsFromJSON(ctx, serviceAccountJSON, "https://www.googleapis.com/auth/firebase.messaging")
	if err != nil {
		return nil, fmt.Errorf("fcm: invalid service account json: %w", err)
	}

	httpClient := oauth2.NewClient(ctx, creds.TokenSource)

	return &FCMSender{
		projectID: projectID,
		client:    httpClient,
	}, nil
}

type fcmV1Message struct {
	Token        string            `json:"token"`
	Notification *fcmNotification  `json:"notification"`
	Data         map[string]string `json:"data,omitempty"`
	Webpush      *fcmWebpush       `json:"webpush,omitempty"`
}

type fcmWebpush struct {
	Notification *fcmWebpushNotification `json:"notification,omitempty"`
	FCMOptions   *fcmWebpushOptions      `json:"fcm_options,omitempty"`
}

type fcmWebpushNotification struct {
	Title string `json:"title,omitempty"`
	Body  string `json:"body,omitempty"`
	Icon  string `json:"icon,omitempty"`
	Badge string `json:"badge,omitempty"`
}

type fcmWebpushOptions struct {
	Link string `json:"link,omitempty"`
}

type fcmV1Request struct {
	Message *fcmV1Message `json:"message"`
}

type fcmNotification struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (s *FCMSender) Send(ctx context.Context, token, title, body string, data map[string]string) error {
	link := "/"
	if l, ok := data["link_url"]; ok && l != "" {
		link = l
	}
	payload := &fcmV1Request{
		Message: &fcmV1Message{
			Token: token,
			Notification: &fcmNotification{
				Title: title,
				Body:  body,
			},
			Data: data,
			Webpush: &fcmWebpush{
				Notification: &fcmWebpushNotification{
					Title: title,
					Body:  body,
					Icon:  "/favicon.svg",
					Badge: "/favicon.svg",
				},
				FCMOptions: &fcmWebpushOptions{
					Link: link,
				},
			},
		},
	}
	return s.send(ctx, payload)
}

// SendMulti sends the same notification to many tokens. The FCM v1 API has
// no batch-send endpoint, so each token is sent individually; a failure on
// one token is logged and does not abort the remaining sends.
func (s *FCMSender) SendMulti(ctx context.Context, tokens []string, title, body string, data map[string]string) error {
	if len(tokens) == 0 {
		return nil
	}

	var lastErr error
	failCount := 0
	for _, token := range tokens {
		if err := s.Send(ctx, token, title, body, data); err != nil {
			failCount++
			lastErr = err
			log.Printf("[FCM] send failed for token=%s...: %v", token[:min(len(token), 12)], err)
		}
	}

	if failCount > 0 {
		return fmt.Errorf("fcm: %d/%d sends failed, last error: %w", failCount, len(tokens), lastErr)
	}
	return nil
}

func (s *FCMSender) send(ctx context.Context, payload *fcmV1Request) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("fcm marshal error: %w", err)
	}

	url := fmt.Sprintf("https://fcm.googleapis.com/v1/projects/%s/messages:send", s.projectID)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("fcm request error: %w", err)
	}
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
