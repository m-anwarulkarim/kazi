-- 000200_seed_missing_catalog_images.up.sql
-- Idempotently populate missing icons/images across verticals, categories, cuisines, brands, master_products, and products.

BEGIN;

-- 1. Verticals missing Lucide icon
UPDATE verticals
SET icon = 'shopping-bag'
WHERE slug = 'retail' AND (icon IS NULL OR TRIM(icon) = '');

-- 2. Active merchant_categories (categories & cuisines) missing icon_url
UPDATE merchant_categories AS mc
SET icon_url = v.url
FROM (VALUES
    ('cleaning-household', '/images/catalog/categories/cleaning-household.jpg'),
    ('convenience-store',  '/images/catalog/categories/convenience-store.jpg'),
    ('daily-groceries',    '/images/catalog/categories/daily-groceries.jpg'),
    ('kitchen-essentials', '/images/catalog/categories/kitchen-essentials.jpg'),
    ('rice-grains',        '/images/catalog/categories/rice.jpg'),
    ('fusion-2',           '/images/catalog/cuisines/fusion.jpg'),
    ('mashup-box',         '/images/catalog/cuisines/mashup-box.jpg')
) AS v(slug, url)
WHERE mc.slug = v.slug
  AND (mc.icon_url IS NULL OR TRIM(mc.icon_url) = '');

-- 3. Active brands missing logo_url
UPDATE brands AS b
SET logo_url = v.url
FROM (VALUES
    ('house-unbranded', '/images/catalog/brands/house-unbranded.jpg'),
    ('kazi-signature',  '/images/catalog/brands/kazi-signature.jpg'),
    ('anker',           '/images/catalog/brands/anker.jpg'),
    ('apple',           '/images/catalog/brands/apple.jpg'),
    ('samsung',         '/images/catalog/brands/samsung.jpg'),
    ('bento-box',       '/images/catalog/brands/bento-box.jpg'),
    ('aarong',          '/images/catalog/brands/aarong.jpg'),
    ('coca-cola',       '/images/catalog/brands/coca-cola.jpg'),
    ('fresh',           '/images/catalog/brands/fresh.jpg'),
    ('heinz',           '/images/catalog/brands/heinz.jpg'),
    ('ispahani',        '/images/catalog/brands/ispahani.jpg'),
    ('nestle',          '/images/catalog/brands/nestle.jpg'),
    ('pran',            '/images/catalog/brands/pran.jpg'),
    ('pepsi',           '/images/catalog/brands/pepsi.jpg'),
    ('rupchanda',       '/images/catalog/brands/rupchanda.jpg'),
    ('unilever',        '/images/catalog/brands/unilever.jpg'),
    ('aci-pharma',      '/images/catalog/brands/aci-pharma.jpg'),
    ('beximco-pharma',  '/images/catalog/brands/beximco-pharma.jpg'),
    ('gsk',             '/images/catalog/brands/gsk.jpg'),
    ('incepta-pharma',  '/images/catalog/brands/incepta-pharma.jpg'),
    ('nurofen',         '/images/catalog/brands/nurofen.jpg'),
    ('panadol',         '/images/catalog/brands/panadol.jpg'),
    ('renata',          '/images/catalog/brands/renata.jpg'),
    ('square-pharma',   '/images/catalog/brands/square-pharma.jpg')
) AS v(slug, url)
WHERE b.slug = v.slug
  AND (b.logo_url IS NULL OR TRIM(b.logo_url) = '');

