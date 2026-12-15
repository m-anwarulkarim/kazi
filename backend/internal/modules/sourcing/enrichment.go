package sourcing

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/redis/go-redis/v9"
)

const (
	candidateCacheTTL = 60 * time.Minute
	detailCacheTTL    = 60 * time.Minute
	maxGalleryImages  = 6
	maxSpecBullets    = 8
)

// EnrichedCandidateDetail holds the enriched gallery, description, and spec bullets
// cached in Redis under sourcing:detail:<key>.
type EnrichedCandidateDetail struct {
	CandidateKey   string    `json:"candidate_key"`
	Title          string    `json:"title"`
	Brand          string    `json:"brand,omitempty"`
	RawImageURLs   []string  `json:"raw_image_urls"`
	RawDescription string    `json:"raw_description,omitempty"`
	RawSpecs       []string  `json:"raw_specs,omitempty"`
	Rating         float64   `json:"rating,omitempty"`
	ReviewCount    int       `json:"review_count,omitempty"`
	InStock        bool      `json:"in_stock"`
	EnrichedAt     time.Time `json:"enriched_at"`
}

// AdminXRayDTO is strictly returned ONLY when an authenticated admin/super_admin requests view=admin.
type AdminXRayDTO struct {
	Tier           int             `json:"tier"`
	SourceName     string          `json:"source_name"`
	SourceDomain   string          `json:"source_domain"`
	SourceURL      string          `json:"source_url"`
	RawImageURLs   []string        `json:"raw_image_urls"`
	RawDescription string          `json:"raw_description,omitempty"`
	RawSpecs       []string        `json:"raw_specs,omitempty"`
	Pricing        *PriceBreakdown `json:"pricing,omitempty"`
}

// CandidateItemDetailsDTO is the response for GET /api/v1/sourcing/item-details.
type CandidateItemDetailsDTO struct {
	CandidateKey    string        `json:"candidate_key"`
	View            string        `json:"view"`
	Title           string        `json:"title"`
	Brand           string        `json:"brand,omitempty"`
	ImageURL        string        `json:"image_url,omitempty"`
	ImageURLs       []string      `json:"image_urls"`
	Description     string        `json:"description,omitempty"`
	Specs           []string      `json:"specs"`
	Rating          float64       `json:"rating,omitempty"`
	ReviewCount     int           `json:"review_count,omitempty"`
	InStock         bool          `json:"in_stock"`
	ConfidenceScore int           `json:"confidence_score"`
	OriginCountry   string        `json:"origin_country,omitempty"`
	DeliveryMethod  string        `json:"delivery_method,omitempty"`
	ETALabel        string        `json:"eta_label,omitempty"`
	Currency        string        `json:"currency,omitempty"`
	// Customer-view pricing fields
	ItemPriceMinor         int64   `json:"item_price_minor,omitempty"`
	DeliveryChargeMinor    int64   `json:"delivery_charge_minor,omitempty"`
	TotalPriceMinor        int64   `json:"total_price_minor,omitempty"`
	AdvanceMode            string  `json:"advance_mode,omitempty"`
	RequiresAdminQuote     bool    `json:"requires_admin_quote,omitempty"`
	GapSharingApplied      bool    `json:"gap_sharing_applied,omitempty"`
	GapDiscountMinor       int64   `json:"gap_discount_minor,omitempty"`
	AdvancePct             float64 `json:"advance_pct,omitempty"`
	AdvanceRequiredMinor   int64   `json:"advance_required_minor,omitempty"`
	BalanceOnDeliveryMinor int64   `json:"balance_on_delivery_minor,omitempty"`
	// Merchant-view pricing fields
	SourceCostMinor      int64 `json:"source_cost_minor,omitempty"`
	SuggestedPriceMinor  int64 `json:"suggested_price_minor,omitempty"`
	MaxAllowedPriceMinor int64 `json:"max_allowed_price_minor,omitempty"`
	// Admin-only X-Ray diagnostics (strictly nil for customer & merchant views)
	XRay *AdminXRayDTO `json:"xray,omitempty"`
}

