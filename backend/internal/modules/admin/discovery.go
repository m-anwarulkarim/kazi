package admin

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type AdminDiscoveryPinRow struct {
	ID         uuid.UUID `json:"id"`
	SectionKey string    `json:"section_key"`
	ItemType   string    `json:"item_type"`
	ItemID     uuid.UUID `json:"item_id"`
	Position   int       `json:"position"`
	IsActive   bool      `json:"is_active"`
	ItemName   string    `json:"item_name"`
	StoreName  string    `json:"store_name"`
	ImageURL   string    `json:"image_url"`
}

type AdminDiscoveryCatalogOption struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	StoreName string    `json:"store_name,omitempty"`
	ImageURL  string    `json:"image_url,omitempty"`
}

func (h *AdminHandler) GetDiscoveryControl(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	db := h.service.GetDB()

	type kv struct {
		Key   string `gorm:"column:key"`
		Value string `gorm:"column:value"`
	}
	var rows []kv
	_ = db.WithContext(ctx).Raw("SELECT key, value FROM discovery_settings").Scan(&rows).Error

	settings := map[string]interface{}{
		"show_sold_badge":         true,
		"show_views_badge":        true,
		"enable_recommended":      true,
		"enable_premium_picks":    true,
		"enable_top_trending":     true,
		"enable_popular":          true,
		"enable_favourite_brands": true,
		"trending_window_hours":   48,
	}
	for _, row := range rows {
		v := strings.TrimSpace(strings.ToLower(row.Value))
		if row.Key == "trending_window_hours" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				settings[row.Key] = n
			}
		} else {
			settings[row.Key] = v != "false"
		}
	}

	var pins []AdminDiscoveryPinRow
	_ = db.WithContext(ctx).Raw(`
		SELECT
			dsp.id,
			dsp.section_key,
			dsp.item_type,
			dsp.item_id,
			dsp.position,
			dsp.is_active,
			CASE
				WHEN dsp.item_type = 'product' THEN COALESCE(p.name, 'Unknown Product')
				ELSE COALESCE(m.business_name, 'Unknown Merchant')
			END AS item_name,
			CASE
				WHEN dsp.item_type = 'product' THEN COALESCE(pm.business_name, '')
				ELSE ''
			END AS store_name,
			CASE
				WHEN dsp.item_type = 'product' THEN COALESCE(p.image_urls[1], pm.logo_url, '')
				ELSE COALESCE(m.logo_url, m.cover_image_url, '')
			END AS image_url
		FROM discovery_section_pins dsp
		LEFT JOIN products p ON dsp.item_type = 'product' AND p.id = dsp.item_id
		LEFT JOIN merchants pm ON p.merchant_id = pm.id
		LEFT JOIN merchants m ON dsp.item_type = 'merchant' AND m.id = dsp.item_id
		ORDER BY dsp.section_key ASC, dsp.position ASC, dsp.created_at ASC
	`).Scan(&pins).Error
	if pins == nil {
		pins = []AdminDiscoveryPinRow{}
	}

	var merchants []AdminDiscoveryCatalogOption
	_ = db.WithContext(ctx).Raw(`
		SELECT id, business_name AS name, COALESCE(logo_url, cover_image_url, '') AS image_url
		FROM merchants
		WHERE deleted_at IS NULL AND status = 'active'
		ORDER BY business_name ASC
		LIMIT 200
	`).Scan(&merchants).Error
	if merchants == nil {
		merchants = []AdminDiscoveryCatalogOption{}
	}

	var products []AdminDiscoveryCatalogOption
	_ = db.WithContext(ctx).Raw(`
		SELECT p.id, p.name, m.business_name AS store_name, COALESCE(p.image_urls[1], '') AS image_url
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id AND m.deleted_at IS NULL AND m.status = 'active'
		WHERE p.deleted_at IS NULL AND p.is_available = true
		ORDER BY p.name ASC
		LIMIT 300
	`).Scan(&products).Error
	if products == nil {
		products = []AdminDiscoveryCatalogOption{}
	}

	response.Success(w, http.StatusOK, "Discovery control retrieved", map[string]interface{}{
		"settings":  settings,
		"pins":      pins,
		"merchants": merchants,
		"products":  products,
	})
}

