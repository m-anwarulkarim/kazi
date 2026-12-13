package sourcing

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	aicore "github.com/kazi/delivery-platform/internal/ai"
	"gorm.io/gorm"
)

type searxSearchResponse struct {
	Results []struct {
		URL     string `json:"url"`
		Title   string `json:"title"`
		Content string `json:"content"`
		ImgSrc  string `json:"img_src"`
	} `json:"results"`
}

type crawl4AIResponse struct {
	Success bool `json:"success"`
	Results []struct {
		URL      string `json:"url"`
		Success  bool   `json:"success"`
		Markdown any    `json:"markdown"`
		Metadata struct {
			Title string `json:"title"`
		} `json:"metadata"`
		Media struct {
			Images []struct {
				Src string `json:"src"`
			} `json:"images"`
		} `json:"media"`
	} `json:"results"`
	Markdown any `json:"markdown"`
}

func extractMarkdownText(m any) string {
	switch v := m.(type) {
	case string:
		return v
	case map[string]any:
		if raw, ok := v["raw_markdown"].(string); ok && strings.TrimSpace(raw) != "" {
			return raw
		}
		if fit, ok := v["fit_markdown"].(string); ok && strings.TrimSpace(fit) != "" {
			return fit
		}
	}
	return ""
}

func searchTier3Web(
	ctx context.Context,
	db *gorm.DB,
	provider aicore.AIProvider,
	normQuery normalizedQueryResult,
	targetCountry string,
	targetCurrency string,
	settings *ResolvedSettings,
	rates FXRates,
	searxBaseURL string,
	crawlBaseURL string,
	crawlToken string,
) ([]SourcingCandidate, []FilteredCandidate) {
	if strings.TrimSpace(searxBaseURL) == "" {
		searxBaseURL = strings.TrimRight(strings.TrimSpace(os.Getenv("SEARXNG_URL")), "/")
		if searxBaseURL == "" {
			searxBaseURL = "http://searxng:8080"
		}
	}
	if strings.TrimSpace(crawlBaseURL) == "" {
		crawlBaseURL = strings.TrimRight(strings.TrimSpace(os.Getenv("CRAWL4AI_URL")), "/")
		if crawlBaseURL == "" {
			crawlBaseURL = "http://crawl4ai:11235"
		}
	}
	if strings.TrimSpace(crawlToken) == "" {
		crawlToken = strings.TrimSpace(os.Getenv("CRAWL4AI_API_TOKEN"))
	}

	// Build shopping-oriented query for SearXNG
	qText := normQuery.NormalizedQuery + " price buy"
	if targetCountry == "BD" {
		qText += " Bangladesh"
	} else if targetCountry == "GB" {
		qText += " UK"
	}

	searchURL := fmt.Sprintf("%s/search?q=%s&format=json&language=en", strings.TrimRight(searxBaseURL, "/"), url.QueryEscape(qText))
	httpClient := &http.Client{Timeout: 8 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, searchURL, nil)
	if err != nil {
		return []SourcingCandidate{}, []FilteredCandidate{{
			Tier: 3, Stage: "crawl_error", SourceDomain: "searxng", Reason: err.Error(),
		}}
	}
	req.Header.Set("Accept", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return []SourcingCandidate{}, []FilteredCandidate{{
			Tier: 3, Stage: "crawl_error", SourceDomain: "searxng", SourceURL: searchURL, Reason: "SearXNG unreachable: " + err.Error(),
		}}
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	resp.Body.Close()

	if resp.StatusCode >= 400 {
		return []SourcingCandidate{}, []FilteredCandidate{{
			Tier: 3, Stage: "crawl_error", SourceDomain: "searxng", SourceURL: searchURL, Reason: fmt.Sprintf("SearXNG HTTP %d", resp.StatusCode),
		}}
	}

	var sx searxSearchResponse
	if err := json.Unmarshal(body, &sx); err != nil {
		return []SourcingCandidate{}, []FilteredCandidate{{
			Tier: 3, Stage: "crawl_error", SourceDomain: "searxng", Reason: "Invalid SearXNG JSON response",
		}}
	}

	type crawlTarget struct {
		URL     string
		Domain  string
		Title   string
		Snippet string
		ImgSrc  string
	}

	filtered := make([]FilteredCandidate, 0)
	targets := make([]crawlTarget, 0, 3)
	seenDomains := make(map[string]struct{})

	for _, r := range sx.Results {
		if strings.TrimSpace(r.URL) == "" {
			continue
		}
		dom := NormalizeDomain(r.URL)
		if ok, stage, reason := CheckDomainPolicy(r.URL, settings.AllowedDomains, settings.BlockedDomains); !ok {
			filtered = append(filtered, FilteredCandidate{
				Tier:         3,
				Stage:        stage,
				SourceDomain: dom,
				SourceURL:    r.URL,
				Title:        r.Title,
				Reason:       reason,
			})
			continue
		}
		if _, dup := seenDomains[dom]; dup {
			continue
		}
		seenDomains[dom] = struct{}{}
		targets = append(targets, crawlTarget{
			URL:     r.URL,
			Domain:  dom,
			Title:   strings.TrimSpace(r.Title),
			Snippet: strings.TrimSpace(r.Content),
			ImgSrc:  strings.TrimSpace(r.ImgSrc),
		})
		if len(targets) >= 3 {
			break
		}
	}

	if len(targets) == 0 {
		return []SourcingCandidate{}, filtered
	}

	var mu sync.Mutex
	accepted := make([]SourcingCandidate, 0, len(targets))
	var wg sync.WaitGroup

	for _, t := range targets {
		wg.Add(1)
		go func(tgt crawlTarget) {
			defer wg.Done()
			md, crawledImg := crawlSingleURL(ctx, crawlBaseURL, crawlToken, tgt.URL)
			contentForAI := md
			if strings.TrimSpace(contentForAI) == "" {
				contentForAI = tgt.Snippet
			}

			guard := RunAIMatchGuard(ctx, provider, normQuery, tgt.URL, tgt.Title, contentForAI, targetCurrency)
			if !guard.IsExactMatch {
				mu.Lock()
				filtered = append(filtered, FilteredCandidate{
					Tier:         3,
					Stage:        "ai_match_guard",
					SourceDomain: tgt.Domain,
					SourceURL:    tgt.URL,
					Title:        tgt.Title,
					Reason:       guard.RejectionReason,
				})
				mu.Unlock()
				return
			}

			rawPriceMinor := int64(math.Round(guard.PriceMajor * 100))
			rawShipMinor := int64(math.Round(math.Max(0, guard.ShippingCostMajor) * 100))
			img := strings.TrimSpace(guard.ImageURL)
			if img == "" {
				img = crawledImg
			}
			if img == "" {
				img = tgt.ImgSrc
			}

			cand := SourcingCandidate{
				Tier:            3,
				SourceName:      tgt.Domain,
				SourceDomain:    tgt.Domain,
				SourceURL:       tgt.URL,
				Title:           guard.Title,
				Brand:           guard.Brand,
				ImageURL:        img,
				InStock:         guard.InStock,
				ConfidenceScore: guard.ConfidenceScore,
				Pricing:         CalculatePricing(3, rawPriceMinor, rawShipMinor, guard.Currency, targetCurrency, settings, rates),
			}

			upsertExternalProductCache(ctx, db, cand, rawPriceMinor, guard.Currency)

			mu.Lock()
			accepted = append(accepted, cand)
			mu.Unlock()
		}(t)
	}
	wg.Wait()

	return accepted, filtered
}

func crawlSingleURL(ctx context.Context, crawlBaseURL, crawlToken, targetURL string) (markdown string, imageURL string) {
	crawlCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	payload, _ := json.Marshal(map[string]any{
		"urls": []string{targetURL},
	})
	req, err := http.NewRequestWithContext(crawlCtx, http.MethodPost, strings.TrimRight(crawlBaseURL, "/")+"/crawl", bytes.NewReader(payload))
	if err != nil {
		return "", ""
	}
	req.Header.Set("Content-Type", "application/json")
	if crawlToken != "" {
		req.Header.Set("Authorization", "Bearer "+crawlToken)
	}

	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", ""
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", ""
	}

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	var cr crawl4AIResponse
	if err := json.Unmarshal(body, &cr); err != nil {
		return "", ""
	}
	if len(cr.Results) > 0 {
		md := extractMarkdownText(cr.Results[0].Markdown)
		img := ""
		for _, im := range cr.Results[0].Media.Images {
			if strings.HasPrefix(im.Src, "http") {
				img = im.Src
				break
			}
		}
		return md, img
	}
	return extractMarkdownText(cr.Markdown), ""
}

