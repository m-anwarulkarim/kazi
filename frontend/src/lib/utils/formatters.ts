import { country } from '$lib/stores/country.svelte';
import { i18n } from '$lib/i18n/index.svelte.js';
import type { CountryConfig } from '$lib/stores/country.svelte';

/**
 * Shared, country-aware formatters. These read `currency_code` / `currency_symbol` /
 * `distance_unit` / `default_lat` / `default_lng` / `phone_code` straight off the active
 * `CountryConfig` (or one explicitly passed in) — never a hardcoded `BDT`/`৳`/`£`, phone
 * prefix, or Dhaka coordinate. New country-aware call sites should prefer these over the
 * older `i18n.formatPrice()` (which assumes BDT-sourced amounts and does FX conversion).
 */

export interface FormatCurrencyOptions {
	/** Divide by `countryConfig.config.minor_units_per_major` (default 100) before formatting. */
	isMinorUnits?: boolean;
	/** Override the Intl locale used for digit grouping; defaults to `i18n.intlLocale`. */
	locale?: string;
}

export function formatCurrency(
	amount: number,
	countryConfig: CountryConfig = country.current,
	opts: FormatCurrencyOptions = {}
): string {
	const minorPerMajor = countryConfig.config?.minor_units_per_major ?? 100;
	const value = Number.isFinite(amount) ? amount : 0;
	const major = opts.isMinorUnits ? value / minorPerMajor : value;
	const symbol = countryConfig.currency_symbol || countryConfig.currency_code || countryConfig.currency;
	const locale = opts.locale || i18n.intlLocale;
	const rounded = Math.round(major * 100) / 100;
	const formatted = Number.isInteger(rounded)
		? rounded.toLocaleString(locale)
		: rounded.toFixed(2);
	return `${symbol}${i18n.isBangla ? i18n.formatNumber(formatted) : formatted}`;
}

export interface FormatDistanceOptions {
	/** Unit `metersOrKm` is already expressed in. Defaults to `'m'` (meters), the usual API unit. */
	inputUnit?: 'm' | 'km';
}

export function formatDistance(
	metersOrKm: number,
	countryConfig: CountryConfig = country.current,
	opts: FormatDistanceOptions = {}
): string {
	const value = Number.isFinite(metersOrKm) ? metersOrKm : 0;
	const meters = opts.inputUnit === 'km' ? value * 1000 : value;
	const unit = countryConfig.distance_unit ?? 'km';

	if (unit === 'miles') {
		const miles = meters / 1609.344;
		if (miles < 0.1) {
			const feet = meters * 3.28084;
			return `${Math.round(feet)} ft`;
		}
		return `${miles.toFixed(miles < 10 ? 1 : 0)} mi`;
	}

	const km = meters / 1000;
	if (km < 1) {
		return `${Math.round(meters)} m`;
	}
	return `${km.toFixed(km < 10 ? 1 : 0)} km`;
}

export function formatDateTime(
	input: string | number | Date,
	countryConfig: CountryConfig = country.current,
	opts: Intl.DateTimeFormatOptions = {}
): string {
	const date = input instanceof Date ? input : new Date(input);
	if (Number.isNaN(date.getTime())) return '';
	const timeZone = countryConfig.timezone || i18n.timezone || 'UTC';
	try {
		return new Intl.DateTimeFormat(i18n.intlLocale, {
			dateStyle: opts.dateStyle ?? (Object.keys(opts).length ? undefined : 'medium'),
			timeStyle: opts.timeStyle ?? (Object.keys(opts).length ? undefined : 'short'),
			timeZone,
			...opts
		}).format(date);
	} catch {
		return date.toISOString();
	}
}

export function getMapDefaults(countryConfig: CountryConfig = country.current): {
	lat: number;
	lng: number;
	zoom: number;
} {
	return { lat: countryConfig.default_lat, lng: countryConfig.default_lng, zoom: 12 };
}

export function formatPhonePrefix(countryConfig: CountryConfig = country.current): {
	code: string;
	example: string;
} {
	return {
		code: countryConfig.phone_code || countryConfig.config?.phone_prefix || '',
		example: countryConfig.config?.phone_example || ''
	};
}
