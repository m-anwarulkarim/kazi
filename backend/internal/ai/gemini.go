package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"google.golang.org/genai"
)

const (
	DefaultGeminiModel = "gemini-flash-lite-latest"
)

// GeminiProvider implements AIProvider using the official google.golang.org/genai SDK.
type GeminiProvider struct {
	client *genai.Client
	model  string
	apiKey string
}

// NewGeminiProvider initializes a new Gemini AI client.
func NewGeminiProvider(apiKey string, model string) (*GeminiProvider, error) {
	if apiKey == "" {
		return nil, errors.New("gemini api key is required")
	}

	if model == "" {
		model = DefaultGeminiModel
	}

	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create gemini client: %w", err)
	}

	return &GeminiProvider{
		client: client,
		model:  model,
		apiKey: apiKey,
	}, nil
}

func (g *GeminiProvider) ModelName() string {
	return g.model
}

func (g *GeminiProvider) IsAvailable() bool {
	return g.client != nil && g.apiKey != ""
}

func (g *GeminiProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	if !g.IsAvailable() {
		return nil, errors.New("gemini provider is not available")
	}

	contents := make([]*genai.Content, 0, len(req.Messages))
	for _, msg := range req.Messages {
		role := genai.Role(genai.RoleUser)
		if msg.Role == "model" || msg.Role == "assistant" {
			role = genai.Role(genai.RoleModel)
		}
		contents = append(contents, genai.NewContentFromText(msg.Content, role))
	}

	// Fallback if no messages
	if len(contents) == 0 {
		return nil, errors.New("chat request has no messages")
	}

	config := &genai.GenerateContentConfig{}

	if req.SystemPrompt != "" {
		config.SystemInstruction = genai.NewContentFromText(req.SystemPrompt, "")
	}

	if req.MaxTokens > 0 {
		config.MaxOutputTokens = int32(req.MaxTokens)
	} else {
		config.MaxOutputTokens = 2048
	}

	if req.Temperature > 0 {
		config.Temperature = genai.Ptr(float32(req.Temperature))
	}

	resp, err := g.client.Models.GenerateContent(ctx, g.model, contents, config)
	if err != nil && g.model != DefaultGeminiModel {
		resp, err = g.client.Models.GenerateContent(ctx, DefaultGeminiModel, contents, config)
	}
	if err != nil {
		return nil, fmt.Errorf("gemini generate content failed: %w", err)
	}

	text := resp.Text()
	usage := TokenUsage{}
	if resp.UsageMetadata != nil {
		usage.PromptTokens = int(resp.UsageMetadata.PromptTokenCount)
		usage.CompletionTokens = int(resp.UsageMetadata.CandidatesTokenCount)
		usage.TotalTokens = int(resp.UsageMetadata.TotalTokenCount)
	}

	return &ChatResponse{
		Content:    text,
		TokensUsed: usage,
		Cached:     false,
		Model:      g.model,
	}, nil
}

func mapSchemaType(t string) genai.Type {
	switch t {
	case "number":
		return genai.TypeNumber
	case "integer":
		return genai.TypeInteger
	case "boolean":
		return genai.TypeBoolean
	case "array":
		return genai.TypeArray
	case "object":
		return genai.TypeObject
	default:
		return genai.TypeString
	}
}

// buildGeminiToolContents converts ToolTurn slices into []*genai.Content while
// preserving raw model Content (including Thought and ThoughtSignature parts) verbatim.
func buildGeminiToolContents(turns []ToolTurn) []*genai.Content {
	contents := make([]*genai.Content, 0, len(turns))
	for _, turn := range turns {
		switch turn.Role {
		case "model", "assistant":
			if raw, ok := turn.RawContent.(*genai.Content); ok && raw != nil && len(raw.Parts) > 0 {
				contents = append(contents, raw)
				continue
			}
			parts := make([]*genai.Part, 0, len(turn.ToolCalls)+1)
			if turn.Text != "" {
				parts = append(parts, genai.NewPartFromText(turn.Text))
			}
			for _, tc := range turn.ToolCalls {
				args := tc.Args
				if args == nil {
					args = map[string]any{}
				}
				part := genai.NewPartFromFunctionCall(tc.Name, args)
				if tc.ID != "" && part.FunctionCall != nil {
					part.FunctionCall.ID = tc.ID
				}
				if len(tc.ThoughtSignature) > 0 {
					part.ThoughtSignature = tc.ThoughtSignature
				}
				parts = append(parts, part)
			}
			if len(parts) > 0 {
				contents = append(contents, &genai.Content{Role: genai.RoleModel, Parts: parts})
			}
		case "tool":
			res := turn.ToolResult
			if res == nil {
				res = map[string]any{}
			}
			frPart := genai.NewPartFromFunctionResponse(turn.ToolName, res)
			if turn.ToolCallID != "" && frPart.FunctionResponse != nil {
				frPart.FunctionResponse.ID = turn.ToolCallID
			}
			// Merge consecutive tool responses into a single RoleUser content for parallel function calls
			if n := len(contents); n > 0 && contents[n-1].Role == genai.RoleUser && len(contents[n-1].Parts) > 0 && contents[n-1].Parts[0].FunctionResponse != nil {
				contents[n-1].Parts = append(contents[n-1].Parts, frPart)
			} else {
				contents = append(contents, &genai.Content{
					Role:  genai.RoleUser,
					Parts: []*genai.Part{frPart},
				})
			}
		default:
			if turn.Text != "" {
				contents = append(contents, genai.NewContentFromText(turn.Text, genai.RoleUser))
			}
		}
	}
	return contents
}

