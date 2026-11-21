-- Master User Setup for master.admin@kazi.local
BEGIN;

INSERT INTO users (
    id, phone, email, password_hash, full_name, role, status, email_verified, phone_verified, locale, currency, timezone
) VALUES (
    'a0000000-0000-0000-0000-000000000099',
    '+8801700000099',
    'master.admin@kazi.local',
    crypt('Password@123', gen_salt('bf', 10)),
    'Anwarul Karim (Super Admin)',
    'super_admin',
    'active',
    true,
    true,
    'bn',
    'BDT',
    'Asia/Dhaka'
) ON CONFLICT (email) DO UPDATE SET
    password_hash = crypt('Password@123', gen_salt('bf', 10)),
    role = 'super_admin',
    status = 'active',
    email_verified = true,
    phone_verified = true,
    updated_at = now();

UPDATE users SET
    email = 'master.admin@kazi.local',
    password_hash = crypt('Password@123', gen_salt('bf', 10)),
    role = 'super_admin',
    status = 'active',
    email_verified = true,
    phone_verified = true
WHERE email = 'master.admin@kazi.local';

INSERT INTO merchants (
    id, user_id, business_name, slug, business_type, description, phone, email, location, full_address, city_id, zone_id, commission_rate, is_verified, is_featured, status, rating_avg, rating_count, prep_time_avg
) VALUES (
    'b0000000-0000-0000-0000-000000000099',
    'a0000000-0000-0000-0000-000000000099',
    'Kazi Master Kitchen',
    'kazi-master-kitchen',
    'restaurant',
    'মাস্টার কিচেন ও মার্চেন্ট ড্যাশবোর্ড — কেডিএস, মেনু এবং অর্ডার ম্যানেজমেন্ট',
    '+8801700000099',
    'master.admin@kazi.local',
    ST_SetSRID(ST_MakePoint(90.3742, 23.7465), 4326)::geography,
    'বাড়ি ১, রোড ৭, ধানমন্ডি, ঢাকা ১২০৫',
    'c1000000-0000-0000-0000-000000000001',
    'c2000000-0000-0000-0000-000000000001',
    15.00,
    true,
    true,
    'active',
    5.00,
    120,
    20
) ON CONFLICT (id) DO UPDATE SET
    user_id = 'a0000000-0000-0000-0000-000000000099',
    status = 'active',
    is_verified = true;

UPDATE merchants SET user_id = 'a0000000-0000-0000-0000-000000000099' WHERE id = 'b0000000-0000-0000-0000-000000000099';

INSERT INTO drivers (
    id, user_id, vehicle_type, vehicle_number, status, is_verified, nid_verified, rating_avg, rating_count, total_deliveries, total_earnings, current_location
) VALUES (
    'f0000000-0000-0000-0000-000000000099',
    'a0000000-0000-0000-0000-000000000099',
    'motorcycle',
    'ঢাকা মেট্রো-হ-৯৯৯৯',
    'online',
    true,
    true,
    5.00,
    250,
    580,
    7500000,
    ST_SetSRID(ST_MakePoint(90.3720, 23.7480), 4326)::geography
) ON CONFLICT (user_id) DO UPDATE SET
    status = 'online',
    is_verified = true,
    total_deliveries = 580,
    rating_avg = 5.00;

INSERT INTO wallets (
    id, user_id, balance, currency, is_active
) VALUES (
    'aa100000-0000-0000-0000-000000000099',
    'a0000000-0000-0000-0000-000000000099',
    500000,
    'BDT',
    true
) ON CONFLICT (user_id) DO UPDATE SET
    balance = 500000,
    is_active = true;

INSERT INTO user_addresses (
    id, user_id, label, full_address, location, is_default
) VALUES (
    'aa300000-0000-0000-0000-000000000099',
    'a0000000-0000-0000-0000-000000000099',
    'বাসা',
    'বাড়ি ১, রোড ৭, ধানমন্ডি, ঢাকা ১২০৫',
    ST_SetSRID(ST_MakePoint(90.3742, 23.7465), 4326)::geography,
    true
) ON CONFLICT (id) DO NOTHING;

INSERT INTO product_categories (id, merchant_id, name, name_bn, sort_order, is_active) VALUES
('c8000000-0000-0000-0000-000000000091', 'b0000000-0000-0000-0000-000000000099', 'Master Specials', 'মাস্টার স্পেশালস', 1, true),
('c8000000-0000-0000-0000-000000000092', 'b0000000-0000-0000-0000-000000000099', 'Fast Treats', 'ফাস্ট ট্রিটস', 2, true)
ON CONFLICT (id) DO NOTHING;

INSERT INTO products (id, merchant_id, category_id, name, name_bn, description, price, is_available) VALUES
('cd000000-0000-0000-0000-000000000091', 'b0000000-0000-0000-0000-000000000099', 'c8000000-0000-0000-0000-000000000091', 'রয়েল জাফরানি কাচ্চি কম্বো', 'রয়েল জাফরানি কাচ্চি কম্বো', 'বাসমতি দম কাচ্চি, বোরহানি ও স্পেশাল ফিরনি', 45000, true),
('cd000000-0000-0000-0000-000000000092', 'b0000000-0000-0000-0000-000000000099', 'c8000000-0000-0000-0000-000000000092', 'স্পেশাল চিজ বার্গার ও ফ্রাইস', 'স্পেশাল চিজ বার্গার ও ফ্রাইস', 'স্মোকি প্যাটি, ডাবল চিজ ও পেরি পেরি ফ্রাইস', 32000, true)
ON CONFLICT (id) DO NOTHING;

COMMIT;
