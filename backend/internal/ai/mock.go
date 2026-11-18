package ai

import (
	"context"
	"fmt"
	"strings"
)

// MockProvider provides a lightweight fallback and testing implementation of AIProvider.
type MockProvider struct {
	model string
}

func NewMockProvider() *MockProvider {
	return &MockProvider{model: "mock-ai-engine"}
}

func (m *MockProvider) ModelName() string {
	return m.model
}

func (m *MockProvider) IsAvailable() bool {
	return true
}

func (m *MockProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	var userMsg string
	for i := len(req.Messages) - 1; i >= 0; i-- {
		if req.Messages[i].Role == "user" {
			userMsg = req.Messages[i].Content
			break
		}
	}

	reply := fmt.Sprintf("কাজী AI (Mock Mode): আপনার বার্তা পেয়েছি — \"%s\"। আমি সাহায্য করার জন্য প্রস্তুত।", userMsg)
	if strings.Contains(strings.ToLower(userMsg), "hello") || strings.Contains(strings.ToLower(userMsg), "hi") {
		reply = "Hello! I am KAZI AI Assistant. How can I help you today?"
	}

	return &ChatResponse{
		Content: reply,
		TokensUsed: TokenUsage{
			PromptTokens:     len(userMsg) / 4,
			CompletionTokens: len(reply) / 4,
			TotalTokens:      (len(userMsg) + len(reply)) / 4,
		},
		Cached: false,
		Model:  m.model,
	}, nil
}

func (m *MockProvider) Translate(ctx context.Context, text, sourceLang, targetLang string) (string, error) {
	return fmt.Sprintf("[Translated from %s to %s]: %s", sourceLang, targetLang, text), nil
}

func (m *MockProvider) Summarize(ctx context.Context, text string, maxTokens int) (string, error) {
	if len(text) > 100 {
		return text[:100] + "... (Summary)", nil
	}
	return text + " (Summary)", nil
}

func (m *MockProvider) GenerateContent(ctx context.Context, prompt string, systemInstruction string) (string, error) {
	return fmt.Sprintf("খাঁটি ঐতিহ্যবাহী স্বাদের সুস্বাদু খাবার। প্রিমিয়াম উপকরণে তৈরি যা যেকোনো আড্ডায় আনবে নতুন তৃপ্তি। (%s)", prompt), nil
}
