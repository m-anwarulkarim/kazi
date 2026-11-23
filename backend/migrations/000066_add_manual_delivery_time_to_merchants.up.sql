-- 000066_add_manual_delivery_time_to_merchants.up.sql
ALTER TABLE merchants 
ADD COLUMN IF NOT EXISTS manual_delivery_time_min INTEGER,
ADD COLUMN IF NOT EXISTS manual_delivery_time_max INTEGER;
