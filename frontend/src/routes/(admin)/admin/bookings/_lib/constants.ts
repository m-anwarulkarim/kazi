/**
 * Shared types, status metadata, and formatting helpers for the unified
 * Admin Orders & Bookings Hub (/admin/bookings).
 */

import { i18n, formatPrice, t } from '$lib/i18n/index.svelte.js';

export type Kind = 'food' | 'group' | 'sourcing' | 'ride' | 'parcel' | 'service';
export type KindFilter =
	| 'all'
	| 'order'
	| 'food'
	| 'grocery_mart'
	| 'pharmacy'
	| 'retail'
	| 'group'
	| 'sourcing'
	| 'ride'
	| 'parcel'
	| 'service';

/** Vertical sub-pills for Store Orders. */
export const ORDER_VERTICALS: { v: string; label: string }[] = [
	{ v: 'food', label: 'Food & Dining' },
	{ v: 'grocery_mart', label: 'Grocery & Mart' },
	{ v: 'pharmacy', label: 'Pharmacy' },
	{ v: 'retail', label: 'Retail & Shopping' }
];

/** Unified record returned by GET /admin/bookings across all verticals. */
export interface Booking {
	kind: Kind;
	id: string;
	ref: string;
	/** Raw per-vertical status stored in the underlying database table. */
	status: string;
	/** Normalized cross-vertical status vocabulary. */
	unified_status: string;
	/** Total amount in minor units (paisa / pence / cents). */
	amount: number;
	/** ISO-4217 currency code (BDT, GBP, USD, AED, SAR, EUR). */
	currency?: string;
	payment_method?: string;
	payment_status?: string;
	pickup: string;
	dropoff: string;
	order_type: string;
	provider_name?: string;
	requires_rider: boolean;
	awaiting_rider: boolean;
	created_at: string;
	customer_id?: string | null;
	customer_name: string;
	customer_phone: string;
	driver_id: string | null;
	driver_name: string;
	driver_phone: string;
	merchant_id?: string | null;
	country_code?: string;
	city_name?: string;
	zone_id?: string | null;
	has_promo?: boolean;
	vertical?: string;
	archived?: boolean;
	// Enriched store-order fields
	call_status?: string;
	items_summary?: string;
	item_image?: string;
	item_count?: number;
	delivery_lat?: number | null;
	delivery_lng?: number | null;
	rider_lat?: number | null;
	rider_lng?: number | null;
	rider_location_updated_at?: string | null;
	// Enriched group-order fields
	share_code?: string;
	bill_split_mode?: string;
	member_count?: number;
	max_members?: number;
	deadline?: string | null;
	// Enriched sourcing fields
	source_tier?: number;
	source_domain?: string;
}

export interface BookingCounts {
	food: number;
	grocery_mart?: number;
	pharmacy?: number;
	retail?: number;
	group?: number;
	sourcing?: number;
	ride: number;
	parcel: number;
	service?: number;
	unassigned: number;
	group_overdue?: number;
	today_total?: number;
	today_revenue?: number;
}

export interface KindCounts {
	all?: number;
	order?: number;
	food: number;
	grocery_mart?: number;
	pharmacy?: number;
	retail?: number;
	group?: number;
	sourcing?: number;
	ride: number;
	parcel: number;
	service?: number;
}

/** Paginated response payload for the unified Orders & Bookings hub. */
export interface BookingsResponse {
	items: Booking[];
	total: number;
	limit: number;
	offset: number;
	counts: BookingCounts;
	status_counts?: Record<string, number>;
	kind_counts: KindCounts;
}

/** Supported SuperApp service vertical slugs and localized labels. */
export const SERVICE_VERTICALS: { v: string; bn: string; en: string }[] = [
	{ v: 'home', bn: 'হোম সার্ভিস', en: 'Home' },
	{ v: 'beauty', bn: 'বিউটি', en: 'Beauty' },
	{ v: 'laundry', bn: 'লন্ড্রি', en: 'Laundry' },
	{ v: 'telehealth', bn: 'টেলিহেলথ', en: 'Telehealth' },
	{ v: 'travel', bn: 'ট্রাভেল', en: 'Travel' },
	{ v: 'transport', bn: 'ট্রান্সপোর্ট', en: 'Transport' },
	{ v: 'events', bn: 'ইভেন্টস', en: 'Events' },
	{ v: 'charity', bn: 'চ্যারিটি', en: 'Charity' }
];

