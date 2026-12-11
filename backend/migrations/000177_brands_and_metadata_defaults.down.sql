-- 000175_brands_and_metadata_defaults.down.sql

DROP INDEX IF EXISTS idx_products_brand_id;
ALTER TABLE products DROP COLUMN IF EXISTS brand_id;
DROP TABLE IF EXISTS brands;
