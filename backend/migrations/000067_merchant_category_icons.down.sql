UPDATE merchant_categories SET icon_url = NULL
WHERE slug IN (
    'bengali', 'chinese', 'indian', 'pizza', 'burger', 'fast-food',
    'biryani', 'sweets', 'healthy', 'middle-eastern', 'cafe-tea', 'grocery'
);
