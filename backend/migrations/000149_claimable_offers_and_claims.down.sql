DELETE FROM claimable_offers WHERE title = 'Mystery Reward Box';
DELETE FROM coupons WHERE code IN ('WELCOME100', 'WELCOME5GBP');

DROP TABLE IF EXISTS offer_claims;
DROP TABLE IF EXISTS claimable_offers;
