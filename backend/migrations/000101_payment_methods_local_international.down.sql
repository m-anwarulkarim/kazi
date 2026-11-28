ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_payment_method_check;
ALTER TABLE orders ADD CONSTRAINT orders_payment_method_check CHECK (
    payment_method::text = ANY (ARRAY[
        'card'::text, 'wallet'::text, 'bkash'::text, 'nagad'::text, 'rocket'::text,
        'cod'::text, 'bnpl'::text, 'stripe'::text, 'apple_pay'::text, 'google_pay'::text
    ])
);

UPDATE countries
SET config = config - 'local_payment_methods' - 'international_payment_methods';
