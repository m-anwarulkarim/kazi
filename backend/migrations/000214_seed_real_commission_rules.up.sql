-- 000212: Seed realistic, editable hybrid commission rules across Global, Zone,
-- Merchant, Category, and Product scopes (percentage, flat_amount, and tiered).
-- Safe & idempotent: uses fixed UUIDs with ON CONFLICT (id) DO NOTHING and
-- dynamically resolves existing zones/merchants/categories/products so no FK fails.

-- 1. Global Platform Default (Fixed %)
INSERT INTO commission_rules (
    id, name, rule_type, calc_type, tier_basis, apply_per,
    commission_pct, flat_amount, service_fee, min_order, tiers, is_active, priority
) VALUES (
    'c1000001-0000-4000-8000-000000000001',
    'Platform Standard Commission (Global Default)',
    'global', 'percentage', 'amount', 'order',
    15.00, 0, 0, 0, '[]'::jsonb, true, 10
) ON CONFLICT (id) DO NOTHING;

-- 2. Zone: Central London (Fixed %)
INSERT INTO commission_rules (
    id, name, rule_type, zone_id, calc_type, tier_basis, apply_per,
    commission_pct, flat_amount, service_fee, min_order, tiers, is_active, priority
)
SELECT
    'c1000001-0000-4000-8000-000000000002',
    'Central London Zone — Express Operations',
    'zone', z.id, 'percentage', 'amount', 'order',
    18.00, 0, 0, 0, '[]'::jsonb, true, 20
FROM zones z
WHERE LOWER(z.name) = 'central london'
LIMIT 1
ON CONFLICT (id) DO NOTHING;

-- 3. Zone: Gulshan-Banani Hub (Fixed %)
INSERT INTO commission_rules (
    id, name, rule_type, zone_id, calc_type, tier_basis, apply_per,
    commission_pct, flat_amount, service_fee, min_order, tiers, is_active, priority
)
SELECT
    'c1000001-0000-4000-8000-000000000003',
    'Gulshan-Banani Hub — Prime Dhaka Zone',
    'zone', z.id, 'percentage', 'amount', 'order',
    14.00, 0, 0, 0, '[]'::jsonb, true, 20
FROM zones z
WHERE LOWER(z.name) = 'gulshan-banani hub'
LIMIT 1
ON CONFLICT (id) DO NOTHING;

-- 4. Store: Haq Plus (Fixed %)
INSERT INTO commission_rules (
    id, name, rule_type, merchant_id, calc_type, tier_basis, apply_per,
    commission_pct, flat_amount, service_fee, min_order, tiers, is_active, priority
)
SELECT
    'c1000001-0000-4000-8000-000000000004',
    'Haq Plus — Partner Restaurant Rate',
    'merchant', m.id, 'percentage', 'amount', 'order',
    12.50, 0, 0, 0, '[]'::jsonb, true, 30
FROM merchants m
WHERE m.business_name ILIKE 'Haq Plus%' AND m.deleted_at IS NULL
LIMIT 1
ON CONFLICT (id) DO NOTHING;

-- 5. Store: Bento & Box (Tiered by Order Amount)
INSERT INTO commission_rules (
    id, name, rule_type, merchant_id, calc_type, tier_basis, apply_per,
    commission_pct, flat_amount, service_fee, min_order, tiers, is_active, priority
)
SELECT
    'c1000001-0000-4000-8000-000000000005',
    'Bento & Box — Tiered Order Volume Commission',
    'merchant', m.id, 'tiered', 'amount', 'order',
    0.00, 0, 0, 0,
    '[
        {"min_amount": 0, "max_amount": 1500, "rate_type": "percentage", "rate_value": 18},
        {"min_amount": 1500, "max_amount": 4000, "rate_type": "percentage", "rate_value": 14},
        {"min_amount": 4000, "max_amount": null, "rate_type": "percentage", "rate_value": 10}
    ]'::jsonb,
    true, 35
FROM merchants m
WHERE m.business_name ILIKE 'Bento & Box%' AND m.deleted_at IS NULL
LIMIT 1
ON CONFLICT (id) DO NOTHING;

