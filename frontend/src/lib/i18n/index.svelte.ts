import bn from './bn.json';
import en from './en.json';
import ar from './ar.json';

export type Locale = 'bn' | 'en' | 'ar';
export type TranslationKey = keyof typeof bn;

const BANGLA_DIGITS = ['০', '১', '২', '৩', '৪', '৫', '৬', '৭', '৮', '৯'];

export interface CurrencyRateInfo {
	currency: string;
	name: string;
	symbol: string;
	rate_from_bdt: number;
	vat_pct: number;
	commission_pct: number;
	country_code: string;
}

class I18nEngine {
	currentLocale = $state<Locale>('en');
	// Currency is an independent axis from language/locale
	currentCurrency = $state<string>('BDT');
	currentTimezone = $state<string>('Asia/Dhaka');
	fxRates = $state<Record<string, CurrencyRateInfo>>({
		BDT: { currency: 'BDT', name: 'Bangladeshi Taka', symbol: '৳', rate_from_bdt: 1.0, vat_pct: 5, commission_pct: 15, country_code: 'BD' },
		USD: { currency: 'USD', name: 'US Dollar', symbol: '$', rate_from_bdt: 0.0084, vat_pct: 8.25, commission_pct: 18, country_code: 'US' },
		GBP: { currency: 'GBP', name: 'British Pound', symbol: '£', rate_from_bdt: 0.0066, vat_pct: 20, commission_pct: 18, country_code: 'GB' },
		EUR: { currency: 'EUR', name: 'Euro', symbol: '€', rate_from_bdt: 0.0077, vat_pct: 19, commission_pct: 17.5, country_code: 'EU' },
		AED: { currency: 'AED', name: 'UAE Dirham', symbol: 'د.إ', rate_from_bdt: 0.0308, vat_pct: 5, commission_pct: 16, country_code: 'AE' },
		SAR: { currency: 'SAR', name: 'Saudi Riyal', symbol: '﷼', rate_from_bdt: 0.0315, vat_pct: 15, commission_pct: 16, country_code: 'SA' }
	});
	private translations: Record<Locale, Record<string, string>> = { bn, en, ar };

	constructor() {
		if (typeof window !== 'undefined' && typeof localStorage !== 'undefined') {
			const saved = localStorage.getItem('kazi_locale') as Locale | null;
			if (saved === 'en' || saved === 'bn' || saved === 'ar') {
				this.currentLocale = saved;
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

	convertFromBDT(amountBdt: number, targetCurrency?: string): number {
		const cur = (targetCurrency ?? this.currentCurrency).toUpperCase();
		if (cur === 'BDT') return amountBdt;
		const rate = this.fxRates[cur]?.rate_from_bdt ?? 1.0;
		return Math.round(amountBdt * rate * 100) / 100;
	}

	get timezone(): string {
		return this.currentTimezone;
	}

	setTimezone(tz: string) {
		this.currentTimezone = tz;
		if (typeof window !== 'undefined' && typeof localStorage !== 'undefined') {
			localStorage.setItem('kazi_timezone', tz);
		}
	}

	get intlLocale(): string {
		if (this.currentLocale === 'bn') return 'bn-BD';
		if (this.currentLocale === 'ar') return 'ar-SA';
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

	setLocale(locale: Locale) {
		this.currentLocale = locale;
		if (typeof window !== 'undefined' && typeof localStorage !== 'undefined') {
			localStorage.setItem('kazi_locale', locale);
			document.documentElement.lang = locale;
			document.documentElement.dir = locale === 'ar' ? 'rtl' : 'ltr';
		}
	}

	toggleLocale(): Locale {
		const order: Locale[] = ['en', 'bn', 'ar'];
		const idx = order.indexOf(this.currentLocale);
		const next = order[(idx + 1) % order.length];
		this.setLocale(next);
		return next;
	}

	// Reactive universal translation function
	t(key: string, params?: Record<string, string | number>): string {
		let text =
			this.translations[this.currentLocale]?.[key] ??
			this.translations['en']?.[key] ??
			this.translations['bn']?.[key] ??
			key;

		if (params) {
			for (const [k, v] of Object.entries(params)) {
				const formattedVal =
					this.currentLocale === 'bn' && typeof v === 'number'
						? this.formatNumber(v)
						: String(v);
				text = text.replace(new RegExp(`\\{${k}\\}`, 'g'), formattedVal);
			}
		}
		return text;
	}

	// Converts English 0-9 digits to Bengali ০-৯ digits when locale is 'bn'
	formatNumber(num: number | string): string {
		const str = String(num);
		if (this.currentLocale !== 'bn') return str;
		return str.replace(/\d/g, (d) => BANGLA_DIGITS[parseInt(d, 10)]);
	}

	private static CURRENCY_SYMBOLS: Record<string, string> = {
		BDT: '৳', GBP: '£', USD: '$', EUR: '€', INR: '₹', SGD: 'S$', AED: 'د.إ', SAR: '﷼'
	};

	// Formats price with currency symbol and live FX conversion when currency != BDT
	formatPrice(amount: number | string, currency?: string): string {
		const cur = (currency ?? this.currentCurrency).toUpperCase();
		const symbol = this.fxRates[cur]?.symbol ?? I18nEngine.CURRENCY_SYMBOLS[cur] ?? cur;
		let numeric = typeof amount === 'number' ? amount : parseFloat(String(amount).replace(/[^0-9.-]/g, ''));
		if (!Number.isFinite(numeric)) {
			return `${symbol}${this.formatNumber(amount)}`;
		}
		// When caller doesn't override currency and active currency is non-BDT, convert from base BDT
		if (!currency && cur !== 'BDT') {
			numeric = this.convertFromBDT(numeric, cur);
			const fixed = numeric.toFixed(2);
			return `${symbol}${this.formatNumber(fixed)}`;
		}
		const formatted = this.formatNumber(numeric);
		return `${symbol}${formatted}`;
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
export const t = (key: string, params?: Record<string, string | number>) =>
	i18n.t(key, params);
export const formatNumber = (num: number | string) => i18n.formatNumber(num);
export const formatPrice = (amount: number | string, currency?: string) => i18n.formatPrice(amount, currency);
export const field = <T extends Record<string, any>>(
	item: T | null | undefined,
	prop: string
) => i18n.field(item, prop);
export const setLocale = (locale: Locale) => i18n.setLocale(locale);
export const toggleLocale = () => i18n.toggleLocale();
export const setCurrency = (currency: string) => i18n.setCurrency(currency);
export const getTimezone = () => i18n.timezone;
export const setTimezone = (tz: string) => i18n.setTimezone(tz);
export const getIntlLocale = () => i18n.intlLocale;
