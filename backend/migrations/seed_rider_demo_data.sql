-- Seed Driver Demo Data for KAZI Logistics & Rider App
BEGIN;

-- 1. Ensure Drivers have realistic earnings and ratings
UPDATE drivers 
SET 
    total_earnings = 1580000, -- ৳15,800
    rating_avg = 4.90,
    rating_count = 142,
    total_deliveries = 1150,
    vehicle_number = 'ঢাকা মেট্রো-ল-৮৭৪৫',
    status = 'online'
WHERE id = 'f0000000-0000-0000-0000-000000000001';

UPDATE drivers 
SET 
    total_earnings = 7500000, -- ৳75,000
    rating_avg = 5.00,
    rating_count = 250,
    total_deliveries = 580,
    vehicle_number = 'ঢাকা মেট্রো-হ-৯৯৯৯',
    status = 'online'
WHERE id = 'f0000000-0000-0000-0000-000000000099';

-- 2. Insert Incentive Rules (if not existing)
INSERT INTO driver_incentive_rules (
    id, name, description, city_id, incentive_type, target_value, bonus_amount, currency, period, min_rating, is_active, starts_at, ends_at
) VALUES 
(
    'e1000000-0000-0000-0000-000000000001',
    'দৈনিক ১০টি সফল ডেলিভারি কোয়েস্ট',
    'আজ ১০টি সফল ডেলিভারি সম্পন্ন করে বাড়তি ৳৩৫০ নিশ্চিত বোনাস পান',
    'c1000000-0000-0000-0000-000000000001',
    'delivery_count',
    10,
    35000,
    'BDT',
    'daily',
    4.50,
    true,
    now() - interval '1 day',
    now() + interval '30 days'
),
(
    'e1000000-0000-0000-0000-000000000002',
    'পিক আওয়ার ইভনিং বুস্ট (সন্ধ্যা ৬টা - ১০টা)',
    'পিক টাইমে ৫টি অর্ডার ডেলিভারি করে পান ৳২৫০ ক্যাশ বোনাস',
    'c1000000-0000-0000-0000-000000000001',
    'peak_hour',
    5,
    25000,
    'BDT',
    'daily',
    4.60,
    true,
    now() - interval '1 day',
    now() + interval '30 days'
),
(
    'e1000000-0000-0000-0000-000000000003',
    'উইকেন্ড সুপার রাইডার চ্যালেঞ্জ (৩০ ডেলিভারি)',
    'এই সপ্তাহে মোট ৩০টি অর্ডার সফলভাবে সম্পূর্ণ করে ৳১,২০০ বোনাস আনলক করুন',
    'c1000000-0000-0000-0000-000000000001',
    'delivery_count',
    30,
    120000,
    'BDT',
    'weekly',
    4.70,
    true,
    now() - interval '1 day',
    now() + interval '30 days'
),
(
    'e1000000-0000-0000-0000-000000000004',
    'স্টার রাইডার ৫-স্টার রেটিং স্ট্রিক',
    'টানা ১৫টি ৫-স্টার গ্রাহক রিভিউ পেয়ে অর্জন করুন বিশেষ ৳৫০০ বোনাস',
    'c1000000-0000-0000-0000-000000000001',
    'rating_bonus',
    15,
    50000,
    'BDT',
    'weekly',
    4.85,
    true,
    now() - interval '1 day',
    now() + interval '30 days'
)
ON CONFLICT (id) DO UPDATE SET 
    name = EXCLUDED.name,
    description = EXCLUDED.description,
    bonus_amount = EXCLUDED.bonus_amount,
    is_active = true;

