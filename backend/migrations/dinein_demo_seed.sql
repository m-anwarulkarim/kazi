-- ============================================================================
-- KAZI — dine-in floor plan DEMO data for the "Haq Plus" merchant (dev only).
-- NOT part of the golang-migrate chain. Safe to re-run.
--
-- Run (PowerShell, from the backend folder):
--   docker cp migrations/dinein_demo_seed.sql kazi_postgres:/tmp/dinein_demo_seed.sql
--   docker exec kazi_postgres psql -U postgres -d delivery_db -f /tmp/dinein_demo_seed.sql
--
-- Adds: 2 areas (Main hall, Family cabin), 11 tables, room objects, one joinable
-- table pair, booking rules, 2 demo guests (password Password@123), 2 reservations
-- (next lunch 13:30 and next dinner 20:00) and one walk-in seated right now. If the merchant already has a floor
-- plan it is kept; the reservations are put on its existing tables instead.
-- ============================================================================

CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- demo guests (made-up names and numbers)
INSERT INTO users (id, phone, email, password_hash, full_name, role, status, email_verified, phone_verified)
VALUES
 ('d1d1d1d1-0000-4000-8000-000000000201', '+8801900000201', 'demo.guest1@kazi.local', crypt('Password@123', gen_salt('bf', 10)), 'Rahim Uddin',   'customer', 'active', true, true),
 ('d1d1d1d1-0000-4000-8000-000000000202', '+8801900000202', 'demo.guest2@kazi.local', crypt('Password@123', gen_salt('bf', 10)), 'Nusrat Jahan',  'customer', 'active', true, true)
ON CONFLICT DO NOTHING;

DO $$
DECLARE
    m          uuid;
    hall       uuid := 'f1000000-0000-4000-8000-000000000001';
    cabin      uuid := 'f1000000-0000-4000-8000-000000000002';
    today      date := (now() AT TIME ZONE 'Asia/Dhaka')::date;
    lunch_tbl  uuid;
    lunch_code text;
    dinner_tbl uuid;
    dinner_code text;
    walk_tbl   uuid;
    lunch_at   timestamptz;
    dinner_at  timestamptz;
