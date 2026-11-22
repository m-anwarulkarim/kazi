-- Migration 000065 Down: Real-World Facebook Ads Manager 3-Level Architecture

ALTER TABLE ad_impressions DROP COLUMN IF EXISTS ad_set_id;
ALTER TABLE ad_impressions DROP COLUMN IF EXISTS ad_id;

DROP TABLE IF EXISTS ads;
DROP TABLE IF EXISTS ad_sets;

DROP INDEX IF EXISTS idx_ad_campaigns_objective;
ALTER TABLE ad_campaigns DROP COLUMN IF EXISTS budget_type;
ALTER TABLE ad_campaigns DROP COLUMN IF EXISTS buying_type;
ALTER TABLE ad_campaigns DROP COLUMN IF EXISTS objective;
