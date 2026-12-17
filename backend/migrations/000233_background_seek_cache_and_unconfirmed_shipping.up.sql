-- 000233_background_seek_cache_and_unconfirmed_shipping.up.sql
-- Non-Blocking Background Seek (Voice + Photo + Customer Global Jobs),
-- Local pg_trgm Supplier Cache, Red Unconfirmed Shipping & Commission-Included Merchant Source Price

CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- 1. external_product_cache: pg_trgm fuzzy title index & unconfirmed shipping flag
CREATE INDEX IF NOT EXISTS idx_external_product_cache_title_trgm
    ON external_product_cache USING gin (title gin_trgm_ops);

ALTER TABLE external_product_cache
    ADD COLUMN IF NOT EXISTS delivery_price_unconfirmed BOOLEAN NOT NULL DEFAULT false;

-- 2. Extend merchant_seek_tasks for multimodal & customer background global seek
ALTER TABLE merchant_seek_tasks
    ALTER COLUMN merchant_id DROP NOT NULL;

ALTER TABLE merchant_seek_tasks
    ALTER COLUMN user_id DROP NOT NULL;

ALTER TABLE merchant_seek_tasks
    ADD COLUMN IF NOT EXISTS seeker_role VARCHAR(20) NOT NULL DEFAULT 'merchant',
    ADD COLUMN IF NOT EXISTS search_scope VARCHAR(20) NOT NULL DEFAULT 'global',
    ADD COLUMN IF NOT EXISTS image_url TEXT,
    ADD COLUMN IF NOT EXISTS session_key VARCHAR(120);

CREATE INDEX IF NOT EXISTS idx_merchant_seek_tasks_session
    ON merchant_seek_tasks (session_key, created_at DESC)
    WHERE session_key IS NOT NULL AND session_key <> '';

CREATE INDEX IF NOT EXISTS idx_merchant_seek_tasks_user_role
    ON merchant_seek_tasks (user_id, seeker_role, created_at DESC)
    WHERE user_id IS NOT NULL;

-- 3. Platform Master Affiliate / Dropship store flag
ALTER TABLE merchants
    ADD COLUMN IF NOT EXISTS is_platform_affiliate BOOLEAN NOT NULL DEFAULT false;

-- 4. Admin-configurable sourcing policies
INSERT INTO system_settings (id, key, value, setting_group, description, created_at, updated_at)
VALUES
    (gen_random_uuid(), 'sourcing.max_merchant_markup_pct', '35', 'sourcing', 'Maximum allowed merchant markup percentage over commission-included Source Price', NOW(), NOW()),
    (gen_random_uuid(), 'sourcing.excessive_markup_terms_clause', '"Merchants sourcing inventory through KAZI Sourcing receive a platform-inclusive Source Price and must price fairly within platform markup guidelines. Excessive or predatory price markups may result in listing removal or temporary store suspension."', 'sourcing', 'Merchant Sourcing Terms & Conditions clause shown on Sourcing and Onboarding', NOW(), NOW()),
    (gen_random_uuid(), 'sourcing.enable_local_cache_first', 'true', 'sourcing', 'Query local pg_trgm external_product_cache before slow external scrapes', NOW(), NOW())
ON CONFLICT (key) DO NOTHING;
