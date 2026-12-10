-- 000156_filters_units_vertical_scope.up.sql
-- Add vertical_slug scoping ('' = Global / All Verticals) and translations JSONB
-- to catalog_filters and product_unit_groups so filters and measurement units
-- are dynamically managed per vertical across all storefronts.

ALTER TABLE catalog_filters
    ADD COLUMN IF NOT EXISTS vertical_slug VARCHAR(60) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS translations JSONB NOT NULL DEFAULT '{}'::jsonb;

CREATE INDEX IF NOT EXISTS idx_catalog_filters_vertical_active
    ON catalog_filters (vertical_slug, is_active, sort_order);

ALTER TABLE product_unit_groups
    ADD COLUMN IF NOT EXISTS vertical_slug VARCHAR(60) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS translations JSONB NOT NULL DEFAULT '{}'::jsonb;

CREATE INDEX IF NOT EXISTS idx_product_unit_groups_vertical_active
    ON product_unit_groups (vertical_slug, is_active, sort_order);
