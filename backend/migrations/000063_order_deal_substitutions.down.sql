DROP TABLE IF EXISTS order_substitutions;

ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_status_check;
ALTER TABLE orders ADD CONSTRAINT orders_status_check 
  CHECK (status::text = ANY (ARRAY['pending'::character varying, 'confirmed'::character varying, 'preparing'::character varying, 'ready'::character varying, 'picked_up'::character varying, 'on_the_way'::character varying, 'delivered'::character varying, 'cancelled'::character varying, 'refunded'::character varying]::text[]));
