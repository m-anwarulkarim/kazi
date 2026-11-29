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

-- ============================================================================
-- Part 2 — demo data for the features built on top of the floor plan above:
-- pre-orders, group orders, QR in-restaurant ordering (with rounds at every
-- status so the lock/unlock UI has something to show), a staff PIN, and a
-- reviewed-and-replied-to visit. Safe to re-run (fixed ids, ON CONFLICT DO
-- NOTHING). Run this after Part 1 has created the floor plan and the two
-- reservations above.
-- ============================================================================

DO $$
DECLARE
    m           uuid;
    res_lunch   uuid := 'f3000000-0000-4000-8000-000000000001'; -- confirmed lunch booking (Part 1)
    res_dinner  uuid := 'f3000000-0000-4000-8000-000000000002'; -- pending dinner booking (Part 1)
    res_seated  uuid := 'f3000000-0000-4000-8000-000000000003'; -- NEW: a table seated right now, QR-ordering
    res_past    uuid := 'f3000000-0000-4000-8000-000000000004'; -- NEW: a finished visit with a review
    qr_tbl      uuid;
    qr_sess     uuid := 'f4000000-0000-4000-8000-000000000001';
    group_ord   uuid := 'f5000000-0000-4000-8000-000000000001';
    new_preorder_id uuid := 'f6000000-0000-4000-8000-000000000001';
    review_id   uuid := 'f7000000-0000-4000-8000-000000000001';
