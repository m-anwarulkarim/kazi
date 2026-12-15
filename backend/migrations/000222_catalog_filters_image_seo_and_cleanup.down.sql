-- Rollback 000222: Drop image_url and SEO metadata columns from catalog_filters

ALTER TABLE catalog_filters
    DROP COLUMN IF EXISTS meta_keywords,
    DROP COLUMN IF EXISTS meta_description,
    DROP COLUMN IF EXISTS meta_title,
    DROP COLUMN IF EXISTS image_url;
