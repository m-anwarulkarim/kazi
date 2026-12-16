package sourcing

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type BrowsedSupplierProduct struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	PriceMinor  int64    `json:"price_minor"`
	Currency    string   `json:"currency"`
	ImageURL    string   `json:"image_url"`
	ImageURLs   []string `json:"image_urls"`
	Specs       []string `json:"specs"`
	ProductURL  string   `json:"product_url"`
	SKU         string   `json:"sku"`
	Brand       string   `json:"brand"`
	InStock     bool     `json:"in_stock"`
}

var (
	htmlTagRe  = regexp.MustCompile(`<[^>]+>`)
	priceNumRe = regexp.MustCompile(`([0-9][0-9,]*(?:\.[0-9]{1,2})?)`)
)

func cleanBrowserHTML(raw string) string {
	s := htmlTagRe.ReplaceAllString(raw, " ")
	s = strings.NewReplacer("&amp;", "&", "&nbsp;", " ", "&#8211;", "-", "&quot;", "\"", "&#039;", "'").Replace(s)
	return strings.TrimSpace(strings.Join(strings.Fields(s), " "))
}

func parsePriceToMinor(raw string) int64 {
	m := priceNumRe.FindStringSubmatch(strings.ReplaceAll(raw, " ", ""))
	if len(m) < 2 {
		return 0
	}
	numStr := strings.ReplaceAll(m[1], ",", "")
	val, err := strconv.ParseFloat(numStr, 64)
	if err != nil || val <= 0 || math.IsNaN(val) || math.IsInf(val, 0) {
		return 0
	}
	return int64(math.Round(val * 100))
}

func defaultCurrencyForCountry(cc string) string {
	switch strings.ToUpper(strings.TrimSpace(cc)) {
	case "GB", "UK":
		return "GBP"
	case "BD":
		return "BDT"
	case "US":
		return "USD"
	case "AE":
		return "AED"
	case "SA":
		return "SAR"
	case "AU":
		return "AUD"
	case "CA":
		return "CAD"
	default:
		return "GBP"
	}
}

func isCorporateOrNonProductURL(rawURL string) bool {
	if blocked, _ := isNonProductURL(rawURL); blocked {
		return true
	}
	low := strings.ToLower(strings.TrimSpace(rawURL))
	for _, bad := range []string{
		"sell.", "sellercentral.", "pay.", "music.", "advertising.", "aws.",
		"business.", "jobs.", "press.", "luna.", "primevideo.", "/gp/help",
		"/seller", "/prime", "/music", "/luna", "/about", "/privacy", "/terms",
	} {
		if strings.Contains(low, bad) {
			return true
		}
	}
	return false
}

func fetchJSONBytes(ctx context.Context, targetURL string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; KaziCatalogBrowser/1.0)")
	req.Header.Set("Accept", "application/json")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	return body, resp.StatusCode, err
}

