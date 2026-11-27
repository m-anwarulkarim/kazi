INSERT INTO system_settings (key, value, setting_group, description, created_at, updated_at)
VALUES ('order-settings.checkout_flow_mode', '"multi_step"', 'order-settings', 'Checkout flow style: multi_step or single_page', NOW(), NOW())
ON CONFLICT (key) DO NOTHING;
