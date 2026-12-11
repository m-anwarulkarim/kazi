/**
 * Shared types, status metadata, and formatting helpers for the unified
 * Admin Bookings & Orders operations console (/admin/bookings).
 */

import { i18n, formatNumber, formatPrice, t } from '$lib/i18n/index.svelte.js';

export type Kind = 'food' | 'ride' | 'parcel' | 'service';
export type KindFilter = 'all' | Kind;

/** Unified booking record returned by GET /admin/bookings across all verticals. */
export interface Booking {
	kind: Kind;
	id: string;
	ref: string;
	/** Raw per-vertical status stored in the underlying database table. */
	status: string;
	/** Normalized cross-vertical status vocabulary. */
	unified_status: string;
	/** Total amount in paisa (1 BDT = 100 paisa). */
	amount: number;
	payment_method?: string;
	payment_status?: string;
	pickup: string;
	dropoff: string;
	order_type: string;
	provider_name?: string;
	requires_rider: boolean;
	awaiting_rider: boolean;
	created_at: string;
	customer_name: string;
	customer_phone: string;
	driver_id: string | null;
	driver_name: string;
	driver_phone: string;
	archived?: boolean;
}

/** Paginated response payload for the unified bookings feed. */
export interface BookingsResponse {
	items: Booking[];
	total: number;
	limit: number;
	offset: number;
	/** 30-day and today headline counters (filter-independent). */
	counts: {
		food: number;
		ride: number;
		parcel: number;
		service?: number;
		unassigned: number;
		today_total?: number;
		today_revenue?: number;
	};
	/** Per-vertical counters under the currently active filters. */
	kind_counts: { food: number; ride: number; parcel: number; service?: number };
}

/** Supported SuperApp service vertical slugs and localized labels. */
export const SERVICE_VERTICALS: { v: string; bn: string; en: string }[] = [
	{ v: 'home', bn: '', en: 'Home' },
	{ v: 'beauty', bn: '', en: 'Beauty' },
	{ v: 'laundry', bn: '', en: 'Laundry' },
	{ v: 'telehealth', bn: '', en: 'Telehealth' },
	{ v: 'travel', bn: '', en: 'Travel' },
	{ v: 'transport', bn: '', en: 'Transport' },
	{ v: 'events', bn: '', en: 'Events' },
	{ v: 'charity', bn: '', en: 'Charity' }
];

/** Tailwind badge classes keyed by booking kind. */
export const kindBadgeClass: Record<string, string> = {
	food: 'bg-amber-500/10 text-amber-700 dark:text-amber-400 border border-amber-500/20',
	ride: 'bg-blue-500/10 text-blue-700 dark:text-blue-400 border border-blue-500/20',
	parcel: 'bg-purple-500/10 text-purple-700 dark:text-purple-400 border border-purple-500/20',
	service: 'bg-teal-500/10 text-teal-700 dark:text-teal-400 border border-teal-500/20'
};

/** Display labels and badge classes for each unified booking status. */
export const STATUS_META: Record<string, { bn: string; en: string; cls: string }> = {
	placed: {
		bn: '',
		en: 'Placed',
		cls: 'bg-slate-500/10 text-slate-700 dark:text-slate-300 border-slate-500/20'
	},
	confirmed: {
		bn: '',
		en: 'Confirmed',
		cls: 'bg-indigo-500/10 text-indigo-700 dark:text-indigo-400 border-indigo-500/20'
	},
	preparing: {
		bn: '',
		en: 'Preparing',
		cls: 'bg-amber-500/10 text-amber-700 dark:text-amber-400 border-amber-500/20'
	},
	ready: {
		bn: '',
		en: 'Ready',
		cls: 'bg-violet-500/10 text-violet-700 dark:text-violet-400 border-violet-500/20'
	},
	assigned: {
		bn: '',
		en: 'Rider Assigned',
		cls: 'bg-cyan-500/10 text-cyan-700 dark:text-cyan-400 border-cyan-500/20'
	},
	picked_up: {
		bn: '',
		en: 'Picked Up',
		cls: 'bg-sky-500/10 text-sky-700 dark:text-sky-400 border-sky-500/20'
	},
	in_transit: {
		bn: '',
		en: 'In Transit',
		cls: 'bg-blue-500/10 text-blue-700 dark:text-blue-400 border-blue-500/20'
	},
	delivered: {
		bn: '',
		en: 'Delivered',
		cls: 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border-emerald-500/20'
	},
	cancelled: {
		bn: '',
		en: 'Cancelled',
		cls: 'bg-rose-500/10 text-rose-700 dark:text-rose-400 border-rose-500/20'
	},
	refunded: {
		bn: '',
		en: 'Refunded',
		cls: 'bg-orange-500/10 text-orange-700 dark:text-orange-400 border-orange-500/20'
	}
};

