-- 000211_fix_global_and_catalog_product_images.up.sql
-- Assigns accurate, verified first-party /images/catalog/... studio photos to Global Food Marketplace
-- products and replaces remaining mismatched gallery images & external Unsplash URLs across active stores.

BEGIN;

UPDATE products AS p
SET image_urls = v.urls,
    updated_at = now()
FROM (VALUES
    -- Haq Plus (Global Food Marketplace + Store Menu)
    ('11111111-1111-4111-8111-111111111101'::uuid, ARRAY['/images/catalog/products/old-dhaka-mutton-kacchi-biryani.jpg', '/images/catalog/products/classic-beef-tehari.jpg', '/images/catalog/cuisines/mughlai.jpg']::varchar(500)[]),
    ('11111111-1111-4111-8111-111111111102'::uuid, ARRAY['/images/catalog/products/classic-beef-tehari.jpg', '/images/catalog/products/old-dhaka-mutton-kacchi-biryani.jpg', '/images/catalog/cuisines/bangladeshi.jpg']::varchar(500)[]),
    ('11111111-1111-4111-8111-111111111103'::uuid, ARRAY['/images/catalog/cuisines/mughlai.jpg', '/images/catalog/products/chicken-dum-biryani.jpg', '/images/catalog/cuisines/bangladeshi.jpg']::varchar(500)[]),
    ('11111111-1111-4111-8111-111111111104'::uuid, ARRAY['/images/catalog/products/double-smash-beef-burger.jpg', '/images/catalog/products/crispy-nashville-chicken-burger.jpg', '/images/catalog/cuisines/american.jpg']::varchar(500)[]),
    ('11111111-1111-4111-8111-111111111105'::uuid, ARRAY['/images/catalog/products/crispy-nashville-chicken-burger.jpg', '/images/catalog/cuisines/bbq-and-grill.jpg', '/images/catalog/products/mixed-charcoal-grill-platter.jpg']::varchar(500)[]),
    ('11111111-1111-4111-8111-111111111106'::uuid, ARRAY['/images/catalog/categories/dessert-bakery.jpg', '/images/catalog/cuisines/bangladeshi.jpg']::varchar(500)[]),
    ('11111111-1111-4111-8111-111111111107'::uuid, ARRAY['/images/catalog/categories/chilled-drinks.jpg', '/images/catalog/categories/beverages.jpg']::varchar(500)[]),
    ('10f1fa57-43ff-456e-b063-c5805fe22ca5'::uuid, ARRAY['/images/catalog/cuisines/street-food.jpg']::varchar(500)[]),
    ('8cdb01e9-f6dc-457d-8c1e-ddd38b507fea'::uuid, ARRAY['/images/catalog/categories/chilled-drinks.jpg']::varchar(500)[]),
    ('d106e475-9bc7-4a88-9e68-39715cfb1c8c'::uuid, ARRAY['/images/catalog/cuisines/bbq-and-grill.jpg']::varchar(500)[]),
    ('d1000001-1111-4111-8111-111111111102'::uuid, ARRAY['/images/catalog/cuisines/indo-chinese.jpg']::varchar(500)[]),
    ('b55c3c02-3d8c-4390-8fd6-c635c69dff1e'::uuid, ARRAY['/images/catalog/products/mixed-charcoal-grill-platter.jpg']::varchar(500)[]),
    ('6edbe1b7-8d87-4c4e-9b9b-c04b18fe7ef7'::uuid, ARRAY['/images/catalog/categories/dessert-bakery.jpg']::varchar(500)[]),
    ('d1000001-1111-4111-8111-111111111101'::uuid, ARRAY['/images/catalog/products/wok-tossed-chicken-chow-mein.jpg']::varchar(500)[]),
    ('1cc8346c-94ea-4295-b98d-54c8618ca7b1'::uuid, ARRAY['/images/catalog/cuisines/bbq-and-grill.jpg']::varchar(500)[]),
    ('d1000001-1111-4111-8111-111111111103'::uuid, ARRAY['/images/catalog/cuisines/thai.jpg']::varchar(500)[]),
    ('db09f834-b484-4233-b525-04b53344e19e'::uuid, ARRAY['/images/catalog/categories/dessert-bakery.jpg']::varchar(500)[]),
    ('538d3ea3-13e5-4dcd-b0b7-2837bfa7c8a8'::uuid, ARRAY['/images/catalog/products/classic-margherita-pizza.jpg']::varchar(500)[]),
    ('e34a3ce7-b7e6-4ffd-a2a8-03b3d442a8a2'::uuid, ARRAY['/images/catalog/products/bbq-chicken-pepperoni-pizza.jpg']::varchar(500)[]),

    -- Bento & Box (UK Store + Global)
    ('5490b6cd-efd3-4801-8f8f-074cd4ac2b28'::uuid, ARRAY['/images/catalog/products/chicken-dum-biryani.jpg', '/images/catalog/cuisines/fusion.jpg']::varchar(500)[]),
    ('a5db72ed-b081-45f3-8e03-8ae77cb1f386'::uuid, ARRAY['/images/catalog/cuisines/bangladeshi.jpg', '/images/catalog/products/classic-beef-tehari.jpg']::varchar(500)[]),
    ('4efab1a1-29a7-40f0-9e2d-89e46b04cd00'::uuid, ARRAY['/images/catalog/products/chicken-tikka-masala-naan.jpg', '/images/catalog/cuisines/indian.jpg']::varchar(500)[]),
    ('53e57f01-c209-40be-b5fb-7386bc262f3f'::uuid, ARRAY['/images/catalog/cuisines/mashup-box.jpg', '/images/catalog/products/mixed-charcoal-grill-platter.jpg']::varchar(500)[]),
    ('bcd1a629-4fdb-4c86-9121-f7e0539c8102'::uuid, ARRAY['/images/catalog/products/wok-tossed-chicken-chow-mein.jpg', '/images/catalog/cuisines/indo-chinese.jpg']::varchar(500)[]),
    ('26584e61-5aa7-4ef0-98a0-1ffc342c3587'::uuid, ARRAY['/images/catalog/cuisines/mashup-box.jpg']::varchar(500)[]),
    ('f2fd9999-279c-427c-92e0-6aa7f6d43392'::uuid, ARRAY['/images/catalog/cuisines/japanese.jpg']::varchar(500)[]),
    ('beaa0383-145c-4991-9f51-6b9599ca3040'::uuid, ARRAY['/images/catalog/categories/juice.jpg']::varchar(500)[]),
    ('2c208efe-fc6c-4f1f-b625-05534db8dc5f'::uuid, ARRAY['/images/catalog/cuisines/indo-chinese.jpg']::varchar(500)[]),
    ('91efd33c-5316-4861-aadd-e02223b3ef5c'::uuid, ARRAY['/images/catalog/cuisines/fusion.jpg']::varchar(500)[]),
    ('ec30a0dd-4c7d-4cd1-8435-b1113905a639'::uuid, ARRAY['/images/catalog/categories/dessert-bakery.jpg']::varchar(500)[]),
    ('f2ab0dfa-2682-4f15-ab6f-ee7637ae7656'::uuid, ARRAY['/images/catalog/cuisines/japanese.jpg']::varchar(500)[]),
    ('03e0e61d-be88-4eb8-84cf-302efca5ecb5'::uuid, ARRAY['/images/catalog/categories/dessert-bakery.jpg']::varchar(500)[]),
    ('60bfbf75-331a-45eb-9937-7959514f4440'::uuid, ARRAY['/images/catalog/categories/chilled-drinks.jpg']::varchar(500)[]),

    -- Green Valley Grocery, Kazi Care Pharmacy, Trolley & merchant 1
    ('51803bfc-1e70-4403-bb33-13b56835128d'::uuid, ARRAY['/images/catalog/cuisines/bbq-and-grill.jpg']::varchar(500)[]),
    ('76d047c2-8ac9-450e-a6f1-90415d07ca16'::uuid, ARRAY['/images/catalog/categories/ready-meals.jpg']::varchar(500)[]),
    ('b6729f35-d4f2-4f59-87f4-990c50d6beab'::uuid, ARRAY['/images/catalog/products/unilever-dishwash-liquid-500ml.jpg']::varchar(500)[]),
    ('f99db23d-b61a-4992-861c-35edcb2840e1'::uuid, ARRAY['/images/catalog/categories/dessert-bakery.jpg']::varchar(500)[]),
    ('35ba8d66-84ff-4380-ae42-84ebc700f25b'::uuid, ARRAY['/images/catalog/categories/first-aid-devices.jpg']::varchar(500)[]),
    ('50d2d2da-2918-4c30-b682-4035698b5035'::uuid, ARRAY['/images/catalog/categories/personal-care-hygiene.jpg']::varchar(500)[]),
    ('493aa6b3-8dae-4bfb-b978-8285b4c9cf65'::uuid, ARRAY['/images/catalog/categories/personal-care-hygiene.jpg']::varchar(500)[]),
    ('270a713c-449a-4420-ac4c-e7be132543fd'::uuid, ARRAY['/images/catalog/products/fexo-120mg-tablets.jpg']::varchar(500)[]),
    ('0e90fa2a-b0c3-413c-a900-261284a109af'::uuid, ARRAY['/images/catalog/products/napa-extra-tablets.jpg']::varchar(500)[]),
    ('05eace5b-7bcd-40f9-a431-d92947bcb2c1'::uuid, ARRAY['/images/catalog/products/apple-20w-usbc-adapter.jpg']::varchar(500)[]),
    ('569a426d-b056-4c36-942e-3155045e33e0'::uuid, ARRAY['/images/catalog/categories/dessert-bakery.jpg']::varchar(500)[]),
    ('5a7aafb2-873d-4500-9d4e-12df54063783'::uuid, ARRAY['/images/catalog/categories/dessert-bakery.jpg']::varchar(500)[]),
    ('37ba8a43-1bc0-4509-8729-4889d2fb0947'::uuid, ARRAY['/images/catalog/categories/soft-drinks.jpg']::varchar(500)[]),
    ('b8b9e04e-7c53-4ffc-889a-bd8d139bae10'::uuid, ARRAY['/images/catalog/products/apple-airpods-usbc.jpg']::varchar(500)[]),
    ('f70e86df-6454-45be-a035-6becf1366bd1'::uuid, ARRAY['/images/catalog/products/fexo-120mg-tablets.jpg']::varchar(500)[]),
    ('433d7629-e539-448a-911d-d69f8f87d54e'::uuid, ARRAY['/images/catalog/products/amlocard-5mg-tablets.jpg']::varchar(500)[]),
    ('01e5e07f-22a3-43f8-b842-b3d9f52fde39'::uuid, ARRAY['/images/catalog/products/fexo-120mg-tablets.jpg']::varchar(500)[]),
    ('76a2fe55-7359-4ad4-b3e5-e8a7d8e15a0f'::uuid, ARRAY['/images/catalog/products/amlocard-5mg-tablets.jpg']::varchar(500)[]),
    ('bbdb66d2-68ec-4797-9a10-5874cb0a5b3f'::uuid, ARRAY['/images/catalog/products/napa-extra-tablets.jpg']::varchar(500)[])
) AS v(id, urls)
WHERE p.id = v.id
  AND p.deleted_at IS NULL;

COMMIT;
