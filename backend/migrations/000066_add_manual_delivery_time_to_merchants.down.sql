-- 000066_add_manual_delivery_time_to_merchants.down.sql
ALTER TABLE merchants 
DROP COLUMN IF EXISTS manual_delivery_time_min,
DROP COLUMN IF EXISTS manual_delivery_time_max;
