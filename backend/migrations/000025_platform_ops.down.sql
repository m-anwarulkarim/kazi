-- Rollback Migration 000025: Platform Ops

DELETE FROM loyalty_tiers WHERE name IN ('Bronze','Silver','Gold','Platinum');
DELETE FROM bot_crawler_policies;
DELETE FROM subscription_plans WHERE name IN ('KAZI Prime','KAZI Prime Plus');

DROP TABLE IF EXISTS gallery_media;
DROP TABLE IF EXISTS bot_crawler_policies;
DROP TABLE IF EXISTS bot_activity_logs;
DROP TABLE IF EXISTS visitor_logs;
DROP TABLE IF EXISTS activity_logs;
DROP TABLE IF EXISTS system_settings;
DROP TABLE IF EXISTS blocked_ips;
DROP TABLE IF EXISTS payment_gateway_logs;
DROP TABLE IF EXISTS rider_cash_limits;
DROP TABLE IF EXISTS courier_consignments;
DROP TABLE IF EXISTS favorite_merchants;
DROP TABLE IF EXISTS refund_claims;
DROP TABLE IF EXISTS promo_banners;
