import { i18n } from '$lib/i18n/index.svelte.js';
import type { VisitorStats } from './visitors-types';

/* Pure helpers: no I/O. Widgets translate the returned keys. */

export interface Delta {
	text: string;
	positive: boolean;
}

export function delta(cur: number, prev: number | undefined | null): Delta | null {
	if (prev == null || !Number.isFinite(cur) || !Number.isFinite(prev) || prev <= 0) return null;
	const change = ((cur - prev) / prev) * 100;
	if (Math.abs(change) < 0.05) return { text: '0%', positive: true };
	const rounded = Math.round(Math.abs(change) * 10) / 10;
	return { text: `${change > 0 ? '+' : '-'}${rounded}%`, positive: change > 0 };
}

export interface FunnelStep {
	key: 'visit' | 'content' | 'cart' | 'checkout' | 'order';
	value: number;
	/** share of all sessions, 0-100 */
	pct: number;
	/** drop-off from the previous step, 0-100; null for the first step or when not computable */
	drop: number | null;
}

/** Steps 1-4 are sessions that reached the step (cumulative); "order" is orders placed in the range. */
export function funnelSteps(stats: VisitorStats): FunnelStep[] {
	const f = stats.session_funnel ?? { visit: stats.unique_visitors_count, content: 0, cart: 0, checkout: 0 };
	const base = f.visit;
	const raw: [FunnelStep['key'], number][] = [
		['visit', f.visit],
		['content', f.content],
		['cart', f.cart],
		['checkout', f.checkout],
		['order', stats.orders_placed ?? 0]
	];
	return raw.map(([key, value], i) => ({
		key,
		value,
		pct: base > 0 ? Math.min(100, (value / base) * 100) : 0,
		drop: i === 0 || raw[i - 1][1] <= 0 ? null : Math.max(0, Math.min(100, (1 - value / raw[i - 1][1]) * 100))
	}));
}

/** The step with the largest drop-off (ignores steps with no baseline). */
export function biggestDrop(steps: FunnelStep[]): FunnelStep | null {
	let worst: FunnelStep | null = null;
	for (const s of steps) if (s.drop != null && s.drop > 0 && (!worst || s.drop > (worst.drop ?? 0))) worst = s;
	return worst;
}

/** 1:05 style, with locale digits. */
export function formatDuration(sec: number): string {
	if (!Number.isFinite(sec) || sec <= 0) return '0:00';
	const m = Math.floor(sec / 60);
	const s = Math.round(sec % 60);
	const two = new Intl.NumberFormat(i18n.locale, { minimumIntegerDigits: 2, useGrouping: false });
	return `${new Intl.NumberFormat(i18n.locale).format(m)}:${two.format(s)}`;
}

/** 103.4.***.*** / 2001:db8:****: display mask; the full value stays in the data. */
export function maskIp(ip: string): string {
	if (!ip) return '';
	if (ip.includes(':')) {
		const parts = ip.split(':');
		return parts.slice(0, 2).join(':') + ':****';
	}
	const p = ip.split('.');
	return p.length === 4 ? `${p[0]}.${p[1]}.***.***` : ip;
}

export const DEVICE_COLORS = { desktop: '#5b8cff', mobile: '#22d3ee', tablet: '#f59e0b' } as const;
export const SOURCE_PALETTE = ['#6d5dfc', '#06b6d4', '#f59e0b', '#10b981', '#f472b6', '#94a3b8'];
