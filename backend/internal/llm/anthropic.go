// Package llm provides a minimal client for the Anthropic Claude API, used
// for lightweight text-classification/rewrite tasks (e.g. notification tone
// personalization). It intentionally has no retries/streaming/tool-use — if
// a caller needs more than a single text completion, this should be extended
// or replaced, not worked around.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client is a minimal Anthropic Messages API client.
type Client struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

// NewClient builds a Claude API client. If model is empty, it defaults to a
// fast/cheap model suitable for short classification/rewrite tasks. If
// apiKey is empty, the returned Client is still valid but Complete will
// always fail fast with a clear "not configured" error instead of making
// any network call — callers should treat that the same as any other
// failure and fall back gracefully.
func NewClient(apiKey, model string) *Client {
	if model == "" {
		model = "claude-haiku-5-5"
	}
	return &Client{
		apiKey: apiKey,
		model:  model,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type messagesRequest struct {
	Model     string            `json:"model"`
	MaxTokens int               `json:"max_tokens"`
	System    string            `json:"system,omitempty"`
	Messages  []messagesReqItem `json:"messages"`
}

type messagesReqItem struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type messagesResponse struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Error *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

// Complete sends a single-turn request to the Claude Messages API and
// returns the model's plain text reply. It returns an error (never panics)
// on missing configuration, network failure, a non-2xx response, or a
// malformed/empty response body.
func (c *Client) Complete(ctx context.Context, systemPrompt, userPrompt string, maxTokens int) (string, error) {
	if c.apiKey == "" {
		return "", fmt.Errorf("llm: api key not configured")
	}
	if maxTokens <= 0 {
		maxTokens = 256
	}

	reqBody := messagesRequest{
		Model:     c.model,
		MaxTokens: maxTokens,
		System:    systemPrompt,
		Messages: []messagesReqItem{
			{Role: "user", Content: userPrompt},
		},
	}

	payload, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("llm: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("llm: build request: %w", err)
	}
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("content-type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("llm: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("llm: read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("llm: anthropic returned %d: %s", resp.StatusCode, string(respBody))
	}

	var parsed messagesResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", fmt.Errorf("llm: malformed response json: %w", err)
	}
	if parsed.Error != nil {
		return "", fmt.Errorf("llm: anthropic error: %s", parsed.Error.Message)
	}
	if len(parsed.Content) == 0 || parsed.Content[0].Text == "" {
		return "", fmt.Errorf("llm: empty response content")
	}

	return parsed.Content[0].Text, nil
}
