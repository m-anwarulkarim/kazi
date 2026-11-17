-- ============================================================================
-- KAZI SuperApp — GROCERY & TURBO MART DEMO SEED DATA
-- Pure UTF-8 Demo Seed for Dhaka (Dhanmondi, Gulshan, Uttara, Mirpur)
-- and Regional Hubs (Domar, Nilphamari Sadar, Rangpur)
-- ============================================================================

-- 1. Cities & Zones
INSERT INTO cities (id, country_id, name, slug, timezone, is_active) VALUES
('c1000000-0000-0000-0000-000000000002', 'c0000000-0000-0000-0000-000000000001', 'Nilphamari', 'nilphamari', 'Asia/Dhaka', true),
('c1000000-0000-0000-0000-000000000003', 'c0000000-0000-0000-0000-000000000001', 'Rangpur', 'rangpur', 'Asia/Dhaka', true)
ON CONFLICT (id) DO UPDATE SET is_active = true;

INSERT INTO zones (id, city_id, name, type, boundary, is_active) VALUES
('c2000000-0000-0000-0000-000000000002', 'c1000000-0000-0000-0000-000000000001', 'Gulshan & Banani', 'area', ST_GeogFromText('POLYGON((90.39 23.77, 90.43 23.77, 90.43 23.81, 90.39 23.81, 90.39 23.77))'), true),
('c2000000-0000-0000-0000-000000000003', 'c1000000-0000-0000-0000-000000000001', 'Uttara', 'area', ST_GeogFromText('POLYGON((90.36 23.85, 90.41 23.85, 90.41 23.90, 90.36 23.90, 90.36 23.85))'), true),
('c2000000-0000-0000-0000-000000000004', 'c1000000-0000-0000-0000-000000000001', 'Mirpur', 'area', ST_GeogFromText('POLYGON((90.34 23.78, 90.38 23.78, 90.38 23.83, 90.34 23.83, 90.34 23.78))'), true),
('c2000000-0000-0000-0000-000000000005', 'c1000000-0000-0000-0000-000000000002', 'Domar Bazar', 'area', ST_GeogFromText('POLYGON((88.81 26.08, 88.86 26.08, 88.86 26.13, 88.81 26.13, 88.81 26.08))'), true),
('c2000000-0000-0000-0000-000000000006', 'c1000000-0000-0000-0000-000000000002', 'Nilphamari Sadar', 'area', ST_GeogFromText('POLYGON((88.82 25.92, 88.87 25.92, 88.87 25.97, 88.82 25.97, 88.82 25.92))'), true),
('c2000000-0000-0000-0000-000000000007', 'c1000000-0000-0000-0000-000000000003', 'Rangpur Central', 'area', ST_GeogFromText('POLYGON((89.24 25.72, 89.31 25.72, 89.31 25.77, 89.24 25.77, 89.24 25.72))'), true)
ON CONFLICT (id) DO UPDATE SET is_active = true;

-- 2. Merchant Categories (Add Pharmacy & Turbo Mart)
INSERT INTO merchant_categories (id, name, name_bn, slug, sort_order, is_active) VALUES
('cc000000-0000-0000-0000-000000000013', 'Pharmacy', 'ফার্মেসি ও ওষুধ', 'pharmacy', 13, true),
('cc000000-0000-0000-0000-000000000014', 'Turbo Mart', 'টার্বো এক্সপ্রেস মার্ট', 'turbo-mart', 14, true),
('cc000000-0000-0000-0000-000000000015', 'Organic & Fresh', 'অর্গানিক ও তাজা পণ্য', 'organic-fresh', 15, true)
ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, name_bn = EXCLUDED.name_bn, slug = EXCLUDED.slug;

-- 3. Merchant Users
INSERT INTO users (id, phone, email, password_hash, full_name, role, status, email_verified, phone_verified) VALUES
('a0000000-0000-0000-0000-000000000021', '+8801720000021', 'shwapno@kazi.local',        crypt('Password@123', gen_salt('bf')), 'Shwapno Dhanmondi Manager',    'merchant', 'active', true, true),
('a0000000-0000-0000-0000-000000000022', '+8801720000022', 'unimart@kazi.local',        crypt('Password@123', gen_salt('bf')), 'Unimart Gulshan Manager',      'merchant', 'active', true, true),
('a0000000-0000-0000-0000-000000000023', '+8801720000023', 'meenabazar@kazi.local',     crypt('Password@123', gen_salt('bf')), 'Meena Bazar Manager',          'merchant', 'active', true, true),
('a0000000-0000-0000-0000-000000000024', '+8801720000024', 'turbopharmacy@kazi.local',  crypt('Password@123', gen_salt('bf')), 'Turbo Pharmacy Manager',       'merchant', 'active', true, true),
('a0000000-0000-0000-0000-000000000025', '+8801720000025', 'shwapnouttara@kazi.local',  crypt('Password@123', gen_salt('bf')), 'Shwapno Uttara Manager',       'merchant', 'active', true, true),
('a0000000-0000-0000-0000-000000000026', '+8801720000026', 'martmirpur@kazi.local',     crypt('Password@123', gen_salt('bf')), 'Turbo Mart Mirpur Manager',    'merchant', 'active', true, true),
('a0000000-0000-0000-0000-000000000027', '+8801720000027', 'martdomar@kazi.local',      crypt('Password@123', gen_salt('bf')), 'Turbo Mart Domar Manager',     'merchant', 'active', true, true),
('a0000000-0000-0000-0000-000000000028', '+8801720000028', 'martnilphamari@kazi.local', crypt('Password@123', gen_salt('bf')), 'Nilphamari Fresh Mart Manager', 'merchant', 'active', true, true),
('a0000000-0000-0000-0000-000000000029', '+8801720000029', 'martrangpur@kazi.local',    crypt('Password@123', gen_salt('bf')), 'Turbo Mart Rangpur Manager',   'merchant', 'active', true, true)
ON CONFLICT (id) DO NOTHING;

-- 4. Merchants (Update existing Turbo Mart + Insert New Grocery/Mart Merchants)
UPDATE merchants SET
  business_name = 'টার্বো এক্সপ্রেস মার্ট (ধানমন্ডি)',
  description = '১০-১৫ মিনিটে সুপারফাস্ট গ্রোসারি ডেলিভারি — তাজা দুধ, ডিম, শাকসবজি ও নিত্যপণ্য',
  cover_image_url = 'https://images.unsplash.com/photo-1578916171728-46686eac8d58?w=800&auto=format&fit=crop&q=80',
  logo_url = 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=200&auto=format&fit=crop&q=80',
  full_address = 'প্লট ৫, সাতমসজিদ রোড, ধানমন্ডি, ঢাকা ১২০৫',
  prep_time_avg = 10,
  rating_avg = 4.8,
  rating_count = 1420
WHERE id = 'b0000000-0000-0000-0000-000000000002';

