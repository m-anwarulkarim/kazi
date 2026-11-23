/**
 * Neutral placeholder shown when a merchant or product has no uploaded image.
 * It is clearly a placeholder (grey plate icon), never a stock photo that could be
 * mistaken for the real food or shop.
 */
export const PLACEHOLDER_IMG =
	'data:image/svg+xml;charset=UTF-8,' +
	encodeURIComponent(
		'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 90"><rect width="120" height="90" fill="#e2e8f0"/>' +
			'<circle cx="60" cy="45" r="22" fill="none" stroke="#94a3b8" stroke-width="3"/>' +
			'<circle cx="60" cy="45" r="13" fill="none" stroke="#cbd5e1" stroke-width="2"/>' +
			'<path d="M30 28v16m-4-16v9a4 4 0 0 0 8 0v-9M30 44v18M90 28c-5 3-5 13 0 16v18" fill="none" stroke="#94a3b8" stroke-width="2.5" stroke-linecap="round"/></svg>'
	);

/** First real image URL from the given candidates, or the placeholder. */
export function imageOrPlaceholder(...candidates: Array<string | null | undefined | string[]>): string {
	for (const c of candidates) {
		if (Array.isArray(c)) {
			const first = c.find((x) => typeof x === 'string' && x.trim());
			if (first) return first;
		} else if (typeof c === 'string' && c.trim()) {
			return c;
		}
	}
	return PLACEHOLDER_IMG;
}
