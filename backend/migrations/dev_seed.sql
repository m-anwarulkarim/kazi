-- ============================================================================
-- KAZI SuperApp — DEVELOPMENT seed data (new UUID schema)
-- NOT part of the golang-migrate chain. Apply manually in dev only:
--   docker exec -i kazi_postgres psql -U postgres -d delivery_db < migrations/dev_seed.sql
-- Default password for every seeded user: Password@123
-- All money amounts in paisa (×100). E.g. 38000 = ৳380.00
-- ============================================================================

CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- ================================================================== GEO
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

-- ================================================================== USERS
-- 5 original + 8 new merchant users + 2 new drivers + 2 extra customers = 17 users
INSERT INTO users (id, phone, email, password_hash, full_name, role, status, email_verified, phone_verified) VALUES
('a0000000-0000-0000-0000-000000000099', '+8801700000099', 'master.admin@kazi.local', crypt('Password@123', gen_salt('bf', 10)), 'Anwarul Karim (Super Admin)', 'super_admin', 'active', true, true),
('a0000000-0000-0000-0000-000000000001', '+8801700000000', 'admin@kazi.local',    crypt('Password@123', gen_salt('bf')), 'Super Admin',               'super_admin', 'active', true, true),
('a0000000-0000-0000-0000-000000000002', '+8801711111111', 'kacchi@kazi.local',   crypt('Password@123', gen_salt('bf')), 'Kacchi Bhai Manager',       'merchant',    'active', true, true),
('a0000000-0000-0000-0000-000000000003', '+8801722222222', 'mart@kazi.local',     crypt('Password@123', gen_salt('bf')), 'Turbo Mart Manager',        'merchant',    'active', true, true),
('a0000000-0000-0000-0000-000000000004', '+8801733333333', 'rider@kazi.local',    crypt('Password@123', gen_salt('bf')), 'Rakib Hossain',             'driver',      'active', true, true),
('a0000000-0000-0000-0000-000000000005', '+8801744444444', 'customer@kazi.local', crypt('Password@123', gen_salt('bf')), 'Anwarul Karim',             'customer',    'active', true, true),
-- new merchant users
('a0000000-0000-0000-0000-000000000006', '+8801755555555', 'pizza@kazi.local',    crypt('Password@123', gen_salt('bf')), 'Pizza Palace Manager',      'merchant',    'active', true, true),
('a0000000-0000-0000-0000-000000000007', '+8801766666666', 'chinese@kazi.local',  crypt('Password@123', gen_salt('bf')), 'Dragon Wok Manager',        'merchant',    'active', true, true),
('a0000000-0000-0000-0000-000000000008', '+8801777777777', 'burger@kazi.local',   crypt('Password@123', gen_salt('bf')), 'Burger Lab Manager',        'merchant',    'active', true, true),
('a0000000-0000-0000-0000-000000000009', '+8801788888888', 'chai@kazi.local',     crypt('Password@123', gen_salt('bf')), 'Chai & Bites Manager',      'merchant',    'active', true, true),
('a0000000-0000-0000-0000-000000000010', '+8801799999999', 'indian@kazi.local',   crypt('Password@123', gen_salt('bf')), 'Kolkata Kitchen Manager',   'merchant',    'active', true, true),
('a0000000-0000-0000-0000-000000000011', '+8801700011111', 'sweets@kazi.local',   crypt('Password@123', gen_salt('bf')), 'Alauddin Sweets Manager',   'merchant',    'active', true, true),
('a0000000-0000-0000-0000-000000000012', '+8801700022222', 'healthy@kazi.local',  crypt('Password@123', gen_salt('bf')), 'Green Bowl Manager',        'merchant',    'active', true, true),
('a0000000-0000-0000-0000-000000000013', '+8801700033333', 'shawarma@kazi.local', crypt('Password@123', gen_salt('bf')), 'Istanbul Shawarma Manager', 'merchant',    'active', true, true),
-- new drivers
('a0000000-0000-0000-0000-000000000014', '+8801700044444', 'rider2@kazi.local',   crypt('Password@123', gen_salt('bf')), 'Shakil Ahmed',              'driver',      'active', true, true),
('a0000000-0000-0000-0000-000000000015', '+8801700055555', 'rider3@kazi.local',   crypt('Password@123', gen_salt('bf')), 'Milon Hossain',             'driver',      'active', true, true),
-- extra customers
('a0000000-0000-0000-0000-000000000016', '+8801700066666', 'nadia@kazi.local',    crypt('Password@123', gen_salt('bf')), 'Nadia Rahman',              'customer',    'active', true, true),
('a0000000-0000-0000-0000-000000000017', '+8801700077777', 'farhan@kazi.local',   crypt('Password@123', gen_salt('bf')), 'Farhan Tanvir',             'customer',    'active', true, true)
ON CONFLICT DO NOTHING;

-- ================================================================== MERCHANT CATEGORIES (cuisines)
INSERT INTO merchant_categories (id, name, name_bn, slug, sort_order, is_active) VALUES
('cc000000-0000-0000-0000-000000000001', 'Bengali',       'বাঙালি',        'bengali',       1, true),
('cc000000-0000-0000-0000-000000000002', 'Chinese',       'চাইনিজ',       'chinese',       2, true),
('cc000000-0000-0000-0000-000000000003', 'Indian',        'ইন্ডিয়ান',     'indian',        3, true),
('cc000000-0000-0000-0000-000000000004', 'Pizza',         'পিৎজা',         'pizza',         4, true),
('cc000000-0000-0000-0000-000000000005', 'Burger',        'বার্গার',        'burger',        5, true),
('cc000000-0000-0000-0000-000000000006', 'Fast Food',     'ফাস্ট ফুড',    'fast-food',     6, true),
('cc000000-0000-0000-0000-000000000007', 'Biryani',       'বিরিয়ানি',     'biryani',       7, true),
('cc000000-0000-0000-0000-000000000008', 'Sweets',        'মিষ্টি',         'sweets',        8, true),
('cc000000-0000-0000-0000-000000000009', 'Healthy',       'হেলদি',         'healthy',       9, true),
('cc000000-0000-0000-0000-000000000010', 'Middle Eastern','মিডল ইস্টার্ন', 'middle-eastern',10, true),
('cc000000-0000-0000-0000-000000000011', 'Cafe & Tea',    'ক্যাফে ও চা',  'cafe-tea',      11, true),
('cc000000-0000-0000-0000-000000000012', 'Grocery',       'গ্রোসারি',      'grocery',       12, true)
ON CONFLICT DO NOTHING;

-- ================================================================== MERCHANTS (10 total)
INSERT INTO merchants (id, user_id, business_name, slug, business_type, description, phone, location, full_address, city_id, zone_id, commission_rate, is_verified, is_featured, status, rating_avg, rating_count, prep_time_avg) VALUES
('b0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000002',
 'Kacchi Bhai - Dhanmondi', 'kacchi-bhai-dhanmondi', 'restaurant',
 'Traditional basmati kacchi biryani and Mughlai cuisine', '+8801811111111',
 ST_SetSRID(ST_MakePoint(90.3742, 23.7465), 4326)::geography,
 'House 12, Road 7, Dhanmondi, Dhaka 1205',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 18.00, true, true, 'active', 4.8, 1250, 35),

