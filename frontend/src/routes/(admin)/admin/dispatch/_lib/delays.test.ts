import { describe, expect, it } from 'vitest';
import { DEFAULT_THRESHOLDS, delayOf, findDelays } from './delays';
import type { DispatchDriver, DispatchItem } from './types';

const NOW = Date.parse('2026-12-07T12:00:00Z');
const ago = (min: number) => new Date(NOW - min * 60000).toISOString();
const job = (extra: Record<string, unknown>) =>
	({ id: 'j1', status: 'confirmed', order_type: 'delivery', created_at: ago(20), ...extra }) as unknown as DispatchItem;
const rider = (extra: Partial<DispatchDriver>) => ({ id: 'd1', location_age_sec: 30, ...extra }) as DispatchDriver;
const stage = (item: DispatchItem, driver?: DispatchDriver) =>
	delayOf('order', item, driver, DEFAULT_THRESHOLDS, NOW)?.stage ?? null;

describe('delayOf', () => {
	it('flags a job with no rider past the limit, not before', () => {
		expect(stage(job({}))).toBe('unassigned');
		expect(stage(job({ created_at: ago(14) }))).toBeNull();
	});

	it('flags a merchant who has not accepted', () => {
		expect(stage(job({ status: 'pending', created_at: ago(6) }))).toBe('merchant');
	});

	it('separates late pickup from late delivery', () => {
		expect(stage(job({ driver_id: 'd1', created_at: ago(31) }), rider({}))).toBe('pickup');
		expect(stage(job({ driver_id: 'd1', status: 'on_the_way', created_at: ago(61) }), rider({}))).toBe('delivery');
	});

	it('flags a silent rider, except one matched by working zone', () => {
		const assigned = job({ driver_id: 'd1', created_at: ago(1) });
		expect(stage(assigned, rider({ location_age_sec: 900 }))).toBe('gps');
		expect(stage(assigned, rider({ location_age_sec: null }))).toBe('gps');
		expect(stage(assigned, rider({ location_age_sec: null, location_mode: 'working_zone' }))).toBeNull();
	});

	it('ignores finished, scheduled and pickup orders', () => {
		expect(stage(job({ status: 'delivered' }))).toBeNull();
		expect(stage(job({ order_type: 'scheduled' }))).toBeNull();
		expect(stage(job({ order_type: 'pickup' }))).toBeNull();
	});
});

describe('findDelays', () => {
	it('puts the longest-running job first with a key per job and stage', () => {
		const out = findDelays(
			{ orders: [job({ id: 'a' }), job({ id: 'b', created_at: ago(90) })], rides: [], parcels: [] },
			[],
			DEFAULT_THRESHOLDS,
			NOW
		);
		expect(out.map((d) => d.key)).toEqual(['order:b:unassigned', 'order:a:unassigned']);
	});
});
