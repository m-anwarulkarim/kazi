ALTER TABLE merchant_booking_settings DROP COLUMN IF EXISTS min_slots_per_day;
ALTER TABLE merchant_booking_settings DROP COLUMN IF EXISTS notification_sound;
ALTER TABLE merchant_booking_settings DROP COLUMN IF EXISTS deposit_amount;
ALTER TABLE merchant_booking_settings DROP COLUMN IF EXISTS cancellation_policy_bn;
ALTER TABLE merchant_booking_settings DROP COLUMN IF EXISTS cancellation_policy;
ALTER TABLE merchant_booking_settings DROP COLUMN IF EXISTS allow_bill_split;
ALTER TABLE merchant_booking_settings DROP COLUMN IF EXISTS qr_ordering_enabled;
ALTER TABLE merchant_booking_settings DROP COLUMN IF EXISTS allow_group_order;
ALTER TABLE merchant_booking_settings DROP COLUMN IF EXISTS allow_preorder;

DROP TABLE IF EXISTS dinein_reviews;
DROP TABLE IF EXISTS dinein_staff_pins;
DROP TABLE IF EXISTS dinein_qr_rounds;
DROP TABLE IF EXISTS dinein_qr_sessions;

ALTER TABLE table_reservations DROP COLUMN IF EXISTS review_requested;
ALTER TABLE table_reservations DROP COLUMN IF EXISTS reminder_sent;
ALTER TABLE table_reservations DROP COLUMN IF EXISTS special_requests;
ALTER TABLE table_reservations DROP COLUMN IF EXISTS group_order_id;
ALTER TABLE table_reservations DROP COLUMN IF EXISTS preorder_id;
ALTER TABLE table_reservations DROP COLUMN IF EXISTS bill_split_mode;

DROP TABLE IF EXISTS dinein_group_members;
DROP TABLE IF EXISTS dinein_group_orders;
DROP TABLE IF EXISTS dinein_preorders;
DROP TABLE IF EXISTS dinein_notify_requests;
