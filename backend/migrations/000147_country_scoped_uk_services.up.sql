-- 000147_country_scoped_uk_services.up.sql
-- Ensure UK-specific services (such as pound_store) exist in the catalog for GB
-- while being explicitly disabled (is_active = false) in Bangladesh (BD).
-- Idempotent and safe to run multiple times.
BEGIN;

-- Ensure pound_store exists under grocery_retail vertical so GB merchants can select it.
INSERT INTO services (vertical_id, slug, name, name_bn, icon, sort_order, is_active)
SELECT v.id, 'pound_store', 'Pound Store', 'পাউন্ড স্টোর', 'pound-sterling', 25, true
FROM verticals v
WHERE v.slug = 'grocery_retail'
ON CONFLICT (slug) DO UPDATE SET
  vertical_id = EXCLUDED.vertical_id,
  name        = EXCLUDED.name,
  icon        = COALESCE(services.icon, EXCLUDED.icon),
  is_active   = true,
  updated_at  = now();

-- Enable pound_store for GB (United Kingdom).
INSERT INTO country_services (country_id, service_id, is_active, sort_order)
SELECT c.id, s.id, true, s.sort_order
FROM countries c
JOIN services s ON s.slug = 'pound_store'
WHERE c.code = 'GB'
ON CONFLICT (country_id, service_id) DO UPDATE SET
  is_active  = true,
  updated_at = now();

-- Explicitly disable UK-only services for BD (Bangladesh) so they never leak into BD.
INSERT INTO country_services (country_id, service_id, is_active, sort_order)
SELECT c.id, s.id, false, s.sort_order
FROM countries c
JOIN services s ON s.slug IN ('pound_store', 'off_licence', 'fish_and_chips', 'chip_shop')
WHERE c.code = 'BD'
ON CONFLICT (country_id, service_id) DO UPDATE SET
  is_active  = false,
  updated_at = now();

COMMIT;
