import en from './locales/en/index.js';
import type { CurrencyRateInfo, FXConversionMode, FXMarkupMode, FXPairRate, Locale, TranslationKey } from './types.js';
import { country } from '$lib/stores/country.svelte';
import { resolveActiveTimezone } from '$lib/utils/country-time';

export type { CurrencyRateInfo, FXConversionMode, FXMarkupMode, FXPairRate, Locale, TranslationKey, TranslationCatalog, PartialTranslationCatalog } from './types.js';

type LocaleDict = Partial<Record<string, string>>;

const LOCALE_LOADERS: Partial<Record<Locale, () => Promise<{ default: LocaleDict }>>> = {
	bn: () => import('./locales/bn/index.js'),
	ar: () => import('./locales/ar/index.js'),
	zh: () => import('./locales/zh/index.js')
};

const BANGLA_DIGITS = ['\u09E6', '\u09E7', '\u09E8', '\u09E9', '\u09EA', '\u09EB', '\u09EC', '\u09ED', '\u09EE', '\u09EF'];

class I18nEngine {
	currentLocale = $state<Locale>('en');
	// Currency is an independent axis from language/locale
	currentCurrency = $state<string>('BDT');
	currentTimezone = $state<string>('');
	fxRates = $state<Record<string, CurrencyRateInfo>>({
		BDT: { currency: 'BDT', name: 'Bangladeshi Taka', symbol: '৳', rate_from_bdt: 1.0, vat_pct: 5, commission_pct: 0, markup_mode: 'percentage', fixed_markup: 0, auto_sync: true, country_code: 'BD' },
		USD: { currency: 'USD', name: 'US Dollar', symbol: '$', rate_from_bdt: 0.0084, vat_pct: 8.25, commission_pct: 0, markup_mode: 'percentage', fixed_markup: 0, auto_sync: true, country_code: 'US' },
		GBP: { currency: 'GBP', name: 'British Pound', symbol: '£', rate_from_bdt: 0.0066, vat_pct: 20, commission_pct: 0, markup_mode: 'percentage', fixed_markup: 0, auto_sync: true, country_code: 'GB' },
		EUR: { currency: 'EUR', name: 'Euro', symbol: '€', rate_from_bdt: 0.0077, vat_pct: 19, commission_pct: 0, markup_mode: 'percentage', fixed_markup: 0, auto_sync: true, country_code: 'EU' },
		AED: { currency: 'AED', name: 'UAE Dirham', symbol: 'د.إ', rate_from_bdt: 0.0308, vat_pct: 5, commission_pct: 0, markup_mode: 'percentage', fixed_markup: 0, auto_sync: true, country_code: 'AE' },
		SAR: { currency: 'SAR', name: 'Saudi Riyal', symbol: '﷼', rate_from_bdt: 0.0315, vat_pct: 15, commission_pct: 0, markup_mode: 'percentage', fixed_markup: 0, auto_sync: true, country_code: 'SA' }
	});
	fxConversionMode = $state<FXConversionMode>('base_pivot');
	fxPairRates = $state<Record<string, number>>({});
	private translations = $state.raw<Partial<Record<Locale, LocaleDict>>>({ en });
	private pendingLoads: Partial<Record<Locale, Promise<void>>> = {};

	constructor() {
		if (typeof window !== 'undefined' && typeof localStorage !== 'undefined') {
			const saved = localStorage.getItem('kazi_locale') as Locale | null;
			if (saved === 'en' || saved === 'bn' || saved === 'ar' || saved === 'zh') {
				this.currentLocale = saved;
				if (saved !== 'en') {
					void this.ensureLocaleLoaded(saved);
				}
			}
			document.documentElement.lang = this.currentLocale;
			document.documentElement.dir = this.currentLocale === 'ar' ? 'rtl' : 'ltr';

			const savedCurrency = localStorage.getItem('kazi_currency');
			if (savedCurrency) {
				this.currentCurrency = savedCurrency;
			}

			const savedTz = localStorage.getItem('kazi_timezone');
			if (savedTz) {
				this.currentTimezone = savedTz;
			} else {
				try {
					const browserTz = Intl.DateTimeFormat().resolvedOptions().timeZone;
					if (browserTz) this.currentTimezone = browserTz;
				} catch {
					// keep default
				}
			}
		}
	}

