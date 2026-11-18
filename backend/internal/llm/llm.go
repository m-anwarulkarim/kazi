// Package llm provides a minimal, provider-agnostic text-completion
// abstraction for lightweight tasks (e.g. notification tone
// personalization). Callers depend only on the Completer interface — which
// concrete provider (Anthropic Claude, Google Gemini, ...) backs it is
// decided once, at startup, by NewFromConfig.
package llm

import "context"

// Completer performs a single-turn text completion: given a system prompt
// and a user prompt, it returns the model's plain text reply.
type Completer interface {
	Complete(ctx context.Context, systemPrompt, userPrompt string, maxTokens int) (string, error)
}

// NewFromConfig picks a Completer implementation based on which API key is
// configured. Anthropic is preferred when both are set, so that adding an
// Anthropic key later automatically takes over from Gemini with no code
// change. Returns nil (a genuinely nil interface, safe to compare with
// `== nil`) if neither key is configured — callers should treat that as
// "tone personalization disabled" and skip wiring it up.
func NewFromConfig(anthropicAPIKey, anthropicModel, geminiAPIKey string) Completer {
	if anthropicAPIKey != "" {
		return NewClient(anthropicAPIKey, anthropicModel)
	}
	if geminiAPIKey != "" {
		if g, err := NewGeminiCompleter(geminiAPIKey, ""); err == nil {
			return g
		}
	}
	return nil
}
