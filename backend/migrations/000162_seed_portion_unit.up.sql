-- 000162_seed_portion_unit.up.sql
-- Seeds Portion (POR) unit under the meal unit group idempotently.

INSERT INTO product_units (group_id, code, label, label_bn, sort_order, is_active)
SELECT g.id, 'POR', 'Portion (POR)', 'পোর্শন (POR)', 5, TRUE
FROM product_unit_groups g
WHERE g.slug = 'meal'
ON CONFLICT (group_id, code) DO NOTHING;
