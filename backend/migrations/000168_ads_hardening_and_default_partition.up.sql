-- Migration 000168: Ads Hardening, Default Impression Partition & Multi-Country/Vertical Columns

-- 1. Fix ad_impressions partition time-bomb with an idempotent DEFAULT partition
CREATE TABLE IF NOT EXISTS ad_impressions_default
    PARTITION OF ad_impressions DEFAULT;

CREATE INDEX IF NOT EXISTS idx_ad_impressions_campaign_created
    ON ad_impressions (campaign_id, created_at DESC);

-- 2. Add multi-country, currency & vertical/service scoping to ad_campaigns
ALTER TABLE ad_campaigns
    ADD COLUMN IF NOT EXISTS country_id UUID NULL REFERENCES countries(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS currency_code VARCHAR(8) NOT NULL DEFAULT 'BDT',
    ADD COLUMN IF NOT EXISTS service_slug VARCHAR(64) NULL;

CREATE INDEX IF NOT EXISTS idx_ad_campaigns_status_country_service
    ON ad_campaigns (status, country_id, service_slug);

-- 3. Add multi-country, currency & vertical/service scoping to ad_sets
ALTER TABLE ad_sets
    ADD COLUMN IF NOT EXISTS country_id UUID NULL REFERENCES countries(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS currency_code VARCHAR(8) NOT NULL DEFAULT 'BDT',
    ADD COLUMN IF NOT EXISTS service_slug VARCHAR(64) NULL;

CREATE INDEX IF NOT EXISTS idx_ad_sets_status_country_service
    ON ad_sets (status, country_id, service_slug);
