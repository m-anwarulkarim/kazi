DROP INDEX IF EXISTS idx_merchant_category_map_primary;
ALTER TABLE merchant_category_map DROP COLUMN IF EXISTS is_primary;
