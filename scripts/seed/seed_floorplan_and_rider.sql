-- ============================================================================
-- Seed Floor Plan, Restaurant Booking & Rider Shifts in delivery_db
-- ============================================================================

-- 1. Country & Cities
INSERT INTO countries (id, name, code, currency)
VALUES ('bd000000-0000-0000-0000-000000000001', 'Bangladesh', 'BD', 'BDT')
ON CONFLICT (id) DO NOTHING;

INSERT INTO cities (id, country_id, name, slug, timezone, is_active)
VALUES 
  ('bd000000-0000-0000-0000-000000000010', 'bd000000-0000-0000-0000-000000000001', 'Dhaka', 'dhaka', 'Asia/Dhaka', true),
  ('bd000000-0000-0000-0000-000000000020', 'bd000000-0000-0000-0000-000000000001', 'Debiganj', 'debiganj', 'Asia/Dhaka', true)
ON CONFLICT (id) DO NOTHING;

-- 2. Delivery Zones
INSERT INTO zones (id, city_id, name, type, is_active, boundary)
VALUES (
  'bd000000-0000-0000-0000-000000000100',
  'bd000000-0000-0000-0000-000000000020',
  'Debiganj Central',
  'area',
  true,
  ST_GeomFromText('POLYGON((88.70 26.05, 88.92 26.05, 88.92 26.25, 88.70 26.25, 88.70 26.05))', 4326)
)
ON CONFLICT (id) DO UPDATE SET is_active = true, boundary = EXCLUDED.boundary;

INSERT INTO zones (id, city_id, name, type, is_active, boundary)
VALUES (
  'bd000000-0000-0000-0000-000000000200',
  'bd000000-0000-0000-0000-000000000010',
  'Gulshan-Banani Hub',
  'area',
  true,
  ST_GeomFromText('POLYGON((90.38 23.77, 90.43 23.77, 90.43 23.82, 90.38 23.82, 90.38 23.77))', 4326)
)
ON CONFLICT (id) DO UPDATE SET is_active = true, boundary = EXCLUDED.boundary;

-- 3. Surge Zones for Heatmap & Surge Calculation
INSERT INTO surge_zones (id, zone_id, name, surge_multiplier, is_active, multiplier, starts_at, ends_at)
VALUES (
  'bd000000-0000-0000-0000-000000000300',
  'bd000000-0000-0000-0000-000000000100',
  'Debiganj High Demand Peak',
  1.30,
  true,
  1.30,
  now() - interval '2 hours',
  now() + interval '12 hours'
)
ON CONFLICT (id) DO UPDATE SET is_active = true, surge_multiplier = 1.30;

-- 4. Rider Shift Slots
DELETE FROM rider_shift_slots WHERE zone_id = 'bd000000-0000-0000-0000-000000000100';
INSERT INTO rider_shift_slots (
    id, zone_id, zone_name, shift_date, start_time, end_time, 
    title, title_bn, bonus_amount, surge_multiplier, is_peak, max_capacity, is_active
) VALUES
(
    'bd000000-0000-0000-0000-000000000401',
    'bd000000-0000-0000-0000-000000000100',
    'Debiganj Central',
    CURRENT_DATE,
    '12:00:00',
    '15:00:00',
    'Lunch Peak Rush',
    'দুপুরের লাঞ্চ পিক শিফট',
    15000,
    1.30,
    true,
    12,
    true
),
(
    'bd000000-0000-0000-0000-000000000402',
    'bd000000-0000-0000-0000-000000000100',
    'Debiganj Central',
    CURRENT_DATE,
    '18:00:00',
    '22:00:00',
    'Dinner Prime Boost',
    'রাতের ডিনার পিক শিফট',
    25000,
    1.50,
    true,
    15,
    true
),
(
    'bd000000-0000-0000-0000-000000000403',
    'bd000000-0000-0000-0000-000000000100',
    'Debiganj Central',
    CURRENT_DATE + interval '1 day',
    '12:00:00',
    '15:00:00',
    'Tomorrow Lunch Rush',
    'আগামীকালের লাঞ্চ শিফট',
    15000,
    1.25,
    true,
    12,
    true
),
(
    'bd000000-0000-0000-0000-000000000404',
    'bd000000-0000-0000-0000-000000000100',
    'Debiganj Central',
    CURRENT_DATE + interval '1 day',
    '18:00:00',
    '22:00:00',
    'Tomorrow Dinner Peak',
    'আগামীকালের ডিনার শিফট',
    30000,
    1.60,
    true,
    15,
    true
);

