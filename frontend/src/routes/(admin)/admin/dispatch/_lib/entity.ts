/**
 * Status / lifecycle rules for orders, rides and parcels (contract section 4).
 * Real statuses -- orders: pending, confirmed, preparing, ready, picked_up, on_the_way, delivered, cancelled, refunded.
 * Rides: requested, accepted, driver_arriving, in_progress, completed, cancelled (there is NO 'arrived').
 * Parcels: placed, rider_assigned, picked_up, in_transit, delivered, cancelled.
 */
import { i18n } from '$lib/i18n/index.svelte.js';
import { clock } from './clock.svelte';
import type { DispatchItem, DispatchOrder, DispatchParcel, DispatchRide, EntityType, StatusFilter } from './types';

const bn = () => i18n.isBangla;
const norm = (s?: string | null) => (s || '').toLowerCase();

export const ORDER_TERMINAL = ['delivered', 'cancelled', 'refunded'];
export const RIDE_TERMINAL = ['completed', 'cancelled'];
export const PARCEL_TERMINAL = ['delivered', 'cancelled'];

export function isOrderTerminal(o: Pick<DispatchOrder, 'status'>): boolean {
	return ORDER_TERMINAL.includes(norm(o.status));
}
export function isRideTerminal(r: Pick<DispatchRide, 'status'>): boolean {
	return RIDE_TERMINAL.includes(norm(r.status));
}
export function isParcelTerminal(p: Pick<DispatchParcel, 'status'>): boolean {
	return PARCEL_TERMINAL.includes(norm(p.status));
}
export function isTerminal(kind: EntityType, item: Pick<DispatchItem, 'status'>): boolean {
	return kind === 'order' ? isOrderTerminal(item) : kind === 'ride' ? isRideTerminal(item) : isParcelTerminal(item);
}

/** Does this entity need a rider at all? Server flag wins; local fallback follows the contract. */
export function requiresRider(kind: EntityType, item: DispatchItem): boolean {
	if (typeof item.requires_rider === 'boolean') return item.requires_rider;
	if (kind === 'order') {
		const type = norm((item as DispatchOrder).order_type) || 'delivery';
		return type === 'delivery' || type === 'scheduled';
	}
	return true;
}

/** Needs a rider, has none, not finished (and for food: merchant already confirmed). Server flag wins. */
export function isAwaitingRider(kind: EntityType, item: DispatchItem): boolean {
	if (typeof item.awaiting_rider === 'boolean') return item.awaiting_rider;
	if (item.driver_id || isTerminal(kind, item) || !requiresRider(kind, item)) return false;
	return kind !== 'order' || norm(item.status) !== 'pending';
}

export const isOrderUnassigned = (o: DispatchOrder) => isAwaitingRider('order', o);
export const isRideUnassigned = (r: DispatchRide) => isAwaitingRider('ride', r);
export const isParcelUnassigned = (p: DispatchParcel) => isAwaitingRider('parcel', p);

/** What to show in place of the assigned-rider pill when nobody is assigned. */
export type RiderState = 'assigned' | 'not_needed' | 'awaiting_merchant' | 'awaiting_rider' | 'none';
export function riderState(kind: EntityType, item: DispatchItem): RiderState {
	if (item.driver_id) return 'assigned';
	if (isTerminal(kind, item)) return 'none';
	if (!requiresRider(kind, item)) return 'not_needed';
	if (kind === 'order' && norm(item.status) === 'pending') return 'awaiting_merchant';
	return 'awaiting_rider';
}

export function riderStateLabel(state: RiderState, kind: EntityType, item: DispatchItem): string {
	const isBn = bn();
	switch (state) {
		case 'not_needed': {
			const type = norm((item as DispatchOrder).order_type);
			const what = type === 'dine_in' ? (isBn ? 'ডাইন-ইন' : 'dine-in') : isBn ? 'পিকআপ' : 'pickup';
			return isBn ? `রাইডার লাগবে না (${what})` : `No rider needed (${what})`;
		}
		case 'awaiting_merchant':
			return isBn ? 'মার্চেন্টের অপেক্ষায়' : 'Awaiting merchant';
		case 'awaiting_rider':
			return kind === 'order' ? (isBn ? 'রাইডার নেই' : 'No rider') : isBn ? 'ড্রাইভার অপেক্ষমাণ' : 'Awaiting driver';
		default:
			return isBn ? 'রাইডার নেই' : 'No rider';
	}
}

