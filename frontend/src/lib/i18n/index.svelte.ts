import bn from './bn.json';
import en from './en.json';

export type Locale = 'bn' | 'en';
export type TranslationKey = keyof typeof bn;

const BANGLA_DIGITS = ['০', '১', '২', '৩', '৪', '৫', '৬', '৭', '৮', '৯'];

class I18nEngine {
	currentLocale = $state<Locale>('en');
	private translations: Record<Locale, Record<string, string>> = { bn, en };

	constructor() {
		if (typeof window !== 'undefined' && typeof localStorage !== 'undefined') {
			const saved = localStorage.getItem('kazi_locale') as Locale | null;
			if (saved === 'en' || saved === 'bn') {
				this.currentLocale = saved;
			}
			document.documentElement.lang = this.currentLocale;
		}
	}

	get locale(): Locale {
		return this.currentLocale;
	}

	get isBangla(): boolean {
		return this.currentLocale === 'bn';
	}

	get isEnglish(): boolean {
		return this.currentLocale === 'en';
	}

	setLocale(locale: Locale) {
		this.currentLocale = locale;
		if (typeof window !== 'undefined' && typeof localStorage !== 'undefined') {
			localStorage.setItem('kazi_locale', locale);
			document.documentElement.lang = locale;
		}
	}

	toggleLocale(): Locale {
		const next: Locale = this.currentLocale === 'bn' ? 'en' : 'bn';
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

	// Formats price with Taka symbol: ৳১২০ in Bengali, ৳120 in English
	formatPrice(amount: number | string): string {
		const formatted = this.formatNumber(amount);
		return `৳${formatted}`;
	}

	// Dual-language field selector for entities (e.g. category or product)
	// If locale is 'bn', returns item[prop + '_bn'] || item[prop]
	// If locale is 'en', returns item[prop] || item[prop + '_bn']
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
export const formatPrice = (amount: number | string) => i18n.formatPrice(amount);
export const field = <T extends Record<string, any>>(
	item: T | null | undefined,
	prop: string
) => i18n.field(item, prop);
export const setLocale = (locale: Locale) => i18n.setLocale(locale);
export const toggleLocale = () => i18n.toggleLocale();
