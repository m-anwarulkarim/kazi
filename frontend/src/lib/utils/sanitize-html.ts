/**
 * Minimal defense-in-depth sanitizer for admin-authored blog HTML.
 * Strips script/style/iframe/object/embed blocks, inline event handlers and
 * javascript:/data: URLs. Blog content can only be written by admins, so this
 * is a safety net, not a substitute for a full sanitizer like DOMPurify if
 * untrusted users are ever allowed to author posts.
 */
export function sanitizeHtml(input: string): string {
	if (!input) return '';
	return input
		.replace(/<\s*(script|style|iframe|object|embed|link|meta|base|form)\b[\s\S]*?<\s*\/\s*\1\s*>/gi, '')
		.replace(/<\s*(script|style|iframe|object|embed|link|meta|base|form)\b[^>]*>/gi, '')
		.replace(/\son[a-z]+\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)/gi, '')
		.replace(/\s(href|src|xlink:href|formaction)\s*=\s*("|')\s*(javascript|data|vbscript):[^"']*\2/gi, ' $1=$2#$2');
}
