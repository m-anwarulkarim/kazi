package llm

import (
	"context"
	"fmt"

	"github.com/kazi/delivery-platform/internal/ai"
)

// GeminiCompleter adapts the existing internal/ai Gemini provider (already
// used elsewhere in this codebase, e.g. for AI image search) to the
// Completer interface, so it can stand in for Anthropic when no
// ANTHROPIC_API_KEY is configured yet.
type GeminiCompleter struct {
	provider *ai.GeminiProvider
}

// NewGeminiCompleter builds a GeminiCompleter. If model is empty, the
// underlying provider's default model is used.
func NewGeminiCompleter(apiKey, model string) (*GeminiCompleter, error) {
	provider, err := ai.NewGeminiProvider(apiKey, model)
	if err != nil {
		return nil, fmt.Errorf("llm: gemini init failed: %w", err)
	}
	return &GeminiCompleter{provider: provider}, nil
}

func (g *GeminiCompleter) Complete(ctx context.Context, systemPrompt, userPrompt string, maxTokens int) (string, error) {
	if maxTokens <= 0 {
		maxTokens = 256
	}
	resp, err := g.provider.Chat(ctx, ai.ChatRequest{
		SystemPrompt: systemPrompt,
		Messages: []ai.Message{
			{Role: "user", Content: userPrompt},
		},
		MaxTokens:   maxTokens,
		Temperature: 0.4,
	})
	if err != nil {
		return "", fmt.Errorf("llm: gemini chat failed: %w", err)
	}
	if resp.Content == "" {
		return "", fmt.Errorf("llm: gemini returned empty content")
	}
	return resp.Content, nil
}