	get currency(): string {
		return this.currentCurrency;
	}

	setCurrency(currency: string) {
		this.currentCurrency = currency.toUpperCase();
		if (typeof window !== 'undefined' && typeof localStorage !== 'undefined') {
			localStorage.setItem('kazi_currency', this.currentCurrency);
		}
	}

	setFXRates(list: CurrencyRateInfo[]) {
		const map: Record<string, CurrencyRateInfo> = { ...this.fxRates };
		for (const item of list) {
			map[item.currency.toUpperCase()] = item;
		}
		this.fxRates = map;
	}

	setFXConfig(mode?: string | null, pairs?: FXPairRate[] | null) {
		if (mode) {
			this.fxConversionMode = mode === 'direct_pair' ? 'direct_pair' : 'base_pivot';
		}
		if (Array.isArray(pairs)) {
			const map: Record<string, number> = {};
			for (const p of pairs) {
				const src = (p?.source_currency || '').trim().toUpperCase();
				const dst = (p?.target_currency || '').trim().toUpperCase();
				const r = Number(p?.rate);
				if (src && dst && src !== dst && Number.isFinite(r) && r > 0) {
					map[`${src}->${dst}`] = r;
				}
			}
			this.fxPairRates = map;
		}
	}

	/**
	 * Applies percentage, fixed, or combined spread math to a raw 1-unit exchange rate.
	 * Mirrors backend Go ApplyFXMarkup / applyFXMarkup identically.
	 */
	applyFXMarkup(rawRate: number, markupMode?: string, commissionPct = 0, fixedMarkup = 0): number {
		if (!Number.isFinite(rawRate) || rawRate <= 0) return rawRate;
		const mode = (markupMode || 'percentage').toLowerCase().trim();
		const pct = Number.isFinite(commissionPct) ? commissionPct : 0;
		const fixed = Number.isFinite(fixedMarkup) ? fixedMarkup : 0;
		let effectiveRate = rawRate;
		if (mode === 'fixed') {
			effectiveRate = rawRate + fixed;
		} else if (mode === 'both') {
			effectiveRate = rawRate * (1 + pct / 100) + fixed;
		} else {
			effectiveRate = rawRate * (1 + pct / 100);
		}
		return effectiveRate > 0 ? effectiveRate : rawRate;
	}

	/**
	 * Computes the 1-unit effective exchange rate from sourceCur to targetCur using
	 * direct_pair (with base_pivot fallback) + per-currency markup_mode.
	 */
	resolveEffectiveFXRate(sourceCur: string, targetCur: string): number {
		const src = (sourceCur || 'BDT').toUpperCase();
		const dst = (targetCur || 'BDT').toUpperCase();
		if (src === dst) return 1.0;

		let rawRate = 0;
		if (this.fxConversionMode === 'direct_pair') {
			const direct = this.fxPairRates[`${src}->${dst}`];
			if (direct && direct > 0) {
				rawRate = direct;
			}
		}
		if (rawRate <= 0) {
			const sourceRate = src === 'BDT' ? 1.0 : this.fxRates[src]?.rate_from_bdt;
			const targetRate = dst === 'BDT' ? 1.0 : this.fxRates[dst]?.rate_from_bdt;
			if (sourceRate && sourceRate > 0 && targetRate && targetRate > 0) {
				rawRate = targetRate / sourceRate;
			}
		}
		if (rawRate <= 0) return 1.0;

		const cfg = dst !== 'BDT' ? this.fxRates[dst] : this.fxRates[src];
		const markupMode = cfg?.markup_mode || 'percentage';
		const perCurrencyPct = cfg?.commission_pct ?? 0;
		const commissionPct = perCurrencyPct > 0 ? perCurrencyPct : this.fxCommissionPct;
		const fixedMarkup = cfg?.fixed_markup ?? 0;
		return this.applyFXMarkup(rawRate, markupMode, commissionPct, fixedMarkup);
	}

