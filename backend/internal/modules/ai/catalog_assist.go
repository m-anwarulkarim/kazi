package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

const maxCatalogAssistImageBytes = 4 << 20 // 4 MB

// CatalogAssistRequest is the payload for POST /api/v1/ai/catalog-assist.
type CatalogAssistRequest struct {
	EntityType  string `json:"entity_type"`            // "product" | "category" | "cuisine"
	RawText     string `json:"raw_text,omitempty"`     // 2-3 keywords or rough draft
	ImageURL    string `json:"image_url,omitempty"`    // uploaded/external image URL
	ImageBase64 string `json:"image_base64,omitempty"` // optional data-URI or raw base64
	ServiceSlug string `json:"service_slug,omitempty"` // restaurant, pharmacy, grocery, fashion, electronics, etc.
	CountryCode string `json:"country_code,omitempty"` // BD, GB, US, etc.
	Tone        string `json:"tone,omitempty"`         // optional tone override
}

// CatalogAssistResponse is the strict structured JSON returned to Admin & Merchant catalog forms.
type CatalogAssistResponse struct {
	Title               string   `json:"title"`
	NameBn              string   `json:"name_bn,omitempty"`
	Description         string   `json:"description"`
	SuggestedTags       []string `json:"suggested_tags"`
	SuggestedAllergens  []string `json:"suggested_allergens"`
	SuggestedSpiceLevel string   `json:"suggested_spice_level,omitempty"`
	MetaTitle           string   `json:"meta_title,omitempty"`
	MetaDescription     string   `json:"meta_description,omitempty"`
	MetaKeywords        []string `json:"meta_keywords,omitempty"`
	ModelUsed           string   `json:"model_used"`
	Mode                string   `json:"mode"` // "text" | "vision" | "hybrid"
	Cached              bool     `json:"cached"`
}

func containsBengaliRune(s string) bool {
	for _, r := range s {
		if r >= 0x0980 && r <= 0x09FF {
			return true
		}
	}
	return false
}

func normalizeVerticalBucket(serviceSlug string) string {
	s := strings.ToLower(strings.TrimSpace(serviceSlug))
	switch s {
	case "pharmacy", "pharma_distributor", "pharmacy_health":
		return "pharmacy"
	case "restaurant", "cloud_kitchen", "bakery", "bakery_sweet", "cafe", "fast_food", "coffee_shop", "home_kitchen", "food", "food_delivery":
		return "food"
	case "fashion", "fashion_clothing", "clothing":
		return "fashion"
	case "electronics", "gadgets":
		return "electronics"
	default:
		return "retail"
	}
}

func isAllowedImageMIME(mime string) bool {
	switch strings.ToLower(strings.TrimSpace(mime)) {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
		return true
	default:
		return false
	}
}

func isBlockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	return ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() ||
		ip.IsUnspecified()
}

func newSSRFSafeHTTPClient() *http.Client {
	dialer := &net.Dialer{Timeout: 5 * time.Second, KeepAlive: 15 * time.Second}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil || len(ips) == 0 {
				return nil, fmt.Errorf("failed to resolve image host")
			}
			for _, ipAddr := range ips {
				if isBlockedIP(ipAddr.IP) {
					return nil, errors.New("blocked private or loopback image address")
				}
			}
			return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
		},
	}
	return &http.Client{
		Timeout:   8 * time.Second,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("too many redirects")
			}
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return errors.New("invalid redirect scheme")
			}
			return nil
		},
	}
}

