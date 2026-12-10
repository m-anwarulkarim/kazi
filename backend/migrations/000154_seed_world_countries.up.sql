-- 000154_seed_world_countries.up.sql
-- Idempotently seed 60+ prominent world countries (is_active = false by default)
-- so Super Admin can activate any market with 1 click without overwriting existing BD/GB/US rows.
BEGIN;

-- Ensure US has default tax_rules if currently empty
UPDATE countries
SET tax_rules = '{"vat_pct": 0, "label": "Sales Tax", "tax_inclusive": false}'::jsonb,
    updated_at = now()
WHERE code = 'US'
  AND (tax_rules IS NULL OR tax_rules = '{}'::jsonb);

INSERT INTO countries (
  code, name, currency, currency_code, currency_symbol, phone_code,
  distance_unit, tax_rules, default_lat, default_lng, default_locale, timezone, is_active, config
)
VALUES
  -- Middle East (10)
  ('AE', 'United Arab Emirates', 'AED', 'AED', 'د.إ', '+971', 'km', '{"vat_pct":5,"label":"VAT","tax_inclusive":true}'::jsonb, 25.2048, 55.2708, 'en', 'Asia/Dubai', false, '{}'::jsonb),
  ('SA', 'Saudi Arabia', 'SAR', 'SAR', 'ر.س', '+966', 'km', '{"vat_pct":15,"label":"VAT","tax_inclusive":true}'::jsonb, 24.7136, 46.6753, 'ar', 'Asia/Riyadh', false, '{}'::jsonb),
  ('QA', 'Qatar', 'QAR', 'QAR', 'ر.ق', '+974', 'km', '{"vat_pct":0,"label":"VAT","tax_inclusive":true}'::jsonb, 25.2854, 51.5310, 'ar', 'Asia/Qatar', false, '{}'::jsonb),
  ('KW', 'Kuwait', 'KWD', 'KWD', 'د.ك', '+965', 'km', '{"vat_pct":0,"label":"VAT","tax_inclusive":true}'::jsonb, 29.3759, 47.9774, 'ar', 'Asia/Kuwait', false, '{}'::jsonb),
  ('OM', 'Oman', 'OMR', 'OMR', 'ر.ع.', '+968', 'km', '{"vat_pct":5,"label":"VAT","tax_inclusive":true}'::jsonb, 23.5880, 58.3829, 'ar', 'Asia/Muscat', false, '{}'::jsonb),
  ('BH', 'Bahrain', 'BHD', 'BHD', '.د.ب', '+973', 'km', '{"vat_pct":10,"label":"VAT","tax_inclusive":true}'::jsonb, 26.2285, 50.5860, 'ar', 'Asia/Bahrain', false, '{}'::jsonb),
  ('JO', 'Jordan', 'JOD', 'JOD', 'د.ا', '+962', 'km', '{"vat_pct":16,"label":"GST","tax_inclusive":true}'::jsonb, 31.9454, 35.9284, 'ar', 'Asia/Amman', false, '{}'::jsonb),
  ('LB', 'Lebanon', 'LBP', 'LBP', 'ل.ل', '+961', 'km', '{"vat_pct":11,"label":"VAT","tax_inclusive":true}'::jsonb, 33.8938, 35.5018, 'ar', 'Asia/Beirut', false, '{}'::jsonb),
  ('EG', 'Egypt', 'EGP', 'EGP', 'E£', '+20', 'km', '{"vat_pct":14,"label":"VAT","tax_inclusive":true}'::jsonb, 30.0444, 31.2357, 'ar', 'Africa/Cairo', false, '{}'::jsonb),
  ('TR', 'Turkey', 'TRY', 'TRY', '₺', '+90', 'km', '{"vat_pct":20,"label":"KDV","tax_inclusive":true}'::jsonb, 41.0082, 28.9784, 'en', 'Europe/Istanbul', false, '{}'::jsonb),

  -- South, Southeast & East Asia (14)
  ('IN', 'India', 'INR', 'INR', '₹', '+91', 'km', '{"vat_pct":18,"label":"GST","tax_inclusive":true}'::jsonb, 28.6139, 77.2090, 'en', 'Asia/Kolkata', false, '{}'::jsonb),
  ('PK', 'Pakistan', 'PKR', 'PKR', '₨', '+92', 'km', '{"vat_pct":18,"label":"GST","tax_inclusive":true}'::jsonb, 31.5204, 74.3587, 'en', 'Asia/Karachi', false, '{}'::jsonb),
  ('NP', 'Nepal', 'NPR', 'NPR', 'रू', '+977', 'km', '{"vat_pct":13,"label":"VAT","tax_inclusive":true}'::jsonb, 27.7172, 85.3240, 'en', 'Asia/Kathmandu', false, '{}'::jsonb),
  ('LK', 'Sri Lanka', 'LKR', 'LKR', 'Rs', '+94', 'km', '{"vat_pct":18,"label":"VAT","tax_inclusive":true}'::jsonb, 6.9271, 79.8612, 'en', 'Asia/Colombo', false, '{}'::jsonb),
  ('MY', 'Malaysia', 'MYR', 'MYR', 'RM', '+60', 'km', '{"vat_pct":6,"label":"SST","tax_inclusive":true}'::jsonb, 3.1390, 101.6869, 'en', 'Asia/Kuala_Lumpur', false, '{}'::jsonb),
  ('SG', 'Singapore', 'SGD', 'SGD', 'S$', '+65', 'km', '{"vat_pct":9,"label":"GST","tax_inclusive":true}'::jsonb, 1.3521, 103.8198, 'en', 'Asia/Singapore', false, '{}'::jsonb),
  ('ID', 'Indonesia', 'IDR', 'IDR', 'Rp', '+62', 'km', '{"vat_pct":11,"label":"PPN","tax_inclusive":true}'::jsonb, -6.2088, 106.8456, 'en', 'Asia/Jakarta', false, '{}'::jsonb),
  ('TH', 'Thailand', 'THB', 'THB', '฿', '+66', 'km', '{"vat_pct":7,"label":"VAT","tax_inclusive":true}'::jsonb, 13.7563, 100.5018, 'en', 'Asia/Bangkok', false, '{}'::jsonb),
  ('VN', 'Vietnam', 'VND', 'VND', '₫', '+84', 'km', '{"vat_pct":10,"label":"VAT","tax_inclusive":true}'::jsonb, 21.0278, 105.8342, 'en', 'Asia/Ho_Chi_Minh', false, '{}'::jsonb),
  ('PH', 'Philippines', 'PHP', 'PHP', '₱', '+63', 'km', '{"vat_pct":12,"label":"VAT","tax_inclusive":true}'::jsonb, 14.5995, 120.9842, 'en', 'Asia/Manila', false, '{}'::jsonb),
  ('JP', 'Japan', 'JPY', 'JPY', '¥', '+81', 'km', '{"vat_pct":10,"label":"Consumption Tax","tax_inclusive":true}'::jsonb, 35.6762, 139.6503, 'en', 'Asia/Tokyo', false, '{}'::jsonb),
  ('KR', 'South Korea', 'KRW', 'KRW', '₩', '+82', 'km', '{"vat_pct":10,"label":"VAT","tax_inclusive":true}'::jsonb, 37.5665, 126.9780, 'en', 'Asia/Seoul', false, '{}'::jsonb),
  ('CN', 'China', 'CNY', 'CNY', '¥', '+86', 'km', '{"vat_pct":13,"label":"VAT","tax_inclusive":true}'::jsonb, 39.9042, 116.4074, 'zh', 'Asia/Shanghai', false, '{}'::jsonb),
  ('HK', 'Hong Kong', 'HKD', 'HKD', 'HK$', '+852', 'km', '{"vat_pct":0,"label":"Tax","tax_inclusive":true}'::jsonb, 22.3193, 114.1694, 'en', 'Asia/Hong_Kong', false, '{}'::jsonb),

  -- Europe (19)
  ('DE', 'Germany', 'EUR', 'EUR', '€', '+49', 'km', '{"vat_pct":19,"label":"MwSt","tax_inclusive":true}'::jsonb, 52.5200, 13.4050, 'en', 'Europe/Berlin', false, '{}'::jsonb),
  ('FR', 'France', 'EUR', 'EUR', '€', '+33', 'km', '{"vat_pct":20,"label":"TVA","tax_inclusive":true}'::jsonb, 48.8566, 2.3522, 'en', 'Europe/Paris', false, '{}'::jsonb),
  ('IT', 'Italy', 'EUR', 'EUR', '€', '+39', 'km', '{"vat_pct":22,"label":"IVA","tax_inclusive":true}'::jsonb, 41.9028, 12.4964, 'en', 'Europe/Rome', false, '{}'::jsonb),
  ('ES', 'Spain', 'EUR', 'EUR', '€', '+34', 'km', '{"vat_pct":21,"label":"IVA","tax_inclusive":true}'::jsonb, 40.4168, -3.7038, 'en', 'Europe/Madrid', false, '{}'::jsonb),
  ('NL', 'Netherlands', 'EUR', 'EUR', '€', '+31', 'km', '{"vat_pct":21,"label":"BTW","tax_inclusive":true}'::jsonb, 52.3676, 4.9041, 'en', 'Europe/Amsterdam', false, '{}'::jsonb),
  ('BE', 'Belgium', 'EUR', 'EUR', '€', '+32', 'km', '{"vat_pct":21,"label":"VAT","tax_inclusive":true}'::jsonb, 50.8503, 4.3517, 'en', 'Europe/Brussels', false, '{}'::jsonb),
  ('CH', 'Switzerland', 'CHF', 'CHF', 'CHF', '+41', 'km', '{"vat_pct":8.1,"label":"VAT","tax_inclusive":true}'::jsonb, 47.3769, 8.5417, 'en', 'Europe/Zurich', false, '{}'::jsonb),
  ('AT', 'Austria', 'EUR', 'EUR', '€', '+43', 'km', '{"vat_pct":20,"label":"VAT","tax_inclusive":true}'::jsonb, 48.2082, 16.3738, 'en', 'Europe/Vienna', false, '{}'::jsonb),
  ('SE', 'Sweden', 'SEK', 'SEK', 'kr', '+46', 'km', '{"vat_pct":25,"label":"Moms","tax_inclusive":true}'::jsonb, 59.3293, 18.0686, 'en', 'Europe/Stockholm', false, '{}'::jsonb),
  ('NO', 'Norway', 'NOK', 'NOK', 'kr', '+47', 'km', '{"vat_pct":25,"label":"MVA","tax_inclusive":true}'::jsonb, 59.9139, 10.7522, 'en', 'Europe/Oslo', false, '{}'::jsonb),
  ('DK', 'Denmark', 'DKK', 'DKK', 'kr', '+45', 'km', '{"vat_pct":25,"label":"Moms","tax_inclusive":true}'::jsonb, 55.6761, 12.5683, 'en', 'Europe/Copenhagen', false, '{}'::jsonb),
  ('FI', 'Finland', 'EUR', 'EUR', '€', '+358', 'km', '{"vat_pct":25.5,"label":"ALV","tax_inclusive":true}'::jsonb, 60.1699, 24.9384, 'en', 'Europe/Helsinki', false, '{}'::jsonb),
  ('IE', 'Ireland', 'EUR', 'EUR', '€', '+353', 'km', '{"vat_pct":23,"label":"VAT","tax_inclusive":true}'::jsonb, 53.3498, -6.2603, 'en', 'Europe/Dublin', false, '{}'::jsonb),
  ('PT', 'Portugal', 'EUR', 'EUR', '€', '+351', 'km', '{"vat_pct":23,"label":"IVA","tax_inclusive":true}'::jsonb, 38.7223, -9.1393, 'en', 'Europe/Lisbon', false, '{}'::jsonb),
  ('PL', 'Poland', 'PLN', 'PLN', 'zł', '+48', 'km', '{"vat_pct":23,"label":"VAT","tax_inclusive":true}'::jsonb, 52.2297, 21.0122, 'en', 'Europe/Warsaw', false, '{}'::jsonb),
  ('GR', 'Greece', 'EUR', 'EUR', '€', '+30', 'km', '{"vat_pct":24,"label":"VAT","tax_inclusive":true}'::jsonb, 37.9838, 23.7275, 'en', 'Europe/Athens', false, '{}'::jsonb),
  ('CZ', 'Czechia', 'CZK', 'CZK', 'Kč', '+420', 'km', '{"vat_pct":21,"label":"DPH","tax_inclusive":true}'::jsonb, 50.0755, 14.4378, 'en', 'Europe/Prague', false, '{}'::jsonb),
  ('RO', 'Romania', 'RON', 'RON', 'lei', '+40', 'km', '{"vat_pct":19,"label":"TVA","tax_inclusive":true}'::jsonb, 44.4268, 26.1025, 'en', 'Europe/Bucharest', false, '{}'::jsonb),
  ('HU', 'Hungary', 'HUF', 'HUF', 'Ft', '+36', 'km', '{"vat_pct":27,"label":"ÁFA","tax_inclusive":true}'::jsonb, 47.4979, 19.0402, 'en', 'Europe/Budapest', false, '{}'::jsonb),

  -- Americas & Oceania (8)
  ('CA', 'Canada', 'CAD', 'CAD', 'C$', '+1', 'km', '{"vat_pct":5,"label":"GST","tax_inclusive":false}'::jsonb, 43.6532, -79.3832, 'en', 'America/Toronto', false, '{}'::jsonb),
  ('AU', 'Australia', 'AUD', 'AUD', 'A$', '+61', 'km', '{"vat_pct":10,"label":"GST","tax_inclusive":true}'::jsonb, -33.8688, 151.2093, 'en', 'Australia/Sydney', false, '{}'::jsonb),
  ('NZ', 'New Zealand', 'NZD', 'NZD', 'NZ$', '+64', 'km', '{"vat_pct":15,"label":"GST","tax_inclusive":true}'::jsonb, -36.8485, 174.7633, 'en', 'Pacific/Auckland', false, '{}'::jsonb),
  ('MX', 'Mexico', 'MXN', 'MXN', '$', '+52', 'km', '{"vat_pct":16,"label":"IVA","tax_inclusive":true}'::jsonb, 19.4326, -99.1332, 'en', 'America/Mexico_City', false, '{}'::jsonb),
  ('BR', 'Brazil', 'BRL', 'BRL', 'R$', '+55', 'km', '{"vat_pct":17,"label":"ICMS","tax_inclusive":true}'::jsonb, -23.5505, -46.6333, 'en', 'America/Sao_Paulo', false, '{}'::jsonb),
  ('AR', 'Argentina', 'ARS', 'ARS', '$', '+54', 'km', '{"vat_pct":21,"label":"IVA","tax_inclusive":true}'::jsonb, -34.6037, -58.3816, 'en', 'America/Argentina/Buenos_Aires', false, '{}'::jsonb),
  ('CL', 'Chile', 'CLP', 'CLP', '$', '+56', 'km', '{"vat_pct":19,"label":"IVA","tax_inclusive":true}'::jsonb, -33.4489, -70.6693, 'en', 'America/Santiago', false, '{}'::jsonb),
  ('CO', 'Colombia', 'COP', 'COP', '$', '+57', 'km', '{"vat_pct":19,"label":"IVA","tax_inclusive":true}'::jsonb, 4.7110, -74.0721, 'en', 'America/Bogota', false, '{}'::jsonb),

  -- Africa (6)
  ('NG', 'Nigeria', 'NGN', 'NGN', '₦', '+234', 'km', '{"vat_pct":7.5,"label":"VAT","tax_inclusive":true}'::jsonb, 6.5244, 3.3792, 'en', 'Africa/Lagos', false, '{}'::jsonb),
  ('KE', 'Kenya', 'KES', 'KES', 'KSh', '+254', 'km', '{"vat_pct":16,"label":"VAT","tax_inclusive":true}'::jsonb, -1.2921, 36.8219, 'en', 'Africa/Nairobi', false, '{}'::jsonb),
  ('ZA', 'South Africa', 'ZAR', 'ZAR', 'R', '+27', 'km', '{"vat_pct":15,"label":"VAT","tax_inclusive":true}'::jsonb, -26.2041, 28.0473, 'en', 'Africa/Johannesburg', false, '{}'::jsonb),
  ('GH', 'Ghana', 'GHS', 'GHS', '₵', '+233', 'km', '{"vat_pct":15,"label":"VAT","tax_inclusive":true}'::jsonb, 5.6037, -0.1870, 'en', 'Africa/Accra', false, '{}'::jsonb),
  ('MA', 'Morocco', 'MAD', 'MAD', 'د.م.', '+212', 'km', '{"vat_pct":20,"label":"TVA","tax_inclusive":true}'::jsonb, 33.5731, -7.5898, 'ar', 'Africa/Casablanca', false, '{}'::jsonb),
  ('TZ', 'Tanzania', 'TZS', 'TZS', 'TSh', '+255', 'km', '{"vat_pct":18,"label":"VAT","tax_inclusive":true}'::jsonb, -6.7924, 39.2083, 'en', 'Africa/Dar_es_Salaam', false, '{}'::jsonb)
ON CONFLICT (code) DO NOTHING;

COMMIT;
