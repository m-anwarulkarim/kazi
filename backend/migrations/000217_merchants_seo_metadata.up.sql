-- 000217_merchants_seo_metadata.up.sql
-- Adds universal SEO metadata columns (meta_title, meta_description, meta_keywords)
-- to merchants so both Admin Store forms and Merchant Store Settings can persist
-- store-level search & OpenGraph metadata (matching 000205 & 000216).

BEGIN;

ALTER TABLE merchants
    ADD COLUMN IF NOT EXISTS meta_title VARCHAR(160),
    ADD COLUMN IF NOT EXISTS meta_description TEXT,
    ADD COLUMN IF NOT EXISTS meta_keywords TEXT[] NOT NULL DEFAULT '{}';

COMMIT;
