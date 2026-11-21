import { ApiError } from '$lib/api';
import { DispatchHttpError } from './http';
import { i18n } from '$lib/i18n/index.svelte.js';
import { localizeToastMessage } from '$lib/utils/toast-i18n';
import type { DhakaPreset, DispatchDriver } from './types';
import { DHAKA_PRESETS } from './types';
import { clock } from './clock.svelte';

// Entity lifecycle helpers live in entity.ts; re-exported so existing imports keep working.
export * from './entity';

export const BN_DIGITS = ['০', '১', '২', '৩', '৪', '৫', '৬', '৭', '৮', '৯'];

export function formatDigits(val: number | string): string {
	if (!i18n.isBangla) return String(val);
	return String(val).replace(/\d/g, (d) => BN_DIGITS[Number(d)] ?? d);
}
export const toBnDigits = formatDigits;

export function escapeHtml(str: unknown): string {
	return String(str ?? '')
		.replace(/&/g, '&amp;')
		.replace(/</g, '&lt;')
		.replace(/>/g, '&gt;')
		.replace(/"/g, '&quot;')
		.replace(/'/g, '&#39;');
}

/**
 * API messages are bilingual: "<English> | <বাংলা>". Return the half for the active locale.
 * Messages without a separator are translated via global i18n dictionary.
 */
export function localizedMessage(msg: string | null | undefined, _isBn?: boolean): string {
	const text = String(msg ?? '').trim();
	if (!text) return '';
	const res = localizeToastMessage(text);
	return typeof res === 'string' ? res : text;
}

export function extractErrorMessage(err: unknown, fallback: string): string {
	const isBn = i18n.isBangla;
	if (err instanceof DispatchHttpError && err.message) return localizedMessage(err.message, isBn);
	if (err instanceof ApiError && err.message && !err.message.includes('[object')) return localizedMessage(err.message, isBn);
	if (err instanceof Error && err.message && !err.message.includes('[object')) return localizedMessage(err.message, isBn);
	return fallback;
}

export function formatBDT(paisa?: number): string {
	if (i18n.isBangla) {
		return '৳' + Math.round(Number(paisa || 0) / 100).toLocaleString('bn-BD');
	}
	return '৳' + Math.round(Number(paisa || 0) / 100).toLocaleString('en-US');
}

export function formatBDTPlain(bdt?: number): string {
	if (i18n.isBangla) {
		return '৳' + Math.round(Number(bdt || 0)).toLocaleString('bn-BD');
	}
	return '৳' + Math.round(Number(bdt || 0)).toLocaleString('en-US');
}

export function driverWorkload(d: DispatchDriver): number {
	if (typeof d.active_total === 'number' && Number.isFinite(d.active_total)) {
		return d.active_total;
	}
	return Number(d.active_orders || 0) + Number(d.active_rides || 0) + Number(d.active_parcels || 0);
}

export function driverCapacityLabel(d: { active_total?: number; active_orders?: number; active_rides?: number; active_parcels?: number; max_capacity?: number; available_capacity?: number }): string {
	const load = typeof d.active_total === 'number' ? d.active_total : (Number(d.active_orders || 0) + Number(d.active_rides || 0) + Number(d.active_parcels || 0));
	const maxCap = d.max_capacity ?? 3;
	const avail = typeof d.available_capacity === 'number' ? d.available_capacity : Math.max(0, maxCap - load);
	if (avail <= 0) {
		return i18n.isBangla ? `ফুল (${formatDigits(load)}/${formatDigits(maxCap)})` : `Full (${load}/${maxCap})`;
	}
	if (load === 0) {
		return i18n.isBangla ? `ফাঁকা (০/${formatDigits(maxCap)})` : `Free (0/${maxCap})`;
	}
	return i18n.isBangla
		? `${formatDigits(load)}/${formatDigits(maxCap)} (${formatDigits(avail)}টি খালি)`
		: `${load}/${maxCap} (${avail} free)`;
}

export function driverOptionLabel(d: DispatchDriver): string {
	const statusBadge = d.status === 'online' 
		? (i18n.isBangla ? '● অনলাইন' : '● Online') 
		: d.status === 'busy' 
			? (i18n.isBangla ? '● ব্যস্ত' : '● Busy') 
			: (i18n.isBangla ? '○ অফলাইন' : '○ Offline');
	const plate = d.vehicle_number ? ' · ' + d.vehicle_number : '';
	const capStr = ' [' + (i18n.isBangla ? 'ক্যাপাসিটি: ' : 'Cap: ') + driverCapacityLabel(d) + ']';
	return statusBadge + ' | ' + d.full_name + ' (' + d.vehicle_type + plate + ')' + capStr + ' · ★' + Number(d.rating_avg || 5).toFixed(1);
}

export function timeAgo(iso?: string, referenceMs = clock.now): string {
	if (!iso) return '';
	const ts = Date.parse(iso);
	if (!Number.isFinite(ts)) return '';
	const diffSec = Math.max(0, Math.floor((referenceMs - ts) / 1000));
	if (diffSec < 60) return i18n.isBangla ? 'এইমাত্র' : 'Just now';
	const diffMin = Math.floor(diffSec / 60);
	if (diffMin < 60) return i18n.isBangla ? `${formatDigits(diffMin)} মি. আগে` : `${diffMin}m ago`;
	const diffHr = Math.floor(diffMin / 60);
	if (diffHr < 24) return i18n.isBangla ? `${formatDigits(diffHr)} ঘণ্টা আগে` : `${diffHr}h ago`;
	const diffDay = Math.floor(diffHr / 24);
	return i18n.isBangla ? `${formatDigits(diffDay)} দিন আগে` : `${diffDay}d ago`;
}
export const timeAgoBn = timeAgo;

export function isSlaDelayed(iso?: string, isUnassigned = false, referenceMs = clock.now): boolean {
	if (!isUnassigned || !iso) return false;
	const ts = Date.parse(iso);
	if (!Number.isFinite(ts)) return false;
	return referenceMs - ts > 15 * 60 * 1000;
}

export function toValidCoord(lat: unknown, lng: unknown): [number, number] | null {
	if (lat === null || lat === undefined || lng === null || lng === undefined) return null;
	const nLat = Number(lat);
	const nLng = Number(lng);
	if (!Number.isFinite(nLat) || !Number.isFinite(nLng)) return null;
	if (nLat === 0 && nLng === 0) return null;
	if (Math.abs(nLat) > 90 || Math.abs(nLng) > 180) return null;
	return [nLat, nLng];
}


export function matchDhakaPreset(input: string): DhakaPreset | null {
	const normalized = input.trim().toLowerCase();
	if (!normalized) return null;
	// Check specific aliases first (e.g., গুলশান ২ before গুলশান ১)
	for (const p of DHAKA_PRESETS) {
		if (normalized.includes(p.nameBn.toLowerCase()) || normalized.includes(p.nameEn.toLowerCase())) return p;
		for (const alias of p.aliases) {
			if (normalized.includes(alias.toLowerCase())) return p;
		}
	}
	return null;
}


export function driverStatusColor(status?: string): string {
	const st = (status || '').toLowerCase();
	return st === 'online' ? 'bg-emerald-500' : st === 'busy' ? 'bg-amber-500' : 'bg-slate-400';
}

export function locationAgeLabel(sec?: number | null): string {
	const isBn = i18n.isBangla;
	if (sec === null || sec === undefined || !Number.isFinite(sec)) return isBn ? 'লোকেশন নেই' : 'no location';
	if (sec < 60) return isBn ? 'এইমাত্র' : 'just now';
	const min = Math.floor(sec / 60);
	if (min < 60) return isBn ? `${formatDigits(min)} মি. আগে` : `${min}m ago`;
	const hr = Math.floor(min / 60);
	if (hr < 24) return isBn ? `${formatDigits(hr)} ঘণ্টা আগে` : `${hr}h ago`;
	return isBn ? `${formatDigits(Math.floor(hr / 24))} দিন আগে` : `${Math.floor(hr / 24)}d ago`;
}

export function formatWaiting(min: number): string {
	const isBn = i18n.isBangla;
	const text = min >= 60 ? `${Math.floor(min / 60)}h ${min % 60}m` : `${min} ${isBn ? 'মিনিট' : 'min'}`;
	return isBn
		? `${formatDigits(min >= 60 ? `${Math.floor(min / 60)} ঘণ্টা ${min % 60} মি.` : `${min} মিনিট`)} ধরে অপেক্ষায়`
		: `waiting ${text}`;
}

export function driverStatusLabel(status?: string): string {
	const st = (status || '').toLowerCase();
	if (st === 'online') return i18n.isBangla ? 'অনলাইন' : 'Online';
	if (st === 'busy') return i18n.isBangla ? 'ব্যস্ত' : 'Busy';
	return i18n.isBangla ? 'অফলাইন' : 'Offline';
}
