import { tick } from 'svelte';

export type FieldErrors = Record<string, string>;

/**
 * Returns Tailwind classes that visibly highlight a field or card in red when it has an error.
 */
export function fieldErrorClass(hasError: boolean): string {
	return hasError
		? 'border-red-500 ring-2 ring-red-500/20 focus-visible:ring-red-500 focus:border-red-500'
		: '';
}

/**
 * Strips or replaces raw database/SQL technical errors so users never see cryptic SQLSTATE messages.
 */
export function sanitizeErrorMessage(raw: string | undefined | null, fallback = 'Something went wrong. Please try again.'): string {
	const msg = (raw || '').trim();
	if (!msg) return fallback;
	if (/SQLSTATE|current transaction is aborted|violates foreign key|relation\s+"|pq:|syntax error at or near|column\s+"[^"]+"\s+of relation/i.test(msg)) {
		return fallback;
	}
	return msg;
}

/**
 * Maps a backend error message to a specific form field using ordered regex patterns.
 * Returns `{ field, message }` if matched, or `null` if no field matched.
 */
export function mapApiErrorToField(
	rawMessage: string,
	fieldHints: Record<string, RegExp>
): { field: string; message: string } | null {
	const msg = (rawMessage || '').trim();
	if (!msg) return null;
	for (const [field, pattern] of Object.entries(fieldHints)) {
		if (pattern.test(msg)) {
			return { field, message: msg };
		}
	}
	return null;
}

/**
 * Smooth-scrolls to the first invalid field (matching `[data-field="<key>"]` or `#<key>`)
 * and focuses the first focusable control inside it so the user immediately sees what to fix.
 */
export async function scrollToFirstError(
	errors: FieldErrors,
	fieldOrder?: string[]
): Promise<void> {
	const keys = fieldOrder
		? fieldOrder.filter((k) => Boolean(errors[k]))
		: Object.keys(errors).filter((k) => Boolean(errors[k]));
	const fallbackKeys = Object.keys(errors).filter((k) => Boolean(errors[k]));
	const targetKey = keys[0] ?? fallbackKeys[0];
	if (!targetKey || typeof document === 'undefined') return;

	await tick();

	const el =
		document.querySelector<HTMLElement>(`[data-field="${CSS.escape(targetKey)}"]`) ??
		document.getElementById(targetKey);
	if (!el) return;

	el.scrollIntoView({ behavior: 'smooth', block: 'center' });

	const focusable = el.matches('input, select, textarea, button, [tabindex]')
		? el
		: el.querySelector<HTMLElement>(
				'input:not([type="hidden"]):not([disabled]), select:not([disabled]), textarea:not([disabled]), button:not([disabled])'
			);
	if (focusable) {
		setTimeout(() => focusable.focus({ preventScroll: true }), 260);
	}
}
