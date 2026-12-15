-- Migration 000224: Full Multi-Country Cities Directory (center_lat/center_lng),
-- Virtual Multi-Zone Store Visibility (merchant_service_zones), and UK Store Postcode Backfill.

-- 1. Add center coordinates to cities for instant map flyTo
ALTER TABLE cities
    ADD COLUMN IF NOT EXISTS center_lat DOUBLE PRECISION,
    ADD COLUMN IF NOT EXISTS center_lng DOUBLE PRECISION;

-- 2. Idempotently seed comprehensive multi-country cities directory
-- Helper: seed only when matching country exists in countries(code)
WITH seed_cities(country_code, name, slug, timezone, center_lat, center_lng) AS (
    VALUES
    -- United Kingdom (GB) — 27 cities & Greater London boroughs
    ('GB', 'London', 'london', 'Europe/London', 51.5074, -0.1278),
    ('GB', 'Romford', 'romford', 'Europe/London', 51.5758, 0.1829),
    ('GB', 'Ilford', 'ilford', 'Europe/London', 51.5590, 0.0741),
    ('GB', 'Croydon', 'croydon', 'Europe/London', 51.3762, -0.0982),
    ('GB', 'Kingston upon Thames', 'kingston-upon-thames', 'Europe/London', 51.4123, -0.3007),
    ('GB', 'Barking', 'barking', 'Europe/London', 51.5362, 0.0798),
    ('GB', 'Stratford', 'stratford', 'Europe/London', 51.5416, -0.0033),
    ('GB', 'Harrow', 'harrow', 'Europe/London', 51.5806, -0.3420),
    ('GB', 'Watford', 'watford', 'Europe/London', 51.6565, -0.3903),
    ('GB', 'Slough', 'slough', 'Europe/London', 51.5105, -0.5950),
    ('GB', 'Luton', 'luton', 'Europe/London', 51.8787, -0.4200),
    ('GB', 'Reading', 'reading', 'Europe/London', 51.4543, -0.9781),
    ('GB', 'Birmingham', 'birmingham', 'Europe/London', 52.4862, -1.8904),
    ('GB', 'Manchester', 'manchester', 'Europe/London', 53.4808, -2.2426),
    ('GB', 'Leeds', 'leeds', 'Europe/London', 53.8008, -1.5491),
    ('GB', 'Liverpool', 'liverpool', 'Europe/London', 53.4084, -2.9916),
    ('GB', 'Bristol', 'bristol', 'Europe/London', 51.4545, -2.5879),
    ('GB', 'Sheffield', 'sheffield', 'Europe/London', 53.3811, -1.4701),
    ('GB', 'Bradford', 'bradford', 'Europe/London', 53.7960, -1.7594),
    ('GB', 'Newcastle', 'newcastle', 'Europe/London', 54.9783, -1.6178),
    ('GB', 'Nottingham', 'nottingham', 'Europe/London', 52.9548, -1.1581),
    ('GB', 'Leicester', 'leicester', 'Europe/London', 52.6369, -1.1398),
    ('GB', 'Coventry', 'coventry', 'Europe/London', 52.4068, -1.5197),
    ('GB', 'Cardiff', 'cardiff', 'Europe/London', 51.4816, -3.1791),
    ('GB', 'Edinburgh', 'edinburgh', 'Europe/London', 55.9533, -3.1883),
    ('GB', 'Glasgow', 'glasgow', 'Europe/London', 55.8642, -4.2518),
    ('GB', 'Belfast', 'belfast', 'Europe/London', 54.5973, -5.9301),

    -- Bangladesh (BD) — All 64 districts + key hubs
    ('BD', 'Dhaka', 'dhaka', 'Asia/Dhaka', 23.8103, 90.4125),
    ('BD', 'Gazipur', 'gazipur', 'Asia/Dhaka', 23.9999, 90.4203),
    ('BD', 'Narayanganj', 'narayanganj', 'Asia/Dhaka', 23.6238, 90.5000),
    ('BD', 'Tangail', 'tangail', 'Asia/Dhaka', 24.2513, 89.9167),
    ('BD', 'Manikganj', 'manikganj', 'Asia/Dhaka', 23.8644, 90.0047),
    ('BD', 'Munshiganj', 'munshiganj', 'Asia/Dhaka', 23.5422, 90.5305),
    ('BD', 'Narsingdi', 'narsingdi', 'Asia/Dhaka', 23.9322, 90.7154),
    ('BD', 'Faridpur', 'faridpur', 'Asia/Dhaka', 23.6070, 89.8429),
    ('BD', 'Gopalganj', 'gopalganj', 'Asia/Dhaka', 23.0051, 89.8266),
    ('BD', 'Madaripur', 'madaripur', 'Asia/Dhaka', 23.1641, 90.1897),
    ('BD', 'Rajbari', 'rajbari', 'Asia/Dhaka', 23.7574, 89.6445),
    ('BD', 'Shariatpur', 'shariatpur', 'Asia/Dhaka', 23.2423, 90.4348),
    ('BD', 'Kishoreganj', 'kishoreganj', 'Asia/Dhaka', 24.4449, 90.7766),
    ('BD', 'Chattogram', 'chattogram', 'Asia/Dhaka', 22.3569, 91.7832),
    ('BD', 'Cox''s Bazar', 'coxs-bazar', 'Asia/Dhaka', 21.4272, 92.0058),
    ('BD', 'Cumilla', 'cumilla', 'Asia/Dhaka', 23.4607, 91.1809),
    ('BD', 'Brahmanbaria', 'brahmanbaria', 'Asia/Dhaka', 23.9571, 91.1119),
    ('BD', 'Chandpur', 'chandpur', 'Asia/Dhaka', 23.2333, 90.6713),
    ('BD', 'Feni', 'feni', 'Asia/Dhaka', 23.0159, 91.3976),
    ('BD', 'Lakshmipur', 'lakshmipur', 'Asia/Dhaka', 22.9425, 90.8412),
    ('BD', 'Noakhali', 'noakhali', 'Asia/Dhaka', 22.8696, 91.0994),
    ('BD', 'Bandarban', 'bandarban', 'Asia/Dhaka', 22.1953, 92.2184),
    ('BD', 'Khagrachhari', 'khagrachhari', 'Asia/Dhaka', 23.1193, 91.9847),
    ('BD', 'Rangamati', 'rangamati', 'Asia/Dhaka', 22.6533, 92.1789),
    ('BD', 'Sylhet', 'sylhet', 'Asia/Dhaka', 24.8949, 91.8687),
    ('BD', 'Moulvibazar', 'moulvibazar', 'Asia/Dhaka', 24.4829, 91.7774),
    ('BD', 'Habiganj', 'habiganj', 'Asia/Dhaka', 24.3745, 91.4155),
    ('BD', 'Sunamganj', 'sunamganj', 'Asia/Dhaka', 25.0658, 91.3950),
    ('BD', 'Rajshahi', 'rajshahi', 'Asia/Dhaka', 24.3745, 88.6042),
    ('BD', 'Bogura', 'bogura', 'Asia/Dhaka', 24.8465, 89.3777),
    ('BD', 'Pabna', 'pabna', 'Asia/Dhaka', 24.0064, 89.2372),
    ('BD', 'Sirajganj', 'sirajganj', 'Asia/Dhaka', 24.4534, 89.7007),
    ('BD', 'Naogaon', 'naogaon', 'Asia/Dhaka', 24.7936, 88.9318),
    ('BD', 'Natore', 'natore', 'Asia/Dhaka', 24.4206, 89.0003),
    ('BD', 'Chapainawabganj', 'chapainawabganj', 'Asia/Dhaka', 24.5965, 88.2775),
    ('BD', 'Joypurhat', 'joypurhat', 'Asia/Dhaka', 25.0968, 89.0227),
    ('BD', 'Khulna', 'khulna', 'Asia/Dhaka', 22.8456, 89.5403),
    ('BD', 'Jashore', 'jashore', 'Asia/Dhaka', 23.1664, 89.2081),
    ('BD', 'Satkhira', 'satkhira', 'Asia/Dhaka', 22.7185, 89.0705),
    ('BD', 'Bagerhat', 'bagerhat', 'Asia/Dhaka', 22.6516, 89.7859),
    ('BD', 'Kushtia', 'kushtia', 'Asia/Dhaka', 23.9013, 89.1205),
    ('BD', 'Jhenaidah', 'jhenaidah', 'Asia/Dhaka', 23.5448, 89.1539),
    ('BD', 'Magura', 'magura', 'Asia/Dhaka', 23.4873, 89.4199),
    ('BD', 'Narail', 'narail', 'Asia/Dhaka', 23.1725, 89.5127),
    ('BD', 'Chuadanga', 'chuadanga', 'Asia/Dhaka', 23.6402, 88.8418),
    ('BD', 'Meherpur', 'meherpur', 'Asia/Dhaka', 23.7622, 88.6318),
    ('BD', 'Barishal', 'barishal', 'Asia/Dhaka', 22.7010, 90.3535),
    ('BD', 'Patuakhali', 'patuakhali', 'Asia/Dhaka', 22.3596, 90.3299),
    ('BD', 'Bhola', 'bhola', 'Asia/Dhaka', 22.6859, 90.6482),
    ('BD', 'Pirojpur', 'pirojpur', 'Asia/Dhaka', 22.5841, 89.9720),
    ('BD', 'Jhalokati', 'jhalokati', 'Asia/Dhaka', 22.6406, 90.1987),
    ('BD', 'Barguna', 'barguna', 'Asia/Dhaka', 22.1592, 90.1256),
    ('BD', 'Rangpur', 'rangpur', 'Asia/Dhaka', 25.7439, 89.2752),
    ('BD', 'Dinajpur', 'dinajpur', 'Asia/Dhaka', 25.6279, 88.6332),
    ('BD', 'Nilphamari', 'nilphamari', 'Asia/Dhaka', 25.9318, 88.8475),
    ('BD', 'Panchagarh', 'panchagarh', 'Asia/Dhaka', 26.3354, 88.5517),
    ('BD', 'Thakurgaon', 'thakurgaon', 'Asia/Dhaka', 26.0337, 88.4617),
    ('BD', 'Kurigram', 'kurigram', 'Asia/Dhaka', 25.8054, 89.6362),
    ('BD', 'Lalmonirhat', 'lalmonirhat', 'Asia/Dhaka', 25.9923, 89.2847),
    ('BD', 'Gaibandha', 'gaibandha', 'Asia/Dhaka', 25.3288, 89.5281),
    ('BD', 'Mymensingh', 'mymensingh', 'Asia/Dhaka', 24.7471, 90.4203),
    ('BD', 'Jamalpur', 'jamalpur', 'Asia/Dhaka', 24.9375, 89.9378),
    ('BD', 'Netrokona', 'netrokona', 'Asia/Dhaka', 24.8709, 90.7279),
    ('BD', 'Sherpur', 'sherpur', 'Asia/Dhaka', 25.0205, 90.0153),
    -- BD key hubs
    ('BD', 'Domar', 'domar', 'Asia/Dhaka', 26.1044, 88.8354),
    ('BD', 'Debiganj', 'debiganj', 'Asia/Dhaka', 26.1200, 88.7600),
    ('BD', 'Savar', 'savar', 'Asia/Dhaka', 23.8583, 90.2667),
    ('BD', 'Saidpur', 'saidpur', 'Asia/Dhaka', 25.7787, 88.8974),
    ('BD', 'Tongi', 'tongi', 'Asia/Dhaka', 23.8915, 90.4023),
    ('BD', 'Keraniganj', 'keraniganj', 'Asia/Dhaka', 23.6945, 90.3510),

    -- United States (US)
    ('US', 'New York', 'new-york', 'America/New_York', 40.7128, -74.0060),
    ('US', 'Los Angeles', 'los-angeles', 'America/Los_Angeles', 34.0522, -118.2437),
    ('US', 'Chicago', 'chicago', 'America/Chicago', 41.8781, -87.6298),
    ('US', 'Houston', 'houston', 'America/Chicago', 29.7604, -95.3698),
    ('US', 'Miami', 'miami', 'America/New_York', 25.7617, -80.1918),
    ('US', 'San Francisco', 'san-francisco', 'America/Los_Angeles', 37.7749, -122.4194),
    ('US', 'Dallas', 'dallas', 'America/Chicago', 32.7767, -96.7970),
    ('US', 'Seattle', 'seattle', 'America/Los_Angeles', 47.6062, -122.3321),
    ('US', 'Boston', 'boston', 'America/New_York', 42.3601, -71.0589),
    ('US', 'Atlanta', 'atlanta', 'America/New_York', 33.7490, -84.3880),

    -- UAE (AE)
    ('AE', 'Dubai', 'dubai', 'Asia/Dubai', 25.2048, 55.2708),
    ('AE', 'Abu Dhabi', 'abu-dhabi', 'Asia/Dubai', 24.4539, 54.3773),
    ('AE', 'Sharjah', 'sharjah', 'Asia/Dubai', 25.3463, 55.4209),
    ('AE', 'Ajman', 'ajman', 'Asia/Dubai', 25.4052, 55.5136),

    -- Saudi Arabia (SA)
    ('SA', 'Riyadh', 'riyadh', 'Asia/Riyadh', 24.7136, 46.6753),
    ('SA', 'Jeddah', 'jeddah', 'Asia/Riyadh', 21.4858, 39.1925),
    ('SA', 'Dammam', 'dammam', 'Asia/Riyadh', 26.4207, 50.0888),
    ('SA', 'Makkah', 'makkah', 'Asia/Riyadh', 21.3891, 39.8579),
    ('SA', 'Madinah', 'madinah', 'Asia/Riyadh', 24.5247, 39.5692),

    -- Canada (CA)
    ('CA', 'Toronto', 'toronto', 'America/Toronto', 43.6532, -79.3832),
    ('CA', 'Vancouver', 'vancouver', 'America/Vancouver', 49.2827, -123.1207),
    ('CA', 'Montreal', 'montreal', 'America/Toronto', 45.5017, -73.5673),
    ('CA', 'Calgary', 'calgary', 'America/Edmonton', 51.0447, -114.0719),

    -- Australia (AU)
    ('AU', 'Sydney', 'sydney', 'Australia/Sydney', -33.8688, 151.2093),
    ('AU', 'Melbourne', 'melbourne', 'Australia/Melbourne', -37.8136, 144.9631),
    ('AU', 'Brisbane', 'brisbane', 'Australia/Brisbane', -27.4698, 153.0251),
    ('AU', 'Perth', 'perth', 'Australia/Perth', -31.9505, 115.8605)
)
INSERT INTO cities (country_id, name, slug, timezone, is_active, center_lat, center_lng)
SELECT c.id, s.name, s.slug, s.timezone, true, s.center_lat, s.center_lng
FROM seed_cities s
JOIN countries c ON UPPER(c.code) = s.country_code
ON CONFLICT (slug) DO UPDATE SET
    name = EXCLUDED.name,
    timezone = COALESCE(cities.timezone, EXCLUDED.timezone),
    is_active = true,
    center_lat = COALESCE(cities.center_lat, EXCLUDED.center_lat),
    center_lng = COALESCE(cities.center_lng, EXCLUDED.center_lng);

