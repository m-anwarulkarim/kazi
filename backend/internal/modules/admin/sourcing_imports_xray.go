package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/sourcing"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// HydratedAdminSourcingImportRow extends Merchant Imports with Admin-only Supplier X-Ray,
// 2-hop FX Chain (Raw Foreign -> USD + FX% -> Local), Merchant phone/owner for Call Vendor,
// and linked external_sourcing_orders ID for multi-round counter-offers.
type HydratedAdminSourcingImportRow struct {
	ID                       uuid.UUID                   `json:"id" gorm:"column:id"`
	MerchantID               uuid.UUID                   `json:"merchant_id" gorm:"column:merchant_id"`
	MerchantName             string                      `json:"merchant_name" gorm:"column:merchant_name"`
	MerchantPhone            string                      `json:"merchant_phone" gorm:"column:merchant_phone"`
	OwnerUserID              *uuid.UUID                  `json:"owner_user_id,omitempty" gorm:"column:owner_user_id"`
	Name                     string                      `json:"name" gorm:"column:name"`
	Brand                    string                      `json:"brand" gorm:"column:brand"`
	ImageURL                 string                      `json:"image_url" gorm:"column:image_url"`
	PriceMinor               int64                       `json:"price_minor" gorm:"column:price"`
	SourceCostMinor          int64                       `json:"source_cost_minor" gorm:"column:sourcing_source_cost_minor"`
	CommissionMinor          int64                       `json:"commission_minor" gorm:"column:commission_minor"`
	DeliveryChargeMinor      int64                       `json:"delivery_charge_minor" gorm:"column:sourcing_delivery_charge_minor"`
	OriginCountry            string                      `json:"origin_country" gorm:"column:sourcing_origin_country"`
	DeliveryMethod           string                      `json:"delivery_method" gorm:"column:sourcing_delivery_method"`
	ETALabel                 string                      `json:"eta_label" gorm:"column:sourcing_eta_label"`
	MarkupPct                float64                     `json:"markup_pct" gorm:"column:sourcing_markup_pct"`
	Currency                 string                      `json:"currency" gorm:"column:currency"`
	SourceDomain             string                      `json:"source_domain" gorm:"column:sourcing_source_domain"`
	SourceURL                string                      `json:"source_url" gorm:"column:sourcing_source_url"`
	ApprovalStatus           string                      `json:"approval_status" gorm:"column:sourcing_approval_status"`
	RejectionReason          string                      `json:"rejection_reason" gorm:"column:sourcing_rejection_reason"`
	IsAvailable              bool                        `json:"is_available" gorm:"column:is_available"`
	ReviewedAt               *time.Time                  `json:"reviewed_at,omitempty" gorm:"column:sourcing_reviewed_at"`
	CreatedAt                time.Time                   `json:"created_at" gorm:"column:created_at"`
	RawPriceMinor            int64                       `json:"raw_price_minor" gorm:"column:raw_price_minor"`
	RawCurrency              string                      `json:"raw_currency" gorm:"column:raw_currency"`
	DeliveryPriceUnconfirmed bool                        `json:"delivery_price_unconfirmed" gorm:"column:delivery_price_unconfirmed"`
	LinkedOrderID            *uuid.UUID                  `json:"linked_order_id,omitempty" gorm:"column:linked_order_id"`
	SupplierXRay             *sourcing.AdminSupplierXRay `json:"supplier_xray,omitempty" gorm:"-"`
}

