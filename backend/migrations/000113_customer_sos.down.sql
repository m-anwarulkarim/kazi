DROP TABLE IF EXISTS customer_sos_events;
ALTER TABLE users DROP COLUMN IF EXISTS emergency_contact_name;
ALTER TABLE users DROP COLUMN IF EXISTS emergency_contact_phone;
