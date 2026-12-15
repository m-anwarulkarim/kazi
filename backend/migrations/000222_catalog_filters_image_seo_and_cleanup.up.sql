-- Migration 000222: Add badge image_url + SEO metadata to catalog_filters and remove kosher/non-kosher rows

ALTER TABLE catalog_filters
    ADD COLUMN IF NOT EXISTS image_url VARCHAR(500),
    ADD COLUMN IF NOT EXISTS meta_title VARCHAR(160),
    ADD COLUMN IF NOT EXISTS meta_description TEXT,
    ADD COLUMN IF NOT EXISTS meta_keywords TEXT[] NOT NULL DEFAULT '{}';

DELETE FROM catalog_filters
WHERE slug IN ('kosher', 'non-kosher');
