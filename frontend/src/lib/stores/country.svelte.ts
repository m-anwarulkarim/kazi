import { browser } from '$app/env';
import { api } from '$lib/api';
import { i18n } from '$lib/i18n/index.svelte.js';

export interface TaxRules {
	vat_pct?: number;
	tax_inclusive?: boolean;
	label?: string;
}

/**
 * Mirrors the backend's `GET /api/v1/config/countries` row (see
 * `internal/modules/countrycfg/handler.go`'s `countryOut`). Any active country
 * the backend returns works automatically — there is no hardcoded allowlist.
 */
export interface CountryConfig {
	id: string;
	code: string;
	name: string;
	/** @deprecated use `currency_code`; kept so older call sites still compile. */
	currency: string;
	currency_code: string;
	currency_symbol: string;
	currency_decimals?: number;
	operating_status?: 'live' | 'soft_launch' | 'paused';
	phone_code: string;
	distance_unit: 'km' | 'miles';
	tax_rules: TaxRules;
	default_lat: number;
	default_lng: number;
	default_locale: string;
	timezone: string;
	is_active: boolean;
	config: {
		phone_prefix?: string;
		phone_example?: string;
		/** @deprecated superseded by the top-level `distance_unit` ('km' | 'miles'). */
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
		/** Rider cashout/payout method slugs valid for this country (e.g. bKash only exists in BD). */
		rider_payout_methods?: string[];
		/** Rider cashout preset amounts, in this country's major currency unit. */
		cashout_presets?: number[];
	};
}

const KEY = 'kazi_country';
const GLOBAL_VIEW_KEY = 'kazi_admin_country_global_view';

// Genuine degrade-gracefully fallback for when the backend is unreachable (offline boot,
// first paint before `/config/countries` resolves). Not a business rule — once the real
// catalog loads, `this.countries` is replaced entirely. `id: ''` marks these as "not a real
// backend row": `getGeoHeaders()` omits `X-Country-ID` whenever the active country's id is empty.
const FALLBACK: CountryConfig[] = [
	{
		id: '',
		code: 'BD',
		name: 'Bangladesh',
		currency: 'BDT',
		currency_code: 'BDT',
		currency_symbol: '৳',
		phone_code: '+880',
		distance_unit: 'km',
		tax_rules: { vat_pct: 5, tax_inclusive: true },
		default_lat: 23.8103,
		default_lng: 90.4125,
		default_locale: 'bn',
		timezone: 'Asia/Dhaka',
		is_active: true,
		config: {
			phone_prefix: '+880',
			phone_example: '01712345678',
			payment_methods: ['cod', 'bkash', 'nagad', 'rocket', 'card', 'wallet', 'bnpl', 'stripe', 'paypal'],
			local_payment_methods: ['cod', 'bkash', 'nagad', 'rocket', 'card', 'wallet', 'bnpl'],
			international_payment_methods: ['stripe', 'paypal'],
			rider_payout_methods: ['bkash', 'nagad', 'rocket', 'bank', 'wallet'],
			cashout_presets: [100, 500, 1000, 2000]
		}
	},
	{
		id: '',
		code: 'GB',
		name: 'United Kingdom',
		currency: 'GBP',
		currency_code: 'GBP',
		currency_symbol: '£',
		phone_code: '+44',
		distance_unit: 'miles',
		tax_rules: { vat_pct: 20, tax_inclusive: true },
		default_lat: 51.5074,
		default_lng: -0.1278,
		default_locale: 'en',
		timezone: 'Europe/London',
		is_active: true,
		config: {
			phone_prefix: '+44',
			phone_example: '07123456789',
			postcode_required: true,
			prices_include_tax: true,
			payment_methods: ['cod', 'card', 'stripe', 'apple_pay', 'google_pay', 'wallet', 'paypal'],
			local_payment_methods: ['card', 'wallet', 'cod'],
			international_payment_methods: ['stripe', 'apple_pay', 'google_pay', 'paypal'],
			rider_payout_methods: ['bank', 'wallet'],
			cashout_presets: [10, 25, 50, 100]
		}
	},
	{
		id: '',
		code: 'US',
		name: 'United States',
		currency: 'USD',
		currency_code: 'USD',
		currency_symbol: '$',
		phone_code: '+1',
		distance_unit: 'miles',
		tax_rules: { tax_inclusive: false },
		default_lat: 40.7128,
		default_lng: -74.006,
		default_locale: 'en',
		timezone: 'America/New_York',
		is_active: true,
		config: {
			phone_prefix: '+1',
			phone_example: '2025550123',
			postcode_required: true,
			postcode_label: 'ZIP code',
			state_required: true,
			state_label: 'State',
			prices_include_tax: false,
			payment_methods: ['cod', 'card', 'stripe', 'apple_pay', 'google_pay', 'wallet', 'paypal'],
			local_payment_methods: ['card', 'wallet', 'cod'],
			international_payment_methods: ['stripe', 'apple_pay', 'google_pay', 'paypal'],
			rider_payout_methods: ['bank', 'wallet'],
			cashout_presets: [10, 25, 50, 100]
		}
	}
];

