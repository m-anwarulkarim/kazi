ALTER TABLE products DROP COLUMN IF EXISTS barcode;
ALTER TABLE products DROP COLUMN IF EXISTS low_stock_alert;

ALTER TABLE merchants DROP COLUMN IF EXISTS holidays;
ALTER TABLE merchants DROP COLUMN IF EXISTS payout_schedule;
ALTER TABLE merchants DROP COLUMN IF EXISTS payout_method;
ALTER TABLE merchants DROP COLUMN IF EXISTS low_stock_threshold;
ALTER TABLE merchants DROP COLUMN IF EXISTS kds_enabled;
ALTER TABLE merchants DROP COLUMN IF EXISTS auto_accept_orders;

DROP TABLE IF EXISTS merchant_analytics_daily;
DROP TABLE IF EXISTS merchant_review_responses;
DROP TABLE IF EXISTS merchant_promotions;
DROP TABLE IF EXISTS merchant_staff;
DROP TABLE IF EXISTS merchant_stock_logs;
DROP TABLE IF EXISTS merchant_tax_invoices;
DROP TABLE IF EXISTS merchant_commission_ledger;
DROP TABLE IF EXISTS merchant_payouts;
DROP TABLE IF EXISTS merchant_onboarding_applications;
