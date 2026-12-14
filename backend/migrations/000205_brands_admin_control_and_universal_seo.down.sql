-- 000205_brands_admin_control_and_universal_seo.down.sql

BEGIN;

ALTER TABLE product_categories
    DROP COLUMN IF EXISTS meta_keywords,
    DROP COLUMN IF EXISTS meta_description,
    DROP COLUMN IF EXISTS meta_title;

ALTER TABLE master_products
    DROP COLUMN IF EXISTS meta_keywords,
    DROP COLUMN IF EXISTS meta_description,
    DROP COLUMN IF EXISTS meta_title,
    DROP COLUMN IF EXISTS slug;

ALTER TABLE products
    DROP COLUMN IF EXISTS meta_keywords,
    DROP COLUMN IF EXISTS meta_description,
    DROP COLUMN IF EXISTS meta_title,
    DROP COLUMN IF EXISTS slug;

DROP INDEX IF EXISTS idx_brands_status;
DROP INDEX IF EXISTS idx_brands_vertical_slugs;

ALTER TABLE brands
    DROP COLUMN IF EXISTS meta_keywords,
    DROP COLUMN IF EXISTS meta_description,
    DROP COLUMN IF EXISTS meta_title,
    DROP COLUMN IF EXISTS status,
    DROP COLUMN IF EXISTS vertical_slugs;

COMMIT;