	/**
	 * Registers a country's own currency symbol (from `countries.currency_symbol`) so
	 * `formatPrice`/`formatMinorPrice` can render it for a market with no FX rate entry yet,
	 * instead of falling back to the hardcoded `CURRENCY_SYMBOLS` table. A no-op once a real
	 * FX rate for that currency has already been loaded (`setFXRates`), since that carries
	 * authoritative data. Called by the country store whenever the active country changes.
	 */
	setActiveCountrySymbol(currencyCode: string, symbol: string, countryCode = '') {
		if (!currencyCode || !symbol) return;
		const cur = currencyCode.toUpperCase();
		if (this.fxRates[cur]) return;
		this.fxRates = {
			...this.fxRates,
			[cur]: { currency: cur, name: cur, symbol, rate_from_bdt: 1, vat_pct: 0, commission_pct: 0, country_code: countryCode }
		};
	}

	convertFromBDT(amountBdt: number, targetCurrency?: string): number {
		const cur = (targetCurrency ?? this.currentCurrency).toUpperCase();
		if (cur === 'BDT') return amountBdt;
		const rate = this.resolveEffectiveFXRate('BDT', cur);
		return Math.round(amountBdt * rate * 100) / 100;
	}

	get timezone(): string {
		const isAll = country.isGlobalView || (country.code || '').toUpperCase() === 'ALL';
		const countryTz = !isAll ? country.current?.timezone : '';
		return resolveActiveTimezone(countryTz || this.currentTimezone || undefined);
	}

	setTimezone(tz: string) {
		this.currentTimezone = tz;
		if (typeof window !== 'undefined' && typeof localStorage !== 'undefined') {
			localStorage.setItem('kazi_timezone', tz);
		}
	}

	formatDate(input: Date | string | number | null | undefined, options?: Intl.DateTimeFormatOptions): string {
		if (!input) return '';
		const d = input instanceof Date ? input : new Date(input);
		if (Number.isNaN(d.getTime())) return '';
		const timeZone = this.timezone;
		try {
			return d.toLocaleDateString(this.intlLocale, {
				year: 'numeric',
				month: 'short',
				day: '2-digit',
				...options,
				timeZone
			});
		} catch {
			return d.toLocaleDateString(this.intlLocale, options);
		}
	}

	formatTime(input: Date | string | number | null | undefined, options?: Intl.DateTimeFormatOptions): string {
		if (!input) return '';
		const d = input instanceof Date ? input : new Date(input);
		if (Number.isNaN(d.getTime())) return '';
		const timeZone = this.timezone;
		try {
			return d.toLocaleTimeString(this.intlLocale, {
				hour: '2-digit',
				minute: '2-digit',
				...options,
				timeZone
			});
		} catch {
			return d.toLocaleTimeString(this.intlLocale, options);
		}
	}

	formatDateTime(input: Date | string | number | null | undefined, options?: Intl.DateTimeFormatOptions): string {
		if (!input) return '';
		const d = input instanceof Date ? input : new Date(input);
		if (Number.isNaN(d.getTime())) return '';
		const timeZone = this.timezone;
		try {
			return d.toLocaleString(this.intlLocale, {
				year: 'numeric',
				month: 'short',
				day: '2-digit',
				hour: '2-digit',
				minute: '2-digit',
				...options,
				timeZone
			});
		} catch {
			return d.toLocaleString(this.intlLocale, options);
		}
	}

