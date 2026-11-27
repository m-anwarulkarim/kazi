-- Enable Cash on Delivery (cod) across all configured countries (BD, GB, US, and any future markets).
UPDATE countries
SET config = jsonb_set(
    COALESCE(config, '{}'::jsonb),
    '{payment_methods}',
    (
        CASE
            WHEN jsonb_typeof(COALESCE(config, '{}'::jsonb)->'payment_methods') = 'array'
                THEN CASE
                    WHEN (COALESCE(config, '{}'::jsonb)->'payment_methods') @> '["cod"]'::jsonb
                        THEN config->'payment_methods'
                    ELSE '["cod"]'::jsonb || (config->'payment_methods')
                END
            ELSE '["cod","card","stripe","apple_pay","google_pay","wallet"]'::jsonb
        END
    ),
    true
);

INSERT INTO system_settings (key, value)
VALUES ('payment-methods.cod_enabled', 'true'::jsonb)
ON CONFLICT (key) DO UPDATE SET value = 'true'::jsonb;
