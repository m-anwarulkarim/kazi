-- ====================================================================
-- Hub Merchants Seed: Complete Multi-Zone Seed for Popular Hubs
-- Covers Dhaka (Dhanmondi, Gulshan, Uttara, Mirpur, Old Dhaka)
-- & Northern Hubs (Domar, Nilphamari Sadar, Saidpur, Debiganj, Rangpur)
-- ====================================================================

-- 1. Ensure Zones Exist with valid Polygons
INSERT INTO zones (id, city_id, name, type, boundary, is_active) VALUES
('c2000000-0000-0000-0000-000000000007', 'c1000000-0000-0000-0000-000000000001', 'Old Dhaka', 'area',
 ST_GeomFromText('POLYGON((90.39 23.69,90.43 23.69,90.43 23.73,90.39 23.73,90.39 23.69))', 4326)::geography, true),

('c2000000-0000-0000-0000-000000000009', 'c1000000-0000-0000-0000-000000000002', 'Saidpur', 'area',
 ST_GeomFromText('POLYGON((88.87 25.75,88.92 25.75,88.92 25.80,88.87 25.80,88.87 25.75))', 4326)::geography, true),

('c2000000-0000-0000-0000-000000000010', 'c1000000-0000-0000-0000-000000000002', 'Debiganj', 'area',
 ST_GeomFromText('POLYGON((88.73 26.10,88.78 26.10,88.78 26.15,88.73 26.15,88.73 26.10))', 4326)::geography, true),

('c2000000-0000-0000-0000-000000000008', 'c1000000-0000-0000-0000-000000000003', 'Rangpur Sadar', 'area',
 ST_GeomFromText('POLYGON((89.24 25.72,89.30 25.72,89.30 25.77,89.24 25.77,89.24 25.72))', 4326)::geography, true)
ON CONFLICT (id) DO UPDATE SET is_active = true;

-- 2. Update existing Dhanmondi Kacchi Bhai to Active
UPDATE merchants SET status = 'active' WHERE id = 'b0000000-0000-0000-0000-000000000001';

-- 3. Insert Comprehensive Hub Merchants
INSERT INTO merchants (id, user_id, business_name, slug, business_type, description, phone, location, full_address, city_id, zone_id, commission_rate, is_verified, is_featured, status, rating_avg, rating_count, prep_time_avg, logo_url, cover_image_url) VALUES
-- =================== DHANMONDI (23.7461, 90.3742) ===================
('b0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000002',
 'Pizza Palace - Dhanmondi', 'pizza-palace-dhanmondi', 'restaurant',
 'Wood-fired artisan pizzas with premium imported cheese', '+8801833333333',
 ST_SetSRID(ST_MakePoint(90.3760, 23.7490), 4326)::geography,
 'Road 11, Dhanmondi, Dhaka 1205',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 15.00, true, true, 'active', 4.7, 670, 25,
 'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000002',
 'Burger Lab - Dhanmondi', 'burger-lab-dhanmondi', 'restaurant',
 'Smash burgers, loaded fries, and thick shakes', '+8801844444444',
 ST_SetSRID(ST_MakePoint(90.3730, 23.7500), 4326)::geography,
 'House 8, Road 15, Dhanmondi, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 15.00, true, true, 'active', 4.6, 950, 20,
 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000005', 'a0000000-0000-0000-0000-000000000002',
 'Shwapno Superstore - Dhanmondi', 'shwapno-dhanmondi', 'grocery',
 'Fresh fruits, vegetables, meat, dairy & daily household essentials', '+8801855555555',
 ST_SetSRID(ST_MakePoint(90.3740, 23.7480), 4326)::geography,
 'Road 27, Satmasjid Road, Dhanmondi, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 10.00, true, true, 'active', 4.8, 1420, 15,
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000006', 'a0000000-0000-0000-0000-000000000002',
 'Lazz Pharma - Dhanmondi', 'lazz-pharma-dhanmondi', 'pharmacy',
 'Licensed pharmacy delivering genuine prescription and OTC healthcare medicines', '+8801866666666',
 ST_SetSRID(ST_MakePoint(90.3750, 23.7470), 4326)::geography,
 'Road 4, Mirpur Road, Dhanmondi, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000001',
 8.00, true, true, 'active', 4.9, 2100, 10,
 'https://images.unsplash.com/photo-1587854692152-cbe660dbde88?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1587854692152-cbe660dbde88?w=800&fit=crop&q=80'),