// MakeCandidateKey deterministically hashes a candidate's source URL and title.
func MakeCandidateKey(sourceURL, title string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(sourceURL) + "|" + strings.TrimSpace(title)))
	return hex.EncodeToString(sum[:8])
}

func makeCandidateKey(sourceURL, title string) string {
	return MakeCandidateKey(sourceURL, title)
}

// CacheCandidate computes CandidateKey on item and persists the full SourcingCandidate in Redis (60m TTL).
func CacheCandidate(ctx context.Context, rdb *redis.Client, item *SourcingCandidate) string {
	if item == nil {
		return ""
	}
	key := strings.TrimSpace(item.CandidateKey)
	if key == "" {
		key = MakeCandidateKey(item.SourceURL, item.Title)
		item.CandidateKey = key
	}
	if len(item.ImageURLs) == 0 && strings.TrimSpace(item.ImageURL) != "" {
		item.ImageURLs = []string{strings.TrimSpace(item.ImageURL)}
	}
	if rdb != nil {
		if rawSnap, err := json.Marshal(item); err == nil {
			_ = rdb.Set(ctx, "sourcing:candidate:"+key, rawSnap, candidateCacheTTL).Err()
		}
	}
	return key
}

// CacheSearchCandidates sets CandidateKey on all candidates in a SearchResponse and caches them in Redis.
func (e *Engine) CacheSearchCandidates(ctx context.Context, res *SearchResponse) {
	if e == nil || res == nil {
		return
	}
	cacheSlice := func(items []SourcingCandidate) {
		for i := range items {
			CacheCandidate(ctx, e.rdb, &items[i])
		}
	}
	cacheSlice(res.Tier1Results)
	cacheSlice(res.Tier2Results)
	cacheSlice(res.Tier3Results)
	cacheSlice(res.Accepted)
}

func buildProxiedImageURLs(key string, count int) []string {
	if key == "" || count <= 0 {
		return []string{}
	}
	if count > maxGalleryImages {
		count = maxGalleryImages
	}
	escaped := url.QueryEscape(key)
	out := make([]string, 0, count)
	for i := 0; i < count; i++ {
		out = append(out, fmt.Sprintf("/api/v1/sourcing/image?key=%s&idx=%d", escaped, i))
	}
	return out
}

// parseImageProxyIdx parses and validates the idx query param for ProxyCandidateImage.
func parseImageProxyIdx(raw string) (int, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, true
	}
	idx, err := strconv.Atoi(s)
	if err != nil || idx < 0 || idx >= maxGalleryImages {
		return 0, false
	}
	return idx, true
}

// resolveCandidateImageURL selects the image URL at index idx, checking enriched detail first,
// then falling back to the base SourcingCandidate.
func resolveCandidateImageURL(detail *EnrichedCandidateDetail, cand *SourcingCandidate, idx int) (string, bool) {
	if idx < 0 || idx >= maxGalleryImages {
		return "", false
	}
	if detail != nil && len(detail.RawImageURLs) > 0 {
		if idx < len(detail.RawImageURLs) {
			if u := strings.TrimSpace(detail.RawImageURLs[idx]); u != "" {
				return u, true
			}
		}
		return "", false
	}
	if cand != nil {
		if len(cand.ImageURLs) > 0 {
			if idx < len(cand.ImageURLs) {
				if u := strings.TrimSpace(cand.ImageURLs[idx]); u != "" {
					return u, true
				}
			}
			return "", false
		}
		if idx == 0 {
			if u := strings.TrimSpace(cand.ImageURL); u != "" {
				return u, true
			}
		}
	}
	return "", false
}

// --- HTML & Image Extraction Helpers ---

var (
	reScriptStyle = regexp.MustCompile(`(?is)<(script|style|noscript)[^>]*>.*?</(script|style|noscript)>`)
	reHTMLTags    = regexp.MustCompile(`(?s)<[^>]*>`)
	reMultiSpace  = regexp.MustCompile(`\s+`)
	reListItem    = regexp.MustCompile(`(?is)<li[^>]*>(.*?)</li>`)
	reImgTag      = regexp.MustCompile(`(?is)<img\s+[^>]*>`)
	reImgSrcAttr  = regexp.MustCompile(`(?is)(?:data-src|data-zoom-image|data-large_image|src)=["']([^"']+)["']`)
)