/** Tailwind badge classes keyed by booking kind / vertical. */
export const kindBadgeClass: Record<string, string> = {
	food: 'bg-amber-500/10 text-amber-700 dark:text-amber-400 border border-amber-500/20',
	grocery_mart: 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border border-emerald-500/20',
	pharmacy: 'bg-rose-500/10 text-rose-700 dark:text-rose-400 border border-rose-500/20',
	retail: 'bg-indigo-500/10 text-indigo-700 dark:text-indigo-400 border border-indigo-500/20',
	group: 'bg-violet-500/10 text-violet-700 dark:text-violet-400 border border-violet-500/20',
	sourcing: 'bg-cyan-500/10 text-cyan-700 dark:text-cyan-400 border border-cyan-500/20',
	ride: 'bg-blue-500/10 text-blue-700 dark:text-blue-400 border border-blue-500/20',
	parcel: 'bg-purple-500/10 text-purple-700 dark:text-purple-400 border border-purple-500/20',
	service: 'bg-teal-500/10 text-teal-700 dark:text-teal-400 border border-teal-500/20'
};

/** Display labels and badge classes for unified and specialized booking statuses. */
export const STATUS_META: Record<string, { bn: string; en: string; cls: string }> = {
	placed: {
		bn: 'নতুন অর্ডার',
		en: 'Placed',
		cls: 'bg-slate-500/10 text-slate-700 dark:text-slate-300 border-slate-500/20'
	},
	confirmed: {
		bn: 'কনফার্মড',
		en: 'Confirmed',
		cls: 'bg-indigo-500/10 text-indigo-700 dark:text-indigo-400 border-indigo-500/20'
	},
	preparing: {
		bn: 'প্রস্তুত হচ্ছে',
		en: 'Preparing',
		cls: 'bg-amber-500/10 text-amber-700 dark:text-amber-400 border-amber-500/20'
	},
	ready: {
		bn: 'পিকআপের জন্য প্রস্তুত',
		en: 'Ready',
		cls: 'bg-violet-500/10 text-violet-700 dark:text-violet-400 border-violet-500/20'
	},
	assigned: {
		bn: 'রাইডার অ্যাসাইনড',
		en: 'Rider Assigned',
		cls: 'bg-cyan-500/10 text-cyan-700 dark:text-cyan-400 border-cyan-500/20'
	},
	picked_up: {
		bn: 'পিকআপ হয়েছে',
		en: 'Picked Up',
		cls: 'bg-sky-500/10 text-sky-700 dark:text-sky-400 border-sky-500/20'
	},
	in_transit: {
		bn: 'পথে আছে',
		en: 'In Transit',
		cls: 'bg-blue-500/10 text-blue-700 dark:text-blue-400 border-blue-500/20'
	},
	delivered: {
		bn: 'ডেলিভারড',
		en: 'Delivered',
		cls: 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border-emerald-500/20'
	},
	cancelled: {
		bn: 'বাতিল',
		en: 'Cancelled',
		cls: 'bg-rose-500/10 text-rose-700 dark:text-rose-400 border-rose-500/20'
	},
	refunded: {
		bn: 'রিফান্ডেড',
		en: 'Refunded',
		cls: 'bg-orange-500/10 text-orange-700 dark:text-orange-400 border-orange-500/20'
	},
	// Group Order raw statuses
	open: {
		bn: 'ওপেন',
		en: 'Open',
		cls: 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border-emerald-500/30'
	},
	locked: {
		bn: 'লকড',
		en: 'Locked',
		cls: 'bg-amber-500/10 text-amber-700 dark:text-amber-400 border-amber-500/30'
	},
	submitted: {
		bn: 'সাবমিটেড',
		en: 'Submitted',
		cls: 'bg-sky-500/10 text-sky-700 dark:text-sky-400 border-sky-500/30'
	},
	completed: {
		bn: 'সম্পন্ন',
		en: 'Completed',
		cls: 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border-emerald-500/30'
	},
	// Sourcing raw statuses
	quoted: {
		bn: 'কোটেড',
		en: 'Quoted',
		cls: 'bg-slate-500/10 text-slate-700 dark:text-slate-300 border-slate-500/20'
	},
	advance_paid: {
		bn: 'অগ্রিম পেইড',
		en: 'Advance Paid',
		cls: 'bg-indigo-500/10 text-indigo-700 dark:text-indigo-400 border-indigo-500/20'
	},
	purchasing: {
		bn: 'ক্রয় চলছে',
		en: 'Purchasing',
		cls: 'bg-amber-500/10 text-amber-700 dark:text-amber-400 border-amber-500/20'
	},
	inbound_transit: {
		bn: 'ইনবাউন্ড ট্রানজিট',
		en: 'Inbound Transit',
		cls: 'bg-sky-500/10 text-sky-700 dark:text-sky-400 border-sky-500/20'
	},
	arrived_hub: {
		bn: 'হাবে পৌঁছেছে',
		en: 'Arrived Hub',
		cls: 'bg-violet-500/10 text-violet-700 dark:text-violet-400 border-violet-500/20'
	},
	out_for_delivery: {
		bn: 'ডেলিভারিতে আছে',
		en: 'Out for Delivery',
		cls: 'bg-blue-500/10 text-blue-700 dark:text-blue-400 border-blue-500/20'
	}
};