BEGIN
    SELECT id INTO m FROM merchants
    WHERE business_name ILIKE 'haq plus%' AND deleted_at IS NULL
    ORDER BY created_at LIMIT 1;
    IF m IS NULL THEN
        RAISE NOTICE 'Merchant "Haq Plus" not found — nothing seeded (part 2)';
        RETURN;
    END IF;

    -- turn on the features this demo shows off
    UPDATE merchant_booking_settings
       SET qr_ordering_enabled = true, allow_preorder = true, allow_group_order = true
     WHERE merchant_id = m;

    -- a waiter PIN, so "unlock a served round" can actually be tried
    INSERT INTO dinein_staff_pins (merchant_id, staff_name, pin_code, is_active)
    VALUES (m, 'Karim (Waiter)', '1234', true)
    ON CONFLICT (merchant_id, pin_code) DO NOTHING;

    -- ── pre-order on the confirmed lunch booking ──
    INSERT INTO dinein_preorders (id, reservation_id, merchant_id, user_id, items, subtotal, status)
    SELECT new_preorder_id, res_lunch, m, tr.user_id,
           '[{"product_id":null,"name":"Kacchi Biriyani","name_bn":"কাচ্চি বিরিয়ানি","qty":2,"unit_price":450},
             {"product_id":null,"name":"Borhani","name_bn":"বোরহানি","qty":2,"unit_price":60}]'::jsonb,
           1020, 'confirmed'
      FROM table_reservations tr WHERE tr.id = res_lunch
    ON CONFLICT (id) DO NOTHING;
    UPDATE table_reservations SET preorder_id = new_preorder_id WHERE id = res_lunch AND preorder_id IS NULL;

    -- ── group order on the pending dinner booking (birthday party of 6) ──
    INSERT INTO dinein_group_orders (id, reservation_id, merchant_id, host_user_id, share_code, status, deadline)
    SELECT group_ord, res_dinner, m, tr.user_id, 'DEMO6789', 'open', tr.reservation_time - interval '30 minutes'
      FROM table_reservations tr WHERE tr.id = res_dinner
    ON CONFLICT (id) DO NOTHING;
    UPDATE table_reservations SET group_order_id = group_ord WHERE id = res_dinner AND group_order_id IS NULL;

    INSERT INTO dinein_group_members (id, group_order_id, user_id, guest_name, items, subtotal)
    SELECT 'f5000000-0000-4000-8000-000000000002'::uuid, group_ord, tr.user_id, NULL,
           '[{"name":"Beef Tehari","name_bn":"বীফ তেহারি","qty":1,"unit_price":350}]'::jsonb, 350
      FROM table_reservations tr WHERE tr.id = res_dinner
    ON CONFLICT (id) DO NOTHING;
    INSERT INTO dinein_group_members (id, group_order_id, user_id, guest_name, items, subtotal)
    VALUES ('f5000000-0000-4000-8000-000000000003'::uuid, group_ord, NULL, 'Tanvir (guest)',
            '[{"name":"Chicken Roast","name_bn":"চিকেন রোস্ট","qty":1,"unit_price":320}]'::jsonb, 320)
    ON CONFLICT (id) DO NOTHING;

    -- ── a party seated right now, mid-way through QR ordering ──
    SELECT id INTO qr_tbl FROM dining_tables
     WHERE merchant_id = m AND is_active AND max_capacity >= 2 AND max_capacity <= 4
       AND id NOT IN (SELECT unnest(table_ids) FROM table_reservations WHERE merchant_id = m AND id IN (res_lunch, res_dinner))
     ORDER BY code LIMIT 1;

    IF qr_tbl IS NOT NULL THEN
        INSERT INTO table_reservations (id, merchant_id, user_id, guest_name, guest_phone, party_size,
            reservation_time, booking_type, notes, status, qr_token, table_ids, table_code, duration_min)
        SELECT res_seated, m, 'd1d1d1d1-0000-4000-8000-000000000201', 'Rahim Uddin', '+8801900000201', 3,
               now() - interval '20 minutes', 'dine_in', NULL, 'seated', 'RES-DEMO0003',
               ARRAY[qr_tbl], dt.code, 90
          FROM dining_tables dt WHERE dt.id = qr_tbl
        ON CONFLICT (id) DO NOTHING;

        UPDATE dining_tables
           SET live_status = 'ordered', live_since = now() - interval '20 minutes',
               live_party_size = 3, live_reservation_id = res_seated
         WHERE id = qr_tbl;

        INSERT INTO dinein_qr_sessions (id, merchant_id, table_id, reservation_id, user_id, session_token, status, started_at)
        VALUES (qr_sess, m, qr_tbl, res_seated, 'd1d1d1d1-0000-4000-8000-000000000201', 'DEMOQRSESSION01', 'active', now() - interval '20 minutes')
        ON CONFLICT (id) DO NOTHING;

        -- round 1: drinks, already served
        INSERT INTO dinein_qr_rounds (id, session_id, round_number, items, subtotal, status, locked_by, locked_at, created_at)
        VALUES ('f4000000-0000-4000-8000-000000000002'::uuid, qr_sess, 1,
                '[{"name":"Mojito","name_bn":"মোহিতো","qty":2,"unit_price":180},{"name":"Nachos","name_bn":"নাচোস","qty":1,"unit_price":220}]'::jsonb,
                580, 'served', NULL, NULL, now() - interval '18 minutes')
        ON CONFLICT (id) DO NOTHING;

        -- round 2: starters, kitchen is on it
        INSERT INTO dinein_qr_rounds (id, session_id, round_number, items, subtotal, status, created_at)
        VALUES ('f4000000-0000-4000-8000-000000000003'::uuid, qr_sess, 2,
                '[{"name":"Chicken Pakora","name_bn":"চিকেন পাকোড়া","qty":1,"unit_price":280}]'::jsonb,
                280, 'preparing', now() - interval '6 minutes')
        ON CONFLICT (id) DO NOTHING;

        -- round 3: a round staff already locked (demonstrates the waiter-PIN unlock flow)
        INSERT INTO dinein_qr_rounds (id, session_id, round_number, items, subtotal, status, locked_by, locked_at, created_at)
        VALUES ('f4000000-0000-4000-8000-000000000004'::uuid, qr_sess, 3,
                '[{"name":"Mango Juice","name_bn":"আম জুস","qty":3,"unit_price":120}]'::jsonb,
                360, 'locked', 'Karim (Waiter)', now() - interval '2 minutes', now() - interval '3 minutes')
        ON CONFLICT (id) DO NOTHING;
    END IF;

    -- ── a finished visit with a review the merchant has replied to ──
    INSERT INTO table_reservations (id, merchant_id, user_id, guest_name, guest_phone, party_size,
        reservation_time, booking_type, notes, status, qr_token, table_ids, table_code, duration_min, review_requested)
    VALUES (res_past, m, 'd1d1d1d1-0000-4000-8000-000000000202', 'Nusrat Jahan', '+8801900000202', 2,
            now() - interval '3 days', 'dine_in', NULL, 'completed', 'RES-DEMO0004', '{}'::uuid[], NULL, 60, true)
    ON CONFLICT (id) DO NOTHING;

    INSERT INTO dinein_reviews (id, reservation_id, merchant_id, user_id, overall_rating, food_rating,
        service_rating, ambience_rating, comment, merchant_reply, replied_at)
    VALUES (review_id, res_past, m, 'd1d1d1d1-0000-4000-8000-000000000202', 5, 5, 4, 5,
            'Biriyani ছিল অসাধারণ! সার্ভিসও দ্রুত ছিল।',
            'ধন্যবাদ Nusrat! আবার আসবেন।', now() - interval '2 days')
    ON CONFLICT (id) DO NOTHING;

    RAISE NOTICE 'Demo pre-order/group-order/QR-session/review data ready for merchant %', m;
END $$;
