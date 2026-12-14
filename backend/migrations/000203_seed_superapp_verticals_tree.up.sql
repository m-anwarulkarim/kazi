-- 000203_seed_superapp_verticals_tree.up.sql
-- Production SuperApp Verticals & Services Tree completion (BD + GB):
-- 1. Fix missing/imprecise Bengali labels on retail & grocery verticals and archive stray inactive duplicate convenience_store vertical.
-- 2. Add 2 SuperApp verticals (travel_tickets, fintech_pay).
-- 3. Add 13 missing services under existing verticals + 8 services under the 2 new verticals (21 total).
-- 4. Map all new services in country_services for BD and GB (cng_auto active in BD, inactive in GB).

SET client_encoding TO 'UTF8';

BEGIN;

-- 1. Fix bilingual labels & archive stray inactive duplicate vertical
UPDATE verticals
SET name_bn = 'রিটেইল ও শপিং', updated_at = NOW()
WHERE slug = 'retail' AND (name_bn IS NULL OR TRIM(name_bn) = '');

UPDATE verticals
SET name_bn = 'গ্রোসারি ও কনভিনিয়েন্স', updated_at = NOW()
WHERE slug = 'grocery';

UPDATE verticals
SET is_active = false, status = 'inactive', deleted_at = COALESCE(deleted_at, NOW()), updated_at = NOW()
WHERE slug = 'convenience_store' AND is_active = false;

-- 2. Seed 2 new SuperApp verticals
INSERT INTO verticals (slug, name, name_bn, icon, sort_order, is_active, status)
VALUES
    ('travel_tickets', 'Travel & Tickets',  'ট্রাভেল ও টিকেট', 'plane', 70, true, 'active'),
    ('fintech_pay',    'KAZI Pay & Bills',  'কাজি পে ও বিল',   'zap',   80, true, 'active')
ON CONFLICT (slug) DO UPDATE
SET name = EXCLUDED.name,
    name_bn = EXCLUDED.name_bn,
    icon = EXCLUDED.icon,
    sort_order = EXCLUDED.sort_order,
    is_active = true,
    status = 'active',
    deleted_at = NULL,
    updated_at = NOW();

-- 3. Seed 21 missing SuperApp services across existing + new verticals
WITH svc_seed(vertical_slug, slug, name, name_bn, icon, sort_order) AS (
    VALUES
        -- Food Delivery
        ('food_delivery',  'home_chef',              'Home Kitchen & Tiffin',          'হোম কিচেন ও টিফিন',          'cooking-pot',    50),
        ('food_delivery',  'dine_in',                'Dine-In & Table Booking',        'ডাইন-ইন ও টেবিল বুকিং',      'utensils',       55),

        -- Grocery & Convenience
        ('grocery',        'dark_store',             'Turbo Mart (15-Min Dark Store)', 'টার্বো মার্ট (১৫ মি. ডেলিভারি)', 'zap',         15),
        ('grocery',        'wholesale_hub',          'Wholesale / B2B Market',         'পাইকারি ও B2B সাপ্লাই',      'package',        80),

        -- Retail & Shopping
        ('retail',         'baby_kids',              'Baby Care & Toys',               'বেবি কেয়ার ও খেলনা',         'gift',           50),
        ('retail',         'home_living',            'Home & Living',                  'হোম ও লিভিং',                'store',          60),
        ('retail',         'global_shopping',        'Global / Cross-Border Stores',   'গ্লোবাল ও ক্রস-বর্ডার স্টোর', 'shopping-bag',   85),

        -- Rides & Mobility
        ('rides_mobility', 'school_rides',           'School Rides & Daily Commute',   'স্কুল রাইড ও ডেইলি কমিউট',   'car',            50),
        ('rides_mobility', 'intercity_ride',         'Intercity / Outstation Car',     'আন্তঃজেলা কার রাইড',         'car',            60),
        ('rides_mobility', 'cng_auto',               'CNG / Auto Rickshaw',            'সিএনজি / অটো',               'bike',           70),

        -- Parcel & Courier
        ('parcel_courier', 'international_shipping', 'International Shipping & Cargo', 'আন্তর্জাতিক শিপিং ও কার্গো', 'plane',          40),

        -- Home Services
        ('home_services',  'plumbing_electrical',    'Plumbing & Electrical',          'প্লাম্বিং ও ইলেকট্রিক্যাল',   'wrench',         60),
        ('home_services',  'moving_shifting',        'Home Shifting & Movers',         'বাসা বদল ও মুভার্স',         'truck',          70),

        -- Travel & Tickets
        ('travel_tickets', 'bus_train_tickets',      'Bus & Train Tickets',            'বাস ও ট্রেন টিকেট',          'truck',          10),
        ('travel_tickets', 'flight_booking',         'Flight Booking',                 'ফ্লাইট বুকিং',               'plane',          20),
        ('travel_tickets', 'hotel_stays',            'Hotels & Stays',                 'হোটেল ও স্টে',               'store',          30),
        ('travel_tickets', 'events_cinema',          'Events & Cinema',                'ইভেন্ট ও সিনেমা',            'sparkles',       40),

        -- KAZI Pay & Bills
        ('fintech_pay',    'mobile_recharge',        'Mobile Recharge & Top-Up',       'মোবাইল রিচার্জ ও টপ-আপ',     'zap',            10),
        ('fintech_pay',    'utility_bills',          'Utility & Internet Bills',       'বিদ্যুৎ, গ্যাস ও ইন্টারনেট বিল', 'layers',      20),
        ('fintech_pay',    'donations_charity',      'For Good & Charity',             'দান ও চ্যারিটি',             'heart-pulse',    30),
        ('fintech_pay',    'gift_cards',             'Digital Gift Cards',             'ডিজিটাল গিফট কার্ড',         'gift',           40)
)
INSERT INTO services (vertical_id, slug, name, name_bn, icon, sort_order, is_active, status)
SELECT v.id, s.slug, s.name, s.name_bn, s.icon, s.sort_order, true, 'active'
FROM svc_seed s
JOIN verticals v ON v.slug = s.vertical_slug
ON CONFLICT (slug) DO UPDATE
SET vertical_id = EXCLUDED.vertical_id,
    name = EXCLUDED.name,
    name_bn = EXCLUDED.name_bn,
    icon = EXCLUDED.icon,
    sort_order = EXCLUDED.sort_order,
    is_active = true,
    status = 'active',
    deleted_at = NULL,
    updated_at = NOW();

-- 4. Map all active services into country_services for BD and GB
--    (cng_auto is enabled in BD and disabled in GB; all others enabled in both)
INSERT INTO country_services (country_id, service_id, is_active, status, sort_order)
SELECT
    c.id,
    s.id,
    CASE WHEN c.code = 'GB' AND s.slug = 'cng_auto' THEN false ELSE true END,
    CASE WHEN c.code = 'GB' AND s.slug = 'cng_auto' THEN 'inactive' ELSE 'active' END,
    s.sort_order
FROM countries c
CROSS JOIN services s
WHERE c.code IN ('BD', 'GB')
  AND s.deleted_at IS NULL
  AND s.is_active = true
  AND NOT EXISTS (
      SELECT 1 FROM country_services cs
      WHERE cs.country_id = c.id AND cs.service_id = s.id
  );

COMMIT;
