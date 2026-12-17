import { beforeEach, describe, expect, it, vi } from 'vitest';
import { railKey, readRail, roundCoord, writeRail } from './rail-cache';

function fakeStorage() {
	const data = new Map<string, string>();
	return {
		get length() {
			return data.size;
		},
		key: (i: number) => [...data.keys()][i] ?? null,
		getItem: (k: string) => data.get(k) ?? null,
		setItem: (k: string, v: string) => void data.set(k, v),
		removeItem: (k: string) => void data.delete(k)
	};
}

beforeEach(() => vi.stubGlobal('localStorage', fakeStorage()));

describe('rail cache', () => {
	it('returns what was written until it gets old', () => {
		const key = railKey(['stores', 'recommended', 'BD']);
		writeRail(key, [{ id: 1 }], 1000);

		expect(readRail(key, 2000)).toEqual([{ id: 1 }]);
		expect(readRail(key, 1000 + 10 * 60_000 + 1)).toBeNull();
	});

	it('keeps one visitor and area apart from another', () => {
		writeRail(railKey(['a', 'u1', '23.810']), [{ id: 1 }]);
		expect(readRail(railKey(['a', 'u2', '23.810']))).toBeNull();
		expect(readRail(railKey(['a', 'u1', '24.000']))).toBeNull();
	});

	it('treats a damaged entry or an empty list as nothing, never an error', () => {
		const key = railKey(['x']);
		localStorage.setItem(key, '{not json');
		expect(readRail(key)).toBeNull();

		writeRail(key, []);
		expect(localStorage.getItem(key)).toBe('{not json');
	});

	it('keeps only the newest dozen rails', () => {
		for (let i = 0; i < 15; i++) writeRail(railKey(['r', i]), [i], 1000 + i);
		expect(readRail(railKey(['r', 14]), 1014)).toEqual([14]);
		expect(localStorage.getItem(railKey(['r', 0]))).toBeNull();
	});

	it('rounds coordinates to about 110 metres', () => {
		expect(roundCoord(23.81034)).toBe('23.810');
		expect(roundCoord(Number.NaN)).toBe('');
	});
});
