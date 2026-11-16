-- ============================================================================
-- KAZI SuperApp — DEVELOPMENT seed data (new UUID schema)
-- NOT part of the golang-migrate chain. Apply manually in dev only:
--   docker exec -i kazi_postgres psql -U postgres -d delivery_db < migrations/dev_seed.sql
-- Default password for every seeded user: Password@123
-- ============================================================================

CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- ---------------------------------------------------------------- Geo
INSERT INTO countries (id, code, name, currency, default_locale, timezone, is_active) VALUES
('c0000000-0000-0000-0000-000000000001', 'BD', 'Bangladesh', 'BDT', 'bn', 'Asia/Dhaka', true)
ON CONFLICT DO NOTHING;

INSERT INTO cities (id, country_id, name, slug, timezone, is_active) VALUES
('c1000000-0000-0000-0000-000000000001', 'c0000000-0000-0000-0000-000000000001', 'Dhaka', 'dhaka', 'Asia/Dhaka', true)
ON CONFLICT DO NOTHING;

INSERT INTO zones (id, city_id, name, type, boundary, is_active) VALUES
('c2000000-0000-0000-0000-000000000001', 'c1000000-0000-0000-0000-000000000001', 'Dhanmondi', 'area',
 ST_GeogFromText('POLYGON((90.36 23.73, 90.39 23.73, 90.39 23.76, 90.36 23.76, 90.36 23.73))'), true)
ON CONFLICT DO NOTHING;

-- ---------------------------------------------------------------- Users
INSERT INTO users (id, phone, email, password_hash, full_name, role, status, email_verified, phone_verified) VALUES
('a0000000-0000-0000-0000-000000000001', '+8801700000000', 'admin@kazi.local',    crypt('Password@123', gen_salt('bf')), 'সুপার অ্যাডমিন',          'super_admin', 'active', true, true),
('a0000000-0000-0000-0000-000000000002', '+8801711111111', 'kacchi@kazi.local',   crypt('Password@123', gen_salt('bf')), 'কাচ্চি ভাই ম্যানেজার',     'merchant',    'active', true, true),
('a0000000-0000-0000-0000-000000000003', '+8801722222222', 'mart@kazi.local',     crypt('Password@123', gen_salt('bf')), 'টার্বো মার্ট ম্যানেজার',    'merchant',    'active', true, true),
('a0000000-0000-0000-0000-000000000004', '+8801733333333', 'rider@kazi.local',    crypt('Password@123', gen_salt('bf')), 'রাকিব হোসেন (রাইডার)',    'driver',      'active', true, true),
('a0000000-0000-0000-0000-000000000005', '+8801744444444', 'customer@kazi.local', crypt('Password@123', gen_salt('bf')), 'আনোয়ারুল করিম',           'customer',    'active', true, true)
ON CONFLICT DO NOTHING;

-- ---------------------------------------------------------------- Merchants
INSERT INTO merchants (id, user_id, business_name, slug, business_type, description, phone, location, full_address, city_id, zone_id, commission_rate, is_verified, is_featured, status, rating_avg, rating_count, prep_time_avg) VALUES
('b0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000002',
 'কাচ্চি ভাই - ধানমন্ডি', 'kacchi-bhai-dhanmondi', 'restaurant',
 'ঐতিহ্যবাহী বাসমতি চালের কাচ্চি বিরিয়ানি ও মোগলাই খাবারের সেরা ঠিকানা', '+8801811111111',
 ST_SetSRID(ST_MakePoint(90.3742, 23.7465), 4326)::geography,
 'বাড়ি ১২, রোড ৭, ধানমন্ডি, ঢাকা ১২০৫',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 18.00, true, true, 'active', 4.8, 1250, 35),
('b0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000003',
 'টার্বো এক্সপ্রেস মার্ট', 'turbo-express-mart', 'grocery',
 '১৫ মিনিটে গ্রোসারি ডেলিভারি — তাজা শাকসবজি, ডেইরি, স্ন্যাকস ও নিত্যপণ্য', '+8801822222222',
 ST_SetSRID(ST_MakePoint(90.3685, 23.7510), 4326)::geography,
 'প্লট ৫, সাতমসজিদ রোড, ধানমন্ডি, ঢাকা',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 12.00, true, true, 'active', 4.6, 890, 15)
ON CONFLICT DO NOTHING;

-- ---------------------------------------------------------------- Catalog
INSERT INTO product_categories (id, merchant_id, name, name_bn, sort_order, is_active) VALUES
('d0000000-0000-0000-0000-000000000001', 'b0000000-0000-0000-0000-000000000001', 'Biryani',    'বিরিয়ানি',   1, true),
('d0000000-0000-0000-0000-000000000002', 'b0000000-0000-0000-0000-000000000001', 'Kebab',      'কাবাব',      2, true),
('d0000000-0000-0000-0000-000000000003', 'b0000000-0000-0000-0000-000000000002', 'Dairy',      'ডেইরি',      1, true),
('d0000000-0000-0000-0000-000000000004', 'b0000000-0000-0000-0000-000000000002', 'Vegetables', 'শাকসবজি',   2, true)
ON CONFLICT DO NOTHING;

