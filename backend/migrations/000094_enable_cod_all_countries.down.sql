-- Revert adding 'cod' to non-BD markets if rolling back migration 094.
UPDATE countries
SET config = jsonb_set(
    COALESCE(config, '{}'::jsonb),
    '{payment_methods}',
    COALESCE(
        (
            SELECT jsonb_agg(elem)
            FROM jsonb_array_elements(config->'payment_methods') AS elem
            WHERE elem <> '"cod"'::jsonb
        ),
        '[]'::jsonb
    ),
    true
)
WHERE code <> 'BD'
  AND jsonb_typeof(COALESCE(config, '{}'::jsonb)->'payment_methods') = 'array';
