-- Ad-hoc verification for migrations 000138..000142. Not part of the numbered
-- migration chain — just run this manually after applying them:
--   psql "$DATABASE_URL" -f backend/migrations/verify_000138_000142.sql

\echo '--- countries: new columns populated for BD and GB ---'
SELECT code, currency_code, currency_symbol, phone_code, distance_unit, default_lat, default_lng, is_active
FROM countries WHERE code IN ('BD', 'GB');

\echo '--- zones: country_id should be 0 NULLs where city_id is set ---'
SELECT count(*) AS zones_missing_country_id
FROM zones z JOIN cities c ON c.id = z.city_id
WHERE z.country_id IS NULL;

\echo '--- verticals / services / country_services exist with seeded rows ---'
SELECT (SELECT count(*) FROM verticals) AS verticals,
       (SELECT count(*) FROM services) AS services,
       (SELECT count(*) FROM country_services) AS country_services;

\echo '--- product_modifier_groups / product_modifier_options exist ---'
SELECT (SELECT count(*) FROM product_modifier_groups) AS modifier_groups,
       (SELECT count(*) FROM product_modifier_options) AS modifier_options,
       (SELECT count(*) FROM product_variants) AS legacy_variants,
       (SELECT count(*) FROM product_addons) AS legacy_addons;

\echo '--- modifier-group CHECK constraints hold for every row ---'
SELECT count(*) AS violating_rows FROM product_modifier_groups
WHERE NOT (
  (selection_type = 'single' AND max_select = 1) OR
  (selection_type = 'multiple' AND max_select >= 1)
) OR NOT (min_select >= 0 AND min_select <= max_select);

\echo '--- core tables: country_id / zone_id present and indexed ---'
SELECT
  (SELECT count(*) FROM merchants WHERE country_id IS NOT NULL) AS merchants_scoped,
  (SELECT count(*) FROM drivers WHERE country_id IS NOT NULL) AS drivers_scoped,
  (SELECT count(*) FROM orders WHERE country_id IS NOT NULL) AS orders_scoped,
  (SELECT count(*) FROM users WHERE country_id IS NOT NULL) AS users_scoped,
  (SELECT count(*) FROM user_addresses WHERE country_id IS NOT NULL) AS addresses_scoped;

SELECT tablename, indexname FROM pg_indexes
WHERE tablename IN ('merchants','drivers','orders','users','user_addresses','banners','campaigns','coupons','flash_sales','merchant_promotions')
  AND indexname LIKE '%country%'
ORDER BY tablename, indexname;