('b0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000003',
 'Turbo Express Mart', 'turbo-express-mart', 'grocery',
 '15-minute grocery delivery — fresh produce, dairy, snacks & essentials', '+8801822222222',
 ST_SetSRID(ST_MakePoint(90.3685, 23.7510), 4326)::geography,
 'Plot 5, Satmasjid Road, Dhanmondi, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 12.00, true, true, 'active', 4.6, 890, 15),

('b0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000006',
 'Pizza Palace', 'pizza-palace-dhanmondi', 'restaurant',
 'Wood-fired artisan pizzas with premium imported cheese', '+8801833333333',
 ST_SetSRID(ST_MakePoint(90.3760, 23.7490), 4326)::geography,
 'Road 11, Dhanmondi, Dhaka 1205',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 15.00, true, true, 'active', 4.5, 670, 30),

('b0000000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000007',
 'Dragon Wok', 'dragon-wok', 'restaurant',
 'Authentic Cantonese and Szechuan wok dishes', '+8801844444444',
 ST_SetSRID(ST_MakePoint(90.3700, 23.7450), 4326)::geography,
 'House 25, Road 4, Dhanmondi, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 15.00, true, false, 'active', 4.4, 420, 25),

('b0000000-0000-0000-0000-000000000005', 'a0000000-0000-0000-0000-000000000008',
 'Burger Lab', 'burger-lab', 'restaurant',
 'Smash burgers, loaded fries, and thick shakes', '+8801855555555',
 ST_SetSRID(ST_MakePoint(90.3730, 23.7500), 4326)::geography,
 'House 8, Road 15, Dhanmondi, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 15.00, true, true, 'active', 4.6, 950, 20),

('b0000000-0000-0000-0000-000000000006', 'a0000000-0000-0000-0000-000000000009',
 'Chai & Bites', 'chai-and-bites', 'restaurant',
 'Masala chai, fuchka, jhalmuri, and street food favorites', '+8801866666666',
 ST_SetSRID(ST_MakePoint(90.3715, 23.7520), 4326)::geography,
 'Road 2, Dhanmondi, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 18.00, true, false, 'active', 4.7, 580, 15),

('b0000000-0000-0000-0000-000000000007', 'a0000000-0000-0000-0000-000000000010',
 'Kolkata Kitchen', 'kolkata-kitchen', 'restaurant',
 'Classic Kolkata-style rolls, biryanis, and Bengali thalis', '+8801877777777',
 ST_SetSRID(ST_MakePoint(90.3755, 23.7475), 4326)::geography,
 'House 3, Road 9, Dhanmondi, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 15.00, true, false, 'active', 4.3, 310, 30),

('b0000000-0000-0000-0000-000000000008', 'a0000000-0000-0000-0000-000000000011',
 'Alauddin Sweets', 'alauddin-sweets', 'restaurant',
 'Traditional Bengali sweets, mishti doi, and snacks', '+8801888888888',
 ST_SetSRID(ST_MakePoint(90.3690, 23.7460), 4326)::geography,
 'Mirpur Road, Dhanmondi, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 18.00, true, true, 'active', 4.7, 1100, 10),

('b0000000-0000-0000-0000-000000000009', 'a0000000-0000-0000-0000-000000000012',
 'Green Bowl', 'green-bowl', 'restaurant',
 'Health bowls, smoothies, salads, and grilled proteins', '+8801899999999',
 ST_SetSRID(ST_MakePoint(90.3745, 23.7515), 4326)::geography,
 'Road 27, Dhanmondi, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 15.00, true, false, 'active', 4.5, 220, 20),

('b0000000-0000-0000-0000-000000000010', 'a0000000-0000-0000-0000-000000000013',
 'Istanbul Shawarma', 'istanbul-shawarma', 'restaurant',
 'Authentic Turkish shawarma, falafel, and grilled kebabs', '+8801800011111',
 ST_SetSRID(ST_MakePoint(90.3710, 23.7488), 4326)::geography,
 'House 15, Road 5, Dhanmondi, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 15.00, true, true, 'active', 4.6, 480, 20)
ON CONFLICT DO NOTHING;

-- ================================================================== MERCHANT ↔ CUISINE MAP
INSERT INTO merchant_category_map (merchant_id, category_id) VALUES
('b0000000-0000-0000-0000-000000000001', 'cc000000-0000-0000-0000-000000000001'), -- Kacchi Bhai → Bengali
('b0000000-0000-0000-0000-000000000001', 'cc000000-0000-0000-0000-000000000007'), -- Kacchi Bhai → Biryani
('b0000000-0000-0000-0000-000000000002', 'cc000000-0000-0000-0000-000000000012'), -- Turbo Mart → Grocery
('b0000000-0000-0000-0000-000000000003', 'cc000000-0000-0000-0000-000000000004'), -- Pizza Palace → Pizza
('b0000000-0000-0000-0000-000000000003', 'cc000000-0000-0000-0000-000000000006'), -- Pizza Palace → Fast Food
('b0000000-0000-0000-0000-000000000004', 'cc000000-0000-0000-0000-000000000002'), -- Dragon Wok → Chinese
('b0000000-0000-0000-0000-000000000005', 'cc000000-0000-0000-0000-000000000005'), -- Burger Lab → Burger
('b0000000-0000-0000-0000-000000000005', 'cc000000-0000-0000-0000-000000000006'), -- Burger Lab → Fast Food
('b0000000-0000-0000-0000-000000000006', 'cc000000-0000-0000-0000-000000000011'), -- Chai & Bites → Cafe & Tea
('b0000000-0000-0000-0000-000000000006', 'cc000000-0000-0000-0000-000000000006'), -- Chai & Bites → Fast Food
('b0000000-0000-0000-0000-000000000007', 'cc000000-0000-0000-0000-000000000003'), -- Kolkata Kitchen → Indian
('b0000000-0000-0000-0000-000000000007', 'cc000000-0000-0000-0000-000000000001'), -- Kolkata Kitchen → Bengali
('b0000000-0000-0000-0000-000000000008', 'cc000000-0000-0000-0000-000000000008'), -- Alauddin → Sweets
('b0000000-0000-0000-0000-000000000008', 'cc000000-0000-0000-0000-000000000001'), -- Alauddin → Bengali
('b0000000-0000-0000-0000-000000000009', 'cc000000-0000-0000-0000-000000000009'), -- Green Bowl → Healthy
('b0000000-0000-0000-0000-000000000010', 'cc000000-0000-0000-0000-000000000010') -- Istanbul → Middle Eastern
ON CONFLICT DO NOTHING;

-- ================================================================== PRODUCT CATEGORIES (per merchant)
INSERT INTO product_categories (id, merchant_id, name, name_bn, sort_order, is_active) VALUES
-- Kacchi Bhai (existing)
('d0000000-0000-0000-0000-000000000001', 'b0000000-0000-0000-0000-000000000001', 'Biryani',    'বিরিয়ানি',   1, true),
('d0000000-0000-0000-0000-000000000002', 'b0000000-0000-0000-0000-000000000001', 'Kebab',      'কাবাব',      2, true),
-- Turbo Mart (existing)
('d0000000-0000-0000-0000-000000000003', 'b0000000-0000-0000-0000-000000000002', 'Dairy',      'ডেইরি',      1, true),
('d0000000-0000-0000-0000-000000000004', 'b0000000-0000-0000-0000-000000000002', 'Vegetables', 'শাকসবজি',   2, true),
-- Pizza Palace
('d0000000-0000-0000-0000-000000000005', 'b0000000-0000-0000-0000-000000000003', 'Classic Pizza',  'ক্লাসিক পিৎজা', 1, true),
('d0000000-0000-0000-0000-000000000006', 'b0000000-0000-0000-0000-000000000003', 'Premium Pizza',  'প্রিমিয়াম পিৎজা', 2, true),
('d0000000-0000-0000-0000-000000000007', 'b0000000-0000-0000-0000-000000000003', 'Sides',          'সাইডস', 3, true),
-- Dragon Wok
('d0000000-0000-0000-0000-000000000008', 'b0000000-0000-0000-0000-000000000004', 'Noodles',    'নুডলস',      1, true),
('d0000000-0000-0000-0000-000000000009', 'b0000000-0000-0000-0000-000000000004', 'Rice Dishes','রাইস ডিশ',   2, true),
('d0000000-0000-0000-0000-000000000010', 'b0000000-0000-0000-0000-000000000004', 'Appetizers', 'অ্যাপেটাইজার', 3, true),
-- Burger Lab
('d0000000-0000-0000-0000-000000000011', 'b0000000-0000-0000-0000-000000000005', 'Burgers',    'বার্গার',     1, true),
('d0000000-0000-0000-0000-000000000012', 'b0000000-0000-0000-0000-000000000005', 'Fries & Sides','ফ্রাইস',   2, true),
('d0000000-0000-0000-0000-000000000013', 'b0000000-0000-0000-0000-000000000005', 'Shakes',     'শেকস',       3, true),
-- Chai & Bites
('d0000000-0000-0000-0000-000000000014', 'b0000000-0000-0000-0000-000000000006', 'Tea & Drinks','চা ও পানীয়', 1, true),
('d0000000-0000-0000-0000-000000000015', 'b0000000-0000-0000-0000-000000000006', 'Street Food', 'স্ট্রিট ফুড', 2, true),
-- Kolkata Kitchen
('d0000000-0000-0000-0000-000000000016', 'b0000000-0000-0000-0000-000000000007', 'Rolls',      'রোলস',       1, true),
('d0000000-0000-0000-0000-000000000017', 'b0000000-0000-0000-0000-000000000007', 'Thalis',     'থালি',       2, true),
-- Alauddin Sweets
('d0000000-0000-0000-0000-000000000018', 'b0000000-0000-0000-0000-000000000008', 'Sweets',     'মিষ্টি',      1, true),
('d0000000-0000-0000-0000-000000000019', 'b0000000-0000-0000-0000-000000000008', 'Snacks',     'নাস্তা',     2, true),
-- Green Bowl
('d0000000-0000-0000-0000-000000000020', 'b0000000-0000-0000-0000-000000000009', 'Bowls',      'বাউলস',      1, true),
('d0000000-0000-0000-0000-000000000021', 'b0000000-0000-0000-0000-000000000009', 'Smoothies',  'স্মুদি',      2, true),
-- Istanbul Shawarma
('d0000000-0000-0000-0000-000000000022', 'b0000000-0000-0000-0000-000000000010', 'Shawarma',   'শাওয়ারমা',   1, true),
('d0000000-0000-0000-0000-000000000023', 'b0000000-0000-0000-0000-000000000010', 'Platters',   'প্ল্যাটার',   2, true)
ON CONFLICT DO NOTHING;

-- ================================================================== PRODUCTS (50+ items)
INSERT INTO products (id, merchant_id, category_id, name, name_bn, description, price, compare_at_price, image_urls, is_available, is_featured, status) VALUES
-- ── Kacchi Bhai (existing 3 + 2 new)
('e0000000-0000-0000-0000-000000000001', 'b0000000-0000-0000-0000-000000000001', 'd0000000-0000-0000-0000-000000000001',
 'Basmati Mutton Kacchi', 'বাসমতি খাসির কাচ্চি', 'Premium basmati rice with slow-cooked mutton kacchi', 38000, 45000,
 ARRAY['https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000002', 'b0000000-0000-0000-0000-000000000001', 'd0000000-0000-0000-0000-000000000001',
 'Morog Polao', 'স্পেশাল মোরগ পোলাও', 'Traditional chicken polao with desi chicken', 28000, NULL,
 ARRAY['https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000003', 'b0000000-0000-0000-0000-000000000001', 'd0000000-0000-0000-0000-000000000002',
 'Beef Sheekh Kebab (4 pcs)', 'বিফ শিক কাবাব (৪ পিস)', 'Charcoal-grilled juicy beef seekh kebab', 22000, NULL,
 ARRAY['https://images.unsplash.com/photo-1555939594-58d7cb561ad1?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000007', 'b0000000-0000-0000-0000-000000000001', 'd0000000-0000-0000-0000-000000000001',
 'Beef Tehari', 'বিফ তেহারি', 'Spicy beef tehari with aromatic rice', 18000, NULL,
 ARRAY['https://images.unsplash.com/photo-1589302168068-964664d93dc0?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000008', 'b0000000-0000-0000-0000-000000000001', 'd0000000-0000-0000-0000-000000000002',
 'Chicken Reshmi Kebab (4 pcs)', 'চিকেন রেশমি কাবাব (৪ পিস)', 'Soft and creamy chicken reshmi kebab', 20000, NULL,
 ARRAY['https://images.unsplash.com/photo-1599487488170-d11ec9c172f0?w=800'], true, false, 'active'),

-- ── Turbo Mart (existing 3 + 2 new)
('e0000000-0000-0000-0000-000000000004', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000003',
 'Aarong Milk 1L', 'আড়ং ডেইরি দুধ (১ লিটার)', 'Pasteurized liquid milk', 9500, NULL,
 ARRAY['https://images.unsplash.com/photo-1550583724-b2692b85b150?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000005', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000003',
 'Farm Eggs (12)', 'ফার্মের লাল ডিম (১ ডজন)', 'Fresh farm eggs', 15500, 16500,
 ARRAY['https://images.unsplash.com/photo-1582722872445-44dc5f7e3c8f?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000006', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000004',
 'Fresh Tomatoes 1kg', 'তাজা টমেটো (১ কেজি)', 'Fresh local tomatoes', 8000, NULL,
 ARRAY['https://images.unsplash.com/photo-1546470427-e26264be0b0d?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000009', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000004',
 'Potatoes 2kg', 'আলু (২ কেজি)', 'Fresh desi potatoes', 7000, NULL,
 ARRAY['https://images.unsplash.com/photo-1518977676601-b53f82ber497?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000010', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000003',
 'Pran Mango Juice 1L', 'প্রাণ ম্যাংগো জুস (১ লিটার)', 'Pran mango juice tetrapack', 6000, NULL,
 ARRAY['https://images.unsplash.com/photo-1546173159-315724a31696?w=800'], true, false, 'active'),

-- ── Pizza Palace (5 items)
('e0000000-0000-0000-0000-000000000011', 'b0000000-0000-0000-0000-000000000003', 'd0000000-0000-0000-0000-000000000005',
 'Margherita Pizza (12")', 'মার্গারিটা পিৎজা', 'Classic mozzarella and basil', 55000, NULL,
 ARRAY['https://images.unsplash.com/photo-1574071318508-1cdbab80d002?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000012', 'b0000000-0000-0000-0000-000000000003', 'd0000000-0000-0000-0000-000000000005',
 'Pepperoni Pizza (12")', 'পেপারনি পিৎজা', 'Loaded with premium pepperoni', 65000, NULL,
 ARRAY['https://images.unsplash.com/photo-1628840042765-356cda07504e?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000013', 'b0000000-0000-0000-0000-000000000003', 'd0000000-0000-0000-0000-000000000006',
 'BBQ Chicken Supreme (12")', 'বিবিকিউ চিকেন সুপ্রিম', 'BBQ chicken with bell peppers and olives', 75000, NULL,
 ARRAY['https://images.unsplash.com/photo-1565299624946-b28f40a0ae38?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000014', 'b0000000-0000-0000-0000-000000000003', 'd0000000-0000-0000-0000-000000000007',
 'Garlic Bread (4 pcs)', 'গার্লিক ব্রেড', 'Cheesy garlic bread sticks', 18000, NULL,
 ARRAY['https://images.unsplash.com/photo-1619531040576-f9416740661b?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000015', 'b0000000-0000-0000-0000-000000000003', 'd0000000-0000-0000-0000-000000000007',
 'Chicken Wings (6 pcs)', 'চিকেন উইংস', 'Spicy buffalo wings with ranch dip', 25000, NULL,
 ARRAY['https://images.unsplash.com/photo-1567620832903-9fc6debc209f?w=800'], true, false, 'active'),

-- ── Dragon Wok (5 items)
('e0000000-0000-0000-0000-000000000016', 'b0000000-0000-0000-0000-000000000004', 'd0000000-0000-0000-0000-000000000008',
 'Chow Mein', 'চাউমিন', 'Stir-fried egg noodles with vegetables and chicken', 22000, NULL,
 ARRAY['https://images.unsplash.com/photo-1585032226651-759b368d7246?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000017', 'b0000000-0000-0000-0000-000000000004', 'd0000000-0000-0000-0000-000000000008',
 'Pad Thai Noodles', 'প্যাড থাই নুডলস', 'Thai-style stir-fried rice noodles with shrimp', 28000, NULL,
 ARRAY['https://images.unsplash.com/photo-1559314809-0d155014e29e?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000018', 'b0000000-0000-0000-0000-000000000004', 'd0000000-0000-0000-0000-000000000009',
 'Chicken Fried Rice', 'চিকেন ফ্রাইড রাইস', 'Wok-tossed rice with chicken and egg', 20000, NULL,
 ARRAY['https://images.unsplash.com/photo-1603133872878-684f208fb84b?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000019', 'b0000000-0000-0000-0000-000000000004', 'd0000000-0000-0000-0000-000000000010',
 'Spring Rolls (6 pcs)', 'স্প্রিং রোল', 'Crispy vegetable spring rolls', 15000, NULL,
 ARRAY['https://images.unsplash.com/photo-1548507200-c2b06daebfce?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000020', 'b0000000-0000-0000-0000-000000000004', 'd0000000-0000-0000-0000-000000000009',
 'Szechuan Beef Rice', 'সেচুয়ান বিফ রাইস', 'Spicy Szechuan beef with steamed rice', 32000, NULL,
 ARRAY['https://images.unsplash.com/photo-1512058564366-18510be2db19?w=800'], true, false, 'active'),

-- ── Burger Lab (5 items)
('e0000000-0000-0000-0000-000000000021', 'b0000000-0000-0000-0000-000000000005', 'd0000000-0000-0000-0000-000000000011',
 'Classic Smash Burger', 'ক্লাসিক স্ম্যাশ বার্গার', 'Double smashed patty with cheese and secret sauce', 32000, NULL,
 ARRAY['https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000022', 'b0000000-0000-0000-0000-000000000005', 'd0000000-0000-0000-0000-000000000011',
 'Mushroom Swiss Burger', 'মাশরুম সুইস বার্গার', 'Beef patty topped with sauteed mushrooms and Swiss cheese', 38000, NULL,
 ARRAY['https://images.unsplash.com/photo-1572802419224-296b0aeee0d9?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000023', 'b0000000-0000-0000-0000-000000000005', 'd0000000-0000-0000-0000-000000000011',
 'Spicy Chicken Burger', 'স্পাইসি চিকেন বার্গার', 'Crispy fried chicken with sriracha mayo', 28000, NULL,
 ARRAY['https://images.unsplash.com/photo-1606755962773-d324e0a13086?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000024', 'b0000000-0000-0000-0000-000000000005', 'd0000000-0000-0000-0000-000000000012',
 'Loaded Cheese Fries', 'লোডেড চিজ ফ্রাইস', 'Fries with melted cheese and jalapenos', 15000, NULL,
 ARRAY['https://images.unsplash.com/photo-1573080496219-bb080dd4f877?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000025', 'b0000000-0000-0000-0000-000000000005', 'd0000000-0000-0000-0000-000000000013',
 'Oreo Milkshake', 'ওরিও মিল্কশেক', 'Thick and creamy Oreo milkshake', 18000, NULL,
 ARRAY['https://images.unsplash.com/photo-1572490122747-3968b75cc699?w=800'], true, false, 'active'),

-- ── Chai & Bites (4 items)
('e0000000-0000-0000-0000-000000000026', 'b0000000-0000-0000-0000-000000000006', 'd0000000-0000-0000-0000-000000000014',
 'Special Masala Chai', 'স্পেশাল মসলা চা', 'Aromatic masala chai with fresh spices', 4000, NULL,
 ARRAY['https://images.unsplash.com/photo-1556679343-c7306c1976bc?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000027', 'b0000000-0000-0000-0000-000000000006', 'd0000000-0000-0000-0000-000000000014',
 'Doodh Cha (Milk Tea)', 'দুধ চা', 'Classic Bangladeshi milk tea', 3000, NULL,
 ARRAY['https://images.unsplash.com/photo-1571934811356-5cc061b6821f?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000028', 'b0000000-0000-0000-0000-000000000006', 'd0000000-0000-0000-0000-000000000015',
 'Fuchka (8 pcs)', 'ফুচকা (৮ পিস)', 'Dhaka-style spicy fuchka with tamarind water', 8000, NULL,
 ARRAY['https://images.unsplash.com/photo-1601050690597-df0568f70950?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000029', 'b0000000-0000-0000-0000-000000000006', 'd0000000-0000-0000-0000-000000000015',
 'Jhalmuri', 'ঝালমুড়ি', 'Spicy puffed rice with peanuts and mustard oil', 5000, NULL,
 ARRAY['https://images.unsplash.com/photo-1567337710282-00832b415979?w=800'], true, false, 'active'),

-- ── Kolkata Kitchen (4 items)
('e0000000-0000-0000-0000-000000000030', 'b0000000-0000-0000-0000-000000000007', 'd0000000-0000-0000-0000-000000000016',
 'Double Egg Chicken Roll', 'ডাবল এগ চিকেন রোল', 'Kolkata-style egg roll with spiced chicken', 16000, NULL,
 ARRAY['https://images.unsplash.com/photo-1626700051175-6818013e1d4f?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000031', 'b0000000-0000-0000-0000-000000000007', 'd0000000-0000-0000-0000-000000000016',
 'Mutton Roll', 'মাটন রোল', 'Tender mutton chunks in paratha wrap', 20000, NULL,
 ARRAY['https://images.unsplash.com/photo-1626700051175-6818013e1d4f?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000032', 'b0000000-0000-0000-0000-000000000007', 'd0000000-0000-0000-0000-000000000017',
 'Chicken Thali', 'চিকেন থালি', 'Rice, chicken curry, dal, salad, and papad', 25000, NULL,
 ARRAY['https://images.unsplash.com/photo-1585937421612-70a008356fbe?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000033', 'b0000000-0000-0000-0000-000000000007', 'd0000000-0000-0000-0000-000000000017',
 'Kolkata Biryani', 'কলকাতা বিরিয়ানি', 'Kolkata-style biryani with potato and egg', 22000, NULL,
 ARRAY['https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800'], true, true, 'active'),

-- ── Alauddin Sweets (4 items)
('e0000000-0000-0000-0000-000000000034', 'b0000000-0000-0000-0000-000000000008', 'd0000000-0000-0000-0000-000000000018',
 'Roshogolla (6 pcs)', 'রসগোল্লা (৬ পিস)', 'Soft and spongy Bengali rasgulla', 12000, NULL,
 ARRAY['https://images.unsplash.com/photo-1666190053372-7064e5bfbadb?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000035', 'b0000000-0000-0000-0000-000000000008', 'd0000000-0000-0000-0000-000000000018',
 'Mishti Doi', 'মিষ্টি দই', 'Traditional sweet yogurt in clay pot', 8000, NULL,
 ARRAY['https://images.unsplash.com/photo-1488477181946-6428a0291777?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000036', 'b0000000-0000-0000-0000-000000000008', 'd0000000-0000-0000-0000-000000000018',
 'Chomchom (4 pcs)', 'চমচম (৪ পিস)', 'Classic chomchom with coconut flakes', 10000, NULL,
 ARRAY['https://images.unsplash.com/photo-1605197184301-ab0c43b90e53?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000037', 'b0000000-0000-0000-0000-000000000008', 'd0000000-0000-0000-0000-000000000019',
 'Singara (5 pcs)', 'সিঙ্গারা (৫ পিস)', 'Crispy samosa with spiced potato filling', 6000, NULL,
 ARRAY['https://images.unsplash.com/photo-1601050690597-df0568f70950?w=800'], true, false, 'active'),

-- ── Green Bowl (4 items)
('e0000000-0000-0000-0000-000000000038', 'b0000000-0000-0000-0000-000000000009', 'd0000000-0000-0000-0000-000000000020',
 'Grilled Chicken Bowl', 'গ্রিলড চিকেন বাউল', 'Brown rice, grilled chicken, avocado, and veggies', 35000, NULL,
 ARRAY['https://images.unsplash.com/photo-1512621776951-a57141f2eefd?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000039', 'b0000000-0000-0000-0000-000000000009', 'd0000000-0000-0000-0000-000000000020',
 'Falafel Salad Bowl', 'ফালাফেল সালাদ বাউল', 'Crispy falafel, hummus, mixed greens, and tahini', 30000, NULL,
 ARRAY['https://images.unsplash.com/photo-1540914124281-342587941389?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000040', 'b0000000-0000-0000-0000-000000000009', 'd0000000-0000-0000-0000-000000000021',
 'Mango Berry Smoothie', 'ম্যাংগো বেরি স্মুদি', 'Fresh mango, mixed berries, and yogurt', 18000, NULL,
 ARRAY['https://images.unsplash.com/photo-1505252585461-04db1eb84625?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000041', 'b0000000-0000-0000-0000-000000000009', 'd0000000-0000-0000-0000-000000000021',
 'Green Detox Smoothie', 'গ্রিন ডিটক্স স্মুদি', 'Spinach, banana, apple, and chia seeds', 16000, NULL,
 ARRAY['https://images.unsplash.com/photo-1610970881699-44a5587cabec?w=800'], true, false, 'active'),

-- ── Istanbul Shawarma (4 items)
('e0000000-0000-0000-0000-000000000042', 'b0000000-0000-0000-0000-000000000010', 'd0000000-0000-0000-0000-000000000022',
 'Chicken Shawarma Wrap', 'চিকেন শাওয়ারমা র‍্যাপ', 'Marinated chicken shawarma in lavash bread', 18000, NULL,
 ARRAY['https://images.unsplash.com/photo-1529006557810-274b9b2fc783?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000043', 'b0000000-0000-0000-0000-000000000010', 'd0000000-0000-0000-0000-000000000022',
 'Beef Shawarma Plate', 'বিফ শাওয়ারমা প্লেট', 'Sliced beef shawarma with rice and garlic sauce', 28000, NULL,
 ARRAY['https://images.unsplash.com/photo-1561651823-34feb02250e4?w=800'], true, false, 'active'),
('e0000000-0000-0000-0000-000000000044', 'b0000000-0000-0000-0000-000000000010', 'd0000000-0000-0000-0000-000000000023',
 'Mixed Grill Platter', 'মিক্সড গ্রিল প্ল্যাটার', 'Chicken tikka, beef kofta, seekh kebab with hummus', 55000, NULL,
 ARRAY['https://images.unsplash.com/photo-1544025162-d76694265947?w=800'], true, true, 'active'),
('e0000000-0000-0000-0000-000000000045', 'b0000000-0000-0000-0000-000000000010', 'd0000000-0000-0000-0000-000000000023',
 'Falafel Wrap', 'ফালাফেল র‍্যাপ', 'Crispy falafel with tahini sauce in pita', 15000, NULL,
 ARRAY['https://images.unsplash.com/photo-1593967853053-09e8652af58e?w=800'], true, false, 'active')
ON CONFLICT DO NOTHING;

-- ================================================================== DRIVERS (3 total)
INSERT INTO drivers (id, user_id, vehicle_type, vehicle_number, status, is_verified, nid_verified, rating_avg, rating_count, total_deliveries, current_location) VALUES
('f0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000004',
 'motorcycle', 'DHA-LA-11-2233', 'online', true, true, 4.9, 320, 1150,
 ST_SetSRID(ST_MakePoint(90.3720, 23.7480), 4326)::geography),
('f0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000014',
 'motorcycle', 'DHA-GA-55-7788', 'online', true, true, 4.7, 180, 620,
 ST_SetSRID(ST_MakePoint(90.3700, 23.7500), 4326)::geography),
('f0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000015',
 'bicycle', 'N/A', 'offline', true, true, 4.5, 90, 230,
 ST_SetSRID(ST_MakePoint(90.3750, 23.7470), 4326)::geography)
ON CONFLICT DO NOTHING;

-- ================================================================== WALLETS
INSERT INTO wallets (id, user_id, balance, currency, is_active) VALUES
('aa100000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000005', 50000, 'BDT', true),
('aa100000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000016', 120000, 'BDT', true),
('aa100000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000017', 25000, 'BDT', true),
('aa100000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000004', 85000, 'BDT', true)
ON CONFLICT DO NOTHING;

-- ================================================================== WALLET TRANSACTIONS (for demo customer)
INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, description, created_at) VALUES
('aa200000-0000-0000-0000-000000000001', 'aa100000-0000-0000-0000-000000000001', 'topup',    100000, 100000, 'bkash',   'bKash top-up',                    '2026-11-01 10:00:00+06'),
('aa200000-0000-0000-0000-000000000002', 'aa100000-0000-0000-0000-000000000001', 'debit',     38000,  62000, 'order',   'Order #KZI-20261105-001 payment',  '2026-11-05 13:30:00+06'),
('aa200000-0000-0000-0000-000000000003', 'aa100000-0000-0000-0000-000000000001', 'cashback',   5000,  67000, 'promo',   'Cashback for order',              '2026-11-05 14:00:00+06'),
('aa200000-0000-0000-0000-000000000004', 'aa100000-0000-0000-0000-000000000001', 'debit',     22000,  45000, 'order',   'Order #KZI-20261108-002 payment',  '2026-11-08 19:00:00+06'),
('aa200000-0000-0000-0000-000000000005', 'aa100000-0000-0000-0000-000000000001', 'topup',     50000,  95000, 'nagad',   'Nagad top-up',                    '2026-11-10 09:00:00+06'),
('aa200000-0000-0000-0000-000000000006', 'aa100000-0000-0000-0000-000000000001', 'debit',     55000,  40000, 'order',   'Order #KZI-20261112-003 payment',  '2026-11-12 20:15:00+06'),
('aa200000-0000-0000-0000-000000000007', 'aa100000-0000-0000-0000-000000000001', 'refund',    15000,  55000, 'refund',  'Refund for cancelled order',      '2026-11-13 11:00:00+06'),
('aa200000-0000-0000-0000-000000000008', 'aa100000-0000-0000-0000-000000000001', 'debit',      5000,  50000, 'order',   'Order #KZI-20261115-005 payment',  '2026-11-15 18:00:00+06')
ON CONFLICT DO NOTHING;

-- ================================================================== ORDERS (10 orders across statuses)
-- Note: orders table is partitioned by created_at (monthly). All seed orders fall in Nov 2026.
INSERT INTO orders (id, order_number, user_id, merchant_id, driver_id, status, order_type, payment_status, payment_method,
                    delivery_address, delivery_location, subtotal, delivery_fee, service_fee, discount_amount, total_amount,
                    promo_code, estimated_prep_time, estimated_delivery_time, actual_delivery_time,
                    confirmed_at, preparing_at, ready_at, picked_up_at, delivered_at, cancelled_at, cancel_reason, cancelled_by,
                    created_at, updated_at) VALUES

-- 1. Delivered order (Kacchi Bhai → customer)
('11000000-0000-0000-0000-000000000001', 'KZI-20261105-001',
 'a0000000-0000-0000-0000-000000000005', 'b0000000-0000-0000-0000-000000000001', 'f0000000-0000-0000-0000-000000000001',
 'delivered', 'delivery', 'paid', 'wallet',
 'House 42, Road 10, Dhanmondi, Dhaka', ST_SetSRID(ST_MakePoint(90.3750, 23.7495), 4326)::geography,
 60000, 5000, 1000, 0, 66000, NULL, 35, 25, 22,
 '2026-11-05 13:32:00+06', '2026-11-05 13:35:00+06', '2026-11-05 14:05:00+06', '2026-11-05 14:08:00+06', '2026-11-05 14:25:00+06', NULL, NULL, NULL,
 '2026-11-05 13:30:00+06', '2026-11-05 14:25:00+06'),

-- 2. Delivered order (Burger Lab → customer)
('11000000-0000-0000-0000-000000000002', 'KZI-20261108-002',
 'a0000000-0000-0000-0000-000000000005', 'b0000000-0000-0000-0000-000000000005', 'f0000000-0000-0000-0000-000000000002',
 'delivered', 'delivery', 'paid', 'wallet',
 'House 42, Road 10, Dhanmondi, Dhaka', ST_SetSRID(ST_MakePoint(90.3750, 23.7495), 4326)::geography,
 47000, 5000, 1000, 10000, 43000, 'WELCOME50', 20, 20, 18,
 '2026-11-08 19:02:00+06', '2026-11-08 19:05:00+06', '2026-11-08 19:20:00+06', '2026-11-08 19:22:00+06', '2026-11-08 19:38:00+06', NULL, NULL, NULL,
 '2026-11-08 19:00:00+06', '2026-11-08 19:38:00+06'),

-- 3. Delivered order (Pizza Palace → customer)
('11000000-0000-0000-0000-000000000003', 'KZI-20261112-003',
 'a0000000-0000-0000-0000-000000000005', 'b0000000-0000-0000-0000-000000000003', 'f0000000-0000-0000-0000-000000000001',
 'delivered', 'delivery', 'paid', 'wallet',
 'House 42, Road 10, Dhanmondi, Dhaka', ST_SetSRID(ST_MakePoint(90.3750, 23.7495), 4326)::geography,
 73000, 5000, 1500, 0, 79500, NULL, 30, 25, 28,
 '2026-11-12 20:17:00+06', '2026-11-12 20:20:00+06', '2026-11-12 20:45:00+06', '2026-11-12 20:48:00+06', '2026-11-12 21:10:00+06', NULL, NULL, NULL,
 '2026-11-12 20:15:00+06', '2026-11-12 21:10:00+06'),

-- 4. Cancelled order (Dragon Wok → customer)
('11000000-0000-0000-0000-000000000004', 'KZI-20261113-004',
 'a0000000-0000-0000-0000-000000000005', 'b0000000-0000-0000-0000-000000000004', NULL,
 'cancelled', 'delivery', 'refunded', 'wallet',
 'House 42, Road 10, Dhanmondi, Dhaka', ST_SetSRID(ST_MakePoint(90.3750, 23.7495), 4326)::geography,
 42000, 5000, 1000, 0, 48000, NULL, 25, 25, NULL,
 '2026-11-13 10:32:00+06', NULL, NULL, NULL, NULL, '2026-11-13 10:45:00+06', 'Restaurant too busy, long wait time', 'customer',
 '2026-11-13 10:30:00+06', '2026-11-13 10:45:00+06'),

-- 5. Delivered order (Chai & Bites → customer)
('11000000-0000-0000-0000-000000000005', 'KZI-20261115-005',
 'a0000000-0000-0000-0000-000000000005', 'b0000000-0000-0000-0000-000000000006', 'f0000000-0000-0000-0000-000000000001',
 'delivered', 'delivery', 'paid', 'bkash',
 'House 42, Road 10, Dhanmondi, Dhaka', ST_SetSRID(ST_MakePoint(90.3750, 23.7495), 4326)::geography,
 12000, 3000, 500, 0, 15500, NULL, 15, 15, 12,
 '2026-11-15 17:02:00+06', '2026-11-15 17:05:00+06', '2026-11-15 17:15:00+06', '2026-11-15 17:17:00+06', '2026-11-15 17:28:00+06', NULL, NULL, NULL,
 '2026-11-15 17:00:00+06', '2026-11-15 17:28:00+06'),

-- 6. Preparing order (Alauddin Sweets → customer)
('11000000-0000-0000-0000-000000000006', 'KZI-20261116-006',
 'a0000000-0000-0000-0000-000000000005', 'b0000000-0000-0000-0000-000000000008', NULL,
 'preparing', 'delivery', 'paid', 'bkash',
 'House 42, Road 10, Dhanmondi, Dhaka', ST_SetSRID(ST_MakePoint(90.3750, 23.7495), 4326)::geography,
 22000, 3000, 500, 0, 25500, NULL, 10, 15, NULL,
 '2026-11-16 10:02:00+06', '2026-11-16 10:05:00+06', NULL, NULL, NULL, NULL, NULL, NULL,
 '2026-11-16 10:00:00+06', '2026-11-16 10:05:00+06'),

-- 7. On the way order (Istanbul Shawarma → customer)
('11000000-0000-0000-0000-000000000007', 'KZI-20261116-007',
 'a0000000-0000-0000-0000-000000000005', 'b0000000-0000-0000-0000-000000000010', 'f0000000-0000-0000-0000-000000000002',
 'on_the_way', 'delivery', 'paid', 'cod',
 'House 42, Road 10, Dhanmondi, Dhaka', ST_SetSRID(ST_MakePoint(90.3750, 23.7495), 4326)::geography,
 46000, 5000, 1000, 0, 52000, NULL, 20, 20, NULL,
 '2026-11-16 12:32:00+06', '2026-11-16 12:35:00+06', '2026-11-16 12:50:00+06', '2026-11-16 12:52:00+06', NULL, NULL, NULL, NULL,
 '2026-11-16 12:30:00+06', '2026-11-16 12:52:00+06'),

-- 8. Pending order (Green Bowl → customer Nadia)
('11000000-0000-0000-0000-000000000008', 'KZI-20261116-008',
 'a0000000-0000-0000-0000-000000000016', 'b0000000-0000-0000-0000-000000000009', NULL,
 'pending', 'delivery', 'pending', 'wallet',
 'Flat 5B, Road 3, Dhanmondi, Dhaka', ST_SetSRID(ST_MakePoint(90.3735, 23.7505), 4326)::geography,
 35000, 5000, 1000, 0, 41000, NULL, 20, 20, NULL,
 NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL,
 '2026-11-16 13:00:00+06', '2026-11-16 13:00:00+06'),

-- 9. Delivered (Kacchi Bhai → customer Farhan)
('11000000-0000-0000-0000-000000000009', 'KZI-20261114-009',
 'a0000000-0000-0000-0000-000000000017', 'b0000000-0000-0000-0000-000000000001', 'f0000000-0000-0000-0000-000000000001',
 'delivered', 'delivery', 'paid', 'nagad',
 'House 18, Road 6, Dhanmondi, Dhaka', ST_SetSRID(ST_MakePoint(90.3740, 23.7470), 4326)::geography,
 38000, 5000, 1000, 0, 44000, NULL, 35, 25, 23,
 '2026-11-14 20:02:00+06', '2026-11-14 20:05:00+06', '2026-11-14 20:35:00+06', '2026-11-14 20:38:00+06', '2026-11-14 20:58:00+06', NULL, NULL, NULL,
 '2026-11-14 20:00:00+06', '2026-11-14 20:58:00+06'),

-- 10. Confirmed (Kolkata Kitchen → customer Nadia)
('11000000-0000-0000-0000-000000000010', 'KZI-20261116-010',
 'a0000000-0000-0000-0000-000000000016', 'b0000000-0000-0000-0000-000000000007', NULL,
 'confirmed', 'delivery', 'paid', 'card',
 'Flat 5B, Road 3, Dhanmondi, Dhaka', ST_SetSRID(ST_MakePoint(90.3735, 23.7505), 4326)::geography,
 36000, 5000, 1000, 10000, 32000, 'KAZI100', 30, 25, NULL,
 '2026-11-16 13:32:00+06', NULL, NULL, NULL, NULL, NULL, NULL, NULL,
 '2026-11-16 13:30:00+06', '2026-11-16 13:32:00+06')
ON CONFLICT DO NOTHING;

-- ================================================================== ORDER ITEMS
INSERT INTO order_items (id, order_id, product_id, product_name, quantity, unit_price, total_price, status) VALUES
-- Order 1: Kacchi + Kebab
('aa300000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000001', 'Basmati Mutton Kacchi', 1, 38000, 38000, 'ready'),
('aa300000-0000-0000-0000-000000000002', '11000000-0000-0000-0000-000000000001', 'e0000000-0000-0000-0000-000000000003', 'Beef Sheekh Kebab (4 pcs)', 1, 22000, 22000, 'ready'),
-- Order 2: Smash Burger + Fries
('aa300000-0000-0000-0000-000000000003', '11000000-0000-0000-0000-000000000002', 'e0000000-0000-0000-0000-000000000021', 'Classic Smash Burger', 1, 32000, 32000, 'ready'),
('aa300000-0000-0000-0000-000000000004', '11000000-0000-0000-0000-000000000002', 'e0000000-0000-0000-0000-000000000024', 'Loaded Cheese Fries', 1, 15000, 15000, 'ready'),
-- Order 3: Pepperoni + Garlic Bread
('aa300000-0000-0000-0000-000000000005', '11000000-0000-0000-0000-000000000003', 'e0000000-0000-0000-0000-000000000012', 'Pepperoni Pizza (12")', 1, 65000, 65000, 'ready'),
('aa300000-0000-0000-0000-000000000006', '11000000-0000-0000-0000-000000000003', 'e0000000-0000-0000-0000-000000000014', 'Garlic Bread (4 pcs)', 1, 18000, 18000, 'ready'),
-- Order 4: Chow Mein + Fried Rice (cancelled)
('aa300000-0000-0000-0000-000000000007', '11000000-0000-0000-0000-000000000004', 'e0000000-0000-0000-0000-000000000016', 'Chow Mein', 1, 22000, 22000, 'pending'),
('aa300000-0000-0000-0000-000000000008', '11000000-0000-0000-0000-000000000004', 'e0000000-0000-0000-0000-000000000018', 'Chicken Fried Rice', 1, 20000, 20000, 'pending'),
-- Order 5: Fuchka + Chai
('aa300000-0000-0000-0000-000000000009', '11000000-0000-0000-0000-000000000005', 'e0000000-0000-0000-0000-000000000028', 'Fuchka (8 pcs)', 1, 8000, 8000, 'ready'),
('aa300000-0000-0000-0000-000000000010', '11000000-0000-0000-0000-000000000005', 'e0000000-0000-0000-0000-000000000026', 'Special Masala Chai', 1, 4000, 4000, 'ready'),
-- Order 6: Sweets (preparing)
('aa300000-0000-0000-0000-000000000011', '11000000-0000-0000-0000-000000000006', 'e0000000-0000-0000-0000-000000000034', 'Roshogolla (6 pcs)', 1, 12000, 12000, 'preparing'),
('aa300000-0000-0000-0000-000000000012', '11000000-0000-0000-0000-000000000006', 'e0000000-0000-0000-0000-000000000036', 'Chomchom (4 pcs)', 1, 10000, 10000, 'preparing'),
-- Order 7: Shawarma (on_the_way)
('aa300000-0000-0000-0000-000000000013', '11000000-0000-0000-0000-000000000007', 'e0000000-0000-0000-0000-000000000042', 'Chicken Shawarma Wrap', 1, 18000, 18000, 'ready'),
('aa300000-0000-0000-0000-000000000014', '11000000-0000-0000-0000-000000000007', 'e0000000-0000-0000-0000-000000000043', 'Beef Shawarma Plate', 1, 28000, 28000, 'ready'),
-- Order 8: Green Bowl (pending)
('aa300000-0000-0000-0000-000000000015', '11000000-0000-0000-0000-000000000008', 'e0000000-0000-0000-0000-000000000038', 'Grilled Chicken Bowl', 1, 35000, 35000, 'pending'),
-- Order 9: Kacchi for Farhan
('aa300000-0000-0000-0000-000000000016', '11000000-0000-0000-0000-000000000009', 'e0000000-0000-0000-0000-000000000001', 'Basmati Mutton Kacchi', 1, 38000, 38000, 'ready'),
-- Order 10: Kolkata Kitchen for Nadia
('aa300000-0000-0000-0000-000000000017', '11000000-0000-0000-0000-000000000010', 'e0000000-0000-0000-0000-000000000030', 'Double Egg Chicken Roll', 2, 16000, 32000, 'pending'),
('aa300000-0000-0000-0000-000000000018', '11000000-0000-0000-0000-000000000010', 'e0000000-0000-0000-0000-000000000026', 'Special Masala Chai', 1, 4000, 4000, 'pending')
ON CONFLICT DO NOTHING;

-- ================================================================== PAYMENTS
INSERT INTO payments (id, order_id, user_id, amount, method, status, paid_at, created_at) VALUES
('aa400000-0000-0000-0000-000000000001', '11000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000005', 66000, 'wallet',  'completed', '2026-11-05 13:30:00+06', '2026-11-05 13:30:00+06'),
('aa400000-0000-0000-0000-000000000002', '11000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000005', 43000, 'wallet',  'completed', '2026-11-08 19:00:00+06', '2026-11-08 19:00:00+06'),
('aa400000-0000-0000-0000-000000000003', '11000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000005', 79500, 'wallet',  'completed', '2026-11-12 20:15:00+06', '2026-11-12 20:15:00+06'),
('aa400000-0000-0000-0000-000000000004', '11000000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000005', 48000, 'wallet',  'refunded',  '2026-11-13 10:30:00+06', '2026-11-13 10:30:00+06'),
('aa400000-0000-0000-0000-000000000005', '11000000-0000-0000-0000-000000000005', 'a0000000-0000-0000-0000-000000000005', 15500, 'bkash',   'completed', '2026-11-15 17:00:00+06', '2026-11-15 17:00:00+06'),
('aa400000-0000-0000-0000-000000000006', '11000000-0000-0000-0000-000000000006', 'a0000000-0000-0000-0000-000000000005', 25500, 'bkash',   'completed', '2026-11-16 10:00:00+06', '2026-11-16 10:00:00+06'),
('aa400000-0000-0000-0000-000000000007', '11000000-0000-0000-0000-000000000007', 'a0000000-0000-0000-0000-000000000005', 52000, 'cod',     'pending',   NULL,                     '2026-11-16 12:30:00+06'),
('aa400000-0000-0000-0000-000000000008', '11000000-0000-0000-0000-000000000009', 'a0000000-0000-0000-0000-000000000017', 44000, 'nagad',   'completed', '2026-11-14 20:00:00+06', '2026-11-14 20:00:00+06'),
('aa400000-0000-0000-0000-000000000009', '11000000-0000-0000-0000-000000000010', 'a0000000-0000-0000-0000-000000000016', 32000, 'card',    'completed', '2026-11-16 13:30:00+06', '2026-11-16 13:30:00+06')
ON CONFLICT DO NOTHING;

-- ================================================================== REFUNDS
INSERT INTO refunds (id, payment_id, order_id, user_id, amount, reason, status, refund_to, processed_at, created_at) VALUES
('aa500000-0000-0000-0000-000000000001', 'aa400000-0000-0000-0000-000000000004', '11000000-0000-0000-0000-000000000004',
 'a0000000-0000-0000-0000-000000000005', 48000,
 'Order cancelled — restaurant too busy', 'completed', 'wallet', '2026-11-13 11:00:00+06', '2026-11-13 10:46:00+06')
ON CONFLICT DO NOTHING;

-- ================================================================== REVIEWS
INSERT INTO reviews (id, user_id, order_id, merchant_id, driver_id, target_type, target_id, rating, comment, is_verified, created_at) VALUES
-- Reviews for merchants
('aa600000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000005', '11000000-0000-0000-0000-000000000001',
 'b0000000-0000-0000-0000-000000000001', 'f0000000-0000-0000-0000-000000000001',
 'merchant', 'b0000000-0000-0000-0000-000000000001', 5.0,
 'Best kacchi biryani in Dhaka! The mutton was perfectly cooked. Will order again.', true, '2026-11-05 15:00:00+06'),

('aa600000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000005', '11000000-0000-0000-0000-000000000002',
 'b0000000-0000-0000-0000-000000000005', 'f0000000-0000-0000-0000-000000000002',
 'merchant', 'b0000000-0000-0000-0000-000000000005', 4.5,
 'Amazing smash burger, fries were loaded. A bit greasy but totally worth it.', true, '2026-11-08 20:00:00+06'),

('aa600000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000005', '11000000-0000-0000-0000-000000000003',
 'b0000000-0000-0000-0000-000000000003', 'f0000000-0000-0000-0000-000000000001',
 'merchant', 'b0000000-0000-0000-0000-000000000003', 4.0,
 'Good pizza, slightly late delivery. The crust was nice and thin though.', true, '2026-11-12 22:00:00+06'),

('aa600000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000005', '11000000-0000-0000-0000-000000000005',
 'b0000000-0000-0000-0000-000000000006', 'f0000000-0000-0000-0000-000000000001',
 'merchant', 'b0000000-0000-0000-0000-000000000006', 5.0,
 'The fuchka was incredible! Just like the street side ones. Chai was perfect too.', true, '2026-11-15 18:00:00+06'),

('aa600000-0000-0000-0000-000000000005', 'a0000000-0000-0000-0000-000000000017', '11000000-0000-0000-0000-000000000009',
 'b0000000-0000-0000-0000-000000000001', 'f0000000-0000-0000-0000-000000000001',
 'merchant', 'b0000000-0000-0000-0000-000000000001', 4.5,
 'Kacchi was flavorful. Delivery was quick. Great experience overall.', true, '2026-11-14 21:30:00+06'),

-- Reviews for drivers
('aa600000-0000-0000-0000-000000000006', 'a0000000-0000-0000-0000-000000000005', '11000000-0000-0000-0000-000000000001',
 NULL, 'f0000000-0000-0000-0000-000000000001',
 'driver', 'f0000000-0000-0000-0000-000000000001', 5.0,
 'Very polite and fast delivery. Food was still hot.', true, '2026-11-05 15:05:00+06'),

('aa600000-0000-0000-0000-000000000007', 'a0000000-0000-0000-0000-000000000005', '11000000-0000-0000-0000-000000000002',
 NULL, 'f0000000-0000-0000-0000-000000000002',
 'driver', 'f0000000-0000-0000-0000-000000000002', 4.0,
 'Good delivery, but took a slightly longer route.', true, '2026-11-08 20:05:00+06')
ON CONFLICT DO NOTHING;

-- ================================================================== NOTIFICATIONS (for demo customer)
INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, read_at, created_at) VALUES
('aa700000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000005', 'order_delivered',
 'Order Delivered!', 'Your order #KZI-20261105-001 from Kacchi Bhai has been delivered. Enjoy!',
 '{"order_id":"11000000-0000-0000-0000-000000000001"}', 'in_app', true, '2026-11-05 14:30:00+06', '2026-11-05 14:25:00+06'),

('aa700000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000005', 'promo',
 '50% Off Your Next Order!', 'Use code WELCOME50 and get up to 150 Tk off on your next order.',
 '{"coupon_code":"WELCOME50"}', 'in_app', true, '2026-11-06 10:00:00+06', '2026-11-06 09:00:00+06'),

('aa700000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000005', 'order_delivered',
 'Order Delivered!', 'Your order #KZI-20261108-002 from Burger Lab has been delivered.',
 '{"order_id":"11000000-0000-0000-0000-000000000002"}', 'in_app', true, '2026-11-08 19:40:00+06', '2026-11-08 19:38:00+06'),

('aa700000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000005', 'wallet_credit',
 'Cashback Received!', 'You earned 50 Tk cashback from your Burger Lab order.',
 '{"amount":5000}', 'in_app', true, '2026-11-08 20:00:00+06', '2026-11-08 19:45:00+06'),

('aa700000-0000-0000-0000-000000000005', 'a0000000-0000-0000-0000-000000000005', 'order_delivered',
 'Order Delivered!', 'Your Pizza Palace order #KZI-20261112-003 is here!',
 '{"order_id":"11000000-0000-0000-0000-000000000003"}', 'in_app', true, '2026-11-12 21:15:00+06', '2026-11-12 21:10:00+06'),

('aa700000-0000-0000-0000-000000000006', 'a0000000-0000-0000-0000-000000000005', 'order_cancelled',
 'Order Cancelled', 'Your Dragon Wok order #KZI-20261113-004 has been cancelled. Refund initiated.',
 '{"order_id":"11000000-0000-0000-0000-000000000004"}', 'in_app', true, '2026-11-13 10:50:00+06', '2026-11-13 10:46:00+06'),

('aa700000-0000-0000-0000-000000000007', 'a0000000-0000-0000-0000-000000000005', 'wallet_credit',
 'Refund Processed', 'Your refund of 480 Tk has been credited to your wallet.',
 '{"amount":48000}', 'in_app', true, '2026-11-13 11:05:00+06', '2026-11-13 11:00:00+06'),

('aa700000-0000-0000-0000-000000000008', 'a0000000-0000-0000-0000-000000000005', 'order_delivered',
 'Order Delivered!', 'Chai & Bites order delivered. Rate your experience!',
 '{"order_id":"11000000-0000-0000-0000-000000000005"}', 'in_app', false, NULL, '2026-11-15 17:30:00+06'),

('aa700000-0000-0000-0000-000000000009', 'a0000000-0000-0000-0000-000000000005', 'order_update',
 'Order Being Prepared', 'Alauddin Sweets is preparing your order #KZI-20261116-006.',
 '{"order_id":"11000000-0000-0000-0000-000000000006"}', 'in_app', false, NULL, '2026-11-16 10:05:00+06'),

('aa700000-0000-0000-0000-000000000010', 'a0000000-0000-0000-0000-000000000005', 'order_update',
 'Rider On The Way!', 'Your Istanbul Shawarma order is on the way. ETA 10 min.',
 '{"order_id":"11000000-0000-0000-0000-000000000007"}', 'in_app', false, NULL, '2026-11-16 12:52:00+06'),

('aa700000-0000-0000-0000-000000000011', 'a0000000-0000-0000-0000-000000000005', 'promo',
 'Flash Sale! 30% Off at Pizza Palace', 'For the next 2 hours, get 30% off on all pizzas. Order now!',
 '{"flash_sale_id":"ab100000-0000-0000-0000-000000000001"}', 'push', false, NULL, '2026-11-16 11:00:00+06'),

('aa700000-0000-0000-0000-000000000012', 'a0000000-0000-0000-0000-000000000005', 'system',
 'Welcome to Kazi Prime!', 'Get free delivery, exclusive discounts, and priority support with Kazi Prime.',
 NULL, 'in_app', false, NULL, '2026-11-16 09:00:00+06')
ON CONFLICT DO NOTHING;

-- ================================================================== NOTIFICATION PREFERENCES
INSERT INTO notification_preferences (user_id, push_enabled, sms_enabled, email_enabled, whatsapp_enabled) VALUES
('a0000000-0000-0000-0000-000000000005', true, true, true, false)
ON CONFLICT DO NOTHING;

-- ================================================================== SUPPORT TICKETS
INSERT INTO support_tickets (id, ticket_number, user_id, order_id, category, subject, description, priority, status, resolution, resolved_at, created_at) VALUES
('aa800000-0000-0000-0000-000000000001', 'TKT-00000001',
 'a0000000-0000-0000-0000-000000000005', '11000000-0000-0000-0000-000000000004',
 'order_issue', 'Order cancelled but refund not received',
 'I cancelled my Dragon Wok order #KZI-20261113-004 but have not received the refund yet. Please check.',
 'high', 'resolved',
 'Refund of 480 Tk has been processed to your wallet. Please check your wallet balance.',
 '2026-11-13 11:30:00+06', '2026-11-13 10:50:00+06'),

('aa800000-0000-0000-0000-000000000002', 'TKT-00000002',
 'a0000000-0000-0000-0000-000000000005', '11000000-0000-0000-0000-000000000003',
 'order_issue', 'Missing garlic bread in my pizza order',
 'I ordered Pepperoni Pizza with Garlic Bread from Pizza Palace but the garlic bread was missing from the delivery.',
 'normal', 'in_progress',
 NULL, NULL, '2026-11-13 09:00:00+06'),

('aa800000-0000-0000-0000-000000000003', 'TKT-00000003',
 'a0000000-0000-0000-0000-000000000016', NULL,
 'account', 'Cannot update my delivery address',
 'I am trying to add a new delivery address but the app shows an error. Please help.',
 'low', 'open',
 NULL, NULL, '2026-11-15 14:00:00+06')
ON CONFLICT DO NOTHING;

-- ================================================================== SUPPORT MESSAGES
INSERT INTO support_messages (id, ticket_id, sender_id, sender_role, message, created_at) VALUES
-- Ticket 1 conversation
('aa900000-0000-0000-0000-000000000001', 'aa800000-0000-0000-0000-000000000001',
 'a0000000-0000-0000-0000-000000000005', 'customer',
 'I cancelled my Dragon Wok order but have not received the refund yet.', '2026-11-13 10:50:00+06'),
('aa900000-0000-0000-0000-000000000002', 'aa800000-0000-0000-0000-000000000001',
 'a0000000-0000-0000-0000-000000000001', 'super_admin',
 'We have initiated your refund. 480 Tk has been credited to your Kazi wallet. Please check your balance.', '2026-11-13 11:15:00+06'),
('aa900000-0000-0000-0000-000000000003', 'aa800000-0000-0000-0000-000000000001',
 'a0000000-0000-0000-0000-000000000005', 'customer',
 'Yes, I received it. Thank you for the quick resolution!', '2026-11-13 11:25:00+06'),

-- Ticket 2 conversation
('aa900000-0000-0000-0000-000000000004', 'aa800000-0000-0000-0000-000000000002',
 'a0000000-0000-0000-0000-000000000005', 'customer',
 'The garlic bread was missing from my Pizza Palace order. Can I get a refund or redelivery?', '2026-11-13 09:00:00+06'),
('aa900000-0000-0000-0000-000000000005', 'aa800000-0000-0000-0000-000000000002',
 'a0000000-0000-0000-0000-000000000001', 'super_admin',
 'We apologize for the inconvenience. We are contacting Pizza Palace about this. Would you prefer a wallet credit or redelivery?', '2026-11-13 09:30:00+06')
ON CONFLICT DO NOTHING;

-- ================================================================== COUPONS (keep existing + add more)
INSERT INTO coupons (id, code, title, title_bn, type, value, max_discount, min_order_amount, max_uses_total, max_uses_per_user, applicable_to, starts_at, expires_at, is_active) VALUES
('ab000000-0000-0000-0000-000000000001', 'WELCOME50', '50% off first order', 'প্রথম অর্ডারে ৫০% ছাড়',      'percentage', 5000, 15000, 30000, 10000, 1, 'all',     now(), now() + interval '90 days', true),
('ab000000-0000-0000-0000-000000000002', 'KAZI100',   'Flat 100 BDT off',    'ফ্ল্যাট ১০০ টাকা ছাড়',          'fixed',      10000, NULL,  50000, 5000,  3, 'all',     now(), now() + interval '30 days', true),
('ab000000-0000-0000-0000-000000000003', 'FREEDEL',   'Free Delivery',       'ফ্রি ডেলিভারি',                  'free_delivery', 0, NULL,  20000, 2000,  5, 'all',     now(), now() + interval '15 days', true),
('ab000000-0000-0000-0000-000000000004', 'PIZZA20',   '20% off Pizza Palace','পিৎজা প্যালেসে ২০% ছাড়',       'percentage', 2000, 10000, 40000, 500,   2, 'food',    now(), now() + interval '14 days', true),
('ab000000-0000-0000-0000-000000000005', 'BURGER50',  'Flat 50 off Burgers', 'বার্গারে ৫০ টাকা ছাড়',          'fixed',      5000,  NULL,  25000, 1000,  1, 'food',    now(), now() + interval '7 days',  true),
('ab000000-0000-0000-0000-000000000006', 'CASHBACK10','10% Cashback',        '১০% ক্যাশব্যাক',                'cashback',   1000, 20000, 30000, 3000,  2, 'all',     now(), now() + interval '30 days', true)
ON CONFLICT DO NOTHING;

-- ================================================================== FLASH SALES
INSERT INTO flash_sales (id, title, title_bn, merchant_id, product_ids, discount_type, discount_value, starts_at, ends_at, max_orders, is_active) VALUES
('ab100000-0000-0000-0000-000000000001', '30% Off All Pizzas!', 'সব পিৎজায় ৩০% ছাড়!',
 'b0000000-0000-0000-0000-000000000003',
 ARRAY['e0000000-0000-0000-0000-000000000011','e0000000-0000-0000-0000-000000000012','e0000000-0000-0000-0000-000000000013']::UUID[],
 'percentage', 3000, now(), now() + interval '2 hours', 50, true),

('ab100000-0000-0000-0000-000000000002', 'Burger Lab Happy Hour — 100 Tk Off', 'বার্গার ল্যাব হ্যাপি আওয়ার',
 'b0000000-0000-0000-0000-000000000005',
 ARRAY['e0000000-0000-0000-0000-000000000021','e0000000-0000-0000-0000-000000000022','e0000000-0000-0000-0000-000000000023']::UUID[],
 'fixed', 10000, now(), now() + interval '3 hours', 100, true),

('ab100000-0000-0000-0000-000000000003', 'Sweets Festival — 25% Off', 'মিষ্টি উৎসব — ২৫% ছাড়',
 'b0000000-0000-0000-0000-000000000008',
 ARRAY['e0000000-0000-0000-0000-000000000034','e0000000-0000-0000-0000-000000000035','e0000000-0000-0000-0000-000000000036']::UUID[],
 'percentage', 2500, now() + interval '1 day', now() + interval '2 days', 200, true)
ON CONFLICT DO NOTHING;

-- ================================================================== PROMO BANNERS
INSERT INTO promo_banners (title, subtitle, image_url, coupon_code, position, bg_gradient, priority, is_active) VALUES
('50% Off Your First Order!', 'Use WELCOME50 coupon at checkout', 'https://images.unsplash.com/photo-1504674900247-0877df9cc836?w=1200', 'WELCOME50', 'HERO_CAROUSEL', 'from-orange-500 to-red-600', 10, true),
('Free Delivery Week', 'Free delivery on orders above 200 Tk', 'https://images.unsplash.com/photo-1526367790999-0150786686a2?w=1200', 'FREEDEL', 'HERO_CAROUSEL', 'from-emerald-500 to-teal-600', 8, true),
('Turbo Mart — 15 Min Delivery', 'Groceries at your doorstep, lightning fast', 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=1200', NULL, 'MID_PAGE', 'from-violet-500 to-purple-600', 5, true),
('Burger Lab Happy Hour', '100 Tk off on all burgers — limited time!', 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=1200', 'BURGER50', 'HERO_CAROUSEL', 'from-yellow-500 to-orange-600', 7, true),
('Pizza Flash Sale — 30% Off', 'All pizzas at Pizza Palace, 2 hours only!', 'https://images.unsplash.com/photo-1574071318508-1cdbab80d002?w=1200', 'PIZZA20', 'HERO_CAROUSEL', 'from-red-500 to-pink-600', 9, true)
ON CONFLICT DO NOTHING;

-- ================================================================== SUBSCRIPTION PLANS (Kazi Prime)
INSERT INTO subscription_plans (id, name, name_bn, price_monthly, price_yearly, currency, benefits, is_active, sort_order) VALUES
('ab200000-0000-0000-0000-000000000001', 'Kazi Prime', 'কাজি প্রাইম',
 9900, 99900, 'BDT',
 '{"free_delivery": true, "priority_support": true, "exclusive_discounts": true, "cashback_boost": 2, "max_orders_per_month": null, "early_access_flash_sales": true}',
 true, 1),
('ab200000-0000-0000-0000-000000000002', 'Kazi Prime Lite', 'কাজি প্রাইম লাইট',
 4900, 49900, 'BDT',
 '{"free_delivery": false, "priority_support": false, "exclusive_discounts": true, "cashback_boost": 1.5, "max_orders_per_month": 15, "early_access_flash_sales": false}',
 true, 2)
ON CONFLICT DO NOTHING;

-- ================================================================== LOYALTY TIERS
INSERT INTO loyalty_tiers (id, name, name_bn, min_points, multiplier, sort_order) VALUES
('ab400000-0000-0000-0000-000000000001', 'Bronze', 'ব্রোঞ্জ',      0,    1.0, 1),
('ab400000-0000-0000-0000-000000000002', 'Silver', 'সিলভার',      500,  1.5, 2),
('ab400000-0000-0000-0000-000000000003', 'Gold',   'গোল্ড',      2000,  2.0, 3),
('ab400000-0000-0000-0000-000000000004', 'Platinum','প্লাটিনাম', 5000,  3.0, 4)
ON CONFLICT DO NOTHING;

-- ================================================================== GAMIFICATION CHALLENGES
INSERT INTO gamification_challenges (id, title, title_bn, description, type, target_action, target_value, reward_points, reward_type, starts_at, ends_at, is_active) VALUES
('ab500000-0000-0000-0000-000000000001', '5 Orders Challenge', '৫টি অর্ডার দিন',
 'Complete 5 orders to earn 50 bonus points', 'milestone', 'order_complete', 5, 50, 'points',
 '2026-11-01 00:00:00+06', '2026-12-31 23:59:59+06', true),
('ab500000-0000-0000-0000-000000000002', 'Spend 1000 Tk', '১০০০ টাকা খরচ করুন',
 'Spend a total of 1000 Tk to earn 100 bonus points', 'milestone', 'total_spend', 100000, 100, 'points',
 '2026-11-01 00:00:00+06', '2026-12-31 23:59:59+06', true),
('ab500000-0000-0000-0000-000000000003', 'Review Master', '৩টি রিভিউ দিন',
 'Write 3 reviews to earn 30 bonus points', 'milestone', 'review_submit', 3, 30, 'points',
 '2026-11-01 00:00:00+06', '2026-12-31 23:59:59+06', true)
ON CONFLICT DO NOTHING;

-- ================================================================== LOYALTY ACCOUNTS (for demo customers)
INSERT INTO loyalty_accounts (id, user_id, tier_id, total_points, available_points, lifetime_points) VALUES
('ab600000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000005',
 'ab400000-0000-0000-0000-000000000002', 620, 520, 620),
('ab600000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000016',
 'ab400000-0000-0000-0000-000000000001', 150, 150, 150),
('ab600000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000017',
 'ab400000-0000-0000-0000-000000000001', 80, 80, 80)
ON CONFLICT DO NOTHING;

-- ================================================================== REFERRALS (sample code for demo customer)
INSERT INTO referrals (id, referrer_id, code, status, reward_points, created_at) VALUES
('ab700000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000005',
 'KAZIANWR8K', 'pending', 100, '2026-11-10 12:00:00+06')
ON CONFLICT DO NOTHING;

-- Demo customer has Kazi Prime monthly
INSERT INTO subscriptions (id, user_id, plan_id, status, billing_cycle, current_period_start, current_period_end) VALUES
('ab300000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000005',
 'ab200000-0000-0000-0000-000000000001', 'active', 'monthly',
 '2026-11-01 00:00:00+06', '2026-12-01 00:00:00+06')
ON CONFLICT DO NOTHING;