/**
 * Best first guess before the real catalog/IP-detect finish: saved choice, then browser
 * language/timezone hint, else '' (meaning "unknown yet" — the active-country getter
 * degrades to the first loaded country, never a hardcoded market).
 */
export function guessCountryCode(): string {
	if (!browser) return '';
	try {
		const saved = localStorage.getItem(KEY);
		if (saved && /^[A-Z]{2,3}$/.test(saved)) return saved;

		// navigator.language gives locale hints like 'en-GB', 'en-US', 'bn-BD'
		const lang = typeof navigator !== 'undefined' ? navigator.language : '';
		const regionMatch = lang.match(/-([A-Z]{2})$/);
		if (regionMatch) return regionMatch[1];

		const tz = Intl.DateTimeFormat().resolvedOptions().timeZone;
		if (tz === 'Europe/London') return 'GB';
		if (tz?.startsWith('America/')) return 'US';
	} catch {
		/* SSR or blocked storage */
	}
	return '';
}

class CountryStore {
	countries = $state<CountryConfig[]>(FALLBACK);
	code = $state<string>('');
	loaded = $state(false);
	/** True when the user explicitly picked a country via the switcher. */
	userSelected = $state(false);
	/**
	 * Super-admin-only "All Countries" view (admin panel's AdminCountrySwitcher).
	 * When true, getGeoHeaders() sends "X-Country-ID: all" instead of the active
	 * country's id/code — GeoContextMiddleware only honors this for super_admin
	 * requests, so it's a no-op (silently ignored server-side) for anyone else.
	 */
	isGlobalView = $state(false);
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
		return (
			this.countries.find((c) => c.code === this.code) ??
			this.countries[0] ??
			FALLBACK[0]
		);
	}
	get countryId(): string {
		return this.current.id;
	}
	get currencyCode(): string {
		return this.current.currency_code || this.current.currency;
	}
	get currencySymbol(): string {
		return this.current.currency_symbol;
	}
	get phoneCode(): string {
		return this.current.phone_code;
	}
	get distanceUnit(): 'km' | 'miles' {
		return this.current.distance_unit ?? 'km';
	}
	get defaultCenter(): { lat: number; lng: number } {
		return { lat: this.current.default_lat, lng: this.current.default_lng };
	}
	/** @deprecated kept for older call sites; prefer comparing `code` directly. */
	get isUk(): boolean {
		return this.code === 'GB';
	}
	/** @deprecated kept for older call sites; prefer comparing `code` directly. */
	get isUs(): boolean {
		return this.code === 'US';
	}
	/** @deprecated kept for older call sites; prefer comparing `code` directly. */
	get isBd(): boolean {
		return this.code === 'BD';
	}
	/** Convenience: true when the active market does NOT use BDT. */
	get isNonBdt(): boolean {
		return this.currencyCode !== 'BDT';
	}

	/**
	 * Resolution order:
	 *   1. Saved explicit user choice (localStorage)           — honoured forever
	 *   2. Backend IP geolocation (`/config/country-detect`)   — accurate, no permission prompt
	 *   3. Browser timezone/locale hint                        — works offline, no network
	 *   4. The backend's own default active country            — never a hardcoded market
	 * Whenever step 2 or 3 picks the country, we show a tiny toast so the user knows and can override
	 * from the country switcher.
	 */
	async init() {
		const saved = this.readSaved();
		this.code = saved ?? guessCountryCode();
		this.userSelected = saved !== null;
		this.apply();

		// 1) Load the live country catalog (currency/config per country). Any active country the
		// backend returns is accepted — no hardcoded allowlist.
		try {
			const res = await api.get<CountryConfig[]>('/config/countries');
			if (res.success && Array.isArray(res.data) && res.data.length) {
				this.countries = res.data.map((raw) => {
					const fb = FALLBACK.find((f) => f.code === raw.code);
					const cfg = raw.config ?? fb?.config ?? {};
					const currCode = raw.currency_code || raw.currency || fb?.currency_code || 'BDT';
					const distRaw: string = raw.distance_unit || cfg.distance_unit || fb?.distance_unit || 'km';
					const distUnit: 'km' | 'miles' = distRaw === 'mi' || distRaw === 'miles' ? 'miles' : 'km';
					return {
						...fb,
						...raw,
						id: raw.id ?? fb?.id ?? '',
						currency: raw.currency || currCode,
						currency_code: currCode,
						currency_symbol:
							raw.currency_symbol ||
							(cfg as Record<string, any>).currency_symbol ||
							fb?.currency_symbol ||
							currCode,
						phone_code: raw.phone_code || cfg.phone_prefix || fb?.phone_code || '',
						distance_unit: distUnit,
						tax_rules: raw.tax_rules ?? fb?.tax_rules ?? {},
						default_lat:
							typeof raw.default_lat === 'number' && Number.isFinite(raw.default_lat)
								? raw.default_lat
								: (fb?.default_lat ?? 23.8103),
						default_lng:
							typeof raw.default_lng === 'number' && Number.isFinite(raw.default_lng)
								? raw.default_lng
								: (fb?.default_lng ?? 90.4125),
						is_active: raw.is_active ?? true,
						config: { ...(fb?.config ?? {}), ...cfg }
					};
				});
				if (!this.countries.some((c) => c.code === this.code)) {
					this.code = this.countries[0]?.code ?? this.code;
				}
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
		if (!browser) return null;
		try {
			const saved = localStorage.getItem(KEY);
			return saved && /^[A-Z]{2,3}$/.test(saved) ? saved : null;
		} catch {
			return null;
		}
	}

	/** Admin-panel-only: toggle the super_admin "All Countries" cross-country view. */
	setGlobalView(on: boolean) {
		this.isGlobalView = on;
		if (browser) {
			try {
				if (on) sessionStorage.setItem(GLOBAL_VIEW_KEY, '1');
				else sessionStorage.removeItem(GLOBAL_VIEW_KEY);
			} catch {
				/* ignore */
			}
		}
		this.notify(true);
	}

	/** Admin-panel-only: restore a previously-set "All Countries" view after a reload. */
	restoreGlobalView() {
		if (!browser) return;
		try {
			if (sessionStorage.getItem(GLOBAL_VIEW_KEY) === '1') this.isGlobalView = true;
		} catch {
			/* ignore */
		}
	}

	select(code: string) {
		if (this.isGlobalView) this.setGlobalView(false);
		if (!this.countries.some((c) => c.code === code)) return;
		this.code = code;
		this.userSelected = true;
		if (browser) {
			try {
				localStorage.setItem(KEY, code);
			} catch {
				/* ignore */
			}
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

	/** Currency & timezone follow the country; language is a separate user choice and is left alone. */
	private apply() {
		i18n.setCurrency(this.currencyCode);
		i18n.setActiveCountrySymbol(this.currencyCode, this.currencySymbol, this.code);
		if (!this.isGlobalView && this.current?.timezone) {
			i18n.setTimezone(this.current.timezone);
		}
	}
}

export const country = new CountryStore();
