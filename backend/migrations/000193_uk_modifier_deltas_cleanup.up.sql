-- 000192: Fix BDT-scale product_modifier_options.price_delta values on non-BDT Bento & Box store

UPDATE product_modifier_options o
SET price_delta = CASE o.price_delta
        WHEN 22000 THEN 500
        WHEN 8000 THEN 250
        WHEN 6500 THEN 250
        WHEN 5000 THEN 150
        WHEN 4000 THEN 150
        WHEN 3000 THEN 100
        ELSE o.price_delta
    END
FROM product_modifier_groups g
JOIN products p ON p.id = g.product_id
WHERE o.group_id = g.id
  AND p.merchant_id = '4850f06a-099d-475b-9d02-77c1010690bf'
  AND o.price_delta IN (22000, 8000, 6500, 5000, 4000, 3000);
