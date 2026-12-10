import { ApiError } from '$lib/api';
import { DispatchHttpError } from './http';
import { i18n, t} from '$lib/i18n/index.svelte.js';
import { localizeToastMessage } from '$lib/utils/toast-i18n';
import { country } from '$lib/stores/country.svelte';
import { formatCurrency } from '$lib/utils/formatters';
import type { DhakaPreset, DispatchDriver } from './types';
import { dhakaPresetsFromAreas } from './types';
import { AREA_PRESETS } from '$lib/data/service-areas.svelte';
import { RIDER_STATUS_META, resolveRiderLiveStatus, type RiderStatusInput } from '$lib/components/map/rider-status';
import { clock } from './clock.svelte';
import { dispatchAlerts } from './alerts.svelte';

// Entity lifecycle helpers live in entity.ts; re-exported so existing imports keep working.
export * from './entity';

export const BN_DIGITS = Array.from({ length: 10 }, (_, i) => String.fromCharCode(0x09e6 + i));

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
 * API messages are bilingual: "<English> | <Bangla>". Return the half for the active locale.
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

/** @deprecated name is legacy; actually formats minor units in the active country's own currency (never hardcoded BDT/৳). Prefer `formatCurrency` from `$lib/utils/formatters` directly. */
export function formatBDT(paisa?: number): string {
	return formatCurrency(Number(paisa || 0), country.current, { isMinorUnits: true });
}

/** Minor units in the money's own currency (no conversion). `currency`, when given, overrides the active country's. */
export function formatMoney(minor?: number, currency?: string): string {
	const activeCode = country.currencyCode.toUpperCase();
	const code = (currency || activeCode).toUpperCase();
	if (code === activeCode) return formatCurrency(Number(minor || 0), country.current, { isMinorUnits: true });
	const amount = Number(minor || 0) / 100;
	try {
		return new Intl.NumberFormat(i18n.isBangla ? 'bn-BD' : 'en-US', { style: 'currency', currency: code }).format(amount);
	} catch {
		return `${code} ${amount.toFixed(2)}`;
	}
}

/** @deprecated name is legacy; actually formats a major-unit amount in the active country's own currency. */
export function formatBDTPlain(bdt?: number): string {
	return formatCurrency(Number(bdt || 0), country.current);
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
		return `Full (${load}/${maxCap})`;
	}
	if (load === 0) {
		return `Free (0/${maxCap})`;
	}
	return `${load}/${maxCap} (${avail} free)`;
}

export function driverOptionLabel(d: DispatchDriver): string {
	const statusBadge = d.status === 'online' 
		? (t('online_42')) 
		: d.status === 'busy' 
			? (t('busy')) 
			: (t('offline_43'));
	const plate = d.vehicle_number ? ' · ' + d.vehicle_number : '';
	const capStr = ' [' + (t('cap_44')) + driverCapacityLabel(d) + ']';
	return statusBadge + ' | ' + d.full_name + ' (' + d.vehicle_type + plate + ')' + capStr + ' · ' + Number(d.rating_avg || 5).toFixed(1) + '/5';
}

export function timeAgo(iso?: string, referenceMs = clock.now): string {
	if (!iso) return '';
	const ts = Date.parse(iso);
	if (!Number.isFinite(ts)) return '';
	const diffSec = Math.max(0, Math.floor((referenceMs - ts) / 1000));
	if (diffSec < 60) return t('admin_courier_just_now');
	const diffMin = Math.floor(diffSec / 60);
	if (diffMin < 60) return `${diffMin}m ago`;
	const diffHr = Math.floor(diffMin / 60);
	if (diffHr < 24) return `${diffHr}h ago`;
	const diffDay = Math.floor(diffHr / 24);
	return `${diffDay}d ago`;
}
export const timeAgoBn = timeAgo;

export function isSlaDelayed(iso?: string, isUnassigned = false, referenceMs = clock.now): boolean {
	if (!isUnassigned || !iso) return false;
	const ts = Date.parse(iso);
	if (!Number.isFinite(ts)) return false;
	return referenceMs - ts > dispatchAlerts.thresholds.unassigned * 60 * 1000;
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
	// Check specific aliases first (e.g., Gulshan 2 before Gulshan 1)
	for (const p of dhakaPresetsFromAreas(AREA_PRESETS)) {
		if (normalized.includes(p.nameBn.toLowerCase()) || normalized.includes(p.nameEn.toLowerCase())) return p;
		for (const alias of p.aliases) {
			if (normalized.includes(alias.toLowerCase())) return p;
		}
	}
	return null;
}


export function driverStatusColor(statusOrDriver?: string | RiderStatusInput): string {
	if (statusOrDriver && typeof statusOrDriver === 'object') {
		return RIDER_STATUS_META[resolveRiderLiveStatus(statusOrDriver)].dotClass;
	}
	const st = (statusOrDriver || '').toLowerCase();
	if (st === 'busy') return RIDER_STATUS_META.engaged.dotClass;
	if (st === 'online') return RIDER_STATUS_META.free.dotClass;
	return RIDER_STATUS_META.offline.dotClass;
}

export function locationAgeLabel(sec?: number | null): string {
	const isBn = i18n.isBangla;
	if (sec === null || sec === undefined || !Number.isFinite(sec)) return t('no_location_45');
	if (sec < 60) return t('just_now');
	const min = Math.floor(sec / 60);
	if (min < 60) return `${min}m ago`;
	const hr = Math.floor(min / 60);
	if (hr < 24) return `${hr}h ago`;
	return `${Math.floor(hr / 24)}d ago`;
}

export function formatWaiting(min: number): string {
	const isBn = i18n.isBangla;
	const text = min >= 60 ? `${Math.floor(min / 60)}h ${min % 60}m` : `${min} ${t('min')}`;
	return `waiting ${text}`;
}

export function driverStatusLabel(status?: string): string {
	const st = (status || '').toLowerCase();
	if (st === 'online') return t('online');
	if (st === 'busy') return t('admin_call_busy');
	return t('offline');
}
