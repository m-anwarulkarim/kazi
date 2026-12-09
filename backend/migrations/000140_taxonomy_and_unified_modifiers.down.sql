-- 000140_taxonomy_and_unified_modifiers.down.sql
BEGIN;

DROP INDEX IF EXISTS idx_modifier_options_group;
DROP TABLE IF EXISTS product_modifier_options;

DROP INDEX IF EXISTS idx_modifier_groups_product;
DROP TABLE IF EXISTS product_modifier_groups;

DROP INDEX IF EXISTS idx_product_categories_merchant_active;

DROP INDEX IF EXISTS idx_merchant_categories_scope;
ALTER TABLE merchant_categories
  DROP COLUMN IF EXISTS country_id,
  DROP COLUMN IF EXISTS service_id,
  DROP COLUMN IF EXISTS vertical_id;

COMMIT;
