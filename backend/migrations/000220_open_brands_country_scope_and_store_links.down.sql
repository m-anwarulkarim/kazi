DROP INDEX IF EXISTS idx_master_products_brand_id;
ALTER TABLE master_products DROP COLUMN IF EXISTS brand_id;

DROP INDEX IF EXISTS idx_merchants_brand_id;
ALTER TABLE merchants DROP COLUMN IF EXISTS brand_id;

DROP INDEX IF EXISTS idx_brands_scope;
ALTER TABLE brands DROP COLUMN IF EXISTS country_id;
ALTER TABLE brands DROP COLUMN IF EXISTS is_global;
