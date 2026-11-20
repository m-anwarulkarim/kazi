import { Smartphone } from 'lucide-svelte';

export type MethodKey = 'bkash' | 'nagad' | 'rocket' | 'bank' | 'wallet';
export type HistoryFilter = 'all' | 'pending' | 'processing' | 'completed' | 'failed' | 'cancelled';

export interface SavedPayoutAccount {
	default_method?: string;
	bkash_number?: string;
	nagad_number?: string;
	rocket_number?: string;
	bank_name?: string;
	bank_branch?: string;
	bank_account_number?: string;
	bank_account_name?: string;
	routing_number?: string;
}

export interface CashoutSummary {
	available_balance: number;
	pending_cashouts: number;
	pending_count?: number;
	total_cashed_out: number;
	total_earnings?: number;
	wallet_balance?: number;
	min_cashout?: number;
	max_daily_cashout?: number;
	today_cashed_out?: number;
	cash_held?: number;
	cash_netted?: number;
	deposit_required?: number;
	cash_limit?: number;
	cash_level?: string;
	saved_payout_account?: SavedPayoutAccount;
}

export interface CashoutRequest {
	id: string;
	amount: number;
	method: string;
	account_number: string;
	account_name?: string;
	status: string;
	reference_id?: string;
	failure_reason?: string;
	processed_at?: string;
	created_at: string;
}

export interface MethodConfig {
	value: MethodKey;
	labelBn: string;
	labelEn: string;
	badgeBn: string;
	badgeEn: string;
	etaBn: string;
	etaEn: string;
	icon: typeof Smartphone;
	iconBg: string;
	activeRing: string;
	pillCls: string;
}
