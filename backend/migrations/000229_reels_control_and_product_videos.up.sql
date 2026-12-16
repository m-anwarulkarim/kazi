-- 000229: Complete 3-Surface Reels & Product-Video System
-- Adds Admin moderation, ad-promotion, visibility, pinning, country scoping,
-- product-level video/reel attachment, and Admin-controlled reels feed settings.
-- Strictly transactional (no CONCURRENTLY) and 100% idempotent.

-- 1. Extend shoppable_reels with visibility, moderation, ad-promotion, pinning & country scope
ALTER TABLE shoppable_reels
    ADD COLUMN IF NOT EXISTS visibility VARCHAR(24) NOT NULL DEFAULT 'public_and_store',
    ADD COLUMN IF NOT EXISTS main_feed_approved BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS promotion_requested BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS is_promoted BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS ad_campaign_id UUID REFERENCES ad_campaigns(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS pin_order INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS country_id UUID REFERENCES countries(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS primary_product_id UUID REFERENCES products(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS store_fee_minor BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS click_count INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'shoppable_reels_visibility_check'
    ) THEN
        ALTER TABLE shoppable_reels
            ADD CONSTRAINT shoppable_reels_visibility_check
            CHECK (visibility IN ('public_and_store', 'store_only', 'hidden'));
    END IF;
END $$;

-- Backfill country_id from merchants for existing reels
UPDATE shoppable_reels r
SET country_id = m.country_id
FROM merchants m
WHERE r.merchant_id = m.id
  AND r.country_id IS NULL
  AND m.country_id IS NOT NULL;

-- Backfill primary_product_id from first tagged product if present
UPDATE shoppable_reels r
SET primary_product_id = r.product_ids[1]
WHERE r.primary_product_id IS NULL
  AND array_length(r.product_ids, 1) >= 1
  AND EXISTS (SELECT 1 FROM products p WHERE p.id = r.product_ids[1] AND p.deleted_at IS NULL);

CREATE INDEX IF NOT EXISTS idx_shoppable_reels_main_feed
    ON shoppable_reels (status, main_feed_approved, is_promoted DESC, pin_order DESC, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_shoppable_reels_merchant_status
    ON shoppable_reels (merchant_id, status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_shoppable_reels_country
    ON shoppable_reels (country_id) WHERE country_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_shoppable_reels_primary_product
    ON shoppable_reels (primary_product_id) WHERE primary_product_id IS NOT NULL;

-- 2. Extend products with direct video_url and reel_id attachment
ALTER TABLE products
    ADD COLUMN IF NOT EXISTS video_url TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS reel_id UUID REFERENCES shoppable_reels(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_products_reel_id
    ON products (reel_id) WHERE reel_id IS NOT NULL;

-- Backfill products.reel_id & products.video_url from existing published reels
UPDATE products p
SET reel_id = sub.reel_id,
    video_url = CASE WHEN COALESCE(p.video_url, '') = '' THEN sub.video_url ELSE p.video_url END
FROM (
    SELECT DISTINCT ON (r.primary_product_id)
        r.primary_product_id AS product_id,
        r.id AS reel_id,
        r.video_url
    FROM shoppable_reels r
    WHERE r.primary_product_id IS NOT NULL
      AND r.status = 'published'
    ORDER BY r.primary_product_id, r.created_at DESC
) sub
WHERE p.id = sub.product_id
  AND p.reel_id IS NULL;

-- 3. Seed Admin-controlled reels feed & monetization policy in system_settings
INSERT INTO system_settings (key, value, description, setting_group)
VALUES
    ('reels.public_feed_mode', 'approved_and_ads_only', 'Public /reels main feed policy: approved_and_ads_only | random_mix_ads_first | all_active | pinned_only', 'reels'),
    ('reels.require_admin_approval', 'true', 'Whether merchant reels require admin approval before appearing on the main public /reels feed', 'reels'),
    ('reels.store_fee_minor', '0', 'Optional fee in minor currency units charged to stores per reel (0 = free)', 'reels'),
    ('reels.free_store_quota', '0', 'Monthly free reels quota per store (0 = unlimited free store reels)', 'reels')
ON CONFLICT (key) DO NOTHING;
