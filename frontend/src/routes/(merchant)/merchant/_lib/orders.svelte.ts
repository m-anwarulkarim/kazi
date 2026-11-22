/**
 * Merchant order store + actions shared by the dashboard, the orders page and (stream F2) the KDS.
 *
 *  - `MerchantOrderStore`  : polls orders (recent history + active list merged, deduplicated by id),
 *                            normalises them, exposes derived groups/counts, detects NEW orders
 *                            (chime + toast through `sound`).
 *  - `OrderActions`        : every mutation (accept / reject / start cooking / mark ready / mark collected /
 *                            dispatch rider) with busy tracking, typed results, friendly bilingual toasts,
 *                            and the dialog state for "accept" and "reject" (rendered by `OrderDialogs.svelte`).
 *  - `TodaySummaryStore`   : `GET /restaurants/my/today-summary` (net earnings etc.) with its own poller.
 *  - pure helpers          : `normalizeOrderStatus`, `isActiveStatus`, `orderFlags`, `statusLabel`.
 *
 * Statuses are kept in the project's UPPER_CASE form (PLACED, ACCEPTED_BY_RESTAURANT, PREPARING,
 * READY_FOR_PICKUP, PICKED_UP, ON_THE_WAY, DELIVERED, CANCELLED, REFUNDED); the raw backend value
 * stays available as `raw_status`. `on_the_way` is NOT collapsed into PICKED_UP any more.
 */
import { toast } from 'svelte-sonner';
import { api, ApiError } from '$lib/api';
import { i18n } from '$lib/i18n/index.svelte.js';
import { Poller } from './poller.svelte';
import { sound } from './sound.svelte';
import { errorCode, errorText, toNum, tr } from './format';
import { merchantStore } from './merchant.svelte';
import { generateKOT } from '$lib/components/print/kot-template';
import { generateReceipt } from '$lib/components/print/receipt-template';
import { silentAutoPrint } from '$lib/utils/print';

// ---------------------------------------------------------------- types

export type OrderStatus =
	| 'PLACED'
	| 'NEGOTIATING'
	| 'ACCEPTED_BY_RESTAURANT'
	| 'PREPARING'
	| 'READY_FOR_PICKUP'
	| 'PICKED_UP'
	| 'ON_THE_WAY'
	| 'DELIVERED'
	| 'CANCELLED'
	| 'REFUNDED';

export type OrderType = 'delivery' | 'pickup' | 'dine_in' | 'scheduled';

export interface MerchantOrderItem {
	id: string;
	item_name: string;
	quantity: number;
	unit_price: number;
	total_price: number;
	notes?: string;
	addons?: Array<{ id?: string; addon_name?: string; name?: string; price?: number }>;
	image_url?: string;
}

export interface MerchantOrder {
	id: string;
	order_number: string;
	status: OrderStatus;
	/** backend value, lowercase (pending, confirmed, ...) */
	raw_status: string;
	order_type: OrderType;
	/** delivery/scheduled need a rider; pickup/dine_in never do */
	requires_rider: boolean;
	/** ISO time at which a still-pending order auto-cancels (null when not applicable) */
	auto_cancel_at: string | null;
	customer_id?: string;
	restaurant_id?: string;
	rider_id?: string;
	driver_id?: string;
	items_total: number;
	delivery_fee: number;
	platform_fee: number;
	discount_amount: number;
	tip_amount: number;
	grand_total: number;
	payment_method: string;
	payment_status: string;
	handover_pin: string;
	delivery_otp?: string;
	delivery_address: string;
	delivery_notes?: string;
	cancel_reason?: string;
	prep_time_minutes: number;
	created_at: string;
	items: MerchantOrderItem[];
	substitutions?: Array<{
		id: string;
		original_item_id: string;
		proposed_product_id: string;
		proposed_product_name: string;
		original_price: number;
		regular_substitute_price: number;
		offer_price: number;
		discount_amount: number;
		merchant_note?: string;
		status: string;
		customer_selected_product_id?: string;
		customer_selected_name?: string;
		customer_note?: string;
		expires_at: string;
		created_at: string;
	}>;
	merchant_lat?: number;
	merchant_lng?: number;
	rider_lat?: number;
	rider_lng?: number;
	rider_location_updated_at?: string;
}

