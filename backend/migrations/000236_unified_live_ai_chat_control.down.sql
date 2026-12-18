-- 000236_unified_live_ai_chat_control.down.sql

DELETE FROM system_settings WHERE key IN (
    'live_chat.ai_auto_reply_customer',
    'live_chat.ai_auto_reply_merchant',
    'live_chat.ai_auto_reply_rider',
    'live_chat.auto_pause_ai_on_admin_reply',
    'live_chat.human_wait_reply'
);

DROP INDEX IF EXISTS idx_ai_messages_conv_created;
DROP INDEX IF EXISTS idx_ai_conversations_session_key;
DROP INDEX IF EXISTS idx_ai_conversations_portal_status_last;

ALTER TABLE ai_messages
    DROP COLUMN IF EXISTS image_url,
    DROP COLUMN IF EXISTS sender_name,
    DROP COLUMN IF EXISTS sender_id,
    DROP COLUMN IF EXISTS sender_type;

ALTER TABLE ai_conversations
    DROP COLUMN IF EXISTS status,
    DROP COLUMN IF EXISTS last_sender_type,
    DROP COLUMN IF EXISTS last_message_preview,
    DROP COLUMN IF EXISTS unread_user_count,
    DROP COLUMN IF EXISTS unread_admin_count,
    DROP COLUMN IF EXISTS assigned_admin_name,
    DROP COLUMN IF EXISTS assigned_admin_id,
    DROP COLUMN IF EXISTS handled_by,
    DROP COLUMN IF EXISTS ai_enabled,
    DROP COLUMN IF EXISTS country_code,
    DROP COLUMN IF EXISTS driver_id,
    DROP COLUMN IF EXISTS merchant_name,
    DROP COLUMN IF EXISTS merchant_id,
    DROP COLUMN IF EXISTS user_phone,
    DROP COLUMN IF EXISTS user_name,
    DROP COLUMN IF EXISTS session_key,
    DROP COLUMN IF EXISTS portal;
