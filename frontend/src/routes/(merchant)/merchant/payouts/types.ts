import { Smartphone } from 'lucide-svelte';

export type MethodKey = 'bkash' | 'nagad' | 'rocket' | 'bank' | 'wallet';
export type HistoryFilter = 'all' | 'pending' | 'processing' | 'completed' | 'failed_rejected' | 'cancelled';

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

export interface PayoutSummary {
	available_balance: number;
	pending_payouts: number;
	pending_count?: number;
	total_paid_out: number;
	total_fees_paid?: number;
	lifetime_revenue?: number;
	lifetime_commission?: number;
	lifetime_net?: number;
	this_month_revenue: number;
	this_month_commission: number;
	commission_rate?: number;
	mfs_fee_percent?: number;
	wallet_balance?: number;
	min_payout?: number;
	max_daily_payout?: number;
	today_payouts?: number;
	saved_payout_account?: SavedPayoutAccount;
	instant_available?: number;
	settled_available?: number;
	reserve?: number;
	clawback_due?: number;
	unsettled_legacy_orders?: number;
	settlement_cycle?: string;
	cycle_start?: string;
}

export interface MerchantPayout {
	id: string;
	amount: number;
	fee: number;
	net_amount: number;
	method: string;
	account_number?: string;
	account_name?: string;
	reference_id?: string;
	failure_reason?: string;
	status: string;
	settled_at?: string;
	created_at: string;
}

export interface CommissionEntry {
	id: string;
	order_id: string;
	order_number?: string;
	order_status?: string;
	payment_method?: string;
	order_total: number;
	commission_rate: number;
	commission_amt: number;
	tax_on_commission?: number;
	net_to_merchant: number;
	created_at: string;
}

export interface MethodConfig {
	value: MethodKey;
	labelBn: string;
	labelEn: string;
	etaBn: string;
	etaEn: string;
	isMfs: boolean;
	icon: typeof Smartphone;
	iconBg: string;
	activeRing: string;
	pillCls: string;
}
