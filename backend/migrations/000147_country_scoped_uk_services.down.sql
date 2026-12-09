-- 000147_country_scoped_uk_services.down.sql
BEGIN;

DELETE FROM country_services
WHERE service_id IN (SELECT id FROM services WHERE slug = 'pound_store')
  AND country_id IN (SELECT id FROM countries WHERE code IN ('BD', 'GB'));

COMMIT;
