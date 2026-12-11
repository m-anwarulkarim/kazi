ALTER TABLE merchants ADD COLUMN IF NOT EXISTS paused_until TIMESTAMPTZ NULL;
CREATE INDEX IF NOT EXISTS idx_merchants_paused_until ON merchants(paused_until) WHERE paused_until IS NOT NULL;
ALTER TABLE merchant_change_requests DROP CONSTRAINT IF EXISTS mcr_request_type_check;
ALTER TABLE merchant_change_requests ADD CONSTRAINT mcr_request_type_check CHECK (request_type IN ('profile', 'services', 'cuisines', 'scope', 'cod'));
