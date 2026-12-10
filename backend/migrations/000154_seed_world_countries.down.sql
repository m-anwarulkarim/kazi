-- 000154_seed_world_countries.down.sql
-- Only remove seeded inactive countries that have zero zones or merchants attached.
BEGIN;

DELETE FROM countries c
WHERE c.is_active = false
  AND c.code IN (
    'AE','SA','QA','KW','OM','BH','JO','LB','EG','TR',
    'IN','PK','NP','LK','MY','SG','ID','TH','VN','PH','JP','KR','CN','HK',
    'DE','FR','IT','ES','NL','BE','CH','AT','SE','NO','DK','FI','IE','PT','PL','GR','CZ','RO','HU',
    'CA','AU','NZ','MX','BR','AR','CL','CO',
    'NG','KE','ZA','GH','MA','TZ'
  )
  AND NOT EXISTS (SELECT 1 FROM zones z WHERE z.country_id = c.id)
  AND NOT EXISTS (SELECT 1 FROM merchants m WHERE m.country_id = c.id);

COMMIT;
