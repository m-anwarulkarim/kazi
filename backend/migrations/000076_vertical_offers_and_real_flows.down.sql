DROP INDEX IF EXISTS idx_service_bookings_ticket_code;
DROP INDEX IF EXISTS idx_service_bookings_offer_status;
DROP INDEX IF EXISTS idx_service_offers_vertical_active;

ALTER TABLE charity_donations DROP COLUMN IF EXISTS donor_note, DROP COLUMN IF EXISTS offer_id;
ALTER TABLE home_service_bookings DROP COLUMN IF EXISTS notes, DROP COLUMN IF EXISTS offer_id;
ALTER TABLE travel_bookings DROP COLUMN IF EXISTS offer_id;
ALTER TABLE transport_tickets DROP COLUMN IF EXISTS offer_id;
ALTER TABLE event_tickets DROP COLUMN IF EXISTS offer_id;
ALTER TABLE telehealth_sessions
    DROP COLUMN IF EXISTS prescription_notes,
    DROP COLUMN IF EXISTS meeting_url,
    DROP COLUMN IF EXISTS doctor_name,
    DROP COLUMN IF EXISTS offer_id;

ALTER TABLE service_bookings
    DROP COLUMN IF EXISTS review_comment,
    DROP COLUMN IF EXISTS rating,
    DROP COLUMN IF EXISTS notes,
    DROP COLUMN IF EXISTS payment_status,
    DROP COLUMN IF EXISTS quantity,
    DROP COLUMN IF EXISTS seat_labels,
    DROP COLUMN IF EXISTS ticket_code,
    DROP COLUMN IF EXISTS domain_table,
    DROP COLUMN IF EXISTS domain_record_id,
    DROP COLUMN IF EXISTS offer_id;

DROP TABLE IF EXISTS service_offers;
