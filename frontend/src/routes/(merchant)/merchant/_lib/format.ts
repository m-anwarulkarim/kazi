/**
 * Shared formatting helpers for the merchant portal (dashboard, orders, KDS, ...).
 *
 * - Money helpers NEVER hide minor units: decimals appear when needed.
 * - Time helpers use the active country's IANA timezone so "today" is consistent across devices.
 * - `tr`, `splitBilingual` and `errorText` implement the "<English> | <Bengali>" message convention
 *   that the backend uses for every merchant-facing string.
 */
import { ApiError } from '$lib/api';
import { i18n, formatNumber, formatPrice, t } from '$lib/i18n/index.svelte.js';
import { country } from '$lib/stores/country.svelte';
import {
	resolveActiveTimezone,
	formatTimeInCountryTz,
	formatDateTimeInCountryTz
} from '$lib/utils/country-time';

export const getActiveTimezone = () => resolveActiveTimezone(i18n.timezone);

/** Inline bilingual picker: `t('accept_job')`. Reactive because it reads `i18n.isBangla`. */
export function tr(en: string, bn: string): string {
	return i18n.isBangla ? bn : en;
}

/** Coerce anything numeric-ish (string, null, undefined) to a finite number. */
export function toNum(v: unknown, fallback = 0): number {
	const n = typeof v === 'number' ? v : Number(v);
	return Number.isFinite(n) ? n : fallback;
}

/** Pick the matching half of an "English | Bengali" message. Messages without ` | ` are returned as-is. */
export function splitBilingual(message: string | undefined | null, bn = i18n.isBangla): string {
	if (!message) return '';
	const idx = message.indexOf(' | ');
	if (idx < 0) return message;
	const en = message.slice(0, idx).trim();
	const bnPart = message.slice(idx + 3).trim();
	return (bn ? bnPart || en : en || bnPart) || message;
}

/** Friendly text for any thrown value: ApiError -> localized backend message, else `fallback`. */
export function errorText(err: unknown, fallback: string): string {
	if (err instanceof ApiError) {
		if (err.status === 0) {
			return t('could_not_reach_the_server_check_your_internet');
		}
		const msg = splitBilingual(err.message);
		if (msg && !msg.includes('[object') && !/^Request failed \(\d+\)$/.test(msg)) return msg;
	}
	return fallback;
}

/** Machine code of an ApiError (`err.code`), or undefined. */
export function errorCode(err: unknown): string | undefined {
	return err instanceof ApiError ? err.code : undefined;
}

// ---------------------------------------------------------------- money

/** Round a major-unit currency amount to 2 decimal places (avoids 19.989999 artifacts). */
export function roundBdt(amount: number): number {
	return Math.round(toNum(amount) * 100) / 100;
}

/** Formats a major-unit amount in the active currency (or explicit sourceCurrency) via `formatPrice`. */
export function formatMoney(amount: unknown, currency?: string): string {
	const v = roundBdt(toNum(amount));
	const cur = currency || i18n.currency || country.current.currency;
	return formatPrice(v, cur);
}

/** Same as `formatMoney` for an amount stored in minor units (paisa/pence/cents). */
export function formatPaisa(paisa: unknown, currency?: string): string {
	return formatMoney(toNum(paisa) / 100, currency);
}

// ---------------------------------------------------------------- time (active country timezone)

/** "YYYY-MM-DD" of the given instant in the active country's timezone. */
export function dhakaDateKey(d: Date | string | number = new Date()): string {
	return new Date(d).toLocaleDateString('en-CA', { timeZone: resolveActiveTimezone() });
}

/** "09:41 PM" style clock time in the active country's timezone, locale-aware digits. */
export function formatDhakaTime(iso: string | undefined | null): string {
	return formatTimeInCountryTz(iso, i18n.intlLocale);
}

/** "20 Nov, 09:41 PM" in the active country's timezone. */
export function formatDhakaDateTime(iso: string | undefined | null): string {
	return formatDateTimeInCountryTz(iso, i18n.intlLocale);
}

/** Whole minutes an order has been waiting since `createdAt` (never negative). `now` is epoch ms. */
export function waitingMinutes(createdAt: string | undefined | null, now: number = Date.now()): number {
	if (!createdAt) return 0;
	const t = new Date(createdAt).getTime();
	if (Number.isNaN(t)) return 0;
	return Math.max(0, Math.floor((now - t) / 60000));
}

/** Seconds left until `iso` (negative once passed); null when `iso` is missing/invalid. */
export function secondsUntil(iso: string | undefined | null, now: number = Date.now()): number | null {
	if (!iso) return null;
	const t = new Date(iso).getTime();
	if (Number.isNaN(t)) return null;
	return Math.floor((t - now) / 1000);
}

/** 125 -> "2:05" (locale digits). */
export function formatMmSs(totalSeconds: number): string {
	const s = Math.max(0, Math.floor(totalSeconds));
	const m = Math.floor(s / 60);
	const r = s % 60;
	return formatNumber(`${m}:${String(r).padStart(2, '0')}`);
}

/** "5 min". */
export function formatMinutes(min: number): string {
	return t('ui_min', { p0: min });
}

/** Relative age text for the live indicator: "5s ago" / "2m ago". */
export function formatAge(seconds: number): string {
	if (seconds < 60) return t('ui_s_ago', { p0: seconds });
	const m = Math.floor(seconds / 60);
	return t('ui_m_ago', { p0: m });
}
