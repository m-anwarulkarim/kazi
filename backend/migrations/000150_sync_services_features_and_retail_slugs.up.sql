-- 000150_sync_services_features_and_retail_slugs.up.sql
-- 1) Ensure the grocery_retail vertical has distinct child services for
--    super_store, convenience_store, and corner_shop (grocery, supermarket,
--    pound_store, fashion, electronics already exist from 000142/000147).
-- 2) Seed business_type_feature_flags so prescription_vault defaults to
--    false for every non-pharmacy service slug, and true for pharmacy.
-- 3) Guardrail: explicitly clean up any pre-existing wrongly-enabled rows.
-- Idempotent and safe to run more than once.
BEGIN;

INSERT INTO services (vertical_id, slug, name, name_bn, icon, sort_order, is_active)
SELECT v.id, x.slug, x.name, x.name_bn, x.icon, x.sort_order, true
FROM (VALUES
  ('super_store',       'Super Store',        'সুপার স্টোর',        'shopping-bag', 50),
  ('convenience_store', 'Convenience Store',  'কনভিনিয়েন্স স্টোর',   'store',        60),
  ('corner_shop',       'Corner Shop',         'কর্নার শপ',           'store',        70)
) AS x(slug, name, name_bn, icon, sort_order)
JOIN verticals v ON v.slug = 'grocery_retail'
ON CONFLICT (slug) DO NOTHING;

-- prescription_vault is explicitly OFF for every non-pharmacy service.
INSERT INTO business_type_feature_flags (business_type, feature_key, enabled)
SELECT s.slug, 'prescription_vault', false
FROM services s
WHERE s.slug NOT IN ('pharmacy', 'healthcare', 'medicine')
ON CONFLICT (business_type, feature_key) DO NOTHING;

-- prescription_vault is explicitly ON for pharmacy.
INSERT INTO business_type_feature_flags (business_type, feature_key, enabled)
VALUES ('pharmacy', 'prescription_vault', true)
ON CONFLICT (business_type, feature_key) DO UPDATE SET
  enabled = true, updated_at = now();

-- Guardrail: clean up any rows that were accidentally left enabled for a
-- non-pharmacy business type by earlier admin actions or seed data.
UPDATE business_type_feature_flags
SET enabled = false, updated_at = now()
WHERE feature_key = 'prescription_vault'
  AND business_type NOT IN ('pharmacy', 'healthcare', 'medicine');

COMMIT;
