package sourcing

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/lib/pq"
)

func (h *Handler) AdminBrowseSupplierProducts(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil || h.engine.db == nil {
		response.Error(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid supplier id")
		return
	}
	var sup SupplierWebsite
	if err := h.engine.db.WithContext(r.Context()).Raw(`
		SELECT id, domain, display_name, country_code, status, priority
		FROM sourcing_supplier_websites WHERE id = ? LIMIT 1
	`, id).Scan(&sup).Error; err != nil || sup.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "supplier website not found")
		return
	}
	q := r.URL.Query()
	page, _ := strconv.Atoi(strings.TrimSpace(q.Get("page")))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(strings.TrimSpace(q.Get("limit")))
	if limit <= 0 {
		limit = 10
	}
	searchQuery := strings.TrimSpace(q.Get("q"))
	items, strategy, hasMore := h.fetchSupplierCatalogPage(r.Context(), sup.Domain, sup.CountryCode, searchQuery, page, limit)
	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"supplier": sup,
		"strategy": strategy,
		"page":     page,
		"limit":    limit,
		"has_more": hasMore,
		"items":    items,
	})
}

func (h *Handler) AdminImportSupplierProduct(w http.ResponseWriter, r *http.Request) {
	if h.engine == nil || h.engine.db == nil {
		response.Error(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}
	var req struct {
		Destination  string `json:"destination"` // "master" | "store"
		MerchantID   string `json:"merchant_id"`
		CategoryID   string `json:"category_id"`
		Vertical     string `json:"vertical"`
		Title        string `json:"title"`
		Description  string `json:"description"`
		PriceMinor   int64    `json:"price_minor"`
		Currency     string   `json:"currency"`
		ImageURL     string   `json:"image_url"`
		ImageURLs    []string `json:"image_urls"`
		SourceDomain string   `json:"source_domain"`
		SourceURL    string `json:"source_url"`
		SKU          string `json:"sku"`
		Brand        string `json:"brand"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		response.Error(w, http.StatusBadRequest, "product title is required")
		return
	}
	dest := strings.ToLower(strings.TrimSpace(req.Destination))
	if dest == "" {
		dest = "master"
	}
	if dest != "master" && dest != "store" {
		response.Error(w, http.StatusBadRequest, "destination must be 'master' or 'store'")
		return
	}
	cur := strings.ToUpper(strings.TrimSpace(req.Currency))
	if cur == "" {
		cur = "GBP"
	}
	priceMinor := req.PriceMinor
	if priceMinor < 0 {
		priceMinor = 0
	}

	// Re-host all external gallery images into KAZI media storage (fallback to original URLs if remote blocks download)
	rawImgs := make([]string, 0, len(req.ImageURLs)+1)
	if strings.TrimSpace(req.ImageURL) != "" {
		rawImgs = append(rawImgs, strings.TrimSpace(req.ImageURL))
	}
	for _, u := range req.ImageURLs {
		if s := strings.TrimSpace(u); s != "" {
			rawImgs = append(rawImgs, s)
		}
	}
	rawImgs = dedupeImageURLs(rawImgs, 8)
	var imgs []string
	if len(rawImgs) > 0 {
		rehosted := h.rehostCandidateImages(r.Context(), "", rawImgs)
		if len(rehosted) > 0 {
			imgs = rehosted
		} else {
			imgs = rawImgs
		}
	}
	if imgs == nil {
		imgs = []string{}
	}

	actorID := middleware.GetUserID(r)
	newID := uuid.New()

	if dest == "master" {
		vert := strings.TrimSpace(req.Vertical)
		if vert == "" {
			vert = "retail"
		}
		slug := fmt.Sprintf("mp-%s", newID.String()[:8])
		if err := h.engine.db.WithContext(r.Context()).Exec(`
			INSERT INTO master_products (
				id, vertical, service_slug, name, brand, sku, description, images,
				default_price, currency, is_active, created_by, slug, created_at, updated_at
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, true, ?, ?, now(), now())
		`, newID, vert, vert, title, strings.TrimSpace(req.Brand), strings.TrimSpace(req.SKU),
			strings.TrimSpace(req.Description), pq.StringArray(imgs), priceMinor, cur, actorID, slug).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to save product to Master Catalog")
			return
		}
		response.Success(w, http.StatusCreated, "Saved to Master Catalog", map[string]interface{}{
			"id":          newID,
			"destination": "master",
			"title":       title,
			"images":      imgs,
		})
		return
	}

	// Destination == "store"
	mid, err := uuid.Parse(strings.TrimSpace(req.MerchantID))
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "please select a store to save this product into")
		return
	}
	var catID *uuid.UUID
	if cid, cErr := uuid.Parse(strings.TrimSpace(req.CategoryID)); cErr == nil && cid != uuid.Nil {
		catID = &cid
	} else {
		var firstCatStr string
		if err := h.engine.db.WithContext(r.Context()).Raw(`
			SELECT id::text FROM product_categories WHERE merchant_id = ? AND is_active = true ORDER BY sort_order ASC, created_at ASC LIMIT 1
		`, mid).Scan(&firstCatStr).Error; err == nil {
			if parsed, pErr := uuid.Parse(strings.TrimSpace(firstCatStr)); pErr == nil && parsed != uuid.Nil {
				catID = &parsed
			}
		}
	}
	slug := fmt.Sprintf("sp-%s", newID.String()[:8])
	if err := h.engine.db.WithContext(r.Context()).Exec(`
		INSERT INTO products (
			id, merchant_id, category_id, name, description, sku, brand,
			price, cost_price, currency, image_urls, stock_quantity, is_available, status,
			sourcing_source_url, sourcing_source_domain, sourcing_source_cost_minor,
			sourcing_approval_status, slug, created_at, updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 100, true, 'active', ?, ?, ?, 'approved', ?, now(), now())
	`, newID, mid, catID, title, strings.TrimSpace(req.Description), strings.TrimSpace(req.SKU),
		strings.TrimSpace(req.Brand), priceMinor, priceMinor, cur, pq.StringArray(imgs),
		strings.TrimSpace(req.SourceURL), strings.TrimSpace(req.SourceDomain), priceMinor, slug).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to save product to store")
		return
	}
	response.Success(w, http.StatusCreated, "Saved to Store Catalog", map[string]interface{}{
		"id":          newID,
		"destination": "store",
		"merchant_id": mid,
		"title":       title,
		"images":      imgs,
	})
}
