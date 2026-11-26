package ai

import "context"

// AIProvider is the universal interface implemented by all LLM providers (Gemini, Claude, Mock).
type AIProvider interface {
	// Chat sends a structured conversation and returns the model response.
	Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error)

	// Translate translates text between source and target languages.
	Translate(ctx context.Context, text, sourceLang, targetLang string) (string, error)

	// Summarize creates a concise summary of the provided text.
	Summarize(ctx context.Context, text string, maxTokens int) (string, error)

	// GenerateContent generates content (e.g. food descriptions, marketing copy) with optional system instructions.
	GenerateContent(ctx context.Context, prompt string, systemInstruction string) (string, error)

	// ModelName returns the identifier of the active model.
	ModelName() string

	// IsAvailable returns true if the provider is configured and ready.
	IsAvailable() bool
}

// VisionAnalyzer is optionally implemented by multimodal AI providers (e.g. GeminiProvider).
type VisionAnalyzer interface {
	AnalyzeImage(ctx context.Context, imageBytes []byte, mimeType, prompt, systemInstruction string) (string, error)
}

// Message represents a single message in a conversation.
type Message struct {
	Role    string `json:"role"`    // "user", "model", "assistant", "system"
	Content string `json:"content"` // Text body
}

// ChatRequest holds parameters for generating a chat response.
type ChatRequest struct {
	Messages     []Message      `json:"messages"`
	SystemPrompt string         `json:"system_prompt,omitempty"`
	MaxTokens    int            `json:"max_tokens,omitempty"`
	Temperature  float64        `json:"temperature,omitempty"`
	Context      map[string]any `json:"context,omitempty"`
}

// TokenUsage tracks input and output token counts.
type TokenUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ChatResponse contains the generated text and metadata.
type ChatResponse struct {
	Content    string     `json:"content"`
	TokensUsed TokenUsage `json:"tokens_used"`
	Cached     bool       `json:"cached"`
	Model      string     `json:"model"`
}
