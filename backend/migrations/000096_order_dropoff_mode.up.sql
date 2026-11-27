-- Add dropoff_mode column to orders table
-- Values: meet_at_door (default), meet_outside, leave_at_door
ALTER TABLE orders ADD COLUMN IF NOT EXISTS dropoff_mode VARCHAR(20) NOT NULL DEFAULT 'meet_at_door';

-- Update the orders status CHECK constraint to include dropoff_mode validation
-- (using a separate check for clarity)
ALTER TABLE orders ADD CONSTRAINT chk_dropoff_mode
  CHECK (dropoff_mode IN ('meet_at_door', 'meet_outside', 'leave_at_door'));