-- 6. Store: Green Valley Grocery (Flat Per-Order Amount)
INSERT INTO commission_rules (
    id, name, rule_type, merchant_id, calc_type, tier_basis, apply_per,
    commission_pct, flat_amount, service_fee, min_order, tiers, is_active, priority
)
SELECT
    'c1000001-0000-4000-8000-000000000006',
    'Green Valley Grocery — Flat Per-Order Fee',
    'merchant', m.id, 'flat_amount', 'amount', 'order',
    0.00, 2500, 0, 0, '[]'::jsonb, true, 30
FROM merchants m
WHERE m.business_name ILIKE 'Green Valley Grocery%' AND m.deleted_at IS NULL
LIMIT 1
ON CONFLICT (id) DO NOTHING;

-- 7. Store: Kazi Care Pharmacy (Low Essential Healthcare %)
INSERT INTO commission_rules (
    id, name, rule_type, merchant_id, calc_type, tier_basis, apply_per,
    commission_pct, flat_amount, service_fee, min_order, tiers, is_active, priority
)
SELECT
    'c1000001-0000-4000-8000-000000000007',
    'Kazi Care Pharmacy — Essential Healthcare Rate',
    'merchant', m.id, 'percentage', 'amount', 'order',
    8.00, 0, 0, 0, '[]'::jsonb, true, 30
FROM merchants m
WHERE m.business_name ILIKE 'Kazi Care Pharmacy%' AND m.deleted_at IS NULL
LIMIT 1
ON CONFLICT (id) DO NOTHING;

-- 8. Category: Electronics High-Ticket (Tiered by Item Amount)
INSERT INTO commission_rules (
    id, name, rule_type, category_id, calc_type, tier_basis, apply_per,
    commission_pct, flat_amount, service_fee, min_order, tiers, is_active, priority
)
SELECT
    'c1000001-0000-4000-8000-000000000008',
    'Electronics & High-Ticket — Low Margin Slab',
    'category', c.id, 'tiered', 'amount', 'item',
    0.00, 0, 0, 0,
    '[
        {"min_amount": 0, "max_amount": 5000, "rate_type": "percentage", "rate_value": 6},
        {"min_amount": 5000, "max_amount": 20000, "rate_type": "percentage", "rate_value": 4},
        {"min_amount": 20000, "max_amount": null, "rate_type": "percentage", "rate_value": 2.5}
    ]'::jsonb,
    true, 40
FROM merchant_categories c
WHERE c.slug = 'electronics-mobile-acc'
LIMIT 1
ON CONFLICT (id) DO NOTHING;

-- 9. Category: Fashion & Apparel (Tiered by Quantity)
INSERT INTO commission_rules (
    id, name, rule_type, category_id, calc_type, tier_basis, apply_per,
    commission_pct, flat_amount, service_fee, min_order, tiers, is_active, priority
)
SELECT
    'c1000001-0000-4000-8000-000000000009',
    'Fashion & Apparel — Quantity Tiered Commission',
    'category', c.id, 'tiered', 'quantity', 'item',
    0.00, 0, 0, 0,
    '[
        {"min_amount": 1, "max_amount": 2, "rate_type": "percentage", "rate_value": 12},
        {"min_amount": 3, "max_amount": 5, "rate_type": "percentage", "rate_value": 9},
        {"min_amount": 6, "max_amount": null, "rate_type": "percentage", "rate_value": 6}
    ]'::jsonb,
    true, 40
FROM merchant_categories c
WHERE c.slug = 'fashion-mens-clothing'
LIMIT 1
ON CONFLICT (id) DO NOTHING;

-- 10. Product: Bento Duo Feast for Two (Flat Per-Item Override)
INSERT INTO commission_rules (
    id, name, rule_type, merchant_id, product_id, calc_type, tier_basis, apply_per,
    commission_pct, flat_amount, service_fee, min_order, tiers, is_active, priority
)
SELECT
    'c1000001-0000-4000-8000-000000000010',
    'Bento Duo Feast — Featured Product Promo Rate',
    'product', p.merchant_id, p.id, 'flat_amount', 'amount', 'item',
    0.00, 150, 0, 0, '[]'::jsonb, true, 60
FROM products p
WHERE p.name ILIKE 'Bento Duo Feast%' AND p.deleted_at IS NULL
LIMIT 1
ON CONFLICT (id) DO NOTHING;
