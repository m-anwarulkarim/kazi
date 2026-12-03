-- 000115_category_tree.down.sql
DROP INDEX IF EXISTS idx_product_categories_merchant_slug;
DROP INDEX IF EXISTS idx_product_categories_parent_id;
ALTER TABLE product_categories
    DROP COLUMN IF EXISTS slug,
    DROP COLUMN IF EXISTS icon_url,
    DROP COLUMN IF EXISTS parent_id;
