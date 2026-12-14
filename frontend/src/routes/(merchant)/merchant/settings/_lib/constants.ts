/**
 * Shared types and static configuration for the Merchant Settings console
 * (/merchant/settings), including store profile, schedule days, and payout methods.
 */

export interface RestaurantDetails {
	id: string;
	slug?: string;
	business_name: string;
	description: string;
	meta_title?: string | null;
	meta_description?: string | null;
	meta_keywords?: string[];
	phone?: string;
	email?: string;
	owner_name?: string;
	tax_id?: string;
	full_address: string;
	landmark?: string;
	postcode?: string;
	city_name?: string;
	business_models?: string[];
	cod_enabled?: boolean;
	cod_status?: 'disabled' | 'pending_approval' | 'approved' | 'rejected' | string;
	logo_url: string;
	cover_image_url?: string;
	banner_url?: string;
	prep_time_avg?: number;
	avg_prep_time?: number;
	min_order_amount?: number;
	config?: { min_order_amount?: number; needs_location?: boolean };
	location?: { lat: number; lng: number };
	/** Internal kitchen/prep-staff estimate (minutes) — never shown to customers. */
	avg_prep_time_mins?: number | null;
	/** Customer-facing delivery ETA (minutes) shown on the storefront. */
	customer_delivery_time_mins?: number | null;
	/** Radius (in the country's distance_unit — km or miles) within which delivery is free. */
	free_delivery_radius?: number;
	/** Minor currency units (paisa/pence/cents) — order subtotal at/above this waives the delivery fee within free_delivery_radius. */
	free_delivery_min_order?: number;
	/** Minor currency units (paisa/pence/cents) charged per extra mile/km beyond free_delivery_radius. */
	extra_per_mile_charge?: number;
	/** Hard delivery cutoff (in the country's distance_unit) — null/unset falls back to the platform default. */
	max_delivery_radius?: number | null;
	/** Store-level VAT% override: null = inherit country default, 0 = exempt, otherwise a custom %. */
	vat_rate_override?: number | null;
	auto_accept_orders?: boolean;
	auto_print_orders?: boolean;
	auto_print_format?: 'kot' | 'receipt' | 'both';
	auto_print_copies?: number;
	commission_rate: number;
	is_featured?: boolean;
	status?: string;
	operating_hours?: Array<{
		day: string;
		open: string;
		close: string;
		slot?: string;
		is_24_7?: boolean;
		closed?: boolean;
	}>;
}

export type PayoutMethod = 'bkash' | 'nagad' | 'rocket' | 'bank' | 'wallet';

/** Merchant settlement account details saved for automated and manual payouts. */
export interface MerchantPayoutAccount {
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

/** Supported settlement payout rail cards rendered in the Payout Settings tab. */
export const PAYOUT_METHODS: {
	id: PayoutMethod;
	labelBn: string;
	labelEn: string;
	hintBn: string;
	hintEn: string;
	accent: string;
}[] = [
	{
		id: 'bkash',
		labelBn: '',
		labelEn: 'bKash',
		hintBn: '',
		hintEn: '11-digit MFS',
		accent: 'border-pink-500 bg-pink-50/80 text-pink-700 dark:bg-pink-500/15 dark:text-pink-300 dark:border-pink-500/60'
	},
	{
		id: 'nagad',
		labelBn: '',
		labelEn: 'Nagad',
		hintBn: '',
		hintEn: '11-digit MFS',
		accent: 'border-orange-500 bg-orange-50/80 text-orange-700 dark:bg-orange-500/15 dark:text-orange-300 dark:border-orange-500/60'
	},
	{
		id: 'rocket',
		labelBn: '',
		labelEn: 'Rocket',
		hintBn: '',
		hintEn: '11–12 digits',
		accent: 'border-purple-500 bg-purple-50/80 text-purple-700 dark:bg-purple-500/15 dark:text-purple-300 dark:border-purple-500/60'
	},
	{
		id: 'bank',
		labelBn: '',
		labelEn: 'Bank Transfer',
		hintBn: '',
		hintEn: 'Direct EFT/NPSB',
		accent: 'border-indigo-500 bg-indigo-50/80 text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-300 dark:border-indigo-500/60'
	},
	{
		id: 'wallet',
		labelBn: '',
		labelEn: 'KAZI Wallet',
		hintBn: '',
		hintEn: 'Instant balance',
		accent: 'border-primary bg-primary/10 text-primary dark:bg-violet-500/20 dark:text-violet-300 dark:border-violet-400/60'
	}
];

/** Supported business model options for merchant stores. */
export const BUSINESS_MODEL_OPTIONS = [
	{ value: 'B2C', label: 'B2C', hint: 'Direct to Consumer' },
	{ value: 'B2B', label: 'B2B', hint: 'Business / Wholesale' },
	{ value: 'C2C', label: 'C2C', hint: 'Peer-to-Peer' },
	{ value: 'D2C', label: 'D2C', hint: 'Direct-to-Consumer' }
] as const;

/** Ordered days of the week used by the merchant operating-hours scheduler. */
export const WEEK_DAYS = [
	{ key: 'Mon', en: 'Mon', bn: '' },
	{ key: 'Tue', en: 'Tue', bn: '' },
	{ key: 'Wed', en: 'Wed', bn: '' },
	{ key: 'Thu', en: 'Thu', bn: '' },
	{ key: 'Fri', en: 'Fri', bn: '' },
	{ key: 'Sat', en: 'Sat', bn: '' },
	{ key: 'Sun', en: 'Sun', bn: '' }
];
