DROP TABLE IF EXISTS batch_delivery_items;
DROP TABLE IF EXISTS batch_delivery_groups;
DROP TABLE IF EXISTS demand_heatmap_snapshots;
DROP TABLE IF EXISTS driver_cashout_requests;
DROP TABLE IF EXISTS driver_incentive_progress;
DROP TABLE IF EXISTS driver_incentive_rules;
DROP TABLE IF EXISTS driver_sos_events;
DROP TABLE IF EXISTS driver_onboarding_applications;
DROP TABLE IF EXISTS ride_trips;

ALTER TABLE driver_earnings DROP COLUMN IF EXISTS surge_bonus;