-- 3. Virtual Multi-Zone Store Visibility (merchant_service_zones)
CREATE TABLE IF NOT EXISTS merchant_service_zones (
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    zone_id UUID NOT NULL REFERENCES zones(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (merchant_id, zone_id)
);

CREATE INDEX IF NOT EXISTS idx_merchant_service_zones_zone_id
    ON merchant_service_zones (zone_id);

-- Backfill existing merchants' primary zone into merchant_service_zones
INSERT INTO merchant_service_zones (merchant_id, zone_id)
SELECT id, zone_id
FROM merchants
WHERE zone_id IS NOT NULL AND deleted_at IS NULL
ON CONFLICT (merchant_id, zone_id) DO NOTHING;

-- 4. Backfill missing UK postcodes on existing GB merchants where extractable from full_address
UPDATE merchants m
SET postcode = UPPER(TRIM((regexp_match(m.full_address, '\y([A-Za-z]{1,2}[0-9][A-Za-z0-9]?\s*[0-9][A-Za-z]{2})\y'))[1])),
    updated_at = now()
FROM countries c
WHERE m.country_id = c.id
  AND UPPER(c.code) = 'GB'
  AND COALESCE(TRIM(m.postcode), '') = ''
  AND m.full_address ~* '\y[A-Za-z]{1,2}[0-9][A-Za-z0-9]?\s*[0-9][A-Za-z]{2}\y';
