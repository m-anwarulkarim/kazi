-- 000236_unified_live_ai_chat_control.up.sql
-- Unified Admin Live & AI Chat Control Center across Customer, Merchant, and Rider portals.

ALTER TABLE ai_conversations ALTER COLUMN user_id DROP NOT NULL;

ALTER TABLE ai_conversations
    ADD COLUMN IF NOT EXISTS portal VARCHAR(20) NOT NULL DEFAULT 'customer',
    ADD COLUMN IF NOT EXISTS session_key VARCHAR(120),
    ADD COLUMN IF NOT EXISTS user_name VARCHAR(160),
    ADD COLUMN IF NOT EXISTS user_phone VARCHAR(60),
    ADD COLUMN IF NOT EXISTS merchant_id UUID,
    ADD COLUMN IF NOT EXISTS merchant_name VARCHAR(180),
    ADD COLUMN IF NOT EXISTS driver_id UUID,
    ADD COLUMN IF NOT EXISTS country_code VARCHAR(8),
    ADD COLUMN IF NOT EXISTS ai_enabled BOOLEAN NOT NULL DEFAULT true,
    ADD COLUMN IF NOT EXISTS handled_by VARCHAR(20) NOT NULL DEFAULT 'ai',
    ADD COLUMN IF NOT EXISTS assigned_admin_id UUID,
    ADD COLUMN IF NOT EXISTS assigned_admin_name VARCHAR(160),
    ADD COLUMN IF NOT EXISTS unread_admin_count INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS unread_user_count INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS last_message_preview TEXT,
    ADD COLUMN IF NOT EXISTS last_sender_type VARCHAR(20),
    ADD COLUMN IF NOT EXISTS status VARCHAR(20) NOT NULL DEFAULT 'open';

CREATE INDEX IF NOT EXISTS idx_ai_conversations_portal_status_last
    ON ai_conversations (portal, status, last_message_at DESC);

CREATE INDEX IF NOT EXISTS idx_ai_conversations_session_key
    ON ai_conversations (session_key)
    WHERE session_key IS NOT NULL;

ALTER TABLE ai_messages
    ADD COLUMN IF NOT EXISTS sender_type VARCHAR(20) NOT NULL DEFAULT 'user',
    ADD COLUMN IF NOT EXISTS sender_id UUID,
    ADD COLUMN IF NOT EXISTS sender_name VARCHAR(160),
    ADD COLUMN IF NOT EXISTS image_url TEXT;

CREATE INDEX IF NOT EXISTS idx_ai_messages_conv_created
    ON ai_messages (conversation_id, created_at ASC);

INSERT INTO system_settings (key, value, description, setting_group) VALUES
    ('live_chat.ai_auto_reply_customer', 'true', 'Enable AI auto-reply for Customer Kazi AI chat widget', 'live_chat'),
    ('live_chat.ai_auto_reply_merchant', 'true', 'Enable AI auto-reply for Merchant Portal Kazi AI chat widget', 'live_chat'),
    ('live_chat.ai_auto_reply_rider', 'true', 'Enable AI auto-reply for Rider Portal Kazi AI chat widget', 'live_chat'),
    ('live_chat.auto_pause_ai_on_admin_reply', 'true', 'Automatically pause AI auto-reply when an Admin replies in a live chat thread', 'live_chat'),
    ('live_chat.human_wait_reply', '"Thanks for messaging KAZI Support! A live support agent will reply to you here shortly."', 'Auto-acknowledgement message sent when AI auto-reply is OFF and no admin has replied yet', 'live_chat')
ON CONFLICT (key) DO NOTHING;