	get intlLocale(): string {
		if (this.currentLocale === 'bn') return 'bn-BD';
		if (this.currentLocale === 'ar') return 'ar-SA';
		if (this.currentLocale === 'zh') return 'zh-CN';
		if (this.currentCurrency === 'GBP') return 'en-GB';
		return 'en-US';
	}

	get locale(): Locale {
		return this.currentLocale;
	}

	get dir(): 'rtl' | 'ltr' {
		return this.currentLocale === 'ar' ? 'rtl' : 'ltr';
	}

	get isBangla(): boolean {
		return this.currentLocale === 'bn';
	}

	get isEnglish(): boolean {
		return this.currentLocale === 'en';
	}

	get isArabic(): boolean {
		return this.currentLocale === 'ar';
	}

	get isChinese(): boolean {
		return this.currentLocale === 'zh';
	}

	/** Lazy-loads a non-English locale chunk on demand and caches it in `$state.raw`. */
	ensureLocaleLoaded(locale: Locale): Promise<void> {
		if (this.translations[locale]) return Promise.resolve();
		const existing = this.pendingLoads[locale];
		if (existing) return existing;

		const loader = LOCALE_LOADERS[locale];
		if (!loader) return Promise.resolve();

		const task = loader()
			.then((mod) => {
				this.translations = { ...this.translations, [locale]: mod.default };
			})
			.finally(() => {
				delete this.pendingLoads[locale];
			});

		this.pendingLoads[locale] = task;
		return task;
	}

	setLocale(locale: Locale) {
		this.currentLocale = locale;
		if (typeof window !== 'undefined' && typeof localStorage !== 'undefined') {
			localStorage.setItem('kazi_locale', locale);
			document.documentElement.lang = locale;
			document.documentElement.dir = locale === 'ar' ? 'rtl' : 'ltr';
		}
		void this.ensureLocaleLoaded(locale);
	}

	toggleLocale(): Locale {
		const order: Locale[] = ['en', 'bn', 'ar', 'zh'];
		const idx = order.indexOf(this.currentLocale);
		const next = order[(idx + 1) % order.length];
		this.setLocale(next);
		return next;
	}

	// Reactive universal translation function
	t(key: string, params?: Record<string, unknown>): string {
		let text =
			this.translations[this.currentLocale]?.[key] ??
			this.translations.en?.[key] ??
			key;

		if (params) {
			for (const [k, v] of Object.entries(params)) {
				const safeVal = v ?? '';
				const formattedVal =
					this.currentLocale === 'bn' && typeof safeVal === 'number'
						? this.formatNumber(safeVal)
						: String(safeVal);
				text = text.replaceAll(`{${k}}`, formattedVal);
			}
		}
		return text;
	}

	// Converts English 0-9 digits to Bengali numerals when locale is 'bn'
	formatNumber(num: number | string): string {
		const str = String(num);
		if (this.currentLocale !== 'bn') return str;
		return str.replace(/\d/g, (d) => BANGLA_DIGITS[parseInt(d, 10)]);
	}

	private static CURRENCY_SYMBOLS: Record<string, string> = {
		BDT: '৳', GBP: '£', USD: '$', EUR: '€', INR: '₹', SGD: 'S$', AED: 'د.إ', SAR: '﷼'
	};

	// Cross-currency FX markup/commission percentage (e.g. 2.5 for 2.5%), applied before converting Base -> Viewer currency
	fxCommissionPct = $state<number>(0);

	setFXCommissionPct(pct: number) {
		if (Number.isFinite(pct) && pct >= 0 && pct <= 50) {
			this.fxCommissionPct = pct;
		}
	}

