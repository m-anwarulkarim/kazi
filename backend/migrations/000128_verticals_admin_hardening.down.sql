DROP INDEX IF EXISTS idx_prescription_edit_logs_created;
DROP INDEX IF EXISTS idx_service_bookings_vertical_status_created;
ALTER TABLE service_bookings DROP COLUMN IF EXISTS cancel_reason;
