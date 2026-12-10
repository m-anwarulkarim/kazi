-- 000151_zone_services_soft_delete_and_change_scope.down.sql
BEGIN;

DROP INDEX IF EXISTS idx_mcr_request_type;
DROP INDEX IF EXISTS idx_mcr_merchant;
ALTER TABLE merchant_change_requests DROP CONSTRAINT IF EXISTS mcr_request_type_check;
ALTER TABLE merchant_change_requests DROP COLUMN IF EXISTS request_type;
ALTER TABLE merchant_change_requests DROP COLUMN IF EXISTS merchant_id;

DROP TABLE IF EXISTS zone_services;

DROP INDEX IF EXISTS idx_country_services_not_deleted;
DROP INDEX IF EXISTS idx_services_not_deleted;
DROP INDEX IF EXISTS idx_verticals_not_deleted;

ALTER TABLE country_services DROP CONSTRAINT IF EXISTS country_services_status_check;
ALTER TABLE services DROP CONSTRAINT IF EXISTS services_status_check;
ALTER TABLE verticals DROP CONSTRAINT IF EXISTS verticals_status_check;

ALTER TABLE country_services DROP COLUMN IF EXISTS deleted_at, DROP COLUMN IF EXISTS status;
ALTER TABLE services DROP COLUMN IF EXISTS deleted_at, DROP COLUMN IF EXISTS status;
ALTER TABLE verticals DROP COLUMN IF EXISTS deleted_at, DROP COLUMN IF EXISTS status;

COMMIT;
