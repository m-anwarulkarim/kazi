/**
 * Validates a URL for safe use in `<a href>` or `window.open()`.
 * Allows only `https:`, `http:`, and safe same-origin relative paths (`/foo`, `?bar`, `#baz`).
 * Blocks `javascript:`, `data:`, `vbscript:`, protocol-relative `//evil.com`, and control chars.
 */
export function safeHref(raw: string | null | undefined): string | undefined {
	if (!raw) return undefined;
	const trimmed = raw.trim();
	if (!trimmed) return undefined;
	// Strip ASCII control characters & whitespace that browsers ignore inside schemes
	const cleaned = trimmed.replace(/[\u0000-\u001F\u007F]+/g, '');
	if (cleaned.startsWith('/') && !cleaned.startsWith('//')) {
		return cleaned;
	}
	if (cleaned.startsWith('#') || cleaned.startsWith('?')) {
		return cleaned;
	}
	try {
		const parsed = new URL(cleaned);
		if (parsed.protocol === 'https:' || parsed.protocol === 'http:') {
			return parsed.href;
		}
	} catch {
		return undefined;
	}
	return undefined;
}

/**
 * Escapes HTML special characters to prevent XSS before applying safe inline formatting.
 */
export function escapeHtml(raw: string | null | undefined): string {
	if (!raw) return '';
	return raw
		.replace(/&/g, '&amp;')
		.replace(/</g, '&lt;')
		.replace(/>/g, '&gt;')
		.replace(/"/g, '&quot;')
		.replace(/'/g, '&#39;');
}
