-- 000173_ads_wallet_moderation_attribution.down.sql

DROP INDEX IF EXISTS idx_ad_impressions_click_lookup;
DROP INDEX IF EXISTS idx_ad_conversions_merchant_created;
DROP INDEX IF EXISTS idx_ad_conversions_campaign_created;
DROP TABLE IF EXISTS ad_conversions;
DROP TABLE IF EXISTS ad_daily_spend;

ALTER TABLE ad_sets
    DROP COLUMN IF EXISTS cpm_accum_milli;

DROP INDEX IF EXISTS idx_ad_campaigns_approval_status;
ALTER TABLE ad_campaigns
    DROP COLUMN IF EXISTS refunded_budget,
    DROP COLUMN IF EXISTS locked_budget,
    DROP COLUMN IF EXISTS reviewed_at,
    DROP COLUMN IF EXISTS reviewed_by,
    DROP COLUMN IF EXISTS rejection_reason,
    DROP COLUMN IF EXISTS approval_status;
