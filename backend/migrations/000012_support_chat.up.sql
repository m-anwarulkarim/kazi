-- ============================================================================
-- Migration 000012: Support & Chat (4 tables)
-- ============================================================================

-- 1. support_tickets
CREATE TABLE support_tickets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_number   VARCHAR(20) UNIQUE NOT NULL,
    user_id         UUID NOT NULL REFERENCES users(id),
    order_id        UUID,
    category        VARCHAR(30) CHECK (category IN ('order_issue','payment','refund','account','driver','merchant','other')),
    subject         VARCHAR(200),
    description     TEXT,
    priority        VARCHAR(10) DEFAULT 'normal' CHECK (priority IN ('low','normal','high','urgent')),
    status          VARCHAR(20) DEFAULT 'open' CHECK (status IN ('open','in_progress','waiting','resolved','closed')),
    assigned_to     UUID REFERENCES users(id),
    resolution      TEXT,
    resolved_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_support_tickets_user_id ON support_tickets(user_id);
CREATE INDEX idx_support_tickets_status ON support_tickets(status);

-- 2. support_messages
CREATE TABLE support_messages (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id       UUID NOT NULL REFERENCES support_tickets(id) ON DELETE CASCADE,
    sender_id       UUID NOT NULL REFERENCES users(id),
    sender_role     VARCHAR(20),
    message         TEXT NOT NULL,
    attachments     VARCHAR(500)[],
    is_ai_generated BOOLEAN DEFAULT false,
    created_at      TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_support_messages_ticket_id ON support_messages(ticket_id);

-- 3. conversations
CREATE TABLE conversations (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id        UUID,
    type            VARCHAR(20) CHECK (type IN ('customer_driver','customer_merchant','customer_support')),
    participant_ids UUID[] NOT NULL,
    status          VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active','closed')),
    created_at      TIMESTAMPTZ DEFAULT now(),
    closed_at       TIMESTAMPTZ
);

CREATE INDEX idx_conversations_order_id ON conversations(order_id);

-- 4. messages
CREATE TABLE messages (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id     UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    sender_id           UUID NOT NULL REFERENCES users(id),
    content             TEXT NOT NULL,
    content_type        VARCHAR(20) DEFAULT 'text' CHECK (content_type IN ('text','image','location','audio','system')),
    media_url           VARCHAR(500),
    is_translated       BOOLEAN DEFAULT false,
    original_lang       VARCHAR(10),
    translated_text     TEXT,
    is_read             BOOLEAN DEFAULT false,
    read_at             TIMESTAMPTZ,
    created_at          TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_messages_conversation_id ON messages(conversation_id);
CREATE INDEX idx_messages_created_at ON messages(created_at);
