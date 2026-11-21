import { api } from '$lib/api';
import { i18n } from '$lib/i18n/index.svelte.js';
import { tr } from '../_lib/format';

export interface InventoryItem {
	id: string;
	name: string;
	name_bn?: string;
	category_name?: string;
	category_name_bn?: string;
	price: number;
	stock_quantity: number;
	track_stock: boolean;
	is_available: boolean;
	updated_at?: string;
}

export interface InventoryOverview {
	items: InventoryItem[];
	low_stock_threshold: number;
}

export interface StockLog {
	id: string;
	product_id: string;
	change_qty: number;
	reason: string;
	reference_id?: string | null;
	notes?: string | null;
	created_at: string;
}

export type StockReason = 'restock' | 'manual' | 'return' | 'expiry';

export interface StockPayload {
	product_id: string;
	change_qty?: number;
	set_qty?: number;
	track_stock?: boolean;
	reason?: StockReason;
	notes?: string;
}

export interface StockResult {
	product_id: string;
	stock_quantity: number;
	track_stock: boolean;
	is_available: boolean;
	change_qty: number;
}

export type StockFilter = 'all' | 'low' | 'oos' | 'untracked';
export type SortKey = 'name' | 'stock_asc' | 'stock_desc' | 'recent';

export function itemName(item: InventoryItem): string {
	return i18n.isBangla ? item.name_bn || item.name : item.name || item.name_bn || '';
}

export function itemCategory(item: InventoryItem): string {
	return i18n.isBangla
		? item.category_name_bn || item.category_name || ''
		: item.category_name || item.category_name_bn || '';
}

export function isOos(item: InventoryItem): boolean {
	return !item.is_available || (item.track_stock && item.stock_quantity <= 0);
}

export function isLow(item: InventoryItem, threshold: number): boolean {
	return item.track_stock && item.stock_quantity > 0 && item.stock_quantity <= threshold;
}

export const REASONS: StockReason[] = ['restock', 'manual', 'return', 'expiry'];

export function reasonLabel(r: string): string {
	switch (r) {
		case 'restock':
			return tr('Restock', 'রিস্টক');
		case 'manual':
			return tr('Manual adjustment', 'ম্যানুয়াল সমন্বয়');
		case 'return':
			return tr('Return', 'রিটার্ন');
		case 'expiry':
			return tr('Expired / spoilage', 'মেয়াদ উত্তীর্ণ / নষ্ট');
		case 'order':
			return tr('Customer order', 'কাস্টমার অর্ডার');
		default:
			return r;
	}
}

export function reasonBadgeClass(r: string): string {
	switch (r) {
		case 'restock':
			return 'bg-emerald-100 text-emerald-700 border-emerald-200';
		case 'order':
			return 'bg-violet-100 text-[#5B4DFF] border-violet-200';
		case 'return':
			return 'bg-sky-100 text-sky-700 border-sky-200';
		case 'expiry':
			return 'bg-rose-100 text-rose-700 border-rose-200';
		default:
			return 'bg-slate-100 text-slate-700 border-slate-200';
	}
}

export function errMsg(err: unknown, fallback: string): string {
	return err instanceof Error && err.message ? err.message : fallback;
}

export async function fetchInventory(): Promise<InventoryOverview> {
	const res = await api.get<InventoryOverview>('/restaurants/my/inventory/items');
	if (!res.success || !res.data) {
		throw new Error(res.error || res.message || tr('Failed to load inventory', 'স্টক তথ্য লোড ব্যর্থ'));
	}
	return {
		items: Array.isArray(res.data.items) ? res.data.items : [],
		low_stock_threshold: res.data.low_stock_threshold ?? 5
	};
}

export async function fetchLogs(productId: string): Promise<StockLog[]> {
	const res = await api.get<StockLog[]>(`/restaurants/my/inventory/logs/${productId}?limit=25`);
	if (!res.success) {
		throw new Error(res.error || res.message || tr('Failed to load stock history', 'লগ লোড করতে সমস্যা'));
	}
	return Array.isArray(res.data) ? res.data : [];
}

/** Posts one stock change. Throws with a readable message on failure. */
export async function postStock(payload: StockPayload): Promise<StockResult | null> {
	const res = await api.post<StockResult>('/restaurants/my/inventory/stock', payload);
	if (!res.success) {
		throw new Error(res.error || res.message || tr('Stock update failed', 'স্টক আপডেট ব্যর্থ'));
	}
	return res.data ?? null;
}

export async function putThreshold(value: number): Promise<void> {
	const res = await api.put('/restaurants/my/inventory/threshold', { low_stock_threshold: value });
	if (!res.success) {
		throw new Error(res.error || res.message || tr('Failed to save threshold', 'থ্রেশহোল্ড সেভ ব্যর্থ'));
	}
}
