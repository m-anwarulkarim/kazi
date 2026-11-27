ALTER TABLE orders DROP COLUMN IF EXISTS total_amount_adjusted_by;
ALTER TABLE orders DROP COLUMN IF EXISTS total_amount_adjusted_at;
ALTER TABLE orders DROP COLUMN IF EXISTS customer_phone_override;
ALTER TABLE orders DROP COLUMN IF EXISTS customer_name_override;