INSERT INTO merchants (id, user_id, business_name, slug, business_type, description, logo_url, cover_image_url, phone, email, location, full_address, city_id, zone_id, commission_rate, is_verified, is_featured, status, rating_avg, rating_count, prep_time_avg) VALUES
-- Shwapno Dhanmondi
('b0000000-0000-0000-0000-000000000021', 'a0000000-0000-0000-0000-000000000021',
 'স্বপ্ন সুপারশপ (ধানমন্ডি ৮/এ)', 'shwapno-dhanmondi', 'grocery',
 'বাংলাদেশের শীর্ষস্থানীয় সুপারশপ — সেরা মানের মুদি মালামাল, ফ্রেশ ফলমূল ও মাছ-মাংস',
 'https://images.unsplash.com/photo-1583258292688-d0213dc5a3a8?w=200',
 'https://images.unsplash.com/photo-1534723452862-4c874018d66d?w=800',
 '+8801821000021', 'shwapno.dhanmondi@kazi.local',
 ST_SetSRID(ST_MakePoint(90.3752, 23.7485), 4326)::geography,
 'রোড ৮/এ, ধানমন্ডি, ঢাকা ১২০৯',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 12.00, true, true, 'active', 4.7, 2150, 15),

-- Unimart Express Gulshan
('b0000000-0000-0000-0000-000000000022', 'a0000000-0000-0000-0000-000000000022',
 'ইউনিমার্ট এক্সপ্রেস (গুলশান-২)', 'unimart-gulshan', 'grocery',
 'প্রিমিয়াম ও আমদানি করা গ্রোসারি, ফ্রেশ বেকারিজ ও অর্গানিক ফুড আইটেম',
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=200',
 'https://images.unsplash.com/photo-1578916171728-46686eac8d58?w=800',
 '+8801821000022', 'unimart.gulshan@kazi.local',
 ST_SetSRID(ST_MakePoint(90.4125, 23.7925), 4326)::geography,
 'গুলশান সেন্টার পয়েন্ট, রোড ৯০, গুলশান-২, ঢাকা',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000002',
 15.00, true, true, 'active', 4.9, 1890, 20),

-- Meena Bazar Dhanmondi
('b0000000-0000-0000-0000-000000000023', 'a0000000-0000-0000-0000-000000000023',
 'মীনা বাজার (ধানমন্ডি ২৭)', 'meena-bazar-dhanmondi', 'grocery',
 'ফার্ম ফ্রেশ খাদ্যদ্রব্য ও ঘরে তৈরি মশলা ও ডেইরি দ্রব্যাদি দ্রুত ডেলিভারি',
 'https://images.unsplash.com/photo-1583258292688-d0213dc5a3a8?w=200',
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=800',
 '+8801821000023', 'meenabazar.dhanmondi@kazi.local',
 ST_SetSRID(ST_MakePoint(90.3712, 23.7548), 4326)::geography,
 '২৭ পুরাতন (১৬ নতুন), ধানমন্ডি, ঢাকা ১২০৯',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 12.00, true, false, 'active', 4.6, 980, 15),

-- Turbo Pharmacy 24/7 Dhaka
('b0000000-0000-0000-0000-000000000024', 'a0000000-0000-0000-0000-000000000024',
 'টার্বো ফার্মেসি ও হেলথ কেয়ার ২৪/৭', 'turbo-pharmacy-dhaka', 'pharmacy',
 'জরুরি ঔষধ, প্রেসক্রিপশন মেডিসিন, ওটিসি ড্রাগ ও ফার্স্ট এইড সরঞ্জাম মাত্র ১৫ মিনিটে',
 'https://images.unsplash.com/photo-1586015555751-63bb77f4322a?w=200',
 'https://images.unsplash.com/photo-1587854692152-cbe660dbde88?w=800',
 '+8801821000024', 'pharmacy.dhaka@kazi.local',
 ST_SetSRID(ST_MakePoint(90.3730, 23.7495), 4326)::geography,
 'রোড ৪, ধানমন্ডি, ঢাকা',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 10.00, true, true, 'active', 4.9, 1340, 12),

-- Shwapno Uttara
('b0000000-0000-0000-0000-000000000025', 'a0000000-0000-0000-0000-000000000025',
 'স্বপ্ন সুপারশপ (উত্তরা সেক্টর ৭)', 'shwapno-uttara', 'grocery',
 'উত্তরাবাসীর বিশ্বস্ত গ্রোসারি হাব — টাটকা সবজি, ডেইরি ও নিত্যপণ্য এক্সপ্রেস ডেলিভারি',
 'https://images.unsplash.com/photo-1583258292688-d0213dc5a3a8?w=200',
 'https://images.unsplash.com/photo-1534723452862-4c874018d66d?w=800',
 '+8801821000025', 'shwapno.uttara@kazi.local',
 ST_SetSRID(ST_MakePoint(90.3840, 23.8715), 4326)::geography,
 'রবীন্দ্র সরণি, সেক্টর ৭, উত্তরা, ঢাকা ১২৩০',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000003',
 12.00, true, true, 'active', 4.7, 1620, 15),

-- Turbo Mart Mirpur
('b0000000-0000-0000-0000-000000000026', 'a0000000-0000-0000-0000-000000000026',
 'টার্বো এক্সপ্রেস মার্ট (মিরপুর ১০)', 'turbo-mart-mirpur', 'grocery',
 '১০ মিনিটের মধ্যে দ্রুততম ডেলিভারি — ডিম, দুধ, স্ন্যাক্স, বেভারেজ ও মুদি সামগ্রী',
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=200',
 'https://images.unsplash.com/photo-1578916171728-46686eac8d58?w=800',
 '+8801821000026', 'mart.mirpur@kazi.local',
 ST_SetSRID(ST_MakePoint(90.3680, 23.8070), 4326)::geography,
 'মিরপুর ১০ গোলচত্বর সংলগ্ন, ঢাকা ১২১৬',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000004',
 12.00, true, true, 'active', 4.8, 1180, 10),

-- Turbo Mart Domar (Nilphamari)
('b0000000-0000-0000-0000-000000000027', 'a0000000-0000-0000-0000-000000000027',
 'টার্বো মার্ট এক্সপ্রেস (ডোমার বাজার, নীলফামারী)', 'turbo-mart-domar', 'grocery',
 'ডোমার উপজেলার প্রথম ডিজিটাল সুপারমার্ট — খাঁটি ঘি, তাজা শাকসবজি, ডিম ও নিত্যপ্রয়োজনীয় মালামাল',
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=200',
 'https://images.unsplash.com/photo-1578916171728-46686eac8d58?w=800',
 '+8801821000027', 'mart.domar@kazi.local',
 ST_SetSRID(ST_MakePoint(88.8354, 26.1044), 4326)::geography,
 'স্টেশন রোড, ডোমার বাজার, নীলফামারী',
 'c1000000-0000-0000-0000-000000000002', 'c2000000-0000-0000-0000-000000000005',
 10.00, true, true, 'active', 4.9, 740, 10),

