-- Add style_preset column to ads table for storing selected AI/visual style variant
ALTER TABLE ads ADD COLUMN IF NOT EXISTS style_preset VARCHAR(64) DEFAULT 'flash_urgency';