-- =================== GULSHAN & BANANI (23.7942, 90.4045) ===================
('b0000000-0000-0000-0000-000000000011', 'a0000000-0000-0000-0000-000000000003',
 'The Pit Grill - Gulshan', 'the-pit-grill-gulshan', 'restaurant',
 'Smoky steaks, BBQ platters, craft burgers & gourmet wings', '+8801871111111',
 ST_SetSRID(ST_MakePoint(90.4060, 23.7925), 4326)::geography,
 'Road 11, Block D, Banani, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000002',
 15.00, true, true, 'active', 4.8, 890, 30,
 'https://images.unsplash.com/photo-1555939594-58d7cb561ad1?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1555939594-58d7cb561ad1?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000012', 'a0000000-0000-0000-0000-000000000003',
 'Sultan''s Dine - Gulshan', 'sultans-dine-gulshan', 'restaurant',
 'Authentic Basmati Kacchi Biryani with Borhani and Jorda', '+8801872222222',
 ST_SetSRID(ST_MakePoint(90.4070, 23.7910), 4326)::geography,
 'Gulshan Avenue, Gulshan 1, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000002',
 18.00, true, true, 'active', 4.9, 3200, 25,
 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000013', 'a0000000-0000-0000-0000-000000000003',
 'Takeout - Banani', 'takeout-banani', 'restaurant',
 'Classic beef and chicken gourmet smash burgers', '+8801873333333',
 ST_SetSRID(ST_MakePoint(90.4035, 23.7930), 4326)::geography,
 'Road 11, Banani, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000002',
 15.00, true, true, 'active', 4.7, 1540, 20,
 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000014', 'a0000000-0000-0000-0000-000000000003',
 'Unimart Superstore - Gulshan', 'unimart-gulshan', 'grocery',
 'Premium imported grocery, organic fruits, artisan bakery & daily staples', '+8801874444444',
 ST_SetSRID(ST_MakePoint(90.4080, 23.7935), 4326)::geography,
 'Gulshan Centre Point, Road 90, Gulshan 2, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000002',
 10.00, true, true, 'active', 4.9, 2800, 15,
 'https://images.unsplash.com/photo-1578916171728-46686eac8d58?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1578916171728-46686eac8d58?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000015', 'a0000000-0000-0000-0000-000000000003',
 'Tamanna Pharmacy - Banani', 'tamanna-pharmacy-banani', 'pharmacy',
 'Essential medications, infant nutrition, personal care & health supplies', '+8801875555555',
 ST_SetSRID(ST_MakePoint(90.4020, 23.7945), 4326)::geography,
 'Kamal Ataturk Avenue, Banani, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000002',
 8.00, true, true, 'active', 4.8, 1100, 10,
 'https://images.unsplash.com/photo-1587854692152-cbe660dbde88?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1587854692152-cbe660dbde88?w=800&fit=crop&q=80'),

