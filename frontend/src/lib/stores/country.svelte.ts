import { api } from '$lib/api';
import { i18n } from '$lib/i18n/index.svelte.js';

export interface CountryConfig {
	code: string;
	name: string;
	currency: string;
	default_locale: string;
	timezone: string;
	config: {
		phone_prefix?: string;
		phone_example?: string;
		distance_unit?: 'km' | 'mi';
		address_style?: string;
		postcode_required?: boolean;
		postcode_label?: string;
		state_required?: boolean;
		state_label?: string;
		prices_include_tax?: boolean;
		tax_label?: string;
		payment_methods?: string[];
		allergen_standard?: string;
		minor_units_per_major?: number;
	};
}

const KEY = 'kazi_country';
const FALLBACK: CountryConfig[] = [
	{ code: 'BD', name: 'Bangladesh', currency: 'BDT', default_locale: 'bn', timezone: 'Asia/Dhaka', config: { phone_prefix: '+880', phone_example: '01712345678', distance_unit: 'km', payment_methods: ['cod', 'bkash', 'nagad', 'card', 'wallet'] } },
	{ code: 'GB', name: 'United Kingdom', currency: 'GBP', default_locale: 'en', timezone: 'Europe/London', config: { phone_prefix: '+44', phone_example: '07123456789', distance_unit: 'mi', postcode_required: true, prices_include_tax: true, payment_methods: ['card', 'apple_pay', 'google_pay', 'wallet'] } },
	{ code: 'US', name: 'United States', currency: 'USD', default_locale: 'en', timezone: 'America/New_York', config: { phone_prefix: '+1', phone_example: '2025550123', distance_unit: 'mi', postcode_required: true, postcode_label: 'ZIP code', state_required: true, state_label: 'State', prices_include_tax: false, payment_methods: ['card', 'apple_pay', 'google_pay', 'wallet'] } }
];

/** Best first guess before the user chooses: saved choice, then browser timezone, else Bangladesh (current market). */
export function guessCountryCode(): string {
	try {
		const saved = localStorage.getItem(KEY);
		if (saved === 'BD' || saved === 'GB' || saved === 'US') return saved;
		const tz = Intl.DateTimeFormat().resolvedOptions().timeZone;
		if (tz === 'Europe/London') return 'GB';
		if (tz?.startsWith('America/')) return 'US';
	} catch {
		/* SSR or blocked storage */
	}
	return 'BD';
}

class CountryStore {
	countries = $state<CountryConfig[]>(FALLBACK);
	code = $state<string>('BD');
	loaded = $state(false);

	get current(): CountryConfig {
		return this.countries.find((c) => c.code === this.code) ?? FALLBACK[0];
	}
	get distanceUnit(): 'km' | 'mi' {
		return this.current.config.distance_unit ?? 'km';
	}
	get isUk(): boolean {
		return this.code === 'GB';
	}
	get isUs(): boolean {
		return this.code === 'US';
	}
	get isBd(): boolean {
		return this.code === 'BD';
	}
	/** Convenience: true when the active market does NOT use BDT (UK/US/future). */
	get isNonBdt(): boolean {
		return this.current.currency !== 'BDT';
	}

	async init() {
		this.code = guessCountryCode();
		this.apply();
		try {
			const res = await api.get<CountryConfig[]>('/config/countries');
			if (res.success && Array.isArray(res.data) && res.data.length) {
				const fromServer = res.data.filter((c) => c.code === 'BD' || c.code === 'GB' || c.code === 'US');
				// Keep built-in markets the server has not seeded yet so users can still choose them in the UI.
				const merged: CountryConfig[] = [...fromServer];
				for (const f of FALLBACK) if (!merged.some((m) => m.code === f.code)) merged.push(f);
				this.countries = merged;
				if (!this.countries.some((c) => c.code === this.code)) this.code = 'BD';
				this.apply();
			}
		} catch {
			/* offline: built-in defaults keep the app working */
		}
		this.loaded = true;
	}

	select(code: string) {
		if (!this.countries.some((c) => c.code === code)) return;
		this.code = code;
		try {
			localStorage.setItem(KEY, code);
		} catch {
			/* ignore */
		}
		this.apply();
	}

	/** Currency follows the country; language is a separate user choice and is left alone. */
	private apply() {
		i18n.setCurrency(this.current.currency);
	}
}

export const country = new CountryStore();