-- 5. Customer User & Active Driver
INSERT INTO users (id, phone, full_name, role, status, country_code)
VALUES ('c0000000-0000-0000-0000-000000000001', '+8801811223344', 'Rahim Chowdhury', 'customer', 'active', 'BD')
ON CONFLICT (id) DO NOTHING;

INSERT INTO drivers (
    id, user_id, city_id, zone_id, status, is_verified,
    rating_avg, rating_count, total_deliveries, total_earnings,
    vehicle_type, vehicle_number, current_location, last_location_update
) VALUES (
    'd1000000-0000-0000-0000-000000000001',
    '6278d693-520b-4142-be8c-5bd7a8b2de09',
    'bd000000-0000-0000-0000-000000000020',
    'bd000000-0000-0000-0000-000000000100',
    'online',
    true,
    4.9, 45, 120, 2450000,
    'motorcycle', 'DHAKA-METRO-HA-1234',
    ST_SetSRID(ST_MakePoint(88.755, 26.155), 4326)::geography,
    now()
)
ON CONFLICT (id) DO UPDATE SET
    status = 'online',
    current_location = ST_SetSRID(ST_MakePoint(88.755, 26.155), 4326)::geography,
    last_location_update = now();

-- 6. Update Haq Plus Merchant
UPDATE merchants
SET city_id = 'bd000000-0000-0000-0000-000000000020',
    zone_id = 'bd000000-0000-0000-0000-000000000100',
    status = 'active',
    is_busy = false,
    full_address = 'College Road, Debiganj, Panchagarh',
    description = 'প্যাভিলিয়ন স্টাইল ফাইন ডাইনিং, ঐতিহ্যবাহী কাচ্চি বিরিয়ানি ও সিগনেচার স্পেশাল ডেজার্ট।',
    logo_url = 'https://images.unsplash.com/photo-1517248135467-4c7edcad34c4?w=400&q=80',
    cover_image_url = 'https://images.unsplash.com/photo-1552566626-52f8b828add9?w=1200&q=80'
WHERE id = '119d0f54-f48a-47e3-a3a2-84e9b37d51b9';

-- 7. Merchant Booking Settings for Haq Plus
INSERT INTO merchant_booking_settings (
    merchant_id, enabled, timezone, slot_interval_min, buffer_min,
    min_lead_min, max_advance_days, hold_no_show_min, max_party_size,
    allow_table_choice, auto_confirm, allow_preorder, allow_group_order,
    qr_ordering_enabled, allow_bill_split, notification_sound,
    turn_times, service_hours
) VALUES (
    '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
    true,
    'Asia/Dhaka',
    15,
    10,
    15,
    30,
    15,
    12,
    true,
    true,
    true,
    true,
    true,
    true,
    true,
    '{"2": 60, "4": 75, "6": 90, "8": 105, "default": 120}'::jsonb,
    '{"mon":[{"open":"10:00","close":"23:00"}],"tue":[{"open":"10:00","close":"23:00"}],"wed":[{"open":"10:00","close":"23:00"}],"thu":[{"open":"10:00","close":"23:00"}],"fri":[{"open":"10:00","close":"23:00"}],"sat":[{"open":"10:00","close":"23:00"}],"sun":[{"open":"10:00","close":"23:00"}]}'::jsonb
)
ON CONFLICT (merchant_id) DO UPDATE SET
    enabled = true,
    allow_table_choice = true,
    auto_confirm = true,
    qr_ordering_enabled = true;

