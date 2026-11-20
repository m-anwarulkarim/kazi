-- ============================================================================
-- Migration 000047: Allow guest/unauthenticated AI conversations (NULL user_id)
-- ============================================================================

ALTER TABLE ai_conversations ALTER COLUMN user_id DROP NOT NULL;