-- 3. Insert Incentive Progress for today
INSERT INTO driver_incentive_progress (
    driver_id, rule_id, period_date, current_value, target_value, is_completed, bonus_paid
) VALUES 
-- Driver 1 (Rakib)
('f0000000-0000-0000-0000-000000000001', 'e1000000-0000-0000-0000-000000000001', CURRENT_DATE, 7, 10, false, false),
('f0000000-0000-0000-0000-000000000001', 'e1000000-0000-0000-0000-000000000002', CURRENT_DATE, 4, 5, false, false),
('f0000000-0000-0000-0000-000000000001', 'e1000000-0000-0000-0000-000000000003', CURRENT_DATE, 21, 30, false, false),
('f0000000-0000-0000-0000-000000000001', 'e1000000-0000-0000-0000-000000000004', CURRENT_DATE, 11, 15, false, false),
-- Driver 99 (Anwarul)
('f0000000-0000-0000-0000-000000000099', 'e1000000-0000-0000-0000-000000000001', CURRENT_DATE, 8, 10, false, false),
('f0000000-0000-0000-0000-000000000002', 'e1000000-0000-0000-0000-000000000002', CURRENT_DATE, 5, 5, true, true),
('f0000000-0000-0000-0000-000000000099', 'e1000000-0000-0000-0000-000000000003', CURRENT_DATE, 24, 30, false, false),
('f0000000-0000-0000-0000-000000000099', 'e1000000-0000-0000-0000-000000000004', CURRENT_DATE, 13, 15, false, false)
ON CONFLICT (driver_id, rule_id, period_date) DO UPDATE SET 
    current_value = EXCLUDED.current_value,
    target_value = EXCLUDED.target_value,
    is_completed = EXCLUDED.is_completed;

-- 4. Seed Cashout Requests
DELETE FROM driver_cashout_requests WHERE driver_id IN ('f0000000-0000-0000-0000-000000000001', 'f0000000-0000-0000-0000-000000000099');
INSERT INTO driver_cashout_requests (
    driver_id, amount, method, account_number, account_name, status, reference_id, processed_at, created_at
) VALUES 
-- Driver 1 (Rakib)
('f0000000-0000-0000-0000-000000000001', 250000, 'bkash', '01711223344', 'রাকিব হাসান', 'completed', 'TXN-BK-9847291', now() - interval '2 days', now() - interval '2 days'),
('f0000000-0000-0000-0000-000000000001', 120000, 'nagad', '01811223344', 'রাকিব হাসান', 'completed', 'TXN-NG-4829103', now() - interval '5 days', now() - interval '5 days'),
('f0000000-0000-0000-0000-000000000001', 85000, 'bkash', '01711223344', 'রাকিব হাসান', 'pending', NULL, NULL, now() - interval '2 hours'),
-- Driver 99 (Anwarul)
('f0000000-0000-0000-0000-000000000099', 500000, 'bkash', '01700000099', 'Anwarul Karim', 'completed', 'TXN-BK-1100223', now() - interval '3 days', now() - interval '3 days'),
('f0000000-0000-0000-0000-000000000099', 150000, 'bank', '1029384756', 'Anwarul Karim', 'completed', 'TXN-BRAC-778899', now() - interval '7 days', now() - interval '7 days'),
('f0000000-0000-0000-0000-000000000099', 125000, 'bkash', '01700000099', 'Anwarul Karim', 'processing', 'TXN-BK-998811', NULL, now() - interval '1 hour');

-- 5. Seed Onboarding Applications
DELETE FROM driver_onboarding_applications WHERE user_id IN ('a0000000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000099');
INSERT INTO driver_onboarding_applications (
    user_id, full_name, phone, city_id, vehicle_type, vehicle_number, license_number, license_expiry, nid_number, status, reviewed_at, created_at
) VALUES 
(
    'a0000000-0000-0000-0000-000000000004',
    'রাকিব হোসেন (রাইডার)',
    '01711223344',
    'c1000000-0000-0000-0000-000000000001',
    'motorcycle',
    'ঢাকা মেট্রো-ল-৮৭৪৫',
    'DL-98472918',
    '2028-12-31',
    '7819283746',
    'approved',
    now() - interval '30 days',
    now() - interval '32 days'
),
(
    'a0000000-0000-0000-0000-000000000099',
    'Anwarul Karim (Super Admin)',
    '01700000099',
    'c1000000-0000-0000-0000-000000000001',
    'motorcycle',
    'ঢাকা মেট্রো-হ-৯৯৯৯',
    'DL-19283746',
    '2030-01-01',
    '1928374650',
    'approved',
    now() - interval '60 days',
    now() - interval '65 days'
);

