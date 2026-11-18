package ai

import (
	"errors"
	"fmt"
	"strings"

	"github.com/kazi/delivery-platform/internal/config"
)

// NewProvider creates an AIProvider instance according to the application configuration.
func NewProvider(cfg *config.Config) (AIProvider, error) {
	if cfg == nil {
		return NewMockProvider(), nil
	}

	providerType := strings.ToLower(strings.TrimSpace(cfg.AIProvider))
	if providerType == "" {
		if cfg.GeminiAPIKey != "" {
			providerType = "gemini"
		} else {
			providerType = "mock"
		}
	}

	switch providerType {
	case "gemini":
		if cfg.GeminiAPIKey == "" {
			return nil, errors.New("gemini provider requested but GEMINI_API_KEY is not configured")
		}
		p, err := NewGeminiProvider(cfg.GeminiAPIKey, DefaultGeminiModel)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize gemini provider: %w", err)
		}
		return p, nil

	case "claude":
		return nil, errors.New("claude provider is scheduled for Phase 5; please use gemini")

	case "mock":
		return NewMockProvider(), nil

	default:
		if cfg.GeminiAPIKey != "" {
			return NewGeminiProvider(cfg.GeminiAPIKey, DefaultGeminiModel)
		}
		return NewMockProvider(), nil
	}
}