-- Nilphamari Fresh Mart
('b0000000-0000-0000-0000-000000000028', 'a0000000-0000-0000-0000-000000000028',
 'নীলফামারী গ্রোসারি ও তাজা এগ্রো মার্ট', 'nilphamari-fresh-mart', 'grocery',
 'লোকাল ফ্রেশ ফার্মের দুধ, ডিম, তাজা শাকসবজি ও ব্র্যান্ডেড গ্রোসারি পণ্য',
 'https://images.unsplash.com/photo-1583258292688-d0213dc5a3a8?w=200',
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=800',
 '+8801821000028', 'agro.nilphamari@kazi.local',
 ST_SetSRID(ST_MakePoint(88.8436, 25.9416), 4326)::geography,
 'চৌরাস্তা মোড়, নীলফামারী সদর',
 'c1000000-0000-0000-0000-000000000002', 'c2000000-0000-0000-0000-000000000006',
 10.00, true, true, 'active', 4.8, 860, 15),

-- Turbo Mart Rangpur
('b0000000-0000-0000-0000-000000000029', 'a0000000-0000-0000-0000-000000000029',
 'টার্বো মার্ট (রংপুর সেন্ট্রাল)', 'turbo-mart-rangpur', 'grocery',
 'রংপুর শহরের দ্রুততম এক্সপ্রেস ডেলিভারি মার্ট — গ্রোসারি, ফ্রেশ ফ্রুটস ও ডেইলি এসেনশিয়ালস',
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=200',
 'https://images.unsplash.com/photo-1578916171728-46686eac8d58?w=800',
 '+8801821000029', 'mart.rangpur@kazi.local',
 ST_SetSRID(ST_MakePoint(89.2752, 25.7439), 4326)::geography,
 'জাহাজ কোম্পানি মোড়, রংপুর সেন্ট্রাল',
 'c1000000-0000-0000-0000-000000000003', 'c2000000-0000-0000-0000-000000000007',
 10.00, true, true, 'active', 4.9, 1250, 12)
ON CONFLICT (id) DO UPDATE SET
  business_name = EXCLUDED.business_name,
  description = EXCLUDED.description,
  cover_image_url = EXCLUDED.cover_image_url,
  logo_url = EXCLUDED.logo_url,
  full_address = EXCLUDED.full_address,
  prep_time_avg = EXCLUDED.prep_time_avg,
  rating_avg = EXCLUDED.rating_avg,
  rating_count = EXCLUDED.rating_count,
  status = 'active';

-- 5. Merchant Category Mapping
INSERT INTO merchant_category_map (merchant_id, category_id) VALUES
('b0000000-0000-0000-0000-000000000021', 'cc000000-0000-0000-0000-000000000012'), -- Shwapno → Grocery
('b0000000-0000-0000-0000-000000000021', 'cc000000-0000-0000-0000-000000000014'), -- Shwapno → Turbo Mart
('b0000000-0000-0000-0000-000000000022', 'cc000000-0000-0000-0000-000000000012'), -- Unimart → Grocery
('b0000000-0000-0000-0000-000000000022', 'cc000000-0000-0000-0000-000000000015'), -- Unimart → Organic & Fresh
('b0000000-0000-0000-0000-000000000023', 'cc000000-0000-0000-0000-000000000012'), -- Meena Bazar → Grocery
('b0000000-0000-0000-0000-000000000024', 'cc000000-0000-0000-0000-000000000013'), -- Pharmacy → Pharmacy
('b0000000-0000-0000-0000-000000000024', 'cc000000-0000-0000-0000-000000000014'), -- Pharmacy → Turbo Mart
('b0000000-0000-0000-0000-000000000025', 'cc000000-0000-0000-0000-000000000012'), -- Shwapno Uttara → Grocery
('b0000000-0000-0000-0000-000000000026', 'cc000000-0000-0000-0000-000000000012'), -- Turbo Mart Mirpur → Grocery
('b0000000-0000-0000-0000-000000000026', 'cc000000-0000-0000-0000-000000000014'), -- Turbo Mart Mirpur → Turbo Mart
('b0000000-0000-0000-0000-000000000027', 'cc000000-0000-0000-0000-000000000012'), -- Domar Mart → Grocery
('b0000000-0000-0000-0000-000000000027', 'cc000000-0000-0000-0000-000000000014'), -- Domar Mart → Turbo Mart
('b0000000-0000-0000-0000-000000000028', 'cc000000-0000-0000-0000-000000000012'), -- Nilphamari Fresh Mart → Grocery
('b0000000-0000-0000-0000-000000000028', 'cc000000-0000-0000-0000-000000000015'), -- Nilphamari Fresh Mart → Organic & Fresh
('b0000000-0000-0000-0000-000000000029', 'cc000000-0000-0000-0000-000000000012'), -- Rangpur Mart → Grocery
('b0000000-0000-0000-0000-000000000029', 'cc000000-0000-0000-0000-000000000014')  -- Rangpur Mart → Turbo Mart
ON CONFLICT DO NOTHING;

-- 6. Product Categories for Stores
INSERT INTO product_categories (id, merchant_id, name, name_bn, sort_order, is_active) VALUES
-- Turbo Mart Dhanmondi categories
('d0000000-0000-0000-0000-000000000031', 'b0000000-0000-0000-0000-000000000002', 'Dairy & Eggs', 'ডেইরি ও ডিম', 1, true),
('d0000000-0000-0000-0000-000000000032', 'b0000000-0000-0000-0000-000000000002', 'Fresh Produce', 'তাজা শাকসবজি ও ফল', 2, true),
('d0000000-0000-0000-0000-000000000033', 'b0000000-0000-0000-0000-000000000002', 'Oil & Essentials', 'তেল, চাল ও মসলা', 3, true),
('d0000000-0000-0000-0000-000000000034', 'b0000000-0000-0000-0000-000000000002', 'Snacks & Drinks', 'স্ন্যাক্স ও বেভারেজ', 4, true),
('d0000000-0000-0000-0000-000000000035', 'b0000000-0000-0000-0000-000000000002', 'Personal Care', 'পার্সোনাল কেয়ার', 5, true),

-- Shwapno Dhanmondi categories
('d0000000-0000-0000-0000-000000000041', 'b0000000-0000-0000-0000-000000000021', 'Dairy & Breakfast', 'ডেইরি ও ব্রেকফাস্ট', 1, true),
('d0000000-0000-0000-0000-000000000042', 'b0000000-0000-0000-0000-000000000021', 'Rice, Dal & Oil', 'চাল, ডাল ও তেল', 2, true),
('d0000000-0000-0000-0000-000000000043', 'b0000000-0000-0000-0000-000000000021', 'Fresh Vegetables', 'তাজা শাকসবজি', 3, true),
('d0000000-0000-0000-0000-000000000044', 'b0000000-0000-0000-0000-000000000021', 'Chocolates & Biscuits', 'বিস্কুট ও কনফেকশনারি', 4, true),