	// Formats price with currency symbol and live FX conversion when sourceCurrency != active currency.
	// Legacy: assumes amounts are stored in BDT when no sourceCurrency is given, and converts via
	// `fxRates`. For new country-aware code (no FX conversion, just the active country's own
	// currency/symbol), prefer `formatCurrency()` from `$lib/utils/formatters`.
	formatPrice(amount: number | string, sourceCurrency?: string): string {
		const isAll = country.isGlobalView || (country.code || '').toUpperCase() === 'ALL';
		const rawTarget = (this.currentCurrency || (!isAll ? country.currencyCode : '') || 'BDT').toUpperCase();
		const targetCur = !rawTarget || rawTarget === 'ALL' ? 'BDT' : rawTarget;
		const rawSource = (sourceCurrency || 'BDT').toUpperCase();
		const sourceCur = !rawSource || rawSource === 'ALL' ? 'BDT' : rawSource;
		const symbol =
			this.fxRates[targetCur]?.symbol ||
			I18nEngine.CURRENCY_SYMBOLS[targetCur] ||
			(country.currencyCode === targetCur ? country.currencySymbol : '') ||
			targetCur;
		let numeric = typeof amount === 'number' ? amount : parseFloat(String(amount).replace(/[^0-9.-]/g, ''));
		if (!Number.isFinite(numeric)) {
			return `${symbol}${this.formatNumber(amount)}`;
		}
		if (sourceCur !== targetCur) {
			const effectiveRate = this.resolveEffectiveFXRate(sourceCur, targetCur);
			if (effectiveRate > 0) {
				numeric = numeric * effectiveRate;
			}
		}
		const rounded = Math.round(numeric * 100) / 100;
		const formattedNum =
			targetCur !== 'BDT'
				? rounded.toFixed(2)
				: Number.isInteger(rounded)
					? String(rounded)
					: rounded.toFixed(2);
		return `${symbol}${this.formatNumber(formattedNum)}`;
	}

	// Formats minor units (paisa/pence/cents) without rounding away decimals
	formatMinorPrice(minorUnits: number | string, sourceCurrency?: string): string {
		const numeric =
			typeof minorUnits === 'number'
				? minorUnits
				: parseFloat(String(minorUnits).replace(/[^0-9.-]/g, ''));
		if (!Number.isFinite(numeric)) {
			return this.formatPrice(minorUnits, sourceCurrency);
		}
		return this.formatPrice(numeric / 100, sourceCurrency);
	}

	field<T extends Record<string, any>>(
		item: T | null | undefined,
		prop: string
	): string {
		if (!item) return '';
		if (this.currentLocale === 'bn') {
			return item[prop + '_bn'] || item[prop] || '';
		}
		return item[prop] || item[prop + '_bn'] || '';
	}
}

export const i18n = new I18nEngine();
export const t = (key: string, params?: Record<string, unknown>) =>
	i18n.t(key, params);
export const formatNumber = (num: number | string) => i18n.formatNumber(num);
export const formatPrice = (amount: number | string, sourceCurrency?: string) =>
	i18n.formatPrice(amount, sourceCurrency);
export const formatMinorPrice = (minorUnits: number | string, sourceCurrency?: string) =>
	i18n.formatMinorPrice(minorUnits, sourceCurrency);
export const field = <T extends Record<string, any>>(
	item: T | null | undefined,
	prop: string
) => i18n.field(item, prop);
export const setLocale = (locale: Locale) => i18n.setLocale(locale);
export const toggleLocale = () => i18n.toggleLocale();
export const setCurrency = (currency: string) => i18n.setCurrency(currency);
export const getTimezone = () => i18n.timezone;
export const setTimezone = (tz: string) => i18n.setTimezone(tz);
export const formatDate = (input: Date | string | number | null | undefined, options?: Intl.DateTimeFormatOptions) =>
	i18n.formatDate(input, options);
export const formatTime = (input: Date | string | number | null | undefined, options?: Intl.DateTimeFormatOptions) =>
	i18n.formatTime(input, options);
export const formatDateTime = (input: Date | string | number | null | undefined, options?: Intl.DateTimeFormatOptions) =>
	i18n.formatDateTime(input, options);
export const getIntlLocale = () => i18n.intlLocale;
