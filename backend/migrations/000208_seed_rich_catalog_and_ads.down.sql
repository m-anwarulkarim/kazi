-- ============================================================================
-- Migration 000208 (Down): Surgical Rollback of Seeded Catalog, Ads & Promos
-- Never deletes any pre-existing user or merchant records.
-- ============================================================================

BEGIN;

-- 1. Remove seeded claimable offers
DELETE FROM claimable_offers
WHERE title IN (
    'Dhaka Flash Voucher — ৳150 Off',
    'Golden Mystery Feast Box',
    'Unlimited Free Delivery Pass (7 Days)',
    '10% Instant Wallet Cashback',
    'SuperApp Mega Bundle Saver',
    'London Welcome Voucher — £5 Off',
    'Mayfair Golden Mystery Box',
    '7-Day Free London Delivery Pass',
    '10% Instant UK Wallet Cashback',
    'London SuperApp Combo Bundle'
);

-- 2. Remove seeded coupons
DELETE FROM coupons
WHERE code IN (
    'KAZIBD15', 'DHAKAFREE', 'GROCERYBD200', 'PHARMABD10', 'BUNDLEDHAKA',
    'KAZIUK15', 'LONDONFREE', 'GROCERYUK5', 'PHARMAUK10', 'BUNDLELDN'
);

-- 3. Remove seeded ad campaigns (cascades to ad_sets, ads, ad_impressions, ad_daily_spend, ad_conversions)
DELETE FROM ad_campaigns
WHERE name IN (
    'BD Flash Feast: Sultan''s Kacchi Countdown',
    'BD Craving Carousel: Dhaka Brew & Bakery',
    'BD Video Spotlight: KAZI SuperApp Express',
    'BD Minimal Care: HealthPlus 24/7 Pharmacy',
    'BD Featured Value: Shwapno Fresh Bundles',
    'BD Featured Tech: TechHub & Lifestyle Carousel',
    'BD Sponsored Search: Sultan''s Kitchen Top Pick',
    'BD Checkout Upsell: KAZI Free Delivery Club',
    'GB Flash Feast: Dishoom Covent Garden Countdown',
    'GB Craving Carousel: Soho Smash & Grill',
    'GB Video Spotlight: KAZI London SuperApp',
    'GB Minimal Care: Mayfair Care Pharmacy',
    'GB Featured Value: London Fresh Mart Bundles',
    'GB Featured Tech: Oxford Tech & Gadgets Carousel',
    'GB Sponsored Search: Camden Coffee & Bakes',
    'GB Checkout Upsell: KAZI London Free Delivery'
);

-- 4. Remove newly seeded merchants (cascades to product_categories, products, merchant_services)
DELETE FROM merchants
WHERE slug IN (
    'sultans-kitchen-dhaka',
    'dhaka-brew-bakery',
    'shwapno-fresh-express',
    'healthplus-pharmacy-bd',
    'techhub-lifestyle-bd',
    'dishoom-street-kitchen',
    'soho-smash-grill',
    'camden-coffee-bakes',
    'london-fresh-mart',
    'mayfair-care-pharmacy',
    'oxford-tech-gadgets'
);

-- 5. Remove dedicated merchant owner accounts created by this migration
DELETE FROM users
WHERE email IN (
    'owner.sultans-kitchen@kazi-partners.bd',
    'owner.dhaka-brew@kazi-partners.bd',
    'owner.shwapno-express@kazi-partners.bd',
    'owner.healthplus-bd@kazi-partners.bd',
    'owner.techhub-bd@kazi-partners.bd',
    'owner.dishoom-kitchen@kazi-partners.co.uk',
    'owner.soho-smash@kazi-partners.co.uk',
    'owner.camden-coffee@kazi-partners.co.uk',
    'owner.london-fresh@kazi-partners.co.uk',
    'owner.mayfair-pharmacy@kazi-partners.co.uk',
    'owner.oxford-tech@kazi-partners.co.uk'
);

COMMIT;
