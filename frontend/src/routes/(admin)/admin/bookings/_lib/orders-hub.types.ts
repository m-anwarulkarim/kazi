import { STATUS_META } from './constants';

export type KindTab =
	| 'all'
	| 'food'
	| 'grocery_mart'
	| 'pharmacy'
	| 'retail'
	| 'group'
	| 'sourcing'
	| 'ride'
	| 'parcel'
	| 'service';

export const KIND_TABS: readonly { id: KindTab; label: string }[] = [
	{ id: 'all', label: 'All' },
	{ id: 'food', label: 'Food' },
	{ id: 'grocery_mart', label: 'Grocery' },
	{ id: 'pharmacy', label: 'Pharmacy' },
	{ id: 'retail', label: 'Retail' },
	{ id: 'group', label: 'Group' },
	{ id: 'sourcing', label: 'Sourcing' },
	{ id: 'ride', label: 'Ride' },
	{ id: 'parcel', label: 'Parcel' },
	{ id: 'service', label: 'Service' }
] as const;

export const STORE_KINDS = new Set<string>(['food', 'order', 'grocery_mart', 'pharmacy', 'retail']);
export const VALID_KINDS = new Set<string>(KIND_TABS.map((t) => t.id));
export const VALID_SORTS = new Set<string>(['newest', 'oldest', 'amount_desc', 'amount_asc', 'sla_wait']);

export interface UnifiedBookingItem {
	kind: string;
	id: string;
	ref: string;
	status: string;
	unified_status: string;
	amount: number;
	currency?: string;
	payment_method?: string;
	payment_status?: string;
	pickup: string;
	dropoff: string;
	order_type: string;
	provider_name?: string;
	requires_rider: boolean;
	awaiting_rider: boolean;
	archived?: boolean;
	created_at: string;
	customer_id?: string | null;
	customer_name: string;
	customer_phone: string;
	driver_id: string | null;
	driver_name: string;
	driver_phone: string;
	merchant_id?: string | null;
	country_code?: string;
	city?: string;
	zone_id?: string | null;
	has_promo?: boolean;
	vertical?: string;
	call_status?: string;
	items_summary?: string;
	item_images?: string[];
	delivery_lat?: number | null;
	delivery_lng?: number | null;
	rider_lat?: number | null;
	rider_lng?: number | null;
	rider_location_updated_at?: string | null;
	share_code?: string;
	member_count?: number;
	max_members?: number;
	bill_split_mode?: string;
	deadline?: string;
	deleted_at?: string;
	origin_country?: string;
	eta_days?: number;
}

export interface OrdersHubSummary {
	food: number;
	grocery_mart?: number;
	pharmacy?: number;
	retail?: number;
	group?: number;
	sourcing?: number;
	ride: number;
	parcel: number;
	service?: number;
	unassigned: number;
	overdue?: number;
	today_total?: number;
	today_revenue?: number;
	today_currency?: string;
}

export interface OrdersHubResponse {
	items: UnifiedBookingItem[];
	total: number;
	limit: number;
	offset: number;
	counts: OrdersHubSummary;
	kind_counts: Record<string, number>;
}

export interface OrdersHubFilters {
	kind: KindTab;
	status: string;
	payment_status: string;
	payment_method: string;
	dispatch_state: string;
	driver_id: string;
	merchant_id: string;
	country_code: string;
	city: string;
	zone_id: string;
	date_from: string;
	date_to: string;
	min_amount: string;
	max_amount: string;
	has_promo: '' | '1' | '0';
	archived: boolean;
	q: string;
	sort: 'newest' | 'oldest' | 'amount_desc' | 'amount_asc' | 'sla_wait';
	page: number;
	limit: number;
}

export interface FilterChip {
	key: keyof OrdersHubFilters;
	label: string;
	value: string;
}