-- 8. Floor Areas for Haq Plus
DELETE FROM floor_objects WHERE merchant_id = '119d0f54-f48a-47e3-a3a2-84e9b37d51b9';
DELETE FROM dining_tables WHERE merchant_id = '119d0f54-f48a-47e3-a3a2-84e9b37d51b9';
DELETE FROM floor_areas WHERE merchant_id = '119d0f54-f48a-47e3-a3a2-84e9b37d51b9';

INSERT INTO floor_areas (id, merchant_id, name, name_bn, grid_cols, grid_rows, is_reservable, is_active, sort_order)
VALUES 
(
    'fa000000-0000-0000-0000-000000000001',
    '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
    'Main AC Dining',
    'মূল এসি ডাইনিং হল',
    24,
    12,
    true,
    true,
    1
),
(
    'fa000000-0000-0000-0000-000000000002',
    '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
    'VIP Rooftop & Lounge',
    'ভিআইপি রুফটপ ও লাউঞ্জ',
    20,
    10,
    true,
    true,
    2
);

-- 9. Dining Tables for Haq Plus (live_status in free, seated, ordered, bill, cleaning)
INSERT INTO dining_tables (
    id, merchant_id, area_id, code, shape, min_capacity, max_capacity,
    x, y, w, h, rotation, is_reservable, is_active, live_status, live_party_size, live_since, features
) VALUES
-- Main AC Hall tables
(
    'd0000000-0000-0000-0000-000000000001',
    '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
    'fa000000-0000-0000-0000-000000000001',
    'T-01', 'square', 2, 4,
    2, 2, 2, 2, 0, true, true, 'ordered', 4, now() - interval '35 minutes', '{"ac","window"}'
),
(
    'd0000000-0000-0000-0000-000000000002',
    '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
    'fa000000-0000-0000-0000-000000000001',
    'T-02', 'square', 2, 4,
    6, 2, 2, 2, 0, true, true, 'seated', 2, now() - interval '10 minutes', '{"ac"}'
),
(
    'd0000000-0000-0000-0000-000000000003',
    '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
    'fa000000-0000-0000-0000-000000000001',
    'T-03', 'square', 2, 4,
    10, 2, 2, 2, 0, true, true, 'free', 0, null, '{"ac"}'
),
(
    'd0000000-0000-0000-0000-000000000004',
    '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
    'fa000000-0000-0000-0000-000000000001',
    'T-04', 'round', 1, 2,
    2, 6, 2, 2, 0, true, true, 'free', 0, null, '{"romantic","ac"}'
),
(
    'd0000000-0000-0000-0000-000000000005',
    '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
    'fa000000-0000-0000-0000-000000000001',
    'T-05', 'round', 1, 2,
    6, 6, 2, 2, 0, true, true, 'free', 0, null, '{"romantic","ac"}'
),
(
    'd0000000-0000-0000-0000-000000000006',
    '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
    'fa000000-0000-0000-0000-000000000001',
    'T-06', 'rect', 4, 6,
    10, 6, 3, 2, 0, true, true, 'free', 0, null, '{"family","ac"}'
),
(
    'd0000000-0000-0000-0000-000000000007',
    '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
    'fa000000-0000-0000-0000-000000000001',
    'T-07', 'rect', 6, 8,
    15, 4, 4, 2, 0, true, true, 'free', 0, null, '{"large_family","ac"}'
),
-- VIP Rooftop & Lounge tables
(
    'd0000000-0000-0000-0000-000000000010',
    '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
    'fa000000-0000-0000-0000-000000000002',
    'VIP-01', 'booth', 2, 4,
    2, 2, 3, 2, 0, true, true, 'seated', 4, now() - interval '15 minutes', '{"sofa","private","view"}'
),
(
    'd0000000-0000-0000-0000-000000000011',
    '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
    'fa000000-0000-0000-0000-000000000002',
    'VIP-02', 'booth', 2, 4,
    7, 2, 3, 2, 0, true, true, 'free', 0, null, '{"sofa","private","view"}'
),
(
    'd0000000-0000-0000-0000-000000000012',
    '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
    'fa000000-0000-0000-0000-000000000002',
    'VIP-03', 'round', 4, 6,
    13, 2, 3, 3, 0, true, true, 'free', 0, null, '{"view","outdoor"}'
),
(
    'd0000000-0000-0000-0000-000000000013',
    '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
    'fa000000-0000-0000-0000-000000000002',
    'VIP-04', 'rect', 6, 8,
    5, 6, 4, 2, 0, true, true, 'free', 0, null, '{"executive","sofa"}'
);

