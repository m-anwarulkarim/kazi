import { describe, expect, it } from 'vitest';
import { parseOpened, pickNext, pickTop, remaining, type Part } from './part-chain';

const both: Part[] = ['global', 'collection'];

describe('part chain', () => {
	it('opens from the top, then offers the other one at the end', () => {
		const first = pickTop([], 'global');
		expect(first).toEqual(['global']);
		expect(remaining(both, first)).toEqual(['collection']);
		const next = pickNext(first, 'collection');
		expect(next).toEqual(['global', 'collection']);
		expect(remaining(both, next)).toEqual([]);
	});

	it('switches or closes from the top', () => {
		expect(pickTop(['global', 'collection'], 'collection')).toEqual(['collection']);
		expect(pickTop(['collection'], 'collection')).toEqual([]);
		expect(remaining(both, [])).toEqual([]);
	});

	it('reads only known parts from the address', () => {
		expect(parseOpened('collection,global,global,x')).toEqual(['collection', 'global']);
		expect(parseOpened(null)).toEqual([]);
	});
});