export const TERMINAL = ['delivered', 'cancelled', 'refunded', 'completed'];

export function verticalLabel(slug: string | undefined, isBn: boolean): string {
	const found = SERVICE_VERTICALS.find((x) => x.v === (slug || '').toLowerCase());
	if (!found) return t('service');
	return isBn && found.bn ? found.bn : found.en;
}

export function kindLabel(k: string, isBn: boolean, orderType?: string, vertical?: string): string {
	if (k === 'food') {
		if (vertical === 'grocery_mart') return isBn ? 'গ্রোসারি' : 'Grocery';
		if (vertical === 'pharmacy') return isBn ? 'ফার্মেসি' : 'Pharmacy';
		if (vertical === 'retail') return isBn ? 'রিটেইল' : 'Retail';
		return isBn ? 'ফুড' : 'Food';
	}
	if (k === 'group') return isBn ? 'গ্রুপ অর্ডার' : 'Group Order';
	if (k === 'sourcing') return isBn ? 'সোর্সিং' : 'Sourcing';
	if (k === 'ride') return t('ride');
	if (k === 'parcel') return t('parcel');
	if (k === 'service') return orderType ? verticalLabel(orderType, isBn) : t('ui_services_2');
	return k;
}

export function statusBadgeProps(
	b: Pick<Booking, 'unified_status' | 'status'> & { kind?: string },
	isBn: boolean
) {
	const raw = (b.status || '').toLowerCase();
	if ((b.kind === 'group' || b.kind === 'sourcing') && STATUS_META[raw]) {
		const m = STATUS_META[raw];
		return { label: isBn && m.bn ? m.bn : m.en, class: m.cls };
	}
	const meta = STATUS_META[b.unified_status] || STATUS_META[raw];
	if (meta) return { label: isBn && meta.bn ? meta.bn : meta.en, class: meta.cls };
	return {
		label: b.status || b.unified_status || '—',
		class: 'bg-slate-500/10 text-slate-700 dark:text-slate-300 border-slate-500/20'
	};
}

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

export function riderState(b: Booking): 'awaiting' | 'not_needed' | 'merchant' | 'none' {
	if (b.awaiting_rider) return 'awaiting';
	if (TERMINAL.includes(b.unified_status)) return 'none';
	if (!b.requires_rider) return 'not_needed';
	if (b.kind === 'food' && b.unified_status === 'placed') return 'merchant';
	return 'none';
}

/** Canonical admin detail URL for any booking kind. */
export function detailHref(b: Pick<Booking, 'kind' | 'id' | 'ref'>): string {
	if (b.kind === 'food') return `/admin/orders/${b.id}`;
	if (b.kind === 'group') return `/admin/group-orders/${b.id}`;
	if (b.kind === 'sourcing') return `/admin/sourcing?tab=orders&q=${encodeURIComponent(b.ref || '')}`;
	if (b.kind === 'service') return `/admin/verticals?tab=bookings&q=${encodeURIComponent(b.ref || '')}`;
	return `/admin/bookings/${b.kind}/${b.id}`;
}

/** Formats minor units in the row's own native currency (BDT / GBP / USD / AED / SAR) — never mislabels GBP as ৳. */
export function formatBookingMoney(minor: number, currency?: string): string {
	const cur = (currency || 'BDT').toUpperCase();
	return i18n.formatMinorPrice(minor || 0, cur);
}

/** Legacy BDT helper kept for headline aggregate cards. */
export function taka(paisa: number): string {
	const v = (paisa || 0) / 100;
	return formatPrice(Number.isInteger(v) ? v : v.toFixed(2));
}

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

export function timeAgo(iso: string | undefined, _isBn: boolean): string {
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