-- Unimart Gulshan categories
('d0000000-0000-0000-0000-000000000051', 'b0000000-0000-0000-0000-000000000022', 'Imported & Gourmet', 'আমদানি করা খাবার', 1, true),
('d0000000-0000-0000-0000-000000000052', 'b0000000-0000-0000-0000-000000000022', 'Fresh Fruits', 'তাজা বিদেশি ফল', 2, true),
('d0000000-0000-0000-0000-000000000053', 'b0000000-0000-0000-0000-000000000022', 'Beverages & Coffee', 'কফি ও জুস', 3, true),

-- Meena Bazar categories
('d0000000-0000-0000-0000-000000000061', 'b0000000-0000-0000-0000-000000000023', 'Fresh Farm Dairy', 'ফার্ম ফ্রেশ ডেইরি', 1, true),
('d0000000-0000-0000-0000-000000000062', 'b0000000-0000-0000-0000-000000000023', 'Organic Spices', 'খাঁটি দেশি মসলা', 2, true),

-- Turbo Pharmacy categories
('d0000000-0000-0000-0000-000000000071', 'b0000000-0000-0000-0000-000000000024', 'OTC Medicine', 'ওটিসি ওষুধ ও ট্যাবলেট', 1, true),
('d0000000-0000-0000-0000-000000000072', 'b0000000-0000-0000-0000-000000000024', 'First Aid & Healthcare', 'ফার্স্ট এইড ও সুরক্ষা', 2, true),

-- Shwapno Uttara categories
('d0000000-0000-0000-0000-000000000081', 'b0000000-0000-0000-0000-000000000025', 'Daily Groceries', 'নিত্যপ্রয়োজনীয় গ্রোসারি', 1, true),
('d0000000-0000-0000-0000-000000000082', 'b0000000-0000-0000-0000-000000000025', 'Pantry & Spices', 'মসলা ও রান্নার সামগ্রী', 2, true),

-- Turbo Mart Mirpur categories
('d0000000-0000-0000-0000-000000000091', 'b0000000-0000-0000-0000-000000000026', 'Express Grocery', '১০ মিনিটের গ্রোসারি', 1, true),
('d0000000-0000-0000-0000-000000000092', 'b0000000-0000-0000-0000-000000000026', 'Snacks & Cold Drinks', 'স্ন্যাক্স ও কোমল পানীয়', 2, true),

-- Turbo Mart Domar (Nilphamari) categories
('d0000000-0000-0000-0000-000000000101', 'b0000000-0000-0000-0000-000000000027', 'Fresh Farm Products', 'খামারের খাঁটি পণ্য ও দুধ', 1, true),
('d0000000-0000-0000-0000-000000000102', 'b0000000-0000-0000-0000-000000000027', 'Daily Essentials', 'নিত্যপ্রয়োজনীয় মুদি সদাই', 2, true),

-- Nilphamari Fresh Mart categories
('d0000000-0000-0000-0000-000000000111', 'b0000000-0000-0000-0000-000000000028', 'Local Organic Ghee & Milk', 'খাঁটি ঘি, মাখন ও দুধ', 1, true),
('d0000000-0000-0000-0000-000000000112', 'b0000000-0000-0000-0000-000000000028', 'Fresh Green Vegetables', 'তাজা সবুজ শাকসবজি', 2, true),

-- Turbo Mart Rangpur categories
('d0000000-0000-0000-0000-000000000121', 'b0000000-0000-0000-0000-000000000029', 'Express Supermarket', 'এক্সপ্রেস গ্রোসারি মার্ট', 1, true),
('d0000000-0000-0000-0000-000000000122', 'b0000000-0000-0000-0000-000000000029', 'Juices & Beverages', 'জুস ও পানীয়', 2, true)
ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, name_bn = EXCLUDED.name_bn;

-- 7. Rich Grocery Products (All prices in Poisha: 9500 = ৳95)
INSERT INTO products (id, merchant_id, category_id, name, name_bn, description, price, compare_at_price, image_urls, unit, is_available, is_featured, status) VALUES
-- ── Turbo Mart Dhanmondi (15 items)
('e0000000-0000-0000-0000-000000000101', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000031',
 'Aarong Dairy Pure Milk 1L', 'আড়ং ডেইরি পাস্তুরিত তরল দুধ (১ লিটার)', '১০০% খাঁটি ও পুষ্টিকর তরল গরুর দুধ', 9500, 10000,
 ARRAY['https://images.unsplash.com/photo-1550583724-b2692b85b150?w=800'], '১ লিটার', true, true, 'active'),

('e0000000-0000-0000-0000-000000000102', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000031',
 'Fresh Farm Brown Eggs (12 pcs)', 'ফার্মের ফ্রেশ লাল ডিম (১ ডজন)', 'তাজা পুষ্টিকর প্রোটিন সমৃদ্ধ ডিম', 15500, 16500,
 ARRAY['https://images.unsplash.com/photo-1582722872445-44dc5f7e3c8f?w=800'], '১২ পিস', true, true, 'active'),

('e0000000-0000-0000-0000-000000000103', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000031',
 'Aarong Salted Butter 200g', 'আড়ং ডেইরি সল্টেড বাটার (২০০ গ্রাম)', 'ক্রিমি ও সুস্বাদু খাঁটি মাখন', 26000, 28000,
 ARRAY['https://images.unsplash.com/photo-1589985270826-4b7bb135bc9d?w=800'], '২০০ গ্রাম', true, false, 'active'),

('e0000000-0000-0000-0000-000000000104', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000032',
 'Fresh Red Tomatoes 1kg', 'তাজা লাল পাকা টমেটো (১ কেজি)', 'ক্ষেতের ফ্রেশ ও কীটনাশকমুক্ত টমেটো', 8000, 9000,
 ARRAY['https://images.unsplash.com/photo-1546470427-e26264be0b0d?w=800'], '১ কেজি', true, true, 'active'),

('e0000000-0000-0000-0000-000000000105', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000032',
 'Deshi Premium Potatoes 2kg', 'তাজা দেশি গোল আলু (২ কেজি)', 'প্রতিদিনের রান্নার প্রধান আলু', 7000, 8000,
 ARRAY['https://images.unsplash.com/photo-1518977676601-b53f82165d56?w=800'], '২ কেজি', true, false, 'active'),

('e0000000-0000-0000-0000-000000000106', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000032',
 'Fresh Green Cucumbers 1kg', 'তাজা শসা (১ কেজি)', 'সালাদের জন্য খাস্তা ও রসালো শসা', 6000, 7000,
 ARRAY['https://images.unsplash.com/photo-1604977042946-1eecc30f269e?w=800'], '১ কেজি', true, false, 'active'),

