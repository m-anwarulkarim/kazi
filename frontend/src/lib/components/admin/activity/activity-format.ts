import { i18n, t } from '$lib/i18n/index.svelte.js';

/** Locale-aware relative time ("5 minutes ago") with no hard-coded words. Falls back to a date after a week. */
export function relativeTime(iso: string, now = Date.now()): string {
	const ts = new Date(iso).getTime();
	if (!iso || Number.isNaN(ts)) return '—';
	const sec = Math.round((ts - now) / 1000);
	const abs = Math.abs(sec);
	if (abs < 60) return t('admin_courier_just_now');
	const rtf = new Intl.RelativeTimeFormat(i18n.locale, { numeric: 'auto', style: 'short' });
	if (abs < 3600) return rtf.format(Math.round(sec / 60), 'minute');
	if (abs < 86400) return rtf.format(Math.round(sec / 3600), 'hour');
	if (abs < 7 * 86400) return rtf.format(Math.round(sec / 86400), 'day');
	return new Intl.DateTimeFormat(i18n.locale, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }).format(ts);
}

export const absoluteTime = (iso: string) => {
	const d = new Date(iso);
	return Number.isNaN(d.getTime()) ? '' : new Intl.DateTimeFormat(i18n.locale, { dateStyle: 'medium', timeStyle: 'short' }).format(d);
};

/** DB-supplied badge classes are only used when every token looks like a utility class. */
export function safeBadgeClass(cls: string | undefined): string {
	const fallback = 'bg-slate-100 text-slate-600 border-slate-200';
	if (!cls) return fallback;
	return cls.split(/\s+/).every((tok) => /^[a-z0-9:/\-[\]#.%]+$/i.test(tok)) ? cls : fallback;
}

const KNOWN_TYPES = new Set(['ORDER', 'CALL', 'COURIER', 'SECURITY', 'BOT_POLICY', 'PRODUCT', 'CATALOG', 'OTHER']);

/** Translated label for an entity type; unknown types from the API fall back to a readable form. */
export function typeLabel(type: string): string {
	const k = (type || 'OTHER').toUpperCase();
	if (KNOWN_TYPES.has(k)) return t(`act_type_${k.toLowerCase()}`);
	const s = k.replace(/_/g, ' ').toLowerCase();
	return s.charAt(0).toUpperCase() + s.slice(1);
}