-- =================== UTTARA (23.8759, 90.3795) ===================
('b0000000-0000-0000-0000-000000000021', 'a0000000-0000-0000-0000-000000000006',
 'Kacchi Bhai - Uttara', 'kacchi-bhai-uttara', 'restaurant',
 'Authentic mutton kacchi biryani, chicken roast & borhani', '+8801881111111',
 ST_SetSRID(ST_MakePoint(90.3810, 23.8740), 4326)::geography,
 'Sector 7, Sonargaon Janapath Road, Uttara, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000003',
 18.00, true, true, 'active', 4.8, 1950, 30,
 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000022', 'a0000000-0000-0000-0000-000000000006',
 'Chillox - Uttara', 'chillox-uttara', 'restaurant',
 'Famous oversized burgers, crispy nuggets and seasoned potato wedges', '+8801882222222',
 ST_SetSRID(ST_MakePoint(90.3800, 23.8765), 4326)::geography,
 'Sector 3, Jashimuddin Avenue, Uttara, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000003',
 15.00, true, true, 'active', 4.7, 1420, 20,
 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000023', 'a0000000-0000-0000-0000-000000000006',
 'BFC - Best Fried Chicken Uttara', 'bfc-uttara', 'restaurant',
 'Crispy golden fried chicken, zinger burgers & coleslaw', '+8801883333333',
 ST_SetSRID(ST_MakePoint(90.3780, 23.8770), 4326)::geography,
 'Sector 11, Gausul Azam Avenue, Uttara, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000003',
 15.00, true, true, 'active', 4.5, 760, 20,
 'https://images.unsplash.com/photo-1626082927389-6cd097cdc6ec?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1626082927389-6cd097cdc6ec?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000024', 'a0000000-0000-0000-0000-000000000006',
 'Shwapno Superstore - Uttara', 'shwapno-uttara', 'grocery',
 'Full-range supermarket delivering farm fresh vegetables, poultry & home care', '+8801884444444',
 ST_SetSRID(ST_MakePoint(90.3790, 23.8780), 4326)::geography,
 'Sector 4, Road 18, Uttara, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000003',
 10.00, true, true, 'active', 4.8, 1680, 15,
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000025', 'a0000000-0000-0000-0000-000000000006',
 'Uttara Pharma Care', 'uttara-pharma-care', 'pharmacy',
 '24/7 express pharmacy with temperature-controlled insulin, baby food & medicine', '+8801885555555',
 ST_SetSRID(ST_MakePoint(90.3775, 23.8755), 4326)::geography,
 'Sector 9, Rabindra Sarani, Uttara, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000003',
 8.00, true, true, 'active', 4.9, 920, 10,
 'https://images.unsplash.com/photo-1587854692152-cbe660dbde88?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1587854692152-cbe660dbde88?w=800&fit=crop&q=80'),

