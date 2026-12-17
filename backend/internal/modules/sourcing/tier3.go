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
	"regexp"
	"strconv"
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
		URL          string `json:"url"`
		Success      bool   `json:"success"`
		StatusCode   int    `json:"status_code"`
		ErrorMessage string `json:"error_message"`
		HTML         string `json:"html"`
		CleanedHTML  string `json:"cleaned_html"`
		Markdown     any    `json:"markdown"`
		Metadata     struct {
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

type structuredProductData struct {
	Title       string
	Brand       string
	Price       float64
	Currency    string
	ImageURL    string
	ImageURLs   []string
	Description string
	Specs       []string
	Rating      float64
	ReviewCount int
	InStock     bool
	Source      string // "json_ld" | "open_graph" | "shopify_json"
}

var (
	reJSONLDScript   = regexp.MustCompile(`(?is)<script[^>]*type=["']application/ld\+json["'][^>]*>(.*?)</script>`)
	reMetaTag        = regexp.MustCompile(`(?is)<meta\s+[^>]*>`)
	reMetaProp       = regexp.MustCompile(`(?is)(?:property|name)=["']([^"']+)["']`)
	reMetaContent    = regexp.MustCompile(`(?is)content=["']([^"']+)["']`)
	reShopifyProduct = regexp.MustCompile(`^/products/([a-zA-Z0-9_-]+)`)
)

// extractMarkdownText prefers fit_markdown (boilerplate-stripped) over raw_markdown.
func extractMarkdownText(m any) string {
	switch v := m.(type) {
	case string:
		return v
	case map[string]any:
		if fit, ok := v["fit_markdown"].(string); ok && strings.TrimSpace(fit) != "" {
			return fit
		}
		if raw, ok := v["raw_markdown"].(string); ok && strings.TrimSpace(raw) != "" {
			return raw
		}
	}
	return ""
}

// isNonProductURL filters out search-result pages, social/forum/wiki hosts, and generic category listings.
func isNonProductURL(rawURL string) (bool, string) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host == "" {
		return true, "Malformed URL"
	}
	host := strings.ToLower(strings.TrimPrefix(u.Hostname(), "www."))
	blockedHosts := []string{
		"wikipedia.org", "reddit.com", "youtube.com", "youtu.be",
		"quora.com", "facebook.com", "instagram.com", "tiktok.com",
		"pinterest.com", "pinterest.co.uk", "twitter.com", "x.com",
		"linkedin.com", "trustpilot.com",
	}
	for _, bh := range blockedHosts {
		if host == bh || strings.HasSuffix(host, "."+bh) {
			return true, "Non-shopping site (" + bh + ")"
		}
	}
	pathLower := strings.ToLower(u.Path)
	queryLower := strings.ToLower(u.RawQuery)
	if strings.HasPrefix(pathLower, "/s") && (strings.Contains(queryLower, "k=") || pathLower == "/s") {
		return true, "Search listing page (/s?k=)"
	}
	if strings.Contains(pathLower, "/search") || strings.Contains(pathLower, "/s?") {
		return true, "Search listing page"
	}
	if strings.Contains(pathLower, "/collections/") && !strings.Contains(pathLower, "/products/") {
		return true, "Collection listing page (not a product detail page)"
	}
	categoryPathSegments := []string{
		"/category/", "/categories/", "/product-category/", "/catalog/",
		"/tag/", "/tags/", "/brand/", "/brands/", "/gp/browse",
	}
	for _, seg := range categoryPathSegments {
		if strings.Contains(pathLower, seg) {
			return true, "Category/listing URL (" + strings.Trim(seg, "/") + ")"
		}
	}
	return false, ""
}

