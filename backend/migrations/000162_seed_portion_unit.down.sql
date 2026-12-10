DELETE FROM product_units
WHERE code = 'POR'
  AND group_id IN (SELECT id FROM product_unit_groups WHERE slug = 'meal');
