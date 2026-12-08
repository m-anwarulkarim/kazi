-- 000134_extra_units_and_filter_groups.up.sql
-- Seeds remaining units from client specification:
--   Weight aliases (gr, gm), Volume alias (ltr),
--   Meal units (packed_lunch, box_lunch, set),
--   Tableware & Dinnerware group (Dinner Set 12/18/24/55-piece, Tea Set, Dinnerware, Tableware)

BEGIN;

INSERT INTO product_unit_groups (slug, name, name_bn, sort_order, is_active)
VALUES
  ('tableware', 'Dinnerware & Tableware', 'ডিনারওয়্যার ও টেবিলওয়্যার', 50, TRUE)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO product_units (group_id, code, label, label_bn, sort_order, is_active)
SELECT g.id, v.code, v.label, v.label_bn, v.sort_order, TRUE
FROM product_unit_groups g
JOIN (VALUES
  ('weight', 'gr', 'Gram (gr)', 'গ্রাম (gr)', 12),
  ('weight', 'gm', 'Gram (gm)', 'গ্রাম (gm)', 14),
  ('volume', 'ltr', 'Liter (ltr)', 'লিটার (ltr)', 22),
  ('meal', 'packed_lunch', 'Packed Lunch', 'প্যাকড লাঞ্চ', 25),
  ('meal', 'box_lunch', 'Box Lunch', 'বক্স লাঞ্চ', 35),
  ('meal', 'set', 'Set', 'সেট', 45),
  ('tableware', 'dinner_set_12', 'Dinner Set (12-piece · Service for 4)', 'ডিনার সেট (১২ পিস · ৪ জন)', 10),
  ('tableware', 'dinner_set_18', 'Dinner Set (18-piece · Service for 6)', 'ডিনার সেট (১৮ পিস · ৬ জন)', 20),
  ('tableware', 'dinner_set_24', 'Dinner Set (24-piece · Service for 6)', 'ডিনার সেট (২৪ পিস · ৬ জন)', 30),
  ('tableware', 'dinner_set_55', 'Dinner Set (55-piece · Service for 12)', 'ডিনার সেট (৫৫ পিস · ১২ জন)', 40),
  ('tableware', 'tea_set', 'Tea Set', 'টি সেট', 50),
  ('tableware', 'dinnerware', 'Dinnerware', 'ডিনারওয়্যার', 60),
  ('tableware', 'tableware', 'Tableware', 'টেবিলওয়্যার', 70)
) AS v(group_slug, code, label, label_bn, sort_order)
  ON g.slug = v.group_slug
ON CONFLICT (group_id, code) DO NOTHING;

COMMIT;
