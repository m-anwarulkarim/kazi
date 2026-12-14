-- 000216_verticals_services_seo.up.sql
-- Adds universal SEO metadata columns (meta_title, meta_description, meta_keywords)
-- to verticals and services, matching 000205 (TEXT[] NOT NULL DEFAULT '{}').

BEGIN;

ALTER TABLE verticals
    ADD COLUMN IF NOT EXISTS meta_title VARCHAR(160),
    ADD COLUMN IF NOT EXISTS meta_description TEXT,
    ADD COLUMN IF NOT EXISTS meta_keywords TEXT[] NOT NULL DEFAULT '{}';

ALTER TABLE services
    ADD COLUMN IF NOT EXISTS meta_title VARCHAR(160),
    ADD COLUMN IF NOT EXISTS meta_description TEXT,
    ADD COLUMN IF NOT EXISTS meta_keywords TEXT[] NOT NULL DEFAULT '{}';

COMMIT;
