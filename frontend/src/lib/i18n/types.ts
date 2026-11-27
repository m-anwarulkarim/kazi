import type { en } from './locales/en/index.js';

export type Locale = 'bn' | 'en' | 'ar' | 'zh';
export type TranslationKey = keyof typeof en;
export type TranslationCatalog = Record<TranslationKey, string>;
export type PartialTranslationCatalog = Partial<Record<TranslationKey, string>>;

export interface CurrencyRateInfo {
	currency: string;
	name: string;
	symbol: string;
	rate_from_bdt: number;
	vat_pct: number;
	commission_pct: number;
	country_code: string;
}
