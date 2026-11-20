export type Mode = 'sandbox' | 'live';

export type GatewayId = 'cod' | 'bkash' | 'nagad' | 'rocket' | 'sslcommerz' | 'wallet';

// Secrets are write-only: the API reports `<name>_set` / `<name>_last4`, never the value.
export const SECRET_FIELDS = ['store_pass', 'app_key', 'app_secret', 'password', 'private_key'] as const;
export type SecretField = (typeof SECRET_FIELDS)[number];

export const PAYMENT_TYPE_API = 'Automated Gateway (API)';

export interface PaymentMethodItem {
	id: string;
	provider: string;
	payment_type: string;
	account_number?: string;
	instruction?: string;
	is_default: boolean;
	is_active: boolean;
	enabled: boolean;
	mode: Mode;
	min_amount?: number; // paisa, 0 = none
	max_amount?: number; // paisa, 0 = none
	fee_pct?: number;
	sort_order?: number;
	store_id?: string;
	username?: string;
	merchant_id?: string;
	public_key?: string;
	base_url?: string;
	// not yet stored on the server (synthesised so it can be configured)
	virtual?: boolean;
	// <secret>_set / <secret>_last4
	[key: string]: any;
}

export interface Draft {
	provider: string;
	payment_type: string;
	account_number: string;
	instruction: string;
	enabled: boolean;
	is_default: boolean;
	mode: Mode;
	store_id: string;
	username: string;
	merchant_id: string;
	public_key: string;
	base_url: string;
	min_amount: number; // taka in the UI
	max_amount: number; // taka in the UI
	fee_pct: number;
	sort_order: number;
	secrets: Record<SecretField, string>;
}

export interface TestResult {
	ok: boolean;
	message?: string;
	latency_ms?: number;
	mode?: Mode;
}

export interface WebhookInfo {
	callback_url?: string;
	secret_configured?: boolean;
	last_callback_at?: string | null;
	last_callback_status?: string | null;
}

export interface HealthEntry {
	gateway?: string;
	success_rate_24h?: number;
	success?: number;
	failed?: number;
	avg_ms?: number;
}

export interface HistoryChange {
	field: string;
	old?: unknown;
	new?: unknown;
}

export interface HistoryEntry {
	id: string;
	admin_name?: string;
	at: string;
	gateway?: string;
	changes: HistoryChange[];
}

export interface ChecklistItem {
	key: 'credentials' | 'test' | 'webhook';
	ok: boolean;
}
