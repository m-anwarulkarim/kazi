-- 000054_rider_capacity_settings.up.sql
-- Seed default capacity settings for delivery riders by vehicle and service type.
-- Admin can customize these anytime via /admin/settings/order-settings.

INSERT INTO system_settings (id, key, value, setting_group, description, created_at, updated_at) VALUES
(gen_random_uuid(), 'order-settings.max_capacity_bike', '3', 'order-settings', 'Maximum concurrent active orders for bike riders', now(), now()),
(gen_random_uuid(), 'order-settings.max_capacity_bicycle', '2', 'order-settings', 'Maximum concurrent active orders for bicycle riders', now(), now()),
(gen_random_uuid(), 'order-settings.max_capacity_parcel', '5', 'order-settings', 'Maximum concurrent active parcels for parcel deliveries', now(), now()),
(gen_random_uuid(), 'order-settings.max_capacity_ride', '1', 'order-settings', 'Maximum concurrent active passengers for ride trips', now(), now())
ON CONFLICT (key) DO NOTHING;
