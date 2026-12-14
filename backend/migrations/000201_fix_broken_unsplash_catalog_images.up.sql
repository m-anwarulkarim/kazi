-- 000201_fix_broken_unsplash_catalog_images.up.sql
-- Replace broken/flaky external Unsplash URLs on merchant_categories and store products
-- with reliable first-party /images/catalog/... studio images.

BEGIN;

-- 1. Fix 404 Unsplash URL on Fresh Vegetables category
UPDATE merchant_categories
SET icon_url = '/images/catalog/categories/fresh-produce.jpg'
WHERE id = '046b6953-794b-403f-baa5-74e43a9bdaec'::uuid
   OR icon_url LIKE '%photo-1546470427-e26264be0b0d%';

-- 2. Replace broken Unsplash URLs & matching store product images with local /images/catalog/... assets
UPDATE products AS p
SET image_urls = ARRAY[v.url]
FROM (VALUES
    -- Green Valley Grocery (broken in Chrome + local upgrades)
    ('fb06b41a-1a35-4278-9cec-dc27ca70c434'::uuid, '/images/catalog/products/aarong-dairy-milk-1l.jpg'),
    ('4bc714a2-bd68-4114-895c-1c856a1c007a'::uuid, '/images/catalog/categories/eggs.jpg'),
    ('f5b21df9-ac01-4446-ad58-68f5b7d8b491'::uuid, '/images/catalog/categories/fresh-produce.jpg'),
    ('77b0563f-0472-4336-bc08-5f7b08fe0682'::uuid, '/images/catalog/products/teer-miniket-rice-5kg.jpg'),
    ('914c1bda-077a-461b-b813-6b6c9f827585'::uuid, '/images/catalog/products/rupchanda-soybean-oil-2l.jpg'),
    ('10486ae8-7919-4f65-98f8-022e1295a9bf'::uuid, '/images/catalog/products/ispahani-mirzapore-tea-400g.jpg'),
    ('f22e573d-fc42-4873-a102-a247ea494d12'::uuid, '/images/catalog/categories/juice.jpg'),
    ('0c305341-9760-461c-b79b-4a699567c6e3'::uuid, '/images/catalog/categories/juice.jpg'),
    ('95e8f5d6-8a76-4260-a7ef-b0bc92468053'::uuid, '/images/catalog/categories/personal-care-hygiene.jpg'),
    ('8948fcf8-541c-4324-b094-210695e87272'::uuid, '/images/catalog/categories/cleaning-household.jpg'),
    ('73b32762-f852-4c8d-960f-bf5d11f85e7a'::uuid, '/images/catalog/categories/seafood.jpg'),

    -- Trolley (same broken Unsplash URLs)
    ('ce61d313-d566-4477-930d-af031ce6ed24'::uuid, '/images/catalog/categories/milk.jpg'),
    ('1ed630ac-ee20-4db1-afd5-6dbfcd842d56'::uuid, '/images/catalog/categories/fresh-produce.jpg'),
    ('f212b005-a61d-467b-ba64-54ba783b2398'::uuid, '/images/catalog/categories/fresh-produce.jpg'),

    -- Kazi Care Pharmacy & merchant 1 (upgrade generic Unsplash to bespoke local studio shots)
    ('c427f92c-4d36-4d3c-83f3-de02a8bcf343'::uuid, '/images/catalog/products/comet-xr-500mg-tablets.jpg'),
    ('10d7ec29-3f72-4b13-9104-4e26586725c1'::uuid, '/images/catalog/products/infrared-forehead-thermometer.jpg'),
    ('ac16802b-18bf-4f66-a6ef-bac4d706f3b9'::uuid, '/images/catalog/products/fexo-120mg-tablets.jpg'),
    ('7953c480-d212-4384-bc49-8d54f5be1b9f'::uuid, '/images/catalog/products/napa-extra-tablets.jpg'),
    ('d5895ca7-5866-4340-a75a-d63898207c18'::uuid, '/images/catalog/products/electrolyte-sachets.jpg'),
    ('567e64e6-cbe8-4552-9f5d-e90bc8decfe6'::uuid, '/images/catalog/products/vitamin-d3-calcium-softgels.jpg'),
    ('c51eacdf-1168-4740-b99e-a9a993afa8c3'::uuid, '/images/catalog/products/comet-xr-500mg-tablets.jpg'),
    ('8b3fa282-5e86-4958-aeba-ecf5584d5c0c'::uuid, '/images/catalog/products/fexo-120mg-tablets.jpg'),
    ('3f6fc2e0-3aca-4b1a-b7a3-881c7569b4a1'::uuid, '/images/catalog/products/seclo-20mg-capsules.jpg'),
    ('d7e668a9-6ebc-436f-b3e4-d094bdf0b3f6'::uuid, '/images/catalog/products/seclo-20mg-capsules.jpg'),
    ('2365e284-3fee-46d3-9f63-d14d3de3f8bd'::uuid, '/images/catalog/products/azithrocin-500mg-tablets.jpg'),

    -- Bento & Box (local upgrade for Beef Tehari)
    ('f12c106f-4734-43af-a0f2-a8aab46f1333'::uuid, '/images/catalog/products/classic-beef-tehari.jpg')
) AS v(id, url)
WHERE p.id = v.id
  AND p.deleted_at IS NULL
  AND p.image_urls[1] LIKE '%unsplash%';

COMMIT;
