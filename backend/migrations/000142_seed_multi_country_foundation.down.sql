-- 000142_seed_multi_country_foundation.down.sql
-- Removes only what this migration seeded. Per explicit requirement: never
-- deletes the BD/GB rows in `countries` (deleting them would cascade-delete
-- existing zones/merchants/orders that reference them) — only the new columns
-- this seed touched on those rows are left as they are too, since countries
-- rows themselves are left completely untouched.
BEGIN;

-- Null out every reference to the rows this migration is about to delete, so
-- the deletes below never hit a foreign-key violation.
UPDATE merchants SET service_id = NULL, vertical_id = NULL;
UPDATE orders SET service_id = NULL, vertical_id = NULL;
UPDATE banners SET service_id = NULL, vertical_id = NULL;
UPDATE campaigns SET service_id = NULL, vertical_id = NULL;
UPDATE coupons SET service_id = NULL, vertical_id = NULL;
UPDATE flash_sales SET vertical_id = NULL;
UPDATE merchant_categories SET service_id = NULL, vertical_id = NULL;
UPDATE merchant_promotions SET vertical_id = NULL;
UPDATE business_types SET service_id = NULL, vertical_id = NULL;
DELETE FROM merchant_services;
DELETE FROM country_services;

DELETE FROM services;
DELETE FROM verticals;

COMMIT;
