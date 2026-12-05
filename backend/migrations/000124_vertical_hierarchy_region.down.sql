-- Rollback Phase 3 & Phase 6 hierarchy and region columns

DROP INDEX IF EXISTS idx_service_items_parent_id;
ALTER TABLE service_items
    DROP COLUMN IF EXISTS allowed_cities,
    DROP COLUMN IF EXISTS allowed_countries,
    DROP COLUMN IF EXISTS parent_id;

DROP INDEX IF EXISTS idx_business_types_parent_id;
ALTER TABLE business_types
    DROP COLUMN IF EXISTS allowed_cities,
    DROP COLUMN IF EXISTS allowed_countries,
    DROP COLUMN IF EXISTS parent_id;
