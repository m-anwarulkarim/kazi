/**
 * Lightweight reference dataset of major ISO-3166-1 alpha-2 countries, used by
 * the /admin/countries "Quick Fill from Standard Country" picker and its
 * inline validation. Not exhaustive — covers the markets this platform is
 * realistically likely to expand into, plus the standard majors.
 */
export interface IsoCountry {
	code: string;
	name: string;
	flag: string;
	currency_code: string;
	currency_symbol: string;
	phone_code: string;
	distance_unit: 'km' | 'miles';
	default_lat: number;
	default_lng: number;
	default_locale: string;
	timezone: string;
	default_vat_pct: number;
	tax_label: string;
}

/** Converts a 2-letter ISO-3166-1 alpha-2 code into its flag emoji via Regional Indicator Symbols. */
export function countryCodeToFlag(code: string): string {
	const normalized = (code || '').trim().toUpperCase();
	if (!/^[A-Z]{2}$/.test(normalized)) return '';
	const REGIONAL_INDICATOR_OFFSET = 0x1f1e6 - 'A'.charCodeAt(0);
	return String.fromCodePoint(
		...normalized.split('').map((ch) => ch.charCodeAt(0) + REGIONAL_INDICATOR_OFFSET)
	);
}

export const ISO_COUNTRIES: IsoCountry[] = [
	{ code: 'BD', name: 'Bangladesh', flag: countryCodeToFlag('BD'), currency_code: 'BDT', currency_symbol: '৳', phone_code: '+880', distance_unit: 'km', default_lat: 23.8103, default_lng: 90.4125, default_locale: 'bn', timezone: 'Asia/Dhaka', default_vat_pct: 5, tax_label: 'VAT' },
	{ code: 'GB', name: 'United Kingdom', flag: countryCodeToFlag('GB'), currency_code: 'GBP', currency_symbol: '£', phone_code: '+44', distance_unit: 'miles', default_lat: 51.5074, default_lng: -0.1278, default_locale: 'en', timezone: 'Europe/London', default_vat_pct: 20, tax_label: 'VAT' },
	{ code: 'US', name: 'United States', flag: countryCodeToFlag('US'), currency_code: 'USD', currency_symbol: '$', phone_code: '+1', distance_unit: 'miles', default_lat: 38.9072, default_lng: -77.0369, default_locale: 'en', timezone: 'America/New_York', default_vat_pct: 0, tax_label: 'Sales Tax' },
	{ code: 'IN', name: 'India', flag: countryCodeToFlag('IN'), currency_code: 'INR', currency_symbol: '₹', phone_code: '+91', distance_unit: 'km', default_lat: 28.6139, default_lng: 77.209, default_locale: 'en', timezone: 'Asia/Kolkata', default_vat_pct: 18, tax_label: 'GST' },
	{ code: 'PK', name: 'Pakistan', flag: countryCodeToFlag('PK'), currency_code: 'PKR', currency_symbol: '₨', phone_code: '+92', distance_unit: 'km', default_lat: 33.6844, default_lng: 73.0479, default_locale: 'en', timezone: 'Asia/Karachi', default_vat_pct: 17, tax_label: 'GST' },
	{ code: 'AE', name: 'United Arab Emirates', flag: countryCodeToFlag('AE'), currency_code: 'AED', currency_symbol: 'د.إ', phone_code: '+971', distance_unit: 'km', default_lat: 25.2048, default_lng: 55.2708, default_locale: 'en', timezone: 'Asia/Dubai', default_vat_pct: 5, tax_label: 'VAT' },
	{ code: 'SA', name: 'Saudi Arabia', flag: countryCodeToFlag('SA'), currency_code: 'SAR', currency_symbol: 'ر.س', phone_code: '+966', distance_unit: 'km', default_lat: 24.7136, default_lng: 46.6753, default_locale: 'en', timezone: 'Asia/Riyadh', default_vat_pct: 15, tax_label: 'VAT' },
	{ code: 'MY', name: 'Malaysia', flag: countryCodeToFlag('MY'), currency_code: 'MYR', currency_symbol: 'RM', phone_code: '+60', distance_unit: 'km', default_lat: 3.139, default_lng: 101.6869, default_locale: 'en', timezone: 'Asia/Kuala_Lumpur', default_vat_pct: 6, tax_label: 'SST' },
	{ code: 'SG', name: 'Singapore', flag: countryCodeToFlag('SG'), currency_code: 'SGD', currency_symbol: 'S$', phone_code: '+65', distance_unit: 'km', default_lat: 1.3521, default_lng: 103.8198, default_locale: 'en', timezone: 'Asia/Singapore', default_vat_pct: 9, tax_label: 'GST' },
	{ code: 'CA', name: 'Canada', flag: countryCodeToFlag('CA'), currency_code: 'CAD', currency_symbol: 'C$', phone_code: '+1', distance_unit: 'km', default_lat: 45.4215, default_lng: -75.6972, default_locale: 'en', timezone: 'America/Toronto', default_vat_pct: 5, tax_label: 'GST' },
	{ code: 'AU', name: 'Australia', flag: countryCodeToFlag('AU'), currency_code: 'AUD', currency_symbol: 'A$', phone_code: '+61', distance_unit: 'km', default_lat: -35.2809, default_lng: 149.13, default_locale: 'en', timezone: 'Australia/Sydney', default_vat_pct: 10, tax_label: 'GST' },
	{ code: 'DE', name: 'Germany', flag: countryCodeToFlag('DE'), currency_code: 'EUR', currency_symbol: '€', phone_code: '+49', distance_unit: 'km', default_lat: 52.52, default_lng: 13.405, default_locale: 'en', timezone: 'Europe/Berlin', default_vat_pct: 19, tax_label: 'VAT' },
	{ code: 'FR', name: 'France', flag: countryCodeToFlag('FR'), currency_code: 'EUR', currency_symbol: '€', phone_code: '+33', distance_unit: 'km', default_lat: 48.8566, default_lng: 2.3522, default_locale: 'en', timezone: 'Europe/Paris', default_vat_pct: 20, tax_label: 'VAT' },
	{ code: 'ES', name: 'Spain', flag: countryCodeToFlag('ES'), currency_code: 'EUR', currency_symbol: '€', phone_code: '+34', distance_unit: 'km', default_lat: 40.4168, default_lng: -3.7038, default_locale: 'en', timezone: 'Europe/Madrid', default_vat_pct: 21, tax_label: 'VAT' },
	{ code: 'IT', name: 'Italy', flag: countryCodeToFlag('IT'), currency_code: 'EUR', currency_symbol: '€', phone_code: '+39', distance_unit: 'km', default_lat: 41.9028, default_lng: 12.4964, default_locale: 'en', timezone: 'Europe/Rome', default_vat_pct: 22, tax_label: 'VAT' },
	{ code: 'NL', name: 'Netherlands', flag: countryCodeToFlag('NL'), currency_code: 'EUR', currency_symbol: '€', phone_code: '+31', distance_unit: 'km', default_lat: 52.3676, default_lng: 4.9041, default_locale: 'en', timezone: 'Europe/Amsterdam', default_vat_pct: 21, tax_label: 'VAT' },
	{ code: 'JP', name: 'Japan', flag: countryCodeToFlag('JP'), currency_code: 'JPY', currency_symbol: '¥', phone_code: '+81', distance_unit: 'km', default_lat: 35.6762, default_lng: 139.6503, default_locale: 'en', timezone: 'Asia/Tokyo', default_vat_pct: 10, tax_label: 'Consumption Tax' },
	{ code: 'CN', name: 'China', flag: countryCodeToFlag('CN'), currency_code: 'CNY', currency_symbol: '¥', phone_code: '+86', distance_unit: 'km', default_lat: 39.9042, default_lng: 116.4074, default_locale: 'en', timezone: 'Asia/Shanghai', default_vat_pct: 13, tax_label: 'VAT' },
	{ code: 'TR', name: 'Turkey', flag: countryCodeToFlag('TR'), currency_code: 'TRY', currency_symbol: '₺', phone_code: '+90', distance_unit: 'km', default_lat: 39.9334, default_lng: 32.8597, default_locale: 'en', timezone: 'Europe/Istanbul', default_vat_pct: 20, tax_label: 'VAT' },
	{ code: 'ID', name: 'Indonesia', flag: countryCodeToFlag('ID'), currency_code: 'IDR', currency_symbol: 'Rp', phone_code: '+62', distance_unit: 'km', default_lat: -6.2088, default_lng: 106.8456, default_locale: 'en', timezone: 'Asia/Jakarta', default_vat_pct: 11, tax_label: 'VAT' },
	{ code: 'TH', name: 'Thailand', flag: countryCodeToFlag('TH'), currency_code: 'THB', currency_symbol: '฿', phone_code: '+66', distance_unit: 'km', default_lat: 13.7563, default_lng: 100.5018, default_locale: 'en', timezone: 'Asia/Bangkok', default_vat_pct: 7, tax_label: 'VAT' },
	{ code: 'VN', name: 'Vietnam', flag: countryCodeToFlag('VN'), currency_code: 'VND', currency_symbol: '₫', phone_code: '+84', distance_unit: 'km', default_lat: 21.0278, default_lng: 105.8342, default_locale: 'en', timezone: 'Asia/Ho_Chi_Minh', default_vat_pct: 10, tax_label: 'VAT' },
	{ code: 'NG', name: 'Nigeria', flag: countryCodeToFlag('NG'), currency_code: 'NGN', currency_symbol: '₦', phone_code: '+234', distance_unit: 'km', default_lat: 9.0765, default_lng: 7.3986, default_locale: 'en', timezone: 'Africa/Lagos', default_vat_pct: 7.5, tax_label: 'VAT' },
	{ code: 'KE', name: 'Kenya', flag: countryCodeToFlag('KE'), currency_code: 'KES', currency_symbol: 'KSh', phone_code: '+254', distance_unit: 'km', default_lat: -1.2921, default_lng: 36.8219, default_locale: 'en', timezone: 'Africa/Nairobi', default_vat_pct: 16, tax_label: 'VAT' },
	{ code: 'ZA', name: 'South Africa', flag: countryCodeToFlag('ZA'), currency_code: 'ZAR', currency_symbol: 'R', phone_code: '+27', distance_unit: 'km', default_lat: -25.7479, default_lng: 28.2293, default_locale: 'en', timezone: 'Africa/Johannesburg', default_vat_pct: 15, tax_label: 'VAT' },
	{ code: 'BR', name: 'Brazil', flag: countryCodeToFlag('BR'), currency_code: 'BRL', currency_symbol: 'R$', phone_code: '+55', distance_unit: 'km', default_lat: -15.7939, default_lng: -47.8828, default_locale: 'en', timezone: 'America/Sao_Paulo', default_vat_pct: 17, tax_label: 'ICMS' },
	{ code: 'MX', name: 'Mexico', flag: countryCodeToFlag('MX'), currency_code: 'MXN', currency_symbol: '$', phone_code: '+52', distance_unit: 'km', default_lat: 19.4326, default_lng: -99.1332, default_locale: 'en', timezone: 'America/Mexico_City', default_vat_pct: 16, tax_label: 'VAT' }
];

