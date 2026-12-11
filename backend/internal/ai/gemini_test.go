package ai

import (
	"bytes"
	"testing"

	"google.golang.org/genai"
)

func TestBuildGeminiToolContentsPreservesRawThoughtSignature(t *testing.T) {
	sig := []byte("sig-gemini-2.5-thought-token")
	rawModelContent := &genai.Content{
		Role: genai.RoleModel,
		Parts: []*genai.Part{
			{
				Text:             "Thinking about which tool to call...",
				Thought:          true,
				ThoughtSignature: sig,
			},
			{
				FunctionCall: &genai.FunctionCall{
					ID:   "call_123",
					Name: "search_orders",
					Args: map[string]any{"status": "pending"},
				},
				ThoughtSignature: sig,
			},
		},
	}

	turns := []ToolTurn{
		{Role: "user", Text: "Show pending orders"},
		{
			Role: "model",
			ToolCalls: []ToolCall{
				{ID: "call_123", Name: "search_orders", Args: map[string]any{"status": "pending"}, ThoughtSignature: sig},
			},
			RawContent: rawModelContent,
		},
		{
			Role:       "tool",
			ToolCallID: "call_123",
			ToolName:   "search_orders",
			ToolResult: map[string]any{"count": 3},
		},
	}

	contents := buildGeminiToolContents(turns)
	if len(contents) != 3 {
		t.Fatalf("expected 3 contents, got %d", len(contents))
	}

	// Model turn must be the exact raw content pointer with Thought + ThoughtSignature preserved
	if contents[1] != rawModelContent {
		t.Fatalf("expected raw *genai.Content to be preserved verbatim")
	}
	if len(contents[1].Parts) != 2 || !contents[1].Parts[0].Thought {
		t.Fatalf("expected thought part to remain intact")
	}
	if !bytes.Equal(contents[1].Parts[1].ThoughtSignature, sig) {
		t.Fatalf("expected FunctionCall ThoughtSignature to match %q, got %q", sig, contents[1].Parts[1].ThoughtSignature)
	}

	// Tool response turn must preserve FunctionResponse.ID
	if len(contents[2].Parts) != 1 || contents[2].Parts[0].FunctionResponse == nil {
		t.Fatalf("expected FunctionResponse part")
	}
	if contents[2].Parts[0].FunctionResponse.ID != "call_123" {
		t.Fatalf("expected FunctionResponse.ID=call_123, got %q", contents[2].Parts[0].FunctionResponse.ID)
	}
}
