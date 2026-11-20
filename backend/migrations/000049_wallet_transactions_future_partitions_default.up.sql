-- Migration 000049: Add DEFAULT partition for wallet_transactions so transactions beyond Jan 2027 never fail
CREATE TABLE IF NOT EXISTS wallet_transactions_default PARTITION OF wallet_transactions DEFAULT;
