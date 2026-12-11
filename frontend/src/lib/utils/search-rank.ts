/**
 * Ranks filtered items by relevance to `query`:
 *   0 = exact prefix match (`startsWith(q)`) on the primary label
 *   1 = word-boundary prefix match (`" " + q`) on any field
 *   2 = general substring match (`includes(q)`)
 * Preserves relative order within the same tier.
 */
export function rankPrefixFirst<T>(
	items: T[],
	query: string,
	getFields: (item: T) => Array<string | null | undefined>
): T[] {
	const q = query.trim().toLowerCase();
	if (!q || items.length <= 1) return items;

	const score = (item: T): number => {
		const fields = getFields(item);
		let best = 3;
		for (let i = 0; i < fields.length; i++) {
			const val = (fields[i] || '').trim().toLowerCase();
			if (!val) continue;
			if (val.startsWith(q)) {
				// Primary field exact prefix wins over secondary field prefix
				return i === 0 ? 0 : Math.min(best, 1);
			}
			if (val.includes(' ' + q) || val.includes('-' + q) || val.includes('_' + q)) {
				best = Math.min(best, 1);
			} else if (val.includes(q)) {
				best = Math.min(best, 2);
			}
		}
		return best;
	};

	return [...items].sort((a, b) => score(a) - score(b));
}
