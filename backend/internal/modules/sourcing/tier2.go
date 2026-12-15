package sourcing

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/settingscrypt"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type partnerSourceRow struct {
	ID                   uuid.UUID `gorm:"column:id"`
	Name                 string    `gorm:"column:name"`
	AdapterType          string    `gorm:"column:adapter_type"`
	BaseURL              string    `gorm:"column:base_url"`
	CredentialsEncrypted string    `gorm:"column:credentials_encrypted"`
	CountryCodesRaw      []byte    `gorm:"column:country_codes"`
	RateLimitRPM         int       `gorm:"column:rate_limit_rpm"`
}

func searchTier2PartnerAPIs(
	ctx context.Context,
	db *gorm.DB,
	rdb *redis.Client,
	query string,
	targetCountry string,
	targetCurrency string,
	settings *ResolvedSettings,
	rates FXRates,
) ([]SourcingCandidate, []FilteredCandidate) {
	if db == nil || strings.TrimSpace(query) == "" {
		return []SourcingCandidate{}, nil
	}

	var sources []partnerSourceRow
	if err := db.WithContext(ctx).Raw(`
		SELECT id, name, adapter_type, base_url, credentials_encrypted, country_codes, rate_limit_rpm
		FROM partner_api_sources
		WHERE deleted_at IS NULL AND is_enabled = true
		ORDER BY priority ASC, created_at DESC
		LIMIT 10
	`).Scan(&sources).Error; err != nil || len(sources) == 0 {
		return []SourcingCandidate{}, nil
	}

	accepted := make([]SourcingCandidate, 0)
	filtered := make([]FilteredCandidate, 0)
	client := &http.Client{Timeout: 10 * time.Second}

	for _, src := range sources {
		var codes []string
		_ = json.Unmarshal(src.CountryCodesRaw, &codes)
		if len(codes) > 0 && targetCountry != "" {
			matched := false
			for _, c := range codes {
				if strings.EqualFold(strings.TrimSpace(c), targetCountry) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}

		domain := NormalizeDomain(src.BaseURL)
		if ok, stage, reason := CheckDomainPolicy(src.BaseURL, settings.AllowedDomains, settings.BlockedDomains); !ok {
			filtered = append(filtered, FilteredCandidate{
				Tier:         2,
				Stage:        stage,
				SourceDomain: domain,
				SourceURL:    src.BaseURL,
				Title:        src.Name,
				Reason:       reason,
			})
			continue
		}

		// Per-source Redis RPM rate limit guard
		if rdb != nil && src.RateLimitRPM > 0 {
			rlKey := fmt.Sprintf("sourcing:partner_rpm:%s:%s", src.ID.String(), time.Now().UTC().Format("200601021504"))
			cnt, _ := rdb.Incr(ctx, rlKey).Result()
			if cnt == 1 {
				_ = rdb.Expire(ctx, rlKey, 65*time.Second).Err()
			}
			if int(cnt) > src.RateLimitRPM {
				filtered = append(filtered, FilteredCandidate{
					Tier:         2,
					Stage:        "partner_error",
					SourceDomain: domain,
					SourceURL:    src.BaseURL,
					Title:        src.Name,
					Reason:       fmt.Sprintf("Partner rate limit exceeded (%d RPM)", src.RateLimitRPM),
				})
				continue
			}
		}

		cred := strings.TrimSpace(settingscrypt.MustDecrypt(src.CredentialsEncrypted))
		reqURL := buildPartnerSearchURL(src.AdapterType, src.BaseURL, query, targetCountry, cred)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
		if err != nil {
			continue
		}
		req.Header.Set("Accept", "application/json")
		if cred != "" && src.AdapterType != "serpapi_shopping" && src.AdapterType != "serpapi_amazon" {
			if strings.HasPrefix(strings.ToLower(cred), "bearer ") || strings.HasPrefix(strings.ToLower(cred), "basic ") {
				req.Header.Set("Authorization", cred)
			} else {
				req.Header.Set("Authorization", "Bearer "+cred)
			}
		}

		resp, err := client.Do(req)
		if err != nil {
			filtered = append(filtered, FilteredCandidate{
				Tier:         2,
				Stage:        "partner_error",
				SourceDomain: domain,
				SourceURL:    reqURL,
				Title:        src.Name,
				Reason:       "Partner API unreachable: " + err.Error(),
			})
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
		resp.Body.Close()

		if resp.StatusCode >= 400 {
			filtered = append(filtered, FilteredCandidate{
				Tier:         2,
				Stage:        "partner_error",
				SourceDomain: domain,
				SourceURL:    reqURL,
				Title:        src.Name,
				Reason:       fmt.Sprintf("Partner API returned HTTP %d", resp.StatusCode),
			})
			continue
		}

		var parsed []SourcingCandidate
		switch src.AdapterType {
		case "serpapi_shopping":
			parsed = parseSerpApiShoppingItems(body, src, targetCountry, targetCurrency, settings, rates)
		case "serpapi_amazon":
			parsed = parseSerpApiAmazonItems(body, src, targetCountry, targetCurrency, settings, rates)
		default:
			parsed = parsePartnerJSONItems(body, src, domain, targetCurrency, settings, rates)
		}
		accepted = append(accepted, parsed...)
	}

	return accepted, filtered
}

func serpApiMarketForCountry(countryCode string) (gl string, amazonDomain string, defaultCur string) {
	switch strings.ToUpper(strings.TrimSpace(countryCode)) {
	case "GB", "UK":
		return "uk", "amazon.co.uk", "GBP"
	case "BD":
		return "bd", "amazon.com", "BDT"
	case "AE":
		return "ae", "amazon.ae", "AED"
	case "SA":
		return "sa", "amazon.sa", "SAR"
	case "DE", "FR", "EU":
		return "de", "amazon.de", "EUR"
	default:
		return "us", "amazon.com", "USD"
	}
}

func inferCurrencyFromPriceText(priceText, fallback string) string {
	t := strings.TrimSpace(priceText)
	switch {
	case strings.Contains(t, "£") || strings.Contains(strings.ToUpper(t), "GBP"):
		return "GBP"
	case strings.Contains(t, "৳") || strings.Contains(strings.ToUpper(t), "BDT") || strings.Contains(strings.ToUpper(t), "TK"):
		return "BDT"
	case strings.Contains(t, "€") || strings.Contains(strings.ToUpper(t), "EUR"):
		return "EUR"
	case strings.Contains(t, "$") || strings.Contains(strings.ToUpper(t), "USD"):
		return "USD"
	case strings.Contains(strings.ToUpper(t), "AED"):
		return "AED"
	case strings.Contains(strings.ToUpper(t), "SAR"):
		return "SAR"
	default:
		if fallback != "" {
			return strings.ToUpper(fallback)
		}
		return "USD"
	}
}

func buildPartnerSearchURL(adapterType, baseURL, query, targetCountry, apiKey string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	q := url.QueryEscape(strings.TrimSpace(query))
	switch adapterType {
	case "serpapi_shopping":
		if base == "" || base == "https://serpapi.com" {
			base = "https://serpapi.com/search.json"
		}
		gl, _, _ := serpApiMarketForCountry(targetCountry)
		params := url.Values{}
		params.Set("engine", "google_shopping")
		params.Set("q", strings.TrimSpace(query))
		params.Set("gl", gl)
		params.Set("hl", "en")
		if apiKey != "" {
			params.Set("api_key", apiKey)
		}
		return base + "?" + params.Encode()
	case "serpapi_amazon":
		if base == "" || base == "https://serpapi.com" {
			base = "https://serpapi.com/search.json"
		}
		_, amzDomain, _ := serpApiMarketForCountry(targetCountry)
		params := url.Values{}
		params.Set("engine", "amazon")
		params.Set("k", strings.TrimSpace(query))
		params.Set("amazon_domain", amzDomain)
		if apiKey != "" {
			params.Set("api_key", apiKey)
		}
		return base + "?" + params.Encode()
	case "shopify":
		return base + "/search/suggest.json?q=" + q + "&resources[type]=product&resources[limit]=5"
	case "woocommerce":
		return base + "/wp-json/wc/v3/products?search=" + q + "&per_page=5"
	default:
		if strings.Contains(base, "?") {
			return base + "&q=" + q
		}
		return base + "?q=" + q
	}
}

func parseSerpApiShoppingItems(
	body []byte,
	src partnerSourceRow,
	targetCountry string,
	targetCurrency string,
	settings *ResolvedSettings,
	rates FXRates,
) []SourcingCandidate {
	var resp struct {
		ShoppingResults []struct {
			Title          string   `json:"title"`
			Link           string   `json:"link"`
			ProductLink    string   `json:"product_link"`
			ProductID      string   `json:"product_id"`
			Source         string   `json:"source"`
			Price          string   `json:"price"`
			ExtractedPrice float64  `json:"extracted_price"`
			Thumbnail      string   `json:"thumbnail"`
			Delivery       string   `json:"delivery"`
			Rating         float64  `json:"rating"`
			Reviews        int      `json:"reviews"`
			Snippet        string   `json:"snippet"`
			Extensions     []string `json:"extensions"`
		} `json:"shopping_results"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.ShoppingResults) == 0 {
		return nil
	}
	_, _, marketCur := serpApiMarketForCountry(targetCountry)
	out := make([]SourcingCandidate, 0, 12)
	pid := src.ID
	for _, it := range resp.ShoppingResults {
		if len(out) >= 12 {
			break
		}
		title := strings.TrimSpace(it.Title)
		priceMajor := it.ExtractedPrice
		if priceMajor <= 0 {
			priceMajor = parsePositiveFloat(it.Price)
		}
		if title == "" || priceMajor <= 0 {
			continue
		}
		itemURL := strings.TrimSpace(it.Link)
		if itemURL == "" {
			itemURL = strings.TrimSpace(it.ProductLink)
		}
		dom := NormalizeDomain(itemURL)
		if dom == "" {
			dom = strings.ToLower(strings.TrimSpace(it.Source))
		}
		if itemURL != "" {
			if ok, _, _ := CheckDomainPolicy(itemURL, settings.AllowedDomains, settings.BlockedDomains); !ok {
				continue
			}
		}
		cur := inferCurrencyFromPriceText(it.Price, marketCur)
		rawMinor := int64(math.Round(priceMajor * 100))
		sourceName := strings.TrimSpace(it.Source)
		if sourceName == "" {
			sourceName = src.Name
		}
		thumb := strings.TrimSpace(it.Thumbnail)
		var imgURLs []string
		if thumb != "" {
			imgURLs = []string{thumb}
		}
		specs := make([]string, 0, len(it.Extensions))
		for _, ext := range it.Extensions {
			if clean := strings.TrimSpace(ext); clean != "" {
				specs = append(specs, clean)
			}
		}
		out = append(out, SourcingCandidate{
			Tier:            2,
			SourceName:      sourceName,
			SourceDomain:    dom,
			SourceURL:       itemURL,
			PartnerSourceID: &pid,
			ExternalID:      strings.TrimSpace(it.ProductID),
			Title:           title,
			ImageURL:        thumb,
			ImageURLs:       imgURLs,
			Description:     strings.TrimSpace(it.Snippet),
			Specs:           specs,
			Rating:          it.Rating,
			ReviewCount:     it.Reviews,
			InStock:         true,
			ConfidenceScore: 92,
			Pricing:         CalculatePricing(2, rawMinor, 0, cur, targetCurrency, settings, rates),
		})
	}
	return out
}

func parseSerpApiAmazonItems(
	body []byte,
	src partnerSourceRow,
	targetCountry string,
	targetCurrency string,
	settings *ResolvedSettings,
	rates FXRates,
) []SourcingCandidate {
	var resp struct {
		OrganicResults []struct {
			ASIN           string   `json:"asin"`
			Title          string   `json:"title"`
			Link           string   `json:"link"`
			LinkClean      string   `json:"link_clean"`
			Thumbnail      string   `json:"thumbnail"`
			Price          string   `json:"price"`
			ExtractedPrice float64  `json:"extracted_price"`
			Rating         float64  `json:"rating"`
			Reviews        int      `json:"reviews"`
			RatingsTotal   int      `json:"ratings_total"`
			Snippet        string   `json:"snippet"`
			Extensions     []string `json:"extensions"`
			Prices         []struct {
				Raw       string  `json:"raw"`
				Extracted float64 `json:"extracted"`
			} `json:"prices"`
		} `json:"organic_results"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.OrganicResults) == 0 {
		return nil
	}
	_, amzDomain, marketCur := serpApiMarketForCountry(targetCountry)
	if amzDomain == "amazon.com" {
		marketCur = "USD"
	}
	out := make([]SourcingCandidate, 0, 12)
	pid := src.ID
	for _, it := range resp.OrganicResults {
		if len(out) >= 12 {
			break
		}
		title := strings.TrimSpace(it.Title)
		priceMajor := it.ExtractedPrice
		priceRaw := it.Price
		if priceMajor <= 0 && len(it.Prices) > 0 {
			priceMajor = it.Prices[0].Extracted
			if priceRaw == "" {
				priceRaw = it.Prices[0].Raw
			}
		}
		if priceMajor <= 0 {
			priceMajor = parsePositiveFloat(priceRaw)
		}
		if title == "" || priceMajor <= 0 {
			continue
		}
		itemURL := strings.TrimSpace(it.LinkClean)
		if itemURL == "" {
			itemURL = strings.TrimSpace(it.Link)
		}
		cur := inferCurrencyFromPriceText(priceRaw, marketCur)
		rawMinor := int64(math.Round(priceMajor * 100))
		thumb := strings.TrimSpace(it.Thumbnail)
		var imgURLs []string
		if thumb != "" {
			imgURLs = []string{thumb}
		}
		reviewCnt := it.Reviews
		if reviewCnt <= 0 {
			reviewCnt = it.RatingsTotal
		}
		specs := make([]string, 0, len(it.Extensions))
		for _, ext := range it.Extensions {
			if clean := strings.TrimSpace(ext); clean != "" {
				specs = append(specs, clean)
			}
		}
		out = append(out, SourcingCandidate{
			Tier:            2,
			SourceName:      "Amazon (" + amzDomain + ")",
			SourceDomain:    amzDomain,
			SourceURL:       itemURL,
			PartnerSourceID: &pid,
			ExternalID:      strings.TrimSpace(it.ASIN),
			Title:           title,
			ImageURL:        thumb,
			ImageURLs:       imgURLs,
			Description:     strings.TrimSpace(it.Snippet),
			Specs:           specs,
			Rating:          it.Rating,
			ReviewCount:     reviewCnt,
			InStock:         true,
			ConfidenceScore: 94,
			Pricing:         CalculatePricing(2, rawMinor, 0, cur, targetCurrency, settings, rates),
		})
	}
	return out
}

func parsePartnerJSONItems(
	body []byte,
	src partnerSourceRow,
	domain string,
	targetCurrency string,
	settings *ResolvedSettings,
	rates FXRates,
) []SourcingCandidate {
	var rawList []map[string]any
	// Support array root or { items / products / data / resources.results.products }
	if err := json.Unmarshal(body, &rawList); err != nil {
		var obj map[string]any
		if err2 := json.Unmarshal(body, &obj); err2 != nil {
			return nil
		}
		for _, k := range []string{"items", "products", "data", "results"} {
			if arr, ok := obj[k].([]any); ok {
				for _, el := range arr {
					if m, ok := el.(map[string]any); ok {
						rawList = append(rawList, m)
					}
				}
				break
			}
		}
		if len(rawList) == 0 {
			if res, ok := obj["resources"].(map[string]any); ok {
				if results, ok := res["results"].(map[string]any); ok {
					if prods, ok := results["products"].([]any); ok {
						for _, el := range prods {
							if m, ok := el.(map[string]any); ok {
								rawList = append(rawList, m)
							}
						}
					}
				}
			}
		}
	}

	out := make([]SourcingCandidate, 0, len(rawList))
	pid := src.ID
	for i, item := range rawList {
		if i >= 5 {
			break
		}
		title := firstString(item, "title", "name")
		if title == "" {
			continue
		}
		priceMajor := firstFloat(item, "price", "sale_price", "regular_price", "amount")
		if priceMajor <= 0 {
			continue
		}
		cur := strings.ToUpper(firstString(item, "currency"))
		if cur == "" {
			cur = targetCurrency
		}
		itemURL := firstString(item, "url", "permalink", "product_url")
		if itemURL != "" && strings.HasPrefix(itemURL, "/") {
			itemURL = strings.TrimRight(src.BaseURL, "/") + itemURL
		}
		img := firstString(item, "image", "image_url", "featured_image")
		var imgURLs []string
		if img != "" {
			imgURLs = []string{img}
		}
		rawMinor := int64(math.Round(priceMajor * 100))

		out = append(out, SourcingCandidate{
			Tier:            2,
			SourceName:      src.Name,
			SourceDomain:    domain,
			SourceURL:       itemURL,
			PartnerSourceID: &pid,
			ExternalID:      firstString(item, "id", "sku"),
			Title:           title,
			Brand:           firstString(item, "brand", "vendor"),
			ImageURL:        img,
			ImageURLs:       imgURLs,
			Description:     stripHTMLTags(firstString(item, "description", "short_description", "body_html")),
			InStock:         true,
			ConfidenceScore: 90,
			Pricing:         CalculatePricing(2, rawMinor, 0, cur, targetCurrency, settings, rates),
		})
	}
	return out
}

func firstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			switch tv := v.(type) {
			case string:
				if strings.TrimSpace(tv) != "" {
					return strings.TrimSpace(tv)
				}
			case float64:
				return strconv.FormatInt(int64(tv), 10)
			}
		}
	}
	return ""
}

func firstFloat(m map[string]any, keys ...string) float64 {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			switch tv := v.(type) {
			case float64:
				if tv > 0 {
					return tv
				}
			case string:
				clean := strings.TrimSpace(strings.NewReplacer(",", "", "£", "", "$", "", "৳", "").Replace(tv))
				if f, err := strconv.ParseFloat(clean, 64); err == nil && f > 0 {
					return f
				}
			}
		}
	}
	return 0
}
