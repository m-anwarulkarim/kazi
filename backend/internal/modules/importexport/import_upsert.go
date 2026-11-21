package importexport

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Each upsert returns the row id and whether it was inserted (true) or updated (false).
// (xmax = 0) is true only for a freshly inserted row.

func upsertProduct(tx *gorm.DB, merchantID uuid.UUID, p productRow) (uuid.UUID, bool, error) {
	var id uuid.UUID
	var inserted bool
	var image any
	if p.ImageURL != "" {
		image = "{" + quoteArrayElem(p.ImageURL) + "}"
	}
	err := tx.Raw(`
		INSERT INTO products (id, merchant_id, category_id, name, name_bn, description, sku, price, compare_at_price,
		                      image_urls, unit, stock_quantity, track_stock, is_available, status, created_at, updated_at)
		VALUES (gen_random_uuid(), ?, ?, ?, NULLIF(?,''), NULLIF(?,''), ?, ?, ?, ?::varchar[], NULLIF(?,''), ?, ?, ?, 'active', now(), now())
		ON CONFLICT (merchant_id, sku) WHERE sku IS NOT NULL AND sku <> '' AND deleted_at IS NULL
		DO UPDATE SET category_id = EXCLUDED.category_id, name = EXCLUDED.name, name_bn = EXCLUDED.name_bn,
		              description = EXCLUDED.description, price = EXCLUDED.price, compare_at_price = EXCLUDED.compare_at_price,
		              image_urls = COALESCE(EXCLUDED.image_urls, products.image_urls), unit = EXCLUDED.unit,
		              stock_quantity = COALESCE(EXCLUDED.stock_quantity, products.stock_quantity),
		              track_stock = products.track_stock OR EXCLUDED.track_stock,
		              is_available = EXCLUDED.is_available, updated_at = now()
		RETURNING id, (xmax = 0)`,
		merchantID, p.CategoryID, p.Name, p.NameBn, p.Description, p.SKU, p.Price, p.CompareAt,
		image, p.Unit, p.Stock, p.Stock != nil, p.Available).Row().Scan(&id, &inserted)
	return id, inserted, err
}

// quoteArrayElem escapes one value for a Postgres array literal.
func quoteArrayElem(s string) string {
	out := make([]byte, 0, len(s)+2)
	out = append(out, '"')
	for i := 0; i < len(s); i++ {
		if s[i] == '"' || s[i] == '\\' {
			out = append(out, '\\')
		}
		out = append(out, s[i])
	}
	return string(append(out, '"'))
}

func upsertCategory(tx *gorm.DB, merchantID uuid.UUID, c categoryRow) (uuid.UUID, bool, error) {
	var id uuid.UUID
	var inserted bool
	err := tx.Raw(`
		INSERT INTO product_categories (id, merchant_id, name, name_bn, sort_order, is_active)
		VALUES (gen_random_uuid(), ?, ?, NULLIF(?,''), ?, ?)
		ON CONFLICT (merchant_id, lower(name))
		DO UPDATE SET name_bn = EXCLUDED.name_bn, sort_order = EXCLUDED.sort_order, is_active = EXCLUDED.is_active
		RETURNING id, (xmax = 0)`,
		merchantID, c.Name, c.NameBn, c.SortOrder, c.Active).Row().Scan(&id, &inserted)
	return id, inserted, err
}

func upsertCoupon(tx *gorm.DB, createdBy uuid.UUID, c couponRow) (uuid.UUID, bool, error) {
	var id uuid.UUID
	var inserted bool
	err := tx.Raw(`
		INSERT INTO coupons (id, code, title, title_bn, description, type, value, max_discount, min_order_amount,
		                     max_uses_total, max_uses_per_user, applicable_to, starts_at, expires_at, is_active,
		                     created_by, created_at, updated_at)
		VALUES (gen_random_uuid(), ?, ?, NULLIF(?,''), NULLIF(?,''), ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, now(), now())
		ON CONFLICT (code)
		DO UPDATE SET title = EXCLUDED.title, title_bn = EXCLUDED.title_bn, description = EXCLUDED.description,
		              type = EXCLUDED.type, value = EXCLUDED.value, max_discount = EXCLUDED.max_discount,
		              min_order_amount = EXCLUDED.min_order_amount, max_uses_total = EXCLUDED.max_uses_total,
		              max_uses_per_user = EXCLUDED.max_uses_per_user, applicable_to = EXCLUDED.applicable_to,
		              starts_at = EXCLUDED.starts_at, expires_at = EXCLUDED.expires_at, is_active = EXCLUDED.is_active,
		              updated_at = now()
		RETURNING id, (xmax = 0)`,
		c.Code, c.Title, c.TitleBn, c.Description, c.Type, c.Value, c.MaxDiscount, c.MinOrder,
		c.MaxUsesTotal, c.MaxUsesPerUser, c.ApplicableTo, c.StartsAt, c.ExpiresAt, c.Active, createdBy).Row().Scan(&id, &inserted)
	return id, inserted, err
}
