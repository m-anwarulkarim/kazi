/**
 * Comprehensive ISO-3166-1 alpha-2 country reference dataset used by
 * `/admin/countries` Quick Fill & inline currency/dial/tax validation.
 * Visual flags are rendered via `<CountryFlag />` (`flag-icons` SVGs).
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

/** Converts a 2-letter ISO-3166-1 alpha-2 code into its flag emoji (kept only for plain-text fallback). */
export function countryCodeToFlag(code: string): string {
	const normalized = (code || '').trim().toUpperCase();
	if (!/^[A-Z]{2}$/.test(normalized)) return '';
	const REGIONAL_INDICATOR_OFFSET = 0x1f1e6 - 'A'.charCodeAt(0);
	return String.fromCodePoint(
		...normalized.split('').map((ch) => ch.charCodeAt(0) + REGIONAL_INDICATOR_OFFSET)
	);
}

export const ISO_COUNTRIES: IsoCountry[] = [
	// Active / Core
	{ code: 'BD', name: 'Bangladesh', flag: 'BD', currency_code: 'BDT', currency_symbol: '৳', phone_code: '+880', distance_unit: 'km', default_lat: 23.8103, default_lng: 90.4125, default_locale: 'bn', timezone: 'Asia/Dhaka', default_vat_pct: 5, tax_label: 'VAT' },
	{ code: 'GB', name: 'United Kingdom', flag: 'GB', currency_code: 'GBP', currency_symbol: '£', phone_code: '+44', distance_unit: 'miles', default_lat: 51.5074, default_lng: -0.1278, default_locale: 'en', timezone: 'Europe/London', default_vat_pct: 20, tax_label: 'VAT' },
	{ code: 'US', name: 'United States', flag: 'US', currency_code: 'USD', currency_symbol: '$', phone_code: '+1', distance_unit: 'miles', default_lat: 38.9072, default_lng: -77.0369, default_locale: 'en', timezone: 'America/New_York', default_vat_pct: 0, tax_label: 'Sales Tax' },
	// Middle East
	{ code: 'AE', name: 'United Arab Emirates', flag: 'AE', currency_code: 'AED', currency_symbol: 'د.إ', phone_code: '+971', distance_unit: 'km', default_lat: 25.2048, default_lng: 55.2708, default_locale: 'en', timezone: 'Asia/Dubai', default_vat_pct: 5, tax_label: 'VAT' },
	{ code: 'SA', name: 'Saudi Arabia', flag: 'SA', currency_code: 'SAR', currency_symbol: 'ر.س', phone_code: '+966', distance_unit: 'km', default_lat: 24.7136, default_lng: 46.6753, default_locale: 'ar', timezone: 'Asia/Riyadh', default_vat_pct: 15, tax_label: 'VAT' },
	{ code: 'QA', name: 'Qatar', flag: 'QA', currency_code: 'QAR', currency_symbol: 'ر.ق', phone_code: '+974', distance_unit: 'km', default_lat: 25.2854, default_lng: 51.531, default_locale: 'ar', timezone: 'Asia/Qatar', default_vat_pct: 0, tax_label: 'VAT' },
	{ code: 'KW', name: 'Kuwait', flag: 'KW', currency_code: 'KWD', currency_symbol: 'د.ك', phone_code: '+965', distance_unit: 'km', default_lat: 29.3759, default_lng: 47.9774, default_locale: 'ar', timezone: 'Asia/Kuwait', default_vat_pct: 0, tax_label: 'VAT' },
	{ code: 'OM', name: 'Oman', flag: 'OM', currency_code: 'OMR', currency_symbol: 'ر.ع.', phone_code: '+968', distance_unit: 'km', default_lat: 23.588, default_lng: 58.3829, default_locale: 'ar', timezone: 'Asia/Muscat', default_vat_pct: 5, tax_label: 'VAT' },
	{ code: 'BH', name: 'Bahrain', flag: 'BH', currency_code: 'BHD', currency_symbol: '.د.ب', phone_code: '+973', distance_unit: 'km', default_lat: 26.2285, default_lng: 50.586, default_locale: 'ar', timezone: 'Asia/Bahrain', default_vat_pct: 10, tax_label: 'VAT' },
	{ code: 'JO', name: 'Jordan', flag: 'JO', currency_code: 'JOD', currency_symbol: 'د.ا', phone_code: '+962', distance_unit: 'km', default_lat: 31.9454, default_lng: 35.9284, default_locale: 'ar', timezone: 'Asia/Amman', default_vat_pct: 16, tax_label: 'GST' },
	{ code: 'LB', name: 'Lebanon', flag: 'LB', currency_code: 'LBP', currency_symbol: 'ل.ل', phone_code: '+961', distance_unit: 'km', default_lat: 33.8938, default_lng: 35.5018, default_locale: 'ar', timezone: 'Asia/Beirut', default_vat_pct: 11, tax_label: 'VAT' },
	{ code: 'EG', name: 'Egypt', flag: 'EG', currency_code: 'EGP', currency_symbol: 'E£', phone_code: '+20', distance_unit: 'km', default_lat: 30.0444, default_lng: 31.2357, default_locale: 'ar', timezone: 'Africa/Cairo', default_vat_pct: 14, tax_label: 'VAT' },
	{ code: 'TR', name: 'Turkey', flag: 'TR', currency_code: 'TRY', currency_symbol: '₺', phone_code: '+90', distance_unit: 'km', default_lat: 41.0082, default_lng: 28.9784, default_locale: 'en', timezone: 'Europe/Istanbul', default_vat_pct: 20, tax_label: 'KDV' },
	// South, Southeast & East Asia
	{ code: 'IN', name: 'India', flag: 'IN', currency_code: 'INR', currency_symbol: '₹', phone_code: '+91', distance_unit: 'km', default_lat: 28.6139, default_lng: 77.209, default_locale: 'en', timezone: 'Asia/Kolkata', default_vat_pct: 18, tax_label: 'GST' },
	{ code: 'PK', name: 'Pakistan', flag: 'PK', currency_code: 'PKR', currency_symbol: '₨', phone_code: '+92', distance_unit: 'km', default_lat: 31.5204, default_lng: 74.3587, default_locale: 'en', timezone: 'Asia/Karachi', default_vat_pct: 18, tax_label: 'GST' },
	{ code: 'NP', name: 'Nepal', flag: 'NP', currency_code: 'NPR', currency_symbol: 'रू', phone_code: '+977', distance_unit: 'km', default_lat: 27.7172, default_lng: 85.324, default_locale: 'en', timezone: 'Asia/Kathmandu', default_vat_pct: 13, tax_label: 'VAT' },
	{ code: 'LK', name: 'Sri Lanka', flag: 'LK', currency_code: 'LKR', currency_symbol: 'Rs', phone_code: '+94', distance_unit: 'km', default_lat: 6.9271, default_lng: 79.8612, default_locale: 'en', timezone: 'Asia/Colombo', default_vat_pct: 18, tax_label: 'VAT' },
	{ code: 'MY', name: 'Malaysia', flag: 'MY', currency_code: 'MYR', currency_symbol: 'RM', phone_code: '+60', distance_unit: 'km', default_lat: 3.139, default_lng: 101.6869, default_locale: 'en', timezone: 'Asia/Kuala_Lumpur', default_vat_pct: 6, tax_label: 'SST' },
	{ code: 'SG', name: 'Singapore', flag: 'SG', currency_code: 'SGD', currency_symbol: 'S$', phone_code: '+65', distance_unit: 'km', default_lat: 1.3521, default_lng: 103.8198, default_locale: 'en', timezone: 'Asia/Singapore', default_vat_pct: 9, tax_label: 'GST' },
	{ code: 'ID', name: 'Indonesia', flag: 'ID', currency_code: 'IDR', currency_symbol: 'Rp', phone_code: '+62', distance_unit: 'km', default_lat: -6.2088, default_lng: 106.8456, default_locale: 'en', timezone: 'Asia/Jakarta', default_vat_pct: 11, tax_label: 'PPN' },
	{ code: 'TH', name: 'Thailand', flag: 'TH', currency_code: 'THB', currency_symbol: '฿', phone_code: '+66', distance_unit: 'km', default_lat: 13.7563, default_lng: 100.5018, default_locale: 'en', timezone: 'Asia/Bangkok', default_vat_pct: 7, tax_label: 'VAT' },
	{ code: 'VN', name: 'Vietnam', flag: 'VN', currency_code: 'VND', currency_symbol: '₫', phone_code: '+84', distance_unit: 'km', default_lat: 21.0278, default_lng: 105.8342, default_locale: 'en', timezone: 'Asia/Ho_Chi_Minh', default_vat_pct: 10, tax_label: 'VAT' },
	{ code: 'PH', name: 'Philippines', flag: 'PH', currency_code: 'PHP', currency_symbol: '₱', phone_code: '+63', distance_unit: 'km', default_lat: 14.5995, default_lng: 120.9842, default_locale: 'en', timezone: 'Asia/Manila', default_vat_pct: 12, tax_label: 'VAT' },
	{ code: 'JP', name: 'Japan', flag: 'JP', currency_code: 'JPY', currency_symbol: '¥', phone_code: '+81', distance_unit: 'km', default_lat: 35.6762, default_lng: 139.6503, default_locale: 'en', timezone: 'Asia/Tokyo', default_vat_pct: 10, tax_label: 'Consumption Tax' },
	{ code: 'KR', name: 'South Korea', flag: 'KR', currency_code: 'KRW', currency_symbol: '₩', phone_code: '+82', distance_unit: 'km', default_lat: 37.5665, default_lng: 126.978, default_locale: 'en', timezone: 'Asia/Seoul', default_vat_pct: 10, tax_label: 'VAT' },
	{ code: 'CN', name: 'China', flag: 'CN', currency_code: 'CNY', currency_symbol: '¥', phone_code: '+86', distance_unit: 'km', default_lat: 39.9042, default_lng: 116.4074, default_locale: 'zh', timezone: 'Asia/Shanghai', default_vat_pct: 13, tax_label: 'VAT' },
	{ code: 'HK', name: 'Hong Kong', flag: 'HK', currency_code: 'HKD', currency_symbol: 'HK$', phone_code: '+852', distance_unit: 'km', default_lat: 22.3193, default_lng: 114.1694, default_locale: 'en', timezone: 'Asia/Hong_Kong', default_vat_pct: 0, tax_label: 'Tax' },
	// Europe
	{ code: 'DE', name: 'Germany', flag: 'DE', currency_code: 'EUR', currency_symbol: '€', phone_code: '+49', distance_unit: 'km', default_lat: 52.52, default_lng: 13.405, default_locale: 'en', timezone: 'Europe/Berlin', default_vat_pct: 19, tax_label: 'MwSt' },
	{ code: 'FR', name: 'France', flag: 'FR', currency_code: 'EUR', currency_symbol: '€', phone_code: '+33', distance_unit: 'km', default_lat: 48.8566, default_lng: 2.3522, default_locale: 'en', timezone: 'Europe/Paris', default_vat_pct: 20, tax_label: 'TVA' },
	{ code: 'IT', name: 'Italy', flag: 'IT', currency_code: 'EUR', currency_symbol: '€', phone_code: '+39', distance_unit: 'km', default_lat: 41.9028, default_lng: 12.4964, default_locale: 'en', timezone: 'Europe/Rome', default_vat_pct: 22, tax_label: 'IVA' },
	{ code: 'ES', name: 'Spain', flag: 'ES', currency_code: 'EUR', currency_symbol: '€', phone_code: '+34', distance_unit: 'km', default_lat: 40.4168, default_lng: -3.7038, default_locale: 'en', timezone: 'Europe/Madrid', default_vat_pct: 21, tax_label: 'IVA' },
	{ code: 'NL', name: 'Netherlands', flag: 'NL', currency_code: 'EUR', currency_symbol: '€', phone_code: '+31', distance_unit: 'km', default_lat: 52.3676, default_lng: 4.9041, default_locale: 'en', timezone: 'Europe/Amsterdam', default_vat_pct: 21, tax_label: 'BTW' },
	{ code: 'BE', name: 'Belgium', flag: 'BE', currency_code: 'EUR', currency_symbol: '€', phone_code: '+32', distance_unit: 'km', default_lat: 50.8503, default_lng: 4.3517, default_locale: 'en', timezone: 'Europe/Brussels', default_vat_pct: 21, tax_label: 'VAT' },
	{ code: 'CH', name: 'Switzerland', flag: 'CH', currency_code: 'CHF', currency_symbol: 'CHF', phone_code: '+41', distance_unit: 'km', default_lat: 47.3769, default_lng: 8.5417, default_locale: 'en', timezone: 'Europe/Zurich', default_vat_pct: 8.1, tax_label: 'VAT' },
	{ code: 'AT', name: 'Austria', flag: 'AT', currency_code: 'EUR', currency_symbol: '€', phone_code: '+43', distance_unit: 'km', default_lat: 48.2082, default_lng: 16.3738, default_locale: 'en', timezone: 'Europe/Vienna', default_vat_pct: 20, tax_label: 'VAT' },
	{ code: 'SE', name: 'Sweden', flag: 'SE', currency_code: 'SEK', currency_symbol: 'kr', phone_code: '+46', distance_unit: 'km', default_lat: 59.3293, default_lng: 18.0686, default_locale: 'en', timezone: 'Europe/Stockholm', default_vat_pct: 25, tax_label: 'Moms' },
	{ code: 'NO', name: 'Norway', flag: 'NO', currency_code: 'NOK', currency_symbol: 'kr', phone_code: '+47', distance_unit: 'km', default_lat: 59.9139, default_lng: 10.7522, default_locale: 'en', timezone: 'Europe/Oslo', default_vat_pct: 25, tax_label: 'MVA' },
	{ code: 'DK', name: 'Denmark', flag: 'DK', currency_code: 'DKK', currency_symbol: 'kr', phone_code: '+45', distance_unit: 'km', default_lat: 55.6761, default_lng: 12.5683, default_locale: 'en', timezone: 'Europe/Copenhagen', default_vat_pct: 25, tax_label: 'Moms' },
	{ code: 'FI', name: 'Finland', flag: 'FI', currency_code: 'EUR', currency_symbol: '€', phone_code: '+358', distance_unit: 'km', default_lat: 60.1699, default_lng: 24.9384, default_locale: 'en', timezone: 'Europe/Helsinki', default_vat_pct: 25.5, tax_label: 'ALV' },
	{ code: 'IE', name: 'Ireland', flag: 'IE', currency_code: 'EUR', currency_symbol: '€', phone_code: '+353', distance_unit: 'km', default_lat: 53.3498, default_lng: -6.2603, default_locale: 'en', timezone: 'Europe/Dublin', default_vat_pct: 23, tax_label: 'VAT' },
	{ code: 'PT', name: 'Portugal', flag: 'PT', currency_code: 'EUR', currency_symbol: '€', phone_code: '+351', distance_unit: 'km', default_lat: 38.7223, default_lng: -9.1393, default_locale: 'en', timezone: 'Europe/Lisbon', default_vat_pct: 23, tax_label: 'IVA' },
	{ code: 'PL', name: 'Poland', flag: 'PL', currency_code: 'PLN', currency_symbol: 'zł', phone_code: '+48', distance_unit: 'km', default_lat: 52.2297, default_lng: 21.0122, default_locale: 'en', timezone: 'Europe/Warsaw', default_vat_pct: 23, tax_label: 'VAT' },
	{ code: 'GR', name: 'Greece', flag: 'GR', currency_code: 'EUR', currency_symbol: '€', phone_code: '+30', distance_unit: 'km', default_lat: 37.9838, default_lng: 23.7275, default_locale: 'en', timezone: 'Europe/Athens', default_vat_pct: 24, tax_label: 'VAT' },
	{ code: 'CZ', name: 'Czechia', flag: 'CZ', currency_code: 'CZK', currency_symbol: 'Kč', phone_code: '+420', distance_unit: 'km', default_lat: 50.0755, default_lng: 14.4378, default_locale: 'en', timezone: 'Europe/Prague', default_vat_pct: 21, tax_label: 'DPH' },
	{ code: 'RO', name: 'Romania', flag: 'RO', currency_code: 'RON', currency_symbol: 'lei', phone_code: '+40', distance_unit: 'km', default_lat: 44.4268, default_lng: 26.1025, default_locale: 'en', timezone: 'Europe/Bucharest', default_vat_pct: 19, tax_label: 'TVA' },
	{ code: 'HU', name: 'Hungary', flag: 'HU', currency_code: 'HUF', currency_symbol: 'Ft', phone_code: '+36', distance_unit: 'km', default_lat: 47.4979, default_lng: 19.0402, default_locale: 'en', timezone: 'Europe/Budapest', default_vat_pct: 27, tax_label: 'ÁFA' },
	// Americas & Oceania
	{ code: 'CA', name: 'Canada', flag: 'CA', currency_code: 'CAD', currency_symbol: 'C$', phone_code: '+1', distance_unit: 'km', default_lat: 43.6532, default_lng: -79.3832, default_locale: 'en', timezone: 'America/Toronto', default_vat_pct: 5, tax_label: 'GST' },
	{ code: 'AU', name: 'Australia', flag: 'AU', currency_code: 'AUD', currency_symbol: 'A$', phone_code: '+61', distance_unit: 'km', default_lat: -33.8688, default_lng: 151.2093, default_locale: 'en', timezone: 'Australia/Sydney', default_vat_pct: 10, tax_label: 'GST' },
	{ code: 'NZ', name: 'New Zealand', flag: 'NZ', currency_code: 'NZD', currency_symbol: 'NZ$', phone_code: '+64', distance_unit: 'km', default_lat: -36.8485, default_lng: 174.7633, default_locale: 'en', timezone: 'Pacific/Auckland', default_vat_pct: 15, tax_label: 'GST' },
	{ code: 'MX', name: 'Mexico', flag: 'MX', currency_code: 'MXN', currency_symbol: '$', phone_code: '+52', distance_unit: 'km', default_lat: 19.4326, default_lng: -99.1332, default_locale: 'en', timezone: 'America/Mexico_City', default_vat_pct: 16, tax_label: 'IVA' },
	{ code: 'BR', name: 'Brazil', flag: 'BR', currency_code: 'BRL', currency_symbol: 'R$', phone_code: '+55', distance_unit: 'km', default_lat: -23.5505, default_lng: -46.6333, default_locale: 'en', timezone: 'America/Sao_Paulo', default_vat_pct: 17, tax_label: 'ICMS' },
	{ code: 'AR', name: 'Argentina', flag: 'AR', currency_code: 'ARS', currency_symbol: '$', phone_code: '+54', distance_unit: 'km', default_lat: -34.6037, default_lng: -58.3816, default_locale: 'en', timezone: 'America/Argentina/Buenos_Aires', default_vat_pct: 21, tax_label: 'IVA' },
	{ code: 'CL', name: 'Chile', flag: 'CL', currency_code: 'CLP', currency_symbol: '$', phone_code: '+56', distance_unit: 'km', default_lat: -33.4489, default_lng: -70.6693, default_locale: 'en', timezone: 'America/Santiago', default_vat_pct: 19, tax_label: 'IVA' },
	{ code: 'CO', name: 'Colombia', flag: 'CO', currency_code: 'COP', currency_symbol: '$', phone_code: '+57', distance_unit: 'km', default_lat: 4.711, default_lng: -74.0721, default_locale: 'en', timezone: 'America/Bogota', default_vat_pct: 19, tax_label: 'IVA' },
	// Africa
	{ code: 'NG', name: 'Nigeria', flag: 'NG', currency_code: 'NGN', currency_symbol: '₦', phone_code: '+234', distance_unit: 'km', default_lat: 6.5244, default_lng: 3.3792, default_locale: 'en', timezone: 'Africa/Lagos', default_vat_pct: 7.5, tax_label: 'VAT' },
	{ code: 'KE', name: 'Kenya', flag: 'KE', currency_code: 'KES', currency_symbol: 'KSh', phone_code: '+254', distance_unit: 'km', default_lat: -1.2921, default_lng: 36.8219, default_locale: 'en', timezone: 'Africa/Nairobi', default_vat_pct: 16, tax_label: 'VAT' },
	{ code: 'ZA', name: 'South Africa', flag: 'ZA', currency_code: 'ZAR', currency_symbol: 'R', phone_code: '+27', distance_unit: 'km', default_lat: -26.2041, default_lng: 28.0473, default_locale: 'en', timezone: 'Africa/Johannesburg', default_vat_pct: 15, tax_label: 'VAT' },
	{ code: 'GH', name: 'Ghana', flag: 'GH', currency_code: 'GHS', currency_symbol: '₵', phone_code: '+233', distance_unit: 'km', default_lat: 5.6037, default_lng: -0.187, default_locale: 'en', timezone: 'Africa/Accra', default_vat_pct: 15, tax_label: 'VAT' },
	{ code: 'MA', name: 'Morocco', flag: 'MA', currency_code: 'MAD', currency_symbol: 'د.م.', phone_code: '+212', distance_unit: 'km', default_lat: 33.5731, default_lng: -7.5898, default_locale: 'ar', timezone: 'Africa/Casablanca', default_vat_pct: 20, tax_label: 'TVA' },
	{ code: 'TZ', name: 'Tanzania', flag: 'TZ', currency_code: 'TZS', currency_symbol: 'TSh', phone_code: '+255', distance_unit: 'km', default_lat: -6.7924, default_lng: 39.2083, default_locale: 'en', timezone: 'Africa/Dar_es_Salaam', default_vat_pct: 18, tax_label: 'VAT' }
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
	'PHP', 'EGP', 'QAR', 'KWD', 'BHD', 'OMR', 'JOD', 'LBP', 'LKR', 'NPR', 'MMK', 'KHR',
	'LAK', 'MAD', 'TND', 'DZD', 'GHS', 'TZS', 'UGX', 'ETB', 'ARS', 'CLP', 'COP', 'PEN', 'UYU'
]);
