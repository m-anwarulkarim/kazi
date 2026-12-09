-- Rider cashout/payout methods and preset amounts are country-specific (mobile financial
-- services like bKash/Nagad/Rocket only exist in BD; GB/US riders cash out to bank/wallet
-- only), and preset amounts are denominated in the country's own currency. Store both under
-- the existing countries.config jsonb so the frontend can read them the same way it already
-- reads payment_methods/local_payment_methods etc.
UPDATE countries
SET config = jsonb_set(
    jsonb_set(
        COALESCE(config, '{}'::jsonb),
        '{rider_payout_methods}',
        '["bkash","nagad","rocket","bank","wallet"]'::jsonb
    ),
    '{cashout_presets}',
    '[100,500,1000,2000]'::jsonb
)
WHERE code = 'BD';

UPDATE countries
SET config = jsonb_set(
    jsonb_set(
        COALESCE(config, '{}'::jsonb),
        '{rider_payout_methods}',
        '["bank","wallet"]'::jsonb
    ),
    '{cashout_presets}',
    '[10,25,50,100]'::jsonb
)
WHERE code IN ('GB', 'US');

-- Any other/future country not explicitly seeded above still gets a safe default
-- (bank + in-app wallet only, no country-specific MFS assumed) rather than silently
-- falling back to BD's bKash/Nagad/Rocket set.
UPDATE countries
SET config = jsonb_set(
    jsonb_set(
        COALESCE(config, '{}'::jsonb),
        '{rider_payout_methods}',
        '["bank","wallet"]'::jsonb
    ),
    '{cashout_presets}',
    '[10,25,50,100]'::jsonb
)
WHERE code NOT IN ('BD', 'GB', 'US')
  AND NOT (config ? 'rider_payout_methods');
