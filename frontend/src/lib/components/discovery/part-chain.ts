/** Which parts are open, in the order they appear on the page. */
export type Part = 'global' | 'collection';

/** A door at the top starts over with that part, or closes it when it is already the first. */
export function pickTop(opened: Part[], part: Part): Part[] {
	return opened[0] === part ? [] : [part];
}

/** The door at the end adds its part below what is already open. */
export function pickNext(opened: Part[], part: Part): Part[] {
	return opened.includes(part) ? opened : [...opened, part];
}

/** Doors still worth showing at the end: only once something is open. */
export function remaining(offered: Part[], opened: Part[]): Part[] {
	return opened.length ? offered.filter((p) => !opened.includes(p)) : [];
}

/** Reads ?show=global or ?show=collection,global; anything else is ignored. */
export function parseOpened(value: string | null | undefined): Part[] {
	const parts = (value ?? '').split(',').filter((p): p is Part => p === 'global' || p === 'collection');
	return [...new Set(parts)];
}
