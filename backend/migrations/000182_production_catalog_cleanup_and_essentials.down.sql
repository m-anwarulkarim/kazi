-- 000182_production_catalog_cleanup_and_essentials.down.sql
-- Reverses non-destructive parts of 000182 (re-activates deactivated duplicates/units).

UPDATE merchant_categories
SET is_active = true
WHERE slug IN ('grocery-dairy-eggs', 'grocery-fresh-produce', 'grocery-pantry-staples', 'grocery-beverages-snacks', 'grocery', 'mart-pharmacy');

UPDATE product_units
SET is_active = true, updated_at = NOW()
WHERE LOWER(code) IN ('gr', 'gm', 'ltr', 'packed_lunch', 'box_lunch');

UPDATE product_unit_groups
SET vertical_slug = '', updated_at = NOW()
WHERE slug = 'tableware';

UPDATE brands
SET vertical_slug = '', updated_at = NOW()
WHERE slug = 'incepta-pharma';
