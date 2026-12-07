/**
 * Which jobs are running late, and why. Pure rules, no UI.
 * Ages are measured from the booking time: the board has no per-status timestamps.
 */
import { requiresRider, isTerminal } from './entity';
import type { DispatchDriver, DispatchItem, DispatchOrder, EntityType } from './types';

export type DelayStage = 'merchant' | 'unassigned' | 'pickup' | 'delivery' | 'gps';

/** Minutes allowed for each stage. */
export type DelayThresholds = Record<DelayStage, number>;

export const DEFAULT_THRESHOLDS: DelayThresholds = {
	merchant: 5,
	unassigned: 15,
	pickup: 30,
	delivery: 60,
	gps: 10
};

export interface Delay {
	/** stable per job and stage, so each problem alerts once */
	key: string;
	kind: EntityType;
	item: DispatchItem;
	stage: DelayStage;
	/** minutes since booking (for gps: minutes since the rider's last location, null if never) */
	minutes: number | null;
}

const ON_THE_WAY = ['picked_up', 'on_the_way', 'in_transit', 'in_progress'];

export function delayOf(
	kind: EntityType,
	item: DispatchItem,
	driver: DispatchDriver | undefined,
	limits: DelayThresholds,
	now: number
): Delay | null {
	if (isTerminal(kind, item)) return null;
	// a scheduled order is booked long before it is due
	if (kind === 'order' && (item as DispatchOrder).order_type === 'scheduled') return null;

	const created = Date.parse(item.created_at ?? '');
	const age = Number.isFinite(created) ? Math.floor((now - created) / 60000) : null;
	const status = (item.status || '').toLowerCase();
	const make = (stage: DelayStage, minutes: number | null): Delay => ({
		key: `${kind}:${item.id}:${stage}`,
		kind,
		item,
		stage,
		minutes
	});
	const over = (stage: DelayStage) => age !== null && age >= limits[stage];

	if (kind === 'order' && status === 'pending') return over('merchant') ? make('merchant', age) : null;
	if (!requiresRider(kind, item)) return null;
	if (!item.driver_id) return over('unassigned') ? make('unassigned', age) : null;

	// a silent rider matters more than the clock
	if (driver && driver.location_mode !== 'working_zone') {
		const seconds = driver.location_age_sec;
		if (seconds === null) return make('gps', null);
		if (seconds !== undefined && seconds >= limits.gps * 60) return make('gps', Math.floor(seconds / 60));
	}
	const stage: DelayStage = ON_THE_WAY.includes(status) ? 'delivery' : 'pickup';
	return over(stage) ? make(stage, age) : null;
}

/** All late jobs, longest first. */
export function findDelays(
	lists: { orders: DispatchItem[]; rides: DispatchItem[]; parcels: DispatchItem[] },
	drivers: DispatchDriver[],
	limits: DelayThresholds,
	now: number
): Delay[] {
	const byId = new Map(drivers.map((d) => [d.id, d]));
	const out: Delay[] = [];
	const scan = (kind: EntityType, items: DispatchItem[]) => {
		for (const item of items) {
			const delay = delayOf(kind, item, item.driver_id ? byId.get(item.driver_id) : undefined, limits, now);
			if (delay) out.push(delay);
		}
	};
	scan('order', lists.orders);
	scan('ride', lists.rides);
	scan('parcel', lists.parcels);
	return out.sort((a, b) => (b.minutes ?? Infinity) - (a.minutes ?? Infinity));
}
