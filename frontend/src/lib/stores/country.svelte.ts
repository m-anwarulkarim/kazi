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
		local_payment_methods?: string[];
		international_payment_methods?: string[];
		allergen_standard?: string;
		minor_units_per_major?: number;
	};
}

const KEY = 'kazi_country';
const FALLBACK: CountryConfig[] = [
	{ code: 'BD', name: 'Bangladesh', currency: 'BDT', default_locale: 'bn', timezone: 'Asia/Dhaka', config: { phone_prefix: '+880', phone_example: '01712345678', distance_unit: 'km', payment_methods: ['cod', 'bkash', 'nagad', 'rocket', 'card', 'wallet', 'bnpl', 'stripe', 'paypal'], local_payment_methods: ['cod', 'bkash', 'nagad', 'rocket', 'card', 'wallet', 'bnpl'], international_payment_methods: ['stripe', 'paypal'] } },
	{ code: 'GB', name: 'United Kingdom', currency: 'GBP', default_locale: 'en', timezone: 'Europe/London', config: { phone_prefix: '+44', phone_example: '07123456789', distance_unit: 'mi', postcode_required: true, prices_include_tax: true, payment_methods: ['cod', 'card', 'stripe', 'apple_pay', 'google_pay', 'wallet', 'paypal'], local_payment_methods: ['card', 'wallet', 'cod'], international_payment_methods: ['stripe', 'apple_pay', 'google_pay', 'paypal'] } },
	{ code: 'US', name: 'United States', currency: 'USD', default_locale: 'en', timezone: 'America/New_York', config: { phone_prefix: '+1', phone_example: '2025550123', distance_unit: 'mi', postcode_required: true, postcode_label: 'ZIP code', state_required: true, state_label: 'State', prices_include_tax: false, payment_methods: ['cod', 'card', 'stripe', 'apple_pay', 'google_pay', 'wallet', 'paypal'], local_payment_methods: ['card', 'wallet', 'cod'], international_payment_methods: ['stripe', 'apple_pay', 'google_pay', 'paypal'] } }
];

/** Best first guess before the user chooses: saved choice, then browser language, then timezone, else Bangladesh (current market). */
export function guessCountryCode(): string {
	try {
		const saved = localStorage.getItem(KEY);
		if (saved === 'BD' || saved === 'GB' || saved === 'US') return saved;

		// navigator.language gives locale hints like 'en-GB', 'en-US', 'bn-BD'
		const lang = typeof navigator !== 'undefined' ? navigator.language : '';
		const regionMatch = lang.match(/-([A-Z]{2})$/);
		if (regionMatch) {
			const region = regionMatch[1];
			if (region === 'GB') return 'GB';
			if (region === 'US') return 'US';
			if (region === 'BD') return 'BD';
		}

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
	/** True when the user explicitly picked a country via the switcher. */
	userSelected = $state(false);
	private listeners = new Set<(code: string, explicit: boolean) => void>();

	onChange(fn: (code: string, explicit: boolean) => void): () => void {
		this.listeners.add(fn);
		return () => this.listeners.delete(fn);
	}

	private notify(explicit: boolean) {
		for (const fn of this.listeners) {
			try {
				fn(this.code, explicit);
			} catch {
				/* ignore listener error */
			}
		}
	}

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

	/**
	 * Resolution order:
	 *   1. Saved explicit user choice (localStorage)           — honoured forever
	 *   2. Backend IP geolocation (`/config/country-detect`)   — accurate, no permission prompt
	 *   3. Browser timezone hint                               — works offline, no network
	 *   4. Hard-coded Bangladesh                               — current primary market
	 * Whenever step 2 or 3 picks the country, we show a tiny toast so the user knows and can override
	 * from the country switcher.
	 */
	async init() {
		const saved = this.readSaved();
		this.code = saved ?? guessCountryCode();
		this.userSelected = saved !== null;
		this.apply();

		// 1) Load country catalog (currency/config per country).
		try {
			const res = await api.get<CountryConfig[]>('/config/countries');
			if (res.success && Array.isArray(res.data) && res.data.length) {
				const fromServer = res.data.filter((c) => c.code === 'BD' || c.code === 'GB' || c.code === 'US');
				const merged: CountryConfig[] = [...fromServer];
				for (const f of FALLBACK) if (!merged.some((m) => m.code === f.code)) merged.push(f);
				this.countries = merged;
				if (!this.countries.some((c) => c.code === this.code)) this.code = 'BD';
				this.apply();
			}
		} catch {
			/* offline: built-in defaults keep the app working */
		}

		// 2) IP-based auto-detect — only when the user has NOT picked a country themselves.
		// We silently upgrade from the timezone guess to the IP result when they differ.
		if (!saved) {
			try {
				const detect = await api.get<{ country_code: string; source: string }>('/config/country-detect');
				const detected = detect?.data?.country_code;
				if (detected && this.countries.some((c) => c.code === detected) && detected !== this.code) {
					this.code = detected;
					this.apply();
				}
			} catch {
				/* detect endpoint unavailable — keep the timezone guess */
			}
		}
		this.loaded = true;
		this.notify(false);
	}

	private readSaved(): string | null {
		try {
			const saved = localStorage.getItem(KEY);
			return saved === 'BD' || saved === 'GB' || saved === 'US' ? saved : null;
		} catch {
			return null;
		}
	}

	select(code: string) {
		if (!this.countries.some((c) => c.code === code)) return;
		this.code = code;
		this.userSelected = true;
		try {
			localStorage.setItem(KEY, code);
		} catch {
			/* ignore */
		}
		this.apply();
		this.notify(true);
	}

	syncFromLocation(code: string) {
		if (this.userSelected) return;
		if (!this.countries.some((c) => c.code === code)) return;
		if (code === this.code) return;
		this.code = code;
		this.apply();
	}

	/** Currency follows the country; language is a separate user choice and is left alone. */
	private apply() {
		i18n.setCurrency(this.current.currency);
	}
}

export const country = new CountryStore();
