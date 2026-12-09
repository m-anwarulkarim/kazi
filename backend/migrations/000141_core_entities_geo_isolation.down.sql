-- 000141_core_entities_geo_isolation.down.sql
BEGIN;

DROP INDEX IF EXISTS idx_merchant_promotions_country_zone_active;
ALTER TABLE merchant_promotions
  DROP COLUMN IF EXISTS vertical_id,
  DROP COLUMN IF EXISTS zone_id,
  DROP COLUMN IF EXISTS country_id;

DROP INDEX IF EXISTS idx_flash_sales_country_zone_active;
ALTER TABLE flash_sales
  DROP COLUMN IF EXISTS vertical_id,
  DROP COLUMN IF EXISTS zone_id,
  DROP COLUMN IF EXISTS country_id;

DROP INDEX IF EXISTS idx_coupons_country_zone_active;
ALTER TABLE coupons
  DROP COLUMN IF EXISTS service_id,
  DROP COLUMN IF EXISTS vertical_id,
  DROP COLUMN IF EXISTS zone_id,
  DROP COLUMN IF EXISTS country_id;

DROP INDEX IF EXISTS idx_campaigns_country_zone_active;
ALTER TABLE campaigns
  DROP COLUMN IF EXISTS service_id,
  DROP COLUMN IF EXISTS vertical_id,
  DROP COLUMN IF EXISTS zone_id,
  DROP COLUMN IF EXISTS country_id;

DROP INDEX IF EXISTS idx_banners_country_zone_pos;
ALTER TABLE banners
  DROP COLUMN IF EXISTS service_id,
  DROP COLUMN IF EXISTS vertical_id,
  DROP COLUMN IF EXISTS zone_id,
  DROP COLUMN IF EXISTS country_id;

DROP INDEX IF EXISTS idx_user_addresses_country_zone;
ALTER TABLE user_addresses
  DROP COLUMN IF EXISTS lng,
  DROP COLUMN IF EXISTS lat,
  DROP COLUMN IF EXISTS zone_id,
  DROP COLUMN IF EXISTS country_id;

DROP INDEX IF EXISTS idx_users_country_zone;
ALTER TABLE users
  DROP COLUMN IF EXISTS zone_id,
  DROP COLUMN IF EXISTS country_id;

DROP INDEX IF EXISTS idx_orders_country_vertical;
DROP INDEX IF EXISTS idx_orders_country_zone_status;
ALTER TABLE orders
  DROP COLUMN IF EXISTS delivery_lng,
  DROP COLUMN IF EXISTS delivery_lat,
  DROP COLUMN IF EXISTS service_id,
  DROP COLUMN IF EXISTS vertical_id,
  DROP COLUMN IF EXISTS zone_id,
  DROP COLUMN IF EXISTS country_id;

DROP INDEX IF EXISTS idx_drivers_country_zone_status;

DELETE FROM merchant_services;

DROP INDEX IF EXISTS idx_merchants_country_vertical_service;
DROP INDEX IF EXISTS idx_merchants_country_zone_status;
ALTER TABLE merchants
  DROP COLUMN IF EXISTS lng,
  DROP COLUMN IF EXISTS lat,
  DROP COLUMN IF EXISTS service_id,
  DROP COLUMN IF EXISTS vertical_id;

COMMIT;
