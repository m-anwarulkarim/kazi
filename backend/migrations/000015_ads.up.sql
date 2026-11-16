-- ============================================================================
-- Migration 000015: Ads & Retail Media (2 tables)
-- ============================================================================

-- 1. ad_campaigns
CREATE TABLE ad_campaigns (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    name            VARCHAR(200),
    type            VARCHAR(20) CHECK (type IN ('sponsored_search','banner','checkout','featured')),
    budget_total    BIGINT,
    budget_daily    BIGINT,
    spent_total     BIGINT DEFAULT 0,
    bid_amount      BIGINT,
    targeting       JSONB,
    status          VARCHAR(20) DEFAULT 'draft' CHECK (status IN ('draft','active','paused','completed','exhausted')),
    starts_at       TIMESTAMPTZ,
    ends_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_ad_campaigns_merchant_id ON ad_campaigns(merchant_id);
CREATE INDEX idx_ad_campaigns_status ON ad_campaigns(status);

-- 2. ad_impressions (partitioned by day — very high volume)
CREATE TABLE ad_impressions (
    id              UUID NOT NULL DEFAULT gen_random_uuid(),
    campaign_id     UUID NOT NULL REFERENCES ad_campaigns(id) ON DELETE CASCADE,
    user_id         UUID REFERENCES users(id),
    placement       VARCHAR(30),
    clicked         BOOLEAN DEFAULT false,
    converted       BOOLEAN DEFAULT false,
    cost            BIGINT DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT now(),

    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE ad_impressions_y2026m11_d01_15 PARTITION OF ad_impressions
    FOR VALUES FROM ('2026-11-01') TO ('2026-11-16');
CREATE TABLE ad_impressions_y2026m11_d16_30 PARTITION OF ad_impressions
    FOR VALUES FROM ('2026-11-16') TO ('2026-12-01');
CREATE TABLE ad_impressions_y2026m12_d01_15 PARTITION OF ad_impressions
    FOR VALUES FROM ('2026-12-01') TO ('2026-12-16');
CREATE TABLE ad_impressions_y2026m12_d16_31 PARTITION OF ad_impressions
    FOR VALUES FROM ('2026-12-16') TO ('2027-01-01');

CREATE INDEX idx_ad_impressions_campaign_id ON ad_impressions(campaign_id);
CREATE INDEX idx_ad_impressions_created_at ON ad_impressions USING BRIN(created_at);
