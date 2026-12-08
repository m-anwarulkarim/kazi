-- 000134_extra_units_and_filter_groups.down.sql
BEGIN;
DELETE FROM product_units WHERE code IN (
  'gr','gm','ltr','packed_lunch','box_lunch','set',
  'dinner_set_12','dinner_set_18','dinner_set_24','dinner_set_55',
  'tea_set','dinnerware','tableware'
);
DELETE FROM product_unit_groups WHERE slug = 'tableware';
COMMIT;
