-- 000139_verticals_and_services_tree.down.sql
BEGIN;

DROP INDEX IF EXISTS idx_merchant_services_service;
DROP INDEX IF EXISTS idx_merchant_services_merchant;
DROP TABLE IF EXISTS merchant_services;

ALTER TABLE business_types
  DROP COLUMN IF EXISTS service_id,
  DROP COLUMN IF EXISTS vertical_id;

DROP INDEX IF EXISTS idx_country_services_country_active;
DROP TABLE IF EXISTS country_services;

DROP INDEX IF EXISTS idx_services_vertical_active;
DROP TABLE IF EXISTS services;

DROP TABLE IF EXISTS verticals;

COMMIT;
