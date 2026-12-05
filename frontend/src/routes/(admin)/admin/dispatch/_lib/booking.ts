import { t } from '$lib/i18n/index.svelte.js';
import { isValidCoordinate } from '$lib/utils/geo';
// Booking helpers for the admin Dispatch Center manual-booking dialog (Stream F2).
// Self-contained on purpose: only imports stable helpers + the shared API base URL.
import { dispatchApi, DispatchHttpError } from './http';
import { dhakaPresetsFromAreas } from './types';
import { AREA_PRESETS, loadAreaPresets } from '$lib/data/service-areas.svelte';
import type { DhakaPreset } from './types';

/* ------------------------------------------------------------------ */
/* Types                                                               */
/* ------------------------------------------------------------------ */

export type BookKind = 'ride' | 'parcel';

/** Driver row as returned by GET /admin/dispatch/drivers (and, loosely, the overview). */
export interface BookingDriver {
	id: string;
	full_name: string;
	phone?: string;
	status: string;
	vehicle_type?: string;
	vehicle_number?: string;
	rating_avg?: number;
	active_total?: number;
	distance_km?: number | null;
	location_age_sec?: number | null;
	assignable?: boolean;
	unassignable_reason?: string | null;
}

export interface Place {
	text: string;
	lat: number | null;
	lng: number | null;
}

export interface EstimateBreakdown {
	base_paisa: number;
	distance_paisa: number;
	time_paisa: number;
	weight_paisa: number;
	fragile_paisa: number;
	min_fare_applied: boolean;
}

export interface Estimate {
	distance_km: number;
	duration_min: number;
	fare_paisa: number;
	fare_bdt: number;
	breakdown?: Partial<EstimateBreakdown>;
}

export interface LocationSuggestion {
	display_name: string;
	lat: number;
	lng: number;
	preset?: boolean;
}

export interface BookingCode {
	key: 'start_pin' | 'pickup_pin' | 'delivery_otp';
	labelEn: string;
	labelBn: string;
	value: string;
}

export interface BookingSuccess {
	kind: BookKind;
	ref: string;
	customerName: string;
	customerPhone: string;
	registered: boolean | null;
	fareBdt: number | null;
	pickup: string;
	dropoff: string;
	driverName: string;
	codes: BookingCode[];
}

export interface ApiFailure {
	status: number;
	code: string;
	message: string;
	extra: Record<string, unknown>;
}

export interface ApiResult<T> {
	ok: boolean;
	status: number;
	data?: T;
	failure?: ApiFailure;
}

/* ------------------------------------------------------------------ */
/* Text / number helpers                                               */
/* ------------------------------------------------------------------ */

const BN_TO_ASCII: Record<string, string> = {
	'০': '0', '১': '1', '২': '2', '৩': '3', '৪': '4', '৫': '5', '৬': '6', '৭': '7', '৮': '8', '৯': '9'
};

export function toAsciiDigits(s: string): string {
	return s.replace(/[০-৯]/g, (d) => BN_TO_ASCII[d] ?? d);
}

/** "English | বাংলা" -> the half for the active locale. */
export function localizeMessage(msg: unknown, isBn: boolean): string {
	const s = typeof msg === 'string' ? msg : '';
	const idx = s.indexOf(' | ');
	if (idx < 0) return s;
	return isBn ? s.slice(idx + 3).trim() : s.slice(0, idx).trim();
}

/**
 * Bangladesh mobile: 01XXXXXXXXX | 8801XXXXXXXXX | +8801XXXXXXXXX (operator 013-019) -> 01XXXXXXXXX.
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
	return isValidCoordinate(lat, lng);
}

export function emptyPlace(): Place {
	return { text: '', lat: null, lng: null };
}

export function placeFromPreset(p: DhakaPreset, isBn: boolean): Place {
	return { text: isBn ? p.addressBn : p.addressEn, lat: p.lat, lng: p.lng };
}

export function placeHasCoords(p: Place): boolean {
	return p.lat !== null && p.lng !== null && isInsideBangladesh(p.lat, p.lng);
}

export function formatAge(sec: number | null | undefined, isBn: boolean): string {
	if (sec === null || sec === undefined || !Number.isFinite(sec)) return t('unknown');
	const toBn = (n: number) => (isBn ? String(n).replace(/\d/g, (d) => '০১২৩৪৫৬৭৮৯'[Number(d)]) : String(n));
	if (sec < 60) return t('just_now');
	const m = Math.floor(sec / 60);
	if (m < 60) return isBn ? `${toBn(m)} মি. আগে` : `${m} min ago`;
	const h = Math.floor(m / 60);
	if (h < 24) return isBn ? `${toBn(h)} ঘণ্টা আগে` : `${h} h ago`;
	const d = Math.floor(h / 24);
	return isBn ? `${toBn(d)} দিন আগে` : `${d} d ago`;
}

/* ------------------------------------------------------------------ */
/* HTTP — delegates to the shared dispatch client (./http) so token     */
/* refresh and error codes behave exactly like the rest of the page.    */
/* ------------------------------------------------------------------ */

