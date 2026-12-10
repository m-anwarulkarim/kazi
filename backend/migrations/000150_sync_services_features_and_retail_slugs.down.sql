-- 000150_sync_services_features_and_retail_slugs.down.sql
DELETE FROM business_type_feature_flags
WHERE feature_key = 'prescription_vault'
  AND business_type NOT IN ('pharmacy', 'healthcare', 'medicine');

DELETE FROM business_type_feature_flags
WHERE business_type = 'pharmacy' AND feature_key = 'prescription_vault';

DELETE FROM country_services
WHERE service_id IN (
  SELECT id FROM services WHERE slug IN ('super_store', 'convenience_store', 'corner_shop')
);

DELETE FROM services WHERE slug IN ('super_store', 'convenience_store', 'corner_shop');
