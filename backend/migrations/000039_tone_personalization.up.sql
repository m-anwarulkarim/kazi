-- Phase 3: Communication-Tone Personalization for Smart Notifications

ALTER TABLE user_taste_profiles
    ADD COLUMN IF NOT EXISTS tone_style       VARCHAR(40),
    ADD COLUMN IF NOT EXISTS tone_sample_text TEXT,
    ADD COLUMN IF NOT EXISTS tone_updated_at  TIMESTAMPTZ;