func upsertExternalProductCache(ctx context.Context, db *gorm.DB, c SourcingCandidate, rawPriceMinor int64, rawCurrency string) {
	if db == nil || strings.TrimSpace(c.SourceURL) == "" {
		return
	}
	imgs := []string{}
	if strings.TrimSpace(c.ImageURL) != "" {
		imgs = append(imgs, c.ImageURL)
	}
	imgsJSON, _ := json.Marshal(imgs)
	avail := "out_of_stock"
	if c.InStock {
		avail = "in_stock"
	}
	_ = db.WithContext(ctx).Exec(`
		INSERT INTO external_product_cache (
			source_tier, partner_source_id, source_domain, source_url,
			title, brand, images, raw_price_minor, currency, availability,
			fetched_at, expires_at, created_at, updated_at
		) VALUES (
			?, ?, ?, ?,
			?, ?, ?::jsonb, ?, ?, ?,
			now(), now() + interval '12 hours', now(), now()
		)
		ON CONFLICT (source_url) DO UPDATE SET
			title = EXCLUDED.title,
			brand = EXCLUDED.brand,
			images = EXCLUDED.images,
			raw_price_minor = EXCLUDED.raw_price_minor,
			currency = EXCLUDED.currency,
			availability = EXCLUDED.availability,
			fetched_at = now(),
			expires_at = now() + interval '12 hours',
			updated_at = now()
	`, c.Tier, c.PartnerSourceID, c.SourceDomain, c.SourceURL, c.Title, c.Brand, string(imgsJSON), rawPriceMinor, rawCurrency, avail).Error
}
