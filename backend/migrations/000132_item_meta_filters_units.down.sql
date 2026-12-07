-- 000132_item_meta_filters_units.down.sql
BEGIN;

DROP TABLE IF EXISTS product_units;
DROP TABLE IF EXISTS product_unit_groups;
DROP TABLE IF EXISTS catalog_filters;

ALTER TABLE order_items DROP COLUMN IF EXISTS short_name;
ALTER TABLE merchants DROP COLUMN IF EXISTS offers_delivery;

DROP INDEX IF EXISTS idx_products_spice_level;
ALTER TABLE products
  DROP COLUMN IF EXISTS unit_id,
  DROP COLUMN IF EXISTS ai_description_bn,
  DROP COLUMN IF EXISTS ai_description,
  DROP COLUMN IF EXISTS spice_level,
  DROP COLUMN IF EXISTS short_name;

COMMIT;
