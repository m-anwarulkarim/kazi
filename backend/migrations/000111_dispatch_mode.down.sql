ALTER TABLE zones
    DROP COLUMN IF EXISTS dispatch_max_candidates,
    DROP COLUMN IF EXISTS dispatch_radius_km,
    DROP COLUMN IF EXISTS dispatch_mode;