const STATUS_LABELS: Record<string, { en: string; bn: string }> = {
	pending: { en: 'Pending', bn: 'অপেক্ষমাণ' },
	confirmed: { en: 'Confirmed', bn: 'কনফার্মড' },
	preparing: { en: 'Preparing', bn: 'প্রস্তুত হচ্ছে' },
	ready: { en: 'Ready', bn: 'প্রস্তুত' },
	picked_up: { en: 'Picked up', bn: 'পিকআপ হয়েছে' },
	on_the_way: { en: 'On the way', bn: 'পথে আছে' },
	delivered: { en: 'Delivered', bn: 'ডেলিভারড' },
	cancelled: { en: 'Cancelled', bn: 'বাতিল' },
	refunded: { en: 'Refunded', bn: 'রিফান্ডেড' },
	requested: { en: 'Requested', bn: 'অনুরোধ করা হয়েছে' },
	accepted: { en: 'Accepted', bn: 'গৃহীত' },
	driver_arriving: { en: 'Driver arriving', bn: 'ড্রাইভার আসছেন' },
	in_progress: { en: 'In progress', bn: 'চলমান' },
	completed: { en: 'Completed', bn: 'সম্পন্ন' },
	placed: { en: 'Placed', bn: 'প্লেসড' },
	rider_assigned: { en: 'Rider assigned', bn: 'রাইডার নির্ধারিত' },
	in_transit: { en: 'In transit', bn: 'পথে আছে' }
};

export function statusLabel(status?: string | null): string {
	const key = norm(status);
	const hit = STATUS_LABELS[key];
	if (hit) return bn() ? hit.bn : hit.en;
	return key ? key.replace(/_/g, ' ') : '-';
}

export function statusBadgeClass(status?: string): string {
	const st = norm(status);
	if (['delivered', 'completed'].includes(st)) {
		return 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 dark:border-emerald-800';
	}
	if (['cancelled', 'refunded'].includes(st)) {
		return 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800';
	}
	if (['picked_up', 'on_the_way', 'in_transit', 'in_progress'].includes(st)) {
		return 'bg-indigo-50 text-indigo-700 border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 dark:border-indigo-800';
	}
	if (['confirmed', 'preparing', 'ready', 'accepted', 'driver_arriving', 'rider_assigned'].includes(st)) {
		return 'bg-sky-50 text-sky-700 border-sky-200 dark:bg-sky-950/60 dark:text-sky-300 dark:border-sky-800';
	}
	return 'bg-amber-50 text-amber-800 border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 dark:border-amber-800';
}

export interface NextAction {
	status: string;
	label: string;
	/** visual tone for the button */
	tone: 'emerald' | 'indigo' | 'sky';
}

export function getOrderNextAction(status?: string): { status: string; label: string } | null {
	const isBn = bn();
	switch (norm(status)) {
		case 'pending':
			return { status: 'confirmed', label: isBn ? 'কনফার্ম' : 'Confirm' };
		case 'confirmed':
			return { status: 'preparing', label: isBn ? 'প্রস্তুতি' : 'Preparing' };
		case 'preparing':
			return { status: 'ready', label: isBn ? 'প্রস্তুত' : 'Ready' };
		case 'ready':
			return { status: 'picked_up', label: isBn ? 'পিকআপ' : 'Pickup' };
		case 'picked_up':
		case 'on_the_way':
			return { status: 'delivered', label: isBn ? 'ডেলিভারড' : 'Delivered' };
		default:
			return null;
	}
}

/** Forward actions an admin can trigger for this entity (cancel is handled separately). */
export function nextActions(kind: EntityType, item: DispatchItem): NextAction[] {
	const isBn = bn();
	const st = norm(item.status);
	if (kind === 'order') {
		const a = getOrderNextAction(st);
		return a ? [{ ...a, tone: 'emerald' }] : [];
	}
	if (kind === 'ride') {
		const out: NextAction[] = [];
		if (['accepted', 'driver_arriving'].includes(st)) out.push({ status: 'in_progress', label: isBn ? 'যাত্রা শুরু' : 'Start trip', tone: 'indigo' });
		if (['accepted', 'driver_arriving', 'in_progress'].includes(st)) out.push({ status: 'completed', label: isBn ? 'সম্পন্ন' : 'Complete', tone: 'emerald' });
		return out;
	}
	const out: NextAction[] = [];
	if (st === 'rider_assigned' || (st === 'placed' && item.driver_id)) out.push({ status: 'picked_up', label: isBn ? 'পিকআপ' : 'Pickup', tone: 'indigo' });
	if (['picked_up', 'in_transit'].includes(st)) out.push({ status: 'delivered', label: isBn ? 'ডেলিভারড' : 'Delivered', tone: 'emerald' });
	return out;
}