func stripHTMLTags(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	s := reScriptStyle.ReplaceAllString(raw, " ")
	s = reHTMLTags.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	s = reMultiSpace.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func dedupeImageURLs(rawURLs []string, max int) []string {
	if max <= 0 {
		max = maxGalleryImages
	}
	seen := make(map[string]struct{}, len(rawURLs))
	out := make([]string, 0, max)
	for _, raw := range rawURLs {
		u := strings.TrimSpace(raw)
		if u == "" {
			continue
		}
		if strings.HasPrefix(u, "//") {
			u = "https:" + u
		}
		lower := strings.ToLower(u)
		if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
			continue
		}
		// Skip obvious icons, logos, tracking pixels, and SVGs
		if strings.HasSuffix(lower, ".svg") || strings.Contains(lower, ".svg?") ||
			strings.Contains(lower, "sprite") || strings.Contains(lower, "favicon") ||
			strings.Contains(lower, "1x1") || strings.Contains(lower, "pixel.gif") ||
			strings.Contains(lower, "spacer.gif") || strings.Contains(lower, "/logo") {
			continue
		}
		if _, dup := seen[u]; dup {
			continue
		}
		seen[u] = struct{}{}
		out = append(out, u)
		if len(out) >= max {
			break
		}
	}
	return out
}

func extractListSpecsFromHTML(rawHTML string, max int) []string {
	if strings.TrimSpace(rawHTML) == "" {
		return nil
	}
	if max <= 0 {
		max = maxSpecBullets
	}
	matches := reListItem.FindAllStringSubmatch(rawHTML, 60)
	seen := make(map[string]struct{})
	out := make([]string, 0, max)
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		txt := stripHTMLTags(m[1])
		if len(txt) < 6 || len(txt) > 180 {
			continue
		}
		lower := strings.ToLower(txt)
		if strings.Contains(lower, "cookie") || strings.Contains(lower, "sign in") ||
			strings.Contains(lower, "privacy policy") || strings.Contains(lower, "add to cart") ||
			strings.Contains(lower, "wishlist") || strings.Contains(lower, "return policy") {
			continue
		}
		if _, dup := seen[lower]; dup {
			continue
		}
		seen[lower] = struct{}{}
		out = append(out, txt)
		if len(out) >= max {
			break
		}
	}
	return out
}

func extractGalleryImagesFromHTML(rawHTML, pageURL string, max int) []string {
	if strings.TrimSpace(rawHTML) == "" {
		return nil
	}
	base, _ := url.Parse(strings.TrimSpace(pageURL))
	var candidates []string
	for _, tag := range reImgTag.FindAllString(rawHTML, 80) {
		for _, m := range reImgSrcAttr.FindAllStringSubmatch(tag, 3) {
			if len(m) < 2 {
				continue
			}
			src := strings.TrimSpace(m[1])
			if src == "" || strings.HasPrefix(src, "data:") {
				continue
			}
			if base != nil {
				if rel, err := url.Parse(src); err == nil {
					src = base.ResolveReference(rel).String()
				}
			}
			candidates = append(candidates, src)
		}
	}
	return dedupeImageURLs(candidates, max)
}

// --- Buyer Text & Spec Sanitization ---

