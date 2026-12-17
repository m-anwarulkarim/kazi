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

describe('product rails on the home page', () => {
	it('keeps Order again and the product rails in the Local part, above the chooser', async () => {
		const { DEFAULT_HOME_SECTIONS } = await import('./home-types');
		const { before } = splitHome(DEFAULT_HOME_SECTIONS);
		const keys = before.map((s) => s.key);
		expect(keys).toContain('reorder-products');
		expect(keys).toContain('recommended-products');
		expect(keys).toContain('trending-products');
		expect(keys.indexOf('reorder-products')).toBeLessThan(keys.indexOf('recommended'));
	});

	it('lets a Local rail list products instead of stores', async () => {
		const { DEFAULT_HOME_SECTIONS } = await import('./home-types');
		const rail = DEFAULT_HOME_SECTIONS.find((s) => s.key === 'recommended-products');
		expect(rail?.config.scope).toBe('local');
		expect(rail?.config.cards).toBe('products');
	});
});
