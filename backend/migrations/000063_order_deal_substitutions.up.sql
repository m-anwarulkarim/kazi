-- Add 'negotiating' status to orders_status_check
ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_status_check;
ALTER TABLE orders ADD CONSTRAINT orders_status_check 
  CHECK (status::text = ANY (ARRAY['pending'::character varying, 'negotiating'::character varying, 'confirmed'::character varying, 'preparing'::character varying, 'ready'::character varying, 'picked_up'::character varying, 'on_the_way'::character varying, 'delivered'::character varying, 'cancelled'::character varying, 'refunded'::character varying]::text[]));

-- Create order_substitutions table for deal proposals, substitutions & customer counters
CREATE TABLE IF NOT EXISTS order_substitutions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL,
    original_item_id UUID NOT NULL REFERENCES order_items(id) ON DELETE CASCADE,
    proposed_product_id UUID NOT NULL REFERENCES products(id),
    proposed_product_name VARCHAR(200) NOT NULL,
    original_price BIGINT NOT NULL,
    regular_substitute_price BIGINT NOT NULL,
    offer_price BIGINT NOT NULL,
    discount_amount BIGINT DEFAULT 0,
    merchant_note TEXT,
    status VARCHAR(30) DEFAULT 'pending_customer',
    customer_selected_product_id UUID REFERENCES products(id),
    customer_note TEXT,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_order_substitutions_order_id ON order_substitutions(order_id);
CREATE INDEX IF NOT EXISTS idx_order_substitutions_status ON order_substitutions(status);