var (
	reCategoryTitleYear   = regexp.MustCompile(`(?i)\bprice in (bangladesh|bd|uk|india)\s+20\d{2}\b`)
	reCategoryBuyOnline   = regexp.MustCompile(`(?i)\bbuy\b.{1,60}\bonline\b.*(best price|bangladesh|bd|uk)`)
	reCategoryStartsFrom  = regexp.MustCompile(`(?i)\b(starts?|starting)\s+from\s+(bdt|tk\.?|৳|£|\$|usd|gbp)\s*[\d,]+`)
	reCategoryPriceRange  = regexp.MustCompile(`(?i)\bprice\s+(may\s+)?go\s+up\s+to\s+(bdt|tk\.?|৳|£|\$|usd|gbp)\s*[\d,]+`)
)

// isCategoryListingTitle detects SEO titles used by category/catalog listing pages
// rather than individual product detail pages.
func isCategoryListingTitle(title string) (bool, string) {
	t := strings.TrimSpace(title)
	if t == "" {
		return false, ""
	}
	if reCategoryTitleYear.MatchString(t) {
		return true, "Category listing title (Price in ... year)"
	}
	if reCategoryBuyOnline.MatchString(t) {
		return true, "Category listing title (Buy ... Online at Best Price)"
	}
	tl := strings.ToLower(t)
	if strings.HasPrefix(tl, "buy ") && strings.Contains(tl, " online") {
		return true, "Category listing title (Buy ... Online)"
	}
	if strings.HasPrefix(tl, "shop ") && strings.Contains(tl, " online") {
		return true, "Category listing title (Shop ... Online)"
	}
	return false, ""
}

// isCategoryListingContent detects multi-product category/grid pages from crawled markdown
// (e.g. "starts from BDT 3,000 ... up to BDT 25,000" or repeated Buy Now / Add to Compare cards).
func isCategoryListingContent(markdown string) (bool, string) {
	if strings.TrimSpace(markdown) == "" {
		return false, ""
	}
	if reCategoryStartsFrom.MatchString(markdown) || reCategoryPriceRange.MatchString(markdown) {
		return true, "Category listing page (contains price range / 'starts from' intro)"
	}
	lower := strings.ToLower(markdown)
	if strings.Count(lower, "add to compare") >= 3 {
		return true, "Category listing page (multiple product cards with Add to Compare)"
	}
	if strings.Count(lower, "buy now") >= 4 {
		return true, "Category listing page (multiple Buy Now product cards)"
	}
	if strings.Count(lower, "add to cart") >= 5 && (strings.Contains(lower, "sort by") || strings.Contains(lower, "price range")) {
		return true, "Category listing page (product grid with sort/filter controls)"
	}
	return false, ""
}

func parsePositiveFloat(val any) float64 {
	switch v := val.(type) {
	case float64:
		if v > 0 && !math.IsNaN(v) {
			return v
		}
	case int:
		if v > 0 {
			return float64(v)
		}
	case string:
		cleaned := strings.TrimSpace(v)
		cleaned = strings.TrimLeft(cleaned, "£$€৳")
		cleaned = strings.ReplaceAll(cleaned, ",", "")
		if f, err := strconv.ParseFloat(strings.TrimSpace(cleaned), 64); err == nil && f > 0 {
			return f
		}
	}
	return 0
}

