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
	"time"
)

type BrowsedSupplierProduct struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	PriceMinor  int64  `json:"price_minor"`
	Currency    string `json:"currency"`
	ImageURL    string `json:"image_url"`
	ProductURL  string `json:"product_url"`
	SKU         string `json:"sku"`
	Brand       string `json:"brand"`
	InStock     bool   `json:"in_stock"`
}

var (
	htmlTagRe = regexp.MustCompile(`<[^>]+>`)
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
		img := ""
		if len(p.Images) > 0 {
			img = strings.TrimSpace(p.Images[0].Src)
		}
		desc := cleanBrowserHTML(p.BodyHTML)
		if len(desc) > 280 {
			desc = desc[:280]
		}
		out = append(out, BrowsedSupplierProduct{
			Title:       title,
			Description: desc,
			PriceMinor:  priceMinor,
			Currency:    fallbackCurrency,
			ImageURL:    img,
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
			case 2:
				priceMinor = rawNum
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
		img := ""
		if len(p.Images) > 0 {
			img = strings.TrimSpace(p.Images[0].Src)
		}
		desc := cleanBrowserHTML(p.ShortDescription)
		if desc == "" {
			desc = cleanBrowserHTML(p.Description)
		}
		if len(desc) > 280 {
			desc = desc[:280]
		}
		out = append(out, BrowsedSupplierProduct{
			Title:       title,
			Description: desc,
			PriceMinor:  priceMinor,
			Currency:    cur,
			ImageURL:    img,
			ProductURL:  strings.TrimSpace(p.Permalink),
			SKU:         strings.TrimSpace(p.SKU),
			InStock:     p.IsInStock,
		})
	}
	return out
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

	// 1. Try Shopify JSON feed (fast, zero-cost, structured)
	shopifyURL := fmt.Sprintf("https://%s/products.json?limit=%d&page=%d", domain, limit, page)
	if body, code, err := fetchJSONBytes(ctx, shopifyURL); err == nil && code == http.StatusOK {
		if items := ParseShopifyProductsJSON(body, domain, cur, query); len(items) > 0 {
			return items, "shopify_json", len(items) >= limit
		}
	}

	// 2. Try WooCommerce Store API (fast, zero-cost, works on WordPress/WooCommerce stores)
	wooURL := fmt.Sprintf("https://%s/wp-json/wc/store/v1/products?per_page=%d&page=%d", domain, limit, page)
	if strings.TrimSpace(query) != "" {
		wooURL += "&search=" + url.QueryEscape(strings.TrimSpace(query))
	}
	if body, code, err := fetchJSONBytes(ctx, wooURL); err == nil && code == http.StatusOK {
		if items := ParseWooCommerceStoreJSON(body, cur); len(items) > 0 {
			return items, "woocommerce_api", len(items) >= limit
		}
	}

	// 3. Fallback: Self-hosted SearXNG site:{domain} discovery (zero AI API cost)
	if h.engine != nil && h.engine.cfg != nil && strings.TrimSpace(h.engine.cfg.SearXNGURL) != "" {
		searchQ := fmt.Sprintf("site:%s", domain)
		if strings.TrimSpace(query) != "" {
			searchQ = fmt.Sprintf("site:%s %s", domain, strings.TrimSpace(query))
		}
		sxURL := fmt.Sprintf("%s/search?q=%s&format=json&pageno=%d",
			strings.TrimRight(h.engine.cfg.SearXNGURL, "/"), url.QueryEscape(searchQ), page)
		if body, code, err := fetchJSONBytes(ctx, sxURL); err == nil && code == http.StatusOK {
			var sx struct {
				Results []struct {
					Title     string `json:"title"`
					URL       string `json:"url"`
					Content   string `json:"content"`
					ImgSrc    string `json:"img_src"`
					Thumbnail string `json:"thumbnail"`
				} `json:"results"`
			}
			if json.Unmarshal(body, &sx) == nil && len(sx.Results) > 0 {
				items := make([]BrowsedSupplierProduct, 0, limit)
				seen := make(map[string]struct{})
				for _, r := range sx.Results {
					if len(items) >= limit {
						break
					}
					u := strings.TrimSpace(r.URL)
					title := strings.TrimSpace(r.Title)
					if u == "" || title == "" {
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
					price := parsePriceToMinor(r.Title + " " + r.Content)
					desc := cleanBrowserHTML(r.Content)
					if len(desc) > 240 {
						desc = desc[:240]
					}
					items = append(items, BrowsedSupplierProduct{
						Title:       title,
						Description: desc,
						PriceMinor:  price,
						Currency:    cur,
						ImageURL:    img,
						ProductURL:  u,
						InStock:     true,
					})
				}
				return items, "searxng_discovery", len(sx.Results) >= limit
			}
		}
	}

	return []BrowsedSupplierProduct{}, "none", false
}
