-- 000156_filters_units_vertical_scope.down.sql
DROP INDEX IF EXISTS idx_product_unit_groups_vertical_active;
DROP INDEX IF EXISTS idx_catalog_filters_vertical_active;

ALTER TABLE product_unit_groups
    DROP COLUMN IF EXISTS vertical_slug,
    DROP COLUMN IF EXISTS translations;

ALTER TABLE catalog_filters
    DROP COLUMN IF EXISTS vertical_slug,
    DROP COLUMN IF EXISTS translations;