// ---------------------------------------------------------------- pure helpers

const STATUS_MAP: Record<string, OrderStatus> = {
	pending: 'PLACED',
	negotiating: 'NEGOTIATING',
	confirmed: 'ACCEPTED_BY_RESTAURANT',
	preparing: 'PREPARING',
	ready: 'READY_FOR_PICKUP',
	picked_up: 'PICKED_UP',
	on_the_way: 'ON_THE_WAY',
	delivered: 'DELIVERED',
	cancelled: 'CANCELLED',
	refunded: 'REFUNDED'
};

const TERMINAL: OrderStatus[] = ['DELIVERED', 'CANCELLED', 'REFUNDED'];

/** Backend status (any case) -> UPPER_CASE project status. Unknown values are upper-cased and kept. */
export function normalizeOrderStatus(raw: string | undefined | null): OrderStatus {
	const k = String(raw ?? '').toLowerCase();
	return STATUS_MAP[k] ?? (k.toUpperCase() as OrderStatus);
}

/** true for every order that still needs attention (not delivered / cancelled / refunded). */
export function isActiveStatus(s: OrderStatus): boolean {
	return !TERMINAL.includes(s);
}

export function normalizeOrderType(v: unknown): OrderType {
	const s = String(v ?? 'delivery').toLowerCase().replace('-', '_');
	return s === 'pickup' || s === 'dine_in' || s === 'scheduled' ? s : 'delivery';
}

/** Human label for a status in the active language (never shows raw codes). */
export function statusLabel(s: OrderStatus | string): string {
	const m: Record<string, [string, string]> = {
		PLACED: ['New order', 'নতুন অর্ডার'],
		NEGOTIATING: ['Negotiating Deal', 'বিকল্প অফার চলছে'],
		ACCEPTED_BY_RESTAURANT: ['Accepted', 'গৃহীত'],
		PREPARING: ['Preparing', 'রান্না চলছে'],
		READY_FOR_PICKUP: ['Ready', 'প্রস্তুত'],
		PICKED_UP: ['Picked up', 'রাইডার নিয়েছে'],
		ON_THE_WAY: ['On the way', 'পথে আছে'],
		DELIVERED: ['Delivered', 'ডেলিভারি সম্পন্ন'],
		CANCELLED: ['Cancelled', 'বাতিল'],
		REFUNDED: ['Refunded', 'রিফান্ড']
	};
	const pair = m[s];
	return pair ? tr(pair[0], pair[1]) : String(s);
}

export function orderTypeLabel(t: OrderType): string {
	switch (t) {
		case 'pickup': return tr('Pickup', 'পিকআপ');
		case 'dine_in': return tr('Dine-in', 'ডাইন-ইন');
		case 'scheduled': return tr('Scheduled', 'শিডিউলড');
		default: return tr('Delivery', 'ডেলিভারি');
	}
}

export function hasRider(o: MerchantOrder): boolean {
	return Boolean(o.rider_id || o.driver_id);
}

/** What the merchant may do with an order right now (single source of truth for every UI). */
export interface OrderFlags {
	canAccept: boolean;
	canReject: boolean;
	canStartCooking: boolean;
	canMarkReady: boolean;
	/** pickup / dine-in at `ready` */
	canMarkCollected: boolean;
	canOfferSubstitute: boolean;
	isNegotiating: boolean;
	/** delivery/scheduled without a rider and not finished */
	showDispatch: boolean;
	/** dispatch visible but must wait for the merchant to accept first */
	dispatchDisabled: boolean;
	/** a rider is on the way with the food: merchant can only watch */
	watchOnly: boolean;
}