func extractProductFromJSONLDObject(obj map[string]any) *structuredProductData {
	if obj == nil {
		return nil
	}
	// Handle @graph arrays
	if graph, ok := obj["@graph"].([]any); ok {
		for _, el := range graph {
			if m, ok := el.(map[string]any); ok {
				if found := extractProductFromJSONLDObject(m); found != nil {
					return found
				}
			}
		}
	}

	isProduct := false
	switch t := obj["@type"].(type) {
	case string:
		if strings.EqualFold(t, "Product") {
			isProduct = true
		}
	case []any:
		for _, el := range t {
			if s, ok := el.(string); ok && strings.EqualFold(s, "Product") {
				isProduct = true
				break
			}
		}
	}
	if !isProduct {
		return nil
	}

	out := &structuredProductData{InStock: true, Source: "json_ld"}
	if name, ok := obj["name"].(string); ok {
		out.Title = strings.TrimSpace(name)
	}
	switch b := obj["brand"].(type) {
	case string:
		out.Brand = strings.TrimSpace(b)
	case map[string]any:
		if bn, ok := b["name"].(string); ok {
			out.Brand = strings.TrimSpace(bn)
		}
	}
	var imgs []string
	switch img := obj["image"].(type) {
	case string:
		if s := strings.TrimSpace(img); s != "" {
			imgs = append(imgs, s)
		}
	case []any:
		for _, el := range img {
			if len(imgs) >= 6 {
				break
			}
			if s, ok := el.(string); ok && strings.TrimSpace(s) != "" {
				imgs = append(imgs, strings.TrimSpace(s))
			} else if m, ok := el.(map[string]any); ok {
				if u, ok := m["url"].(string); ok && strings.TrimSpace(u) != "" {
					imgs = append(imgs, strings.TrimSpace(u))
				}
			}
		}
	case map[string]any:
		if u, ok := img["url"].(string); ok && strings.TrimSpace(u) != "" {
			imgs = append(imgs, strings.TrimSpace(u))
		}
	}
	out.ImageURLs = dedupeImageURLs(imgs, 6)
	if len(out.ImageURLs) > 0 {
		out.ImageURL = out.ImageURLs[0]
	}

	if desc, ok := obj["description"].(string); ok {
		out.Description = stripHTMLTags(desc)
	}
	if ar, ok := obj["aggregateRating"].(map[string]any); ok {
		out.Rating = parsePositiveFloat(ar["ratingValue"])
		if rc := parsePositiveFloat(ar["reviewCount"]); rc > 0 {
			out.ReviewCount = int(rc)
		} else if rc := parsePositiveFloat(ar["ratingCount"]); rc > 0 {
			out.ReviewCount = int(rc)
		}
	}
	var specs []string
	if props, ok := obj["additionalProperty"].([]any); ok {
		for _, p := range props {
			if len(specs) >= 8 {
				break
			}
			if pm, ok := p.(map[string]any); ok {
				n, _ := pm["name"].(string)
				v := fmt.Sprintf("%v", pm["value"])
				n = strings.TrimSpace(n)
				v = strings.TrimSpace(v)
				if n != "" && v != "" && v != "<nil>" {
					specs = append(specs, n+": "+v)
				}
			}
		}
	}
	for _, attr := range []struct{ key, label string }{
		{"color", "Color"},
		{"size", "Size"},
		{"material", "Material"},
		{"weight", "Weight"},
		{"model", "Model"},
	} {
		if len(specs) >= 8 {
			break
		}
		if v, ok := obj[attr.key].(string); ok && strings.TrimSpace(v) != "" {
			specs = append(specs, attr.label+": "+strings.TrimSpace(v))
		}
	}
	out.Specs = specs

	extractOffer := func(o map[string]any) {
		if o == nil {
			return
		}
		// Reject wide AggregateOffer price ranges (e.g. category pages listing BDT 3,000 – 25,000)
		if ot, ok := o["@type"].(string); ok && strings.EqualFold(ot, "AggregateOffer") {
			low := parsePositiveFloat(o["lowPrice"])
			high := parsePositiveFloat(o["highPrice"])
			if low > 0 && high > low*1.5 {
				return
			}
		}
		if out.Price <= 0 {
			for _, pk := range []string{"price", "lowPrice", "highPrice"} {
				if p := parsePositiveFloat(o[pk]); p > 0 {
					out.Price = p
					break
				}
			}
		}
		if out.Currency == "" {
			if cur, ok := o["priceCurrency"].(string); ok {
				out.Currency = strings.ToUpper(strings.TrimSpace(cur))
			}
		}
		if avail, ok := o["availability"].(string); ok {
			al := strings.ToLower(avail)
			if strings.Contains(al, "outofstock") || strings.Contains(al, "discontinued") || strings.Contains(al, "soldout") {
				out.InStock = false
			}
		}
	}

	switch offers := obj["offers"].(type) {
	case map[string]any:
		extractOffer(offers)
		if nested, ok := offers["offers"].([]any); ok && out.Price <= 0 {
			for _, el := range nested {
				if m, ok := el.(map[string]any); ok {
					extractOffer(m)
					if out.Price > 0 {
						break
					}
				}
			}
		}
	case []any:
		for _, el := range offers {
			if m, ok := el.(map[string]any); ok {
				extractOffer(m)
				if out.Price > 0 {
					break
				}
			}
		}
	}

	if out.Price > 0 {
		return out
	}
	return nil
}