export function matchesStatusFilter(kind: EntityType, item: DispatchItem, filter: StatusFilter): boolean {
	const st = norm(item.status);
	switch (filter) {
		case 'all':
			return true;
		case 'unassigned':
			return isAwaitingRider(kind, item);
		case 'active':
			return !isTerminal(kind, item);
		case 'done':
			return kind === 'ride' ? st === 'completed' : st === 'delivered';
		case 'cancelled':
			return st === 'cancelled' || st === 'refunded';
	}
}
export const matchesOrderStatus = (o: DispatchOrder, f: StatusFilter) => matchesStatusFilter('order', o, f);
export const matchesRideStatus = (r: DispatchRide, f: StatusFilter) => matchesStatusFilter('ride', r, f);
export const matchesParcelStatus = (p: DispatchParcel, f: StatusFilter) => matchesStatusFilter('parcel', p, f);

const has = (v: unknown, q: string) => String(v ?? '').toLowerCase().includes(q);

/** Search never looks at PIN/OTP: codes are not part of list data. */
export function matchesOrderSearch(o: DispatchOrder, q: string): boolean {
	if (!q) return true;
	const clean = q.replace(/^ord-?/i, '').replace(/^#/, '').trim();
	return (
		has(o.id, q) ||
		(clean.length > 0 && (has(o.id, clean) || has(o.order_number, clean))) ||
		has(o.order_number, q) ||
		has(o.customer_name, q) ||
		has(o.customer_phone, q) ||
		has(o.merchant_name, q) ||
		has(o.delivery_address, q) ||
		has(o.driver_name, q) ||
		has(o.driver_phone, q)
	);
}

export function matchesRideSearch(r: DispatchRide, q: string): boolean {
	if (!q) return true;
	const clean = q.replace(/^rid-?/i, '').replace(/^#/, '').trim();
	return (
		has(r.id, q) ||
		(clean.length > 0 && has(r.id, clean)) ||
		has(r.passenger_name, q) ||
		has(r.passenger_phone, q) ||
		has(r.pickup_address, q) ||
		has(r.dropoff_address, q) ||
		has(r.driver_name, q) ||
		has(r.driver_phone, q)
	);
}

export function matchesParcelSearch(p: DispatchParcel, q: string): boolean {
	if (!q) return true;
	const clean = q.replace(/^prc-?/i, '').replace(/^#/, '').trim();
	return (
		has(p.id, q) ||
		(clean.length > 0 && (has(p.id, clean) || has(p.tracking_code, clean))) ||
		has(p.tracking_code, q) ||
		has(p.sender_name, q) ||
		has(p.sender_phone, q) ||
		has(p.receiver_name, q) ||
		has(p.receiver_phone, q) ||
		has(p.pickup_address, q) ||
		has(p.dropoff_address, q) ||
		has(p.driver_name, q) ||
		has(p.driver_phone, q)
	);
}

/** Human reference used in toasts and dialogs: "Order #1234", "Ride 1a2b3c4d", "Parcel #KZA-XXXX". */
export function entityRef(kind: EntityType, item: DispatchItem): string {
	const isBn = bn();
	if (kind === 'order') return `${isBn ? 'অর্ডার' : 'Order'} #${(item as DispatchOrder).order_number}`;
	if (kind === 'ride') return `${isBn ? 'রাইড' : 'Ride'} #${item.id.slice(0, 8)}`;
	return `${isBn ? 'পার্সেল' : 'Parcel'} #${(item as DispatchParcel).tracking_code}`;
}

/** Minutes since `iso` (null when unknown). */
export function waitingMinutes(iso?: string, referenceMs = clock.now): number | null {
	if (!iso) return null;
	const ts = Date.parse(iso);
	if (!Number.isFinite(ts)) return null;
	return Math.max(0, Math.floor((referenceMs - ts) / 60000));
}

export type WaitLevel = 'ok' | 'warn' | 'late';
export function waitLevel(min: number): WaitLevel {
	return min >= 15 ? 'late' : min >= 5 ? 'warn' : 'ok';
}
export const WAIT_CLASS: Record<WaitLevel, string> = {
	ok: 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300',
	warn: 'bg-amber-100 text-amber-800 dark:bg-amber-950 dark:text-amber-300',
	late: 'bg-rose-100 text-rose-700 dark:bg-rose-950 dark:text-rose-300'
};
