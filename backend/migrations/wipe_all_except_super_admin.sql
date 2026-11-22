BEGIN;

-- 1. Wipe Ads & Marketing
TRUNCATE TABLE 
  ad_impressions,
  ads,
  ad_sets,
  ad_campaigns,
  banners,
  promo_banners,
  campaigns,
  flash_sales,
  coupons,
  coupon_usages,
  geo_marketing_events
CASCADE;

-- 2. Wipe Orders, Logistics & Food
TRUNCATE TABLE 
  order_tracking,
  order_status_history,
  order_substitutions,
  order_time_extensions,
  order_items,
  orders,
  scheduled_orders,
  parcel_orders,
  fresh_market_orders,
  batch_delivery_items,
  batch_delivery_groups,
  courier_consignments,
  surplus_food_offers,
  surplus_food_listings
CASCADE;

-- 3. Wipe Rides & Drivers
TRUNCATE TABLE 
  ride_trips,
  rider_shift_bookings,
  rider_shift_slots,
  driver_shifts,
  driver_earnings,
  driver_payouts,
  driver_cashout_requests,
  driver_incentive_progress,
  driver_sos_events,
  rider_cash_deposit_requests,
  rider_cash_limits,
  driver_onboarding_applications,
  drivers
CASCADE;

-- 4. Wipe Products, Categories & Merchants
TRUNCATE TABLE 
  product_variant_options,
  product_variants,
  product_addons,
  products,
  product_categories,
  merchant_category_map,
  merchant_categories,
  merchant_analytics_daily,
  merchant_commission_ledger,
  merchant_onboarding_applications,
  merchant_payouts,
  merchant_promotions,
  merchant_review_responses,
  merchant_settlements,
  merchant_staff,
  merchant_stock_logs,
  merchant_tax_invoices,
  merchants
CASCADE;

-- 5. Wipe Finance, Wallets & Payments
TRUNCATE TABLE 
  payments,
  payment_gateway_logs,
  refunds,
  refund_claims,
  invoices,
  wallet_transactions,
  wallet_topup_intents,
  p2p_transfers,
  fin_journal_lines,
  fin_journal_entries,
  fin_reconciliation_runs,
  ledger_entries,
  wallets
CASCADE;

-- 6. Wipe Communications, Support & AI
TRUNCATE TABLE 
  notifications,
  smart_notification_logs,
  push_tokens,
  notification_preferences,
  support_ticket_messages,
  support_tickets,
  support_messages,
  messages,
  conversations,
  ai_messages,
  ai_conversations,
  ai_audit_logs,
  ai_order_audit,
  reviews,
  favorite_merchants
CASCADE;

-- 7. Wipe Analytics, Activity, Audit & Logs
TRUNCATE TABLE 
  visitor_logs,
  activity_logs,
  audit_logs,
  bot_activity_logs,
  anomaly_alerts,
  fraud_alerts,
  fraud_events,
  demand_heatmap_snapshots,
  carbon_tracking,
  charity_donations,
  event_tickets,
  experiment_assignments,
  experiments,
  game_rewards,
  gamification_challenges,
  home_service_bookings,
  import_jobs,
  kyc_verifications,
  mini_game_scores,
  service_bookings,
  telehealth_sessions,
  transport_tickets,
  travel_bookings,
  creator_storefronts,
  approval_votes,
  approval_requests,
  api_keys,
  webhooks
CASCADE;

-- 8. Wipe Social & User Relations
TRUNCATE TABLE 
  corporate_employees,
  corporate_accounts,
  family_members,
  family_accounts,
  group_members,
  group_accounts,
  loyalty_transactions,
  loyalty_accounts,
  referrals,
  referral_codes,
  user_addresses,
  user_behavior_events,
  user_challenge_progress,
  user_food_preferences,
  user_taste_profiles,
  user_profiles,
  user_reports,
  user_passkeys,
  user_sessions
CASCADE;

-- 9. Delete all non-super-admin users
DELETE FROM user_roles WHERE user_id NOT IN (SELECT id FROM users WHERE role = 'super_admin');
DELETE FROM admin_user_roles WHERE user_id NOT IN (SELECT id FROM users WHERE role = 'super_admin');
DELETE FROM users WHERE role != 'super_admin';

-- 10. Re-create clean empty wallets for remaining Super Admin accounts
INSERT INTO wallets (user_id, balance, currency, is_active, created_at, updated_at)
SELECT id, 0, 'BDT', true, now(), now()
FROM users WHERE role = 'super_admin'
ON CONFLICT (user_id) DO UPDATE SET balance = 0, is_active = true, updated_at = now();

COMMIT;