var (
	reURLs             = regexp.MustCompile(`(?i)\b(?:https?://\S+|www\.\S+)`)
	reKnownSuppliers   = regexp.MustCompile(`(?i)\b(?:amazon(?:\.[a-z.]+)?|daraz(?:\.[a-z.]+)?|startech(?:\.[a-z.]+)?|star\s*tech|argos(?:\.[a-z.]+)?|ebay(?:\.[a-z.]+)?|walmart(?:\.[a-z.]+)?|aliexpress(?:\.[a-z.]+)?|alibaba(?:\.[a-z.]+)?|flipkart(?:\.[a-z.]+)?|pickaboo(?:\.[a-z.]+)?|chaldal(?:\.[a-z.]+)?|ryans(?:\.[a-z.]+)?|techland(?:\.[a-z.]+)?)\b`)
	reGenericDomains   = regexp.MustCompile(`(?i)\b[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.(?:com\.bd|co\.uk|com|net|org|shop|store)\b`)
	reSellerPhrases    = regexp.MustCompile(`(?i)\b(?:sold|fulfilled|shipped|dispatched|supplied)\s+by\s+[^.,;\n|]+`)
	reCurrencyPrefix   = regexp.MustCompile(`(?i)(?:£|\$|€|৳)\s*\d[\d,]*(?:\.\d{1,2})?`)
	reCurrencyCodePre  = regexp.MustCompile(`(?i)\b(?:BDT|USD|GBP|EUR|AED|SAR|TK\.?)\s*\d[\d,]*(?:\.\d{1,2})?\b`)
	reCurrencyCodePost = regexp.MustCompile(`(?i)\b\d[\d,]*(?:\.\d{1,2})?\s*(?:BDT|USD|GBP|EUR|AED|SAR|TK\.?|taka)\b`)
	reOrphanPunct      = regexp.MustCompile(`\s*([|•\-–—,:;])\s*([|•\-–—,:;]\s*)+`)
	reEmptyParens      = regexp.MustCompile(`\(\s*\)`)
)

// SanitizeTextForBuyer strips URLs, supplier domains/names, seller phrases, and raw currency prices
// so buyers never see upstream third-party store info or raw supplier pricing.
func SanitizeTextForBuyer(text string, sourceDomain string) string {
	s := strings.TrimSpace(text)
	if s == "" {
		return ""
	}
	s = reURLs.ReplaceAllString(s, " ")
	s = reSellerPhrases.ReplaceAllString(s, " ")
	s = reKnownSuppliers.ReplaceAllString(s, " ")

	dom := NormalizeDomain(sourceDomain)
	if dom != "" {
		domRe := regexp.MustCompile(`(?i)` + regexp.QuoteMeta(dom))
		s = domRe.ReplaceAllString(s, " ")
		if dot := strings.IndexByte(dom, '.'); dot >= 3 {
			root := dom[:dot]
			if len(root) >= 3 {
				rootRe := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(root) + `\b`)
				s = rootRe.ReplaceAllString(s, " ")
			}
		}
	}

	s = reGenericDomains.ReplaceAllString(s, " ")
	s = reCurrencyPrefix.ReplaceAllString(s, " ")
	s = reCurrencyCodePre.ReplaceAllString(s, " ")
	s = reCurrencyCodePost.ReplaceAllString(s, " ")
	s = reEmptyParens.ReplaceAllString(s, " ")
	s = reOrphanPunct.ReplaceAllString(s, " ")
	s = reMultiSpace.ReplaceAllString(s, " ")
	s = strings.Trim(s, " \t\r\n|•-–—,:;")
	if len(s) > 1200 {
		s = strings.TrimSpace(s[:1200]) + "..."
	}
	return s
}

// SanitizeSpecsForBuyer sanitizes each spec bullet, drops empty/too-short items, deduplicates, and caps at 8.
func SanitizeSpecsForBuyer(specs []string, sourceDomain string) []string {
	if len(specs) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(specs))
	out := make([]string, 0, maxSpecBullets)
	for _, sp := range specs {
		clean := SanitizeTextForBuyer(sp, sourceDomain)
		if len(clean) < 3 {
			continue
		}
		key := strings.ToLower(clean)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, clean)
		if len(out) >= maxSpecBullets {
			break
		}
	}
	return out
}

// --- On-Demand Enricher ---

func (h *Handler) fetchLightweightHTML(ctx context.Context, rawURL string) string {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return ""
	}
	if isPrivateOrLoopbackHost(parsed.Hostname()) {
		return ""
	}
	fetchCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(fetchCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	client := &http.Client{Timeout: 4 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if ct != "" && !strings.Contains(ct, "text/html") && !strings.Contains(ct, "application/xhtml") {
		return ""
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1536*1024))
	if err != nil {
		return ""
	}
	return string(body)
}

