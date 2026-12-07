import { describe, expect, it } from 'vitest';
import { collageOf, summarizeGlobal } from './gateway';

describe('gateway cards', () => {
	it('takes up to three different pictures', () => {
		const p = (src?: string) => ({ image_urls: src ? [src] : [] });
		expect(collageOf([p('a'), p(), p('a'), p('b'), p('c'), p('d')])).toEqual(['a', 'b', 'c']);
	});

	it('counts countries once and finds the fastest delivery', () => {
		expect(summarizeGlobal([{ country_code: 'JP', estimated_days: 5 }, { country_code: 'JP', estimated_days: 3 }, { country_code: 'UK' }])).toEqual({
			countries: 2,
			fastestDays: 3
		});
		expect(summarizeGlobal([])).toEqual({ countries: 0, fastestDays: null });
	});
});
