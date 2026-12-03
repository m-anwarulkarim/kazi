-- 000116_cuisine_enhancements.down.sql

DROP TABLE IF EXISTS cuisine_category_suggestions;
DROP TABLE IF EXISTS product_category_links;
DROP TABLE IF EXISTS product_cuisines;

DROP INDEX IF EXISTS idx_mc_featured;

ALTER TABLE merchant_categories
    DROP COLUMN IF EXISTS is_featured,
    DROP COLUMN IF EXISTS color_hex,
    DROP COLUMN IF EXISTS description_bn,
    DROP COLUMN IF EXISTS description,
    DROP COLUMN IF EXISTS cover_url;
