import { describe, expect, it } from 'vitest';
import { createTypeFlagsLoader, mergeTypeFlagRows, type TypeFlagsState } from './type-feature-flags';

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
	const pending: Array<ReturnType<typeof deferred<Record<string, boolean>>>> = [];
	const states: TypeFlagsState[] = [];
	const load = createTypeFlagsLoader(
		() => {
			const request = deferred<Record<string, boolean>>();
			pending.push(request);
			return request.promise;
		},
		(state) => states.push(state)
	);
	return { load, pending, states, last: () => states[states.length - 1] };
}

describe('createTypeFlagsLoader', () => {
	it('announces loading for the new type without any flags', () => {
		const { load, last } = setup();
		void load('pharmacy');
		expect(last()).toEqual({ status: 'loading', typeId: 'pharmacy' });
	});

	it('becomes ready with the fetched flags', async () => {
		const { load, pending, last } = setup();
		const done = load('restaurant');
		pending[0].resolve({ menu: true });
		await done;
		expect(last()).toEqual({ status: 'ready', typeId: 'restaurant', flags: { menu: true } });
	});

	it('reports an error instead of guessing flags when the request fails', async () => {
		const { load, pending, last } = setup();
		const done = load('restaurant');
		pending[0].reject(new Error('offline'));
		await done;
		expect(last()).toEqual({ status: 'error', typeId: 'restaurant' });
	});

	it('ignores an older response that arrives after a newer one', async () => {
		const { load, pending, last } = setup();
		const first = load('restaurant');
		const second = load('pharmacy');
		pending[1].resolve({ menu: false });
		await second;
		pending[0].resolve({ menu: true });
		await first;
		expect(last()).toEqual({ status: 'ready', typeId: 'pharmacy', flags: { menu: false } });
	});

	it('ignores an older failure while the newer type is still loading', async () => {
		const { load, pending, states, last } = setup();
		const first = load('restaurant');
		void load('pharmacy');
		pending[0].reject(new Error('timeout'));
		await first;
		expect(last()).toEqual({ status: 'loading', typeId: 'pharmacy' });
		expect(states).toHaveLength(2);
	});

	it('ignores the first request when the same type is selected again', async () => {
		const { load, pending, last } = setup();
		const first = load('restaurant');
		void load('pharmacy');
		void load('restaurant');
		pending[0].resolve({ menu: true });
		await first;
		expect(last()).toEqual({ status: 'loading', typeId: 'restaurant' });
	});
});

describe('mergeTypeFlagRows', () => {
	it('applies saved rows over the defaults without mutating them', () => {
		const defaults = { menu: true, reels: true };
		const merged = mergeTypeFlagRows(defaults, {
			success: true,
			data: [{ feature_key: 'reels', enabled: false }]
		});
		expect(merged).toEqual({ menu: true, reels: false });
		expect(defaults).toEqual({ menu: true, reels: true });
	});

	it('keeps the defaults when the server has no saved rows', () => {
		expect(mergeTypeFlagRows({ menu: true }, { success: true, data: [] })).toEqual({ menu: true });
	});

	it.each([{ success: false, data: [] }, { success: true }, { success: true, data: {} }])(
		'throws on an unsuccessful or malformed response %#',
		(res) => {
			expect(() => mergeTypeFlagRows({ menu: true }, res)).toThrow();
		}
	);
});
