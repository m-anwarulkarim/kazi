import type { RecentOrder, SalesPoint, StatusCount } from './dashboard-types';

/* Pure derivations from the overview payload. No I/O and no i18n here, so they are trivially
 * testable; the widgets turn the returned keys into translated labels. */

export const PIPELINE_ORDER = ['pending', 'preparing', 'ready', 'on_the_way', 'delivered', 'cancelled'] as const;

export function pipelineSegments(breakdown: StatusCount[] | undefined) {
	const byKey = new Map((breakdown ?? []).map((s) => [s.status, s]));
	return PIPELINE_ORDER.map((key) => ({
		key,
		value: byKey.get(key)?.count ?? 0,
		color: byKey.get(key)?.color ?? '#94a3b8'
	}));
}

export function deliverySuccess(breakdown: StatusCount[] | undefined) {
	const seg = pipelineSegments(breakdown);
	const get = (k: string) => seg.find((s) => s.key === k)?.value ?? 0;
	const delivered = get('delivered');
	const cancelled = get('cancelled');
	const active = seg.reduce((n, s) => (s.key === 'delivered' || s.key === 'cancelled' ? n : n + s.value), 0);
	const closed = delivered + cancelled;
	return { rate: closed > 0 ? (delivered / closed) * 100 : null, delivered, cancelled, active };
}

export interface Delta {
	text: string;
	positive: boolean;
}

function pct(cur: number, prev: number): Delta | null {
	if (!Number.isFinite(cur) || !Number.isFinite(prev) || prev <= 0) return null;
	const change = ((cur - prev) / prev) * 100;
	const rounded = Math.round(Math.abs(change) * 10) / 10;
	return { text: `${change >= 0 ? '+' : '-'}${rounded}%`, positive: change >= 0 };
}

/** Today vs yesterday from the last two points of the 7-day trend. */
export function todayStats(trend: SalesPoint[] | undefined) {
	const pts = trend ?? [];
	const today = pts[pts.length - 1];
	const prev = pts[pts.length - 2];
	const sales = today?.sales ?? 0;
	const orders = today?.orders ?? 0;
	return {
		sales,
		orders,
		aov: orders > 0 ? sales / orders : 0,
		salesDelta: today && prev ? pct(sales, prev.sales) : null,
		ordersDelta: today && prev ? pct(orders, prev.orders) : null,
		salesSeries: pts.map((p) => p.sales),
		ordersSeries: pts.map((p) => p.orders)
	};
}

const PAYMENT_KEYS = ['cod', 'bkash', 'nagad', 'rocket', 'card', 'wallet'] as const;

export function normalizePayment(method: string | undefined): string {
	const m = (method || '').toLowerCase();
	if (m.includes('bkash')) return 'bkash';
	if (m.includes('nagad')) return 'nagad';
	if (m.includes('rocket')) return 'rocket';
	if (m.includes('wallet')) return 'wallet';
	if (m.includes('card') || m.includes('visa') || m.includes('master')) return 'card';
	if (m.includes('cod') || m.includes('cash')) return 'cod';
	return 'other';
}

export function paymentMix(orders: RecentOrder[] | undefined) {
	const counts = new Map<string, number>();
	for (const o of orders ?? []) {
		const k = normalizePayment(o.payment_method);
		counts.set(k, (counts.get(k) ?? 0) + 1);
	}
	return [...PAYMENT_KEYS, 'other'].map((key) => ({ key, value: counts.get(key) ?? 0 })).filter((s) => s.value > 0);
}

export function topStores(orders: RecentOrder[] | undefined, limit = 4) {
	const agg = new Map<string, { name: string; orders: number; total: number }>();
	for (const o of orders ?? []) {
		const name = (o.restaurant_name || o.merchant_name || '').trim();
		if (!name) continue;
		const row = agg.get(name) ?? { name, orders: 0, total: 0 };
		row.orders += 1;
		row.total += o.grand_total ?? o.total_amount ?? 0;
		agg.set(name, row);
	}
	return [...agg.values()].sort((a, b) => b.orders - a.orders || b.total - a.total).slice(0, limit);
}
