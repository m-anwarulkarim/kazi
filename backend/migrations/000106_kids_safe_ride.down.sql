-- Migration 000106 Down: KAZI Kids SafeRide™ Platform

ALTER TABLE ride_trips 
    DROP COLUMN IF EXISTS is_kids_ride,
    DROP COLUMN IF EXISTS child_id,
    DROP COLUMN IF EXISTS code_word,
    DROP COLUMN IF EXISTS authorized_guardian_id,
    DROP COLUMN IF EXISTS dropoff_photo_url,
    DROP COLUMN IF EXISTS handed_over_to_name,
    DROP COLUMN IF EXISTS handed_over_at,
    DROP COLUMN IF EXISTS geofence_status,
    DROP COLUMN IF EXISTS car_seat_required,
    DROP COLUMN IF EXISTS car_seat_type,
    DROP COLUMN IF EXISTS is_masked_calling_active;

DROP TABLE IF EXISTS driver_care_certifications;
DROP TABLE IF EXISTS recurring_kids_rides;
DROP TABLE IF EXISTS authorized_guardians;
DROP TABLE IF EXISTS child_profiles;
