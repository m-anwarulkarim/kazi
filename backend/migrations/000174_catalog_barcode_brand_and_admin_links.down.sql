-- 000174_catalog_barcode_brand_and_admin_links.down.sql

DROP INDEX IF EXISTS idx_product_category_links_product_id;
DROP INDEX IF EXISTS idx_products_barcode;

ALTER TABLE products
    DROP COLUMN IF EXISTS brand;