('e0000000-0000-0000-0000-000000000107', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000033',
 'Rupchanda Fortified Soybean Oil 5L', 'রূপচাঁদা ফর্টিফাইড সয়াবিন তেল (৫ লিটার)', 'ভিটামিন এ সমৃদ্ধ খাঁটি ভোজ্যতেল', 88000, 92000,
 ARRAY['https://images.unsplash.com/photo-1474979266404-7eaacbcd87c5?w=800'], '৫ লিটার', true, true, 'active'),

('e0000000-0000-0000-0000-000000000108', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000033',
 'Chashi Aromatic Chinigura Rice 1kg', 'চাষী সুগন্ধি চিনিগুঁড়া চাল (১ কেজি)', 'পোলাও, বিরিয়ানি ও পায়েসের প্রিমিয়াম চাল', 16000, 17500,
 ARRAY['https://images.unsplash.com/photo-1586201375761-83865001e31c?w=800'], '১ কেজি', true, true, 'active'),

('e0000000-0000-0000-0000-000000000109', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000033',
 'Pran Premium Red Lentils (Mosur Dal) 1kg', 'প্রাণ প্রিমিয়াম দেশি মসুর ডাল (১ কেজি)', 'পরিষ্কার ও দানাদার মসুর ডাল', 14000, 15000,
 ARRAY['https://images.unsplash.com/photo-1585994192701-f1a505c817ea?w=800'], '১ কেজি', true, false, 'active'),

('e0000000-0000-0000-0000-000000000110', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000034',
 'Pran Frooto Mango Juice 1L', 'প্রাণ ফ্রুটো ম্যাংগো জুস (১ লিটার)', 'তাজা সুস্বাদু আমের আসল স্বাদ', 8000, 8500,
 ARRAY['https://images.unsplash.com/photo-1546173159-315724a31696?w=800'], '১ লিটার', true, false, 'active'),

('e0000000-0000-0000-0000-000000000111', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000034',
 'Coca-Cola Original 1.25L', 'কোকা-কোলা অরিজিনাল (১.২৫ লিটার)', 'ঠান্ডা ও রিফ্রেশিং কার্বনেটেড বেভারেজ', 8500, 9000,
 ARRAY['https://images.unsplash.com/photo-1622483767028-3f66f32aef97?w=800'], '১.২৫ লিটার', true, false, 'active'),

('e0000000-0000-0000-0000-000000000112', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000034',
 'Oreo Chocolate Sandwich Cookies 120g', 'ওরিও চকলেট ক্রিম স্যান্ডউইচ বিস্কুট', 'সুস্বাদু চকোলেট ও ভ্যানিলা ক্রিমের পারফেক্ট মেলবন্ধন', 5000, 5500,
 ARRAY['https://images.unsplash.com/photo-1558961363-fa8fdf82db35?w=800'], '১২০ গ্রাম', true, false, 'active'),

('e0000000-0000-0000-0000-000000000113', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000035',
 'Savlon Antiseptic Liquid 500ml', 'স্যাভলন অ্যান্টিসেপটিক লিকুইড (৫০০ মিলি)', 'জীবাণুমুক্ত স্বাস্থ্য ও প্রাথমিক সুরক্ষায় পরীক্ষিত', 22000, 24000,
 ARRAY['https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?w=800'], '৫০০ মিলি', true, true, 'active'),

('e0000000-0000-0000-0000-000000000114', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000035',
 'Dove Beauty Moisture Bar 100g', 'ডোভ বিউটি ময়েশ্চারাইজিং সাবান (১০০ গ্রাম)', 'কোমল ও মসৃণ ত্বকের জন্য ১/৪ ময়েশ্চারাইজার সমৃদ্ধ', 11000, 12000,
 ARRAY['https://images.unsplash.com/photo-1607602132700-068258431c6c?w=800'], '১০০ গ্রাম', true, false, 'active'),

('e0000000-0000-0000-0000-000000000115', 'b0000000-0000-0000-0000-000000000002', 'd0000000-0000-0000-0000-000000000035',
 'Colgate Total 12 Toothpaste 140g', 'কোলগেট টোটাল টুথপেস্ট (১৪০ গ্রাম)', 'দাঁত ও মাড়ির ১২ ঘণ্টার সার্বিক সুরক্ষা', 18000, 19500,
 ARRAY['https://images.unsplash.com/photo-1559591937-e62fb3d85501?w=800'], '১৪০ গ্রাম', true, false, 'active'),

-- ── Shwapno Dhanmondi (10 items)
('e0000000-0000-0000-0000-000000000121', 'b0000000-0000-0000-0000-000000000021', 'd0000000-0000-0000-0000-000000000041',
 'Milk Vita Pasteurized Milk 1L', 'মিল্ক ভিটা পাস্তুরিত তরল দুধ (১ লিটার)', 'জাতীয় সমবায়ের খাঁটি তরল দুধ', 9000, 9500,
 ARRAY['https://images.unsplash.com/photo-1550583724-b2692b85b150?w=800'], '১ লিটার', true, true, 'active'),

('e0000000-0000-0000-0000-000000000122', 'b0000000-0000-0000-0000-000000000021', 'd0000000-0000-0000-0000-000000000041',
 'Kazi Farms Organic Eggs (12 pcs)', 'কাজী ফার্মস অর্গানিক ডিম (১২ পিস)', 'অ্যান্টিবায়োটিক মুক্ত প্রাকৃতিক খামারের ডিম', 17000, 18500,
 ARRAY['https://images.unsplash.com/photo-1582722872445-44dc5f7e3c8f?w=800'], '১২ পিস', true, true, 'active'),

('e0000000-0000-0000-0000-000000000123', 'b0000000-0000-0000-0000-000000000021', 'd0000000-0000-0000-0000-000000000042',
 'Teer Pure Mustard Oil 1L', 'তীর পিওর মাস্টার্ড ওয়েল / সরিষার তেল (১ লিটার)', 'গাঢ় ঝাঁঝালো খাঁটি ঘানির সরিষার তেল', 34000, 36000,
 ARRAY['https://images.unsplash.com/photo-1474979266404-7eaacbcd87c5?w=800'], '১ লিটার', true, true, 'active'),

('e0000000-0000-0000-0000-000000000124', 'b0000000-0000-0000-0000-000000000021', 'd0000000-0000-0000-0000-000000000042',
 'Nazirshail Premium Rice 5kg', 'নাজিরশাইল প্রিমিয়াম চাল (৫ কেজি)', 'চিকন, ঝরঝরে ও সুস্বাদু ভাতের সেরা চাল', 42000, 45000,
 ARRAY['https://images.unsplash.com/photo-1586201375761-83865001e31c?w=800'], '৫ কেজি', true, false, 'active'),