-- 6. Seed Ride Trips (History)
DELETE FROM ride_trips WHERE rider_id IN ('a0000000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000099');
INSERT INTO ride_trips (
    rider_id, driver_id, vehicle_type, status,
    pickup_location, dropoff_location,
    pickup_address, dropoff_address,
    distance_meters, duration_seconds,
    base_fare, surge_multiplier, total_fare,
    payment_method, requested_at, accepted_at, picked_up_at, completed_at,
    rating_by_rider, rating_by_driver
) VALUES 
(
    'a0000000-0000-0000-0000-000000000099',
    'f0000000-0000-0000-0000-000000000001',
    'bike',
    'completed',
    ST_SetSRID(ST_MakePoint(90.3742, 23.7461), 4326),
    ST_SetSRID(ST_MakePoint(90.4125, 23.8103), 4326),
    'ধানমন্ডি ২৭, ঢাকা',
    'গুলশান ১ সার্কেল, ঢাকা',
    8500,
    1440,
    18000,
    1.2,
    24000,
    'bkash',
    now() - interval '1 day',
    now() - interval '1 day' + interval '2 minutes',
    now() - interval '1 day' + interval '6 minutes',
    now() - interval '1 day' + interval '30 minutes',
    5,
    5
),
(
    'a0000000-0000-0000-0000-000000000099',
    'f0000000-0000-0000-0000-000000000001',
    'bike',
    'completed',
    ST_SetSRID(ST_MakePoint(90.3667, 23.8067), 4326),
    ST_SetSRID(ST_MakePoint(90.3883, 23.7570), 4326),
    'মিরপুর ১০ গোলচত্বর',
    'ফার্মগেট আনন্দ সিনেমা মোড়',
    6200,
    1080,
    12000,
    1.0,
    16000,
    'cash',
    now() - interval '2 days',
    now() - interval '2 days' + interval '3 minutes',
    now() - interval '2 days' + interval '7 minutes',
    now() - interval '2 days' + interval '25 minutes',
    5,
    5
),
(
    'a0000000-0000-0000-0000-000000000099',
    'f0000000-0000-0000-0000-000000000001',
    'bike',
    'completed',
    ST_SetSRID(ST_MakePoint(90.4033, 23.7937), 4326),
    ST_SetSRID(ST_MakePoint(90.3986, 23.8728), 4326),
    'বনানী ১১ নম্বর রোড',
    'উত্তরা সেক্টর ৩, রবীন্দ্র সরণি',
    10400,
    1800,
    25000,
    1.1,
    32000,
    'wallet',
    now() - interval '4 days',
    now() - interval '4 days' + interval '2 minutes',
    now() - interval '4 days' + interval '5 minutes',
    now() - interval '4 days' + interval '35 minutes',
    5,
    5
);

-- 7. Seed SOS Event (Resolved past incident)
DELETE FROM driver_sos_events WHERE driver_id IN ('f0000000-0000-0000-0000-000000000001', 'f0000000-0000-0000-0000-000000000099');
INSERT INTO driver_sos_events (
    driver_id, latitude, longitude, location, sos_type, description, status, resolved_at, created_at
) VALUES 
(
    'f0000000-0000-0000-0000-000000000001',
    23.7461,
    90.3742,
    ST_SetSRID(ST_MakePoint(90.3742, 23.7461), 4326),
    'vehicle_breakdown',
    'বাইকের চাকা পাংচার হয়েছিল — কাজী রোডসাইড অ্যাসিস্ট্যান্স সফলভাবে সার্ভিস সম্পন্ন করেছে।',
    'resolved',
    now() - interval '7 days' + interval '45 minutes',
    now() - interval '7 days'
);

COMMIT;