// ListMerchantSourcingImportsHydrated replaces the bare query with full external_product_cache
// backfill (domain, clickable URL, thumbnail, raw currency/price, delivery_price_unconfirmed)
// and computes the Admin-only 2-hop FX X-Ray chain.
func (h *AdminHandler) ListMerchantSourcingImportsHydrated(w http.ResponseWriter, r *http.Request) {
	statusFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	if statusFilter == "" {
		statusFilter = "pending_review"
	}

	sql := `
		SELECT
			p.id, p.merchant_id,
			COALESCE(NULLIF(TRIM(m.business_name), ''), 'Store') AS merchant_name,
			COALESCE(m.phone, '') AS merchant_phone,
			m.user_id AS owner_user_id,
			p.name, COALESCE(p.brand, '') AS brand,
			COALESCE(
				NULLIF(p.image_urls[1], ''),
				NULLIF(epc.images->>0, ''),
				NULLIF(eso_match.product_snapshot->>'image_url', ''),
				(SELECT sp.image_urls[1] FROM products sp
				 WHERE sp.deleted_at IS NULL AND sp.id <> p.id
				   AND LOWER(TRIM(sp.name)) = LOWER(TRIM(p.name))
				   AND COALESCE(sp.image_urls[1], '') <> ''
				 LIMIT 1),
				''
			) AS image_url,
			COALESCE(p.price, 0) AS price,
			COALESCE(p.sourcing_source_cost_minor, 0) AS sourcing_source_cost_minor,
			GREATEST(0, COALESCE(p.price, 0) - COALESCE(p.sourcing_source_cost_minor, 0)) AS commission_minor,
			COALESCE(p.sourcing_delivery_charge_minor, 0) AS sourcing_delivery_charge_minor,
			COALESCE(p.sourcing_origin_country, '') AS sourcing_origin_country,
			COALESCE(p.sourcing_delivery_method, '') AS sourcing_delivery_method,
			COALESCE(p.sourcing_eta_label, '') AS sourcing_eta_label,
			COALESCE(p.sourcing_markup_pct, 0) AS sourcing_markup_pct,
			COALESCE(NULLIF(UPPER(p.currency), ''), 'BDT') AS currency,
			COALESCE(NULLIF(p.sourcing_source_domain, ''), NULLIF(epc.source_domain, ''), NULLIF(eso_match.source_domain, ''), '') AS sourcing_source_domain,
			COALESCE(NULLIF(p.sourcing_source_url, ''), NULLIF(epc.source_url, ''), NULLIF(eso_match.source_url, ''), '') AS sourcing_source_url,
			p.sourcing_approval_status,
			COALESCE(p.sourcing_rejection_reason, '') AS sourcing_rejection_reason,
			COALESCE(p.is_available, false) AS is_available,
			p.sourcing_reviewed_at,
			p.created_at,
			COALESCE(NULLIF(epc.raw_price_minor, 0), NULLIF(eso_match.raw_source_price_minor, 0), 0) AS raw_price_minor,
			COALESCE(NULLIF(UPPER(epc.currency), ''), NULLIF(UPPER(eso_match.raw_source_currency), ''), NULLIF(UPPER(p.currency), ''), 'BDT') AS raw_currency,
			COALESCE(epc.delivery_price_unconfirmed, eso_match.delivery_price_unconfirmed, false) AS delivery_price_unconfirmed,
			COALESCE(
				(SELECT eso.id FROM external_sourcing_orders eso
				 WHERE eso.merchant_id = p.merchant_id
				   AND eso.product_snapshot->>'import_product_id' = p.id::text
				 ORDER BY eso.created_at DESC LIMIT 1),
				eso_match.id
			) AS linked_order_id
		FROM products p
		LEFT JOIN merchants m ON m.id = p.merchant_id
		LEFT JOIN LATERAL (
			SELECT id, source_domain, source_url, raw_price_minor, currency, images, delivery_price_unconfirmed
			FROM external_product_cache c
			WHERE (p.sourcing_cache_id IS NOT NULL AND c.id = p.sourcing_cache_id)
			   OR (COALESCE(p.sourcing_source_url, '') <> '' AND c.source_url = p.sourcing_source_url)
			   OR LOWER(TRIM(c.title)) = LOWER(TRIM(p.name))
			   OR similarity(LOWER(c.title), LOWER(p.name)) >= 0.35
			ORDER BY
				(CASE WHEN p.sourcing_cache_id IS NOT NULL AND c.id = p.sourcing_cache_id THEN 0
				      WHEN COALESCE(p.sourcing_source_url, '') <> '' AND c.source_url = p.sourcing_source_url THEN 1
				      WHEN LOWER(TRIM(c.title)) = LOWER(TRIM(p.name)) THEN 2
				      ELSE 3 END),
				similarity(LOWER(c.title), LOWER(p.name)) DESC,
				c.updated_at DESC
			LIMIT 1
		) epc ON true
		LEFT JOIN LATERAL (
			SELECT id, source_domain, source_url, raw_source_price_minor, raw_source_currency,
			       delivery_price_unconfirmed, product_snapshot
			FROM external_sourcing_orders eso
			WHERE eso.product_snapshot->>'import_product_id' = p.id::text
			   OR (COALESCE(p.sourcing_source_url, '') <> '' AND eso.source_url = p.sourcing_source_url)
			   OR LOWER(TRIM(COALESCE(eso.product_snapshot->>'title', ''))) = LOWER(TRIM(p.name))
			ORDER BY
				(CASE WHEN eso.product_snapshot->>'import_product_id' = p.id::text THEN 0 ELSE 1 END),
				eso.created_at DESC
			LIMIT 1
		) eso_match ON true
		WHERE p.deleted_at IS NULL
		  AND p.sourcing_approval_status IS NOT NULL
	`
	args := []any{}
	if statusFilter != "all" {
		sql += ` AND p.sourcing_approval_status = ? `
		args = append(args, statusFilter)
	}
	sql += ` ORDER BY p.created_at DESC LIMIT 100 `

	var items []HydratedAdminSourcingImportRow
	if err := h.db().WithContext(r.Context()).Raw(sql, args...).Scan(&items).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load merchant sourcing imports")
		return
	}
	if items == nil {
		items = []HydratedAdminSourcingImportRow{}
	}

	fxCfg := sourcing.LoadFXConfig(r.Context(), h.db())
	fxFeePct := sourcing.LoadDefaultFXConversionFeePct(r.Context(), h.db())

	for i := range items {
		it := &items[i]
		rawPrice := it.RawPriceMinor
		rawCur := it.RawCurrency
		if rawPrice <= 0 {
			rawPrice = it.SourceCostMinor
			rawCur = it.Currency
		}
		fxChain := sourcing.BuildSupplierFxXRay(fxCfg, rawPrice, 0, rawCur, it.Currency, fxFeePct)
		it.SupplierXRay = &sourcing.AdminSupplierXRay{
			SourceURL:                it.SourceURL,
			SourceDomain:             it.SourceDomain,
			OriginCountry:            it.OriginCountry,
			DeliveryPriceUnconfirmed: it.DeliveryPriceUnconfirmed,
			SourceCostMinor:          it.SourceCostMinor,
			CommissionMinor:          it.CommissionMinor,
			InboundShippingMinor:     it.DeliveryChargeMinor,
			LastMileFeeMinor:         0,
			VendorName:               it.MerchantName,
			VendorPhone:              it.MerchantPhone,
			FXChain:                  fxChain,
		}
	}

	var pendingCount int64
	_ = h.db().WithContext(r.Context()).Raw(`
		SELECT COUNT(*) FROM products
		WHERE deleted_at IS NULL AND sourcing_approval_status = 'pending_review'
	`).Scan(&pendingCount).Error

	response.Success(w, http.StatusOK, "Merchant sourcing imports loaded", map[string]any{
		"items":         items,
		"pending_count": pendingCount,
	})
}

