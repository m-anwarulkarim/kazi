-- 000217_merchants_seo_metadata.down.sql

BEGIN;

ALTER TABLE merchants
    DROP COLUMN IF EXISTS meta_keywords,
    DROP COLUMN IF EXISTS meta_description,
    DROP COLUMN IF EXISTS meta_title;

COMMIT;
