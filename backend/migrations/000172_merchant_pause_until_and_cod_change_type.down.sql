DROP INDEX IF EXISTS idx_merchants_paused_until;
ALTER TABLE merchants DROP COLUMN IF EXISTS paused_until;
ALTER TABLE merchant_change_requests DROP CONSTRAINT IF EXISTS mcr_request_type_check;
ALTER TABLE merchant_change_requests ADD CONSTRAINT mcr_request_type_check CHECK (request_type IN ('profile', 'services', 'cuisines', 'scope'));
