-- Reverse Migration 026: Phase 2 Extensions

ALTER TABLE wallet_transactions DROP CONSTRAINT IF EXISTS chk_wallet_txn_type;
ALTER TABLE wallet_transactions ADD CONSTRAINT chk_wallet_txn_type
    CHECK (type IN (
        'credit','debit','refund','cashback','bonus',
        'p2p_in','p2p_out','payout','topup'
    ));

DROP TABLE IF EXISTS iot_device_events;
DROP TABLE IF EXISTS subscription_box_items;
DROP TABLE IF EXISTS subscription_boxes;
DROP TABLE IF EXISTS return_shipments;
DROP TABLE IF EXISTS ride_trips;
DROP TABLE IF EXISTS group_expense_members;
DROP TABLE IF EXISTS group_expenses;
DROP TABLE IF EXISTS wallet_savings_pockets;
DROP TABLE IF EXISTS wallet_auto_topup_rules;
