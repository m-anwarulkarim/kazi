-- Rollback Migration 000168

DROP INDEX IF EXISTS idx_ad_sets_status_country_service;
ALTER TABLE ad_sets
    DROP COLUMN IF EXISTS service_slug,
    DROP COLUMN IF EXISTS currency_code,
    DROP COLUMN IF EXISTS country_id;

DROP INDEX IF EXISTS idx_ad_campaigns_status_country_service;
ALTER TABLE ad_campaigns
    DROP COLUMN IF EXISTS service_slug,
    DROP COLUMN IF EXISTS currency_code,
    DROP COLUMN IF EXISTS country_id;

DROP INDEX IF EXISTS idx_ad_impressions_campaign_created;
DROP TABLE IF EXISTS ad_impressions_default;
