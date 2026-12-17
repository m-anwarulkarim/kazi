/**
 * Remembers the last list a home rail showed, so a reload paints it at once and refreshes quietly
 * instead of starting from an empty skeleton. Public, non-personal lists only: the key carries the
 * visitor, country and place, so nobody is ever shown another visitor's or area's list.
 */

const PREFIX = 'kazi_rail:';
const MAX_AGE_MS = 10 * 60_000;
const MAX_ENTRIES = 12;

interface Entry<T> {
	at: number;
	items: T[];
}

/** About 110 m: enough to keep nearby lists, and a GPS wobble stops causing refetches. */
export const roundCoord = (value: number): string => (Number.isFinite(value) ? value.toFixed(3) : '');

export function railKey(parts: Array<string | number | undefined | null>): string {
	return PREFIX + parts.map((p) => String(p ?? '')).join('|');
}

function store(): Storage | null {
	try {
		return typeof localStorage === 'undefined' ? null : localStorage;
	} catch {
		return null; // private mode or blocked storage
	}
}

export function readRail<T>(key: string, now = Date.now()): T[] | null {
	const s = store();
	if (!s) return null;
	try {
		const entry = JSON.parse(s.getItem(key) ?? 'null') as Entry<T> | null;
		return entry && Array.isArray(entry.items) && now - entry.at <= MAX_AGE_MS ? entry.items : null;
	} catch {
		return null;
	}
}

export function writeRail<T>(key: string, items: T[], now = Date.now()): void {
	const s = store();
	if (!s || !items.length) return;
	try {
		s.setItem(key, JSON.stringify({ at: now, items } satisfies Entry<T>));
		prune(s);
	} catch {
		// storage full: the page works the same, just without the instant paint next time
	}
}

function prune(s: Storage): void {
	const rails: Array<{ key: string; at: number }> = [];
	for (let i = 0; i < s.length; i++) {
		const key = s.key(i);
		if (!key?.startsWith(PREFIX)) continue;
		try {
			rails.push({ key, at: JSON.parse(s.getItem(key) ?? '{}').at ?? 0 });
		} catch {
			rails.push({ key, at: 0 });
		}
	}
	rails
		.sort((a, b) => b.at - a.at)
		.slice(MAX_ENTRIES)
		.forEach((r) => s.removeItem(r.key));
}
