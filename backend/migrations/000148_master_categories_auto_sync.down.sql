-- 000148_master_categories_auto_sync.down.sql
BEGIN;

DROP INDEX IF EXISTS idx_pc_merchant_master_unique;
ALTER TABLE product_categories
  DROP COLUMN IF EXISTS allow_merchant_subcategories,
  DROP COLUMN IF EXISTS master_category_id;

DROP INDEX IF EXISTS idx_mc_auto_match;
ALTER TABLE merchant_categories
  DROP COLUMN IF EXISTS is_locked_by_admin,
  DROP COLUMN IF EXISTS allow_merchant_subcategories;

COMMIT;
