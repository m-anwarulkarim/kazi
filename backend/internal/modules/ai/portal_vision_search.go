package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type PortalVisionSearchResult struct {
	Query    string   `json:"query"`
	Keywords []string `json:"keywords"`
	Summary  string   `json:"summary"`
}

func (s *AIService) PortalVisionSearch(ctx context.Context, portal string, imgBytes []byte, mimeType string) (*PortalVisionSearchResult, error) {
	if s.provider == nil || !s.provider.IsAvailable() || s.provider.ModelName() == "mock" {
		return nil, fmt.Errorf("AI vision service is not configured")
	}
	va, ok := s.provider.(aicore.VisionAnalyzer)
	if !ok {
		return nil, fmt.Errorf("configured AI provider does not support image analysis")
	}

	var sysPrompt, userPrompt string
	switch portal {
	case "rider":
		sysPrompt = `You are a visual search extractor for KAZI SuperApp delivery riders.
Given a photo of a parcel label, receipt, order slip, or storefront, extract the most useful short search query (such as an order number like KZ-1042, store name, customer name, or area/street name).
Return ONLY valid JSON with exact keys: {"query": "...", "keywords": ["...", "..."], "summary": "..."}.
Keep "query" short (1-5 words) so it works as a search box filter. Never wrap in markdown.`
		userPrompt = "Identify the order reference, store name, customer name, or address/landmark in this image for rider search. Return JSON only."
	case "admin":
		sysPrompt = `You are a visual search extractor for KAZI SuperApp operations admins.
Given a photo of a product, receipt, order slip, store sign, or document, extract the best short search query (order number, product name, brand, or store name).
Return ONLY valid JSON with exact keys: {"query": "...", "keywords": ["...", "..."], "summary": "..."}.
Keep "query" short (1-5 words). Never wrap in markdown.`
		userPrompt = "Identify the order ref, store, brand, or product in this image for admin search. Return JSON only."
	default: // merchant
		sysPrompt = `You are a visual catalog search extractor for KAZI SuperApp merchants (restaurants, groceries, pharmacies, retail stores).
Given a photo of a dish, packaged product, medicine strip/box, barcode/SKU label, or receipt, extract the clearest short search query (product/dish/medicine name, brand, or SKU) to find it in the merchant's own menu or orders.
Return ONLY valid JSON with exact keys: {"query": "...", "keywords": ["...", "..."], "summary": "..."}.
Keep "query" short (1-4 words, e.g. "Chicken Biryani", "Napa 500mg", "Coca-Cola"). Never wrap in markdown.`
		userPrompt = "Identify the dish, product, medicine, brand, or SKU in this image so the merchant can search their menu/orders. Return JSON only."
	}

	raw, err := va.AnalyzeImage(ctx, imgBytes, mimeType, userPrompt, sysPrompt)
	if err != nil {
		return nil, fmt.Errorf("vision analysis failed: %w", err)
	}

	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	var parsed PortalVisionSearchResult
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil {
		// Graceful fallback if model returned plain text
		fallback := strings.TrimSpace(cleaned)
		if len(fallback) > 60 {
			fallback = fallback[:60]
		}
		return &PortalVisionSearchResult{
			Query:    fallback,
			Keywords: []string{fallback},
			Summary:  fallback,
		}, nil
	}

	parsed.Query = strings.TrimSpace(parsed.Query)
	parsed.Summary = strings.TrimSpace(parsed.Summary)
	if parsed.Query == "" && len(parsed.Keywords) > 0 {
		parsed.Query = strings.TrimSpace(parsed.Keywords[0])
	}
	if parsed.Summary == "" {
		parsed.Summary = parsed.Query
	}
	return &parsed, nil
}

func (h *AIHandler) PortalVisionSearch(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(6 << 20); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid multipart upload (max 5MB)")
		return
	}
	file, _, err := r.FormFile("image")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Image file is required")
		return
	}
	defer file.Close()

	const maxBytes = 5 * 1024 * 1024
	imgBytes, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Failed to read image")
		return
	}
	if len(imgBytes) == 0 {
		response.Error(w, http.StatusBadRequest, "Empty image file")
		return
	}
	if len(imgBytes) > maxBytes {
		response.Error(w, http.StatusRequestEntityTooLarge, "Image exceeds 5MB limit")
		return
	}

	mimeType := http.DetectContentType(imgBytes)
	switch mimeType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		response.Error(w, http.StatusBadRequest, "Unsupported image format (use JPEG, PNG, or WebP)")
		return
	}

	portal := strings.ToLower(strings.TrimSpace(r.FormValue("portal")))
	if portal != "merchant" && portal != "rider" && portal != "admin" {
		portal = "merchant"
	}

	res, err := h.service.PortalVisionSearch(r.Context(), portal, imgBytes, mimeType)
	if err != nil {
		response.Error(w, http.StatusServiceUnavailable, "AI vision search is currently unavailable")
		return
	}
	response.Success(w, http.StatusOK, "Vision search completed", res)
}
