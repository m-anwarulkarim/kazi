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

// ToolProperty describes one JSON-schema parameter on a Gemini FunctionDeclaration.
type ToolProperty struct {
	Type        string   `json:"type"` // "string", "number", "integer", "boolean", "array", "object"
	Description string   `json:"description,omitempty"`
	Enum        []string `json:"enum,omitempty"`
	ItemType    string   `json:"item_type,omitempty"` // when Type == "array"
}

// ToolDeclaration describes a callable function exposed to Gemini via native function calling.
type ToolDeclaration struct {
	Name        string                  `json:"name"`
	Description string                  `json:"description"`
	Properties  map[string]ToolProperty `json:"properties,omitempty"`
	Required    []string                `json:"required,omitempty"`
}

// ToolTurn represents one turn in a multi-turn native function-calling conversation.
type ToolTurn struct {
	Role       string         `json:"role"`                  // "user", "model", "tool"
	Text       string         `json:"text,omitempty"`        // text message for user/model
	ToolCalls  []ToolCall     `json:"tool_calls,omitempty"`  // model function calls
	ToolCallID string         `json:"tool_call_id,omitempty"` // matches ToolCall.ID when Role == "tool"
	ToolName   string         `json:"tool_name,omitempty"`   // when Role == "tool"
	ToolResult map[string]any `json:"tool_result,omitempty"` // when Role == "tool"
	// RawContent preserves the provider's exact native turn payload (e.g. *genai.Content
	// including Thought and ThoughtSignature parts) across multi-turn tool-call rounds.
	RawContent any `json:"-"`
}

// ToolChatRequest holds parameters for a native Gemini function-calling turn.
type ToolChatRequest struct {
	SystemPrompt string            `json:"system_prompt,omitempty"`
	Turns        []ToolTurn        `json:"turns"`
	Tools        []ToolDeclaration `json:"tools,omitempty"`
	MaxTokens    int               `json:"max_tokens,omitempty"`
	Temperature  float64           `json:"temperature,omitempty"`
}

// ToolChatResponse returns either final assistant text or one or more native function calls.
type ToolChatResponse struct {
	Content    string     `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	TokensUsed TokenUsage `json:"tokens_used"`
	Model      string     `json:"model"`
	RawContent any        `json:"-"`
}

// ToolCaller is optionally implemented by providers supporting native LLM function calling.
type ToolCaller interface {
	ChatWithTools(ctx context.Context, req ToolChatRequest) (*ToolChatResponse, error)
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