// extractStructuredProduct parses Schema.org JSON-LD and OpenGraph/product meta tags from HTML.
func extractStructuredProduct(html string) *structuredProductData {
	if strings.TrimSpace(html) == "" {
		return nil
	}
	// 1. Schema.org JSON-LD
	matches := reJSONLDScript.FindAllStringSubmatch(html, 12)
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		raw := strings.TrimSpace(m[1])
		if raw == "" {
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(raw), &obj); err == nil {
			if found := extractProductFromJSONLDObject(obj); found != nil {
				return found
			}
		} else {
			var arr []any
			if err2 := json.Unmarshal([]byte(raw), &arr); err2 == nil {
				for _, el := range arr {
					if em, ok := el.(map[string]any); ok {
						if found := extractProductFromJSONLDObject(em); found != nil {
							return found
						}
					}
				}
			}
		}
	}

	// 2. OpenGraph / product:price meta tags
	og := &structuredProductData{InStock: true, Source: "open_graph"}
	for _, tag := range reMetaTag.FindAllString(html, 120) {
		pm := reMetaProp.FindStringSubmatch(tag)
		cm := reMetaContent.FindStringSubmatch(tag)
		if len(pm) < 2 || len(cm) < 2 {
			continue
		}
		prop := strings.ToLower(strings.TrimSpace(pm[1]))
		val := strings.TrimSpace(cm[1])
		switch prop {
		case "og:price:amount", "product:price:amount":
			if og.Price <= 0 {
				og.Price = parsePositiveFloat(val)
			}
		case "og:price:currency", "product:price:currency":
			if og.Currency == "" {
				og.Currency = strings.ToUpper(val)
			}
		case "og:title":
			if og.Title == "" {
				og.Title = val
			}
		case "og:description", "description", "twitter:description":
			if og.Description == "" {
				og.Description = stripHTMLTags(val)
			}
		case "og:image", "og:image:url", "og:image:secure_url", "twitter:image":
			if strings.HasPrefix(val, "http") {
				og.ImageURLs = dedupeImageURLs(append(og.ImageURLs, val), 6)
				if og.ImageURL == "" {
					og.ImageURL = val
				}
			}
		case "og:availability", "product:availability":
			al := strings.ToLower(val)
			if strings.Contains(al, "out of stock") || strings.Contains(al, "outofstock") {
				og.InStock = false
			}
		}
	}
	if og.Price > 0 {
		return og
	}
	return nil
}

