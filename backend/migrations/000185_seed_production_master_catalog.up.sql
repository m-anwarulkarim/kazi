-- 000185_seed_production_master_catalog.up.sql
-- Idempotently seeds 72 curated BD + UK production Master Catalog products (12 per vertical)
-- across food, grocery_mart, pharmacy, electronics, fashion, and retail, linked to verified
-- merchant_categories slugs with rich vertical-specific metadata, modifiers, add-ons, and variants.

BEGIN;

WITH seed_data (
    sku, vertical, service_slug, cat_slug, name, name_bn, brand,
    description, ai_description, default_price, currency, unit, unit_value,
    dietary_tags, allergens, spice_level, shelf_life_days,
    requires_prescription, generic_name, dosage_strength, storage_type, warranty_text,
    default_modifier_groups, default_addons, default_sku_variants
) AS (
    VALUES
    -- =========================================================================
    -- 1. FOOD (12 items — BD + UK launch staples with modifiers & add-ons)
    -- =========================================================================
    (
        'KAZI-MC-FOOD-001', 'food', 'food', 'food-mutton-kacchi',
        'Old Dhaka Mutton Kacchi Biryani', 'পুরান ঢাকার মাটন কাচ্চি বিরিয়ানি', 'Kazi Signature',
        'Slow-cooked tender marinated mutton layered with fragrant chinigura basmati rice, saffron, and spiced potatoes.',
        'Authentic Old Dhaka mutton kacchi layered with aromatic basmati, saffron, and tender spiced potato.',
        45000, 'BDT', 'POR', 1.000,
        ARRAY['halal'], ARRAY['dairy','nuts'], 'medium', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[{"name":"Portion Size","is_mandatory":true,"selection_type":"single","min_select":1,"max_select":1,"options":[{"name":"Half Portion","price_delta":0,"is_default":true,"is_available":true},{"name":"Full Portion","price_delta":22000,"is_default":false,"is_available":true},{"name":"Family Handi (Serves 4)","price_delta":110000,"is_default":false,"is_available":true}]}]'::jsonb,
        '[{"name":"Shahi Borhani (250ml)","price":7000},{"name":"Boiled Egg","price":3000},{"name":"Beef Jali Kebab","price":8000}]'::jsonb,
        '[]'::jsonb
    ),
    (
        'KAZI-MC-FOOD-002', 'food', 'food', 'food-chicken-biryani',
        'Chicken Dum Biryani', 'চিকেন দম বিরিয়ানি', 'Kazi Signature',
        'Fragrant long-grain basmati rice dum-cooked with spiced chicken leg quarter, caramelized onions, and ghee.',
        'Aromatic slow-steamed chicken dum biryani finished with fried shallots and pure ghee.',
        32000, 'BDT', 'POR', 1.000,
        ARRAY['halal'], ARRAY['dairy'], 'medium', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[{"name":"Portion Size","is_mandatory":true,"selection_type":"single","min_select":1,"max_select":1,"options":[{"name":"Single Bowl","price_delta":0,"is_default":true,"is_available":true},{"name":"Full Platter","price_delta":15000,"is_default":false,"is_available":true}]}]'::jsonb,
        '[{"name":"Mint Raita","price":4000},{"name":"Extra Boiled Egg","price":3000}]'::jsonb,
        '[]'::jsonb
    ),
    (
        'KAZI-MC-FOOD-003', 'food', 'food', 'food-beef-tehari',
        'Classic Beef Tehari', 'ক্লাসিক বিফ তেহারি', 'Kazi Signature',
        'Traditional mustard-oil cooked tender beef chunks tossed with fragrant chinigura rice and green chillies.',
        'Classic Dhaka-style mustard oil beef tehari with tender beef cubes and whole green chillies.',
        28000, 'BDT', 'POR', 1.000,
        ARRAY['halal'], ARRAY[]::text[], 'medium', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[{"name":"Portion Size","is_mandatory":true,"selection_type":"single","min_select":1,"max_select":1,"options":[{"name":"Half","price_delta":0,"is_default":true,"is_available":true},{"name":"Full","price_delta":14000,"is_default":false,"is_available":true}]}]'::jsonb,
        '[{"name":"Fresh Salad & Chutney","price":3000},{"name":"Shahi Borhani","price":7000}]'::jsonb,
        '[]'::jsonb
    ),
    (
        'KAZI-MC-FOOD-004', 'food', 'food', 'food-classic-pizza',
        'Classic Margherita Stone-Baked Pizza', 'ক্লাসিক মার্গারিটা পিজ্জা', 'Kazi Signature',
        'Hand-stretched artisan dough topped with San Marzano tomato sauce, fresh mozzarella, and sweet basil leaves.',
        'Stone-baked Margherita with rich tomato sauce, melted mozzarella, and fragrant fresh basil.',
        65000, 'BDT', 'POR', 1.000,
        ARRAY['veg'], ARRAY['dairy','gluten'], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[{"name":"Pizza Size","is_mandatory":true,"selection_type":"single","min_select":1,"max_select":1,"options":[{"name":"9 inch (Regular)","price_delta":0,"is_default":true,"is_available":true},{"name":"12 inch (Large)","price_delta":25000,"is_default":false,"is_available":true},{"name":"15 inch (Family)","price_delta":48000,"is_default":false,"is_available":true}]},{"name":"Crust Style","is_mandatory":true,"selection_type":"single","min_select":1,"max_select":1,"options":[{"name":"Hand-Tossed","price_delta":0,"is_default":true,"is_available":true},{"name":"Thin & Crispy","price_delta":0,"is_default":false,"is_available":true},{"name":"Cheese Burst Crust","price_delta":14000,"is_default":false,"is_available":true}]}]'::jsonb,
        '[{"name":"Extra Mozzarella","price":9000},{"name":"Jalapenos","price":5000},{"name":"Garlic Herb Dip","price":4500}]'::jsonb,
        '[]'::jsonb
    ),
    (
        'KAZI-MC-FOOD-005', 'food', 'food', 'food-bbq-meat-pizza',
        'BBQ Chicken & Smokey Pepperoni Pizza', 'বিবিকিউ চিকেন ও পেপারনি পিজ্জা', 'Kazi Signature',
        'Smoky hickory BBQ base loaded with flame-grilled chicken, halal beef pepperoni, red onions, and mozzarella.',
        'Loaded BBQ chicken and halal beef pepperoni pizza over melted mozzarella on a golden crust.',
        79000, 'BDT', 'POR', 1.000,
        ARRAY['halal'], ARRAY['dairy','gluten'], 'mild', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[{"name":"Pizza Size","is_mandatory":true,"selection_type":"single","min_select":1,"max_select":1,"options":[{"name":"9 inch","price_delta":0,"is_default":true,"is_available":true},{"name":"12 inch","price_delta":26000,"is_default":false,"is_available":true},{"name":"15 inch","price_delta":50000,"is_default":false,"is_available":true}]},{"name":"Crust Style","is_mandatory":true,"selection_type":"single","min_select":1,"max_select":1,"options":[{"name":"Classic Crust","price_delta":0,"is_default":true,"is_available":true},{"name":"Stuffed Cheese Crust","price_delta":15000,"is_default":false,"is_available":true}]}]'::jsonb,
        '[{"name":"Smoky BBQ Dip","price":4500},{"name":"Extra Grilled Chicken","price":12000}]'::jsonb,
        '[]'::jsonb
    ),
    (
        'KAZI-MC-FOOD-006', 'food', 'food', 'food-beef-cheese-burger',
        'Double Smash Beef Cheese Burger', 'ডাবল স্ম্যাশ বিফ চিজ বার্গার', 'Kazi Signature',
        'Two juicy seared beef patties with melted aged cheddar, house burger sauce, pickles, and toasted brioche bun.',
        'Double-seared smash beef patties layered with melted cheddar and signature sauce in a brioche bun.',
        42000, 'BDT', 'POR', 1.000,
        ARRAY['halal'], ARRAY['dairy','gluten','egg'], 'mild', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[{"name":"Meal Upgrade","is_mandatory":true,"selection_type":"single","min_select":1,"max_select":1,"options":[{"name":"Burger Only","price_delta":0,"is_default":true,"is_available":true},{"name":"Make It a Meal (Fries + Soft Drink)","price_delta":16000,"is_default":false,"is_available":true}]}]'::jsonb,
        '[{"name":"Extra Cheddar Slice","price":5000},{"name":"Caramelized Onions","price":3500},{"name":"Crispy Fries","price":11000}]'::jsonb,
        '[]'::jsonb
    ),
    (
        'KAZI-MC-FOOD-007', 'food', 'food', 'food-chicken-burger',
        'Crispy Nashville Chicken Burger', 'ক্রিস্পি ন্যাশভিল চিকেন বার্গার', 'Kazi Signature',
        'Buttermilk-brined crispy chicken thigh glazed in Nashville spice oil, creamy slaw, and pickles on brioche.',
        'Crunchy spiced buttermilk chicken burger balanced with cool slaw and tangy dill pickles.',
        36000, 'BDT', 'POR', 1.000,
        ARRAY['halal'], ARRAY['gluten','egg','dairy'], 'hot', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[{"name":"Spice Level","is_mandatory":true,"selection_type":"single","min_select":1,"max_select":1,"options":[{"name":"Mild","price_delta":0,"is_default":false,"is_available":true},{"name":"Hot","price_delta":0,"is_default":true,"is_available":true},{"name":"Extra Hot","price_delta":0,"is_default":false,"is_available":true}]},{"name":"Meal Upgrade","is_mandatory":true,"selection_type":"single","min_select":1,"max_select":1,"options":[{"name":"Burger Only","price_delta":0,"is_default":true,"is_available":true},{"name":"Combo (Fries + Drink)","price_delta":15000,"is_default":false,"is_available":true}]}]'::jsonb,
        '[{"name":"Creamy Coleslaw","price":5000},{"name":"Cheese Sauce Dip","price":4500}]'::jsonb,
        '[]'::jsonb
    ),
    (
        'KAZI-MC-FOOD-008', 'food', 'food', 'curries-mains',
        'Chicken Tikka Masala & Naan Meal', 'চিকেন টিক্কা মাসালা ও নান মিল', 'Kazi Signature',
        'Chargrilled chicken tikka simmered in rich spiced tomato-cream gravy, served with warm tandoori naan or pilau rice.',
        'Tandoor-charred chicken tikka in creamy spiced tomato masala served with fresh naan or pilau.',
        48000, 'BDT', 'meal_box', 1.000,
        ARRAY['halal'], ARRAY['dairy','gluten','nuts'], 'medium', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[{"name":"Choice of Side","is_mandatory":true,"selection_type":"single","min_select":1,"max_select":1,"options":[{"name":"Butter Naan","price_delta":0,"is_default":true,"is_available":true},{"name":"Garlic Naan","price_delta":3000,"is_default":false,"is_available":true},{"name":"Pilau Rice","price_delta":2000,"is_default":false,"is_available":true}]}]'::jsonb,
        '[{"name":"Papadum & Mango Chutney","price":4500},{"name":"Extra Garlic Naan","price":7000}]'::jsonb,
        '[]'::jsonb
    ),
    (
        'KAZI-MC-FOOD-009', 'food', 'food', 'grilled-kebabs',
        'Mixed Charcoal Grill Platter', 'মিক্সড চারকোল গ্রিল প্ল্যাটার', 'Kazi Signature',
        'Assorted charcoal-grilled chicken tikka, beef seekh kebab, and lamb chops served with grilled peppers and mint chutney.',
        'Smoky charcoal platter of chicken tikka, seekh kebabs, and lamb chops with fresh mint dip.',
        98000, 'BDT', 'platter', 1.000,
        ARRAY['halal'], ARRAY['dairy'], 'medium', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[{"name":"Platter Size","is_mandatory":true,"selection_type":"single","min_select":1,"max_select":1,"options":[{"name":"For 2 Persons","price_delta":0,"is_default":true,"is_available":true},{"name":"Family Platter (For 4)","price_delta":85000,"is_default":false,"is_available":true}]}]'::jsonb,
        '[{"name":"Garlic Mayo Dip","price":4000},{"name":"Extra Seekh Kebab","price":14000}]'::jsonb,
        '[]'::jsonb
    ),
    (
        'KAZI-MC-FOOD-010', 'food', 'food', 'chow-mein',
        'Wok-Tossed Chicken Chow Mein', 'চিকেন চাউমিন', 'Kazi Signature',
        'High-flame wok-tossed egg noodles with sliced chicken, crisp bell peppers, cabbage, and savoury soy-oyster glaze.',
        'Smoky wok-fried chicken noodles tossed with crisp garden vegetables and savoury soy glaze.',
        29000, 'BDT', 'bowl', 1.000,
        ARRAY['halal'], ARRAY['gluten','soy','egg'], 'mild', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[{"name":"Spice Preference","is_mandatory":true,"selection_type":"single","min_select":1,"max_select":1,"options":[{"name":"Mild","price_delta":0,"is_default":true,"is_available":true},{"name":"Spicy","price_delta":0,"is_default":false,"is_available":true}]}]'::jsonb,
        '[{"name":"House Chilli Oil","price":3000},{"name":"Sunny-Side Fried Egg","price":3500}]'::jsonb,
        '[]'::jsonb
    ),
    (
        'KAZI-MC-FOOD-011', 'food', 'food', 'seafood',
        'Classic Crispy Fish & Chips', 'ক্লাসিক ফিশ অ্যান্ড চিপস', 'Kazi Signature',
        'Golden crispy battered white fish fillet served with thick-cut chips, lemon wedge, and house tartare sauce.',
        'Flaky white fish fillet in a crisp golden batter paired with chunky chips and tartare sauce.',
        55000, 'BDT', 'plate', 1.000,
        ARRAY['halal'], ARRAY['fish','gluten'], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[{"name":"Portion Size","is_mandatory":true,"selection_type":"single","min_select":1,"max_select":1,"options":[{"name":"Regular","price_delta":0,"is_default":true,"is_available":true},{"name":"Large Fillet","price_delta":18000,"is_default":false,"is_available":true}]}]'::jsonb,
        '[{"name":"Mushy Peas","price":6000},{"name":"Chip Shop Curry Sauce","price":5000},{"name":"Extra Tartare Sauce","price":3500}]'::jsonb,
        '[]'::jsonb
    ),
    (
        'KAZI-MC-FOOD-012', 'food', 'food', 'cafe-tea',
        'Iced Caramel Latte', 'আইসড ক্যারামেল লাটে', 'Kazi Signature',
        'Double-shot espresso poured over chilled milk, ice, and buttery caramel drizzle.',
        'Smooth double-shot espresso over cold milk and sweet golden caramel over ice.',
        26000, 'BDT', 'cup', 1.000,
        ARRAY['veg'], ARRAY['dairy'], 'none', NULL::integer,
        false, NULL, NULL, 'chilled', NULL,
        '[{"name":"Milk Choice","is_mandatory":true,"selection_type":"single","min_select":1,"max_select":1,"options":[{"name":"Whole Milk","price_delta":0,"is_default":true,"is_available":true},{"name":"Skimmed Milk","price_delta":0,"is_default":false,"is_available":true},{"name":"Oat Milk","price_delta":6000,"is_default":false,"is_available":true}]},{"name":"Sweetness","is_mandatory":true,"selection_type":"single","min_select":1,"max_select":1,"options":[{"name":"Regular","price_delta":0,"is_default":true,"is_available":true},{"name":"Less Sugar","price_delta":0,"is_default":false,"is_available":true},{"name":"No Sugar","price_delta":0,"is_default":false,"is_available":true}]}]'::jsonb,
        '[{"name":"Extra Espresso Shot","price":6000},{"name":"Whipped Cream","price":4500}]'::jsonb,
        '[]'::jsonb
    ),

    -- =========================================================================
    -- 2. GROCERY & MART (12 items — BD + UK staples & convenience)
    -- =========================================================================
    (
        'KAZI-MC-GROC-001', 'grocery_mart', 'grocery', 'mart-rice',
        'PRAN Chinigura Aromatic Rice (1kg)', 'প্রাণ চিনিগুঁড়া সুগন্ধি চাল (১ কেজি)', 'PRAN',
        'Premium aged short-grain aromatic chinigura rice ideal for polao, kacchi biryani, and festive dishes.',
        'Fragrant 1kg pack of premium PRAN Chinigura rice for polao and biryani.',
        16500, 'BDT', 'kg', 1.000,
        ARRAY['halal','veg','vegan','gluten_free'], ARRAY[]::text[], 'none', 365,
        false, NULL, NULL, 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-GROC-002', 'grocery_mart', 'grocery', 'mart-rice',
        'Teer Miniket Premium Parboiled Rice (5kg)', 'তীর মিনিকেট প্রিমিয়াম চাল (৫ কেজি)', 'Teer',
        'Clean, slender, non-sticky everyday Miniket parboiled rice milled for fluffy steamed rice.',
        'Everyday 5kg family pack of clean, slender Teer Miniket parboiled rice.',
        42000, 'BDT', 'kg', 5.000,
        ARRAY['halal','veg','vegan','gluten_free'], ARRAY[]::text[], 'none', 365,
        false, NULL, NULL, 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-GROC-003', 'grocery_mart', 'grocery', 'mart-oil',
        'Rupchanda Fortified Soybean Cooking Oil (2L)', 'রূপচাঁদা সয়াবিন তেল (২ লিটার)', 'Rupchanda',
        'Cholesterol-free refined soybean oil fortified with Vitamin A for healthy daily cooking.',
        'Vitamin A fortified 2L Rupchanda refined soybean oil for everyday cooking.',
        35000, 'BDT', 'L', 2.000,
        ARRAY['halal','veg','vegan'], ARRAY['soy'], 'none', 365,
        false, NULL, NULL, 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-GROC-004', 'grocery_mart', 'grocery', 'mart-lentils',
        'Fresh Red Lentils / Mosur Dal (1kg)', 'ফ্রেশ মসুর ডাল (১ কেজি)', 'Fresh',
        'Hygienically cleaned, quick-cooking red lentils rich in plant protein and dietary fibre.',
        'Clean, fast-cooking 1kg pack of Fresh premium red lentils (Mosur Dal).',
        14500, 'BDT', 'kg', 1.000,
        ARRAY['halal','veg','vegan','gluten_free'], ARRAY[]::text[], 'none', 365,
        false, NULL, NULL, 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-GROC-005', 'grocery_mart', 'grocery', 'mart-milk',
        'Aarong Dairy Pasteurized Liquid Milk (1L)', 'আড়ং ডেইরি পাস্তুরিত তরল দুধ (১ লিটার)', 'Aarong',
        'Farm-fresh pasteurized full-cream liquid milk packed cold for daily nutrition and tea.',
        'Fresh chilled 1L Aarong Dairy pasteurized whole milk.',
        9500, 'BDT', 'L', 1.000,
        ARRAY['halal','veg'], ARRAY['dairy'], 'none', 5,
        false, NULL, NULL, 'chilled', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-GROC-006', 'grocery_mart', 'grocery', 'mart-eggs',
        'Farm Fresh Brown Eggs (12 pcs)', 'ফার্ম ফ্রেশ লাল ডিম (১২টি)', 'House / Unbranded',
        'Clean, grade-A farm fresh brown chicken eggs securely packed in a 12-count carton.',
        'Dozen pack of clean, fresh Grade-A brown farm eggs.',
        15500, 'BDT', 'dozen', 1.000,
        ARRAY['halal'], ARRAY['egg'], 'none', 14,
        false, NULL, NULL, 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-GROC-007', 'grocery_mart', 'grocery', 'mart-tea-coffee',
        'Ispahani Mirzapore Best Leaf Tea (400g)', 'ইস্পাহানি মির্জাপুর বেস্ট লিফ চা (৪০০ গ্রাম)', 'Ispahani',
        'Rich Sylhet garden black tea leaves blended for strong liquor and refreshing aroma.',
        'Classic 400g pack of rich, brisk Ispahani Mirzapore black leaf tea.',
        24000, 'BDT', 'g', 400.000,
        ARRAY['halal','veg','vegan'], ARRAY[]::text[], 'none', 540,
        false, NULL, NULL, 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-GROC-008', 'grocery_mart', 'grocery', 'mart-staples',
        'Heinz Baked Beanz in Tomato Sauce (415g)', 'হেইঞ্জ বেকড বিনস (৪১৫ গ্রাম)', 'Heinz',
        'Iconic slow-cooked haricot beans in rich tomato sauce — high in fibre and low in fat.',
        'Classic 415g tin of Heinz Baked Beanz in rich tomato sauce.',
        22000, 'BDT', 'g', 415.000,
        ARRAY['veg','vegan','gluten_free'], ARRAY[]::text[], 'none', 730,
        false, NULL, NULL, 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-GROC-009', 'grocery_mart', 'grocery', 'mart-soft-drinks',
        'Coca-Cola Classic Chilled (1.25L)', 'কোকা-কোলা ক্লাসিক (১.২৫ লিটার)', 'Coca-Cola',
        'Crisp, refreshing original taste Coca-Cola in a shareable 1.25L PET bottle.',
        'Refreshing 1.25L bottle of original-taste Coca-Cola.',
        9000, 'BDT', 'L', 1.250,
        ARRAY['halal','veg','vegan'], ARRAY[]::text[], 'none', 180,
        false, NULL, NULL, 'chilled', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-GROC-010', 'grocery_mart', 'grocery', 'mart-tea-coffee',
        'Nescafe Classic Instant Coffee Jar (100g)', 'নেসক্যাফে ক্লাসিক ইনস্ট্যান্ট কফি (১০০ গ্রাম)', 'Nestle',
        '100% pure medium-dark roasted coffee granules delivering a bold aroma in seconds.',
        'Rich 100g glass jar of Nescafe Classic medium-dark instant coffee.',
        46000, 'BDT', 'g', 100.000,
        ARRAY['halal','veg','vegan'], ARRAY[]::text[], 'none', 540,
        false, NULL, NULL, 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-GROC-011', 'grocery_mart', 'grocery', 'convenience-ready-meals',
        'Fresh Chicken & Avocado Club Sandwich', 'চিকেন ও অ্যাভোকাডো ক্লাব স্যান্ডউইচ', 'Kazi Signature',
        'Ready-to-eat triple-layer multigrain sandwich filled with roast chicken, avocado, lettuce, and light mayo.',
        'Chilled grab-and-go multigrain chicken and avocado club sandwich.',
        24000, 'BDT', 'pack', 1.000,
        ARRAY['halal'], ARRAY['gluten','egg'], 'none', 2,
        false, NULL, NULL, 'chilled', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-GROC-012', 'grocery_mart', 'grocery', 'grocery-household-essentials',
        'Unilever Concentrated Dishwash Liquid (500ml)', 'ডিশওয়াশ লিকুইড (৫০০ মিলি)', 'Unilever',
        'Lemon-fresh concentrated dishwashing gel that cuts through tough kitchen grease effortlessly.',
        '500ml lemon-scented concentrated dishwashing liquid for sparkling cookware.',
        16000, 'BDT', 'ml', 500.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', 730,
        false, NULL, NULL, 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),

    -- =========================================================================
    -- 3. PHARMACY (12 items — 6 OTC, 4 Rx, 2 Vitamins/Devices)
    -- =========================================================================
    (
        'KAZI-MC-PHARM-001', 'pharmacy', 'pharmacy', 'otc-fever-pain',
        'Napa Extra 500mg/65mg Tablets (Strip of 10)', 'নাপা এক্সট্রা ট্যাবলেট (১০টি)', 'Beximco Pharma',
        'Fast-acting relief from headache, fever, migraine, and body aches.',
        'OTC strip of 10 Paracetamol 500mg + Caffeine 65mg tablets for fast pain and fever relief.',
        2500, 'BDT', 'strip', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', 730,
        false, 'Paracetamol + Caffeine', '500mg / 65mg', 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-PHARM-002', 'pharmacy', 'pharmacy', 'otc-fever-pain',
        'Panadol Advance 500mg Tablets (Pack of 16)', 'প্যানাডল অ্যাডভান্স ৫০০ মি.গ্রা.', 'Panadol',
        'Optizorb formulation paracetamol tablets gentle on the stomach for effective fever and pain relief.',
        'Pack of 16 Panadol Advance 500mg paracetamol tablets with fast-release Optizorb.',
        18000, 'BDT', 'pack', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', 730,
        false, 'Paracetamol', '500mg', 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-PHARM-003', 'pharmacy', 'pharmacy', 'otc-pain-relief',
        'Nurofen Express 200mg Liquid Capsules (16s)', 'নিউরোফেন এক্সপ্রেস ২০০ মি.গ্রা.', 'Nurofen',
        'Fast-absorbing ibuprofen liquid capsules for targeted relief of muscular pain, period pain, and headaches.',
        'Pack of 16 fast-absorbing Ibuprofen 200mg liquid capsules.',
        32000, 'BDT', 'pack', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', 730,
        false, 'Ibuprofen', '200mg', 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-PHARM-004', 'pharmacy', 'pharmacy', 'otc-digestive-acidity',
        'Seclo 20mg Gastro-Resistant Capsules (Strip of 10)', 'সেকলো ২০ মি.গ্রা. ক্যাপসুল (১০টি)', 'Square Pharma',
        'Proton pump inhibitor capsules for heartburn, acid reflux, and gastric acidity relief.',
        'Strip of 10 Omeprazole 20mg capsules for effective acidity and heartburn control.',
        6000, 'BDT', 'strip', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', 730,
        false, 'Omeprazole', '20mg', 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-PHARM-005', 'pharmacy', 'pharmacy', 'otc-cold-allergy',
        'Fexo 120mg Non-Drowsy Allergy Tablets (Strip of 10)', 'ফেক্সো ১২০ মি.গ্রা. ট্যাবলেট (১০টি)', 'Square Pharma',
        '24-hour non-drowsy antihistamine for seasonal hay fever, sneezing, and skin allergies.',
        'Strip of 10 Fexofenadine 120mg non-drowsy allergy relief tablets.',
        9000, 'BDT', 'strip', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', 730,
        false, 'Fexofenadine HCl', '120mg', 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-PHARM-006', 'pharmacy', 'pharmacy', 'pharmacy-digestive',
        'Oral Rehydration Saline (Box of 20 Sachets)', 'ওরস্যালাইন বক্স (২০ প্যাকেট)', 'ACI Pharma',
        'WHO-formula electrolyte rehydration sachets to rapidly restore fluids and salts during dehydration.',
        'Box of 20 WHO-standard oral rehydration salt sachets.',
        12000, 'BDT', 'box', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', 730,
        false, 'Oral Rehydration Salts (WHO Formula)', '10.25g / sachet', 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-PHARM-007', 'pharmacy', 'pharmacy', 'rx-antibiotics',
        'Azithrocin 500mg Film-Coated Tablets (Strip of 6)', 'অ্যাজিথ্রোসিন ৫০০ মি.গ্রা. (৬টি)', 'Incepta Pharma',
        'Prescription macrolide antibiotic used to treat bacterial respiratory and skin infections. Valid Rx required.',
        'Prescription Azithromycin 500mg tablets (6-tablet course). Valid doctor prescription required.',
        21000, 'BDT', 'strip', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', 730,
        true, 'Azithromycin', '500mg', 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-PHARM-008', 'pharmacy', 'pharmacy', 'rx-antibiotics',
        'Augmentin 625mg Duo Tablets (Strip of 6)', 'অগমেন্টিন ৬২৫ মি.গ্রা. ট্যাবলেট', 'GSK',
        'Broad-spectrum prescription antibiotic combining Amoxicillin and Clavulanic Acid. Valid Rx required.',
        'Prescription GSK Augmentin 625mg (Amoxicillin 500mg + Clavulanic Acid 125mg).',
        26000, 'BDT', 'strip', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', 730,
        true, 'Amoxicillin + Clavulanic Acid', '500mg / 125mg', 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-PHARM-009', 'pharmacy', 'pharmacy', 'rx-diabetes-bp',
        'Comet XR 500mg Extended-Release Tablets (Strip of 10)', 'কমেট এক্সআর ৫০০ মি.গ্রা. (১০টি)', 'Square Pharma',
        'Prescription extended-release metformin tablets for type-2 blood glucose management. Valid Rx required.',
        'Prescription Metformin HCl 500mg extended-release tablets (strip of 10).',
        8500, 'BDT', 'strip', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', 730,
        true, 'Metformin HCl (XR)', '500mg', 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-PHARM-010', 'pharmacy', 'pharmacy', 'rx-heart-cholesterol',
        'Amlocard 5mg Tablets (Strip of 10)', 'অ্যাম্লোকার্ড ৫ মি.গ্রা. ট্যাবলেট (১০টি)', 'Renata',
        'Prescription calcium channel blocker for hypertension and blood pressure control. Valid Rx required.',
        'Prescription Amlodipine 5mg tablets (strip of 10) for blood pressure management.',
        5000, 'BDT', 'strip', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', 730,
        true, 'Amlodipine Besilate', '5mg', 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-PHARM-011', 'pharmacy', 'pharmacy', 'vitamins-supplements',
        'Vitamin D3 2000 IU + Calcium Softgels (Bottle of 30)', 'ভিটামিন ডি৩ + ক্যালসিয়াম (৩০টি)', 'ACI Pharma',
        'Daily bone, immunity, and muscle support supplement with high-absorption Cholecalciferol.',
        'Bottle of 30 daily Vitamin D3 2000 IU + Calcium softgels.',
        36000, 'BDT', 'bottle', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', 730,
        false, 'Cholecalciferol (Vitamin D3) + Calcium', '2000 IU', 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-PHARM-012', 'pharmacy', 'pharmacy', 'first-aid-medical-devices',
        'Digital Infrared Forehead Thermometer', 'ডিজিটাল ইনফ্রারেড থার্মোমিটার', 'House / Unbranded',
        'Contactless 1-second infrared fever thermometer with colour-coded LCD alert and memory recall.',
        'Contactless 1-second digital forehead thermometer with fever alert display.',
        145000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '1 Year Replacement Warranty', '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),

    -- =========================================================================
    -- 4. ELECTRONICS (12 items — warranty_text & SKU variants)
    -- =========================================================================
    (
        'KAZI-MC-ELEC-001', 'electronics', 'electronics', 'electronics-cables-chargers',
        'Anker PowerCore 10000mAh Fast Power Bank', NULL, 'Anker',
        'Ultra-compact 10000mAh portable charger with PowerIQ fast charging and USB-C bidirectional input/output.',
        'Slim 10000mAh Anker portable charger with high-speed PowerIQ USB-C charging.',
        295000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '18 Months Official Warranty',
        '[]'::jsonb, '[]'::jsonb,
        '[{"label":"Matte Black","sku":"ANK-PC10K-BLK","price":295000,"stock_quantity":25},{"label":"Arctic White","sku":"ANK-PC10K-WHT","price":295000,"stock_quantity":15}]'::jsonb
    ),
    (
        'KAZI-MC-ELEC-002', 'electronics', 'electronics', 'electronics-cables-chargers',
        'Anker 30W GaN Nano USB-C Fast Charger', NULL, 'Anker',
        'Pocket-sized 30W GaN wall charger with ActiveShield 2.0 thermal protection for phones and tablets.',
        'Compact 30W GaN USB-C charger with smart thermal safety for iPhone, Samsung, and iPad.',
        215000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '18 Months Official Warranty', '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-ELEC-003', 'electronics', 'electronics', 'electronics-cables-chargers',
        'Anker PowerLine III Braided USB-C Cable (1.8m)', NULL, 'Anker',
        'Reinforced double-braided nylon USB-C to USB-C 60W fast-charging cable tested to 25,000 bends.',
        'Durable 1.8m braided 60W USB-C to USB-C fast-charging cable.',
        115000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '12 Months Warranty', '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-ELEC-004', 'electronics', 'electronics', 'electronics-audio-earphones',
        'Apple AirPods (USB-C) Wireless Earbuds', NULL, 'Apple',
        'Spatial audio wireless earbuds with H2 chip, crisp voice isolation, and MagSafe USB-C charging case.',
        'Apple AirPods with USB-C charging case, adaptive sound, and all-day battery life.',
        1850000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '1 Year Apple Limited Warranty', '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-ELEC-005', 'electronics', 'electronics', 'electronics-cables-chargers',
        'Apple 20W USB-C Power Adapter', NULL, 'Apple',
        'Original Apple 20W USB-C wall adapter for rapid charging of iPhone, iPad, and AirPods.',
        'Genuine Apple 20W USB-C fast wall charger.',
        265000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '1 Year Apple Limited Warranty', '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-ELEC-006', 'electronics', 'electronics', 'electronics-audio-earphones',
        'Samsung Galaxy Buds FE ANC Earbuds', NULL, 'Samsung',
        'Ergonomic true wireless earbuds with Active Noise Cancellation, deep bass driver, and wingtip comfort.',
        'Samsung Galaxy Buds FE with Active Noise Cancellation and 30-hour total playback.',
        820000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '1 Year Official Warranty',
        '[]'::jsonb, '[]'::jsonb,
        '[{"label":"Graphite","sku":"SAM-BUDSFE-GRP","price":820000,"stock_quantity":20},{"label":"White","sku":"SAM-BUDSFE-WHT","price":820000,"stock_quantity":15}]'::jsonb
    ),
    (
        'KAZI-MC-ELEC-007', 'electronics', 'electronics', 'electronics-cables-chargers',
        'Samsung 25W Super Fast Wall Charger', NULL, 'Samsung',
        'Official Samsung PD 3.0 25W USB-C wall adapter supporting Super Fast Charging for Galaxy devices.',
        'Official 25W USB-C PD Super Fast Charger for Samsung Galaxy smartphones.',
        185000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '6 Months Official Warranty', '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-ELEC-008', 'electronics', 'electronics', 'electronics-mobile-acc',
        'MagSafe Silicone Protective Phone Case', NULL, 'House / Unbranded',
        'Soft-touch liquid silicone phone case with microfiber lining and built-in magnetic MagSafe ring.',
        'Shock-absorbing soft silicone MagSafe case with plush inner lining.',
        85000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '30 Days Replacement',
        '[]'::jsonb, '[]'::jsonb,
        '[{"label":"Midnight Black","sku":"CASE-MS-BLK","price":85000,"stock_quantity":40},{"label":"Deep Navy","sku":"CASE-MS-NVY","price":85000,"stock_quantity":30},{"label":"Forest Green","sku":"CASE-MS-GRN","price":85000,"stock_quantity":25}]'::jsonb
    ),
    (
        'KAZI-MC-ELEC-009', 'electronics', 'electronics', 'electronics-mobile-acc',
        'Tempered Glass 9H Privacy Screen Protector (2-Pack)', NULL, 'House / Unbranded',
        '28-degree anti-spy 9H tempered glass with oleophobic coating and bubble-free alignment frame.',
        '2-pack of 9H anti-peep tempered glass screen protectors with easy alignment kit.',
        55000, 'BDT', 'pack', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '7 Days Fit Guarantee', '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-ELEC-010', 'electronics', 'electronics', 'electronics-smart-gadgets',
        'AMOLED Smart Fitness Tracker Band (IP68)', NULL, 'Kazi Signature',
        '1.47-inch AMOLED smart band with heart-rate, SpO2, sleep tracking, 100+ workout modes, and 14-day battery.',
        'Waterproof IP68 AMOLED fitness tracker with 14-day battery and 24/7 health sensors.',
        345000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '1 Year Seller Warranty', '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-ELEC-011', 'electronics', 'electronics', 'electronics-audio-earphones',
        'Anker Soundcore Portable Waterproof Mini Speaker', NULL, 'Anker',
        'IPX7 waterproof Bluetooth 5.3 speaker with BassUp technology and 12-hour continuous playtime.',
        'Compact waterproof Bluetooth speaker with punchy bass and 12-hour battery.',
        320000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '12 Months Warranty', '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-ELEC-012', 'electronics', 'electronics', 'electronics-home-appliances',
        'Electric Stainless Steel Rapid Boil Kettle (1.7L)', NULL, 'Kazi Signature',
        '2200W cordless stainless steel electric kettle with auto shut-off, boil-dry protection, and 360-degree base.',
        'Fast-boil 1.7L stainless steel cordless kettle with automatic safety shut-off.',
        195000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '1 Year Motor/Coil Warranty', '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),

    -- =========================================================================
    -- 5. FASHION (12 items — default_sku_variants for Size/Color)
    -- =========================================================================
    (
        'KAZI-MC-FASH-001', 'fashion', 'fashion', 'fashion-mens-clothing',
        'Premium 100% Cotton Crew-Neck T-Shirt', NULL, 'Kazi Signature',
        'Breathable 200 GSM combed ring-spun cotton everyday crew-neck tee with reinforced ribbed collar.',
        'Heavyweight 200 GSM 100% combed cotton crew-neck T-shirt in a clean modern fit.',
        85000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[]'::jsonb, '[]'::jsonb,
        '[{"label":"S / Charcoal","sku":"TSH-CHR-S","price":85000,"stock_quantity":20},{"label":"M / Charcoal","sku":"TSH-CHR-M","price":85000,"stock_quantity":30},{"label":"L / Charcoal","sku":"TSH-CHR-L","price":85000,"stock_quantity":30},{"label":"XL / Navy","sku":"TSH-NVY-XL","price":85000,"stock_quantity":20}]'::jsonb
    ),
    (
        'KAZI-MC-FASH-002', 'fashion', 'fashion', 'fashion-mens-clothing',
        'Slim-Fit Oxford Button-Down Shirt', NULL, 'Kazi Signature',
        'Tailored breathable cotton Oxford weave shirt suitable for office wear or smart-casual weekends.',
        'Crisp slim-fit cotton Oxford button-down shirt for work and weekend styling.',
        185000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[]'::jsonb, '[]'::jsonb,
        '[{"label":"M / Sky Blue","sku":"OXF-SKY-M","price":185000,"stock_quantity":20},{"label":"L / Sky Blue","sku":"OXF-SKY-L","price":185000,"stock_quantity":25},{"label":"XL / White","sku":"OXF-WHT-XL","price":185000,"stock_quantity":15}]'::jsonb
    ),
    (
        'KAZI-MC-FASH-003', 'fashion', 'fashion', 'fashion-mens-clothing',
        'Stretch Tapered Chino Trousers', NULL, 'House / Unbranded',
        '98% cotton 2% elastane stretch twill chinos with clean tapered leg and all-day comfort.',
        'Smart stretch-cotton tapered chinos crafted for all-day comfort.',
        210000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[]'::jsonb, '[]'::jsonb,
        '[{"label":"30 / Khaki","sku":"CHN-KHK-30","price":210000,"stock_quantity":15},{"label":"32 / Khaki","sku":"CHN-KHK-32","price":210000,"stock_quantity":25},{"label":"34 / Black","sku":"CHN-BLK-34","price":210000,"stock_quantity":20}]'::jsonb
    ),
    (
        'KAZI-MC-FASH-004', 'fashion', 'fashion', 'fashion-womens-clothing',
        'Handloom Cotton Embroidered Kurti', NULL, 'House / Unbranded',
        'Soft breathable handloom cotton kurti featuring delicate neckline threadwork and side slits.',
        'Artisan handloom cotton kurti with subtle tonal embroidery for everyday elegance.',
        195000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[]'::jsonb, '[]'::jsonb,
        '[{"label":"S","sku":"KRT-HND-S","price":195000,"stock_quantity":15},{"label":"M","sku":"KRT-HND-M","price":195000,"stock_quantity":25},{"label":"L","sku":"KRT-HND-L","price":195000,"stock_quantity":20},{"label":"XL","sku":"KRT-HND-XL","price":195000,"stock_quantity":15}]'::jsonb
    ),
    (
        'KAZI-MC-FASH-005', 'fashion', 'fashion', 'fashion-womens-clothing',
        'Lightweight Linen Midi Summer Dress', NULL, 'Kazi Signature',
        'Airy linen-cotton blend midi dress with relaxed waist tie and deep side pockets.',
        'Breathable linen-blend midi dress with waist tie and pockets for warm-weather comfort.',
        265000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[]'::jsonb, '[]'::jsonb,
        '[{"label":"S / Olive","sku":"DRS-OLV-S","price":265000,"stock_quantity":15},{"label":"M / Beige","sku":"DRS-BGE-M","price":265000,"stock_quantity":20},{"label":"L / Olive","sku":"DRS-OLV-L","price":265000,"stock_quantity":15}]'::jsonb
    ),
    (
        'KAZI-MC-FASH-006', 'fashion', 'fashion', 'fashion-mens-clothing',
        'Essential Fleece Pullover Hoodie', NULL, 'Kazi Signature',
        '320 GSM brushed cotton-fleece hoodie with double-lined hood and kangaroo pocket.',
        'Cozy 320 GSM brushed fleece pullover hoodie for cool evenings and travel.',
        225000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[]'::jsonb, '[]'::jsonb,
        '[{"label":"M / Heather Grey","sku":"HDY-GRY-M","price":225000,"stock_quantity":20},{"label":"L / Black","sku":"HDY-BLK-L","price":225000,"stock_quantity":25},{"label":"XL / Black","sku":"HDY-BLK-XL","price":225000,"stock_quantity":15}]'::jsonb
    ),
    (
        'KAZI-MC-FASH-007', 'fashion', 'fashion', 'fashion-footwear',
        'Breathable Knit Everyday Running Sneakers', NULL, 'Kazi Signature',
        'Lightweight engineered mesh running shoes with cushioned EVA midsole and high-grip rubber outsole.',
        'Featherlight breathable knit sneakers with responsive EVA cushioning.',
        345000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[]'::jsonb, '[]'::jsonb,
        '[{"label":"UK 7","sku":"SNK-KNT-7","price":345000,"stock_quantity":12},{"label":"UK 8","sku":"SNK-KNT-8","price":345000,"stock_quantity":18},{"label":"UK 9","sku":"SNK-KNT-9","price":345000,"stock_quantity":18},{"label":"UK 10","sku":"SNK-KNT-10","price":345000,"stock_quantity":10}]'::jsonb
    ),
    (
        'KAZI-MC-FASH-008', 'fashion', 'fashion', 'fashion-footwear',
        'Classic Leather Slip-On Loafers', NULL, 'House / Unbranded',
        'Hand-stitched full-grain leather loafers with memory foam insole for effortless smart-casual wear.',
        'Timeless full-grain leather slip-on loafers with cushioned insole.',
        385000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[]'::jsonb, '[]'::jsonb,
        '[{"label":"UK 7 / Tan","sku":"LFR-TAN-7","price":385000,"stock_quantity":10},{"label":"UK 8 / Tan","sku":"LFR-TAN-8","price":385000,"stock_quantity":15},{"label":"UK 9 / Black","sku":"LFR-BLK-9","price":385000,"stock_quantity":15}]'::jsonb
    ),
    (
        'KAZI-MC-FASH-009', 'fashion', 'fashion', 'fashion-bags-accessories',
        'Water-Resistant 15.6" Commuter Laptop Backpack', NULL, 'Kazi Signature',
        'Minimalist water-repellent oxford fabric backpack with padded 15.6-inch laptop sleeve and luggage strap.',
        'Sleek water-resistant commuter backpack with padded 15.6" laptop compartment.',
        275000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '6 Months Zipper Warranty',
        '[]'::jsonb, '[]'::jsonb,
        '[{"label":"Matte Black","sku":"BPK-CMT-BLK","price":275000,"stock_quantity":25},{"label":"Slate Grey","sku":"BPK-CMT-SLT","price":275000,"stock_quantity":20}]'::jsonb
    ),
    (
        'KAZI-MC-FASH-010', 'fashion', 'fashion', 'fashion-bags-accessories',
        'Minimalist Crossbody Everyday Tote Bag', NULL, 'House / Unbranded',
        'Structured vegan leather tote with detachable crossbody strap and interior zip organizer.',
        'Structured everyday vegan-leather tote with convertible crossbody strap.',
        235000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[]'::jsonb, '[]'::jsonb,
        '[{"label":"Warm Tan","sku":"TOT-MIN-TAN","price":235000,"stock_quantity":20},{"label":"Classic Black","sku":"TOT-MIN-BLK","price":235000,"stock_quantity":25}]'::jsonb
    ),
    (
        'KAZI-MC-FASH-011', 'fashion', 'fashion', 'fashion-beauty-cosmetics',
        'Hydrating SPF 50+ Invisible Daily Sunscreen (50ml)', NULL, 'House / Unbranded',
        'Broad-spectrum PA++++ lightweight gel sunscreen with hyaluronic acid and zero white cast.',
        'Lightweight SPF 50+ PA++++ daily gel sunscreen with zero white cast.',
        145000, 'BDT', 'tube', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', 730,
        false, NULL, NULL, 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-FASH-012', 'fashion', 'fashion', 'fashion-beauty-cosmetics',
        'Vitamin C Brightening Facial Serum (30ml)', NULL, 'House / Unbranded',
        '15% stabilized Vitamin C + E + Ferulic Acid dropper serum for radiant, even-toned skin.',
        '30ml brightening 15% Vitamin C antioxidant serum for daily skincare.',
        165000, 'BDT', 'bottle', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', 730,
        false, NULL, NULL, 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),

    -- =========================================================================
    -- 6. RETAIL (12 items — Home, Kitchen & Everyday Retail)
    -- =========================================================================
    (
        'KAZI-MC-RET-001', 'retail', 'retail', 'retail-home-living',
        'Insulated Stainless Steel Travel Tumbler (500ml)', NULL, 'Kazi Signature',
        'Double-wall vacuum insulated 304 stainless steel flask keeping drinks cold 24h or hot 12h.',
        'Leak-proof 500ml vacuum-insulated stainless steel travel tumbler.',
        135000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[]'::jsonb, '[]'::jsonb,
        '[{"label":"Matte Black","sku":"TMB-500-BLK","price":135000,"stock_quantity":30},{"label":"Sage Green","sku":"TMB-500-SGE","price":135000,"stock_quantity":25}]'::jsonb
    ),
    (
        'KAZI-MC-RET-002', 'retail', 'retail', 'retail-home-living',
        '12-Piece Ceramic Dinner Set (Service for 4)', NULL, 'Kazi Signature',
        'Microwave and dishwasher safe stoneware set including 4 dinner plates, 4 side plates, and 4 bowls.',
        'Modern 12-piece ceramic stoneware dinnerware set serving four.',
        460000, 'BDT', 'dinner_set_12', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-RET-003', 'retail', 'retail', 'retail-home-living',
        'Borosilicate Glass Airtight Food Containers (Set of 4)', NULL, 'House / Unbranded',
        'Oven-safe borosilicate glass meal-prep containers with snap-lock silicone airtight lids.',
        'Set of 4 leak-proof borosilicate glass food storage containers with locking lids.',
        195000, 'BDT', 'set', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-RET-004', 'retail', 'retail', 'retail-home-living',
        'Non-Stick Forged Aluminium Frying Pan (26cm)', NULL, 'Kazi Signature',
        'PFOA-free granite non-stick skillet with induction-compatible base and stay-cool ergonomic handle.',
        '26cm PFOA-free forged aluminium non-stick frying pan for gas and induction.',
        215000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '1 Year Coating Warranty', '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-RET-005', 'retail', 'retail', 'retail-home-living',
        'Microfiber Quick-Dry Bath Towel Set (2 pcs)', NULL, 'House / Unbranded',
        'Plush 550 GSM ultra-absorbent quick-drying bath towels (70x140cm) in a 2-piece value set.',
        'Set of 2 soft, fast-drying plush bath towels for home or gym.',
        145000, 'BDT', 'set', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-RET-006', 'retail', 'retail', 'retail-home-living',
        'Aromatic Soy Wax Scented Candle (Vanilla & Oud)', NULL, 'Kazi Signature',
        'Hand-poured natural soy wax candle in amber glass jar offering 45 hours of clean warm burn.',
        'Natural soy wax candle infused with warm vanilla and smoky oud (45-hour burn).',
        125000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-RET-007', 'retail', 'retail', 'retail-electronics-acc',
        'Foldable Aluminium Magnetic Desk Phone Stand', NULL, 'House / Unbranded',
        '360-degree adjustable anodized aluminium desktop stand compatible with all smartphones and mini tablets.',
        'Sturdy foldable aluminium desk stand for hands-free calls and video viewing.',
        95000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '6 Months Warranty', '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-RET-008', 'retail', 'retail', 'retail-electronics-acc',
        '4-Socket Surge Protector Extension Lead with USB (2m)', NULL, 'House / Unbranded',
        'Fire-retardant 4-way power strip with individual switches, surge protection, and dual USB ports.',
        '2m 4-socket surge-protected extension strip with dual USB charging ports.',
        155000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '1 Year Warranty', '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-RET-009', 'retail', 'retail', 'retail-electronics-acc',
        'Rechargeable LED Touch Desk Study Lamp', NULL, 'Kazi Signature',
        'Eye-care flicker-free LED lamp with 3 colour temperatures, stepless dimming, and USB-C rechargeable battery.',
        'Cordless touch-dimmable LED desk lamp with 3 eye-care light modes.',
        165000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', '6 Months Warranty', '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-RET-010', 'retail', 'retail', 'retail-fashion-basics',
        'Compact Automatic Windproof Travel Umbrella', NULL, 'Kazi Signature',
        'One-button auto open/close fibreglass-rib windproof umbrella with water-repellent canopy.',
        'Compact windproof automatic travel umbrella that fits easily into any bag.',
        115000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    ),
    (
        'KAZI-MC-RET-011', 'retail', 'retail', 'retail-fashion-basics',
        '3-Pack Combed Cotton Crew Socks', NULL, 'House / Unbranded',
        'Breathable cushioned-sole combed cotton everyday crew socks in a 3-pair neutral pack.',
        '3-pair pack of soft breathable combed cotton everyday crew socks.',
        55000, 'BDT', 'pack', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL,
        '[]'::jsonb, '[]'::jsonb,
        '[{"label":"M (UK 6-8)","sku":"SCK-3PK-M","price":55000,"stock_quantity":40},{"label":"L (UK 9-11)","sku":"SCK-3PK-L","price":55000,"stock_quantity":40}]'::jsonb
    ),
    (
        'KAZI-MC-RET-012', 'retail', 'retail', 'retail-home-living',
        'Heavy-Duty Reusable Insulated Grocery Tote Bag', NULL, 'Kazi Signature',
        'Foldable thermal-lined shopping tote bag keeping chilled groceries fresh on the trip home.',
        'Spacious foldable thermal-insulated grocery tote bag for chilled and frozen items.',
        65000, 'BDT', 'pcs', 1.000,
        ARRAY[]::text[], ARRAY[]::text[], 'none', NULL::integer,
        false, NULL, NULL, 'ambient', NULL, '[]'::jsonb, '[]'::jsonb, '[]'::jsonb
    )
)
INSERT INTO master_products (
    master_category_id, vertical, service_slug, name, name_bn, brand, sku,
    description, ai_description, images, default_price, currency, unit, unit_value,
    dietary_tags, allergens, spice_level, shelf_life_days,
    requires_prescription, generic_name, dosage_strength, storage_type, warranty_text,
    default_modifier_groups, default_addons, default_sku_variants,
    is_active, created_at, updated_at
)
SELECT
    mc.id,
    s.vertical,
    s.service_slug,
    s.name,
    s.name_bn,
    s.brand,
    s.sku,
    s.description,
    s.ai_description,
    '{}'::varchar[],
    s.default_price,
    s.currency,
    s.unit,
    s.unit_value,
    s.dietary_tags,
    s.allergens,
    s.spice_level,
    s.shelf_life_days,
    s.requires_prescription,
    s.generic_name,
    s.dosage_strength,
    s.storage_type,
    s.warranty_text,
    s.default_modifier_groups,
    s.default_addons,
    s.default_sku_variants,
    true,
    now(),
    now()
FROM seed_data s
JOIN merchant_categories mc
  ON mc.slug = s.cat_slug
 AND mc.taxonomy_type = 'category'
 AND mc.is_active = true
WHERE NOT EXISTS (
    SELECT 1 FROM master_products mp WHERE mp.sku = s.sku
);

COMMIT;
