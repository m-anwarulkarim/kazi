-- 000163_batch2_store_models_landmark_cod_and_country_soft_delete.up.sql
-- Batch 2:
-- 1. Ensure convenience_store exists under grocery_retail with distinct icon 'shopping-bag'
-- 2. merchants: business_models, landmark, cod_enabled, cod_status
-- 3. drivers: landmark
-- 4. countries: deleted_at soft-delete column + index

INSERT INTO services (vertical_id, slug, name, name_bn, icon, sort_order, is_active, status)
SELECT v.id, 'convenience_store', 'Convenience Store', 'কনভেনিয়েন্স স্টোর', 'shopping-bag', 35, true, 'active'
FROM verticals v
WHERE v.slug = 'grocery_retail'
ON CONFLICT (slug) DO UPDATE
SET icon = 'shopping-bag',
    updated_at = now();

ALTER TABLE merchants
    ADD COLUMN IF NOT EXISTS business_models TEXT[] NOT NULL DEFAULT ARRAY['B2C']::TEXT[],
    ADD COLUMN IF NOT EXISTS landmark VARCHAR(255) NULL,
    ADD COLUMN IF NOT EXISTS cod_enabled BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS cod_status VARCHAR(24) NOT NULL DEFAULT 'disabled';

ALTER TABLE drivers
    ADD COLUMN IF NOT EXISTS landmark VARCHAR(255) NULL;

ALTER TABLE countries
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ NULL;

CREATE INDEX IF NOT EXISTS idx_countries_deleted_at ON countries(deleted_at);
