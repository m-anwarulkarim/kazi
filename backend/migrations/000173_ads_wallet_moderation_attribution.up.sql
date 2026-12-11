-- 000173_ads_wallet_moderation_attribution.up.sql
-- Adds Merchant Ad Wallet escrow, Admin moderation workflow, true daily budget tracking,
-- exact fractional CPM billing accumulator, and 24h order conversion/ROAS attribution.

-- 1. Moderation & wallet escrow columns on ad_campaigns
ALTER TABLE ad_campaigns
    ADD COLUMN IF NOT EXISTS approval_status  VARCHAR(20) NOT NULL DEFAULT 'approved'
        CHECK (approval_status IN ('pending_review', 'approved', 'rejected')),
    ADD COLUMN IF NOT EXISTS rejection_reason TEXT,
    ADD COLUMN IF NOT EXISTS reviewed_by      UUID REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS reviewed_at      TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS locked_budget    BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS refunded_budget  BIGINT NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_ad_campaigns_approval_status
    ON ad_campaigns (approval_status, created_at DESC);

-- 2. Exact fractional CPM accumulator on ad_sets (1/1000th of a minor unit = 1 milli-paisa)
ALTER TABLE ad_sets
    ADD COLUMN IF NOT EXISTS cpm_accum_milli BIGINT NOT NULL DEFAULT 0;

-- 3. Allow 'draft' in ad_sets.status and ads.status CHECK constraints
DO $$
DECLARE
    c_name TEXT;
BEGIN
    SELECT conname INTO c_name
    FROM pg_constraint
    WHERE conrelid = 'ad_sets'::regclass
      AND contype = 'c'
      AND pg_get_constraintdef(oid) LIKE '%status%';
    IF c_name IS NOT NULL THEN
        EXECUTE format('ALTER TABLE ad_sets DROP CONSTRAINT %I', c_name);
    END IF;
    ALTER TABLE ad_sets
        ADD CONSTRAINT ad_sets_status_check
        CHECK (status IN ('draft', 'active', 'paused', 'completed', 'archived'));

    c_name := NULL;
    SELECT conname INTO c_name
    FROM pg_constraint
    WHERE conrelid = 'ads'::regclass
      AND contype = 'c'
      AND pg_get_constraintdef(oid) LIKE '%status%';
    IF c_name IS NOT NULL THEN
        EXECUTE format('ALTER TABLE ads DROP CONSTRAINT %I', c_name);
    END IF;
    ALTER TABLE ads
        ADD CONSTRAINT ads_status_check
        CHECK (status IN ('draft', 'active', 'paused', 'archived'));
END $$;

-- 4. Daily spend table for true per-day budget resets (budget_type = 'daily')
CREATE TABLE IF NOT EXISTS ad_daily_spend (
    ad_set_id  UUID   NOT NULL REFERENCES ad_sets(id) ON DELETE CASCADE,
    spend_date DATE   NOT NULL,
    spent      BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (ad_set_id, spend_date)
);

-- 5. Real order conversion / ROAS attribution table (24h click-to-order window)
CREATE TABLE IF NOT EXISTS ad_conversions (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id        UUID NOT NULL REFERENCES ad_campaigns(id) ON DELETE CASCADE,
    ad_set_id          UUID REFERENCES ad_sets(id) ON DELETE SET NULL,
    ad_id              UUID REFERENCES ads(id) ON DELETE SET NULL,
    impression_id      UUID,
    order_id           UUID NOT NULL UNIQUE REFERENCES orders(id) ON DELETE CASCADE,
    merchant_id        UUID REFERENCES merchants(id) ON DELETE SET NULL,
    user_id            UUID REFERENCES users(id) ON DELETE SET NULL,
    attributed_revenue BIGINT NOT NULL DEFAULT 0,
    currency_code      VARCHAR(8) NOT NULL DEFAULT 'BDT',
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_ad_conversions_campaign_created
    ON ad_conversions (campaign_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_ad_conversions_merchant_created
    ON ad_conversions (merchant_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_ad_impressions_click_lookup
    ON ad_impressions (user_id, campaign_id, created_at DESC)
    WHERE clicked = true;
