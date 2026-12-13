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
	client := &http.Client{Timeout: 6 * time.Second}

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

		reqURL := buildPartnerSearchURL(src.AdapterType, src.BaseURL, query)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
		if err != nil {
			continue
		}
		req.Header.Set("Accept", "application/json")
		if cred := strings.TrimSpace(settingscrypt.MustDecrypt(src.CredentialsEncrypted)); cred != "" {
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

		parsed := parsePartnerJSONItems(body, src, domain, targetCurrency, settings, rates)
		accepted = append(accepted, parsed...)
	}

	return accepted, filtered
}

func buildPartnerSearchURL(adapterType, baseURL, query string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	q := url.QueryEscape(strings.TrimSpace(query))
	switch adapterType {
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
