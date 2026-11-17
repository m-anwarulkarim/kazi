import bn from './bn.json';
import en from './en.json';

export type Locale = 'bn' | 'en';
export type TranslationKey = keyof typeof bn;

const translations: Record<Locale, Record<string, string>> = { bn, en };

let currentLocale: Locale = 'bn';

export function setLocale(locale: Locale) {
	currentLocale = locale;
	if (typeof localStorage !== 'undefined') {
		localStorage.setItem('kazi_locale', locale);
	}
}

export function getLocale(): Locale {
	if (typeof localStorage !== 'undefined') {
		const saved = localStorage.getItem('kazi_locale') as Locale | null;
		if (saved && translations[saved]) {
			currentLocale = saved;
		}
	}
	return currentLocale;
}

export function t(key: string, params?: Record<string, string | number>): string {
	let text = translations[currentLocale]?.[key] || translations['bn']?.[key] || key;
	if (params) {
		for (const [k, v] of Object.entries(params)) {
			text = text.replace(`{${k}}`, String(v));
		}
	}
	return text;
}

export function initLocale() {
	getLocale();
}
