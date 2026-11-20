export interface FinanceSummary {
	total_gmv: number;
	total_commission: number;
	total_paid_out: number;
	pending_settlements: number;
	pending_settlement_count?: number;
	completed_orders: number;
	wallet_float: number;
	pending_driver_cashouts?: number;
	pending_cashout_count?: number;
	total_driver_paid_out?: number;
}

export interface MerchantSettlement {
	id: string;
	merchant_id: string;
	merchant_name: string;
	amount: number;
	fee?: number;
	net_amount?: number;
	method: string;
	account_number?: string;
	account_name?: string;
	status: 'pending' | 'processing' | 'awaiting_second_approval' | 'completed' | 'failed' | 'rejected' | 'cancelled' | string;
	approvals_count?: number;
	required_approvals?: number;
	awaiting_second_approval?: boolean;
	reference_no?: string | null;
	failure_reason?: string | null;
	requested_at: string;
	completed_at?: string | null;
}

export interface DriverCashout {
	id: string;
	driver_id: string;
	driver_name: string;
	driver_phone?: string;
	amount: number;
	method: string;
	account_number?: string;
	account_name?: string;
	status: 'pending' | 'processing' | 'awaiting_second_approval' | 'completed' | 'failed' | 'cancelled' | string;
	approvals_count?: number;
	required_approvals?: number;
	awaiting_second_approval?: boolean;
	reference_id?: string | null;
	failure_reason?: string | null;
	processed_at?: string | null;
	created_at: string;
}

export interface CommissionLedgerRow {
	id: string;
	merchant_id: string;
	merchant_name: string;
	order_id?: string;
	order_number: string;
	order_total: number;
	commission_rate: number;
	commission_amt: number;
	tax_on_commission?: number;
	net_to_merchant: number;
	created_at: string;
}

export type TabKey = 'settlements' | 'cashouts' | 'ledger';
export type StatusFilter = 'all' | 'pending' | 'processing' | 'completed' | 'failed_rejected' | 'cancelled';