('e0000000-0000-0000-0000-000000000125', 'b0000000-0000-0000-0000-000000000021', 'd0000000-0000-0000-0000-000000000042',
 'ACI Pure Vacuum Salt 1kg', 'এসিআই পিওর ভ্যাকুয়াম লবণ (১ কেজি)', '১০০% বিশুদ্ধ আয়োডিনযুক্ত লবণ', 4000, 4200,
 ARRAY['https://images.unsplash.com/photo-1585994192701-f1a505c817ea?w=800'], '১ কেজি', true, false, 'active'),

('e0000000-0000-0000-0000-000000000126', 'b0000000-0000-0000-0000-000000000021', 'd0000000-0000-0000-0000-000000000043',
 'Fresh Red Onions (Deshi Peyaj) 1kg', 'তাজা দেশি পেঁয়াজ (১ কেজি)', 'তাজা লাল ঝাঁঝালো দেশি পেঁয়াজ', 8000, 9000,
 ARRAY['https://images.unsplash.com/photo-1580201092675-a0a6a6cafbb1?w=800'], '১ কেজি', true, true, 'active'),

('e0000000-0000-0000-0000-000000000127', 'b0000000-0000-0000-0000-000000000021', 'd0000000-0000-0000-0000-000000000043',
 'Deshi Green Chillies 250g', 'দেশি কাঁচা মরিচ (২৫০ গ্রাম)', 'তাজা ও তীব্র ঝাঁঝালো কাঁচা মরিচ', 3500, 4000,
 ARRAY['https://images.unsplash.com/photo-1588252303782-cb80119abd6d?w=800'], '২৫০ গ্রাম', true, false, 'active'),

('e0000000-0000-0000-0000-000000000128', 'b0000000-0000-0000-0000-000000000021', 'd0000000-0000-0000-0000-000000000044',
 'Lexus Vegetable Crackers 350g', 'লেক্সাস ভেজিটেবল ক্র্যাকার্স বিস্কুট', 'মুচমুচে ও স্বাস্থ্যকর সুস্বাদু বিস্কুট', 11000, 12000,
 ARRAY['https://images.unsplash.com/photo-1558961363-fa8fdf82db35?w=800'], '৩৫০ গ্রাম', true, false, 'active'),

('e0000000-0000-0000-0000-000000000129', 'b0000000-0000-0000-0000-000000000021', 'd0000000-0000-0000-0000-000000000044',
 'Ispahani Mirzapore Tea Bag (50 bags)', 'ইস্পাহানি মির্জাপুর টি ব্যাগ (৫০ টি ব্যাগ)', 'সেরা বাগানের তাজা ব্লেন্ড চা পাতা', 16000, 17500,
 ARRAY['https://images.unsplash.com/photo-1556679343-c7306c1976bc?w=800'], '১ প্যাক', true, false, 'active'),

('e0000000-0000-0000-0000-000000000130', 'b0000000-0000-0000-0000-000000000021', 'd0000000-0000-0000-0000-000000000044',
 'Nescafe Classic Instant Coffee Jar 100g', 'নেসক্যাফে ক্লাসিক কফি জার (১০০ গ্রাম)', '১০০% পিওর ইনস্ট্যান্ট অ্যারোমা কফি', 45000, 48000,
 ARRAY['https://images.unsplash.com/photo-1514432324607-a09d9b4aefdd?w=800'], '১০০ গ্রাম', true, true, 'active'),

-- ── Turbo Pharmacy 24/7 (8 items)
('e0000000-0000-0000-0000-000000000141', 'b0000000-0000-0000-0000-000000000024', 'd0000000-0000-0000-0000-000000000071',
 'Napa Extra 500mg/65mg (1 strip / 10 pcs)', 'নাপা এক্সট্রা প্যারাসিটামল (১০ ট্যাবলেট)', 'জ্বর ও ব্যথানাশক তাৎক্ষণিক উপশম', 2500, 3000,
 ARRAY['https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?w=800'], '১০ পিস', true, true, 'active'),

('e0000000-0000-0000-0000-000000000142', 'b0000000-0000-0000-0000-000000000024', 'd0000000-0000-0000-0000-000000000071',
 'Antacid Plus Suspension 200ml', 'অ্যান্টাসিড প্লাস সাসপেনশন (২০০ মিলি)', 'গ্যাস্ট্রিক, বুকজ্বালা ও অ্যাসিডিটির দ্রুত সমাধান', 8500, 9500,
 ARRAY['https://images.unsplash.com/photo-1587854692152-cbe660dbde88?w=800'], '২০০ মিলি', true, true, 'active'),

('e0000000-0000-0000-0000-000000000143', 'b0000000-0000-0000-0000-000000000024', 'd0000000-0000-0000-0000-000000000071',
 'SMC ORSaline-N (5 Sachets)', 'এসএমসি ওরস্যালাইন-এন (৫ স্যাচেট)', 'পানিশূন্যতা দূরীকরণে পরীক্ষিত ওরাল স্যালাইন', 3000, 3500,
 ARRAY['https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?w=800'], '৫ প্যাক', true, false, 'active'),

('e0000000-0000-0000-0000-000000000144', 'b0000000-0000-0000-0000-000000000024', 'd0000000-0000-0000-0000-000000000072',
 'Dettol Instant Hand Sanitizer 50ml', 'ডেটোল ইনস্ট্যান্ট হ্যান্ড স্যানিটাইজার (৫০ মিলি)', 'জীবাণু প্রতিরোধে অ্যালকোহল বেসড জেল', 8000, 9000,
 ARRAY['https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?w=800'], '৫০ মিলি', true, false, 'active'),

('e0000000-0000-0000-0000-000000000145', 'b0000000-0000-0000-0000-000000000024', 'd0000000-0000-0000-0000-000000000072',
 'Band-Aid Adhesive Strips (20 pcs)', 'ব্যান্ড-এইড ফার্স্ট এইড ওয়াটারপ্রুফ স্ট্রিপস', 'কাটাছেঁড়ায় জীবাণুমুক্ত দ্রুত সুরক্ষা ব্যান্ডেজ', 12000, 14000,
 ARRAY['https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?w=800'], '২০ পিস', true, false, 'active'),

-- ── Turbo Mart Domar (Nilphamari) (8 items)
('e0000000-0000-0000-0000-000000000151', 'b0000000-0000-0000-0000-000000000027', 'd0000000-0000-0000-0000-000000000101',
 'Domar Deshi Cow Milk 1L', 'ডোমার খামারের খাঁটি গরুর তরল দুধ (১ লিটার)', 'প্রতিদিন সকালে সরাসরি খামার থেকে সংগৃহীত খাঁটি দুধ', 8000, 8500,
 ARRAY['https://images.unsplash.com/photo-1550583724-b2692b85b150?w=800'], '১ লিটার', true, true, 'active'),

