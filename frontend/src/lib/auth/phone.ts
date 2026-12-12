import type { CountryConfig } from '$lib/stores/country.svelte';

const BN_DIGITS = '\u09E6\u09E7\u09E8\u09E9\u09EA\u09EB\u09EC\u09ED\u09EE\u09EF';

/** Converts Bengali digits to ASCII. */
export function toAsciiDigits(value: string): string {
	return value.replace(/[\u09E6-\u09EF]/g, (d) => String(BN_DIGITS.indexOf(d)));
}

/**
 * Turns what a person types (e.g. Bengali digits, `+8801712345678`, `01712-345 678`, `1712345678`) into the
 * 11-digit local form `01XXXXXXXXX`, or returns null when it is not a Bangladeshi mobile number.
 */
export function normalizeBdPhone(raw: string): string | null {
	let s = toAsciiDigits(raw.trim()).replace(/[\s\-().]/g, '');
	const hadPlus = s.startsWith('+');
	s = s.replace(/^\+/, '');
	if (hadPlus && !s.startsWith('880') && !s.startsWith('00880')) return null;
	if (s.startsWith('00880')) s = s.slice(4);
	else if (s.startsWith('8801')) s = s.slice(2);
	if (s.length === 10 && s.startsWith('1')) s = '0' + s;
	return /^01[3-9]\d{8}$/.test(s) ? s : null;
}

/**
 * Turns what a person types (`07123456789`, `7123456789`, `+447123456789`, `447123456789`,
 * `+4407123456789`) into the 11-digit local UK form `07XXXXXXXXX`, or returns null when invalid.
 */
export function normalizeUkPhone(raw: string): string | null {
	let s = raw.trim().replace(/[\s\-().]/g, '');
	const hadPlus = s.startsWith('+');
	s = s.replace(/^\+/, '');
	if (hadPlus && !s.startsWith('44') && !s.startsWith('0044')) return null;
	if (s.startsWith('0044')) s = s.slice(4);
	else if (s.startsWith('44')) s = s.slice(2);
	if (s.length === 10 && s.startsWith('7')) s = '0' + s;
	return /^07\d{9}$/.test(s) ? s : null;
}

/**
 * Turns what a person types (`(202) 555-0123`, `+12025550123`, `12025550123`, `2025550123`) into the
 * 10-digit local US form `NPANXXXXXX`, or returns null when it is not a valid NANP number.
 * NANP rules: area code first digit 2-9, exchange first digit 2-9.
 */
export function normalizeUsPhone(raw: string): string | null {
	let s = raw.trim().replace(/[\s\-().]/g, '');
	const hadPlus = s.startsWith('+');
	s = s.replace(/^\+/, '');
	if (hadPlus && !s.startsWith('1')) return null;
	if (s.length === 11 && s.startsWith('1')) s = s.slice(1);
	return /^[2-9]\d{2}[2-9]\d{6}$/.test(s) ? s : null;
}

/**
 * Country-aware entry point: validates against the selected market (`BD`, `GB`, `US`)
 * and returns canonical E.164 (`+880...`, `+447...`, `+1...`) or local BD form.
 * Never falls back to blind `+` prefixing when the selected country rejects the input.
 */
export function normalizePhoneForCountry(raw: string, countryCode: string): string | null {
	switch (countryCode.toUpperCase()) {
		case 'GB': {
			const uk = normalizeUkPhone(raw);
			return uk ? `+44${uk.slice(1)}` : null;
		}
		case 'US': {
			const us = normalizeUsPhone(raw);
			return us ? `+1${us}` : null;
		}
		case 'BD':
			return normalizeBdPhone(raw);
		default:
			return normalizePhone(raw);
	}
}

/**
 * Country-config-aware entry point (mirrors the backend's `NormalizeWithCountryConfig`):
 * dispatches to the existing BD/GB/US validators for those markets, and for any other active
 * country strips that country's own `phone_code` dial prefix (and a local trunk `0`) using
 * `countryConfig.phone_code` — never hardcoding `+880`/`+44` for a market the config doesn't name.
 * Returns canonical E.164, or `null` when the input doesn't look like a valid number for the
 * selected country.
 */
export function normalizePhoneWithCountryConfig(raw: string, countryConfig: CountryConfig): string | null {
	const code = (countryConfig.code || '').toUpperCase();
	if (code === 'BD' || code === 'GB' || code === 'US') {
		return normalizePhoneForCountry(raw, code);
	}
	const dialCode = countryConfig.phone_code || countryConfig.config?.phone_prefix || '';
	let s = toAsciiDigits(raw.trim()).replace(/[\s\-().]/g, '');
	const hadPlus = s.startsWith('+');
	s = s.replace(/^\+/, '');
	const dialDigits = dialCode.replace(/^\+/, '');
	if (dialDigits) {
		if (hadPlus && !s.startsWith(dialDigits)) return null;
		if (s.startsWith(dialDigits)) s = s.slice(dialDigits.length);
	} else if (hadPlus) {
		// No dial code on file for this country yet: fall back to accepting a bare E.164 number.
		return /^\+[1-9]\d{7,14}$/.test(`+${s}`) ? `+${s}` : null;
	}
	s = s.replace(/^0+/, '');
	if (!/^\d{7,15}$/.test(s)) return null;
	return dialDigits ? `+${dialDigits}${s}` : `+${s}`;
}

/**
 * Normalizes any phone number when no market country filter applies:
 * 1) If it matches Bangladeshi mobile format, returns 01XXXXXXXXX.
 * 2) If it matches UK mobile format (07XXXXXXXXX / 7XXXXXXXXX / +447...), returns +447XXXXXXXXX.
 * 3) If it is an explicit international E.164 number (+...), returns +XXXXXXXXXXXX.
 */
export function normalizePhone(raw: string): string | null {
	const bd = normalizeBdPhone(raw);
	if (bd) return bd;
	const uk = normalizeUkPhone(raw);
	if (uk) return `+44${uk.slice(1)}`;
	const s = toAsciiDigits(raw.trim()).replace(/[\s\-().]/g, '');
	if (/^\+[1-9]\d{7,14}$/.test(s)) {
		return s;
	}
	return null;
}

/** Loose email shape check (the server is the real authority). */
export function looksLikeEmail(value: string): boolean {
	return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim());
}

/** Rough password strength: 0 (too short) … 4 (strong). */
export function passwordStrength(pw: string): 0 | 1 | 2 | 3 | 4 {
	if (pw.length < 6) return 0;
	let score = 1;
	if (pw.length >= 8) score++;
	if (/[a-z]/.test(pw) && /[A-Z]/.test(pw)) score++;
	if (/\d/.test(pw) && /[^A-Za-z0-9]/.test(pw)) score++;
	return Math.min(4, score) as 1 | 2 | 3 | 4;
}