export const KIND_BADGE: Record<string, { label: string; cls: string }> = {
	food: { label: 'Food', cls: 'bg-amber-500/10 text-amber-700 dark:text-amber-300 border-amber-500/25' },
	grocery_mart: { label: 'Grocery', cls: 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 border-emerald-500/25' },
	pharmacy: { label: 'Pharmacy', cls: 'bg-rose-500/10 text-rose-700 dark:text-rose-300 border-rose-500/25' },
	retail: { label: 'Retail', cls: 'bg-sky-500/10 text-sky-700 dark:text-sky-300 border-sky-500/25' },
	group: { label: 'Group', cls: 'bg-violet-500/10 text-violet-700 dark:text-violet-300 border-violet-500/25' },
	sourcing: { label: 'Sourcing', cls: 'bg-cyan-500/10 text-cyan-700 dark:text-cyan-300 border-cyan-500/25' },
	ride: { label: 'Ride', cls: 'bg-blue-500/10 text-blue-700 dark:text-blue-300 border-blue-500/25' },
	parcel: { label: 'Parcel', cls: 'bg-purple-500/10 text-purple-700 dark:text-purple-300 border-purple-500/25' },
	service: { label: 'Service', cls: 'bg-teal-500/10 text-teal-700 dark:text-teal-300 border-teal-500/25' }
};

export function localDateStr(d: Date): string {
	return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}

export function isStoreOrder(row: Pick<UnifiedBookingItem, 'kind'>): boolean {
	return STORE_KINDS.has((row.kind || '').toLowerCase());
}

export function defaultFilters(): OrdersHubFilters {
	return {
		kind: 'all', status: '', payment_status: '', payment_method: '', dispatch_state: '',
		driver_id: '', merchant_id: '', country_code: '', city: '', zone_id: '',
		date_from: '', date_to: '', min_amount: '', max_amount: '', has_promo: '',
		archived: false, q: '', sort: 'newest', page: 1, limit: 30
	};
}

export function toRecordArray(raw: unknown): Record<string, unknown>[] {
	if (Array.isArray(raw)) return raw;
	if (raw && typeof raw === 'object') {
		const obj = raw as Record<string, unknown>;
		for (const k of ['stores', 'merchants', 'drivers', 'zones', 'countries', 'items', 'data']) {
			if (Array.isArray(obj[k])) return obj[k] as Record<string, unknown>[];
		}
	}
	return [];
}

export function hubBadgeFor(row: UnifiedBookingItem) {
	const k = row.kind === 'food' && row.vertical && KIND_BADGE[row.vertical] ? row.vertical : row.kind;
	return KIND_BADGE[k] ?? { label: k || 'Order', cls: 'bg-muted text-foreground border-border' };
}

export function hubStatusLabel(s: string): string {
	const k = (s || '').toLowerCase();
	if (STATUS_META[k]) return STATUS_META[k].en;
	return k.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase()) || '—';
}

export function hubStatusCls(s: string): string {
	const k = (s || '').toLowerCase();
	return STATUS_META[k]?.cls ?? 'bg-slate-500/10 text-slate-700 dark:text-slate-300 border-slate-500/20';
}

export function hubDetailHref(row: UnifiedBookingItem): string {
	if (isStoreOrder(row)) return `/admin/orders/${row.id}`;
	if (row.kind === 'group') return `/admin/group-orders/${row.id}`;
	if (row.kind === 'sourcing') return `/admin/sourcing?tab=orders&q=${encodeURIComponent(row.ref || row.id)}`;
	return `/admin/bookings/${row.kind}/${row.id}`;
}

export function hubWaitMinutes(row: UnifiedBookingItem): number {
	if (!row.awaiting_rider || !row.created_at) return 0;
	const ts = Date.parse(row.created_at);
	return Number.isFinite(ts) ? Math.max(0, Math.floor((Date.now() - ts) / 60000)) : 0;
}

export function hubGroupDeadline(row: UnifiedBookingItem): { text: string; late: boolean } | null {
	if (row.kind !== 'group' || !row.deadline) return null;
	if (!['open', 'locked'].includes((row.status || '').toLowerCase())) return null;
	const mins = Math.round((Date.parse(row.deadline) - Date.now()) / 60000);
	if (!Number.isFinite(mins)) return null;
	if (mins <= 0) return { text: 'Deadline passed', late: true };
	return { text: mins < 60 ? `${mins}m left` : `${Math.floor(mins / 60)}h left`, late: false };
}
