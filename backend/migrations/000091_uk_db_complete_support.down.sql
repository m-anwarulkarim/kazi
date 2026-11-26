ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_payment_method_check;
ALTER TABLE orders
    ADD CONSTRAINT orders_payment_method_check
    CHECK ((payment_method)::text = ANY (ARRAY['card','wallet','bkash','nagad','cod','bnpl']::text[]));

ALTER TABLE merchant_payouts DROP CONSTRAINT IF EXISTS merchant_payouts_amount_check;
ALTER TABLE merchant_payouts
    ADD CONSTRAINT merchant_payouts_amount_check
    CHECK ((amount >= 5000) AND (fee >= 0) AND (net_amount >= 0) AND (net_amount <= amount));