// tryShopifyProductJSON fetches /products/<handle>.json for Shopify storefronts as a fast structured fallback.
func tryShopifyProductJSON(ctx context.Context, rawURL string) *structuredProductData {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil
	}
	m := reShopifyProduct.FindStringSubmatch(u.Path)
	if len(m) < 2 {
		return nil
	}
	jsonURL := fmt.Sprintf("%s://%s/products/%s.json", u.Scheme, u.Host, m[1])
	reqCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, jsonURL, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Accept", "application/json")
	client := &http.Client{Timeout: 4 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	var parsed struct {
		Product struct {
			Title       string `json:"title"`
			Vendor      string `json:"vendor"`
			BodyHTML    string `json:"body_html"`
			ProductType string `json:"product_type"`
			Image       *struct {
				Src string `json:"src"`
			} `json:"image"`
			Images []struct {
				Src string `json:"src"`
			} `json:"images"`
			Variants []struct {
				Price     string `json:"price"`
				Available *bool  `json:"available"`
			} `json:"variants"`
		} `json:"product"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil || strings.TrimSpace(parsed.Product.Title) == "" {
		return nil
	}
	var bestPrice float64
	inStock := true
	for _, v := range parsed.Product.Variants {
		p := parsePositiveFloat(v.Price)
		if p > 0 {
			bestPrice = p
			if v.Available != nil {
				inStock = *v.Available
			}
			if inStock {
				break
			}
		}
	}
	if bestPrice <= 0 {
		return nil
	}
	var rawImgs []string
	if parsed.Product.Image != nil && strings.TrimSpace(parsed.Product.Image.Src) != "" {
		rawImgs = append(rawImgs, strings.TrimSpace(parsed.Product.Image.Src))
	}
	for _, im := range parsed.Product.Images {
		if strings.TrimSpace(im.Src) != "" {
			rawImgs = append(rawImgs, strings.TrimSpace(im.Src))
		}
	}
	imgs := dedupeImageURLs(rawImgs, 6)
	img := ""
	if len(imgs) > 0 {
		img = imgs[0]
	}
	specs := extractListSpecsFromHTML(parsed.Product.BodyHTML, 8)
	if strings.TrimSpace(parsed.Product.ProductType) != "" && len(specs) < 8 {
		specs = append(specs, "Category: "+strings.TrimSpace(parsed.Product.ProductType))
	}
	return &structuredProductData{
		Title:       strings.TrimSpace(parsed.Product.Title),
		Brand:       strings.TrimSpace(parsed.Product.Vendor),
		Price:       bestPrice,
		ImageURL:    img,
		ImageURLs:   imgs,
		Description: stripHTMLTags(parsed.Product.BodyHTML),
		Specs:       specs,
		InStock:     inStock,
		Source:      "shopify_json",
	}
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

	httpClient := &http.Client{Timeout: 8 * time.Second}
	querySearX := func(qStr string) (searxSearchResponse, *FilteredCandidate) {
		searchURL := fmt.Sprintf("%s/search?q=%s&format=json&language=en", strings.TrimRight(searxBaseURL, "/"), url.QueryEscape(qStr))
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, searchURL, nil)
		if err != nil {
			return searxSearchResponse{}, &FilteredCandidate{
				Tier: 3, Stage: "crawl_error", SourceDomain: "searxng", Reason: err.Error(),
			}
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("X-Forwarded-For", "127.0.0.1")
		req.Header.Set("X-Real-IP", "127.0.0.1")
		resp, err := httpClient.Do(req)
		if err != nil {
			return searxSearchResponse{}, &FilteredCandidate{
				Tier: 3, Stage: "crawl_error", SourceDomain: "searxng", SourceURL: searchURL, Reason: "SearXNG unreachable: " + err.Error(),
			}
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
		resp.Body.Close()
		if resp.StatusCode >= 400 {
			return searxSearchResponse{}, &FilteredCandidate{
				Tier: 3, Stage: "crawl_error", SourceDomain: "searxng", SourceURL: searchURL, Reason: fmt.Sprintf("SearXNG HTTP %d", resp.StatusCode),
			}
		}
		var out searxSearchResponse
		if err := json.Unmarshal(body, &out); err != nil {
			return searxSearchResponse{}, &FilteredCandidate{
				Tier: 3, Stage: "crawl_error", SourceDomain: "searxng", Reason: "Invalid SearXNG JSON response",
			}
		}
		return out, nil
	}

	// Stage 2: Priority Supplier Bank pass (active + temporary_active domains) BEFORE Open Web fallback.
	var sx searxSearchResponse
	seenURLs := make(map[string]struct{})
	if bankDomains := LoadActiveSupplierDomains(ctx, db, targetCountry); len(bankDomains) > 0 {
		bankQ := BuildSupplierSiteQuery(normQuery.NormalizedQuery, bankDomains)
		if bankResp, bErr := querySearX(bankQ); bErr == nil {
			for _, r := range bankResp.Results {
				if _, dup := seenURLs[r.URL]; !dup {
					seenURLs[r.URL] = struct{}{}
					sx.Results = append(sx.Results, r)
				}
			}
		}
	}
	// Stage 3: Open Google / Web SearXNG fallback when Supplier Bank yields fewer than 6 raw hits.
	if len(sx.Results) < 6 {
		openResp, oErr := querySearX(qText)
		if oErr != nil && len(sx.Results) == 0 {
			return []SourcingCandidate{}, []FilteredCandidate{*oErr}
		}
		for _, r := range openResp.Results {
			if _, dup := seenURLs[r.URL]; !dup {
				seenURLs[r.URL] = struct{}{}
				sx.Results = append(sx.Results, r)
			}
		}
	}

	type crawlTarget struct {
		URL     string
		Domain  string
		Title   string
		Snippet string
		ImgSrc  string
	}

	filtered := make([]FilteredCandidate, 0)
	targets := make([]crawlTarget, 0, 12)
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
		if skip, skipReason := isNonProductURL(r.URL); skip {
			filtered = append(filtered, FilteredCandidate{
				Tier:         3,
				Stage:        "url_filter",
				SourceDomain: dom,
				SourceURL:    r.URL,
				Title:        r.Title,
				Reason:       skipReason,
			})
			continue
		}
		if skipTitle, skipReason := isCategoryListingTitle(r.Title); skipTitle {
			filtered = append(filtered, FilteredCandidate{
				Tier:         3,
				Stage:        "title_filter",
				SourceDomain: dom,
				SourceURL:    r.URL,
				Title:        r.Title,
				Reason:       skipReason,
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
		if len(targets) >= 8 {
			break
		}
	}

	if len(targets) == 0 {
		return []SourcingCandidate{}, filtered
	}

	// Match Crawl4AI MAX_CONCURRENT_TASKS=2, cap total Tier-3 wall time at 12s so slow crawls
	// never stall customer search for 50-60s, and stop early once tier3TargetMatches are found.
	const tier3TargetMatches = 6
	searchCtx, cancelSearch := context.WithTimeout(ctx, 12*time.Second)
	defer cancelSearch()

	sem := make(chan struct{}, 2)
	var mu sync.Mutex
	accepted := make([]SourcingCandidate, 0, tier3TargetMatches)
	var wg sync.WaitGroup

	for _, t := range targets {
		if searchCtx.Err() != nil {
			break
		}
		wg.Add(1)
		go func(tgt crawlTarget) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-searchCtx.Done():
				return
			}

			mu.Lock()
			alreadyEnough := len(accepted) >= tier3TargetMatches
			mu.Unlock()
			if alreadyEnough || searchCtx.Err() != nil {
				return
			}

			// Fast-path: check Shopify /products/<handle>.json before heavy browser crawl
			structured := tryShopifyProductJSON(searchCtx, tgt.URL)
			var md, rawHTML, crawledImg, blockedReason string
			if structured == nil {
				md, rawHTML, crawledImg, blockedReason = crawlSingleURL(searchCtx, crawlBaseURL, crawlToken, tgt.URL)
				if blockedReason != "" {
					mu.Lock()
					filtered = append(filtered, FilteredCandidate{
						Tier:         3,
						Stage:        "blocked_by_site",
						SourceDomain: tgt.Domain,
						SourceURL:    tgt.URL,
						Title:        tgt.Title,
						Reason:       blockedReason,
					})
					mu.Unlock()
					return
				}
				structured = extractStructuredProduct(rawHTML)
			}

			contentForAI := md
			if strings.TrimSpace(contentForAI) == "" {
				contentForAI = tgt.Snippet
			}
			if structured != nil {
				curLabel := structured.Currency
				if curLabel == "" {
					curLabel = targetCurrency
				}
				header := fmt.Sprintf(
					"[STRUCTURED PRODUCT DATA (%s)]\nTitle: %s\nBrand: %s\nPrice: %.2f %s\nInStock: %v\nImage: %s\n\n",
					structured.Source, structured.Title, structured.Brand, structured.Price, curLabel, structured.InStock, structured.ImageURL,
				)
				contentForAI = header + contentForAI
			}

			titleForAI := tgt.Title
			if structured != nil && structured.Title != "" {
				titleForAI = structured.Title
			}

			guard := RunAIMatchGuard(searchCtx, provider, normQuery, tgt.URL, titleForAI, contentForAI, targetCurrency)
			if !guard.IsExactMatch {
				mu.Lock()
				filtered = append(filtered, FilteredCandidate{
					Tier:         3,
					Stage:        "ai_match_guard",
					SourceDomain: tgt.Domain,
					SourceURL:    tgt.URL,
					Title:        titleForAI,
					Reason:       guard.RejectionReason,
				})
				mu.Unlock()
				return
			}

			// Prefer authoritative structured fields if AI omitted them
			if structured != nil {
				if guard.PriceMajor <= 0 && structured.Price > 0 {
					guard.PriceMajor = structured.Price
				}
				if guard.Brand == "" && structured.Brand != "" {
					guard.Brand = structured.Brand
				}
				if guard.ImageURL == "" && structured.ImageURL != "" {
					guard.ImageURL = structured.ImageURL
				}
			}

			rawPriceMinor := int64(math.Round(guard.PriceMajor * 100))
			rawShipMinor := int64(math.Round(math.Max(0, guard.ShippingCostMajor) * 100))
			var gallery []string
			if strings.TrimSpace(guard.ImageURL) != "" {
				gallery = append(gallery, strings.TrimSpace(guard.ImageURL))
			}
			if structured != nil {
				gallery = append(gallery, structured.ImageURLs...)
				if strings.TrimSpace(structured.ImageURL) != "" {
					gallery = append(gallery, strings.TrimSpace(structured.ImageURL))
				}
			}
			if strings.TrimSpace(crawledImg) != "" {
				gallery = append(gallery, strings.TrimSpace(crawledImg))
			}
			if strings.TrimSpace(tgt.ImgSrc) != "" {
				gallery = append(gallery, strings.TrimSpace(tgt.ImgSrc))
			}
			gallery = dedupeImageURLs(gallery, 6)
			img := ""
			if len(gallery) > 0 {
				img = gallery[0]
			}
			desc := ""
			var specs []string
			var rating float64
			var reviewCount int
			if structured != nil {
				desc = structured.Description
				specs = structured.Specs
				rating = structured.Rating
				reviewCount = structured.ReviewCount
			}
			if desc == "" {
				desc = tgt.Snippet
			}

			unconfirmedShip := IsDeliveryPriceUnconfirmed(rawShipMinor, guard.ShippingExplicitFree)
			pb := CalculatePricing(3, rawPriceMinor, rawShipMinor, guard.Currency, targetCurrency, settings, rates)
			if pb != nil {
				pb.DeliveryPriceUnconfirmed = unconfirmedShip
			}
			cand := SourcingCandidate{
				Tier:                     3,
				SourceName:               tgt.Domain,
				SourceDomain:             tgt.Domain,
				SourceURL:                tgt.URL,
				Title:                    guard.Title,
				Brand:                    guard.Brand,
				ImageURL:                 img,
				ImageURLs:                gallery,
				Description:              desc,
				Specs:                    specs,
				Rating:                   rating,
				ReviewCount:              reviewCount,
				InStock:                  guard.InStock,
				ConfidenceScore:          guard.ConfidenceScore,
				DeliveryPriceUnconfirmed: unconfirmedShip,
				Pricing:                  pb,
			}

			upsertExternalProductCache(ctx, db, cand, rawPriceMinor, guard.Currency)

			mu.Lock()
			if len(accepted) < tier3TargetMatches {
				accepted = append(accepted, cand)
				if len(accepted) >= tier3TargetMatches {
					cancelSearch()
				}
			}
			mu.Unlock()
		}(t)
	}
	wg.Wait()

	return accepted, filtered
}

func crawlSingleURL(ctx context.Context, crawlBaseURL, crawlToken, targetURL string) (markdown string, rawHTML string, imageURL string, blockedReason string) {
	crawlCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	payload, _ := json.Marshal(map[string]any{
		"urls": []string{targetURL},
		"crawler_config": map[string]any{
			"type": "CrawlerRunConfig",
			"params": map[string]any{
				"excluded_tags": []string{"nav", "header", "footer", "aside", "script", "style"},
				"wait_until":    "domcontentloaded",
				"page_timeout":  7500,
			},
		},
	})
	req, err := http.NewRequestWithContext(crawlCtx, http.MethodPost, strings.TrimRight(crawlBaseURL, "/")+"/crawl", bytes.NewReader(payload))
	if err != nil {
		return "", "", "", ""
	}
	req.Header.Set("Content-Type", "application/json")
	if crawlToken != "" {
		req.Header.Set("Authorization", "Bearer "+crawlToken)
	}

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", "", ""
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", "", "", fmt.Sprintf("Crawler service HTTP %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	var cr crawl4AIResponse
	if err := json.Unmarshal(body, &cr); err != nil {
		return "", "", "", ""
	}
	if len(cr.Results) > 0 {
		res0 := cr.Results[0]
		errLower := strings.ToLower(res0.ErrorMessage)
		if !res0.Success || res0.StatusCode == 403 || res0.StatusCode == 503 ||
			strings.Contains(errLower, "anti-bot") || strings.Contains(errLower, "captcha") || strings.Contains(errLower, "cloudflare") {
			reason := strings.TrimSpace(res0.ErrorMessage)
			if reason == "" {
				reason = fmt.Sprintf("Blocked by site anti-bot protection (HTTP %d)", res0.StatusCode)
			}
			return "", "", "", reason
		}
		md := extractMarkdownText(res0.Markdown)
		htmlOut := res0.HTML
		if htmlOut == "" {
			htmlOut = res0.CleanedHTML
		}
		img := ""
		for _, im := range res0.Media.Images {
			if strings.HasPrefix(im.Src, "http") {
				img = im.Src
				break
			}
		}
		return md, htmlOut, img, ""
	}
	return extractMarkdownText(cr.Markdown), "", "", ""
}

func upsertExternalProductCache(ctx context.Context, db *gorm.DB, c SourcingCandidate, rawPriceMinor int64, rawCurrency string) {
	if db == nil || strings.TrimSpace(c.SourceURL) == "" {
		return
	}
	imgs := dedupeImageURLs(append([]string{c.ImageURL}, c.ImageURLs...), 6)
	if imgs == nil {
		imgs = []string{}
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
			delivery_price_unconfirmed, fetched_at, expires_at, created_at, updated_at
		) VALUES (
			?, ?, ?, ?,
			?, ?, ?::jsonb, ?, ?, ?,
			?, now(), now() + interval '12 hours', now(), now()
		)
		ON CONFLICT (source_url) DO UPDATE SET
			title = EXCLUDED.title,
			brand = EXCLUDED.brand,
			images = EXCLUDED.images,
			raw_price_minor = EXCLUDED.raw_price_minor,
			currency = EXCLUDED.currency,
			availability = EXCLUDED.availability,
			delivery_price_unconfirmed = EXCLUDED.delivery_price_unconfirmed,
			fetched_at = now(),
			expires_at = now() + interval '12 hours',
			updated_at = now()
	`, c.Tier, c.PartnerSourceID, c.SourceDomain, c.SourceURL, c.Title, c.Brand, string(imgsJSON), rawPriceMinor, rawCurrency, avail, c.DeliveryPriceUnconfirmed).Error
}