/** Finalized statuses where bookings are no longer active in dispatch. */
export const TERMINAL = ['delivered', 'cancelled', 'refunded'];

/** Returns a localized display label for a service vertical slug. */
export function verticalLabel(slug: string | undefined, isBn: boolean): string {
	const found = SERVICE_VERTICALS.find((x) => x.v === (slug || '').toLowerCase());
	if (!found) return t('service');
	return isBn ? found.bn : found.en;
}

/** Returns a localized display label for a booking kind and optional sub-vertical. */
export function kindLabel(k: string, isBn: boolean, orderType?: string): string {
	if (k === 'food') return t('foodmart');
	if (k === 'ride') return t('ride');
	if (k === 'parcel') return t('parcel');
	if (k === 'service') return orderType ? verticalLabel(orderType, isBn) : t('ui_services_2');
	return t('parcel');
}

/** Resolves the status badge text and color classes for a booking. */
export function statusBadgeProps(b: Pick<Booking, 'unified_status' | 'status'>, isBn: boolean) {
	const meta = STATUS_META[b.unified_status];
	if (meta) return { label: (isBn && meta.bn) ? meta.bn : meta.en, class: meta.cls };
	return {
		label: b.status || b.unified_status || '—',
		class: 'bg-slate-500/10 text-slate-700 dark:text-slate-300 border-slate-500/20'
	};
}

/** Formats raw waiting minutes into concise human-readable duration ("42m wait", "3h 15m wait", "9d 21h wait"). */
export function formatWaitDuration(minutes: number): string {
	const m = Math.max(0, Math.floor(minutes || 0));
	if (m < 60) return `${m}m wait`;
	if (m < 1440) {
		const h = Math.floor(m / 60);
		const rem = m % 60;
		return rem > 0 ? `${h}h ${rem}m wait` : `${h}h wait`;
	}
	const d = Math.floor(m / 1440);
	const h = Math.floor((m % 1440) / 60);
	return h > 0 ? `${d}d ${h}h wait` : `${d}d wait`;
}

/** Determines what placeholder state to render in the Rider column when unassigned. */
export function riderState(b: Booking): 'awaiting' | 'not_needed' | 'merchant' | 'none' {
	if (b.awaiting_rider) return 'awaiting';
	if (TERMINAL.includes(b.unified_status)) return 'none';
	if (!b.requires_rider) return 'not_needed';
	if (b.kind === 'food' && b.unified_status === 'placed') return 'merchant';
	return 'none';
}

/** Builds the canonical admin detail URL for any booking kind. */
export function detailHref(b: Pick<Booking, 'kind' | 'id' | 'ref'>): string {
	return b.kind === 'food'
		? `/admin/orders/${b.id}`
		: b.kind === 'service'
			? `/admin/verticals?tab=bookings&q=${encodeURIComponent(b.ref || '')}`
			: `/admin/bookings/${b.kind}/${b.id}`;
}

/** Formats an amount in paisa into localized currency units. */
export function taka(paisa: number): string {
	const v = (paisa || 0) / 100;
	return formatPrice(Number.isInteger(v) ? v : v.toFixed(2));
}

/** Formats an ISO timestamp with full date and 12-hour time in the active locale. */
export function formatBookingDate(iso?: string): string {
	if (!iso) return '—';
	const d = new Date(iso);
	if (isNaN(d.getTime())) return '—';
	return d.toLocaleString(i18n.intlLocale, {
		timeZone: i18n.timezone,
		day: '2-digit',
		month: 'short',
		year: 'numeric',
		hour: '2-digit',
		minute: '2-digit',
		hour12: true
	});
}

/** Formats an ISO timestamp without the year for compact table cells. */
export function formatBookingDateCompact(iso?: string): string {
	if (!iso) return '—';
	const d = new Date(iso);
	if (isNaN(d.getTime())) return '—';
	return d.toLocaleString(i18n.intlLocale, {
		timeZone: i18n.timezone,
		day: '2-digit',
		month: 'short',
		hour: '2-digit',
		minute: '2-digit',
		hour12: true
	});
}

/** Returns a concise relative elapsed time string (e.g. "5m ago"). */
export function timeAgo(iso: string | undefined, isBn: boolean): string {
	if (!iso) return '';
	const ts = Date.parse(iso);
	if (!Number.isFinite(ts)) return '';
	const diffSec = Math.max(0, Math.floor((Date.now() - ts) / 1000));
	if (diffSec < 60) return t('admin_courier_just_now');
	const diffMin = Math.floor(diffSec / 60);
	if (diffMin < 60) return t('ui_m_ago_2', { p0: diffMin });
	const diffHr = Math.floor(diffMin / 60);
	if (diffHr < 24) return t('ui_h_ago_2', { p0: diffHr });
	const diffDay = Math.floor(diffHr / 24);
	return t('ui_d_ago', { p0: diffDay });
}