// ChatWithTools executes a native Gemini function-calling turn using google.golang.org/genai.
func (g *GeminiProvider) ChatWithTools(ctx context.Context, req ToolChatRequest) (*ToolChatResponse, error) {
	if !g.IsAvailable() {
		return nil, errors.New("gemini provider is not available")
	}

	contents := buildGeminiToolContents(req.Turns)

	if len(contents) == 0 {
		return nil, errors.New("tool chat request has no turns")
	}

	config := &genai.GenerateContentConfig{}
	if req.SystemPrompt != "" {
		config.SystemInstruction = genai.NewContentFromText(req.SystemPrompt, "")
	}
	if req.MaxTokens > 0 {
		config.MaxOutputTokens = int32(req.MaxTokens)
	} else {
		config.MaxOutputTokens = 2048
	}
	if req.Temperature > 0 {
		config.Temperature = genai.Ptr(float32(req.Temperature))
	}

	if len(req.Tools) > 0 {
		decls := make([]*genai.FunctionDeclaration, 0, len(req.Tools))
		for _, td := range req.Tools {
			props := make(map[string]*genai.Schema, len(td.Properties))
			for k, p := range td.Properties {
				s := &genai.Schema{
					Type:        mapSchemaType(p.Type),
					Description: p.Description,
					Enum:        p.Enum,
				}
				if p.Type == "array" {
					itemType := p.ItemType
					if itemType == "" {
						itemType = "string"
					}
					s.Items = &genai.Schema{Type: mapSchemaType(itemType)}
				}
				props[k] = s
			}
			decls = append(decls, &genai.FunctionDeclaration{
				Name:        td.Name,
				Description: td.Description,
				Parameters: &genai.Schema{
					Type:       genai.TypeObject,
					Properties: props,
					Required:   td.Required,
				},
			})
		}
		config.Tools = []*genai.Tool{{FunctionDeclarations: decls}}
	}

	resp, err := g.client.Models.GenerateContent(ctx, g.model, contents, config)
	if err != nil && g.model != DefaultGeminiModel {
		resp, err = g.client.Models.GenerateContent(ctx, DefaultGeminiModel, contents, config)
	}
	if err != nil {
		return nil, fmt.Errorf("gemini tool generate content failed: %w", err)
	}

	out := &ToolChatResponse{
		Model: g.model,
	}
	if resp.UsageMetadata != nil {
		out.TokensUsed = TokenUsage{
			PromptTokens:     int(resp.UsageMetadata.PromptTokenCount),
			CompletionTokens: int(resp.UsageMetadata.CandidatesTokenCount),
			TotalTokens:      int(resp.UsageMetadata.TotalTokenCount),
		}
	}
	if len(resp.Candidates) > 0 && resp.Candidates[0] != nil && resp.Candidates[0].Content != nil {
		out.RawContent = resp.Candidates[0].Content
		var textParts []string
		for _, part := range resp.Candidates[0].Content.Parts {
			if part == nil {
				continue
			}
			if part.FunctionCall != nil && part.FunctionCall.Name != "" {
				args := part.FunctionCall.Args
				if args == nil {
					args = map[string]any{}
				}
				out.ToolCalls = append(out.ToolCalls, ToolCall{
					ID:               part.FunctionCall.ID,
					Name:             part.FunctionCall.Name,
					Args:             args,
					ThoughtSignature: part.ThoughtSignature,
				})
			} else if !part.Thought && part.Text != "" {
				textParts = append(textParts, part.Text)
			}
		}
		if len(textParts) > 0 {
			out.Content = strings.Join(textParts, "")
		}
	} else {
		out.Content = resp.Text()
	}
	return out, nil
}

func (g *GeminiProvider) Translate(ctx context.Context, text, sourceLang, targetLang string) (string, error) {
	systemPrompt := fmt.Sprintf(
		"You are a professional translator for the KAZI SuperApp delivery platform. Translate the given text accurately from %s to %s. Preserve food item names, currency symbols, and tone. Output ONLY the translated text without commentary.",
		sourceLang, targetLang,
	)

	req := ChatRequest{
		SystemPrompt: systemPrompt,
		Messages: []Message{
			{Role: "user", Content: text},
		},
		Temperature: 0.2,
		MaxTokens:   1024,
	}

	resp, err := g.Chat(ctx, req)
	if err != nil {
		return "", err
	}
	return resp.Content, nil
}

