package ai

import (
	"context"
	"strings"
	"testing"

	"github.com/kazi/delivery-platform/internal/config"
)

func TestMockProvider_Chat(t *testing.T) {
	mock := NewMockProvider()
	if !mock.IsAvailable() {
		t.Fatal("expected mock to be available")
	}
	if mock.ModelName() != "mock-ai-engine" {
		t.Fatalf("expected model mock-ai-engine, got %s", mock.ModelName())
	}

	ctx := context.Background()
	req := ChatRequest{
		Messages: []Message{
			{Role: "user", Content: "Hello KAZI AI"},
		},
	}

	resp, err := mock.Chat(ctx, req)
	if err != nil {
		t.Fatalf("chat failed: %v", err)
	}

	if resp.Content == "" {
		t.Fatal("expected non-empty response content")
	}

	if !strings.Contains(resp.Content, "KAZI AI") {
		t.Fatalf("expected response to contain 'KAZI AI', got: %s", resp.Content)
	}
}

func TestMockProvider_Translate(t *testing.T) {
	mock := NewMockProvider()
	ctx := context.Background()

	res, err := mock.Translate(ctx, "Delicious Biryani", "en", "bn")
	if err != nil {
		t.Fatalf("translate failed: %v", err)
	}

	if !strings.Contains(res, "Delicious Biryani") {
		t.Fatalf("expected translation to contain text, got: %s", res)
	}
}

func TestMockProvider_Summarize(t *testing.T) {
	mock := NewMockProvider()
	ctx := context.Background()

	res, err := mock.Summarize(ctx, "Customer loved the food, delivery was fast, rider was very polite.", 100)
	if err != nil {
		t.Fatalf("summarize failed: %v", err)
	}

	if !strings.Contains(res, "Summary") {
		t.Fatalf("expected summary tag, got: %s", res)
	}
}

func TestMockProvider_GenerateContent(t *testing.T) {
	mock := NewMockProvider()
	ctx := context.Background()

	res, err := mock.GenerateContent(ctx, "কাচ্চি বিরিয়ানি", "")
	if err != nil {
		t.Fatalf("generate content failed: %v", err)
	}

	if len(res) == 0 {
		t.Fatal("expected generated content")
	}
}

func TestFactory_NewProvider(t *testing.T) {
	t.Run("mock provider", func(t *testing.T) {
		cfg := &config.Config{
			AIProvider: "mock",
		}
		p, err := NewProvider(cfg)
		if err != nil {
			t.Fatalf("failed to create mock provider: %v", err)
		}
		if p.ModelName() != "mock-ai-engine" {
			t.Fatalf("unexpected model name: %s", p.ModelName())
		}
	})

	t.Run("gemini missing key", func(t *testing.T) {
		cfg := &config.Config{
			AIProvider:   "gemini",
			GeminiAPIKey: "",
		}
		_, err := NewProvider(cfg)
		if err == nil {
			t.Fatal("expected error when GEMINI_API_KEY is empty")
		}
	})

	t.Run("claude unsupported phase 1", func(t *testing.T) {
		cfg := &config.Config{
			AIProvider: "claude",
		}
		_, err := NewProvider(cfg)
		if err == nil {
			t.Fatal("expected error for claude in phase 1")
		}
	})

	t.Run("default with valid gemini key", func(t *testing.T) {
		cfg := &config.Config{
			AIProvider:   "gemini",
			GeminiAPIKey: "AIzaFakeTestKeyForInitializationOnly123456",
		}
		p, err := NewProvider(cfg)
		if err != nil {
			t.Fatalf("expected successful gemini provider creation: %v", err)
		}
		if p.ModelName() != DefaultGeminiModel {
			t.Fatalf("expected model %s, got %s", DefaultGeminiModel, p.ModelName())
		}
	})
}
