package catalogspell

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

type aiSpellJSON struct {
	CanonicalName      string  `json:"canonical_name"`
	CanonicalNameBn    string  `json:"canonical_name_bn"`
	SuggestedShortName string  `json:"suggested_short_name"`
	IsTypo             bool    `json:"is_typo"`
	Confidence         float64 `json:"confidence"`
}

func fetchSearXNGTitles(ctx context.Context, query string) []string {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("SEARXNG_URL")), "/")
	if base == "" {
		base = "http://searxng:8080"
	}
	reqCtx, cancel := context.WithTimeout(ctx, 1200*time.Millisecond)
	defer cancel()

	u := fmt.Sprintf("%s/search?format=json&q=%s", base, url.QueryEscape(query))
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, u, nil)
	if err != nil {
		return nil
	}
	resp, err := (&http.Client{Timeout: 1200 * time.Millisecond}).Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	var parsed struct {
		Results []struct {
			Title string `json:"title"`
		} `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil
	}
	titles := make([]string, 0, 3)
	for _, r := range parsed.Results {
		t := strings.TrimSpace(r.Title)
		if t != "" {
			titles = append(titles, t)
			if len(titles) >= 3 {
				break
			}
		}
	}
	return titles
}

func extractJSONObject(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}

func (s *Service) upsertSpellingCache(ctx context.Context, norm, raw string, res AIVerifyResult, vertical string) {
	if s.db == nil || norm == "" || strings.TrimSpace(res.CanonicalName) == "" {
		return
	}
	_ = s.db.WithContext(ctx).Exec(`
		INSERT INTO catalog_spelling_cache (
			normalized_input, raw_sample, canonical_name, canonical_name_bn,
			suggested_short_name, vertical, is_typo, confidence, master_product_id,
			source, hit_count, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, NOW(), NOW())
		ON CONFLICT (normalized_input) DO UPDATE SET
			canonical_name = EXCLUDED.canonical_name,
			canonical_name_bn = COALESCE(NULLIF(EXCLUDED.canonical_name_bn, ''), catalog_spelling_cache.canonical_name_bn),
			suggested_short_name = COALESCE(NULLIF(EXCLUDED.suggested_short_name, ''), catalog_spelling_cache.suggested_short_name),
			is_typo = EXCLUDED.is_typo,
			confidence = EXCLUDED.confidence,
			master_product_id = COALESCE(EXCLUDED.master_product_id, catalog_spelling_cache.master_product_id),
			source = EXCLUDED.source,
			hit_count = catalog_spelling_cache.hit_count + 1,
			updated_at = NOW()
	`, norm, strings.TrimSpace(raw), res.CanonicalName, res.CanonicalNameBn,
		res.SuggestedShortName, strings.TrimSpace(vertical), res.IsTypo, res.Confidence,
		res.MasterProductID, res.Source).Error
}

func (s *Service) lookupExactMasterID(ctx context.Context, canonicalName string) *uuid.UUID {
	if s.db == nil || strings.TrimSpace(canonicalName) == "" {
		return nil
	}
	var id uuid.UUID
	if err := s.db.WithContext(ctx).Raw(
		`SELECT id FROM master_products WHERE LOWER(TRIM(name)) = LOWER(TRIM(?)) LIMIT 1`,
		canonicalName,
	).Scan(&id).Error; err == nil && id != uuid.Nil {
		return &id
	}
	return nil
}

// AIVerify verifies spelling on demand (with permanent DB cache short-circuit = 0 tokens on repeat).
func (s *Service) AIVerify(ctx context.Context, req AIVerifyRequest) (AIVerifyResult, error) {
	raw := strings.TrimSpace(req.Name)
	norm := NormalizeInput(raw)
	if norm == "" {
		return AIVerifyResult{}, fmt.Errorf("product name is required")
	}

	// Step 1: Permanent cache hit -> 0 AI tokens!
	if hit, ok := s.lookupCache(ctx, norm); ok {
		return AIVerifyResult{
			CanonicalName:      hit.CanonicalName,
			CanonicalNameBn:    hit.CanonicalNameBn,
			SuggestedShortName: hit.SuggestedShortName,
			IsTypo:             hit.IsTypo,
			Confidence:         hit.Confidence,
			MasterProductID:    hit.MasterProductID,
			Source:             hit.Source,
			Cached:             true,
			TokensUsed:         0,
		}, nil
	}

	// Step 1b: Exact match in master_products -> 0 AI tokens!
	cands := s.findMasterCandidates(ctx, raw, 3)
	if len(cands) > 0 && NormalizeInput(cands[0].Name) == norm {
		top := cands[0]
		id := top.ID
		res := AIVerifyResult{
			CanonicalName:      top.Name,
			CanonicalNameBn:    top.NameBn,
			SuggestedShortName: top.ShortName,
			IsTypo:             false,
			Confidence:         1.0,
			MasterProductID:    &id,
			Source:             "master_trgm",
			Cached:             true,
			TokensUsed:         0,
		}
		s.upsertSpellingCache(ctx, norm, raw, res, req.Vertical)
		return res, nil
	}

	// Step 2: Respect local_only Admin mode
	settings := s.GetSpellingSettings(ctx)
	if settings.AIMode == "local_only" || s.aiProvider == nil || !s.aiProvider.IsAvailable() {
		if len(cands) > 0 && cands[0].Similarity >= 0.45 {
			top := cands[0]
			id := top.ID
			return AIVerifyResult{
				CanonicalName:      top.Name,
				CanonicalNameBn:    top.NameBn,
				SuggestedShortName: top.ShortName,
				IsTypo:             true,
				Confidence:         top.Similarity,
				MasterProductID:    &id,
				Source:             "master_trgm",
				Cached:             false,
				TokensUsed:         0,
			}, nil
		}
		return AIVerifyResult{
			CanonicalName:      raw,
			SuggestedShortName: GenerateShortCode(raw),
			IsTypo:             false,
			Confidence:         0.8,
			Source:             "master_trgm",
			Cached:             false,
			TokensUsed:         0,
		}, nil
	}

	// Step 3: Optional fast SearXNG grounding (1200ms) + compact Gemini JSON call
	titles := fetchSearXNGTitles(ctx, raw+" "+strings.TrimSpace(req.Vertical))
	source := "ai_gemini"
	grounding := ""
	if len(titles) > 0 {
		source = "searxng_ai"
		grounding = "\nWeb grounding titles: " + strings.Join(titles, " | ")
	}

	sysPrompt := `You are a global e-commerce & restaurant catalog spelling standardizer (UK, South Asian, and international products/dishes).
Return ONLY valid JSON with keys: canonical_name, canonical_name_bn, suggested_short_name (2-6 uppercase ASCII chars), is_typo (boolean), confidence (0.0-1.0).
Fix spelling mistakes (e.g. "Chicken Karma" -> "Chicken Korma", "Paracetmol" -> "Paracetamol", "Biryany" -> "Biryani") while keeping intentional size/pack info intact.`

	userPrompt := fmt.Sprintf("Input: %q\nVertical: %s\nCategory: %s%s", raw, req.Vertical, req.CategoryName, grounding)
	aiCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()

	rawResp, err := s.aiProvider.GenerateContent(aiCtx, userPrompt, sysPrompt)
	if err != nil {
		return AIVerifyResult{
			CanonicalName:      raw,
			SuggestedShortName: GenerateShortCode(raw),
			IsTypo:             false,
			Confidence:         0.5,
			Source:             "fallback",
			Cached:             false,
			TokensUsed:         0,
		}, nil
	}

	var parsed aiSpellJSON
	if err := json.Unmarshal([]byte(extractJSONObject(rawResp)), &parsed); err != nil || strings.TrimSpace(parsed.CanonicalName) == "" {
		return AIVerifyResult{
			CanonicalName:      raw,
			SuggestedShortName: GenerateShortCode(raw),
			IsTypo:             false,
			Confidence:         0.5,
			Source:             "fallback",
			Cached:             false,
			TokensUsed:         1,
		}, nil
	}

	canonical := strings.TrimSpace(parsed.CanonicalName)
	shortCode := strings.TrimSpace(parsed.SuggestedShortName)
	if shortCode == "" {
		shortCode = GenerateShortCode(canonical)
	}
	conf := parsed.Confidence
	if conf <= 0 || conf > 1 {
		conf = 0.92
	}
	isTypo := parsed.IsTypo || (NormalizeInput(canonical) != norm)
	masterID := s.lookupExactMasterID(ctx, canonical)

	res := AIVerifyResult{
		CanonicalName:      canonical,
		CanonicalNameBn:    strings.TrimSpace(parsed.CanonicalNameBn),
		SuggestedShortName: shortCode,
		IsTypo:             isTypo,
		Confidence:         conf,
		MasterProductID:    masterID,
		Source:             source,
		Cached:             false,
		TokensUsed:         1,
	}
	s.upsertSpellingCache(ctx, norm, raw, res, req.Vertical)
	return res, nil
}
