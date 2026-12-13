-- 000189: Fix UK Bento & Box BDT-scale GBP prices, encoding artifacts ('???' -> '—'), and deactivate expired promotions

UPDATE products
SET price = 1199,
    compare_at_price = 1499,
    updated_at = NOW()
WHERE id = 'ab2900fd-6df8-4f60-8f6c-4f143cb7d9c0'
  AND merchant_id = '4850f06a-099d-475b-9d02-77c1010690bf'
  AND price > 10000;

UPDATE products
SET price = 999,
    updated_at = NOW()
WHERE id = '020d8eb7-b1b6-4dac-b229-bb268cbc4414'
  AND merchant_id = '4850f06a-099d-475b-9d02-77c1010690bf'
  AND price > 10000;

UPDATE products
SET price = 1199,
    compare_at_price = 1399,
    updated_at = NOW()
WHERE id = '05387cd7-c452-401b-a0a1-236feaf0db46'
  AND merchant_id = '4850f06a-099d-475b-9d02-77c1010690bf'
  AND price > 10000;

UPDATE products
SET price = 1099,
    compare_at_price = 1299,
    updated_at = NOW()
WHERE id = 'f12c106f-4734-43af-a0f2-a8aab46f1333'
  AND merchant_id = '4850f06a-099d-475b-9d02-77c1010690bf'
  AND price > 10000;

UPDATE products
SET description = REPLACE(description, '???', '—'),
    updated_at = NOW()
WHERE merchant_id = '4850f06a-099d-475b-9d02-77c1010690bf'
  AND description LIKE '%???%';

UPDATE merchant_promotions
SET is_active = false
WHERE is_active = true
  AND ends_at IS NOT NULL
  AND ends_at < NOW();
