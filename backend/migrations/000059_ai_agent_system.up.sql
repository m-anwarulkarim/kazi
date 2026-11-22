-- User food preferences (learned from order history + explicit)
CREATE TABLE IF NOT EXISTS user_food_preferences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    preferred_cuisines JSONB DEFAULT '[]'::jsonb,
    preferred_items JSONB DEFAULT '[]'::jsonb,
    dietary_restrictions JSONB DEFAULT '[]'::jsonb,
    spice_level TEXT DEFAULT 'medium',
    price_range_min BIGINT DEFAULT 0,
    price_range_max BIGINT DEFAULT 100000,
    favorite_merchants JSONB DEFAULT '[]'::jsonb,
    disliked_items JSONB DEFAULT '[]'::jsonb,
    auto_learned BOOLEAN DEFAULT true,
    last_analyzed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now(),
    UNIQUE(user_id)
);
CREATE INDEX IF NOT EXISTS idx_user_food_pref_user ON user_food_preferences(user_id);

-- AI agent orders audit trail
CREATE TABLE IF NOT EXISTS ai_order_audit (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    conversation_id UUID REFERENCES ai_conversations(id),
    order_id UUID REFERENCES orders(id),
    action TEXT NOT NULL,
    tool_name TEXT,
    tool_input JSONB,
    tool_output JSONB,
    ai_confidence REAL DEFAULT 0,
    user_confirmed BOOLEAN DEFAULT false,
    spending_amount BIGINT DEFAULT 0,
    status TEXT DEFAULT 'pending',
    error_message TEXT,
    created_at TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_ai_order_audit_user ON ai_order_audit(user_id);
CREATE INDEX IF NOT EXISTS idx_ai_order_audit_order ON ai_order_audit(order_id);
CREATE INDEX IF NOT EXISTS idx_ai_order_audit_conv ON ai_order_audit(conversation_id);