func (h *Handler) loadOrEnrichCandidateDetail(ctx context.Context, key string, cand *SourcingCandidate) *EnrichedCandidateDetail {
	// 1. Try Redis cache first
	if h.engine != nil && h.engine.rdb != nil {
		if raw, err := h.engine.rdb.Get(ctx, "sourcing:detail:"+key).Bytes(); err == nil && len(raw) > 0 {
			var cached EnrichedCandidateDetail
			if err := json.Unmarshal(raw, &cached); err == nil && cached.CandidateKey != "" {
				return &cached
			}
		}
	}

	// 2. Seed from existing candidate fields
	detail := &EnrichedCandidateDetail{
		CandidateKey:   key,
		Title:          strings.TrimSpace(cand.Title),
		Brand:          strings.TrimSpace(cand.Brand),
		RawImageURLs:   dedupeImageURLs(append([]string{cand.ImageURL}, cand.ImageURLs...), maxGalleryImages),
		RawDescription: strings.TrimSpace(cand.Description),
		RawSpecs:       append([]string(nil), cand.Specs...),
		Rating:         cand.Rating,
		ReviewCount:    cand.ReviewCount,
		InStock:        cand.InStock,
		EnrichedAt:     time.Now().UTC(),
	}

	// 3. On-demand enrichment if we have a source URL and want richer gallery/description/specs
	needsMore := len(detail.RawImageURLs) < 3 || len(detail.RawDescription) < 60 || len(detail.RawSpecs) < 2
	if needsMore && strings.TrimSpace(cand.SourceURL) != "" {
		enrichCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()

		var structured *structuredProductData
		var rawHTML string

		// Fast path: Shopify JSON
		structured = tryShopifyProductJSON(enrichCtx, cand.SourceURL)

		// Lightweight HTTP fetch
		if structured == nil {
			rawHTML = h.fetchLightweightHTML(enrichCtx, cand.SourceURL)
			if rawHTML != "" {
				structured = extractStructuredProduct(rawHTML)
			}
		}

		// Fallback to Crawl4AI if lightweight fetch yielded nothing and Crawl4AI is configured
		if structured == nil && rawHTML == "" {
			crawlBase := strings.TrimRight(strings.TrimSpace(os.Getenv("CRAWL4AI_URL")), "/")
			if crawlBase != "" {
				crawlToken := strings.TrimSpace(os.Getenv("CRAWL4AI_API_TOKEN"))
				_, crawledHTML, crawledImg, blocked := crawlSingleURL(enrichCtx, crawlBase, crawlToken, cand.SourceURL)
				if blocked == "" {
					rawHTML = crawledHTML
					if rawHTML != "" {
						structured = extractStructuredProduct(rawHTML)
					}
					if crawledImg != "" {
						detail.RawImageURLs = dedupeImageURLs(append(detail.RawImageURLs, crawledImg), maxGalleryImages)
					}
				}
			}
		}

		// Merge structured data
		if structured != nil {
			if len(structured.Title) > len(detail.Title) && len(structured.Title) <= 240 {
				detail.Title = structured.Title
			}
			if detail.Brand == "" && structured.Brand != "" {
				detail.Brand = structured.Brand
			}
			if len(structured.ImageURLs) > 0 {
				detail.RawImageURLs = dedupeImageURLs(append(detail.RawImageURLs, structured.ImageURLs...), maxGalleryImages)
			} else if structured.ImageURL != "" {
				detail.RawImageURLs = dedupeImageURLs(append(detail.RawImageURLs, structured.ImageURL), maxGalleryImages)
			}
			if len(structured.Description) > len(detail.RawDescription) {
				detail.RawDescription = structured.Description
			}
			if len(structured.Specs) > 0 {
				detail.RawSpecs = append(detail.RawSpecs, structured.Specs...)
			}
			if detail.Rating <= 0 && structured.Rating > 0 {
				detail.Rating = structured.Rating
			}
			if detail.ReviewCount <= 0 && structured.ReviewCount > 0 {
				detail.ReviewCount = structured.ReviewCount
			}
		}

		// Supplement gallery & specs from raw HTML if still sparse
		if rawHTML != "" {
			if len(detail.RawImageURLs) < maxGalleryImages {
				htmlImgs := extractGalleryImagesFromHTML(rawHTML, cand.SourceURL, maxGalleryImages)
				detail.RawImageURLs = dedupeImageURLs(append(detail.RawImageURLs, htmlImgs...), maxGalleryImages)
			}
			if len(detail.RawSpecs) < maxSpecBullets {
				htmlSpecs := extractListSpecsFromHTML(rawHTML, maxSpecBullets)
				detail.RawSpecs = append(detail.RawSpecs, htmlSpecs...)
			}
		}
	}

	if detail.RawImageURLs == nil {
		detail.RawImageURLs = []string{}
	}
	if len(detail.RawSpecs) > maxSpecBullets {
		detail.RawSpecs = detail.RawSpecs[:maxSpecBullets]
	}

	// 4. Cache enriched detail in Redis (60m TTL)
	if h.engine != nil && h.engine.rdb != nil {
		if raw, err := json.Marshal(detail); err == nil {
			_ = h.engine.rdb.Set(ctx, "sourcing:detail:"+key, raw, detailCacheTTL).Err()
		}
	}
	return detail
}

