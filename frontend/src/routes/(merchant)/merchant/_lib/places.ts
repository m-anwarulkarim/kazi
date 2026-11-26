/**
 * Drop-off place search for the merchant book-rider page (same `/logistics/geocode` proxy the customer
 * ride page and the admin dispatch BookModal use) plus Bangladesh phone / coordinate validation.
 * Copied ideas, not imports, from `(admin)/admin/dispatch/_lib/booking.ts`.
 */
import { api } from '$lib/api';
import { t } from '$lib/i18n/index.svelte.js';
import { isValidCoordinate as isValidCoordinateShared } from '$lib/utils/geo';

export interface PlaceSuggestion {
	display_name: string;
	lat: number;
	lng: number;
	preset?: boolean;
}

const BN_DIGITS: Record<string, string> = { '০': '0', '১': '1', '২': '2', '৩': '3', '৪': '4', '৫': '5', '৬': '6', '৭': '7', '৮': '8', '৯': '9' };

export function toAsciiDigits(s: string): string {
	return s.replace(/[০-৯]/g, (d) => BN_DIGITS[d] ?? d);
}

/**
 * 01XXXXXXXXX | 8801XXXXXXXXX | +8801XXXXXXXXX (operators 013-019) -> 01XXXXXXXXX.
 * Any other properly-formed international number (+<country code><7-14 digits>) is accepted
 * and returned E.164-style instead of being rejected — this app isn't Bangladesh-only.
 */
export function normalizeBdPhone(raw: string): string | null {
	let s = toAsciiDigits(raw).replace(/[\s\-().]/g, '');
	const hadPlus = s.startsWith('+');
	if (hadPlus) s = s.slice(1);
	if (s.startsWith('8801')) s = s.slice(2);
	else if (s.startsWith('00880')) s = s.slice(4);
	if (/^01[3-9]\d{8}$/.test(s)) return s;
	if (hadPlus && /^[1-9]\d{7,14}$/.test(s)) return `+${s}`;
	return null;
}

/** @deprecated kept for existing callers; delegates to the shared, country-agnostic validator. */
export function isInsideBangladesh(lat: number, lng: number): boolean {
	return isValidCoordinateShared(lat, lng);
}

export function isValidCoordinate(lat: number, lng: number): boolean {
	return isValidCoordinateShared(lat, lng);
}

interface Preset {
	en: string;
	bn: string;
	lat: number;
	lng: number;
	aliases: string[];
}

export const AREA_PRESETS: Preset[] = [
	{ en: 'Domar, Nilphamari', bn: 'ডোমার, নীলফামারী', lat: 26.1044, lng: 88.8354, aliases: ['domar', 'ডোমার', 'nilfamari', 'nilphamari', 'নীলফামারী'] },
	{ en: 'Saidpur, Nilphamari', bn: 'সৈয়দপুর, নীলফামারী', lat: 25.7787, lng: 88.8974, aliases: ['saidpur', 'সৈয়দপুর', 'সৈয়দপুর'] },
	{ en: 'Nilphamari Sadar', bn: 'নীলফামারী সদর', lat: 25.9318, lng: 88.8475, aliases: ['nilphamari', 'নীলফামারী', 'nilfamari'] },
	{ en: 'Rangpur City', bn: 'রংপুর শহর', lat: 25.7439, lng: 89.2752, aliases: ['rangpur', 'রংপুর'] },
	{ en: 'Dinajpur', bn: 'দিনাজপুর', lat: 25.6279, lng: 88.6332, aliases: ['dinajpur', 'দিনাজপুর'] },
	{ en: 'Dhanmondi 27, Dhaka', bn: 'ধানমন্ডি ২৭, ঢাকা', lat: 23.7512, lng: 90.3742, aliases: ['ধানমন্ডি', 'dhanmondi'] },
	{ en: 'Gulshan 1, Dhaka', bn: 'গুলশান ১, ঢাকা', lat: 23.7808, lng: 90.4168, aliases: ['গুলশান', 'gulshan'] },
	{ en: 'Banani 11, Dhaka', bn: 'বনানী ১১, ঢাকা', lat: 23.7937, lng: 90.4066, aliases: ['বনানী', 'banani'] },
	{ en: 'Mirpur 10, Dhaka', bn: 'মিরপুর ১০, ঢাকা', lat: 23.8069, lng: 90.3687, aliases: ['মিরপুর', 'mirpur'] },
	{ en: 'Uttara Sector 7, Dhaka', bn: 'উত্তরা সেক্টর ৭, ঢাকা', lat: 23.8682, lng: 90.4003, aliases: ['উত্তরা', 'uttara'] },
	{ en: 'Mohammadpur, Dhaka', bn: 'মোহাম্মদপুর, ঢাকা', lat: 23.7662, lng: 90.3589, aliases: ['মোহাম্মদপুর', 'mohammadpur'] },
	{ en: 'Bashundhara R/A, Dhaka', bn: 'বসুন্ধরা R/A, ঢাকা', lat: 23.8151, lng: 90.4255, aliases: ['বসুন্ধরা', 'bashundhara'] },
	{ en: 'London, United Kingdom', bn: 'লন্ডন, যুক্তরাজ্য', lat: 51.5074, lng: -0.1278, aliases: ['london', 'uk', 'gb', 'লন্ডন'] },
	{ en: 'Manchester, United Kingdom', bn: 'ম্যানচেস্টার, যুক্তরাজ্য', lat: 53.4808, lng: -2.2426, aliases: ['manchester', 'uk', 'gb', 'ম্যানচেস্টার'] },
	{ en: 'Birmingham, United Kingdom', bn: 'বার্মিংহাম, যুক্তরাজ্য', lat: 52.4862, lng: -1.8904, aliases: ['birmingham', 'uk', 'gb'] },
	{ en: 'New York, NY, USA', bn: 'নিউ ইয়র্ক, যুক্তরাষ্ট্র', lat: 40.7128, lng: -74.006, aliases: ['new york', 'nyc', 'ny', 'manhattan', 'brooklyn', 'us', 'usa', 'নিউ ইয়র্ক'] },
	{ en: 'San Francisco, CA, USA', bn: 'সান ফ্রান্সিসকো, যুক্তরাষ্ট্র', lat: 37.7749, lng: -122.4194, aliases: ['san francisco', 'sf', 'ca', 'california', 'us', 'usa'] },
	{ en: 'Chicago, IL, USA', bn: 'শিকাগো, যুক্তরাষ্ট্র', lat: 41.8781, lng: -87.6298, aliases: ['chicago', 'il', 'illinois', 'us', 'usa'] },
	{ en: 'Houston, TX, USA', bn: 'হিউস্টন, যুক্তরাষ্ট্র', lat: 29.7604, lng: -95.3698, aliases: ['houston', 'tx', 'texas', 'us', 'usa'] },
	{ en: 'Dubai, UAE', bn: 'দুবাই, সংযুক্ত আরব আমিরাত', lat: 25.2048, lng: 55.2708, aliases: ['dubai', 'দুবাই'] }
];

