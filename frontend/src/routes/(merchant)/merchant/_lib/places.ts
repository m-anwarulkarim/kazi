/**
 * Drop-off place search for the merchant book-rider page (same `/logistics/geocode` proxy the customer
 * ride page and the admin dispatch BookModal use) plus Bangladesh phone / coordinate validation.
 * Copied ideas, not imports, from `(admin)/admin/dispatch/_lib/booking.ts`.
 */
import { api } from '$lib/api';
import { t } from '$lib/i18n/index.svelte.js';
import { isValidCoordinate as isValidCoordinateShared } from '$lib/utils/geo';
import { AREA_PRESETS, loadAreaPresets, type AreaPreset } from '$lib/data/service-areas.svelte';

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

// Real, admin-managed presets (active cities & zones) — see $lib/data/service-areas.svelte.ts.
export { AREA_PRESETS };
type Preset = AreaPreset;

export function presetText(p: Preset, isBn: boolean): string {
	return isBn ? p.bn : p.en;
}

export function matchPresets(q: string, isBn: boolean): PlaceSuggestion[] {
	void loadAreaPresets();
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