func (h *AdminHandler) UpdateDiscoverySettings(w http.ResponseWriter, r *http.Request) {
	var body map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	allowed := map[string]bool{
		"show_sold_badge":         true,
		"show_views_badge":        true,
		"enable_recommended":      true,
		"enable_premium_picks":    true,
		"enable_top_trending":     true,
		"enable_popular":          true,
		"enable_favourite_brands": true,
		"trending_window_hours":   true,
	}
	db := h.service.GetDB()
	for k, v := range body {
		if !allowed[k] {
			continue
		}
		var strVal string
		switch val := v.(type) {
		case bool:
			if val {
				strVal = "true"
			} else {
				strVal = "false"
			}
		case float64:
			strVal = strconv.Itoa(int(val))
		case string:
			strVal = strings.TrimSpace(val)
		default:
			continue
		}
		_ = db.WithContext(r.Context()).Exec(`
			INSERT INTO discovery_settings (key, value, updated_at)
			VALUES (?, ?, NOW())
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
		`, k, strVal).Error
	}
	response.Success(w, http.StatusOK, "Discovery settings updated", nil)
}

func (h *AdminHandler) UpsertDiscoveryPin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		SectionKey string `json:"section_key"`
		ItemType   string `json:"item_type"`
		ItemID     string `json:"item_id"`
		Position   int    `json:"position"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	sec := strings.TrimSpace(body.SectionKey)
	it := strings.TrimSpace(body.ItemType)
	if sec == "" || (it != "product" && it != "merchant") {
		response.Error(w, http.StatusBadRequest, "Valid section_key and item_type (product|merchant) required")
		return
	}
	iid, err := uuid.Parse(strings.TrimSpace(body.ItemID))
	if err != nil || iid == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "Invalid item_id")
		return
	}
	pos := body.Position
	if pos < 1 {
		pos = 1
	}

	db := h.service.GetDB()
	if err := db.WithContext(r.Context()).Exec(`
		INSERT INTO discovery_section_pins (section_key, item_type, item_id, position, is_active)
		VALUES (?, ?, ?, ?, true)
		ON CONFLICT (section_key, item_type, item_id)
		DO UPDATE SET position = EXCLUDED.position, is_active = true
	`, sec, it, iid, pos).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save pin", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Pin saved", nil)
}

func (h *AdminHandler) DeleteDiscoveryPin(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid pin ID")
		return
	}
	if err := h.service.GetDB().WithContext(r.Context()).Exec("DELETE FROM discovery_section_pins WHERE id = ?", id).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete pin", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Pin deleted", nil)
}

// ── Admin Product <-> Cuisine Assignment ─────────────────────────────────────

func (h *AdminHandler) GetAdminProductCuisines(w http.ResponseWriter, r *http.Request) {
	pid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	var ids []uuid.UUID
	_ = h.service.GetDB().WithContext(r.Context()).
		Raw(`
			SELECT pc.cuisine_id
			FROM product_cuisines pc
			JOIN merchant_categories mc ON mc.id = pc.cuisine_id
			WHERE pc.product_id = ?
			  AND COALESCE(mc.taxonomy_type, 'category') = 'cuisine'`, pid).
		Scan(&ids).Error
	if ids == nil {
		ids = []uuid.UUID{}
	}
	response.Success(w, http.StatusOK, "Product cuisines retrieved", map[string]interface{}{"cuisine_ids": ids})
}

func (h *AdminHandler) UpdateAdminProductCuisines(w http.ResponseWriter, r *http.Request) {
	pid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}
	var body struct {
		CuisineIDs []uuid.UUID `json:"cuisine_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	db := h.service.GetDB()
	ctx := r.Context()
	// Validate every cuisine_id is a real cuisine (taxonomy_type = 'cuisine')
	var validIDs []uuid.UUID
	seen := make(map[uuid.UUID]bool)
	for _, cid := range body.CuisineIDs {
		if cid == uuid.Nil || seen[cid] {
			continue
		}
		seen[cid] = true
		validIDs = append(validIDs, cid)
	}
	if len(validIDs) > 0 {
		var cuisineCount int64
		if err := db.WithContext(ctx).Raw(
			`SELECT COUNT(*) FROM merchant_categories WHERE id IN ? AND COALESCE(taxonomy_type, 'category') = 'cuisine'`,
			validIDs,
		).Scan(&cuisineCount).Error; err != nil || int(cuisineCount) != len(validIDs) {
			response.Error(w, http.StatusBadRequest, "One or more selected Cuisines are invalid. Please choose only Food Cuisines (not Product Categories).", map[string]interface{}{"field": "cuisines"})
			return
		}
	}
	_ = db.WithContext(ctx).Exec("DELETE FROM product_cuisines WHERE product_id = ?", pid).Error
	for _, cid := range validIDs {
		_ = db.WithContext(ctx).Exec(
			"INSERT INTO product_cuisines (product_id, cuisine_id) VALUES (?, ?) ON CONFLICT DO NOTHING",
			pid, cid,
		).Error
	}
	response.Success(w, http.StatusOK, "Product cuisines updated", map[string]interface{}{"cuisine_ids": validIDs})
}