INSERT INTO products (id, merchant_id, category_id, name, name_bn, description, price, compare_at_price, image_urls, is_available, is_featured, status) VALUES
('e0000000-0000-0000-0000-000000000001', 'b0000000-0000-0000-0000-000000000001', 'd0000000-0000-0000-0000-000000000001',
 'Basmati Mutton Kacchi', 'বাসমতি খাসির কাচ্চি', 'প্রিমিয়াম বাসমতি চাল ও খাসির মাংসের ঐতিহ্যবাহী কাচ্চি', 38000, 45000,
 ARRAY['https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000002', 'b0000000-0000-0000-0000-000000000001', 'd0000000-0000-0000-0000-000000000001',
 'Morog Polao', 'স্পেশাল মোরগ পোলাও', 'দেশি মুরগির ঐতিহ্যবাহী মোরগ পোলাও', 28000, NULL,
 ARRAY['https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000003', 'b0000000-0000-0000-0000-000000000001', 'd0000000-0000-0000-0000-000000000002',
 'Beef Sheekh Kebab (4 pcs)', 'বিফ শিক কাবাব (৪ পিস)', 'কয়লায় ঝলসানো জুসি বিফ শিক কাবাব', 22000, NULL,
 ARRAY['https://images.unsplash.com/photo-1555939594-58d7cb561ad1?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000004', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000003',
 'Aarong Milk 1L', 'আড়ং ডেইরি দুধ (১ লিটার)', 'পাস্তুরিত তরল দুধ', 9500, NULL,
 ARRAY['https://images.unsplash.com/photo-1550583724-b2692b85b150?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000005', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000003',
 'Farm Eggs (12)', 'ফার্মের লাল ডিম (১ ডজন)', 'তাজা ফার্মের ডিম', 15500, 16500,
 ARRAY['https://images.unsplash.com/photo-1582722872445-44dc5f7e3c8f?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000006', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000004',
 'Fresh Tomatoes 1kg', 'তাজা টমেটো (১ কেজি)', 'দেশি তাজা টমেটো', 8000, NULL,
 ARRAY['https://images.unsplash.com/photo-1546470427-e26264be0b0d?w=800'], true, false, 'active')
ON CONFLICT DO NOTHING;

-- ---------------------------------------------------------------- Driver
INSERT INTO drivers (id, user_id, vehicle_type, vehicle_number, status, is_verified, nid_verified, rating_avg, rating_count, total_deliveries, current_location) VALUES
('f0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000004',
 'motorcycle', 'DHA-LA-11-2233', 'online', true, true, 4.9, 320, 1150,
 ST_SetSRID(ST_MakePoint(90.3720, 23.7480), 4326)::geography)
ON CONFLICT DO NOTHING;

-- ---------------------------------------------------------------- Wallet
INSERT INTO wallets (user_id, balance, currency, is_active)
SELECT 'a0000000-0000-0000-0000-000000000005', 50000, 'BDT', true
WHERE NOT EXISTS (SELECT 1 FROM wallets WHERE user_id = 'a0000000-0000-0000-0000-000000000005');

-- ---------------------------------------------------------------- Promo banners
INSERT INTO promo_banners (title, subtitle, image_url, coupon_code, position, bg_gradient, priority, is_active) VALUES
('৫০% পর্যন্ত ছাড়!', 'প্রথম অর্ডারে WELCOME50 কুপনে', 'https://images.unsplash.com/photo-1504674900247-0877df9cc836?w=1200', 'WELCOME50', 'HERO_CAROUSEL', 'from-orange-500 to-red-600', 10, true),
('ফ্রি ডেলিভারি সপ্তাহ', '৫০০ টাকার অর্ডারে ডেলিভারি একদম ফ্রি', 'https://images.unsplash.com/photo-1526367790999-0150786686a2?w=1200', NULL, 'HERO_CAROUSEL', 'from-emerald-500 to-teal-600', 8, true),
('টার্বো মার্ট — ১৫ মিনিটে', 'গ্রোসারি এখন দুয়ারে, ঝড়ের গতিতে', 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=1200', NULL, 'MID_PAGE', 'from-violet-500 to-purple-600', 5, true)
ON CONFLICT DO NOTHING;

-- ---------------------------------------------------------------- Coupons
INSERT INTO coupons (code, title, title_bn, type, value, max_discount, min_order_amount, max_uses_total, max_uses_per_user, applicable_to, starts_at, expires_at, is_active) VALUES
('WELCOME50', '50% off first order', 'প্রথম অর্ডারে ৫০% ছাড়', 'percentage', 5000, 15000, 30000, 10000, 1, 'all', now(), now() + interval '90 days', true),
('KAZI100',   'Flat 100 BDT off',    'ফ্ল্যাট ১০০ টাকা ছাড়',   'fixed',     10000, NULL,  50000, 5000,  3, 'all', now(), now() + interval '30 days', true)
ON CONFLICT DO NOTHING;