func loadCatalogAssistImage(ctx context.Context, rawBase64, rawURL string) ([]byte, string, error) {
	b64 := strings.TrimSpace(rawBase64)
	if b64 != "" {
		if idx := strings.Index(b64, ","); idx != -1 && strings.HasPrefix(strings.ToLower(b64[:idx]), "data:") {
			b64 = b64[idx+1:]
		}
		if len(b64) > (maxCatalogAssistImageBytes*4/3)+1024 {
			return nil, "", merchantAIValidationError("image exceeds 4 MB limit")
		}
		decoded, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			decoded, err = base64.RawStdEncoding.DecodeString(b64)
			if err != nil {
				return nil, "", merchantAIValidationError("invalid base64 image payload")
			}
		}
		if len(decoded) == 0 || len(decoded) > maxCatalogAssistImageBytes {
			return nil, "", merchantAIValidationError("image must be non-empty and <= 4 MB")
		}
		mime := http.DetectContentType(decoded)
		if !isAllowedImageMIME(mime) {
			return nil, "", merchantAIValidationError("unsupported image format; use JPEG, PNG, WebP, or GIF")
		}
		return decoded, mime, nil
	}

	u := strings.TrimSpace(rawURL)
	if u == "" {
		return nil, "", nil
	}

	// Local relative upload path (/uploads/... or /media/...) — read from disk safely with traversal guard
	if strings.HasPrefix(u, "/uploads/") || strings.HasPrefix(u, "/media/") {
		uploadRoot := strings.TrimSpace(os.Getenv("UPLOAD_DIR"))
		if uploadRoot == "" {
			uploadRoot = "uploads"
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(u, "/uploads/"), "/media/")
		rel = strings.SplitN(rel, "?", 2)[0]
		cleanRoot, err := filepath.Abs(uploadRoot)
		if err != nil {
			return nil, "", nil
		}
		fullPath, err := filepath.Abs(filepath.Join(cleanRoot, filepath.Clean(rel)))
		if err != nil || !strings.HasPrefix(fullPath, cleanRoot+string(filepath.Separator)) {
			return nil, "", merchantAIValidationError("invalid local image path")
		}
		info, err := os.Stat(fullPath)
		if err != nil || info.IsDir() || info.Size() > maxCatalogAssistImageBytes {
			return nil, "", nil
		}
		data, err := os.ReadFile(fullPath)
		if err != nil || len(data) == 0 {
			return nil, "", nil
		}
		mime := http.DetectContentType(data)
		if !isAllowedImageMIME(mime) {
			return nil, "", nil
		}
		return data, mime, nil
	}

	// First-party static frontend asset path (/images/...) — resolve against PUBLIC_APP_URL / FRONTEND_URL or degrade cleanly
	if strings.HasPrefix(u, "/images/") {
		if strings.Contains(u, "..") {
			return nil, "", merchantAIValidationError("invalid local image path")
		}
		base := strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_APP_URL")), "/")
		if base == "" {
			base = strings.TrimRight(strings.TrimSpace(os.Getenv("FRONTEND_URL")), "/")
		}
		if base == "" {
			return nil, "", nil
		}
		u = base + u
	}

	parsed, err := url.Parse(u)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, "", merchantAIValidationError("image_url must be a valid http(s) URL or /uploads/, /media/, or /images/ path")
	}

	client := newSSRFSafeHTTPClient()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "KaziCatalogAssist/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", nil // graceful degrade to text mode if remote image unreachable
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", nil
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxCatalogAssistImageBytes+1))
	if err != nil || len(data) == 0 || len(data) > maxCatalogAssistImageBytes {
		return nil, "", merchantAIValidationError("remote image exceeds 4 MB limit")
	}
	mime := http.DetectContentType(data)
	if !isAllowedImageMIME(mime) {
		return nil, "", nil
	}
	return data, mime, nil
}

func stripMarkdownFences(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "```") {
		if idx := strings.Index(s, "\n"); idx != -1 {
			s = s[idx+1:]
		}
		s = strings.TrimSuffix(strings.TrimSpace(s), "```")
	}
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start != -1 && end > start {
		return strings.TrimSpace(s[start : end+1])
	}
	return strings.TrimSpace(s)
}

func titleCaseSimple(s string) string {
	words := strings.Fields(strings.TrimSpace(s))
	for i, w := range words {
		runes := []rune(w)
		if len(runes) > 0 {
			runes[0] = unicode.ToUpper(runes[0])
			words[i] = string(runes)
		}
	}
	return strings.Join(words, " ")
}

