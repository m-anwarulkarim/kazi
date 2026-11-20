ALTER TABLE ride_trips DROP CONSTRAINT IF EXISTS ride_trips_cancelled_by_check;
ALTER TABLE ride_trips ADD CONSTRAINT ride_trips_cancelled_by_check
    CHECK (cancelled_by IN ('rider', 'driver', 'system', 'admin'));