async function rawRequest<T>(method: string, endpoint: string, body: unknown, signal?: AbortSignal): Promise<ApiResult<T>> {
	try {
		const res =
			method === 'GET'
				? await dispatchApi.get<T>(endpoint, signal)
				: await dispatchApi.post<T>(endpoint, body, signal);
		return { ok: true, status: 200, data: (res.data ?? res) as T };
	} catch (err) {
		if (err instanceof DispatchHttpError) {
			if (err.aborted) {
				const abort = new Error('aborted');
				abort.name = 'AbortError';
				throw abort;
			}
			if (err.code === 'network') {
				return { ok: false, status: 0, failure: { status: 0, code: 'network', message: '', extra: {} } };
			}
			return {
				ok: false,
				status: err.status,
				failure: { status: err.status, code: err.code ?? '', message: err.message, extra: err.details }
			};
		}
		throw err;
	}
}

export const dispatchGet = <T>(endpoint: string, signal?: AbortSignal) => rawRequest<T>('GET', endpoint, undefined, signal);
export const dispatchPost = <T>(endpoint: string, body: unknown, signal?: AbortSignal) => rawRequest<T>('POST', endpoint, body, signal);

/* ------------------------------------------------------------------ */
/* Geocoding (same proxy as the customer ride page) + presets          */
/* ------------------------------------------------------------------ */

export function matchPresets(q: string, isBn: boolean): LocationSuggestion[] {
	const n = q.trim().toLowerCase();
	if (n.length < 1) return [];
	void loadAreaPresets();
	return dhakaPresetsFromAreas(AREA_PRESETS).filter(
		(p) => p.nameEn.toLowerCase().includes(n) || p.nameBn.toLowerCase().includes(n) || p.aliases.some((a) => a.toLowerCase().includes(n))
	).map((p) => ({ display_name: isBn ? p.addressBn : p.addressEn, lat: p.lat, lng: p.lng, preset: true }));
}

export async function searchPlaces(q: string, isBn: boolean, signal?: AbortSignal): Promise<LocationSuggestion[]> {
	const trimmed = q.trim();
	if (trimmed.length < 2) return [];
	const presets = matchPresets(trimmed, isBn);
	if (trimmed.length < 3) return presets;
	try {
		const res = await dispatchGet<LocationSuggestion[]>(`/logistics/geocode?q=${encodeURIComponent(trimmed)}`, signal);
		if (res.ok && Array.isArray(res.data)) {
			const remote = res.data
				.filter((r) => r && isInsideBangladesh(Number(r.lat), Number(r.lng)))
				.map((r) => ({ display_name: String(r.display_name), lat: Number(r.lat), lng: Number(r.lng) }))
				.filter((r) => !presets.some((p) => Math.abs(p.lat - r.lat) < 0.005 && Math.abs(p.lng - r.lng) < 0.005));
			return [...presets, ...remote].slice(0, 8);
		}
	} catch (e) {
		if ((e as { name?: string })?.name === 'AbortError') throw e;
	}
	return presets;
}

/* ------------------------------------------------------------------ */
/* Remembered preferences (sessionStorage, never throws)               */
/* ------------------------------------------------------------------ */

const PREF_KEY = 'dispatch.book.prefs.v1';

export interface BookPrefs {
	vehicle?: string;
	payment?: string;
}

export function loadPrefs(): BookPrefs {
	try {
		const raw = sessionStorage.getItem(PREF_KEY);
		return raw ? (JSON.parse(raw) as BookPrefs) : {};
	} catch {
		return {};
	}
}

export function savePrefs(p: BookPrefs) {
	try {
		sessionStorage.setItem(PREF_KEY, JSON.stringify({ ...loadPrefs(), ...p }));
	} catch {
		/* ignore */
	}
}

/* ------------------------------------------------------------------ */
/* Customer message                                                    */
/* ------------------------------------------------------------------ */

export function buildCustomerMessage(s: BookingSuccess, isBn: boolean): string {
	const fare = s.fareBdt !== null ? `৳${Math.round(s.fareBdt)}` : '';
	const lines: string[] = [];
	if (isBn) {
		lines.push(`আপনার ${s.kind === 'ride' ? 'রাইড' : 'পার্সেল'} বুক হয়েছে।`);
		if (s.ref) lines.push(`রেফারেন্স: ${s.ref}`);
		if (s.pickup) lines.push(`পিকআপ: ${s.pickup}`);
		if (s.dropoff) lines.push(`গন্তব্য: ${s.dropoff}`);
		if (fare) lines.push(`ভাড়া: ${fare}`);
		for (const c of s.codes) lines.push(`${c.labelBn}: ${c.value}`);
		if (s.codes.length) lines.push('এই কোড রাইডার ছাড়া কাউকে দেবেন না।');
		lines.push('ধন্যবাদ, KAZI');
	} else {
		lines.push(`Your ${s.kind === 'ride' ? 'ride' : 'parcel'} is booked.`);
		if (s.ref) lines.push(`Ref: ${s.ref}`);
		if (s.pickup) lines.push(`Pickup: ${s.pickup}`);
		if (s.dropoff) lines.push(`Drop-off: ${s.dropoff}`);
		if (fare) lines.push(`Fare: ${fare}`);
		for (const c of s.codes) lines.push(`${c.labelEn}: ${c.value}`);
		if (s.codes.length) lines.push('Share these codes only with your rider.');
		lines.push('Thank you, KAZI');
	}
	return lines.join('\n');
}

