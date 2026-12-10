-- Full editable profiles & addresses across Rider, Merchant, and Customer (idempotent)

ALTER TABLE drivers
    ADD COLUMN IF NOT EXISTS city_name VARCHAR(100),
    ADD COLUMN IF NOT EXISTS vehicle_brand VARCHAR(80),
    ADD COLUMN IF NOT EXISTS vehicle_model VARCHAR(80),
    ADD COLUMN IF NOT EXISTS vehicle_color VARCHAR(40);

ALTER TABLE merchants
    ADD COLUMN IF NOT EXISTS postcode VARCHAR(32),
    ADD COLUMN IF NOT EXISTS city_name VARCHAR(100),
    ADD COLUMN IF NOT EXISTS tax_id VARCHAR(100),
    ADD COLUMN IF NOT EXISTS owner_name VARCHAR(120);

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS next_of_kin_name VARCHAR(255),
    ADD COLUMN IF NOT EXISTS next_of_kin_phone VARCHAR(20);