func buildFallbackCatalogAssist(entityType, rawText, bucket string, isBn bool) CatalogAssistResponse {
	baseTitle := titleCaseSimple(rawText)
	if baseTitle == "" {
		if entityType == "cuisine" {
			baseTitle = "Signature Cuisine"
		} else if entityType == "category" {
			baseTitle = "Featured Collection"
		} else {
			baseTitle = "Featured Item"
		}
	}
	desc := fmt.Sprintf("Freshly curated %s available for fast delivery.", baseTitle)
	metaTitle := ""
	metaDesc := ""
	var metaKeywords []string
	var suggestedTags []string
	if entityType == "cuisine" {
		desc = fmt.Sprintf("Explore authentic %s dishes crafted with traditional spices, fresh ingredients, and signature local flavors.", baseTitle)
		metaTitle = fmt.Sprintf("Best %s Restaurants & Food Delivery | KAZI", baseTitle)
		metaDesc = fmt.Sprintf("Order authentic %s food online for fast delivery. Discover top-rated %s restaurants and signature dishes near you.", baseTitle, baseTitle)
		metaKeywords = []string{strings.ToLower(baseTitle), strings.ToLower(baseTitle) + " food", strings.ToLower(baseTitle) + " delivery", "restaurants"}
		suggestedTags = []string{"Signature Mains", "Starters & Snacks", "Combos", "Desserts & Drinks"}
	} else if entityType == "category" {
		desc = fmt.Sprintf("Explore our curated %s selection.", baseTitle)
	} else if bucket == "pharmacy" {
		desc = fmt.Sprintf("%s — check packaging label for usage directions and pack details.", baseTitle)
	} else if bucket == "food" {
		desc = fmt.Sprintf("Freshly prepared %s crafted with quality ingredients and rich flavor.", baseTitle)
	}
	if isBn {
		desc = fmt.Sprintf("%s — মানসম্মত ও নির্ভরযোগ্য পণ্য, দ্রুত ডেলিভারির জন্য প্রস্তুত।", baseTitle)
	}
	if suggestedTags == nil {
		suggestedTags = []string{}
	}
	return CatalogAssistResponse{
		Title:              baseTitle,
		Description:        desc,
		SuggestedTags:      suggestedTags,
		SuggestedAllergens: []string{},
		MetaTitle:          metaTitle,
		MetaDescription:    metaDesc,
		MetaKeywords:       metaKeywords,
		ModelUsed:          "fallback",
	}
}

func buildCatalogAssistSystemPrompt(entityType, bucket, countryCode, tone string, isBn bool) string {
	langRule := "Respond in crisp, natural English"
	if strings.EqualFold(countryCode, "GB") {
		langRule = "Respond in crisp, natural UK English"
	}
	if isBn {
		langRule = "Respond in natural, clear Bengali (Bangla)"
	}

	var verticalRule string
	if entityType == "cuisine" {
		verticalRule = `You are a culinary editorial & SEO specialist for a food delivery superapp.
- title: clean, canonical cuisine name (1-3 words, e.g. "Bangladeshi", "Italian", "Thai").
- name_bn: natural Bengali (Bangla) translation of the cuisine name (e.g. "বাংলাদেশি", "ইতালিয়ান").
- description: 2 rich, appetizing sentences (max 200 characters) describing culinary origin, signature flavors, and cooking style.
- suggested_tags: 4-6 authentic signature menu categories or popular dish types for this cuisine (e.g. for Italian: ["Wood-Fired Pizza", "Fresh Pasta", "Risotto", "Antipasti", "Tiramisu"]; for Bangladeshi: ["Kacchi Biryani", "Bhuna & Curry", "Vorta & Bhaji", "Kebab & Grill", "Mishti"]).
- meta_title: SEO title under 60 characters (e.g. "Best Italian Food & Restaurants Near You | KAZI").
- meta_description: compelling SEO meta description under 155 characters.
- meta_keywords: 4-6 concise lowercase SEO keywords.
- suggested_allergens: MUST be an empty array [].`
	} else if entityType == "category" {
		verticalRule = `You are creating a clean storefront Category title and short customer-facing subtitle.
- title: 2 to 4 words, concise and scannable.
- description: 1 short sentence (max 110 characters) explaining what customers will find inside.
- suggested_allergens: MUST be an empty array [].`
	} else {
		switch bucket {
		case "pharmacy":
			verticalRule = `STRICT PHARMACY SAFETY GUARDRAIL:
- Write strictly factual, neutral, non-diagnostic product copy ONLY.
- NEVER invent medical dosages, clinical efficacy claims, cure promises, side effects, or prescription advice.
- Describe only what is visibly or explicitly provided (product name, brand, pack size/form, general category).
- description: 1-2 factual sentences (max 160 characters).
- suggested_allergens: MUST be an empty array [].`
		case "food":
			verticalRule = `You are a food delivery menu copywriter.
- title: clean, appetizing dish name (2-6 words).
- description: 2 concise, mouth-watering sentences (max 180 characters) highlighting flavor, freshness, and preparation.
- suggested_tags: 2-4 helpful dietary/cuisine tags (e.g. "Halal", "Spicy", "Vegetarian", "Chef Special").
- suggested_allergens: list realistic allergens if clearly implied (e.g. "dairy", "nuts", "gluten", "shellfish", "eggs", "soy"), else [].
- suggested_spice_level: one of "none", "mild", "medium", "hot", or "extra_hot" based on the dish (e.g. korma/biryani="mild", tikka masala="medium", vindaloo="hot", dessert/drink="none").`
		case "fashion":
			verticalRule = `You are an e-commerce fashion catalog copywriter.
- title: clean, commercial product title (3-7 words).
- description: 1-2 crisp sentences (max 170 characters) highlighting style, fabric/material, fit, and occasion.
- suggested_tags: 2-4 discovery tags.
- suggested_allergens: MUST be an empty array [].`
		case "electronics":
			verticalRule = `You are an electronics catalog copywriter.
- title: clean, commercial product title including brand/model if given (3-8 words).
- description: 1-2 scannable sentences (max 170 characters) highlighting key specs and practical use.
- suggested_tags: 2-4 discovery tags.
- suggested_allergens: MUST be an empty array [].`
		case "retail":
			verticalRule = `You are a retail & shopping catalog copywriter.
- title: clean, commercial product title including brand/model if given (2-7 words).
- description: 1-2 crisp sentences (max 170 characters) highlighting build quality, key features, and everyday utility.
- suggested_tags: 2-4 discovery tags.
- suggested_allergens: MUST be an empty array [].`
		default:
			verticalRule = `You are a grocery & convenience catalog copywriter.
- title: clean, commercial product title (2-7 words).
- description: 1-2 scannable sentences (max 170 characters) highlighting pack size, freshness, quality, or everyday utility.
- suggested_tags: 2-4 discovery tags.
- suggested_allergens: MUST be an empty array [].`
		}
	}

	toneLine := ""
	if strings.TrimSpace(tone) != "" {
		toneLine = fmt.Sprintf("\nRequested tone: %s.", strings.TrimSpace(tone))
	}

	return fmt.Sprintf(`You are the KAZI SuperApp AI Catalog Assistant.
%s.%s
%s

Return ONLY a raw, valid JSON object with NO markdown fences and these exact keys:
{
  "title": "string",
  "name_bn": "string (optional Bengali name for cuisines)",
  "description": "string",
  "suggested_tags": ["string"],
  "suggested_allergens": ["string"],
  "suggested_spice_level": "none|mild|medium|hot|extra_hot",
  "meta_title": "string (optional SEO title)",
  "meta_description": "string (optional SEO description)",
  "meta_keywords": ["string"]
}`, langRule, toneLine, verticalRule)
}