export function orderFlags(o: MerchantOrder): OrderFlags {
	const s = o.status;
	const active = isActiveStatus(s);
	const beforePickup = s === 'PLACED' || s === 'NEGOTIATING' || s === 'ACCEPTED_BY_RESTAURANT' || s === 'PREPARING' || s === 'READY_FOR_PICKUP';
	return {
		canAccept: s === 'PLACED',
		canReject: s === 'PLACED' || s === 'NEGOTIATING' || s === 'ACCEPTED_BY_RESTAURANT',
		canStartCooking: s === 'ACCEPTED_BY_RESTAURANT',
		canMarkReady: s === 'PREPARING',
		canMarkCollected: s === 'READY_FOR_PICKUP' && !o.requires_rider,
		canOfferSubstitute: s === 'PLACED' || s === 'NEGOTIATING',
		isNegotiating: s === 'NEGOTIATING',
		showDispatch: active && o.requires_rider && !hasRider(o) && beforePickup,
		dispatchDisabled: s === 'PLACED' || s === 'NEGOTIATING',
		watchOnly: s === 'PICKED_UP' || s === 'ON_THE_WAY'
	};
}

// eslint-disable-next-line @typescript-eslint/no-explicit-any
function mapOrder(o: any): MerchantOrder {
	const type = normalizeOrderType(o.order_type);
	const raw = String(o.status ?? '').toLowerCase();
	return {
		...o,
		id: String(o.id),
		order_number: String(o.order_number ?? ''),
		status: normalizeOrderStatus(raw),
		raw_status: raw,
		order_type: type,
		requires_rider: typeof o.requires_rider === 'boolean' ? o.requires_rider : type === 'delivery' || type === 'scheduled',
		auto_cancel_at: o.auto_cancel_at || null,
		items_total: toNum(o.items_total),
		delivery_fee: toNum(o.delivery_fee),
		platform_fee: toNum(o.platform_fee),
		discount_amount: toNum(o.discount_amount),
		tip_amount: toNum(o.tip_amount),
		grand_total: toNum(o.grand_total),
		payment_method: o.payment_method || 'cod',
		payment_status: o.payment_status || 'pending',
		handover_pin: o.handover_pin || '',
		delivery_address: o.delivery_address || '',
		prep_time_minutes: toNum(o.prep_time_minutes),
		created_at: o.created_at || '',
		// eslint-disable-next-line @typescript-eslint/no-explicit-any
		items: (o.items || []).map((it: any) => ({
			...it,
			item_name: it.item_name || it.product_name || tr('Item', 'আইটেম'),
			quantity: toNum(it.quantity, 1),
			unit_price: toNum(it.unit_price),
			total_price: toNum(it.total_price),
			image_url: it.image_url || it.image || it.product_image || undefined
		}))
	};
}

// ---------------------------------------------------------------- order store

export interface OrderStoreOptions {
	/** how many recent orders to load (active ones are always included). Default 100. */
	limit?: number;
	/** poll interval ms. Default 8000. */
	intervalMs?: number;
	/** override the default chime+toast on brand-new orders */
	onNewOrders?: (orders: MerchantOrder[]) => void;
}

export class MerchantOrderStore {
	orders = $state<MerchantOrder[]>([]);
	poller: Poller<MerchantOrder[]>;

	/** every order that still needs attention */
	active = $derived(this.orders.filter((o) => isActiveStatus(o.status)));
	/** new (pending) orders */
	placed = $derived(this.active.filter((o) => o.status === 'PLACED'));
	/** accepted + preparing */
	cooking = $derived(this.active.filter((o) => o.status === 'ACCEPTED_BY_RESTAURANT' || o.status === 'PREPARING'));
	/** ready, waiting for rider / customer */
	ready = $derived(this.active.filter((o) => o.status === 'READY_FOR_PICKUP'));
	/** rider has the food: shown in a separate strip, never as an action card */
	onTheWay = $derived(this.active.filter((o) => o.status === 'PICKED_UP' || o.status === 'ON_THE_WAY'));
	/** the orders a merchant can act on (active minus on-the-way) */
	actionable = $derived(this.active.filter((o) => orderFlags(o).watchOnly === false));

	private merchantId: string | null = null;
	private limit: number;
	private known = new Set<string>();
	private initial = false;
	private onNewOrders?: (orders: MerchantOrder[]) => void;
	private printedOrders = new Set<string>();