func (g *GeminiProvider) Summarize(ctx context.Context, text string, maxTokens int) (string, error) {
	if maxTokens <= 0 {
		maxTokens = 200
	}

	systemPrompt := "You are an analytical assistant for KAZI SuperApp. Provide a concise, clear, and objective summary of the user's input. Highlight the key points, customer sentiment, and notable highlights in Bengali or English based on the input language."

	req := ChatRequest{
		SystemPrompt: systemPrompt,
		Messages: []Message{
			{Role: "user", Content: text},
		},
		Temperature: 0.3,
		MaxTokens:   maxTokens,
	}

	resp, err := g.Chat(ctx, req)
	if err != nil {
		return "", err
	}
	return resp.Content, nil
}

func (g *GeminiProvider) GenerateContent(ctx context.Context, prompt string, systemInstruction string) (string, error) {
	if systemInstruction == "" {
		systemInstruction = "You are a creative marketing and food menu content generator for KAZI SuperApp in Bangladesh. Create enticing, appetizing, and culturally relevant descriptions in Bengali or English as requested."
	}

	req := ChatRequest{
		SystemPrompt: systemInstruction,
		Messages: []Message{
			{Role: "user", Content: prompt},
		},
		Temperature: 0.7,
		MaxTokens:   1024,
	}

	resp, err := g.Chat(ctx, req)
	if err != nil {
		return "", err
	}
	return resp.Content, nil
}

// AnalyzeImage inspects an image using Gemini multimodal vision and returns the model's response text.
func (g *GeminiProvider) AnalyzeImage(ctx context.Context, imageBytes []byte, mimeType, prompt, systemInstruction string) (string, error) {
	if !g.IsAvailable() {
		return "", errors.New("gemini provider is not available")
	}
	if len(imageBytes) == 0 {
		return "", errors.New("image bytes are required")
	}
	if mimeType == "" {
		mimeType = "image/jpeg"
	}

	parts := []*genai.Part{
		genai.NewPartFromBytes(imageBytes, mimeType),
		genai.NewPartFromText(prompt),
	}
	contents := []*genai.Content{
		genai.NewContentFromParts(parts, genai.RoleUser),
	}
	config := &genai.GenerateContentConfig{
		MaxOutputTokens: 1024,
		Temperature:     genai.Ptr(float32(0.2)),
	}
	if systemInstruction != "" {
		config.SystemInstruction = genai.NewContentFromText(systemInstruction, "")
	}

	resp, err := g.client.Models.GenerateContent(ctx, g.model, contents, config)
	if err != nil && g.model != DefaultGeminiModel {
		resp, err = g.client.Models.GenerateContent(ctx, DefaultGeminiModel, contents, config)
	}
	if err != nil {
		return "", fmt.Errorf("gemini vision failed: %w", err)
	}
	return resp.Text(), nil
}

// GenerateProductImage generates a studio product photo from a text prompt using Gemini native image
// generation first, falling back to Imagen 3 when available.
func (g *GeminiProvider) GenerateProductImage(ctx context.Context, prompt string) ([]byte, string, error) {
	if !g.IsAvailable() {
		return nil, "", errors.New("gemini provider is not available")
	}
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return nil, "", errors.New("image prompt is required")
	}

	// 1. Primary: Gemini native image generation (fast, works with standard Gemini API keys)
	imageModels := []string{"gemini-2.5-flash-image", "gemini-2.0-flash-exp-image-generation"}
	var lastErr error
	for _, mdl := range imageModels {
		resp, err := g.client.Models.GenerateContent(
			ctx,
			mdl,
			[]*genai.Content{genai.NewContentFromText(prompt, genai.RoleUser)},
			&genai.GenerateContentConfig{
				ResponseModalities: []string{"IMAGE", "TEXT"},
			},
		)
		if err != nil {
			lastErr = err
			continue
		}
		if resp != nil {
			for _, cand := range resp.Candidates {
				if cand == nil || cand.Content == nil {
					continue
				}
				for _, part := range cand.Content.Parts {
					if part != nil && part.InlineData != nil && len(part.InlineData.Data) > 0 {
						return part.InlineData.Data, mdl, nil
					}
				}
			}
		}
	}

	// 2. Fallback: Imagen 3 GenerateImages
	imgResp, err := g.client.Models.GenerateImages(
		ctx,
		"imagen-3.0-generate-002",
		prompt,
		&genai.GenerateImagesConfig{
			NumberOfImages: 1,
			OutputMIMEType: "image/jpeg",
			AspectRatio:    "1:1",
		},
	)
	if err == nil && imgResp != nil && len(imgResp.GeneratedImages) > 0 && imgResp.GeneratedImages[0].Image != nil && len(imgResp.GeneratedImages[0].Image.ImageBytes) > 0 {
		return imgResp.GeneratedImages[0].Image.ImageBytes, "imagen-3.0-generate-002", nil
	}
	if err != nil {
		lastErr = err
	}
	if lastErr != nil {
		return nil, "", fmt.Errorf("product image generation failed: %w", lastErr)
	}
	return nil, "", errors.New("product image generation returned no image data")
}
