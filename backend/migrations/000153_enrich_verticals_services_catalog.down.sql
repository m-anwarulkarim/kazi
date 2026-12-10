-- 000153_enrich_verticals_services_catalog.down.sql
BEGIN;

DELETE FROM services
WHERE slug IN (
  'cafe', 'sweet_shop', 'meat_fish',
  'beauty_cosmetics', 'hardware_tools', 'flowers_gifts', 'pet_supplies', 'books_stationery',
  'diagnostic_lab', 'telehealth',
  'bike_ride', 'car_ride', 'airport_transfer',
  'express_courier', 'intercity_parcel',
  'home_cleaning', 'laundry', 'salon_spa', 'appliance_repair'
);

COMMIT;
