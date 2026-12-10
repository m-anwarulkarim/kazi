-- 000155_entity_translations_jsonb.up.sql
-- Add backward-compatible translations JSONB column to catalog & platform tables.
-- Existing *_bn and *_en columns are intentionally preserved for backward compatibility.

DO $$
DECLARE
    tbl TEXT;
    target_tables TEXT[] := ARRAY[
        'merchant_categories',
        'product_categories',
        'products',
        'cuisines',
        'verticals',
        'services',
        'service_items',
        'business_types',
        'home_sections',
        'campaigns',
        'claimable_offers',
        'tutorials',
        'vertical_offers',
        'service_offers'
    ];
BEGIN
    FOREACH tbl IN ARRAY target_tables LOOP
        IF EXISTS (
            SELECT 1 FROM information_schema.tables
            WHERE table_schema = 'public' AND table_name = tbl
        ) THEN
            EXECUTE format(
                'ALTER TABLE %I ADD COLUMN IF NOT EXISTS translations JSONB NOT NULL DEFAULT ''{}''::jsonb',
                tbl
            );
        END IF;
    END LOOP;
END $$;
