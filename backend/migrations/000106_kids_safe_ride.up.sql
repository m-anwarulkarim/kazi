-- Migration 000106: KAZI Kids SafeRide™ Platform

CREATE TABLE IF NOT EXISTS child_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    parent_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    full_name VARCHAR(120) NOT NULL,
    date_of_birth DATE,
    age INT,
    gender VARCHAR(20),
    school_or_institution_name VARCHAR(200) NOT NULL,
    school_branch_or_campus VARCHAR(100),
    grade_or_class VARCHAR(50),
    photo_url TEXT,
    medical_or_allergy_notes TEXT,
    emergency_contact_phone VARCHAR(30) NOT NULL,
    country_code VARCHAR(10) NOT NULL DEFAULT 'US',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_child_profiles_parent ON child_profiles(parent_id);

CREATE TABLE IF NOT EXISTS authorized_guardians (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    child_id UUID NOT NULL REFERENCES child_profiles(id) ON DELETE CASCADE,
    full_name VARCHAR(120) NOT NULL,
    role_or_relation VARCHAR(60) NOT NULL, -- 'school_staff', 'teacher', 'relative', 'guardian', 'security_guard'
    phone VARCHAR(30) NOT NULL,
    photo_url TEXT,
    government_id_no VARCHAR(100),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_authorized_guardians_child ON authorized_guardians(child_id);

CREATE TABLE IF NOT EXISTS recurring_kids_rides (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    parent_id UUID NOT NULL REFERENCES users(id),
    child_id UUID NOT NULL REFERENCES child_profiles(id) ON DELETE CASCADE,
    days_of_week INT[] NOT NULL, -- e.g. {1,2,3,4,5}
    pickup_time TIME NOT NULL,
    return_pickup_time TIME,
    pickup_address TEXT NOT NULL,
    pickup_lat DOUBLE PRECISION NOT NULL,
    pickup_lng DOUBLE PRECISION NOT NULL,
    dropoff_address TEXT NOT NULL,
    dropoff_lat DOUBLE PRECISION NOT NULL,
    dropoff_lng DOUBLE PRECISION NOT NULL,
    preferred_driver_id UUID REFERENCES drivers(id),
    currency VARCHAR(10) NOT NULL DEFAULT 'USD',
    fare_estimate_per_trip BIGINT DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_recurring_kids_parent ON recurring_kids_rides(parent_id);

CREATE TABLE IF NOT EXISTS driver_care_certifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id UUID UNIQUE NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    background_check_provider VARCHAR(100),
    background_check_ref_no VARCHAR(150),
    childcare_certified BOOLEAN DEFAULT FALSE,
    first_aid_certified BOOLEAN DEFAULT FALSE,
    is_care_certified BOOLEAN DEFAULT FALSE,
    verified_by_admin_id UUID REFERENCES users(id),
    verified_at TIMESTAMP WITH TIME ZONE,
    total_kids_rides INT DEFAULT 0,
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Extensions to ride_trips table
ALTER TABLE ride_trips 
    ADD COLUMN IF NOT EXISTS is_kids_ride BOOLEAN DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS child_id UUID REFERENCES child_profiles(id),
    ADD COLUMN IF NOT EXISTS code_word VARCHAR(60),
    ADD COLUMN IF NOT EXISTS authorized_guardian_id UUID REFERENCES authorized_guardians(id),
    ADD COLUMN IF NOT EXISTS dropoff_photo_url TEXT,
    ADD COLUMN IF NOT EXISTS handed_over_to_name VARCHAR(120),
    ADD COLUMN IF NOT EXISTS handed_over_at TIMESTAMP WITH TIME ZONE,
    ADD COLUMN IF NOT EXISTS geofence_status VARCHAR(30) DEFAULT 'normal',
    ADD COLUMN IF NOT EXISTS car_seat_required BOOLEAN DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS car_seat_type VARCHAR(30) DEFAULT 'none',
    ADD COLUMN IF NOT EXISTS is_masked_calling_active BOOLEAN DEFAULT TRUE;

CREATE INDEX IF NOT EXISTS idx_ride_trips_is_kids ON ride_trips(is_kids_ride) WHERE is_kids_ride = TRUE;