BEGIN
    SELECT id INTO m FROM merchants
    WHERE business_name ILIKE 'haq plus%' AND deleted_at IS NULL
    ORDER BY created_at LIMIT 1;
    IF m IS NULL THEN
        RAISE NOTICE 'Merchant "Haq Plus" not found — nothing seeded';
        RETURN;
    END IF;

    -- ── floor plan (only when the merchant has none yet) ──
    IF NOT EXISTS (SELECT 1 FROM floor_areas WHERE merchant_id = m) THEN
        INSERT INTO floor_areas (id, merchant_id, name, name_bn, sort_order, grid_cols, grid_rows, is_reservable, is_active) VALUES
            (hall,  m, 'Main hall',     'মূল হল',         0, 22, 14, true, true),
            (cabin, m, 'Family cabin',  'ফ্যামিলি কেবিন', 1, 14, 8,  true, true);

        INSERT INTO dining_tables (id, merchant_id, area_id, code, shape, min_capacity, max_capacity, x, y, w, h, features) VALUES
            ('f2000000-0000-4000-8000-000000000001', m, hall,  'T-01', 'round',  1, 2,  2, 2, 2, 2, '{window}'),
            ('f2000000-0000-4000-8000-000000000002', m, hall,  'T-02', 'round',  1, 2,  6, 2, 2, 2, '{window}'),
            ('f2000000-0000-4000-8000-000000000003', m, hall,  'T-03', 'square', 2, 4, 10, 2, 2, 2, '{window}'),
            ('f2000000-0000-4000-8000-000000000004', m, hall,  'T-04', 'square', 2, 4,  2, 6, 2, 2, '{}'),
            ('f2000000-0000-4000-8000-000000000005', m, hall,  'T-05', 'square', 2, 4,  6, 6, 2, 2, '{}'),
            ('f2000000-0000-4000-8000-000000000006', m, hall,  'T-06', 'square', 2, 4,  9, 6, 2, 2, '{}'),
            ('f2000000-0000-4000-8000-000000000007', m, hall,  'T-07', 'rect',   3, 6, 13, 6, 3, 2, '{}'),
            ('f2000000-0000-4000-8000-000000000008', m, hall,  'T-08', 'rect',   4, 8,  4, 9, 4, 2, '{quiet}'),
            ('f2000000-0000-4000-8000-000000000009', m, cabin, 'C-01', 'booth',  3, 6,  1, 1, 4, 2, '{sofa,private}'),
            ('f2000000-0000-4000-8000-000000000010', m, cabin, 'C-02', 'booth',  3, 6,  1, 4, 4, 2, '{sofa,private}'),
            ('f2000000-0000-4000-8000-000000000011', m, cabin, 'C-03', 'booth',  2, 4,  7, 1, 3, 2, '{sofa,kids}');

        INSERT INTO floor_objects (merchant_id, area_id, kind, label, x, y, w, h) VALUES
            (m, hall,  'window',  'Street view', 2, 0, 10, 1),
            (m, hall,  'kitchen', 'Kitchen',    17, 0,  5, 2),
            (m, hall,  'door',    'Entrance',   10, 13, 3, 1),
            (m, hall,  'cashier', 'Cash',       18, 11, 3, 2),
            (m, hall,  'toilet',  'WC',          0, 12, 2, 2),
            (m, hall,  'plant',   NULL,         21, 13, 1, 1),
            (m, cabin, 'door',    'Cabin door',  6, 7,  2, 1),
            (m, cabin, 'plant',   NULL,         13, 0,  1, 1);

        -- T-05 + T-06 push together for parties of 5–8
        INSERT INTO table_combinations (merchant_id, table_ids, min_capacity, max_capacity) VALUES
            (m, '{f2000000-0000-4000-8000-000000000005,f2000000-0000-4000-8000-000000000006}', 5, 8);
    ELSE
        RAISE NOTICE 'Haq Plus already has a floor plan — keeping it, only adding demo bookings';
    END IF;

    -- ── booking rules: lunch + dinner, guests may pick their table ──
    INSERT INTO merchant_booking_settings (merchant_id, enabled, timezone, slot_interval_min, buffer_min, min_lead_min,
        max_advance_days, hold_no_show_min, max_party_size, allow_table_choice, auto_confirm, service_hours)
    VALUES (m, true, 'Asia/Dhaka', 30, 10, 30, 30, 15, 12, true, false,
        '{"mon":[{"open":"12:00","close":"15:30"},{"open":"18:00","close":"23:00"}],
          "tue":[{"open":"12:00","close":"15:30"},{"open":"18:00","close":"23:00"}],
          "wed":[{"open":"12:00","close":"15:30"},{"open":"18:00","close":"23:00"}],
          "thu":[{"open":"12:00","close":"15:30"},{"open":"18:00","close":"23:00"}],
          "fri":[{"open":"12:30","close":"15:30"},{"open":"18:00","close":"23:30"}],
          "sat":[{"open":"12:00","close":"15:30"},{"open":"18:00","close":"23:30"}],
          "sun":[{"open":"12:00","close":"15:30"},{"open":"18:00","close":"23:00"}]}')
    ON CONFLICT (merchant_id) DO NOTHING;

    -- pick real tables of this merchant for the demo bookings
    SELECT id, code INTO lunch_tbl, lunch_code FROM dining_tables
     WHERE merchant_id = m AND is_active AND max_capacity >= 4 AND min_capacity <= 4
     ORDER BY ('window' = ANY(features)) DESC, max_capacity, code LIMIT 1;
    SELECT id, code INTO dinner_tbl, dinner_code FROM dining_tables
     WHERE merchant_id = m AND is_active AND max_capacity >= 6 AND min_capacity <= 6
     ORDER BY (shape = 'booth') DESC, max_capacity, code LIMIT 1;
    SELECT id INTO walk_tbl FROM dining_tables
     WHERE merchant_id = m AND is_active AND live_status = 'free' AND max_capacity <= 2
       AND id IS DISTINCT FROM lunch_tbl AND id IS DISTINCT FROM dinner_tbl
     ORDER BY code LIMIT 1;

    -- ── next lunch (13:30) and next dinner (20:00), Dhaka time — never in the past ──
    lunch_at  := (today + time '13:30') AT TIME ZONE 'Asia/Dhaka';
    IF lunch_at < now() + interval '30 minutes' THEN lunch_at := lunch_at + interval '1 day'; END IF;
    dinner_at := (today + time '20:00') AT TIME ZONE 'Asia/Dhaka';
    IF dinner_at < now() + interval '30 minutes' THEN dinner_at := dinner_at + interval '1 day'; END IF;

    INSERT INTO table_reservations (id, merchant_id, user_id, guest_name, guest_phone, party_size, reservation_time,
        booking_type, notes, status, qr_token, table_ids, table_code, duration_min, seating_preference)
    VALUES
      ('f3000000-0000-4000-8000-000000000001', m, 'd1d1d1d1-0000-4000-8000-000000000201', 'Rahim Uddin', '+8801900000201', 4,
       lunch_at, 'dine_in', 'Office lunch, need it quick', 'confirmed', 'RES-DEMO0001',
       CASE WHEN lunch_tbl IS NULL THEN '{}'::uuid[] ELSE ARRAY[lunch_tbl] END, lunch_code, 75, 'window'),
      ('f3000000-0000-4000-8000-000000000002', m, 'd1d1d1d1-0000-4000-8000-000000000202', 'Nusrat Jahan', '+8801900000202', 6,
       dinner_at, 'dine_in', 'Birthday — a small cake at 9pm please', 'pending', 'RES-DEMO0002',
       CASE WHEN dinner_tbl IS NULL THEN '{}'::uuid[] ELSE ARRAY[dinner_tbl] END, dinner_code, 90, 'private')
    ON CONFLICT (id) DO NOTHING;

    -- ── a couple who walked in 25 minutes ago ──
    IF walk_tbl IS NOT NULL AND NOT EXISTS (
        SELECT 1 FROM dining_tables WHERE merchant_id = m AND live_status <> 'free') THEN
        UPDATE dining_tables SET live_status = 'seated', live_since = now() - interval '25 minutes', live_party_size = 2
        WHERE id = walk_tbl;
    END IF;

    RAISE NOTICE 'Demo dine-in data ready for merchant %', m;
END $$;