func (h *AdminHandler) GetCuisineProducts(w http.ResponseWriter, r *http.Request) {
	cid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid cuisine ID")
		return
	}
	db := h.service.GetDB()
	ctx := r.Context()
	var selectedIDs []uuid.UUID
	_ = db.WithContext(ctx).Raw("SELECT product_id FROM product_cuisines WHERE cuisine_id = ?", cid).Scan(&selectedIDs).Error
	if selectedIDs == nil {
		selectedIDs = []uuid.UUID{}
	}
	var products []AdminDiscoveryCatalogOption
	_ = db.WithContext(ctx).Raw(`
		SELECT p.id, p.name, m.business_name AS store_name, COALESCE(p.image_urls[1], '') AS image_url
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id AND m.deleted_at IS NULL
		WHERE p.deleted_at IS NULL
		ORDER BY p.name ASC
		LIMIT 400
	`).Scan(&products).Error
	if products == nil {
		products = []AdminDiscoveryCatalogOption{}
	}
	response.Success(w, http.StatusOK, "Cuisine products retrieved", map[string]interface{}{
		"product_ids": selectedIDs,
		"products":    products,
	})
}

func (h *AdminHandler) UpdateCuisineProducts(w http.ResponseWriter, r *http.Request) {
	cid, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid cuisine ID")
		return
	}
	var body struct {
		ProductIDs []uuid.UUID `json:"product_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	db := h.service.GetDB()
	ctx := r.Context()
	var isCuisine int64
	if err := db.WithContext(ctx).Raw(
		`SELECT COUNT(*) FROM merchant_categories WHERE id = ? AND COALESCE(taxonomy_type, 'category') = 'cuisine'`, cid,
	).Scan(&isCuisine).Error; err != nil || isCuisine == 0 {
		response.Error(w, http.StatusBadRequest, "Target ID is not a cuisine")
		return
	}
	_ = db.WithContext(ctx).Exec("DELETE FROM product_cuisines WHERE cuisine_id = ?", cid).Error
	seen := make(map[uuid.UUID]bool)
	for _, pid := range body.ProductIDs {
		if pid == uuid.Nil || seen[pid] {
			continue
		}
		seen[pid] = true
		_ = db.WithContext(ctx).Exec(
			"INSERT INTO product_cuisines (product_id, cuisine_id) VALUES (?, ?) ON CONFLICT DO NOTHING",
			pid, cid,
		).Error
	}
	response.Success(w, http.StatusOK, "Cuisine products updated", map[string]interface{}{"product_ids": body.ProductIDs})
}