('e0000000-0000-0000-0000-000000000152', 'b0000000-0000-0000-0000-000000000027', 'd0000000-0000-0000-0000-000000000101',
 'Deshi Free-Range Eggs (12 pcs)', 'ডোমার দেশি হাঁসের ও মুরগির ডিম (১২ পিস)', 'গ্রামের মুক্ত খামারের সুস্বাদু ডিম', 16000, 17500,
 ARRAY['https://images.unsplash.com/photo-1582722872445-44dc5f7e3c8f?w=800'], '১২ পিস', true, true, 'active'),

('e0000000-0000-0000-0000-000000000153', 'b0000000-0000-0000-0000-000000000027', 'd0000000-0000-0000-0000-000000000101',
 'Pure North Bengal Deshi Ghee 500g', 'উত্তরবঙ্গের খাঁটি গাওয়া ঘি (৫০০ গ্রাম)', 'ঘানির খাঁটি সুগন্ধযুক্ত প্রিমিয়াম গাওয়া ঘি', 65000, 70000,
 ARRAY['https://images.unsplash.com/photo-1589985270826-4b7bb135bc9d?w=800'], '৫০০ গ্রাম', true, true, 'active'),

('e0000000-0000-0000-0000-000000000154', 'b0000000-0000-0000-0000-000000000027', 'd0000000-0000-0000-0000-000000000102',
 'Miniket Premium Rice 5kg', 'মিনিকেট স্পেশাল চাল (৫ কেজি)', 'নরম, সুস্বাদু ও ঝরঝরে মিনিকেট চাল', 38000, 41000,
 ARRAY['https://images.unsplash.com/photo-1586201375761-83865001e31c?w=800'], '৫ কেজি', true, false, 'active'),

('e0000000-0000-0000-0000-000000000155', 'b0000000-0000-0000-0000-000000000027', 'd0000000-0000-0000-0000-000000000102',
 'Fresh Winter Cabbage & Cauliflower', 'ক্ষেতের তাজা বাঁধাকপি ও ফুলকপি', 'ডোমারের স্থানীয় কৃষকের সদ্য তোলা শাকসবজি', 5000, 6000,
 ARRAY['https://images.unsplash.com/photo-1546470427-e26264be0b0d?w=800'], '১ পিস', true, true, 'active'),

-- ── Nilphamari Fresh Mart (5 items)
('e0000000-0000-0000-0000-000000000161', 'b0000000-0000-0000-0000-000000000028', 'd0000000-0000-0000-0000-000000000111',
 'Nilphamari Organic Mustard Oil 1L', 'নীলফামারী খাঁটি কাঠের ঘানির সরিষার তেল (১ লিটার)', 'প্রাকৃতিক ঝাঁঝ ও কাঠের ঘানিতে ভাঙা খাঁটি সরিষার তেল', 32000, 35000,
 ARRAY['https://images.unsplash.com/photo-1474979266404-7eaacbcd87c5?w=800'], '১ লিটার', true, true, 'active'),

('e0000000-0000-0000-0000-000000000162', 'b0000000-0000-0000-0000-000000000028', 'd0000000-0000-0000-0000-000000000011',
 'Farm Fresh Green Vegetables Basket', 'তাজা সবুজ শাক ও সবজি বাস্কেট (৩ কেজি)', 'পালং শাক, লাউ, শিম, মুলা ও গাজরের কম্বো', 14000, 16000,
 ARRAY['https://images.unsplash.com/photo-1546470427-e26264be0b0d?w=800'], '১ বাস্কেট', true, true, 'active'),

-- ── Turbo Mart Rangpur (5 items)
('e0000000-0000-0000-0000-000000000171', 'b0000000-0000-0000-0000-000000000029', 'd0000000-0000-0000-0000-000000000121',
 'Aarong Pasteurised Milk 1L', 'আড়ং পাস্তুরিত দুধ (১ লিটার)', 'খাঁটি ও পুষ্টিকর তরল গরুর দুধ', 9500, 10000,
 ARRAY['https://images.unsplash.com/photo-1550583724-b2692b85b150?w=800'], '১ লিটার', true, true, 'active'),

('e0000000-0000-0000-0000-000000000172', 'b0000000-0000-0000-0000-000000000029', 'd0000000-0000-0000-0000-000000000121',
 'Fresh Red Eggs (12 pcs)', 'ফার্মের তাজা লাল ডিম (১২ পিস)', 'উচ্চ প্রোটিন সমৃদ্ধ তাজা ডিম', 15500, 16500,
 ARRAY['https://images.unsplash.com/photo-1582722872445-44dc5f7e3c8f?w=800'], '১২ পিস', true, true, 'active'),

('e0000000-0000-0000-0000-000000000173', 'b0000000-0000-0000-0000-000000000029', 'd0000000-0000-0000-0000-000000000122',
 'Fresh Mango & Orange Juice Blend 1L', 'ম্যাঙ্গো ও অরেঞ্জ ফ্রুট জুস (১ লিটার)', 'তাজা ফলের স্বাস্থ্যকর রিফ্রেশিং জুস', 9000, 10000,
 ARRAY['https://images.unsplash.com/photo-1546173159-315724a31696?w=800'], '১ লিটার', true, false, 'active')
ON CONFLICT (id) DO UPDATE SET
  name = EXCLUDED.name,
  name_bn = EXCLUDED.name_bn,
  description = EXCLUDED.description,
  price = EXCLUDED.price,
  compare_at_price = EXCLUDED.compare_at_price,
  image_urls = EXCLUDED.image_urls,
  unit = EXCLUDED.unit,
  is_available = true,
  status = 'active';

-- 8. Fix Mojibake on existing restaurants & products
UPDATE merchants SET full_address = 'বাড়ি ১, রোড ৭, ধানমন্ডি, ঢাকা ১২০৫' WHERE id = 'b0000000-0000-0000-0000-000000000099';

