-- Add paypal to orders payment method constraint
ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_payment_method_check;
ALTER TABLE orders ADD CONSTRAINT orders_payment_method_check CHECK (
    payment_method::text = ANY (ARRAY[
        'card'::text, 'wallet'::text, 'bkash'::text, 'nagad'::text, 'rocket'::text,
        'cod'::text, 'bnpl'::text, 'stripe'::text, 'apple_pay'::text, 'google_pay'::text, 'paypal'::text
    ])
);

-- Update BD payment methods to support local & international categorization, and enable stripe/paypal
UPDATE countries
SET config = jsonb_set(
    jsonb_set(
        jsonb_set(
            COALESCE(config, '{}'::jsonb),
            '{payment_methods}',
            '["cod","bkash","nagad","rocket","card","wallet","bnpl","stripe","paypal"]'::jsonb
        ),
        '{local_payment_methods}',
        '["cod","bkash","nagad","rocket","card","wallet","bnpl"]'::jsonb
    ),
    '{international_payment_methods}',
    '["stripe","paypal"]'::jsonb
)
WHERE code = 'BD';

-- Update GB and US payment methods with local & international categorization
UPDATE countries
SET config = jsonb_set(
    jsonb_set(
        jsonb_set(
            COALESCE(config, '{}'::jsonb),
            '{payment_methods}',
            '["card","stripe","apple_pay","google_pay","wallet","cod","paypal"]'::jsonb
        ),
        '{local_payment_methods}',
        '["card","wallet","cod"]'::jsonb
    ),
    '{international_payment_methods}',
    '["stripe","apple_pay","google_pay","paypal"]'::jsonb
)
WHERE code IN ('GB', 'US');
