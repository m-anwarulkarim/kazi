-- Backfill products.currency from their merchant's linked country currency
-- so UK/US/non-BD products reflect GBP/USD instead of defaulting to BDT.
UPDATE products p
SET currency = c.currency
FROM merchants m
JOIN countries c ON c.id = m.country_id
WHERE p.merchant_id = m.id
  AND m.country_id IS NOT NULL
  AND c.currency IS NOT NULL
  AND c.currency <> ''
  AND (p.currency IS NULL OR p.currency <> c.currency);
