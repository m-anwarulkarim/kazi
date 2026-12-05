/**
 * ISO 3166-1 alpha-2 codes offered when a country has to be chosen (country of origin, and so on).
 * Names come from the browser's Intl.DisplayNames in the visitor's language, so nothing is translated by hand.
 */
export const COUNTRY_CODES = [
	'BD', 'IN', 'PK', 'LK', 'NP', 'BT', 'MV', 'MM', 'TH', 'VN', 'ID', 'MY', 'SG', 'PH', 'CN', 'JP', 'KR', 'HK', 'TW',
	'AE', 'SA', 'QA', 'KW', 'OM', 'BH', 'TR', 'IR', 'IQ', 'EG', 'MA', 'ZA', 'NG', 'KE', 'ET',
	'GB', 'IE', 'FR', 'DE', 'IT', 'ES', 'PT', 'NL', 'BE', 'CH', 'AT', 'SE', 'NO', 'DK', 'FI', 'PL', 'GR', 'RU', 'UA',
	'US', 'CA', 'MX', 'BR', 'AR', 'CL', 'CO', 'PE', 'AU', 'NZ'
] as const;

export type CountryCode = (typeof COUNTRY_CODES)[number];

export function countryName(code: string, locale = 'en'): string {
	try {
		return new Intl.DisplayNames([locale], { type: 'region' }).of(code.toUpperCase()) ?? code;
	} catch {
		return code;
	}
}

/** Flag emoji for a two-letter code, or an empty string for anything else. */
export function countryFlag(code: string): string {
	const c = code.toUpperCase();
	if (!/^[A-Z]{2}$/.test(c)) return '';
	return String.fromCodePoint(...[...c].map((ch) => 0x1f1e6 + ch.charCodeAt(0) - 65));
}