func ParseShopifyProductsJSON(body []byte, domain, fallbackCurrency, query string) []BrowsedSupplierProduct {
	var parsed struct {
		Products []struct {
			Title    string `json:"title"`
			Handle   string `json:"handle"`
			BodyHTML string `json:"body_html"`
			Vendor   string `json:"vendor"`
			Variants []struct {
				Price     string `json:"price"`
				SKU       string `json:"sku"`
				Available bool   `json:"available"`
			} `json:"variants"`
			Images []struct {
				Src string `json:"src"`
			} `json:"images"`
		} `json:"products"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil || len(parsed.Products) == 0 {
		return nil
	}
	qLower := strings.ToLower(strings.TrimSpace(query))
	out := make([]BrowsedSupplierProduct, 0, len(parsed.Products))
	for _, p := range parsed.Products {
		title := strings.TrimSpace(p.Title)
		if title == "" {
			continue
		}
		if qLower != "" && !strings.Contains(strings.ToLower(title), qLower) && !strings.Contains(strings.ToLower(p.Vendor), qLower) {
			continue
		}
		var priceMinor int64
		sku := ""
		inStock := true
		if len(p.Variants) > 0 {
			priceMinor = parsePriceToMinor(p.Variants[0].Price)
			sku = strings.TrimSpace(p.Variants[0].SKU)
			inStock = p.Variants[0].Available
		}
		allImgs := make([]string, 0, len(p.Images))
		for _, im := range p.Images {
			if s := strings.TrimSpace(im.Src); s != "" {
				allImgs = append(allImgs, s)
			}
		}
		allImgs = dedupeImageURLs(allImgs, 8)
		img := ""
		if len(allImgs) > 0 {
			img = allImgs[0]
		}
		desc := cleanBrowserHTML(p.BodyHTML)
		if len(desc) > 1200 {
			desc = desc[:1200]
		}
		out = append(out, BrowsedSupplierProduct{
			Title:       title,
			Description: desc,
			PriceMinor:  priceMinor,
			Currency:    fallbackCurrency,
			ImageURL:    img,
			ImageURLs:   allImgs,
			Specs:       []string{},
			ProductURL:  fmt.Sprintf("https://%s/products/%s", domain, p.Handle),
			SKU:         sku,
			Brand:       strings.TrimSpace(p.Vendor),
			InStock:     inStock,
		})
	}
	return out
}

func ParseWooCommerceStoreJSON(body []byte, fallbackCurrency string) []BrowsedSupplierProduct {
	var products []struct {
		Name             string `json:"name"`
		Permalink        string `json:"permalink"`
		SKU              string `json:"sku"`
		ShortDescription string `json:"short_description"`
		Description      string `json:"description"`
		IsInStock        bool   `json:"is_in_stock"`
		Prices           struct {
			Price             string `json:"price"`
			CurrencyCode      string `json:"currency_code"`
			CurrencyMinorUnit int    `json:"currency_minor_unit"`
		} `json:"prices"`
		Images []struct {
			Src string `json:"src"`
		} `json:"images"`
	}
	if err := json.Unmarshal(body, &products); err != nil || len(products) == 0 {
		return nil
	}
	out := make([]BrowsedSupplierProduct, 0, len(products))
	for _, p := range products {
		title := cleanBrowserHTML(p.Name)
		if title == "" {
			continue
		}
		var priceMinor int64
		if rawNum, err := strconv.ParseInt(strings.TrimSpace(p.Prices.Price), 10, 64); err == nil && rawNum > 0 {
			switch p.Prices.CurrencyMinorUnit {
			case 0:
				priceMinor = rawNum * 100
			case 1:
				priceMinor = rawNum * 10
			default:
				priceMinor = rawNum
			}
		} else {
			priceMinor = parsePriceToMinor(p.Prices.Price)
		}
		cur := strings.ToUpper(strings.TrimSpace(p.Prices.CurrencyCode))
		if cur == "" {
			cur = fallbackCurrency
		}
		allImgs := make([]string, 0, len(p.Images))
		for _, im := range p.Images {
			if s := strings.TrimSpace(im.Src); s != "" {
				allImgs = append(allImgs, s)
			}
		}
		allImgs = dedupeImageURLs(allImgs, 8)
		img := ""
		if len(allImgs) > 0 {
			img = allImgs[0]
		}
		desc := cleanBrowserHTML(p.Description)
		if desc == "" {
			desc = cleanBrowserHTML(p.ShortDescription)
		}
		if len(desc) > 1200 {
			desc = desc[:1200]
		}
		out = append(out, BrowsedSupplierProduct{
			Title:       title,
			Description: desc,
			PriceMinor:  priceMinor,
			Currency:    cur,
			ImageURL:    img,
			ImageURLs:   allImgs,
			Specs:       []string{},
			ProductURL:  strings.TrimSpace(p.Permalink),
			SKU:         strings.TrimSpace(p.SKU),
			InStock:     p.IsInStock,
		})
	}
	return out
}

func (h *Handler) enrichBrowsedItem(ctx context.Context, item *BrowsedSupplierProduct) {
	if item == nil || strings.TrimSpace(item.ProductURL) == "" {
		return
	}
	enrichCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	rawHTML := h.fetchLightweightHTML(enrichCtx, item.ProductURL)
	var crawlImg string
	if (rawHTML == "" || len(extractGalleryImagesFromHTML(rawHTML, item.ProductURL, 4)) == 0) &&
		h.engine != nil && h.engine.cfg != nil && strings.TrimSpace(h.engine.cfg.Crawl4AIURL) != "" {
		_, cHTML, cImg, _ := crawlSingleURL(enrichCtx, h.engine.cfg.Crawl4AIURL, h.engine.cfg.Crawl4AIAPIToken, item.ProductURL)
		if cHTML != "" {
			rawHTML = cHTML
		}
		crawlImg = strings.TrimSpace(cImg)
	}
	var imgs []string
	if item.ImageURL != "" {
		imgs = append(imgs, item.ImageURL)
	}
	if crawlImg != "" {
		imgs = append(imgs, crawlImg)
	}
	if rawHTML != "" {
		if sp := extractStructuredProduct(rawHTML); sp != nil {
			if strings.TrimSpace(sp.Title) != "" {
				item.Title = strings.TrimSpace(sp.Title)
			}
			if sp.Price > 0 {
				item.PriceMinor = int64(math.Round(sp.Price * 100))
			}
			if strings.TrimSpace(sp.Currency) != "" {
				item.Currency = strings.ToUpper(strings.TrimSpace(sp.Currency))
			}
			if strings.TrimSpace(sp.Brand) != "" {
				item.Brand = strings.TrimSpace(sp.Brand)
			}
			if strings.TrimSpace(sp.Description) != "" {
				d := cleanBrowserHTML(sp.Description)
				if len(d) > 1200 {
					d = d[:1200]
				}
				item.Description = d
			}
			if strings.TrimSpace(sp.ImageURL) != "" {
				imgs = append([]string{strings.TrimSpace(sp.ImageURL)}, imgs...)
			}
		}
		imgs = append(imgs, extractGalleryImagesFromHTML(rawHTML, item.ProductURL, 8)...)
		if specs := extractListSpecsFromHTML(rawHTML, 8); len(specs) > 0 {
			item.Specs = specs
		}
	}
	item.ImageURLs = dedupeImageURLs(imgs, 8)
	if len(item.ImageURLs) > 0 {
		item.ImageURL = item.ImageURLs[0]
	}
}

func (h *Handler) fetchSupplierCatalogPage(ctx context.Context, domain, countryCode, query string, page, limit int) ([]BrowsedSupplierProduct, string, bool) {
	if page < 1 {
		page = 1
	}
	if limit < 5 {
		limit = 5
	}
	if limit > 20 {
		limit = 20
	}
	cur := defaultCurrencyForCountry(countryCode)

	// 1. Shopify JSON feed
	shopifyURL := fmt.Sprintf("https://%s/products.json?limit=%d&page=%d", domain, limit, page)
	if body, code, err := fetchJSONBytes(ctx, shopifyURL); err == nil && code == http.StatusOK {
		if items := ParseShopifyProductsJSON(body, domain, cur, query); len(items) > 0 {
			return items, "shopify_json", len(items) >= limit
		}
	}

	// 2. WooCommerce Store API
	wooURL := fmt.Sprintf("https://%s/wp-json/wc/store/v1/products?per_page=%d&page=%d", domain, limit, page)
	if strings.TrimSpace(query) != "" {
		wooURL += "&search=" + url.QueryEscape(strings.TrimSpace(query))
	}
	if body, code, err := fetchJSONBytes(ctx, wooURL); err == nil && code == http.StatusOK {
		if items := ParseWooCommerceStoreJSON(body, cur); len(items) > 0 {
			return items, "woocommerce_api", len(items) >= limit
		}
	}

	// 3. Self-hosted SearXNG product-targeted discovery + concurrent Crawl4AI/HTML multi-image enrichment
	if h.engine != nil && h.engine.cfg != nil && strings.TrimSpace(h.engine.cfg.SearXNGURL) != "" {
		cleanQ := strings.TrimSpace(query)
		candidatesQ := []string{}
		switch {
		case strings.HasPrefix(domain, "amazon.") && cleanQ != "":
			candidatesQ = append(candidatesQ, fmt.Sprintf("site:%s/dp %s", domain, cleanQ), fmt.Sprintf("site:%s %s", domain, cleanQ))
		case strings.HasPrefix(domain, "amazon."):
			candidatesQ = append(candidatesQ, fmt.Sprintf("site:%s/dp best seller", domain), fmt.Sprintf("site:%s buy price", domain))
		case cleanQ != "":
			candidatesQ = append(candidatesQ, fmt.Sprintf("site:%s %s", domain, cleanQ), fmt.Sprintf("%s %s", domain, cleanQ))
		default:
			candidatesQ = append(candidatesQ, fmt.Sprintf("site:%s price", domain), fmt.Sprintf("site:%s", domain), fmt.Sprintf("%s products price", domain))
		}
		type sxRes struct {
			Results []struct {
				Title     string `json:"title"`
				URL       string `json:"url"`
				Content   string `json:"content"`
				ImgSrc    string `json:"img_src"`
				Thumbnail string `json:"thumbnail"`
			} `json:"results"`
		}
		var sx sxRes
		for _, sq := range candidatesQ {
			sxURL := fmt.Sprintf("%s/search?q=%s&format=json&pageno=%d",
				strings.TrimRight(h.engine.cfg.SearXNGURL, "/"), url.QueryEscape(sq), page)
			if body, code, err := fetchJSONBytes(ctx, sxURL); err == nil && code == http.StatusOK {
				var parsed sxRes
				if json.Unmarshal(body, &parsed) == nil && len(parsed.Results) > 0 {
					sx = parsed
					break
				}
			}
		}
		if len(sx.Results) > 0 {
			items := make([]BrowsedSupplierProduct, 0, limit)
			seen := make(map[string]struct{})
			for _, r := range sx.Results {
				if len(items) >= limit {
					break
				}
				u := strings.TrimSpace(r.URL)
				title := strings.TrimSpace(r.Title)
				if u == "" || title == "" || isCorporateOrNonProductURL(u) || !strings.Contains(strings.ToLower(u), domain) {
					continue
				}
				if _, dup := seen[u]; dup {
					continue
				}
				seen[u] = struct{}{}
				img := strings.TrimSpace(r.ImgSrc)
				if img == "" {
					img = strings.TrimSpace(r.Thumbnail)
				}
				imgs := []string{}
				if img != "" {
					imgs = append(imgs, img)
				}
				items = append(items, BrowsedSupplierProduct{
					Title:       title,
					Description: cleanBrowserHTML(r.Content),
					PriceMinor:  parsePriceToMinor(r.Title + " " + r.Content),
					Currency:    cur,
					ImageURL:    img,
					ImageURLs:   imgs,
					Specs:       []string{},
					ProductURL:  u,
					InStock:     true,
				})
			}
			var wg sync.WaitGroup
			sem := make(chan struct{}, 4)
			for i := range items {
				wg.Add(1)
				go func(idx int) {
					defer wg.Done()
					sem <- struct{}{}
					defer func() { <-sem }()
					h.enrichBrowsedItem(ctx, &items[idx])
				}(i)
			}
			wg.Wait()
			return items, "searxng_crawl4ai", len(sx.Results) >= limit
		}
	}

	return []BrowsedSupplierProduct{}, "none", false
}
