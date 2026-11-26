-- Ensure BD has explicit payment_methods so Apple Pay / Google Pay / Stripe do not leak into BD checkout,
-- and ensure GB / US include stripe alongside card, apple_pay, google_pay, wallet.
UPDATE countries
SET config = jsonb_set(
    COALESCE(config, '{}'::jsonb),
    '{payment_methods}',
    '["cod","bkash","nagad","rocket","card","wallet","bnpl"]'::jsonb
)
WHERE code = 'BD'
  AND NOT (COALESCE(config, '{}'::jsonb) ? 'payment_methods');

UPDATE countries
SET config = jsonb_set(
    COALESCE(config, '{}'::jsonb),
    '{payment_methods}',
    '["card","stripe","apple_pay","google_pay","wallet"]'::jsonb
)
WHERE code IN ('GB', 'US')
  AND NOT ((COALESCE(config, '{}'::jsonb)->'payment_methods') @> '["stripe"]'::jsonb);
