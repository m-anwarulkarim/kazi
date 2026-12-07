import { describe, expect, it } from 'vitest';
import { areaQuery, groupAreas, parseAreaValue } from './area';

const ID = '11111111-2222-3333-4444-555555555555';

describe('area filter value', () => {
	it('turns a value into the API parameter', () => {
		expect(areaQuery(`zone:${ID}`)).toEqual({ zone: ID });
		expect(areaQuery(`country:${ID}`)).toEqual({ country: ID });
		expect(areaQuery('unknown')).toEqual({ area: 'unknown' });
		expect(areaQuery('')).toEqual({});
	});

	it('ignores a hand-edited value', () => {
		expect(parseAreaValue('zone:abc')).toBe('');
		expect(parseAreaValue(null)).toBe('');
		expect(parseAreaValue(`city:${ID}`)).toBe(`city:${ID}`);
	});

	it('lists each country and city once', () => {
		const row = { zone_id: 'z1', zone: 'A', city_id: 'c1', city: 'Dhaka', country_id: 'bd', country: 'Bangladesh' };
		const out = groupAreas([row, { ...row, zone_id: 'z2', zone: 'B' }]);
		expect(out.countries).toHaveLength(1);
		expect(out.cities).toHaveLength(1);
		expect(out.zones.map((z) => z.name)).toEqual(['A, Dhaka', 'B, Dhaka']);
	});
});
