/**
 * Pure helpers for category trees of any depth, shared by the admin category screens.
 * Nothing here touches the network or the DOM, so it is easy to test and safe to reuse.
 */

/** the fields every category-like record has; `children` is filled in by buildTree */
export interface TreeLike {
	id: string;
	parent_id?: string | null;
	name: string;
	sort_order: number;
	children?: unknown[];
}

export interface TreeRow<T> {
	node: T;
	depth: number;
	hasChildren: boolean;
	/** Direct child count for showing a clear "N sub-categories" dropdown pill. */
	childCount: number;
	isOpen: boolean;
	/** Hierarchical 1-based display position (e.g. "1", "1.1", "1.2", "2"). */
	positionPath: string;
}

type Nested<T> = T & { children?: Nested<T>[] };

const byOrderThenName = (a: { sort_order: number; name: string }, b: { sort_order: number; name: string }) =>
	(a.sort_order ?? 0) - (b.sort_order ?? 0) || a.name.localeCompare(b.name);

/**
 * Turns a flat list (each item knows its parent_id) into a tree. Siblings are ordered by sort_order, then name.
 * An item whose parent is missing, or that sits in a parent loop, is kept as a top-level item instead of vanishing.
 */
export function buildTree<T extends Omit<TreeLike, 'children'> & { children?: T[] }>(flat: T[]): Nested<T>[] {
	const copies = new Map<string, Nested<T>>();
	for (const item of flat) copies.set(item.id, { ...item, children: [] } as Nested<T>);

	const roots: Nested<T>[] = [];
	for (const copy of copies.values()) {
		const parent = copy.parent_id ? copies.get(copy.parent_id) : undefined;
		if (parent && parent !== copy) parent.children!.push(copy);
		else roots.push(copy);
	}

	// items in a loop are children of each other and so never became roots: surface one of each loop
	const reachable = new Set<string>();
	const mark = (nodes: Nested<T>[]) => {
		for (const node of nodes) {
			if (reachable.has(node.id)) continue;
			reachable.add(node.id);
			mark(node.children ?? []);
		}
	};
	mark(roots);
	for (const copy of copies.values()) {
		if (reachable.has(copy.id)) continue;
		// cut the loop here: the item becomes a top-level item and stops being its parent's child
		const parent = copy.parent_id ? copies.get(copy.parent_id) : undefined;
		if (parent) parent.children = (parent.children ?? []).filter((c) => c !== copy);
		roots.push(copy);
		mark([copy]);
	}

	const sortDeep = (nodes: Nested<T>[], seen = new Set<string>()) => {
		nodes.sort(byOrderThenName);
		for (const node of nodes) {
			if (seen.has(node.id)) continue;
			seen.add(node.id);
			sortDeep(node.children ?? [], seen);
		}
	};
	sortDeep(roots);
	return roots;
}

/** The rows to draw: a node's children appear only while it is expanded (or when `forceOpen` is true). */
export function flattenVisible<T extends { id: string; children?: T[] }>(
	nodes: T[],
	expanded: ReadonlySet<string>,
	forceOpen = false,
	depth = 0,
	prefix = ''
): TreeRow<T>[] {
	const rows: TreeRow<T>[] = [];
	for (let i = 0; i < nodes.length; i++) {
		const node = nodes[i];
		const childCount = node.children?.length ?? 0;
		const hasChildren = childCount > 0;
		const isOpen = hasChildren && (forceOpen || expanded.has(node.id));
		const positionPath = prefix ? `${prefix}.${i + 1}` : `${i + 1}`;
		rows.push({ node, depth, hasChildren, childCount, isOpen, positionPath });
		if (isOpen) {
			rows.push(...flattenVisible(node.children!, expanded, forceOpen, depth + 1, positionPath));
		}
	}
	return rows;
}

/** A pruned copy of the tree: matching nodes plus all their ancestors, so a hit is shown in context. */
export function filterTree<T extends { children?: T[] }>(nodes: T[], matches: (node: T) => boolean): T[] {
	const out: T[] = [];
	for (const node of nodes) {
		const kids = filterTree(node.children ?? [], matches);
		if (kids.length > 0 || matches(node)) out.push({ ...node, children: kids });
	}
	return out;
}

/** The node's id and the ids of everything under it (a node can never be moved into this set). */
export function descendantIds<T extends { id: string; children?: T[] }>(node: T | undefined): Set<string> {
	const out = new Set<string>();
	const walk = (n: T) => {
		if (out.has(n.id)) return;
		out.add(n.id);
		n.children?.forEach(walk);
	};
	if (node) walk(node);
	return out;
}

/** Ids of every node that has children: exactly what "expand all" has to open. */
export function collectParentIds<T extends { id: string; children?: T[] }>(nodes: T[]): Set<string> {
	const out = new Set<string>();
	const walk = (list: T[]) => {
		for (const n of list) {
			if (n.children?.length) {
				out.add(n.id);
				walk(n.children);
			}
		}
	};
	walk(nodes);
	return out;
}

export function countNodes<T extends { children?: T[] }>(nodes: T[], predicate?: (node: T) => boolean): number {
	let count = 0;
	for (const n of nodes) {
		if (!predicate || predicate(n)) count++;
		count += countNodes(n.children ?? [], predicate);
	}
	return count;
}

/** id -> "Drinks › Cold › Cola": a readable path for pickers where the same name can appear twice. */
export function pathLabels<T extends { id: string; children?: T[] }>(
	nodes: T[],
	label: (node: T) => string,
	separator = ' › '
): Map<string, string> {
	const out = new Map<string, string>();
	const walk = (list: T[], prefix: string) => {
		for (const n of list) {
			const path = prefix ? `${prefix}${separator}${label(n)}` : label(n);
			out.set(n.id, path);
			walk(n.children ?? [], path);
		}
	};
	walk(nodes, '');
	return out;
}

export interface OrderItem {
	id: string;
	sort_order: number;
}

/**
 * Swaps one item with the previous (-1) or next (+1) sibling and returns the new 1..n order of all siblings,
 * ready for a reorder request. Null when there is nothing to move.
 */
export function moveWithinSiblings(
	siblings: { id: string; sort_order: number; name?: string }[],
	id: string,
	delta: -1 | 1
): OrderItem[] | null {
	const list = [...siblings].sort((a, b) => (a.sort_order ?? 0) - (b.sort_order ?? 0) || (a.name ?? '').localeCompare(b.name ?? ''));
	const from = list.findIndex((x) => x.id === id);
	const to = from + delta;
	if (from < 0 || to < 0 || to >= list.length) return null;
	[list[from], list[to]] = [list[to], list[from]];
	return list.map((x, i) => ({ id: x.id, sort_order: i + 1 }));
}

const INDENT_STEP_PX = 22;
const INDENT_MAX_LEVELS = 8;

/** Left indent for a row. It stops growing after a few levels, so a very deep tree never pushes its text off screen. */
export function indentFor(depth: number): number {
	return Math.min(Math.max(depth, 0), INDENT_MAX_LEVELS) * INDENT_STEP_PX;
}
