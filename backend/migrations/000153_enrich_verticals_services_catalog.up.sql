-- 000153_enrich_verticals_services_catalog.up.sql
-- Idempotently enrich the Vertical -> Service catalog with core SuperApp services
-- and ensure country_services enablement is cleanly populated (keeping UK-only services out of BD).
BEGIN;

INSERT INTO services (vertical_id, slug, name, name_bn, icon, sort_order, is_active, status)
SELECT v.id, x.slug, x.name, x.name_bn, x.icon, x.sort_order, true, 'active'
FROM (VALUES
  -- Food Delivery
  ('food_delivery',   'cafe',              'Cafe & Tea',            'ক্যাফে ও চা',           'coffee',        35),
  ('food_delivery',   'sweet_shop',        'Sweets & Desserts',     'মিষ্টি ও ডেজার্ট',       'cake',          40),
  ('food_delivery',   'meat_fish',         'Meat & Fish Market',    'মাছ ও মাংস',           'utensils',      45),
  -- Grocery & Retail
  ('grocery_retail',  'beauty_cosmetics',  'Beauty & Cosmetics',    'বিউটি ও কসমেটিক্স',     'sparkles',      45),
  ('grocery_retail',  'hardware_tools',    'Hardware & Tools',      'হার্ডওয়্যার ও টুলস',    'wrench',        55),
  ('grocery_retail',  'flowers_gifts',     'Flowers & Gifts',       'ফুল ও গিফট',           'gift',          65),
  ('grocery_retail',  'pet_supplies',      'Pet Supplies',          'পোষা প্রাণীর সামগ্রী',   'paw-print',     75),
  ('grocery_retail',  'books_stationery',  'Books & Stationery',    'বই ও স্টেশনারি',       'book-open',     80),
  -- Pharmacy & Health (mHealth)
  ('pharmacy_health', 'diagnostic_lab',    'Diagnostics & Lab Test','ডায়াগনস্টিক ও ল্যাব',   'stethoscope',   20),
  ('pharmacy_health', 'telehealth',        'Doctor / Telehealth',   'টেলিহেলথ ও ডাক্তার',    'heart-pulse',   30),
  -- Rides & Mobility
  ('rides_mobility',  'bike_ride',         'Bike Ride',             'বাইক রাইড',            'bike',          20),
  ('rides_mobility',  'car_ride',          'Car Ride',              'কার রাইড',             'car',           30),
  ('rides_mobility',  'airport_transfer',  'Airport Transfer',      'এয়ারপোর্ট ট্রান্সফার',  'plane',         40),
  -- Parcel & Courier
  ('parcel_courier',  'express_courier',   'Express Courier',       'এক্সপ্রেস কুরিয়ার',     'zap',           20),
  ('parcel_courier',  'intercity_parcel',  'Intercity Parcel',      'আন্তঃজেলা পার্সেল',     'truck',         30),
  -- Home Services
  ('home_services',   'home_cleaning',     'Home Cleaning',         'হোম ক্লিনিং',           'sparkles',      20),
  ('home_services',   'laundry',           'Laundry & Dry Cleaning','লন্ড্রি ও ড্রাই ক্লিনিং', 'shirt',         30),
  ('home_services',   'salon_spa',         'Salon & Spa',           'সেলুন ও স্পা',          'scissors',      40),
  ('home_services',   'appliance_repair',  'AC & Appliance Repair', 'এসি ও অ্যাপ্লায়েন্স',    'wrench',        50)
) AS x(vertical_slug, slug, name, name_bn, icon, sort_order)
JOIN verticals v ON v.slug = x.vertical_slug AND v.deleted_at IS NULL
ON CONFLICT (slug) DO NOTHING;

-- Enable general services for both BD and GB (skip UK-only slugs for BD)
INSERT INTO country_services (country_id, service_id, is_active, sort_order)
SELECT c.id, s.id, true, s.sort_order
FROM countries c
JOIN services s ON s.deleted_at IS NULL AND s.is_active = true
WHERE c.code = 'GB'
  AND s.slug IN (
    'super_store', 'convenience_store', 'corner_shop',
    'cafe', 'sweet_shop', 'meat_fish',
    'beauty_cosmetics', 'hardware_tools', 'flowers_gifts', 'pet_supplies', 'books_stationery',
    'diagnostic_lab', 'telehealth',
    'bike_ride', 'car_ride', 'airport_transfer',
    'express_courier', 'intercity_parcel',
    'home_cleaning', 'laundry', 'salon_spa', 'appliance_repair'
  )
ON CONFLICT (country_id, service_id) DO NOTHING;

INSERT INTO country_services (country_id, service_id, is_active, sort_order)
SELECT c.id, s.id, true, s.sort_order
FROM countries c
JOIN services s ON s.deleted_at IS NULL AND s.is_active = true
WHERE c.code = 'BD'
  AND s.slug IN (
    'super_store', 'convenience_store',
    'cafe', 'sweet_shop', 'meat_fish',
    'beauty_cosmetics', 'hardware_tools', 'flowers_gifts', 'pet_supplies', 'books_stationery',
    'diagnostic_lab', 'telehealth',
    'bike_ride', 'car_ride', 'airport_transfer',
    'express_courier', 'intercity_parcel',
    'home_cleaning', 'laundry', 'salon_spa', 'appliance_repair'
  )
ON CONFLICT (country_id, service_id) DO NOTHING;

-- Keep UK-only corner_shop & pound_store disabled in BD
INSERT INTO country_services (country_id, service_id, is_active, sort_order)
SELECT c.id, s.id, false, s.sort_order
FROM countries c
JOIN services s ON s.slug IN ('pound_store', 'corner_shop')
WHERE c.code = 'BD'
ON CONFLICT (country_id, service_id) DO UPDATE SET
  is_active  = false,
  updated_at = now();

COMMIT;
