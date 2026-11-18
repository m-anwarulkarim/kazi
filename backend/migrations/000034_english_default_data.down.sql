-- Revert default locale column setting back to 'bn' if rolled back
ALTER TABLE users ALTER COLUMN locale SET DEFAULT 'bn';
ALTER TABLE user_profiles ALTER COLUMN language_pref SET DEFAULT 'bn';