	constructor(opts: OrderStoreOptions = {}) {
		this.limit = opts.limit ?? 100;
		this.onNewOrders = opts.onNewOrders;
		this.poller = new Poller<MerchantOrder[]>({
			intervalMs: opts.intervalMs ?? 8000,
			fetcher: () => this.fetchAll(),
			onData: (list) => this.apply(list),
			toMessage: (e) => errorText(e, tr('Could not refresh orders', 'অর্ডার রিফ্রেশ করা যায়নি'))
		});
	}

	private async fetchAll(): Promise<MerchantOrder[]> {
		const id = this.merchantId;
		if (!id) throw new Error('no merchant');
		const [all, active] = await Promise.all([
			// eslint-disable-next-line @typescript-eslint/no-explicit-any
			api.get<any[]>(`/orders/merchant/${id}/all?limit=${this.limit}`),
			// the active list guarantees open orders are present even beyond `limit`
			// eslint-disable-next-line @typescript-eslint/no-explicit-any
			api.get<any[]>(`/orders/merchant/${id}`).catch(() => null)
		]);
		const byId = new Map<string, MerchantOrder>();
		for (const raw of Array.isArray(all.data) ? all.data : []) byId.set(String(raw.id), mapOrder(raw));
		for (const raw of Array.isArray(active?.data) ? active.data : []) byId.set(String(raw.id), mapOrder(raw));
		return [...byId.values()].sort((a, b) => (a.created_at < b.created_at ? 1 : -1));
	}

	private triggerAutoPrint(fresh: MerchantOrder[]) {
		const profile = merchantStore.profile;
		if (!profile?.auto_print_orders) return;

		const format = profile.auto_print_format || 'kot';
		const copies = Math.max(1, Math.min(5, profile.auto_print_copies ?? 1));

		for (const order of fresh) {
			if (this.printedOrders.has(order.id)) continue;
			this.printedOrders.add(order.id);

			try {
				if (format === 'kot' || format === 'both') {
					const kotHtml = generateKOT(order, i18n.locale);
					silentAutoPrint(kotHtml, {
						title: `KOT #${order.order_number}`,
						copies
					});
				}
				if (format === 'receipt' || format === 'both') {
					const restaurant = {
						name: profile.name,
						phone: profile.phone,
						address: profile.address
					};
					const receiptHtml = generateReceipt(order, restaurant, i18n.locale);
					silentAutoPrint(receiptHtml, {
						title: `Receipt #${order.order_number}`,
						copies: 1
					});
				}
				toast.success(
					tr(
						`Auto-printed ticket for order #${order.order_number}`,
						`অর্ডার #${order.order_number} এর টিকিট স্বয়ংক্রিয় প্রিন্ট করা হয়েছে`
					)
				);
			} catch (err) {
				console.warn('[AutoPrint] Failed to auto-print order:', order.id, err);
			}
		}
	}

	private apply(list: MerchantOrder[]) {
		if (this.initial) {
			const fresh = list.filter(
				(o) => !this.known.has(o.id) && (o.status === 'PLACED' || o.status === 'ACCEPTED_BY_RESTAURANT')
			);
			if (fresh.length) {
				this.triggerAutoPrint(fresh);
				if (this.onNewOrders) this.onNewOrders(fresh);
				else this.defaultAlert(fresh);
			}
		}
		this.known = new Set(list.map((o) => o.id));
		this.initial = true;
		this.orders = list;
	}

	private defaultAlert(fresh: MerchantOrder[]) {
		sound.chime();
		toast.info(
			fresh.length > 1
				? tr(`${fresh.length} new orders received!`, `${i18n.formatNumber(fresh.length)}টি নতুন অর্ডার এসেছে!`)
				: tr(`New order #${fresh[0].order_number}`, `নতুন অর্ডার #${fresh[0].order_number}`)
		);
	}

	/** Start polling for a merchant (call after the merchant profile is known). */
	start(merchantId: string) {
		if (this.merchantId !== merchantId) {
			this.merchantId = merchantId;
			this.initial = false;
			this.known = new Set();
		}
		this.poller.start();
	}

	stop() {
		this.poller.stop();
	}

	/** Manual / post-mutation refresh. */
	refresh(manual = false) {
		return this.poller.refresh(manual);
	}