export function presetText(p: Preset, isBn: boolean): string {
	return isBn ? p.bn : p.en;
}

export function matchPresets(q: string, isBn: boolean): PlaceSuggestion[] {
	let n = q.trim().toLowerCase();
	n = n.replace(/nilfamari/g, 'nilphamari').replace(/bogra/g, 'bogura');
	if (!n) return [];
	const cleanTokens = n.replace(/[\s,]+/g, ' ').split(' ').filter((t) => t.length > 1);

	return AREA_PRESETS.filter((p) => {
		const enLower = p.en.toLowerCase();
		const bnLower = p.bn.toLowerCase();
		if (enLower.includes(n) || bnLower.includes(n)) return true;
		if (p.aliases.some((a) => a.toLowerCase().includes(n) || n.includes(a.toLowerCase()))) return true;
		// Check token overlaps
		return cleanTokens.some((t) => enLower.includes(t) || bnLower.includes(t) || p.aliases.some((a) => a.toLowerCase().includes(t)));
	}).map((p) => ({ display_name: isBn ? p.bn : p.en, lat: p.lat, lng: p.lng, preset: true }));
}

/** Presets first, then the geocoder. Aborted searches throw AbortError. */
export async function searchPlaces(q: string, isBn: boolean, signal?: AbortSignal): Promise<PlaceSuggestion[]> {
	let text = q.trim();
	if (text.length < 2) return [];
	// Normalize common variants
	const normalized = text.toLowerCase().replace(/nilfamari/g, 'nilphamari').replace(/bogra/g, 'bogura');
	const presets = matchPresets(text, isBn);
	if (text.length < 2 && presets.length > 0) return presets;

	try {
		const res = await api.get<PlaceSuggestion[]>(`/logistics/geocode?q=${encodeURIComponent(normalized)}`);
		if (signal?.aborted) throw new DOMException('aborted', 'AbortError');
		if (res.success && Array.isArray(res.data) && res.data.length > 0) {
			const remote = res.data
				.filter((r) => r && isInsideBangladesh(Number(r.lat), Number(r.lng)))
				.map((r) => ({ display_name: String(r.display_name), lat: Number(r.lat), lng: Number(r.lng) }))
				.filter((r) => !presets.some((p) => Math.abs(p.lat - r.lat) < 0.005 && Math.abs(p.lng - r.lng) < 0.005));
			return [...presets, ...remote].slice(0, 10);
		}
	} catch (e) {
		if (e instanceof DOMException && e.name === 'AbortError') throw e;
	}
	return presets;
}
