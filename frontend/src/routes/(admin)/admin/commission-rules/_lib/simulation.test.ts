import { describe, expect, it, vi } from 'vitest';
import {
	buildSimulationPayload,
	createSimulationRunner,
	simulationKey,
	type SimulationInputs,
	type SimulationState
} from './simulation';
import type { SimulationResult } from '../types';

const base: SimulationInputs = {
	amount: 500,
	merchantId: '',
	zoneId: '',
	categoryId: '',
	items: []
};

const item = {
	name: 'Item 1',
	product_id: '',
	product_category_id: '',
	quantity: 1,
	unit_price_major: 25
};

const result = (pct: number) => ({ commission_pct: pct }) as SimulationResult;
const ok = (pct: number) => ({ success: true, message: '', data: result(pct) });

function deferred<T>() {
	let resolve!: (value: T) => void;
	let reject!: (reason: unknown) => void;
	const promise = new Promise<T>((res, rej) => {
		resolve = res;
		reject = rej;
	});
	return { promise, resolve, reject };
}

function setup() {
	const requests: ReturnType<typeof deferred<ReturnType<typeof ok>>>[] = [];
	const send = vi.fn(() => {
		const request = deferred<ReturnType<typeof ok>>();
		requests.push(request);
		return request.promise;
	});
	let state: SimulationState = { status: 'idle' };
	const onError = vi.fn();
	const runner = createSimulationRunner({
		send,
		onState: (next) => (state = next),
		onError,
		fallbackError: () => 'Simulation failed'
	});
	const payload = buildSimulationPayload(base)!;
	runner.setKey('a');
	return { runner, requests, send, onError, payload, state: () => state };
}

describe('buildSimulationPayload', () => {
	it('sends the order amount in minor units and omits empty filters', () => {
		expect(buildSimulationPayload(base)).toEqual({ order_amount_paisa: 50000 });
	});

	it('includes the selected store, zone and category', () => {
		expect(
			buildSimulationPayload({ ...base, merchantId: 'm', zoneId: 'z', categoryId: 'c' })
		).toEqual({ order_amount_paisa: 50000, merchant_id: 'm', zone_id: 'z', category_id: 'c' });
	});

	it('takes the total from valid basket items instead of the amount field', () => {
		const payload = buildSimulationPayload({
			...base,
			items: [{ ...item, quantity: 2 }, { ...item, unit_price_major: 0 }]
		});

		expect(payload?.order_amount_paisa).toBe(5000);
		expect(payload?.items).toEqual([
			{
				name: 'Item 1',
				product_id: undefined,
				product_category_id: undefined,
				quantity: 2,
				unit_price: 2500
			}
		]);
	});

	it.each([0, -1, Number.NaN, null as unknown as number])('rejects the amount %s', (amount) => {
		expect(buildSimulationPayload({ ...base, amount })).toBeNull();
	});
});

describe('simulationKey', () => {
	const key = simulationKey(base, ['BDT', 1]);

	it.each([
		['amount', { ...base, amount: 600 }],
		['an emptied amount', { ...base, amount: null as unknown as number }],
		['store', { ...base, merchantId: 'm' }],
		['zone', { ...base, zoneId: 'z' }],
		['category', { ...base, categoryId: 'c' }],
		['basket', { ...base, items: [item] }]
	])('changes with the %s', (_name, inputs) => {
		expect(simulationKey(inputs, ['BDT', 1])).not.toBe(key);
	});

	it('changes with the currency or the rules revision', () => {
		expect(simulationKey(base, ['USD', 1])).not.toBe(key);
		expect(simulationKey(base, ['BDT', 2])).not.toBe(key);
	});

	it('is stable for the same inputs', () => {
		expect(simulationKey({ ...base }, ['BDT', 1])).toBe(key);
	});
});

describe('createSimulationRunner', () => {
	it('reports loading, then the result', async () => {
		const sim = setup();

		const run = sim.runner.run(sim.payload);
		expect(sim.state()).toEqual({ status: 'loading' });
		sim.requests[0].resolve(ok(15));
		await run;

		expect(sim.state()).toEqual({ status: 'success', result: result(15) });
	});

	it('drops the shown result as soon as the inputs change, even if they change back', async () => {
		const sim = setup();
		const run = sim.runner.run(sim.payload);
		sim.requests[0].resolve(ok(15));
		await run;

		sim.runner.setKey('b');
		expect(sim.state()).toEqual({ status: 'outdated' });

		sim.runner.setKey('a');
		expect(sim.state()).toEqual({ status: 'outdated' });
	});

	it('stays idle when inputs change before any run', () => {
		const sim = setup();

		sim.runner.setKey('b');

		expect(sim.state()).toEqual({ status: 'idle' });
	});

	it('ignores a response that arrives after the inputs changed', async () => {
		const sim = setup();
		const run = sim.runner.run(sim.payload);

		sim.runner.setKey('b');
		expect(sim.state()).toEqual({ status: 'outdated' });
		sim.requests[0].resolve(ok(15));
		await run;

		expect(sim.state()).toEqual({ status: 'outdated' });
	});

	it('keeps the newer result when an older request finishes last', async () => {
		const sim = setup();
		const first = sim.runner.run(sim.payload);
		sim.runner.setKey('b');
		const second = sim.runner.run(sim.payload);

		sim.requests[1].resolve(ok(14));
		await second;
		sim.requests[0].resolve(ok(15));
		await first;

		expect(sim.state()).toEqual({ status: 'success', result: result(14) });
	});

	it('stays loading when an older request finishes first', async () => {
		const sim = setup();
		const first = sim.runner.run(sim.payload);
		sim.runner.setKey('b');
		void sim.runner.run(sim.payload);

		sim.requests[0].resolve(ok(15));
		await first;

		expect(sim.state()).toEqual({ status: 'loading' });
	});

	it('replaces the previous result with the error when a run fails', async () => {
		const sim = setup();
		const first = sim.runner.run(sim.payload);
		sim.requests[0].resolve(ok(15));
		await first;

		const second = sim.runner.run(sim.payload);
		sim.requests[1].reject(new Error('502'));
		await second;

		expect(sim.state()).toEqual({ status: 'error', error: '502' });
		expect(sim.onError).toHaveBeenCalledWith('502');
	});

	it.each([
		[{ success: false, message: '', error: 'No access' }, 'No access'],
		[{ success: false, message: '' }, 'Simulation failed'],
		[{ success: true, message: '' }, 'Simulation failed']
	])('treats the response %o as an error', async (response, message) => {
		const sim = setup();

		const run = sim.runner.run(sim.payload);
		sim.requests[0].resolve(response as ReturnType<typeof ok>);
		await run;

		expect(sim.state()).toEqual({ status: 'error', error: message });
	});

	it('stays silent about a failure for inputs that are gone', async () => {
		const sim = setup();
		const run = sim.runner.run(sim.payload);

		sim.runner.setKey('b');
		sim.requests[0].reject(new Error('502'));
		await run;

		expect(sim.state()).toEqual({ status: 'outdated' });
		expect(sim.onError).not.toHaveBeenCalled();
	});
});
