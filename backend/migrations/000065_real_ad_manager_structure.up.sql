-- Migration 000065: Real-World Facebook Ads Manager 3-Level Architecture
-- Up Migration: ad_campaigns enhancements, ad_sets, ads (creatives), and impressions linking

-- 1. Upgrade ad_campaigns (Level 1: Campaign)
ALTER TABLE ad_campaigns
    ADD COLUMN IF NOT EXISTS objective VARCHAR(30) DEFAULT 'traffic',
    ADD COLUMN IF NOT EXISTS buying_type VARCHAR(20) DEFAULT 'auction',
    ADD COLUMN IF NOT EXISTS budget_type VARCHAR(20) DEFAULT 'adset';

ALTER TABLE ad_campaigns DROP CONSTRAINT IF EXISTS ad_campaigns_status_check;
ALTER TABLE ad_campaigns ADD CONSTRAINT ad_campaigns_status_check 
    CHECK (status IN ('draft', 'active', 'paused', 'completed', 'exhausted', 'archived'));

ALTER TABLE ad_campaigns DROP CONSTRAINT IF EXISTS ad_campaigns_type_check;
ALTER TABLE ad_campaigns ADD CONSTRAINT ad_campaigns_type_check 
    CHECK (type IN ('sponsored_search', 'banner', 'checkout', 'featured', 'notification_push', 'category_takeover'));

ALTER TABLE ad_campaigns ALTER COLUMN merchant_id DROP NOT NULL;

CREATE INDEX IF NOT EXISTS idx_ad_campaigns_objective ON ad_campaigns(objective);

-- 2. Create ad_sets (Level 2: Targeting, Placement, Bidding, Budget, Schedule)
CREATE TABLE IF NOT EXISTS ad_sets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id     UUID NOT NULL REFERENCES ad_campaigns(id) ON DELETE CASCADE,
    merchant_id     UUID REFERENCES merchants(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    status          VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'paused', 'completed', 'archived')),
    bid_model       VARCHAR(10) DEFAULT 'cpc' CHECK (bid_model IN ('cpc', 'cpm', 'cpa')),
    bid_amount      BIGINT NOT NULL DEFAULT 500, -- in paisa (5 BDT)
    budget_type     VARCHAR(20) DEFAULT 'daily' CHECK (budget_type IN ('daily', 'lifetime')),
    budget          BIGINT NOT NULL DEFAULT 50000, -- in paisa (500 BDT)
    spent           BIGINT NOT NULL DEFAULT 0,
    placements      JSONB NOT NULL DEFAULT '["sponsored_search", "banner"]'::jsonb,
    audience_type   VARCHAR(20) DEFAULT 'core' CHECK (audience_type IN ('core', 'behavioral', 'retargeting', 'lookalike')),
    targeting       JSONB DEFAULT '{}'::jsonb,
    starts_at       TIMESTAMPTZ,
    ends_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_ad_sets_campaign_id ON ad_sets(campaign_id);
CREATE INDEX IF NOT EXISTS idx_ad_sets_merchant_id ON ad_sets(merchant_id);
CREATE INDEX IF NOT EXISTS idx_ad_sets_status ON ad_sets(status);

-- 3. Create ads (Level 3: Creatives, Visuals, Media, Copy, CTA, Link)
CREATE TABLE IF NOT EXISTS ads (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id     UUID NOT NULL REFERENCES ad_campaigns(id) ON DELETE CASCADE,
    ad_set_id       UUID NOT NULL REFERENCES ad_sets(id) ON DELETE CASCADE,
    merchant_id     UUID REFERENCES merchants(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    status          VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'paused', 'archived')),
    format          VARCHAR(30) DEFAULT 'single_image' CHECK (format IN ('single_image', 'carousel', 'text_banner', 'video')),
    headline        VARCHAR(255),
    body            TEXT,
    media_url       TEXT,
    carousel_cards  JSONB DEFAULT '[]'::jsonb,
    cta_text        VARCHAR(50) DEFAULT 'Order Now',
    cta_link        TEXT,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_ads_ad_set_id ON ads(ad_set_id);
CREATE INDEX IF NOT EXISTS idx_ads_campaign_id ON ads(campaign_id);
CREATE INDEX IF NOT EXISTS idx_ads_merchant_id ON ads(merchant_id);
CREATE INDEX IF NOT EXISTS idx_ads_status ON ads(status);

-- 4. Update ad_impressions table
ALTER TABLE ad_impressions 
    ADD COLUMN IF NOT EXISTS ad_id UUID REFERENCES ads(id) ON DELETE CASCADE,
    ADD COLUMN IF NOT EXISTS ad_set_id UUID REFERENCES ad_sets(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS idx_ad_impressions_ad_id ON ad_impressions(ad_id);
CREATE INDEX IF NOT EXISTS idx_ad_impressions_ad_set_id ON ad_impressions(ad_set_id);

-- 5. Backfill existing legacy campaigns into ad_sets & ads
DO $$
DECLARE
    rec RECORD;
    v_ad_set_id UUID;
BEGIN
    FOR rec IN SELECT * FROM ad_campaigns LOOP
        -- Check if ad_set already exists
        IF NOT EXISTS (SELECT 1 FROM ad_sets WHERE campaign_id = rec.id) THEN
            INSERT INTO ad_sets (
                id, campaign_id, merchant_id, name, status, bid_model, bid_amount,
                budget_type, budget, spent, placements, targeting, starts_at, ends_at, created_at, updated_at
            ) VALUES (
                gen_random_uuid(),
                rec.id,
                rec.merchant_id,
                COALESCE(rec.name, 'Default Set') || ' - Ad Set',
                CASE WHEN rec.status = 'active' THEN 'active' ELSE 'paused' END,
                'cpc',
                COALESCE(rec.bid_amount, 500),
                'daily',
                COALESCE(rec.budget_daily, rec.budget_total, 50000),
                COALESCE(rec.spent_total, 0),
                jsonb_build_array(COALESCE(rec.type, 'sponsored_search')),
                COALESCE(rec.targeting, '{}'::jsonb),
                rec.starts_at,
                rec.ends_at,
                rec.created_at,
                rec.updated_at
            ) RETURNING id INTO v_ad_set_id;

            INSERT INTO ads (
                id, campaign_id, ad_set_id, merchant_id, name, status, format,
                headline, body, cta_text, created_at, updated_at
            ) VALUES (
                gen_random_uuid(),
                rec.id,
                v_ad_set_id,
                rec.merchant_id,
                COALESCE(rec.name, 'Default Creative') || ' - Ad Creative',
                CASE WHEN rec.status = 'active' THEN 'active' ELSE 'paused' END,
                'single_image',
                COALESCE(rec.name, 'Special Offer'),
                'Order now from your favorite store',
                'Order Now',
                rec.created_at,
                rec.updated_at
            );
        END IF;
    END LOOP;
END $$;
