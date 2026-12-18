-- 000237_canonical_master_staples_and_trgm.up.sql
-- Idempotently seed canonical Restaurant, Pharmacy & Grocery Master Dictionary staples
-- so pg_trgm zero-token spelling guard resolves common typos locally in < 25ms.

INSERT INTO master_products (id, vertical, name, short_name, default_price, currency, is_active, created_at, updated_at)
SELECT gen_random_uuid(), v.vertical, v.name, v.short_name, v.default_price, v.currency, true, NOW(), NOW()
FROM (VALUES
    ('restaurant', 'Chicken Korma', 'CK', 995, 'GBP'),
    ('restaurant', 'Chicken Tikka Masala', 'CTM', 1095, 'GBP'),
    ('restaurant', 'Butter Chicken', 'BC', 1050, 'GBP'),
    ('restaurant', 'Chicken Dum Biryani', 'CDB', 1195, 'GBP'),
    ('restaurant', 'Mutton Kacchi Biryani', 'MKB', 1395, 'GBP'),
    ('restaurant', 'Lamb Rogan Josh', 'LRJ', 1150, 'GBP'),
    ('restaurant', 'Beef Bhuna', 'BB', 1150, 'GBP'),
    ('restaurant', 'Chicken Jalfrezi', 'CJ', 1050, 'GBP'),
    ('restaurant', 'Chicken Madras', 'CM', 1025, 'GBP'),
    ('restaurant', 'Lamb Vindaloo', 'LV', 1150, 'GBP'),
    ('restaurant', 'Prawn Curry', 'PC', 1195, 'GBP'),
    ('restaurant', 'Tandoori Chicken', 'TC', 995, 'GBP'),
    ('restaurant', 'Garlic Naan', 'GN', 325, 'GBP'),
    ('restaurant', 'Plain Naan', 'PN', 275, 'GBP'),
    ('restaurant', 'Peshwari Naan', 'PWN', 350, 'GBP'),
    ('restaurant', 'Pilau Rice', 'PR', 350, 'GBP'),
    ('restaurant', 'Steamed Basmati Rice', 'SBR', 295, 'GBP'),
    ('restaurant', 'Onion Bhaji', 'OB', 425, 'GBP'),
    ('restaurant', 'Vegetable Samosa', 'VS', 425, 'GBP'),
    ('restaurant', 'Saag Paneer', 'SP', 795, 'GBP'),
    ('restaurant', 'Tarka Daal', 'TD', 695, 'GBP'),
    ('restaurant', 'Mango Lassi', 'ML', 395, 'GBP'),
    ('restaurant', 'Margherita Pizza', 'MP', 995, 'GBP'),
    ('restaurant', 'Pepperoni Pizza', 'PP', 1195, 'GBP'),
    ('restaurant', 'Chicken Shawarma Wrap', 'CSW', 750, 'GBP'),
    ('pharmacy', 'Paracetamol 500mg', 'P500', 199, 'GBP'),
    ('pharmacy', 'Ibuprofen 400mg', 'I400', 249, 'GBP'),
    ('pharmacy', 'Omeprazole 20mg', 'O20', 499, 'GBP'),
    ('pharmacy', 'Cetirizine 10mg', 'C10', 299, 'GBP'),
    ('pharmacy', 'Vitamin D3 1000 IU', 'VD3', 599, 'GBP'),
    ('pharmacy', 'Oral Rehydration Salts', 'ORS', 349, 'GBP'),
    ('grocery_mart', 'Whole Milk 2L', 'WM2L', 165, 'GBP'),
    ('grocery_mart', 'Free Range Eggs 6 Pack', 'FRE6', 225, 'GBP'),
    ('grocery_mart', 'Basmati Rice 5kg', 'BR5K', 999, 'GBP')
) AS v(vertical, name, short_name, default_price, currency)
WHERE NOT EXISTS (
    SELECT 1 FROM master_products mp
    WHERE LOWER(TRIM(mp.name)) = LOWER(TRIM(v.name))
);
