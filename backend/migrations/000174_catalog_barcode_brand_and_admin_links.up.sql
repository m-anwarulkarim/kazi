-- 000174_catalog_barcode_brand_and_admin_links.up.sql
-- Adds brand column, ensures barcode column & index exist on products,
-- and ensures product_category_links has an index for fast product-level lookups.

ALTER TABLE products
    ADD COLUMN IF NOT EXISTS barcode VARCHAR(64),
    ADD COLUMN IF NOT EXISTS brand   VARCHAR(120);

CREATE INDEX IF NOT EXISTS idx_products_barcode
    ON products (barcode)
    WHERE barcode IS NOT NULL AND barcode <> '';

CREATE INDEX IF NOT EXISTS idx_product_category_links_product_id
    ON product_category_links (product_id, is_primary DESC);
