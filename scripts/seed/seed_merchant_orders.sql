-- Interactive Sample Orders for Haq Plus Merchant
-- Merchant: 119d0f54-f48a-47e3-a3a2-84e9b37d51b9
-- Customer: 5e596fae-b03f-4452-9ccf-eb622c53e397 (Kazi Mishu)
-- Driver:   f4497487-1279-4e17-861f-2139c3fa6018 (Online Rider)

-- 1. Pending Order (Waiting for merchant action: Accept / Reject)
INSERT INTO orders (
  id, order_number, user_id, merchant_id, status, order_type, payment_status, payment_method,
  delivery_address, subtotal, delivery_fee, total_amount, country_code, currency, dropoff_mode, created_at, updated_at
) VALUES (
  '22222222-2222-4222-8222-222222222201',
  'ORD-20261130-1001',
  '5e596fae-b03f-4452-9ccf-eb622c53e397',
  '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
  'pending',
  'delivery',
  'pending',
  'cod',
  'Road 4, Domar Bazar, Nilphamari',
  51000, 3000, 54000, 'BD', 'BDT', 'meet_at_door',
  NOW() - INTERVAL '5 minutes', NOW() - INTERVAL '5 minutes'
) ON CONFLICT (id, created_at) DO NOTHING;

INSERT INTO order_items (id, order_id, product_id, product_name, quantity, unit_price, total_price, status, created_at)
VALUES
  ('33333333-3333-4333-8333-333333333301', '22222222-2222-4222-8222-222222222201', '11111111-1111-4111-8111-111111111101', 'Shahi Mutton Kacchi', 1, 45000, 45000, 'pending', NOW() - INTERVAL '5 minutes'),
  ('33333333-3333-4333-8333-333333333302', '22222222-2222-4222-8222-222222222201', '11111111-1111-4111-8111-111111111107', 'Traditional Cold Shahi Borhani', 1, 6000, 6000, 'pending', NOW() - INTERVAL '5 minutes')
ON CONFLICT (id) DO NOTHING;

-- 2. Preparing Order (Kitchen is cooking - merchant can mark ready)
INSERT INTO orders (
  id, order_number, user_id, merchant_id, status, order_type, payment_status, payment_method,
  delivery_address, subtotal, delivery_fee, total_amount, country_code, currency, dropoff_mode, created_at, updated_at
) VALUES (
  '22222222-2222-4222-8222-222222222202',
  'ORD-20261130-1002',
  '5e596fae-b03f-4452-9ccf-eb622c53e397',
  '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
  'preparing',
  'delivery',
  'paid',
  'bkash',
  'Station Road, Domar, Nilphamari',
  28000, 3000, 31000, 'BD', 'BDT', 'meet_at_door',
  NOW() - INTERVAL '15 minutes', NOW() - INTERVAL '10 minutes'
) ON CONFLICT (id, created_at) DO NOTHING;

INSERT INTO order_items (id, order_id, product_id, product_name, quantity, unit_price, total_price, status, created_at)
VALUES
  ('33333333-3333-4333-8333-333333333303', '22222222-2222-4222-8222-222222222202', '11111111-1111-4111-8111-111111111104', 'Smoky BBQ Beef Burger', 1, 28000, 28000, 'preparing', NOW() - INTERVAL '15 minutes')
ON CONFLICT (id) DO NOTHING;

-- 3. Ready Order (Packaged, waiting for rider pickup)
INSERT INTO orders (
  id, order_number, user_id, merchant_id, driver_id, status, order_type, payment_status, payment_method,
  delivery_address, subtotal, delivery_fee, total_amount, country_code, currency, dropoff_mode, created_at, updated_at
) VALUES (
  '22222222-2222-4222-8222-222222222203',
  'ORD-20261130-1003',
  '5e596fae-b03f-4452-9ccf-eb622c53e397',
  '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
  'f4497487-1279-4e17-861f-2139c3fa6018',
  'ready',
  'delivery',
  'paid',
  'card',
  'College Road, Domar, Nilphamari',
  85000, 5000, 90000, 'BD', 'BDT', 'leave_at_door',
  NOW() - INTERVAL '30 minutes', NOW() - INTERVAL '5 minutes'
) ON CONFLICT (id, created_at) DO NOTHING;

INSERT INTO order_items (id, order_id, product_id, product_name, quantity, unit_price, total_price, status, created_at)
VALUES
  ('33333333-3333-4333-8333-333333333304', '22222222-2222-4222-8222-222222222203', '11111111-1111-4111-8111-111111111108', 'Japanese Teriyaki Salmon Bento Box', 1, 85000, 85000, 'ready', NOW() - INTERVAL '30 minutes')
ON CONFLICT (id) DO NOTHING;

-- 4. Delivered Order (Completed order providing live GMV and sales history)
INSERT INTO orders (
  id, order_number, user_id, merchant_id, driver_id, status, order_type, payment_status, payment_method,
  delivery_address, subtotal, delivery_fee, total_amount, country_code, currency, dropoff_mode, created_at, updated_at, delivered_at
) VALUES (
  '22222222-2222-4222-8222-222222222204',
  'ORD-20261130-1004',
  '5e596fae-b03f-4452-9ccf-eb622c53e397',
  '119d0f54-f48a-47e3-a3a2-84e9b37d51b9',
  'f4497487-1279-4e17-861f-2139c3fa6018',
  'delivered',
  'delivery',
  'paid',
  'bkash',
  'Hospital Road, Domar, Nilphamari',
  144000, 5000, 149000, 'BD', 'BDT', 'meet_at_door',
  NOW() - INTERVAL '2 hours', NOW() - INTERVAL '1 hour', NOW() - INTERVAL '1 hour'
) ON CONFLICT (id, created_at) DO NOTHING;

INSERT INTO order_items (id, order_id, product_id, product_name, quantity, unit_price, total_price, status, created_at)
VALUES
  ('33333333-3333-4333-8333-333333333305', '22222222-2222-4222-8222-222222222204', '11111111-1111-4111-8111-111111111109', 'Artisan Turkish Pistachio Baklava Tin', 1, 120000, 120000, 'ready', NOW() - INTERVAL '2 hours'),
  ('33333333-3333-4333-8333-333333333306', '22222222-2222-4222-8222-222222222204', '11111111-1111-4111-8111-111111111102', 'Old Dhaka Beef Tehari', 1, 24000, 24000, 'ready', NOW() - INTERVAL '2 hours')
ON CONFLICT (id) DO NOTHING;
