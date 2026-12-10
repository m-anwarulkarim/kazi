-- 000157_seed_vertical_master_categories.down.sql
BEGIN;

DELETE FROM merchant_categories
WHERE slug IN (
	'rx-prescription-medicines',
	'otc-pain-relief',
	'vitamins-supplements',
	'pharmacy-personal-care',
	'first-aid-medical-devices',
	'grocery-fresh-produce',
	'grocery-dairy-eggs',
	'grocery-pantry-staples',
	'grocery-beverages-snacks',
	'grocery-household-essentials'
);

COMMIT;
