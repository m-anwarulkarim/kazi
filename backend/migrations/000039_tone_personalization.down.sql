ALTER TABLE user_taste_profiles
    DROP COLUMN IF EXISTS tone_style,
    DROP COLUMN IF EXISTS tone_sample_text,
    DROP COLUMN IF EXISTS tone_updated_at;
