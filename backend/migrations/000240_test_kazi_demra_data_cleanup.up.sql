-- Normalize developer/demo identity and test addresses used by the active project data.
-- Idempotent: safe to run after the live data has already been corrected.

UPDATE users
SET email = 'kazi@gmail.com', full_name = 'Test Kazi'
WHERE id = '6094b68a-314f-4d92-8915-3578fdb0df9b';

UPDATE users
SET full_name = 'Test Kazi'
WHERE lower(coalesce(full_name, '')) LIKE '%anwarul%';

UPDATE merchants
SET full_address = 'ডেমরা, ঢাকা'
WHERE lower(coalesce(full_address, '')) LIKE '%rangpur%'
   OR full_address LIKE '%রংপুর%';

UPDATE merchant_onboarding_applications
SET full_address = 'ডেমরা, ঢাকা', latitude = 23.7350, longitude = 90.4350
WHERE lower(coalesce(full_address, '')) LIKE '%rangpur%'
   OR full_address LIKE '%রংপুর%';

UPDATE orders
SET delivery_address = 'ডেমরা, ঢাকা'
WHERE lower(coalesce(delivery_address, '')) LIKE '%rangpur%'
   OR delivery_address LIKE '%রংপুর%';

UPDATE ride_trips
SET pickup_address = 'ডেমরা, ঢাকা', dropoff_address = 'ডেমরা, ঢাকা'
WHERE lower(coalesce(pickup_address, '') || ' ' || coalesce(dropoff_address, '')) LIKE '%rangpur%'
   OR (coalesce(pickup_address, '') || ' ' || coalesce(dropoff_address, '')) LIKE '%রংপুর%';