/** Build the success summary from a book-ride / book-parcel response. */
export function buildSuccess(
	kind: BookKind,
	data: any,
	ctx: { customerName: string; customerPhone: string; fareBdt: number | null; pickup: string; dropoff: string; driverName: string }
): BookingSuccess {
	const codes: BookingCode[] = [];
	const add = (key: BookingCode['key'], labelEn: string, labelBn: string, v: unknown) => {
		if (v !== undefined && v !== null && String(v) !== '') codes.push({ key, labelEn, labelBn, value: String(v) });
	};
	if (kind === 'ride') {
		add('start_pin', 'Start PIN', 'স্টার্ট পিন', data?.start_pin);
	} else {
		add('pickup_pin', 'Pickup PIN', 'পিকআপ পিন', data?.pickup_pin);
		add('delivery_otp', 'Delivery OTP', 'ডেলিভারি ওটিপি', data?.delivery_otp);
	}
	const fareFromApi = Number(data?.fare_bdt);
	const customer = data?.customer ?? {};
	return {
		kind,
		ref: String(kind === 'parcel' ? (data?.tracking_code ?? data?.id ?? '') : (data?.id ? `RID-${String(data.id).slice(0, 8).toUpperCase()}` : '')),
		customerName: String(customer.name || ctx.customerName || ''),
		customerPhone: String(customer.phone || ctx.customerPhone || ''),
		registered: typeof customer.registered === 'boolean' ? customer.registered : null,
		fareBdt: Number.isFinite(fareFromApi) && fareFromApi > 0 ? fareFromApi : ctx.fareBdt,
		pickup: ctx.pickup,
		dropoff: ctx.dropoff,
		driverName: ctx.driverName,
		codes
	};
}

/* ------------------------------------------------------------------ */
/* Dialog focus trap / scroll lock action                              */
/* ------------------------------------------------------------------ */

let scrollLocks = 0;
let prevOverflow = '';

function lockScroll() {
	if (typeof document === 'undefined') return;
	if (scrollLocks++ === 0) {
		prevOverflow = document.body.style.overflow;
		document.body.style.overflow = 'hidden';
	}
}
function unlockScroll() {
	if (typeof document === 'undefined') return;
	if (scrollLocks > 0 && --scrollLocks === 0) document.body.style.overflow = prevOverflow;
}

const FOCUSABLE =
	'a[href],button:not([disabled]),input:not([disabled]):not([type="hidden"]),select:not([disabled]),textarea:not([disabled]),[tabindex]:not([tabindex="-1"])';

export interface TrapOptions {
	onEscape?: () => void;
}

/** Svelte action: focus trap + Esc + scroll lock + focus restore. */
export function dialogTrap(node: HTMLElement, opts: TrapOptions = {}) {
	let options = opts;
	const previous = typeof document !== 'undefined' ? (document.activeElement as HTMLElement | null) : null;
	lockScroll();

	const focusables = () =>
		Array.from(node.querySelectorAll<HTMLElement>(FOCUSABLE)).filter((el) => el.offsetParent !== null || el === document.activeElement);

	queueMicrotask(() => {
		const first = node.querySelector<HTMLElement>('[data-autofocus]') ?? focusables()[0] ?? node;
		first.focus();
	});

	function onKey(e: KeyboardEvent) {
		if (e.key === 'Escape') {
			e.stopPropagation();
			options.onEscape?.();
			return;
		}
		if (e.key !== 'Tab') return;
		const items = focusables();
		if (items.length === 0) {
			e.preventDefault();
			node.focus();
			return;
		}
		const first = items[0];
		const last = items[items.length - 1];
		const active = document.activeElement;
		if (e.shiftKey && (active === first || !node.contains(active))) {
			e.preventDefault();
			last.focus();
		} else if (!e.shiftKey && (active === last || !node.contains(active))) {
			e.preventDefault();
			first.focus();
		}
	}
	node.addEventListener('keydown', onKey);

	return {
		update(next: TrapOptions) {
			options = next;
		},
		destroy() {
			node.removeEventListener('keydown', onKey);
			unlockScroll();
			if (previous && document.contains(previous)) previous.focus();
		}
	};
}

/** Locale-aware rider status label (kept local so this stream does not depend on helper churn). */
export function driverStatusText(status: string | undefined | null, isBn: boolean): string {
	const s = (status || '').toLowerCase();
	if (s === 'online') return t('online');
	if (s === 'busy') return t('admin_call_busy');
	return t('offline');
}