// EnsureMerchantImportNegotiation idempotently creates or returns the linked external_sourcing_orders
// record for a Merchant Import product so Admin and Merchant can exchange unlimited counter-offers
// via QuotationNegotiationPanel and /merchant/quotations.
func (h *AdminHandler) EnsureMerchantImportNegotiation(w http.ResponseWriter, r *http.Request) {
	productID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid import product ID")
		return
	}

	var row struct {
		ID                       uuid.UUID  `gorm:"column:id"`
		MerchantID               uuid.UUID  `gorm:"column:merchant_id"`
		MerchantName             string     `gorm:"column:merchant_name"`
		MerchantPhone            string     `gorm:"column:merchant_phone"`
		OwnerUserID              *uuid.UUID `gorm:"column:owner_user_id"`
		CountryID                *uuid.UUID `gorm:"column:country_id"`
		Name                     string     `gorm:"column:name"`
		ImageURL                 string     `gorm:"column:image_url"`
		PriceMinor               int64      `gorm:"column:price"`
		SourceCostMinor          int64      `gorm:"column:sourcing_source_cost_minor"`
		DeliveryChargeMinor      int64      `gorm:"column:sourcing_delivery_charge_minor"`
		OriginCountry            string     `gorm:"column:sourcing_origin_country"`
		ETALabel                 string     `gorm:"column:sourcing_eta_label"`
		Currency                 string     `gorm:"column:currency"`
		SourceDomain             string     `gorm:"column:sourcing_source_domain"`
		SourceURL                string     `gorm:"column:sourcing_source_url"`
		RawPriceMinor            int64      `gorm:"column:raw_price_minor"`
		RawCurrency              string     `gorm:"column:raw_currency"`
		DeliveryPriceUnconfirmed bool       `gorm:"column:delivery_price_unconfirmed"`
	}
	if err := h.db().WithContext(r.Context()).Raw(`
		SELECT p.id, p.merchant_id,
		       COALESCE(NULLIF(TRIM(m.business_name), ''), 'Store') AS merchant_name,
		       COALESCE(m.phone, '') AS merchant_phone,
		       m.user_id AS owner_user_id,
		       m.country_id,
		       p.name,
		       COALESCE(NULLIF(p.image_urls[1], ''), NULLIF(epc.images->>0, ''), '') AS image_url,
		       COALESCE(p.price, 0) AS price,
		       COALESCE(p.sourcing_source_cost_minor, 0) AS sourcing_source_cost_minor,
		       COALESCE(p.sourcing_delivery_charge_minor, 0) AS sourcing_delivery_charge_minor,
		       COALESCE(p.sourcing_origin_country, '') AS sourcing_origin_country,
		       COALESCE(p.sourcing_eta_label, '') AS sourcing_eta_label,
		       COALESCE(NULLIF(UPPER(p.currency), ''), 'BDT') AS currency,
		       COALESCE(NULLIF(p.sourcing_source_domain, ''), NULLIF(epc.source_domain, ''), '') AS sourcing_source_domain,
		       COALESCE(NULLIF(p.sourcing_source_url, ''), NULLIF(epc.source_url, ''), '') AS sourcing_source_url,
		       COALESCE(epc.raw_price_minor, 0) AS raw_price_minor,
		       COALESCE(NULLIF(UPPER(epc.currency), ''), NULLIF(UPPER(p.currency), ''), 'BDT') AS raw_currency,
		       COALESCE(epc.delivery_price_unconfirmed, false) AS delivery_price_unconfirmed
		FROM products p
		LEFT JOIN merchants m ON m.id = p.merchant_id
		LEFT JOIN LATERAL (
			SELECT source_domain, source_url, raw_price_minor, currency, images, delivery_price_unconfirmed
			FROM external_product_cache c
			WHERE (p.sourcing_cache_id IS NOT NULL AND c.id = p.sourcing_cache_id)
			   OR LOWER(TRIM(c.title)) = LOWER(TRIM(p.name))
			   OR similarity(LOWER(c.title), LOWER(p.name)) >= 0.55
			ORDER BY similarity(LOWER(c.title), LOWER(p.name)) DESC, c.updated_at DESC
			LIMIT 1
		) epc ON true
		WHERE p.id = ? AND p.deleted_at IS NULL
		LIMIT 1
	`, productID).Scan(&row).Error; err != nil || row.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Merchant import product not found")
		return
	}

	var existingID uuid.UUID
	_ = h.db().WithContext(r.Context()).Raw(`
		SELECT id FROM external_sourcing_orders
		WHERE merchant_id = ? AND product_snapshot->>'import_product_id' = ?
		ORDER BY created_at DESC LIMIT 1
	`, row.MerchantID, row.ID.String()).Scan(&existingID).Error
	if existingID != uuid.Nil {
		response.Success(w, http.StatusOK, "", map[string]any{"order_id": existingID})
		return
	}

	orderID := uuid.New()
	orderCode := fmt.Sprintf("IMP-%s", strings.ToUpper(orderID.String()[:6]))
	snap, _ := json.Marshal(map[string]any{
		"import_product_id": row.ID.String(),
		"title":             row.Name,
		"image_url":         row.ImageURL,
		"currency":          row.RawCurrency,
		"raw_price_minor":   row.RawPriceMinor,
	})
	total := row.PriceMinor
	if total <= 0 {
		total = row.SourceCostMinor + row.DeliveryChargeMinor
	}
	commission := total - row.SourceCostMinor
	if commission < 0 {
		commission = 0
	}
	adminID := middleware.GetUserID(r)
	fxCfg := sourcing.LoadFXConfig(r.Context(), h.db())
	fxFeePct := sourcing.LoadDefaultFXConversionFeePct(r.Context(), h.db())
	rawPrice := row.RawPriceMinor
	rawCur := row.RawCurrency
	if rawPrice <= 0 {
		rawPrice = row.SourceCostMinor
		rawCur = row.Currency
	}
	fx := sourcing.BuildSupplierFxXRay(fxCfg, rawPrice, 0, rawCur, row.Currency, fxFeePct)

	if err := h.db().WithContext(r.Context()).Exec(`
		INSERT INTO external_sourcing_orders (
			id, order_code, order_kind, customer_id, merchant_id, country_id,
			source_tier, source_url, source_domain, origin_country,
			product_snapshot, quantity, source_cost_minor, commission_minor,
			delivery_charge_minor, total_price_minor, advance_required_minor, advance_pct,
			currency, status, eta_label, requires_admin_quote,
			assigned_agent_id, vendor_name, vendor_phone,
			raw_source_price_minor, raw_source_currency, usd_intermediate_minor,
			fx_fee_pct, fx_rate_applied, delivery_price_unconfirmed,
			created_at, updated_at
		) VALUES (
			?, ?, 'merchant_bulk_quote', ?, ?, ?,
			3, ?, ?, NULLIF(?, ''),
			?::jsonb, 1, ?, ?,
			?, ?, ?, 25,
			?, 'quote_requested', NULLIF(?, ''), true,
			?, NULLIF(?, ''), NULLIF(?, ''),
			?, ?, ?,
			?, ?, ?,
			NOW(), NOW()
		)
	`,
		orderID, orderCode, row.OwnerUserID, row.MerchantID, row.CountryID,
		row.SourceURL, row.SourceDomain, row.OriginCountry,
		string(snap), row.SourceCostMinor, commission,
		row.DeliveryChargeMinor, total, total/4,
		row.Currency, row.ETALabel,
		adminID, row.MerchantName, row.MerchantPhone,
		fx.RawSourcePriceMinor, fx.RawCurrency, fx.USDWithFeeMinor,
		fx.FXFeePct, fx.EffectiveRawToTargetRate, row.DeliveryPriceUnconfirmed,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to initialize negotiation thread")
		return
	}

	response.Success(w, http.StatusCreated, "Negotiation thread ready", map[string]any{"order_id": orderID})
}

// UpdateMerchantImportSourceURL lets an Admin attach or correct the original supplier URL/domain
// on any Merchant Import product (especially legacy rows missing sourcing_source_url).
func (h *AdminHandler) UpdateMerchantImportSourceURL(w http.ResponseWriter, r *http.Request) {
	productID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid import product ID")
		return
	}
	var req struct {
		SourceURL string `json:"source_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid payload")
		return
	}
	rawURL := strings.TrimSpace(req.SourceURL)
	if rawURL != "" && !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}
	domain := sourcing.NormalizeDomain(rawURL)
	if err := h.db().WithContext(r.Context()).Exec(`
		UPDATE products
		SET sourcing_source_url = NULLIF(?, ''),
		    sourcing_source_domain = NULLIF(?, ''),
		    updated_at = NOW()
		WHERE id = ? AND deleted_at IS NULL
	`, rawURL, domain, productID).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update source URL")
		return
	}
	response.Success(w, http.StatusOK, "Source URL updated", map[string]any{
		"source_url":    rawURL,
		"source_domain": domain,
	})
}
