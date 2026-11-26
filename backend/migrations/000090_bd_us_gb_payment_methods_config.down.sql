UPDATE countries
SET config = config - 'payment_methods'
WHERE code = 'BD';
