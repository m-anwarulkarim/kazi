-- 000054_rider_capacity_settings.down.sql
DELETE FROM system_settings WHERE key IN (
    'order-settings.max_capacity_bike',
    'order-settings.max_capacity_bicycle',
    'order-settings.max_capacity_parcel',
    'order-settings.max_capacity_ride'
);