const ISO_COUNTRIES_BY_CODE = new Map(ISO_COUNTRIES.map((c) => [c.code, c]));

export function findIsoCountry(code: string): IsoCountry | undefined {
	return ISO_COUNTRIES_BY_CODE.get((code || '').trim().toUpperCase());
}

/** Standard ISO-4217 three-letter currency codes — majors plus every currency used above. */
export const VALID_ISO_CURRENCIES: Set<string> = new Set([
	'BDT', 'GBP', 'USD', 'INR', 'PKR', 'AED', 'SAR', 'MYR', 'SGD', 'CAD', 'AUD', 'EUR',
	'JPY', 'CNY', 'TRY', 'IDR', 'THB', 'VND', 'NGN', 'KES', 'ZAR', 'BRL', 'MXN',
	'NZD', 'CHF', 'SEK', 'NOK', 'DKK', 'PLN', 'CZK', 'HUF', 'RON', 'HKD', 'KRW',
	'PHP', 'EGP', 'QAR', 'KWD', 'BHD', 'OMR', 'JOD', 'LKR', 'NPR', 'MMK', 'KHR',
	'LAK', 'MAD', 'TND', 'DZD', 'GHS', 'TZS', 'UGX', 'ETB', 'ARS', 'CLP', 'COP', 'PEN', 'UYU'
]);