-- =================== MIRPUR (23.8041, 90.3654) ===================
('b0000000-0000-0000-0000-000000000031', 'a0000000-0000-0000-0000-000000000007',
 'Chillox - Mirpur 2', 'chillox-mirpur', 'restaurant',
 'Delicious beef cheese burgers, seasoned fries and refreshing milkshakes', '+8801891111111',
 ST_SetSRID(ST_MakePoint(90.3640, 23.8030), 4326)::geography,
 'Mirpur 2, Stadium Road, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000004',
 15.00, true, true, 'active', 4.7, 1850, 20,
 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000032', 'a0000000-0000-0000-0000-000000000007',
 'Haji Biryani - Mirpur 10', 'haji-biryani-mirpur', 'restaurant',
 'Legendary mustard oil cooked mutton biryani with spiced shami kabab', '+8801892222222',
 ST_SetSRID(ST_MakePoint(90.3670, 23.8055), 4326)::geography,
 'Mirpur 10 Roundabout, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000004',
 18.00, true, true, 'active', 4.6, 2400, 25,
 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000033', 'a0000000-0000-0000-0000-000000000007',
 'Daily Shopping - Mirpur 1', 'daily-shopping-mirpur', 'grocery',
 'Quick grocery delivery for rice, lentils, oil, spices, snacks & beverages', '+8801893333333',
 ST_SetSRID(ST_MakePoint(90.3660, 23.8060), 4326)::geography,
 'Block B, Mirpur 1, Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000004',
 10.00, true, true, 'active', 4.6, 980, 15,
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=800&fit=crop&q=80'),

-- =================== OLD DHAKA (23.7104, 90.4074) ===================
('b0000000-0000-0000-0000-000000000041', 'a0000000-0000-0000-0000-000000000008',
 'Al-Razzaque - Nazira Bazar', 'al-razzaque-old-dhaka', 'restaurant',
 'Authentic Old Dhaka Morog Polao, Glazed Mutton Kacchi & Borhani', '+8801894444444',
 ST_SetSRID(ST_MakePoint(90.4065, 23.7110), 4326)::geography,
 'Nazira Bazar, Kazi Alauddin Road, Old Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000007',
 18.00, true, true, 'active', 4.9, 3800, 30,
 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000042', 'a0000000-0000-0000-0000-000000000008',
 'Beauty Lassi & Faluda', 'beauty-lassi-old-dhaka', 'restaurant',
 'World-famous special sweet lassi, lemon sharbat, and creamy faluda', '+8801895555555',
 ST_SetSRID(ST_MakePoint(90.4090, 23.7095), 4326)::geography,
 'Johnson Road, Ray Saheb Bazar, Old Dhaka',
 'c1000000-0000-0000-0000-000000000001', 'c2000000-0000-0000-0000-000000000007',
 15.00, true, true, 'active', 4.8, 2200, 10,
 'https://images.unsplash.com/photo-1572490122747-3968b75cc699?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1572490122747-3968b75cc699?w=800&fit=crop&q=80'),

-- =================== DOMAR, NILPHAMARI (26.1044, 88.8354) ===================
('b0000000-0000-0000-0000-000000000051', 'a0000000-0000-0000-0000-000000000009',
 'Domar Biryani House', 'domar-biryani-house', 'restaurant',
 'Traditional hot dum kacchi, beef bhuna, and special spicy parathas', '+8801896666666',
 ST_SetSRID(ST_MakePoint(88.8340, 26.1030), 4326)::geography,
 'Rail Gate Road, Domar Bazar, Nilphamari',
 'c1000000-0000-0000-0000-000000000002', 'c2000000-0000-0000-0000-000000000005',
 15.00, true, true, 'active', 4.8, 640, 20,
 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000052', 'a0000000-0000-0000-0000-000000000009',
 'Bismillah Hotel & Restaurant - Domar', 'bismillah-hotel-domar', 'restaurant',
 'Fresh river fish curry, Bengali vorta thali, and aromatic chicken roast', '+8801897777777',
 ST_SetSRID(ST_MakePoint(88.8360, 26.1050), 4326)::geography,
 'Main Road, Domar Bazar, Nilphamari',
 'c1000000-0000-0000-0000-000000000002', 'c2000000-0000-0000-0000-000000000005',
 15.00, true, true, 'active', 4.6, 520, 20,
 'https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000053', 'a0000000-0000-0000-0000-000000000009',
 'Al-Madina Sweets & Fast Food - Domar', 'al-madina-domar', 'restaurant',
 'Authentic Chamcham, Rashogolla, Singara, Samucha & Milkshakes', '+8801898888888',
 ST_SetSRID(ST_MakePoint(88.8350, 26.1040), 4326)::geography,
 'College Road, Domar, Nilphamari',
 'c1000000-0000-0000-0000-000000000002', 'c2000000-0000-0000-0000-000000000005',
 12.00, true, true, 'active', 4.7, 430, 15,
 'https://images.unsplash.com/photo-1589301760014-d929f3979dbc?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1589301760014-d929f3979dbc?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000054', 'a0000000-0000-0000-0000-000000000009',
 'Domar Express Grocery & Fresh Produce', 'domar-express-grocery', 'grocery',
 'Locally grown organic vegetables, rice, lentils, spices & household items', '+8801899999991',
 ST_SetSRID(ST_MakePoint(88.8355, 26.1045), 4326)::geography,
 'Bazar Goli, Domar, Nilphamari',
 'c1000000-0000-0000-0000-000000000002', 'c2000000-0000-0000-0000-000000000005',
 10.00, true, true, 'active', 4.7, 310, 15,
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000055', 'a0000000-0000-0000-0000-000000000009',
 'Jonoseba Pharmacy - Domar', 'jonoseba-pharmacy-domar', 'pharmacy',
 'Essential medications, saline, first aid & emergency healthcare supplies', '+8801899999992',
 ST_SetSRID(ST_MakePoint(88.8345, 26.1035), 4326)::geography,
 'Hospital Road, Domar, Nilphamari',
 'c1000000-0000-0000-0000-000000000002', 'c2000000-0000-0000-0000-000000000005',
 8.00, true, true, 'active', 4.9, 580, 10,
 'https://images.unsplash.com/photo-1587854692152-cbe660dbde88?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1587854692152-cbe660dbde88?w=800&fit=crop&q=80'),

-- =================== NILPHAMARI SADAR (25.9318, 88.8475) ===================
('b0000000-0000-0000-0000-000000000061', 'a0000000-0000-0000-0000-000000000010',
 'Raj Darbar Restaurant - Nilphamari', 'raj-darbar-nilphamari', 'restaurant',
 'Royal Kacchi Biryani, Chicken Tikka Butter Masala & Naan', '+8801899999993',
 ST_SetSRID(ST_MakePoint(88.8465, 25.9325), 4326)::geography,
 'Chowrangi Mor, Nilphamari Sadar',
 'c1000000-0000-0000-0000-000000000002', 'c2000000-0000-0000-0000-000000000006',
 15.00, true, true, 'active', 4.8, 890, 25,
 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000062', 'a0000000-0000-0000-0000-000000000010',
 'Nilphamari Fresh Mart', 'nilphamari-fresh-mart', 'grocery',
 'Supermarket with dairy, edible oils, pulses, tea, snacks & cleaning goods', '+8801899999994',
 ST_SetSRID(ST_MakePoint(88.8490, 25.9315), 4326)::geography,
 'Station Road, Nilphamari Sadar',
 'c1000000-0000-0000-0000-000000000002', 'c2000000-0000-0000-0000-000000000006',
 10.00, true, true, 'active', 4.7, 450, 15,
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=800&fit=crop&q=80'),

-- =================== DEBIGANJ (26.1214, 88.7591) ===================
('b0000000-0000-0000-0000-000000000071', 'a0000000-0000-0000-0000-000000000011',
 'Debiganj Green Garden Restaurant', 'debiganj-green-garden', 'restaurant',
 'Spicy chicken khichuri, beef kala bhuna, and crispy paratha', '+8801899999995',
 ST_SetSRID(ST_MakePoint(88.7585, 26.1220), 4326)::geography,
 'Karatoa Bridge Road, Debiganj',
 'c1000000-0000-0000-0000-000000000002', 'c2000000-0000-0000-0000-000000000010',
 15.00, true, true, 'active', 4.7, 340, 20,
 'https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=800&fit=crop&q=80'),

-- =================== SAIDPUR (25.7787, 88.8974) ===================
('b0000000-0000-0000-0000-000000000081', 'a0000000-0000-0000-0000-000000000012',
 'Zamzam Biryani & Kabab - Saidpur', 'zamzam-biryani-saidpur', 'restaurant',
 'Authentic Bihari beef seekh kabab, paratha, and chicken dum biryani', '+8801899999996',
 ST_SetSRID(ST_MakePoint(88.8980, 25.7780), 4326)::geography,
 'Saidpur Plaza, Shahid Dr. Zikrul Haque Road, Saidpur',
 'c1000000-0000-0000-0000-000000000002', 'c2000000-0000-0000-0000-000000000009',
 15.00, true, true, 'active', 4.8, 1200, 20,
 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&fit=crop&q=80'),

-- =================== RANGPUR (25.7439, 89.2752) ===================
('b0000000-0000-0000-0000-000000000091', 'a0000000-0000-0000-0000-000000000013',
 'The Wok - Rangpur', 'the-wok-rangpur', 'restaurant',
 'Thai soup, chili chicken chowmein, crispy wontons & fried rice', '+8801899999997',
 ST_SetSRID(ST_MakePoint(89.2745, 25.7445), 4326)::geography,
 'Jahaz Company Mor, Rangpur City',
 'c1000000-0000-0000-0000-000000000003', 'c2000000-0000-0000-0000-000000000008',
 15.00, true, true, 'active', 4.8, 1420, 25,
 'https://images.unsplash.com/photo-1555939594-58d7cb561ad1?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1555939594-58d7cb561ad1?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000092', 'a0000000-0000-0000-0000-000000000013',
 'Tajhat Sweets & Dine - Rangpur', 'tajhat-sweets-rangpur', 'restaurant',
 'Famous traditional Haribhanga mango curd, special Doi, Rasmalai & Bengali lunch', '+8801899999998',
 ST_SetSRID(ST_MakePoint(89.2760, 25.7430), 4326)::geography,
 'GL Roy Road, Rangpur',
 'c1000000-0000-0000-0000-000000000003', 'c2000000-0000-0000-0000-000000000008',
 15.00, true, true, 'active', 4.9, 1680, 15,
 'https://images.unsplash.com/photo-1589301760014-d929f3979dbc?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1589301760014-d929f3979dbc?w=800&fit=crop&q=80'),

('b0000000-0000-0000-0000-000000000093', 'a0000000-0000-0000-0000-000000000013',
 'Rangpur Central Superstore', 'rangpur-central-superstore', 'grocery',
 'Complete family grocery, beverage, fresh meat, bakery & home care supplies', '+8801899999999',
 ST_SetSRID(ST_MakePoint(89.2740, 25.7435), 4326)::geography,
 'Station Road, Rangpur',
 'c1000000-0000-0000-0000-000000000003', 'c2000000-0000-0000-0000-000000000008',
 10.00, true, true, 'active', 4.8, 920, 15,
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=200&fit=crop&q=80',
 'https://images.unsplash.com/photo-1542838132-92c53300491e?w=800&fit=crop&q=80')
ON CONFLICT (id) DO UPDATE SET
  business_name = EXCLUDED.business_name,
  location = EXCLUDED.location,
  status = 'active',
  is_verified = true,
  rating_avg = EXCLUDED.rating_avg;

-- 4. Insert Sample Categories & Products for Discovery
INSERT INTO product_categories (id, merchant_id, name, name_bn, sort_order, is_active) VALUES
('ca000000-0000-0000-0000-000000000001', 'b0000000-0000-0000-0000-000000000051', 'Biryani & Polao', 'বিরিয়ানি ও পোলাও', 1, true),
('ca000000-0000-0000-0000-000000000002', 'b0000000-0000-0000-0000-000000000052', 'Curry & Rice', 'ভাত ও তরকারি', 1, true),
('ca000000-0000-0000-0000-000000000003', 'b0000000-0000-0000-0000-000000000021', 'Kacchi Platter', 'কাচ্চি স্পেশাল', 1, true),
('ca000000-0000-0000-0000-000000000004', 'b0000000-0000-0000-0000-000000000012', 'Shahi Biryani', 'শাহী বিরিয়ানি', 1, true),
('ca000000-0000-0000-0000-000000000005', 'b0000000-0000-0000-0000-000000000091', 'Chowmein & Rice', 'চাউমিন ও ফ্রাইড রাইস', 1, true)
ON CONFLICT (id) DO UPDATE SET is_active = true;

-- Sample Products (prices in poisha: 450 BDT = 45000 poisha)
INSERT INTO products (id, merchant_id, category_id, name, name_bn, description, price, is_available, is_featured, image_urls, status) VALUES
('da000000-0000-0000-0000-000000000001', 'b0000000-0000-0000-0000-000000000051', 'ca000000-0000-0000-0000-000000000001',
 'Special Mutton Dum Biryani', 'স্পেশাল মাটন দম বিরিয়ানি', 'Aromatic basmati rice cooked with tender mutton and whole spices', 38000, true, true, ARRAY['https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=500&fit=crop&q=80'], 'active'),

('da000000-0000-0000-0000-000000000002', 'b0000000-0000-0000-0000-000000000051', 'ca000000-0000-0000-0000-000000000001',
 'Chicken Roast with Polao', 'চিকেন রোস্ট ও পোলাও', 'Golden browned chicken roast served with fragranced chinigura polao', 26000, true, true, ARRAY['https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=500&fit=crop&q=80'], 'active'),

('da000000-0000-0000-0000-000000000003', 'b0000000-0000-0000-0000-000000000021', 'ca000000-0000-0000-0000-000000000003',
 'Basmati Mutton Kacchi - Half', 'বাসমতী মাটন কাচ্চি - হাফ', 'Signature basmati kacchi with succulent mutton, aloo and egg', 34000, true, true, ARRAY['https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=500&fit=crop&q=80'], 'active'),

('da000000-0000-0000-0000-000000000004', 'b0000000-0000-0000-0000-000000000012', 'ca000000-0000-0000-0000-000000000004',
 'Sultan Kacchi Feast Box', 'সুলতান কাচ্চি ফিস্ট বক্স', 'Basmati kacchi biryani, chicken roast, jorda, borhani & chutney', 49000, true, true, ARRAY['https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=500&fit=crop&q=80'], 'active'),

('da000000-0000-0000-0000-000000000005', 'b0000000-0000-0000-0000-000000000091', 'ca000000-0000-0000-0000-000000000005',
 'Szechuan Chicken Chowmein', 'সিচুয়ান চিকেন চাউমিন', 'Wok-tossed noodles with tender chicken strips, crisp peppers and spicy sauce', 24000, true, true, ARRAY['https://images.unsplash.com/photo-1585032226651-759b368d7246?w=500&fit=crop&q=80'], 'active')
ON CONFLICT (id) DO UPDATE SET
  price = EXCLUDED.price,
  is_available = true,
  status = 'active';