-- 4. Master products missing images
UPDATE master_products AS mp
SET images = ARRAY[v.url]
FROM (VALUES
    -- Electronics (12)
    ('e566b09f-1144-4821-934d-20bf822e1381'::uuid, '/images/catalog/products/amoled-fitness-tracker.jpg'),
    ('f44ddd56-fa09-4887-b0ad-1e53493070b0'::uuid, '/images/catalog/products/anker-30w-gan-charger.jpg'),
    ('1130cfa7-ef68-47c3-852a-b9cc6da4350c'::uuid, '/images/catalog/products/anker-powercore-10000.jpg'),
    ('e0cd8bd3-18f5-429b-a64e-720e032e89dd'::uuid, '/images/catalog/products/anker-powerline-usbc-cable.jpg'),
    ('73ec91c4-21b6-4023-bb13-e35325e6420d'::uuid, '/images/catalog/products/anker-soundcore-mini-speaker.jpg'),
    ('b15fd71a-3b0b-4ee3-ae05-d81a902aad9d'::uuid, '/images/catalog/products/apple-20w-usbc-adapter.jpg'),
    ('07cbb8eb-51ea-41fd-924e-2e9e67a694fd'::uuid, '/images/catalog/products/apple-airpods-usbc.jpg'),
    ('8d857af2-c236-4219-bee7-3f0b43564988'::uuid, '/images/catalog/products/electric-stainless-kettle.jpg'),
    ('03c7f4fd-a88c-42dc-b70c-8c8c33577912'::uuid, '/images/catalog/products/magsafe-silicone-case.jpg'),
    ('d49aa99a-941c-4f8c-a08b-738fb572499e'::uuid, '/images/catalog/products/samsung-25w-wall-charger.jpg'),
    ('8c2d7d9b-11b2-4cf4-b618-b59421455d0b'::uuid, '/images/catalog/brands/samsung.jpg'),
    ('d6dc7318-4412-438f-becd-16c2ed035838'::uuid, '/images/catalog/products/privacy-screen-protector.jpg'),

    -- Fashion (12)
    ('2acf7c3e-0a46-4a8b-af74-3d0397844b77'::uuid, '/images/catalog/products/knit-running-sneakers.jpg'),
    ('656f5ca0-ec69-491b-8d0f-70978508fd08'::uuid, '/images/catalog/products/leather-slip-on-loafers.jpg'),
    ('5c268d4c-b328-46cb-b3ba-866145f1398d'::uuid, '/images/catalog/products/fleece-pullover-hoodie.jpg'),
    ('9f280d7a-ebab-4cf3-88f3-ad849ad82a4f'::uuid, '/images/catalog/products/handloom-embroidered-kurti.jpg'),
    ('a751d8a9-8bc4-41e5-9e5a-d1843902acef'::uuid, '/images/catalog/categories/personal-care-hygiene.jpg'),
    ('346fcc83-9d01-479b-a1c6-9bd888158196'::uuid, '/images/catalog/products/linen-midi-summer-dress.jpg'),
    ('c77846db-d6cb-4095-980e-9e1e8e334936'::uuid, '/images/catalog/products/crossbody-everyday-tote-bag.jpg'),
    ('d6d0fae7-5666-4922-bf16-0663949cafb2'::uuid, '/images/catalog/products/cotton-crew-neck-tshirt.jpg'),
    ('b2cb5fb0-3a81-4a65-abe5-3547af319150'::uuid, '/images/catalog/products/oxford-button-down-shirt.jpg'),
    ('c63398f0-c5bb-4437-a835-d50431892cd0'::uuid, '/images/catalog/categories/everyday-apparel.jpg'),
    ('4b5d9be3-00a1-4edf-9e85-73fc7980d708'::uuid, '/images/catalog/products/vitamin-c-facial-serum.jpg'),
    ('306bb03e-370e-4d4e-939a-770bfa76ba3f'::uuid, '/images/catalog/products/commuter-laptop-backpack.jpg'),

    -- Food (13)
    ('0a9fc7e1-01c7-4d15-980b-79910e707d35'::uuid, '/images/catalog/products/bbq-chicken-pepperoni-pizza.jpg'),
    ('4b1f5bd8-df65-4180-b29c-d4a83cbdbcb5'::uuid, '/images/catalog/products/chicken-dum-biryani.jpg'),
    ('0cd793d0-94fe-4bd9-8330-f03e3b2a39e1'::uuid, '/images/catalog/products/chicken-tikka-masala-naan.jpg'),
    ('96531435-abe5-4006-a974-ce65a18d03b4'::uuid, '/images/catalog/products/classic-beef-tehari.jpg'),
    ('a013a010-f3d8-4555-a0cf-6530b75cfad6'::uuid, '/images/catalog/cuisines/british.jpg'),
    ('7f69ee3f-03e7-4793-8d09-67de5ad553e5'::uuid, '/images/catalog/products/classic-margherita-pizza.jpg'),
    ('8debe194-25e7-49c6-8884-c766deea7a0f'::uuid, '/images/catalog/products/crispy-nashville-chicken-burger.jpg'),
    ('fc909456-15cb-4e3d-af61-9b387b395cfa'::uuid, '/images/catalog/products/double-smash-beef-burger.jpg'),
    ('b0ed10d3-0c2d-4970-b514-fa29ca3e0d63'::uuid, '/images/catalog/products/iced-caramel-latte.jpg'),
    ('c99950ef-906a-420f-a1de-bf895283ab51'::uuid, '/images/catalog/products/mixed-charcoal-grill-platter.jpg'),
    ('68645788-8317-4f33-b25a-85abb2b3754d'::uuid, '/images/catalog/products/old-dhaka-mutton-kacchi-biryani.jpg'),
    ('e2d56a35-12d4-4a15-8b3d-f69a8acb37a0'::uuid, '/images/catalog/products/wok-tossed-chicken-chow-mein.jpg'),
    ('2d4d24ec-a1b2-4e9a-b8f9-4f3164591cf9'::uuid, '/images/catalog/products/mixed-charcoal-grill-platter.jpg'),

    -- Grocery (11)
    ('b10240a9-6e24-433c-9c91-17ca27c55a9a'::uuid, '/images/catalog/products/aarong-dairy-milk-1l.jpg'),
    ('41450604-5cd2-443b-99e7-84f2a472425f'::uuid, '/images/catalog/brands/coca-cola.jpg'),
    ('90d500f9-3fbd-4452-aaed-07bb42b6d7e7'::uuid, '/images/catalog/products/chicken-avocado-club-sandwich.jpg'),
    ('0d67ceec-189e-4691-853f-eb5c294c3970'::uuid, '/images/catalog/products/fresh-red-lentils-1kg.jpg'),
    ('71f9ef94-9a3d-493b-a965-a2f163fa9ef3'::uuid, '/images/catalog/products/heinz-baked-beanz-415g.jpg'),
    ('698e815e-b00e-43ef-8f90-102e26826b1c'::uuid, '/images/catalog/products/ispahani-mirzapore-tea-400g.jpg'),
    ('5bd34da6-bdee-40ac-8b78-462b8736ec4d'::uuid, '/images/catalog/products/nescafe-classic-coffee-100g.jpg'),
    ('d2013041-5b2f-45e1-a280-06891c9552ec'::uuid, '/images/catalog/products/pran-chinigura-rice-1kg.jpg'),
    ('5d3caa9e-8e5a-4245-86ce-e3ce4cd44d04'::uuid, '/images/catalog/products/rupchanda-soybean-oil-2l.jpg'),
    ('92edcd2e-a530-45cb-8d90-1c374f690320'::uuid, '/images/catalog/products/teer-miniket-rice-5kg.jpg'),
    ('ae3a14ee-455c-456c-8ae2-e8fb1c1ff8a6'::uuid, '/images/catalog/products/unilever-dishwash-liquid-500ml.jpg'),

    -- Pharmacy (12)
    ('2a6274ed-0c50-4b0a-a963-2f4ef47a4116'::uuid, '/images/catalog/products/amlocard-5mg-tablets.jpg'),
    ('78f573e5-7aea-484d-8bff-6f31f7ac4579'::uuid, '/images/catalog/products/augmentin-625mg-duo.jpg'),
    ('c71486e5-bc82-4d4c-af97-f8cb285b79c9'::uuid, '/images/catalog/products/azithrocin-500mg-tablets.jpg'),
    ('2db32c6a-7364-4461-ade7-fc24edc56e8d'::uuid, '/images/catalog/products/comet-xr-500mg-tablets.jpg'),
    ('80738c08-b968-4346-b220-7b59a2ee13e4'::uuid, '/images/catalog/products/infrared-forehead-thermometer.jpg'),
    ('86dd1670-3467-4cd5-b521-fb19abdb21b5'::uuid, '/images/catalog/products/fexo-120mg-tablets.jpg'),
    ('637d3256-5e61-4d44-987d-1927a106d9a6'::uuid, '/images/catalog/products/napa-extra-tablets.jpg'),
    ('46180400-7c0a-43f5-825c-5c26a055e1c2'::uuid, '/images/catalog/products/nurofen-express-200mg.jpg'),
    ('125063cd-45c0-470f-b316-93104ff50b76'::uuid, '/images/catalog/products/electrolyte-sachets.jpg'),
    ('0913d7c1-b170-4848-8ad6-3882c8ff935f'::uuid, '/images/catalog/products/paracetamol-500.jpg'),
    ('fc6175a1-b277-4513-ba84-71062c426d98'::uuid, '/images/catalog/products/seclo-20mg-capsules.jpg'),
    ('95b5ad98-9702-4b74-8ad5-b28833f73c7a'::uuid, '/images/catalog/products/vitamin-d3-calcium-softgels.jpg'),

    -- Retail (12)
    ('15adc183-f1dd-49fe-b933-3077026b562f'::uuid, '/images/catalog/products/ceramic-dinner-set.jpg'),
    ('476f4c61-8ac8-459b-b6c6-d8b81d9d2397'::uuid, '/images/catalog/products/cotton-crew-socks-3pack.jpg'),
    ('01b2953f-9e79-45a6-b33a-51ddaad4790a'::uuid, '/images/catalog/products/surge-protector-extension-lead.jpg'),
    ('b0e13bfb-14a2-4717-846a-3c904d41d1d3'::uuid, '/images/catalog/products/soy-wax-scented-candle.jpg'),
    ('fcb9122d-0131-4a0f-90e4-1509299ce92a'::uuid, '/images/catalog/products/borosilicate-glass-containers.jpg'),
    ('bab116ea-9dd7-40c5-aa3f-5cf19b6b9155'::uuid, '/images/catalog/products/compact-travel-umbrella.jpg'),
    ('50605522-354b-492e-aedd-e36ff916383a'::uuid, '/images/catalog/products/magnetic-desk-phone-stand.jpg'),
    ('1cdb60e2-38d2-4615-a35d-1b9a22727e72'::uuid, '/images/catalog/products/insulated-grocery-tote-bag.jpg'),
    ('605f57fb-9729-4c80-b860-e2924da0e170'::uuid, '/images/catalog/products/stainless-steel-travel-tumbler.jpg'),
    ('d32f88cf-f564-4904-bd4e-273b9370d498'::uuid, '/images/catalog/products/microfiber-bath-towel-set.jpg'),
    ('85364c9d-0b43-4c7f-9a3e-c2d3a47891a0'::uuid, '/images/catalog/products/nonstick-forged-frying-pan.jpg'),
    ('c4359e10-8530-4894-8a15-0da904682778'::uuid, '/images/catalog/products/rechargeable-led-desk-lamp.jpg')
) AS v(id, url)
WHERE mp.id = v.id
  AND (mp.images IS NULL OR COALESCE(array_length(mp.images, 1), 0) = 0);

-- 5. Store products missing image_urls
UPDATE products
SET image_urls = ARRAY['/images/catalog/products/mixed-charcoal-grill-platter.jpg']
WHERE id = '6cd5d053-ab28-4037-8f12-e6648b34d0c0'::uuid
  AND (image_urls IS NULL OR COALESCE(array_length(image_urls, 1), 0) = 0);

COMMIT;
