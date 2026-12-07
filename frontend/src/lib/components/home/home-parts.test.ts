import { describe, expect, it } from 'vitest';
import { splitHome } from './home-parts';
import type { HomeSection } from './home-types';

const s = (id: string, type: HomeSection['type'], scope?: 'global' | 'collection') =>
	({ id, key: id, type, config: scope ? { scope } : {} }) as unknown as HomeSection;
const ids = (list: HomeSection[]) => list.map((x) => x.id);

describe('splitHome', () => {
	it('keeps local content open and the rest behind its door', () => {
		const out = splitHome([
			s('near', 'popular'),
			s('gs', 'global_services'),
			s('gt', 'trending', 'global'),
			s('teaser', 'collection_teaser'),
			s('cp', 'popular', 'collection'),
			s('trust', 'trust')
		]);
		expect(ids(out.before)).toEqual(['near']);
		expect(ids(out.global)).toEqual(['gs', 'gt']);
		expect(ids(out.collection)).toEqual(['cp']);
		expect(ids(out.after)).toEqual(['trust']);
		expect(out.offered).toEqual(['global', 'collection']);
	});

	it('offers no door when the admin has no such section', () => {
		const out = splitHome([s('near', 'popular'), s('trust', 'trust')]);
		expect(out.offered).toEqual([]);
		expect(ids(out.before)).toEqual(['near', 'trust']);
	});
});
