import { country } from '$lib/stores/country.svelte';

export type GreetingKey = 'dash_greet_morning' | 'dash_greet_afternoon' | 'dash_greet_evening';

/**
 * Resolves a safe IANA timezone for formatting.
 * Guardrail: When "All Countries" (`ALL`) is active or timezone is empty/invalid,
 * falls back cleanly to the browser's resolved IANA timezone or 'UTC' so
 * `Intl.DateTimeFormat` never throws a RangeError.
 */
export function resolveActiveTimezone(explicitTz?: string | null): string {
	const browserTz =
		typeof Intl !== 'undefined'
			? Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
			: 'UTC';

	const isAll = (country.code || '').toUpperCase() === 'ALL';
	const candidate = (explicitTz || (!isAll ? country.current?.timezone : '') || browserTz || 'UTC').trim();

	try {
		new Intl.DateTimeFormat('en-US', { timeZone: candidate });
		return candidate;
	} catch {
		return browserTz || 'UTC';
	}
}

/**
 * Returns the time-of-day greeting key in the active country's IANA timezone.
 * Guardrail: Uses `hourCycle: 'h23'` so midnight always formats as `0` (never `24`).
 */
export function getGreetingKeyForTimezone(tz?: string | null, now: Date = new Date()): GreetingKey {
	const safeTz = resolveActiveTimezone(tz);
	try {
		const parts = new Intl.DateTimeFormat('en-US', {
			hour: 'numeric',
			hourCycle: 'h23',
			timeZone: safeTz
		}).formatToParts(now);
		const hourPart = parts.find((p) => p.type === 'hour')?.value ?? '12';
		const hour = Number.parseInt(hourPart, 10);
		if (Number.isFinite(hour)) {
			const h = hour % 24;
			return h < 12 ? 'dash_greet_morning' : h < 18 ? 'dash_greet_afternoon' : 'dash_greet_evening';
		}
	} catch {
		// Fall back below
	}
	const fallbackH = now.getHours();
	return fallbackH < 12 ? 'dash_greet_morning' : fallbackH < 18 ? 'dash_greet_afternoon' : 'dash_greet_evening';
}

/**
 * Formats a time string (HH:MM) in the active country's IANA timezone.
 */
export function formatTimeInCountryTz(
	input: Date | string | number | null | undefined,
	locale: string = 'en-US',
	tz?: string | null
): string {
	if (!input) return '';
	const d = input instanceof Date ? input : new Date(input);
	if (Number.isNaN(d.getTime())) return '';
	const safeTz = resolveActiveTimezone(tz);
	try {
		return d.toLocaleTimeString(locale, {
			hour: '2-digit',
			minute: '2-digit',
			timeZone: safeTz
		});
	} catch {
		return d.toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit' });
	}
}

/**
 * Formats a full date + time string in the active country's IANA timezone.
 */
export function formatDateTimeInCountryTz(
	input: Date | string | number | null | undefined,
	locale: string = 'en-US',
	tz?: string | null
): string {
	if (!input) return '';
	const d = input instanceof Date ? input : new Date(input);
	if (Number.isNaN(d.getTime())) return '';
	const safeTz = resolveActiveTimezone(tz);
	try {
		return d.toLocaleString(locale, {
			year: 'numeric',
			month: 'short',
			day: '2-digit',
			hour: '2-digit',
			minute: '2-digit',
			timeZone: safeTz
		});
	} catch {
		return d.toLocaleString(locale);
	}
}
