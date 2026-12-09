import { describe, it, expect } from 'vitest';
import { formatCurrency, formatDistance, getMapDefaults, formatPhonePrefix } from './formatters';
import type { CountryConfig } from '$lib/stores/country.svelte';

function makeCountry(overrides: Partial<CountryConfig> = {}): CountryConfig {
	return {
		id: 'c1',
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
		config: { phone_example: '07123456789', minor_units_per_major: 100 },
		...overrides
	};
}

describe('formatCurrency', () => {
	it('formats a major-unit amount with the country symbol', () => {
		const gb = makeCountry();
		expect(formatCurrency(12.5, gb)).toBe('£12.50');
	});

	it('divides minor units by minor_units_per_major', () => {
		const gb = makeCountry();
		expect(formatCurrency(1250, gb, { isMinorUnits: true })).toBe('£12.50');
	});

	it('uses a custom minor_units_per_major when the country config sets one', () => {
		const custom = makeCountry({ config: { minor_units_per_major: 1000 } });
		expect(formatCurrency(1500, custom, { isMinorUnits: true })).toBe('£1.50');
	});

	it('falls back to the currency code when no symbol is set', () => {
		const noSymbol = makeCountry({ currency_symbol: '' });
		expect(formatCurrency(10, noSymbol)).toBe('GBP10');
	});
});

describe('formatDistance', () => {
	it('formats meters as km for a km-unit country', () => {
		const bd = makeCountry({ distance_unit: 'km' });
		expect(formatDistance(2500, bd)).toBe('2.5 km');
	});

	it('formats sub-km meters directly', () => {
		const bd = makeCountry({ distance_unit: 'km' });
		expect(formatDistance(450, bd)).toBe('450 m');
	});

	it('formats meters as miles for a miles-unit country', () => {
		const gb = makeCountry({ distance_unit: 'miles' });
		expect(formatDistance(1609.344, gb)).toBe('1.0 mi');
	});

	it('formats short miles-unit distances as feet', () => {
		const gb = makeCountry({ distance_unit: 'miles' });
		expect(formatDistance(30, gb)).toBe('98 ft');
	});

	it('accepts km input via inputUnit', () => {
		const bd = makeCountry({ distance_unit: 'km' });
		expect(formatDistance(3, bd, { inputUnit: 'km' })).toBe('3.0 km');
	});
});

describe('getMapDefaults', () => {
	it('reads lat/lng straight from the country config', () => {
		const us = makeCountry({ default_lat: 40.7128, default_lng: -74.006 });
		expect(getMapDefaults(us)).toEqual({ lat: 40.7128, lng: -74.006, zoom: 12 });
	});
});

describe('formatPhonePrefix', () => {
	it('reads phone_code and the config example', () => {
		const gb = makeCountry();
		expect(formatPhonePrefix(gb)).toEqual({ code: '+44', example: '07123456789' });
	});

	it('falls back to config.phone_prefix when phone_code is empty', () => {
		const legacy = makeCountry({ phone_code: '', config: { phone_prefix: '+1' } });
		expect(formatPhonePrefix(legacy)).toEqual({ code: '+1', example: '' });
	});
});
