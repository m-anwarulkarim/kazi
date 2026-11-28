-- Add global shipping columns to merchants table
ALTER TABLE merchants ADD COLUMN IF NOT EXISTS shipping_preparation_days INT DEFAULT 3;
ALTER TABLE merchants ADD COLUMN IF NOT EXISTS global_shipping_enabled BOOLEAN DEFAULT FALSE;
ALTER TABLE merchants ADD COLUMN IF NOT EXISTS global_shipping_countries VARCHAR(2)[] DEFAULT '{}';
ALTER TABLE merchants ADD COLUMN IF NOT EXISTS shipping_policy TEXT;
