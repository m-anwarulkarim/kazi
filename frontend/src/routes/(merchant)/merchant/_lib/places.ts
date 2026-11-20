/**
 * Drop-off place search for the merchant book-rider page (same `/logistics/geocode` proxy the customer
 * ride page and the admin dispatch BookModal use) plus Bangladesh phone / coordinate validation.
 * Copied ideas, not imports, from `(admin)/admin/dispatch/_lib/booking.ts`.
 */
import { api } from '$lib/api';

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

/** 01XXXXXXXXX | 8801XXXXXXXXX | +8801XXXXXXXXX (operators 013-019) -> 01XXXXXXXXX, else null. */
export function normalizeBdPhone(raw: string): string | null {
	let s = toAsciiDigits(raw).replace(/[\s\-().]/g, '');
	if (s.startsWith('+')) s = s.slice(1);
	if (s.startsWith('8801')) s = s.slice(2);
	else if (s.startsWith('00880')) s = s.slice(4);
	return /^01[3-9]\d{8}$/.test(s) ? s : null;
}

/** Same bounding box the backend uses for `invalid_coordinates`. */
export function isInsideBangladesh(lat: number, lng: number): boolean {
	return Number.isFinite(lat) && Number.isFinite(lng) && lat >= 20.5 && lat <= 26.7 && lng >= 88.0 && lng <= 92.8;
}

interface Preset {
	en: string;
	bn: string;
	lat: number;
	lng: number;
	aliases: string[];
}

export const AREA_PRESETS: Preset[] = [
	{ en: 'Dhanmondi 27', bn: 'ধানমন্ডি ২৭', lat: 23.7512, lng: 90.3742, aliases: ['ধানমন্ডি', 'dhanmondi'] },
	{ en: 'Gulshan 1', bn: 'গুলশান ১', lat: 23.7808, lng: 90.4168, aliases: ['গুলশান', 'gulshan'] },
	{ en: 'Banani 11', bn: 'বনানী ১১', lat: 23.7937, lng: 90.4066, aliases: ['বনানী', 'banani'] },
	{ en: 'Mirpur 10', bn: 'মিরপুর ১০', lat: 23.8069, lng: 90.3687, aliases: ['মিরপুর', 'mirpur'] },
	{ en: 'Uttara Sector 7', bn: 'উত্তরা সেক্টর ৭', lat: 23.8682, lng: 90.4003, aliases: ['উত্তরা', 'uttara'] },
	{ en: 'Mohammadpur', bn: 'মোহাম্মদপুর', lat: 23.7662, lng: 90.3589, aliases: ['মোহাম্মদপুর', 'mohammadpur'] },
	{ en: 'Bashundhara R/A', bn: 'বসুন্ধরা R/A', lat: 23.8151, lng: 90.4255, aliases: ['বসুন্ধরা', 'bashundhara'] }
];

export function presetText(p: Preset, isBn: boolean): string {
	return `${isBn ? p.bn : p.en}, ${isBn ? 'ঢাকা' : 'Dhaka'}`;
}

function matchPresets(q: string, isBn: boolean): PlaceSuggestion[] {
	const n = q.trim().toLowerCase();
	if (!n) return [];
	return AREA_PRESETS.filter((p) => p.en.toLowerCase().includes(n) || p.bn.includes(n) || p.aliases.some((a) => a.toLowerCase().includes(n))).map(
		(p) => ({ display_name: presetText(p, isBn), lat: p.lat, lng: p.lng, preset: true })
	);
}

/** Presets first, then the geocoder (only results inside Bangladesh). Aborted searches throw AbortError. */
export async function searchPlaces(q: string, isBn: boolean, signal?: AbortSignal): Promise<PlaceSuggestion[]> {
	const text = q.trim();
	if (text.length < 2) return [];
	const presets = matchPresets(text, isBn);
	if (text.length < 3) return presets;
	try {
		const res = await api.get<PlaceSuggestion[]>(`/logistics/geocode?q=${encodeURIComponent(text)}`);
		if (signal?.aborted) throw new DOMException('aborted', 'AbortError');
		if (res.success && Array.isArray(res.data)) {
			const remote = res.data
				.filter((r) => r && isInsideBangladesh(Number(r.lat), Number(r.lng)))
				.map((r) => ({ display_name: String(r.display_name), lat: Number(r.lat), lng: Number(r.lng) }))
				.filter((r) => !presets.some((p) => Math.abs(p.lat - r.lat) < 0.005 && Math.abs(p.lng - r.lng) < 0.005));
			return [...presets, ...remote].slice(0, 8);
		}
	} catch (e) {
		if (e instanceof DOMException && e.name === 'AbortError') throw e;
	}
	return presets;
}
