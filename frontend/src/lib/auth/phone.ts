const BN_DIGITS = '০১২৩৪৫৬৭৮৯';

/** Converts Bengali digits to ASCII. */
export function toAsciiDigits(value: string): string {
	return value.replace(/[০-৯]/g, (d) => String(BN_DIGITS.indexOf(d)));
}

/**
 * Turns what a person types (`০১৭১২৩৪৫৬৭৮`, `+8801712345678`, `01712-345 678`, `1712345678`) into the
 * 11-digit local form `01XXXXXXXXX`, or returns null when it is not a Bangladeshi mobile number.
 */
export function normalizeBdPhone(raw: string): string | null {
	let s = toAsciiDigits(raw.trim()).replace(/[\s\-().]/g, '');
	s = s.replace(/^\+/, '');
	if (s.startsWith('00880')) s = s.slice(4);
	else if (s.startsWith('8801')) s = s.slice(2);
	if (s.length === 10 && s.startsWith('1')) s = '0' + s;
	return /^01[3-9]\d{8}$/.test(s) ? s : null;
}

/**
 * Turns what a person types (`07123456789`, `+447123456789`, `447123456789`) into the
 * 11-digit local UK form `07XXXXXXXXX`, or returns null when it is not a UK mobile number.
 */
export function normalizeUkPhone(raw: string): string | null {
	let s = raw.trim().replace(/[\s\-().]/g, '');
	s = s.replace(/^\+/, '');
	if (s.startsWith('44')) s = '0' + s.slice(2);
	return /^07\d{9}$/.test(s) ? s : null;
}


/**
 * Turns what a person types (`(202) 555-0123`, `+12025550123`, `12025550123`, `2025550123`) into the
 * 10-digit local US form `NPANXXXXXX`, or returns null when it is not a valid NANP number.
 * NANP rules: area code first digit 2-9, exchange first digit 2-9.
 */
export function normalizeUsPhone(raw: string): string | null {
	let s = raw.trim().replace(/[\s\-().]/g, '');
	s = s.replace(/^\+/, '');
	if (s.length === 11 && s.startsWith('1')) s = s.slice(1);
	return /^[2-9]\d{2}[2-9]\d{6}$/.test(s) ? s : null;
}

/**
 * Country-aware entry point: dispatches to the right validator for `countryCode`
 * (ISO 3166-1 alpha-2). Existing call sites keep using normalizeBdPhone/normalizePhone
 * directly and are unaffected; this is for new country-aware signup flows.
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
		case 'BD': return normalizeBdPhone(raw);
		default: return normalizePhone(raw);
	}
}

/**
 * Normalizes any phone number:
 * 1) If it matches Bangladeshi mobile format, returns 01XXXXXXXXX.
 * 2) If it is an international number (e.g. +1, +44, +971, +966, +91), returns +XXXXXXXXXXXX.
 */
export function normalizePhone(raw: string): string | null {
	const bd = normalizeBdPhone(raw);
	if (bd) return bd;
	let s = toAsciiDigits(raw.trim()).replace(/[\s\-().]/g, '');
	if (/^\+?[1-9]\d{7,14}$/.test(s)) {
		return s.startsWith('+') ? s : '+' + s;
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
