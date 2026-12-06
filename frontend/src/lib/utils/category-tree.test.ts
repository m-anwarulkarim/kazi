import { describe, expect, it } from 'vitest';
import {
	buildTree,
	collectParentIds,
	countNodes,
	descendantIds,
	filterTree,
	flattenVisible,
	indentFor,
	moveWithinSiblings,
	pathLabels
} from './category-tree';

type N = { id: string; parent_id?: string | null; name: string; sort_order: number; is_active: boolean; children?: N[] };
const n = (id: string, parent: string | null, sort = 0, name = id, active = true): N => ({ id, parent_id: parent, name, sort_order: sort, is_active: active });

// A
// ├─ B
// │  └─ C
// │     └─ D
// └─ E
// F
const flat = [n('A', null, 1), n('B', 'A', 1), n('C', 'B', 1), n('D', 'C', 1), n('E', 'A', 2), n('F', null, 2)];

describe('buildTree', () => {
	it('nests children to any depth and orders siblings', () => {
		const tree = buildTree(flat);
		expect(tree.map((x) => x.id)).toEqual(['A', 'F']);
		expect(tree[0].children?.map((x) => x.id)).toEqual(['B', 'E']);
		expect(tree[0].children?.[0].children?.[0].children?.[0].id).toBe('D');
	});

	it('sorts by sort_order, then by name', () => {
		const tree = buildTree([n('x', null, 2, 'Zed'), n('y', null, 1, 'Beta'), n('z', null, 1, 'Alpha')]);
		expect(tree.map((x) => x.id)).toEqual(['z', 'y', 'x']);
	});

	it('treats a missing parent as a top-level item instead of losing it', () => {
		const tree = buildTree([n('a', 'ghost', 1)]);
		expect(tree.map((x) => x.id)).toEqual(['a']);
	});

	it('keeps items that sit in a parent loop visible', () => {
		const tree = buildTree([n('a', 'b', 1), n('b', 'a', 1)]);
		expect(tree.length).toBeGreaterThan(0);
		expect(countNodes(tree)).toBe(2);
	});
});

describe('flattenVisible', () => {
	const tree = buildTree(flat);

	it('shows only top level when nothing is expanded', () => {
		expect(flattenVisible(tree, new Set()).map((r) => r.node.id)).toEqual(['A', 'F']);
	});

	it('shows children of expanded nodes with their depth', () => {
		const rows = flattenVisible(tree, new Set(['A', 'B']));
		// B is open, so its child C shows too; C itself stays closed, so D stays hidden
		expect(rows.map((r) => [r.node.id, r.depth])).toEqual([
			['A', 0],
			['B', 1],
			['C', 2],
			['E', 1],
			['F', 0]
		]);
		expect(rows[0].hasChildren).toBe(true);
		expect(rows[2].isOpen).toBe(false);
		expect(rows[4].hasChildren).toBe(false);
	});

	it('opens everything when forced (used while searching)', () => {
		expect(flattenVisible(tree, new Set(), true).map((r) => r.node.id)).toEqual(['A', 'B', 'C', 'D', 'E', 'F']);
	});
});

describe('filterTree', () => {
	const tree = buildTree(flat);

	it('keeps the ancestors of a match so it can be found in context', () => {
		const out = filterTree(tree, (x) => x.id === 'D');
		expect(flattenVisible(out, new Set(), true).map((r) => r.node.id)).toEqual(['A', 'B', 'C', 'D']);
	});

	it('returns nothing when nothing matches', () => {
		expect(filterTree(tree, () => false)).toEqual([]);
	});

	it('does not change the original tree', () => {
		filterTree(tree, (x) => x.id === 'F');
		expect(countNodes(tree)).toBe(6);
	});
});

describe('descendantIds', () => {
	it('returns the node and everything under it', () => {
		const tree = buildTree(flat);
		expect([...descendantIds(tree[0])].sort()).toEqual(['A', 'B', 'C', 'D', 'E']);
	});
});

describe('collectParentIds', () => {
	it('lists only nodes that have children (what "expand all" must open)', () => {
		expect([...collectParentIds(buildTree(flat))].sort()).toEqual(['A', 'B', 'C']);
	});
});

describe('countNodes', () => {
	it('counts every level and supports a predicate', () => {
		const tree = buildTree([...flat, n('G', 'F', 1, 'G', false)]);
		expect(countNodes(tree)).toBe(7);
		expect(countNodes(tree, (x) => x.is_active)).toBe(6);
	});
});

describe('pathLabels', () => {
	it('builds a readable path for the parent picker', () => {
		const map = pathLabels(buildTree(flat), (x) => x.name);
		expect(map.get('D')).toBe('A › B › C › D');
		expect(map.get('A')).toBe('A');
	});
});

describe('moveWithinSiblings', () => {
	const sibs = [n('a', null, 1), n('b', null, 2), n('c', null, 3)];

	it('swaps with the next sibling and renumbers all siblings', () => {
		expect(moveWithinSiblings(sibs, 'a', 1)).toEqual([
			{ id: 'b', sort_order: 1 },
			{ id: 'a', sort_order: 2 },
			{ id: 'c', sort_order: 3 }
		]);
	});

	it('does nothing at the ends', () => {
		expect(moveWithinSiblings(sibs, 'a', -1)).toBeNull();
		expect(moveWithinSiblings(sibs, 'c', 1)).toBeNull();
	});

	it('does nothing for an unknown id', () => {
		expect(moveWithinSiblings(sibs, 'zzz', 1)).toBeNull();
	});
});

describe('indentFor', () => {
	it('grows with depth but stops growing so deep trees never run off the screen', () => {
		expect(indentFor(0)).toBe(0);
		expect(indentFor(2)).toBeGreaterThan(indentFor(1));
		expect(indentFor(30)).toBe(indentFor(8));
	});
});
