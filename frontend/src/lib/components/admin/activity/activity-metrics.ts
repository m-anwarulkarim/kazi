import { csvCell } from '$lib/utils/csv';
import type { ActivityLog, ActivitySummary, TimelinePoint } from './activity-types';

/* Pure helpers: no I/O, no i18n (widgets translate the returned keys). */

export interface Delta {
	text: string;
	positive: boolean;
}

/** Percentage change vs the previous period. null when there is no baseline to compare with. */
export function delta(cur: number, prev: number | undefined | null, invert = false): Delta | null {
	if (prev == null || !Number.isFinite(cur) || !Number.isFinite(prev) || prev <= 0) return null;
	const change = ((cur - prev) / prev) * 100;
	if (Math.abs(change) < 0.05) return { text: '0%', positive: true };
	const rounded = Math.round(Math.abs(change) * 10) / 10;
	const up = change > 0;
	return { text: `${up ? '+' : '-'}${rounded}%`, positive: invert ? !up : up };
}

export function series(points: TimelinePoint[], key: 'orders' | 'activities' | 'revenue'): number[] {
	return points.map((p) => p[key] ?? 0);
}

export interface FunnelStep {
	key: 'created' | 'confirmed' | 'delivered';
	value: number;
	/** share of the first step, 0-100 */
	pct: number;
	/** drop-off from the previous step, 0-100 (null for the first step) */
	drop: number | null;
}

export function funnel(s: ActivitySummary): FunnelStep[] {
	const base = s.orders_created;
	const steps: [FunnelStep['key'], number][] = [
		['created', s.orders_created],
		['confirmed', s.orders_confirmed],
		['delivered', s.orders_delivered]
	];
	return steps.map(([key, value], i) => ({
		key,
		value,
		pct: base > 0 ? Math.min(100, (value / base) * 100) : 0,
		drop: i === 0 ? null : steps[i - 1][1] > 0 ? Math.max(0, (1 - value / steps[i - 1][1]) * 100) : null
	}));
}

export const ENTITY_TYPES = ['ORDER', 'CALL', 'COURIER', 'SECURITY', 'BOT_POLICY', 'PRODUCT', 'CATALOG', 'OTHER'] as const;

export const ENTITY_COLORS: Record<string, string> = {
	ORDER: '#5b8cff',
	CALL: '#a78bfa',
	COURIER: '#22d3ee',
	SECURITY: '#fb7185',
	BOT_POLICY: '#f472b6',
	PRODUCT: '#fbbf24',
	CATALOG: '#f59e0b',
	OTHER: '#94a3b8'
};

export const entityColor = (type: string) => ENTITY_COLORS[(type || 'OTHER').toUpperCase()] ?? ENTITY_COLORS.OTHER;

const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/** Internal link for an activity row. Always a same-origin path. */
export function entityHref(item: Pick<ActivityLog, 'entity_type' | 'entity_id'>): string {
	const et = (item.entity_type || '').toUpperCase();
	const isUuid = UUID_RE.test(item.entity_id || '');
	if (et === 'ORDER' || et === 'CALL') return isUuid ? `/admin/orders/${item.entity_id}` : '/admin/orders';
	if (et === 'COURIER') return isUuid ? `/admin/orders/${item.entity_id}` : '/admin/courier-hub';
	if (et === 'SECURITY') return '/admin/security/ip-block';
	if (et === 'BOT_POLICY') return '/admin/bot-activity';
	if (et === 'PRODUCT' || et === 'CATALOG') return '/admin/catalog/products';
	return '/admin/audit-logs';
}

export type DayBucket = 'today' | 'yesterday' | 'earlier';

export interface DayGroup {
	/** YYYY-MM-DD in the viewer's timezone */
	key: string;
	bucket: DayBucket;
	date: Date;
	items: ActivityLog[];
}

const dayKey = (d: Date) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;

/** Groups an already time-sorted feed by local calendar day, preserving order. */
export function groupByDay(items: ActivityLog[], now = new Date()): DayGroup[] {
	const todayKey = dayKey(now);
	const y = new Date(now);
	y.setDate(y.getDate() - 1);
	const yKey = dayKey(y);
	const groups: DayGroup[] = [];
	const index = new Map<string, DayGroup>();
	for (const it of items) {
		const d = new Date(it.created_at);
		if (Number.isNaN(d.getTime())) continue;
		const key = dayKey(d);
		let g = index.get(key);
		if (!g) {
			g = { key, bucket: key === todayKey ? 'today' : key === yKey ? 'yesterday' : 'earlier', date: d, items: [] };
			index.set(key, g);
			groups.push(g);
		}
		g.items.push(it);
	}
	return groups;
}

export function toCsv(rows: ActivityLog[]): string {
	const head = ['time', 'user', 'role', 'action', 'details', 'type', 'entity_id', 'ip'];
	const lines = rows.map((r) => [r.created_at, r.user_name, r.user_role, r.action, r.details, r.entity_type, r.entity_id, r.ip_address].map(csvCell).join(','));
	return '﻿' + [head.map(csvCell).join(','), ...lines].join('\r\n');
}