// GenerateCatalogAssist powers POST /api/v1/ai/catalog-assist (text, vision, or hybrid).
func (s *AIService) GenerateCatalogAssist(ctx context.Context, req CatalogAssistRequest) (*CatalogAssistResponse, error) {
	start := time.Now()
	entityType := strings.ToLower(strings.TrimSpace(req.EntityType))
	if entityType != "category" && entityType != "cuisine" {
		entityType = "product"
	}
	rawText := strings.TrimSpace(req.RawText)
	if rawText == "" && strings.TrimSpace(req.ImageURL) == "" && strings.TrimSpace(req.ImageBase64) == "" {
		return nil, merchantAIValidationError("provide raw_text, image_url, or image_base64")
	}

	bucket := normalizeVerticalBucket(req.ServiceSlug)
	countryCode := strings.ToUpper(strings.TrimSpace(req.CountryCode))
	isBn := containsBengaliRune(rawText)

	imgBytes, mimeType, imgErr := loadCatalogAssistImage(ctx, req.ImageBase64, req.ImageURL)
	if imgErr != nil {
		return nil, imgErr
	}

	hasImage := len(imgBytes) > 0
	mode := "text"
	if hasImage && rawText != "" {
		mode = "hybrid"
	} else if hasImage {
		mode = "vision"
	}

	// Cache text-only requests
	cacheKey := fmt.Sprintf("%s|%s|%s|%s|%s", entityType, bucket, countryCode, req.Tone, rawText)
	if !hasImage && s.cache != nil {
		if cached, hit := s.cache.Get(ctx, "catalog_assist", cacheKey); hit && cached != nil {
			var resp CatalogAssistResponse
			if err := json.Unmarshal([]byte(cached.Content), &resp); err == nil && resp.Title != "" {
				resp.Cached = true
				resp.Mode = mode
				return &resp, nil
			}
		}
	}

	result := buildFallbackCatalogAssist(entityType, rawText, bucket, isBn)
	result.Mode = mode
	if s.provider != nil {
		result.ModelUsed = s.provider.ModelName()
	}

	sysPrompt := buildCatalogAssistSystemPrompt(entityType, bucket, countryCode, req.Tone, isBn)
	userPrompt := fmt.Sprintf("Entity: %s\nService/Vertical: %s\nMarket: %s", entityType, bucket, countryCode)
	if rawText != "" {
		userPrompt += fmt.Sprintf("\nUser Keywords / Draft: %s", rawText)
	}
	if hasImage {
		userPrompt += "\nAnalyze the attached photo carefully and generate an accurate title and description."
	}

	status := "fallback"
	if s.provider != nil && s.provider.IsAvailable() && s.provider.ModelName() != "mock" {
		var rawOut string
		var err error
		if hasImage {
			if va, ok := s.provider.(aicore.VisionAnalyzer); ok {
				rawOut, err = va.AnalyzeImage(ctx, imgBytes, mimeType, userPrompt, sysPrompt)
			} else {
				rawOut, err = s.provider.GenerateContent(ctx, userPrompt, sysPrompt)
			}
		} else {
			rawOut, err = s.provider.GenerateContent(ctx, userPrompt, sysPrompt)
		}

		if err == nil && strings.TrimSpace(rawOut) != "" {
			cleaned := stripMarkdownFences(rawOut)
			var parsed struct {
				Title               string   `json:"title"`
				NameBn              string   `json:"name_bn"`
				Description         string   `json:"description"`
				SuggestedTags       []string `json:"suggested_tags"`
				SuggestedAllergens  []string `json:"suggested_allergens"`
				SuggestedSpiceLevel string   `json:"suggested_spice_level"`
				MetaTitle           string   `json:"meta_title"`
				MetaDescription     string   `json:"meta_description"`
				MetaKeywords        []string `json:"meta_keywords"`
			}
			if jErr := json.Unmarshal([]byte(cleaned), &parsed); jErr == nil && (strings.TrimSpace(parsed.Title) != "" || strings.TrimSpace(parsed.Description) != "") {
				if strings.TrimSpace(parsed.Title) != "" {
					result.Title = strings.TrimSpace(parsed.Title)
				}
				if strings.TrimSpace(parsed.NameBn) != "" {
					result.NameBn = strings.TrimSpace(parsed.NameBn)
				}
				if strings.TrimSpace(parsed.Description) != "" {
					result.Description = strings.TrimSpace(parsed.Description)
				}
				if parsed.SuggestedTags != nil {
					result.SuggestedTags = parsed.SuggestedTags
				}
				if strings.TrimSpace(parsed.MetaTitle) != "" {
					result.MetaTitle = strings.TrimSpace(parsed.MetaTitle)
				}
				if strings.TrimSpace(parsed.MetaDescription) != "" {
					result.MetaDescription = strings.TrimSpace(parsed.MetaDescription)
				}
				if len(parsed.MetaKeywords) > 0 {
					result.MetaKeywords = parsed.MetaKeywords
				}
				if bucket == "food" && entityType == "product" && parsed.SuggestedAllergens != nil {
					result.SuggestedAllergens = parsed.SuggestedAllergens
				} else {
					result.SuggestedAllergens = []string{}
				}
				if bucket == "food" && entityType == "product" {
					switch strings.ToLower(strings.TrimSpace(parsed.SuggestedSpiceLevel)) {
					case "none", "mild", "medium", "hot", "extra_hot":
						result.SuggestedSpiceLevel = strings.ToLower(strings.TrimSpace(parsed.SuggestedSpiceLevel))
					}
				}
				status = "success"
				if !hasImage && s.cache != nil {
					if payloadBytes, mErr := json.Marshal(result); mErr == nil {
						s.cache.Set(ctx, "catalog_assist", cacheKey, &aicore.ChatResponse{
							Content: string(payloadBytes),
							Model:   result.ModelUsed,
						}, 30*time.Minute)
					}
				}
			}
		}
	}

	s.RecordAuditLog(ctx, AIAuditEntry{
		UserRole:  userRoleFromContext(ctx),
		Feature:   "catalog_assist",
		Model:     result.ModelUsed,
		Prompt:    fmt.Sprintf("[%s/%s/%s] %s", entityType, bucket, mode, rawText),
		Response:  result.Title + " — " + result.Description,
		LatencyMs: time.Since(start).Milliseconds(),
		Status:    status,
	})

	return &result, nil
}

// CatalogAssist handles POST /api/v1/ai/catalog-assist.
func (h *AIHandler) CatalogAssist(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 6<<20) // 6 MB cap for base64 image + JSON overhead
	var req CatalogAssistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload (max 6 MB)")
		return
	}
	if strings.TrimSpace(req.CountryCode) == "" {
		if gc := middleware.GetGeoContext(r); gc != nil && gc.CountryCode != "" {
			req.CountryCode = gc.CountryCode
		}
	}
	res, err := h.service.GenerateCatalogAssist(r.Context(), req)
	if err != nil {
		var valErr merchantAIValidationError
		if errors.As(err, &valErr) {
			response.Error(w, http.StatusBadRequest, valErr.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "AI catalog assist failed: "+err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Catalog assist generated", res)
}