	/** Optimistic local status change (the next poll confirms it). */
	patch(id: string, patch: Partial<MerchantOrder>) {
		this.orders = this.orders.map((o) => (o.id === id ? { ...o, ...patch } : o));
	}
}

// ---------------------------------------------------------------- actions

export type ActionResult = { ok: true } | { ok: false; code?: string; message: string };

export type DispatchResult =
	| { ok: true; assigned: true; driver?: { full_name?: string; vehicle_type?: string; vehicle_number?: string } }
	| {
			ok: false;
			/** order_not_confirmed | rider_not_needed | entity_terminal | no_driver_available | other */
			code: 'order_not_confirmed' | 'rider_not_needed' | 'entity_terminal' | 'no_driver_available' | 'other';
			message: string;
	  };

const STATUS_NOTE = 'Updated by merchant';

export class OrderActions {
	/** orderId -> action kind currently running (disables that order's buttons) */
	busy = $state<Record<string, string>>({});
	/** order awaiting "accept" confirmation */
	acceptTarget = $state<MerchantOrder | null>(null);
	/** accept dialog checkbox: go straight to "preparing" */
	startCookingOnAccept = $state(true);
	/** order awaiting a reject reason */
	rejectTarget = $state<MerchantOrder | null>(null);
	/** order awaiting substitute offer proposal */
	substituteTarget = $state<MerchantOrder | null>(null);

	private store: MerchantOrderStore;

	constructor(store: MerchantOrderStore) {
		this.store = store;
	}

	isBusy(id: string): boolean {
		return Boolean(this.busy[id]);
	}

	private async run<T>(id: string, kind: string, fn: () => Promise<T>): Promise<T | undefined> {
		if (this.busy[id]) return undefined;
		this.busy = { ...this.busy, [id]: kind };
		try {
			return await fn();
		} finally {
			const next = { ...this.busy };
			delete next[id];
			this.busy = next;
		}
	}

	private fail(err: unknown, fallback: string): ActionResult {
		const message = errorText(err, fallback);
		toast.error(message);
		// a conflict usually means the data was stale: re-sync quietly
		if (err instanceof ApiError && (err.status === 409 || err.status === 404)) void this.store.refresh(false);
		return { ok: false, code: errorCode(err), message };
	}

	/** PUT /orders/{id}/status with a raw backend status. */
	async setStatus(order: MerchantOrder, rawStatus: string, successMsg: string, notes = STATUS_NOTE): Promise<ActionResult> {
		const res = await this.run<ActionResult>(order.id, rawStatus, async () => {
			try {
				await api.put(`/orders/${order.id}/status`, { status: rawStatus, notes });
				this.store.patch(order.id, { raw_status: rawStatus, status: normalizeOrderStatus(rawStatus) });
				toast.success(successMsg);
				void this.store.refresh(false);
				return { ok: true };
			} catch (e) {
				return this.fail(e, tr('Status update failed. Please try again.', 'স্ট্যাটাস পরিবর্তন ব্যর্থ। আবার চেষ্টা করুন।'));
			}
		});
		return res ?? { ok: false, message: 'busy' };
	}

	// ---- dialogs ---------------------------------------------------------------

	askAccept(order: MerchantOrder) {
		this.startCookingOnAccept = true;
		this.acceptTarget = order;
	}
	cancelAccept() {
		this.acceptTarget = null;
	}
	async confirmAccept() {
		const o = this.acceptTarget;
		if (!o) return;
		const cook = this.startCookingOnAccept;
		const r = cook ? await this.startCooking(o, true) : await this.accept(o);
		if (r.ok) this.acceptTarget = null;
	}

	askReject(order: MerchantOrder) {
		this.rejectTarget = order;
	}
	cancelReject() {
		this.rejectTarget = null;
	}
	async confirmReject(reason: string) {
		const o = this.rejectTarget;
		if (!o) return;
		const r = await this.reject(o, reason);
		if (r.ok) this.rejectTarget = null;
	}