// GetCandidateItemDetails serves GET /api/v1/sourcing/item-details?key=<key>&view=customer|merchant|admin.
// Strictly enforces JWT role checks before returning admin X-Ray diagnostics.
func (h *Handler) GetCandidateItemDetails(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil || h.engine.rdb == nil {
		response.Error(w, http.StatusServiceUnavailable, "Sourcing engine unavailable")
		return
	}
	key := strings.TrimSpace(r.URL.Query().Get("key"))
	if key == "" || len(key) > 64 {
		response.Error(w, http.StatusBadRequest, "Valid candidate key is required")
		return
	}

	// STRICT SERVER-SIDE ROLE CHECK
	callerRole := strings.ToLower(strings.TrimSpace(middleware.GetUserRole(r)))
	isAdmin := callerRole == "admin" || callerRole == "super_admin"
	requestedView := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("view")))
	effectiveView := requestedView
	switch requestedView {
	case "admin":
		if !isAdmin {
			if callerRole == "merchant" {
				effectiveView = "merchant"
			} else {
				effectiveView = "customer"
			}
		}
	case "merchant":
		if callerRole != "merchant" && !isAdmin {
			effectiveView = "customer"
		}
	case "customer":
		effectiveView = "customer"
	default:
		effectiveView = "customer"
	}

	rawCand, err := h.engine.rdb.Get(r.Context(), "sourcing:candidate:"+key).Bytes()
	if err != nil || len(rawCand) == 0 {
		response.Error(w, http.StatusGone, "This sourcing item has expired. Please search again.")
		return
	}
	var cand SourcingCandidate
	if err := json.Unmarshal(rawCand, &cand); err != nil || cand.Title == "" {
		response.Error(w, http.StatusNotFound, "Sourcing item not found")
		return
	}

	detail := h.loadOrEnrichCandidateDetail(r.Context(), key, &cand)

	proxiedURLs := buildProxiedImageURLs(key, len(detail.RawImageURLs))
	primaryProxied := ""
	if len(proxiedURLs) > 0 {
		primaryProxied = proxiedURLs[0]
	}

	sanitizedDesc := SanitizeTextForBuyer(detail.RawDescription, cand.SourceDomain)
	sanitizedSpecs := SanitizeSpecsForBuyer(detail.RawSpecs, cand.SourceDomain)
	cleanTitle := SanitizeTextForBuyer(detail.Title, cand.SourceDomain)
	if cleanTitle == "" {
		cleanTitle = cand.Title
	}

	dto := CandidateItemDetailsDTO{
		CandidateKey:    key,
		View:            effectiveView,
		Title:           cleanTitle,
		Brand:           detail.Brand,
		ImageURL:        primaryProxied,
		ImageURLs:       proxiedURLs,
		Description:     sanitizedDesc,
		Specs:           sanitizedSpecs,
		Rating:          detail.Rating,
		ReviewCount:     detail.ReviewCount,
		InStock:         detail.InStock,
		ConfidenceScore: cand.ConfidenceScore,
		OriginCountry:   cand.OriginCountry,
		DeliveryMethod:  cand.DeliveryMethod,
		ETALabel:        cand.ETALabel,
	}

	if cand.Pricing != nil {
		dto.Currency = cand.Pricing.TargetCurrency
		switch effectiveView {
		case "customer":
			dto.ItemPriceMinor = cand.Pricing.ItemPriceMinor
			dto.DeliveryChargeMinor = cand.Pricing.DeliveryChargeMinor
			dto.TotalPriceMinor = cand.Pricing.TotalPriceMinor
			dto.AdvanceMode = cand.Pricing.AdvanceMode
			dto.RequiresAdminQuote = cand.Pricing.RequiresAdminQuote
			dto.GapSharingApplied = cand.Pricing.GapSharingApplied
			dto.GapDiscountMinor = cand.Pricing.GapDiscountMinor
			dto.AdvancePct = cand.Pricing.AdvancePct
			dto.AdvanceRequiredMinor = cand.Pricing.AdvanceRequiredMinor
			dto.BalanceOnDeliveryMinor = cand.Pricing.BalanceOnDeliveryMinor
		case "merchant":
			maxMarkup := 30.0
			if h.engine.db != nil {
				if uid := middleware.GetUserID(r); uid != uuid.Nil {
					if m, merr := h.resolveMerchantForActor(r.Context(), uid); merr == nil {
						if st, _ := ResolveEffectiveSettings(r.Context(), h.engine.db, &m.ID, m.ZoneID, m.CountryID); st != nil && st.MerchantMaxMarkupPct >= 0 {
							maxMarkup = st.MerchantMaxMarkupPct
						}
					}
				}
			}
			suggestedMarkup := math.Min(maxMarkup, 15.0)
			srcCost := cand.Pricing.SourceCostMinor
			dto.SourceCostMinor = srcCost
			dto.DeliveryChargeMinor = cand.Pricing.DeliveryChargeMinor
			dto.SuggestedPriceMinor = int64(math.Round(float64(srcCost) * (1.0 + suggestedMarkup/100.0)))
			dto.MaxAllowedPriceMinor = int64(math.Round(float64(srcCost) * (1.0 + maxMarkup/100.0)))
		case "admin":
			dto.ItemPriceMinor = cand.Pricing.ItemPriceMinor
			dto.DeliveryChargeMinor = cand.Pricing.DeliveryChargeMinor
			dto.TotalPriceMinor = cand.Pricing.TotalPriceMinor
			dto.AdvanceMode = cand.Pricing.AdvanceMode
			dto.RequiresAdminQuote = cand.Pricing.RequiresAdminQuote
			dto.GapSharingApplied = cand.Pricing.GapSharingApplied
			dto.GapDiscountMinor = cand.Pricing.GapDiscountMinor
			dto.AdvancePct = cand.Pricing.AdvancePct
			dto.AdvanceRequiredMinor = cand.Pricing.AdvanceRequiredMinor
			dto.BalanceOnDeliveryMinor = cand.Pricing.BalanceOnDeliveryMinor
			dto.SourceCostMinor = cand.Pricing.SourceCostMinor
		}
	}

	// Strictly attach X-Ray ONLY for verified admin/super_admin with view=admin
	if effectiveView == "admin" && isAdmin {
		dto.Title = detail.Title
		dto.XRay = &AdminXRayDTO{
			Tier:           cand.Tier,
			SourceName:     cand.SourceName,
			SourceDomain:   cand.SourceDomain,
			SourceURL:      cand.SourceURL,
			RawImageURLs:   detail.RawImageURLs,
			RawDescription: detail.RawDescription,
			RawSpecs:       detail.RawSpecs,
			Pricing:        cand.Pricing,
		}
	}

	response.Success(w, http.StatusOK, "Sourcing item details loaded", dto)
}
