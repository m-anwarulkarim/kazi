/**
 * Shared types and static configuration for the Merchant Settings console
 * (/merchant/settings), including store profile, schedule days, and payout methods.
 */

export interface RestaurantDetails {
	id: string;
	business_name: string;
	description: string;
	full_address: string;
	logo_url: string;
	cover_image_url?: string;
	banner_url?: string;
	prep_time_avg?: number;
	avg_prep_time?: number;
	min_order_amount?: number;
	config?: { min_order_amount?: number; needs_location?: boolean };
	location?: { lat: number; lng: number };
	auto_accept_orders?: boolean;
	auto_print_orders?: boolean;
	auto_print_format?: 'kot' | 'receipt' | 'both';
	auto_print_copies?: number;
	commission_rate: number;
	is_featured?: boolean;
	status?: string;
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
		labelBn: 'বিকাশ',
		labelEn: 'bKash',
		hintBn: '১১ ডিজিট নম্বর',
		hintEn: '11-digit MFS',
		accent: 'border-pink-500 bg-pink-50/80 text-pink-700 dark:bg-pink-500/15 dark:text-pink-300 dark:border-pink-500/60'
	},
	{
		id: 'nagad',
		labelBn: 'নগদ',
		labelEn: 'Nagad',
		hintBn: '১১ ডিজিট নম্বর',
		hintEn: '11-digit MFS',
		accent: 'border-orange-500 bg-orange-50/80 text-orange-700 dark:bg-orange-500/15 dark:text-orange-300 dark:border-orange-500/60'
	},
	{
		id: 'rocket',
		labelBn: 'রকেট',
		labelEn: 'Rocket',
		hintBn: '১১–১২ ডিজিট',
		hintEn: '11–12 digits',
		accent: 'border-purple-500 bg-purple-50/80 text-purple-700 dark:bg-purple-500/15 dark:text-purple-300 dark:border-purple-500/60'
	},
	{
		id: 'bank',
		labelBn: 'ব্যাংক ট্রান্সফার',
		labelEn: 'Bank Transfer',
		hintBn: 'সরাসরি ব্যাংক',
		hintEn: 'Direct EFT/NPSB',
		accent: 'border-indigo-500 bg-indigo-50/80 text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-300 dark:border-indigo-500/60'
	},
	{
		id: 'wallet',
		labelBn: 'কাজী ওয়ালেট',
		labelEn: 'KAZI Wallet',
		hintBn: 'তাৎক্ষণিক ক্রেডিট',
		hintEn: 'Instant balance',
		accent: 'border-[#5B4DFF] bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-violet-500/20 dark:text-violet-300 dark:border-violet-400/60'
	}
];

/** Ordered days of the week used by the merchant operating-hours scheduler. */
export const WEEK_DAYS = [
	{ key: 'Mon', en: 'Mon', bn: 'সোম' },
	{ key: 'Tue', en: 'Tue', bn: 'মঙ্গল' },
	{ key: 'Wed', en: 'Wed', bn: 'বুধ' },
	{ key: 'Thu', en: 'Thu', bn: 'বৃহঃ' },
	{ key: 'Fri', en: 'Fri', bn: 'শুক্র' },
	{ key: 'Sat', en: 'Sat', bn: 'শনি' },
	{ key: 'Sun', en: 'Sun', bn: 'রবি' }
];