	askSubstitute(order: MerchantOrder) {
		this.substituteTarget = order;
	}
	cancelSubstitute() {
		this.substituteTarget = null;
	}
	async proposeSubstitute(
		order: MerchantOrder,
		originalItemId: string,
		proposedProductId: string,
		offerPrice: number,
		merchantNote: string
	): Promise<ActionResult> {
		const res = await this.run<ActionResult>(order.id, 'substitute', async () => {
			try {
				await api.post(`/orders/${order.id}/substitutions/propose`, {
					original_item_id: originalItemId,
					proposed_product_id: proposedProductId,
					offer_price: offerPrice,
					merchant_note: merchantNote
				});
				this.store.patch(order.id, { raw_status: 'negotiating', status: 'NEGOTIATING' });
				toast.success(
					tr(
						`Special substitute deal proposed for order #${order.order_number}!`,
						`অর্ডার #${order.order_number} এর জন্য বিকল্প অফার কাস্টমারকে পাঠানো হয়েছে!`
					)
				);
				this.substituteTarget = null;
				void this.store.refresh(false);
				return { ok: true };
			} catch (e) {
				return this.fail(
					e,
					tr('Failed to send deal proposal. Please try again.', 'বিকল্প অফার পাঠানো যায়নি। আবার চেষ্টা করুন।')
				);
			}
		});
		return res ?? { ok: false, message: 'busy' };
	}

	async confirmCounter(order: MerchantOrder, substitutionId: string): Promise<ActionResult> {
		const res = await this.run<ActionResult>(order.id, 'confirm_counter', async () => {
			try {
				await api.post(`/orders/${order.id}/substitutions/confirm-counter`, {
					substitution_id: substitutionId
				});
				this.store.patch(order.id, { raw_status: 'confirmed', status: 'ACCEPTED_BY_RESTAURANT' });
				toast.success(
					tr(
						`Customer choice confirmed for order #${order.order_number}!`,
						`কাস্টমারের পছন্দের বিকল্প নিশ্চিত করা হয়েছে!`
					)
				);
				void this.store.refresh(false);
				return { ok: true };
			} catch (e) {
				return this.fail(
					e,
					tr('Failed to confirm customer choice.', 'কাস্টমারের পছন্দ নিশ্চিত করা যায়নি।')
				);
			}
		});
		return res ?? { ok: false, message: 'busy' };
	}

	// ---- mutations -------------------------------------------------------------

	/** pending -> confirmed */
	accept(order: MerchantOrder) {
		return this.setStatus(
			order,
			'confirmed',
			tr(`Order #${order.order_number} accepted`, `অর্ডার #${order.order_number} গ্রহণ করা হয়েছে`)
		);
	}

	/** confirmed -> preparing (also allowed directly from pending: pass `fromPending`). */
	startCooking(order: MerchantOrder, fromPending = false) {
		return this.setStatus(
			order,
			'preparing',
			fromPending
				? tr(`Order #${order.order_number} accepted — cooking started`, `অর্ডার #${order.order_number} গ্রহণ — রান্না শুরু`)
				: tr(`Cooking started for #${order.order_number}`, `#${order.order_number} এর রান্না শুরু`)
		);
	}

	/** preparing -> ready */
	markReady(order: MerchantOrder) {
		return this.setStatus(
			order,
			'ready',
			order.requires_rider
				? tr(`Order #${order.order_number} is ready for the rider`, `অর্ডার #${order.order_number} রাইডারের জন্য প্রস্তুত`)
				: tr(`Order #${order.order_number} is ready for the customer`, `অর্ডার #${order.order_number} গ্রাহকের জন্য প্রস্তুত`)
		);
	}

	/** pickup / dine-in: ready -> delivered ("collected") */
	markCollected(order: MerchantOrder) {
		return this.setStatus(
			order,
			'delivered',
			order.order_type === 'dine_in'
				? tr(`Order #${order.order_number} served`, `অর্ডার #${order.order_number} পরিবেশন সম্পন্ন`)
				: tr(`Order #${order.order_number} collected`, `অর্ডার #${order.order_number} বুঝিয়ে দেওয়া হয়েছে`)
		);
	}

