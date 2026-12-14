import { Wallet, Smartphone, Building2 } from 'lucide-svelte';
import type { CountryConfig } from '$lib/stores/country.svelte';
import type { MethodConfig, MethodKey } from './types';

export const METHODS: MethodConfig[] = [
	{
		value: 'bkash',
		labelBn: 'বিকাশ',
		labelEn: 'bKash',
		badgeBn: '০% ফি • ১-৬ ঘণ্টা',
		badgeEn: '0% Fee • 1-6 hrs',
		etaBn: 'Within 1–6 hours',
		etaEn: 'Within 1–6 hours',
		icon: Smartphone,
		iconBg: 'bg-pink-500',
		activeRing:
			'border-pink-500 bg-pink-50/70 dark:bg-pink-500/10 ring-2 ring-pink-500/20',
		pillCls:
			'bg-pink-100 text-pink-700 border-pink-200 dark:bg-pink-500/15 dark:text-pink-300 dark:border-pink-500/30'
	},
	{
		value: 'nagad',
		labelBn: 'নগদ',
		labelEn: 'Nagad',
		badgeBn: '০% ফি • ১-৬ ঘণ্টা',
		badgeEn: '0% Fee • 1-6 hrs',
		etaBn: 'Within 1–6 hours',
		etaEn: 'Within 1–6 hours',
		icon: Smartphone,
		iconBg: 'bg-orange-500',
		activeRing:
			'border-orange-500 bg-orange-50/70 dark:bg-orange-500/10 ring-2 ring-orange-500/20',
		pillCls:
			'bg-orange-100 text-orange-700 border-orange-200 dark:bg-orange-500/15 dark:text-orange-300 dark:border-orange-500/30'
	},
	{
		value: 'rocket',
		labelBn: 'রকেট',
		labelEn: 'Rocket',
		badgeBn: '০% ফি • ১-৬ ঘণ্টা',
		badgeEn: '0% Fee • 1-6 hrs',
		etaBn: 'Within 1–6 hours',
		etaEn: 'Within 1–6 hours',
		icon: Smartphone,
		iconBg: 'bg-purple-600',
		activeRing:
			'border-purple-500 bg-purple-50/70 dark:bg-purple-500/10 ring-2 ring-purple-500/20',
		pillCls:
			'bg-purple-100 text-purple-700 border-purple-200 dark:bg-purple-500/15 dark:text-purple-300 dark:border-purple-500/30'
	},
	{
		value: 'bank',
		labelBn: 'ব্যাংক',
		labelEn: 'Bank',
		badgeBn: '০% ফি • ২৪ ঘণ্টা',
		badgeEn: '0% Fee • 24 hrs',
		etaBn: 'Within 24 hours',
		etaEn: 'Within 24 hours',
		icon: Building2,
		iconBg: 'bg-blue-600',
		activeRing:
			'border-blue-500 bg-blue-50/70 dark:bg-blue-500/10 ring-2 ring-blue-500/20',
		pillCls:
			'bg-blue-100 text-blue-700 border-blue-200 dark:bg-blue-500/15 dark:text-blue-300 dark:border-blue-500/30'
	},
	{
		value: 'wallet',
		labelBn: 'কাজি ওয়ালেট',
		labelEn: 'KAZI Wallet',
		badgeBn: 'তাৎক্ষণিক',
		badgeEn: 'Instant',
		etaBn: 'Instant credit',
		etaEn: 'Instant credit',
		icon: Wallet,
		iconBg: 'bg-primary',
		activeRing:
			'border-primary bg-primary/5 dark:bg-primary/15 ring-2 ring-primary/25',
		pillCls:
			'bg-violet-100 text-primary border-violet-200 dark:bg-violet-500/15 dark:text-violet-300 dark:border-violet-500/30'
	}
];

// Legacy, BD-only fallbacks — kept so any call site that hasn't been updated to the
// country-aware getters below still compiles, but new code should prefer those.
export const PRESET_AMOUNTS = [100, 500, 1000, 2000];
export const BANK_SUGGESTIONS = ['BRAC Bank', 'Dutch-Bangla Bank', 'Islami Bank', 'City Bank', 'EBL'];

const BD_BANK_SUGGESTIONS = BANK_SUGGESTIONS;
const INTERNATIONAL_BANK_SUGGESTIONS: string[] = [];

/**
 * Rider payout methods valid for a country: bKash/Nagad/Rocket only exist in BD, so a GB or US
 * rider must never see them. Falls back to bank + in-app wallet (the one method set every
 * country supports) when the country config hasn't seeded `rider_payout_methods` yet.
 */
export function getPayoutMethodsForCountry(country: CountryConfig | null | undefined): MethodConfig[] {
	const allowed = country?.config?.rider_payout_methods as MethodKey[] | undefined;
	if (!allowed || allowed.length === 0) {
		return METHODS.filter((m) => m.value === 'bank' || m.value === 'wallet');
	}
	return METHODS.filter((m) => allowed.includes(m.value));
}

/** Cashout preset amounts in the country's own major currency unit (taka, pounds, dollars...). */
export function getCashoutPresetsForCountry(country: CountryConfig | null | undefined): number[] {
	return country?.config?.cashout_presets && country.config.cashout_presets.length > 0
		? country.config.cashout_presets
		: [10, 25, 50, 100];
}

/** Bank-name autocomplete suggestions: BD has well-known MFS-era banks, elsewhere no default list. */
export function getBankSuggestionsForCountry(country: CountryConfig | null | undefined): string[] {
	return (country?.code ?? '') === 'BD' ? BD_BANK_SUGGESTIONS : INTERNATIONAL_BANK_SUGGESTIONS;
}

export const bnToEnMap: Record<string, string> = {
	'\u09E6': '0',
	'\u09E7': '1',
	'\u09E8': '2',
	'\u09E9': '3',
	'\u09EA': '4',
	'\u09EB': '5',
	'\u09EC': '6',
	'\u09ED': '7',
	'\u09EE': '8',
	'\u09EF': '9'
};