-- 10. Floor Objects (Doors, Cashier, Kitchen, Plants, Bar)
INSERT INTO floor_objects (id, merchant_id, area_id, kind, label, x, y, w, h, rotation)
VALUES
('f0000000-0000-0000-0000-000000000001', '119d0f54-f48a-47e3-a3a2-84e9b37d51b9', 'fa000000-0000-0000-0000-000000000001', 'door', 'Entrance', 10, 11, 4, 1, 0),
('f0000000-0000-0000-0000-000000000002', '119d0f54-f48a-47e3-a3a2-84e9b37d51b9', 'fa000000-0000-0000-0000-000000000001', 'cashier', 'Cashier', 18, 10, 3, 2, 0),
('f0000000-0000-0000-0000-000000000003', '119d0f54-f48a-47e3-a3a2-84e9b37d51b9', 'fa000000-0000-0000-0000-000000000001', 'kitchen', 'Kitchen Pass', 18, 0, 5, 1, 0),
('f0000000-0000-0000-0000-000000000004', '119d0f54-f48a-47e3-a3a2-84e9b37d51b9', 'fa000000-0000-0000-0000-000000000001', 'plant', 'Ficus', 0, 0, 1, 1, 0),
('f0000000-0000-0000-0000-000000000005', '119d0f54-f48a-47e3-a3a2-84e9b37d51b9', 'fa000000-0000-0000-0000-000000000001', 'plant', 'Palm', 0, 10, 1, 1, 0),
('f0000000-0000-0000-0000-000000000006', '119d0f54-f48a-47e3-a3a2-84e9b37d51b9', 'fa000000-0000-0000-0000-000000000002', 'bar', 'Beverage Bar', 12, 7, 6, 2, 0),
('f0000000-0000-0000-0000-000000000007', '119d0f54-f48a-47e3-a3a2-84e9b37d51b9', 'fa000000-0000-0000-0000-000000000002', 'plant', 'Greenery', 0, 0, 1, 1, 0),
('f0000000-0000-0000-0000-000000000008', '119d0f54-f48a-47e3-a3a2-84e9b37d51b9', 'fa000000-0000-0000-0000-000000000002', 'plant', 'Planter Box', 19, 0, 1, 1, 0);

-- 11. Table Reservations (with valid user_id)
DELETE FROM table_reservations WHERE merchant_id = '119d0f54-f48a-47e3-a3a2-84e9b37d51b9';
INSERT INTO table_reservations (
    id, merchant_id, user_id, area_id, table_ids, table_code,
    guest_name, guest_phone, party_size, reservation_time, duration_min,
    status, qr_token, special_requests, seating_preference
) VALUES
(
    '00000000-0000-0000-0000-000000000001',
    '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
    'c0000000-0000-0000-0000-000000000001',
    'fa000000-0000-0000-0000-000000000001',
    ARRAY['d0000000-0000-0000-0000-000000000002'::uuid],
    'T-02',
    'Rahim Chowdhury',
    '+8801811223344',
    2,
    now() + interval '1 hour',
    75,
    'confirmed',
    'RES-20261130-HQ01',
    'উইন্ডো সাইডের টেবিল পছন্দ, ম্যারেজ অ্যানিভার্সারি সেলিব্রেশন',
    'ac'
),
(
    '00000000-0000-0000-0000-000000000002',
    '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
    'c0000000-0000-0000-0000-000000000001',
    'fa000000-0000-0000-0000-000000000002',
    ARRAY['d0000000-0000-0000-0000-000000000010'::uuid],
    'VIP-01',
    'Tanvir Hasan',
    '+8801912345678',
    4,
    now() + interval '2 hours',
    90,
    'confirmed',
    'RES-20261130-HQ02',
    'ফ্যামিলি ডিনার, প্রাইভেট বুথ দরকার',
    'sofa'
);