	/** cancel with a reason that the customer/admin can see */
	reject(order: MerchantOrder, reason: string) {
		return this.setStatus(
			order,
			'cancelled',
			tr(`Order #${order.order_number} cancelled`, `অর্ডার #${order.order_number} বাতিল করা হয়েছে`),
			reason.trim() || 'Rejected by merchant'
		);
	}

	/** POST /restaurants/my/orders/{id}/dispatch-rider (delivery orders only). */
	async dispatchRider(order: MerchantOrder): Promise<DispatchResult> {
		const res = await this.run<DispatchResult>(order.id, 'dispatch', async () => {
			try {
				const r = await api.post<{ assigned?: boolean; driver?: { full_name?: string; vehicle_type?: string; vehicle_number?: string } }>(
					`/restaurants/my/orders/${order.id}/dispatch-rider`,
					{ auto_assign: true }
				);
				const driver = r.data?.driver;
				const who = driver?.full_name ? ` — ${driver.full_name}${driver.vehicle_number ? ` (${driver.vehicle_number})` : ''}` : '';
				toast.success(
					tr(`Rider assigned for #${order.order_number}${who}`, `#${order.order_number} এর জন্য রাইডার নির্ধারিত${who}`)
				);
				void this.store.refresh(false);
				return { ok: true as const, assigned: true as const, driver };
			} catch (e) {
				const code = errorCode(e);
				const message = errorText(e, tr('Could not dispatch a rider', 'রাইডার ডাকা যায়নি'));
				const known = ['order_not_confirmed', 'rider_not_needed', 'entity_terminal', 'no_driver_available'] as const;
				type Known = (typeof known)[number];
				const typed: Known | 'other' = known.includes(code as Known) ? (code as Known) : 'other';
				if (typed === 'order_not_confirmed') {
					toast.warning(message || tr('Accept the order first, then call a rider.', 'আগে অর্ডার গ্রহণ করুন, তারপর রাইডার ডাকুন।'));
				} else if (typed === 'no_driver_available') {
					toast.warning(message || tr('No rider available right now. Try again in a minute.', 'এখন কোনো রাইডার নেই। একটু পরে আবার চেষ্টা করুন।'));
				} else {
					toast.error(message);
				}
				if (typed === 'entity_terminal' || typed === 'rider_not_needed') void this.store.refresh(false);
				return { ok: false as const, code: typed, message };
			}
		});
		return res ?? { ok: false, code: 'other', message: 'busy' };
	}
}

// ---------------------------------------------------------------- today summary

export interface TodaySummary {
	date: string;
	delivered_orders: number;
	cancelled_orders: number;
	active_orders: number;
	gross_sales_bdt: number;
	net_earnings_bdt: number;
	commission_bdt: number;
}

/** `GET /restaurants/my/today-summary`, polled every 30 s. `forbidden` = role may not see earnings. */
export class TodaySummaryStore {
	data = $state<TodaySummary | null>(null);
	forbidden = $state(false);
	poller: Poller<TodaySummary | null>;

	constructor(intervalMs = 30000) {
		this.poller = new Poller<TodaySummary | null>({
			intervalMs,
			fetcher: async () => {
				try {
					const r = await api.get<Record<string, unknown>>('/restaurants/my/today-summary');
					const d = r.data;
					if (!d) return null;
					this.forbidden = false;
					return {
						date: String(d.date ?? ''),
						delivered_orders: toNum(d.delivered_orders),
						cancelled_orders: toNum(d.cancelled_orders),
						active_orders: toNum(d.active_orders),
						gross_sales_bdt: toNum(d.gross_sales_bdt),
						net_earnings_bdt: toNum(d.net_earnings_bdt),
						commission_bdt: toNum(d.commission_bdt)
					};
				} catch (e) {
					if (e instanceof ApiError && e.status === 403) {
						this.forbidden = true;
						return null;
					}
					throw e;
				}
			},
			onData: (d) => {
				if (d) this.data = d;
			},
			toMessage: (e) => errorText(e, tr('Could not load today\'s numbers', 'আজকের হিসাব লোড করা যায়নি'))
		});
	}

	start() {
		this.poller.start();
	}
	stop() {
		this.poller.stop();
	}
	refresh() {
		return this.poller.refresh(true);
	}
}
