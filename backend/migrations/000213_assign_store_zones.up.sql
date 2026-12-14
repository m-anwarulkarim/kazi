-- 000213_assign_store_zones.up.sql
-- Idempotently align zone_id, city_id, and city_name for active stores whose
-- zone_id is unassigned or whose city_id was mismatched (e.g. London stores
-- previously pointing to Manchester). Non-destructive; never deletes rows.

BEGIN;

-- 1. Central London stores (6 stores) -> zone: Central London, city: London
UPDATE merchants
SET
  zone_id = COALESCE(zone_id, 'fd2b2b51-f2b8-48d6-8685-81b6c18daa56'::uuid),
  city_id = CASE
    WHEN EXISTS (SELECT 1 FROM cities WHERE id = '07620fa8-47e4-4d4f-b7ad-2d1a0eee96a8'::uuid)
    THEN '07620fa8-47e4-4d4f-b7ad-2d1a0eee96a8'::uuid
    ELSE city_id
  END,
  city_name = 'London',
  updated_at = NOW()
WHERE deleted_at IS NULL
  AND EXISTS (SELECT 1 FROM zones WHERE id = 'fd2b2b51-f2b8-48d6-8685-81b6c18daa56'::uuid)
  AND id IN (
    '53ae1b52-02fe-4a30-b477-21bdc313cadc'::uuid, -- Camden Coffee & Bakes
    '722ba044-b10a-40f6-89e5-67a378bbbb3c'::uuid, -- Dishoom Street Kitchen
    '402b7d7e-88eb-4ad5-80ee-78af39d7fba6'::uuid, -- London Fresh Mart
    '105cfa1b-985e-46b6-bad8-99cca1a1df94'::uuid, -- Mayfair Care Pharmacy
    'd8a33395-a1fe-47b3-a281-e0fc76915b61'::uuid, -- Oxford Tech & Gadgets
    '8f324cdd-29ef-438f-a1ae-89c4e449b9f6'::uuid  -- Soho Smash & Grill
  );

-- 2. Romford stores (2 stores) -> zone: Romford, city: London / Romford
UPDATE merchants
SET
  zone_id = COALESCE(zone_id, '805f90c6-e6bf-48d9-a095-15389c54fc74'::uuid),
  city_id = COALESCE(
    city_id,
    (SELECT id FROM cities WHERE id = '07620fa8-47e4-4d4f-b7ad-2d1a0eee96a8'::uuid)
  ),
  city_name = COALESCE(NULLIF(TRIM(city_name), ''), 'Romford'),
  updated_at = NOW()
WHERE deleted_at IS NULL
  AND EXISTS (SELECT 1 FROM zones WHERE id = '805f90c6-e6bf-48d9-a095-15389c54fc74'::uuid)
  AND id IN (
    '4850f06a-099d-475b-9d02-77c1010690bf'::uuid, -- Bento & Box
    'acc15ebc-ca07-47c6-9415-d0ce9e949ffd'::uuid  -- Trolley
  );

-- 3. Dhaka stores (5 stores) -> zone: Gulshan-Banani Hub, city: Dhaka
UPDATE merchants
SET
  zone_id = COALESCE(zone_id, 'bd000000-0000-0000-0000-000000000200'::uuid),
  city_id = COALESCE(
    city_id,
    (SELECT id FROM cities WHERE id = 'bd000000-0000-0000-0000-000000000010'::uuid)
  ),
  city_name = COALESCE(NULLIF(TRIM(city_name), ''), 'Dhaka'),
  updated_at = NOW()
WHERE deleted_at IS NULL
  AND EXISTS (SELECT 1 FROM zones WHERE id = 'bd000000-0000-0000-0000-000000000200'::uuid)
  AND id IN (
    '5f1acd34-63c3-4b39-9239-9364c18a26f8'::uuid, -- Dhaka Brew & Bakery
    'b0faf9b2-7f2d-415a-8e85-20e98a340d0a'::uuid, -- HealthPlus Pharmacy BD
    'e6f7766b-f323-4781-866d-6548acb985e9'::uuid, -- Shwapno Fresh Express
    'b0d74d4b-5733-484e-9513-72b34f6a8719'::uuid, -- Sultan's Kitchen Dhaka
    '0bf0ed99-45e4-4ce7-bcea-c01d894bcbaa'::uuid  -- TechHub & Lifestyle BD
  );

-- 4. Debiganj / Northern BD stores -> zone: Debiganj Central, city: Debiganj
UPDATE merchants
SET
  zone_id = COALESCE(zone_id, 'bd000000-0000-0000-0000-000000000100'::uuid),
  city_id = COALESCE(
    city_id,
    (SELECT id FROM cities WHERE id = 'bd000000-0000-0000-0000-000000000020'::uuid)
  ),
  city_name = COALESCE(NULLIF(TRIM(city_name), ''), 'Debiganj'),
  updated_at = NOW()
WHERE deleted_at IS NULL
  AND EXISTS (SELECT 1 FROM zones WHERE id = 'bd000000-0000-0000-0000-000000000100'::uuid)
  AND id IN (
    'd94e774a-2af0-4b6d-ba7a-397c80f964ed'::uuid, -- Green Valley Grocery
    'fec06dab-eb65-4876-b2e9-3e87eecaa7ad'::uuid, -- Kazi Care Pharmacy
    'c4115aa8-1419-4133-a072-2a4e56b6c545'::uuid  -- merchant 1
  );

COMMIT;
