-- 000148_master_categories_auto_sync.up.sql
-- Master Categories (merchant_categories) auto-matching & per-category merchant sub-category controls.
BEGIN;

ALTER TABLE merchant_categories
  ADD COLUMN IF NOT EXISTS allow_merchant_subcategories BOOLEAN NOT NULL DEFAULT true,
  ADD COLUMN IF NOT EXISTS is_locked_by_admin BOOLEAN NOT NULL DEFAULT true;

CREATE INDEX IF NOT EXISTS idx_mc_auto_match
  ON merchant_categories (is_active, country_id, vertical_id, service_id, parent_id, sort_order);

ALTER TABLE product_categories
  ADD COLUMN IF NOT EXISTS master_category_id UUID NULL REFERENCES merchant_categories(id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS allow_merchant_subcategories BOOLEAN NOT NULL DEFAULT true;

CREATE UNIQUE INDEX IF NOT EXISTS idx_pc_merchant_master_unique
  ON product_categories (merchant_id, master_category_id)
  WHERE master_category_id IS NOT NULL;

COMMIT;
