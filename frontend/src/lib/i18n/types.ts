import type { en } from './locales/en/index.js';

export type Locale = 'bn' | 'en' | 'ar' | 'zh';
export type TranslationKey = keyof typeof en;
export type TranslationCatalog = Record<TranslationKey, string>;
export type PartialTranslationCatalog = Partial<Record<TranslationKey, string>>;

export type FXConversionMode = 'base_pivot' | 'direct_pair';
export type FXMarkupMode = 'percentage' | 'fixed' | 'both';

export interface FXPairRate {
	source_currency: string;
	target_currency: string;
	rate: number;
	is_manual_override?: boolean;
	source?: string;
	updated_at?: string;
}

export interface CurrencyRateInfo {
	currency: string;
	name: string;
	symbol: string;
	rate_from_bdt: number;
	vat_pct: number;
	commission_pct: number;
	markup_mode?: FXMarkupMode;
	fixed_markup?: number;
	auto_sync?: boolean;
	country_code: string;
}
