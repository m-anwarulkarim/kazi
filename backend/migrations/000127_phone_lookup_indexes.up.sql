-- Find a store or a customer by the phone number a call came from (call-centre style lookup).
CREATE INDEX IF NOT EXISTS idx_merchants_phone ON merchants (phone) WHERE phone IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_merchants_phone_digits ON merchants ((regexp_replace(phone, '[^0-9]', '', 'g'))) WHERE phone IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_users_phone_digits ON users ((regexp_replace(phone, '[^0-9]', '', 'g'))) WHERE phone IS NOT NULL;