UPDATE products SET name_bn = 'বিফ তেহারি', description = 'Spicy beef tehari with aromatic rice' WHERE id = 'e0000000-0000-0000-0000-000000000007';
UPDATE products SET name_bn = 'চিকেন রেশমি কাবাব (৪ পিস)', description = 'Soft and creamy chicken reshmi kebab' WHERE id = 'e0000000-0000-0000-0000-000000000008';
UPDATE products SET name_bn = 'আলু (২ কেজি)', description = 'Fresh desi potatoes' WHERE id = 'e0000000-0000-0000-0000-000000000009';
UPDATE products SET name_bn = 'প্রাণ ম্যাংগো জুস (১ লিটার)', description = 'Pran mango juice tetrapack' WHERE id = 'e0000000-0000-0000-0000-000000000010';
UPDATE products SET name_bn = 'মার্গারিটা পিৎজা', description = 'Classic mozzarella and basil' WHERE id = 'e0000000-0000-0000-0000-000000000011';
UPDATE products SET name_bn = 'পেপারনি পিৎজা', description = 'Loaded with premium pepperoni' WHERE id = 'e0000000-0000-0000-0000-000000000012';
UPDATE products SET name_bn = 'বিবিকিউ চিকেন সুপ্রিম', description = 'BBQ chicken with bell peppers and olives' WHERE id = 'e0000000-0000-0000-0000-000000000013';
UPDATE products SET name_bn = 'গার্লিক ব্রেড', description = 'Cheesy garlic bread sticks' WHERE id = 'e0000000-0000-0000-0000-000000000014';
UPDATE products SET name_bn = 'চিকেন উইংস', description = 'Spicy buffalo wings with ranch dip' WHERE id = 'e0000000-0000-0000-0000-000000000015';
UPDATE products SET name_bn = 'চাউমিন', description = 'Stir-fried egg noodles with vegetables and chicken' WHERE id = 'e0000000-0000-0000-0000-000000000016';
UPDATE products SET name_bn = 'প্যাড থাই নুডলস', description = 'Thai-style stir-fried rice noodles with shrimp' WHERE id = 'e0000000-0000-0000-0000-000000000017';
UPDATE products SET name_bn = 'চিকেন ফ্রাইড রাইস', description = 'Wok-tossed rice with chicken and egg' WHERE id = 'e0000000-0000-0000-0000-000000000018';
UPDATE products SET name_bn = 'স্প্রিং রোল', description = 'Crispy vegetable spring rolls' WHERE id = 'e0000000-0000-0000-0000-000000000019';
UPDATE products SET name_bn = 'সেচুয়ান বিফ রাইস', description = 'Spicy Szechuan beef with steamed rice' WHERE id = 'e0000000-0000-0000-0000-000000000020';
UPDATE products SET name_bn = 'ক্লাসিক স্ম্যাশ বার্গার', description = 'Double smashed patty with cheese and secret sauce' WHERE id = 'e0000000-0000-0000-0000-000000000021';
UPDATE products SET name_bn = 'মাশরুম সুইস বার্গার', description = 'Beef patty topped with sauteed mushrooms and Swiss cheese' WHERE id = 'e0000000-0000-0000-0000-000000000022';
UPDATE products SET name_bn = 'স্পাইসি চিকেন বার্গার', description = 'Crispy fried chicken with sriracha mayo' WHERE id = 'e0000000-0000-0000-0000-000000000023';
UPDATE products SET name_bn = 'লোডেড চিজ ফ্রাইস', description = 'Fries with melted cheese and jalapenos' WHERE id = 'e0000000-0000-0000-0000-000000000024';
UPDATE products SET name_bn = 'ওরিও মিল্কশেক', description = 'Thick and creamy Oreo milkshake' WHERE id = 'e0000000-0000-0000-0000-000000000025';
UPDATE products SET name_bn = 'স্পেশাল মসলা চা', description = 'Aromatic masala chai with fresh spices' WHERE id = 'e0000000-0000-0000-0000-000000000026';
UPDATE products SET name_bn = 'দুধ চা', description = 'Classic Bangladeshi milk tea' WHERE id = 'e0000000-0000-0000-0000-000000000027';
UPDATE products SET name_bn = 'ফুচকা (৮ পিস)', description = 'Dhaka-style spicy fuchka with tamarind water' WHERE id = 'e0000000-0000-0000-0000-000000000028';
UPDATE products SET name_bn = 'ঝালমুড়ি', description = 'Spicy puffed rice with peanuts and mustard oil' WHERE id = 'e0000000-0000-0000-0000-000000000029';
UPDATE products SET name_bn = 'ডাবল এগ চিকেন রোল', description = 'Kolkata-style egg roll with spiced chicken' WHERE id = 'e0000000-0000-0000-0000-000000000030';
UPDATE products SET name_bn = 'মাটন রোল', description = 'Tender mutton chunks in paratha wrap' WHERE id = 'e0000000-0000-0000-0000-000000000031';
UPDATE products SET name_bn = 'চিকেন থালি', description = 'Rice, chicken curry, dal, salad, and papad' WHERE id = 'e0000000-0000-0000-0000-000000000032';
UPDATE products SET name_bn = 'কলকাতা বিরিয়ানি', description = 'Kolkata-style biryani with potato and egg' WHERE id = 'e0000000-0000-0000-0000-000000000033';
UPDATE products SET name_bn = 'রসগোল্লা (৬ পিস)', description = 'Traditional spongy Bengali rasgulla' WHERE id = 'e0000000-0000-0000-0000-000000000034';
UPDATE products SET name_bn = 'মিষ্টি দই (৫০০ গ্রাম)', description = 'Authentic Bogra-style sweet yogurt' WHERE id = 'e0000000-0000-0000-0000-000000000035';
UPDATE products SET name_bn = 'গোলাপ জামুন (৬ পিস)', description = 'Warm and juicy gulab jamun' WHERE id = 'e0000000-0000-0000-0000-000000000036';
UPDATE products SET name_bn = 'সিঙ্গাড়া (৪ পিস)', description = 'Crispy potato-stuffed singara' WHERE id = 'e0000000-0000-0000-0000-000000000037';
UPDATE products SET name_bn = 'গ্রিলড চিকেন বাউল', description = 'Grilled chicken breast with quinoa and avocado' WHERE id = 'e0000000-0000-0000-0000-000000000038';
UPDATE products SET name_bn = 'গ্রিক স্যালাড', description = 'Fresh cucumbers, tomatoes, feta cheese, and olives' WHERE id = 'e0000000-0000-0000-0000-000000000039';
UPDATE products SET name_bn = 'গ্রিন ডিটক্স স্মুদি', description = 'Spinach, green apple, cucumber, and ginger' WHERE id = 'e0000000-0000-0000-0000-000000000040';
UPDATE products SET name_bn = 'বেরি ব্লাস্ট স্মুদি', description = 'Mixed berries with yogurt and honey' WHERE id = 'e0000000-0000-0000-0000-000000000041';
UPDATE products SET name_bn = 'চিকেন শর্মা র‍্যাপ', description = 'Shredded chicken shawarma in pita bread with garlic sauce' WHERE id = 'e0000000-0000-0000-0000-000000000042';
UPDATE products SET name_bn = 'বিফ শর্মা র‍্যাপ', description = 'Spiced beef shawarma with tahini sauce' WHERE id = 'e0000000-0000-0000-0000-000000000043';
UPDATE products SET name_bn = 'মিক্সড গ্রিল প্ল্যাটার', description = 'Chicken & beef kebab with hummus, pita, and fries' WHERE id = 'e0000000-0000-0000-0000-000000000044';
UPDATE products SET name_bn = 'ফালাফেল প্ল্যাটার', description = 'Crispy chickpea falafel with hummus and salad' WHERE id = 'e0000000-0000-0000-0000-000000000045';
