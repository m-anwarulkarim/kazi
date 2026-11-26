-- 1. Allow UK / international payment methods (stripe, apple_pay, google_pay) on partitioned orders table.
ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_payment_method_check;
ALTER TABLE orders
    ADD CONSTRAINT orders_payment_method_check
    CHECK ((payment_method)::text = ANY (ARRAY[
        'card','wallet','bkash','nagad','rocket','cod','bnpl','stripe','apple_pay','google_pay'
    ]::text[]));

-- 2. Allow lower minor-unit payout floor (£5 = 500 pence) for UK/US merchant bank payouts
--    (service-layer rules still enforce BD ৳50 minimum cleanly).
ALTER TABLE merchant_payouts DROP CONSTRAINT IF EXISTS merchant_payouts_amount_check;
ALTER TABLE merchant_payouts
    ADD CONSTRAINT merchant_payouts_amount_check
    CHECK ((amount >= 500) AND (fee >= 0) AND (net_amount >= 0) AND (net_amount <= amount));

-- 3. Track country_code & currency cleanly on ride_trips, drivers, and driver_onboarding_applications.
ALTER TABLE ride_trips
    ADD COLUMN IF NOT EXISTS country_code VARCHAR(2) NOT NULL DEFAULT 'BD',
    ADD COLUMN IF NOT EXISTS currency     VARCHAR(3) NOT NULL DEFAULT 'BDT';

ALTER TABLE drivers
    ADD COLUMN IF NOT EXISTS country_id   UUID REFERENCES countries(id),
    ADD COLUMN IF NOT EXISTS country_code VARCHAR(2) NOT NULL DEFAULT 'BD';

ALTER TABLE driver_onboarding_applications
    ADD COLUMN IF NOT EXISTS country_code VARCHAR(2) NOT NULL DEFAULT 'BD';

-- 4. Seed active cities for UK (GB), US, and BD so /logistics/cities and rider onboarding work out of the box.
INSERT INTO cities (country_id, name, slug, timezone, is_active)
SELECT c.id, v.name, v.slug, v.tz, true
FROM (VALUES
    ('GB', 'London',     'london',     'Europe/London'),
    ('GB', 'Manchester', 'manchester', 'Europe/London'),
    ('GB', 'Birmingham', 'birmingham', 'Europe/London'),
    ('GB', 'Leeds',      'leeds',      'Europe/London'),
    ('GB', 'Edinburgh',  'edinburgh',  'Europe/London'),
    ('US', 'New York',      'new-york',      'America/New_York'),
    ('US', 'San Francisco', 'san-francisco', 'America/Los_Angeles'),
    ('US', 'Chicago',       'chicago',       'America/Chicago'),
    ('BD', 'Dhaka',      'dhaka',      'Asia/Dhaka'),
    ('BD', 'Chattogram', 'chattogram', 'Asia/Dhaka'),
    ('BD', 'Sylhet',     'sylhet',     'Asia/Dhaka'),
    ('BD', 'Rangpur',    'rangpur',    'Asia/Dhaka'),
    ('BD', 'Nilphamari', 'nilphamari', 'Asia/Dhaka')
) AS v(cc, name, slug, tz)
JOIN countries c ON c.code = v.cc
WHERE NOT EXISTS (SELECT 1 FROM cities ex WHERE ex.slug = v.slug);
