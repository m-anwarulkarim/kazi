import { t } from '$lib/i18n/index.svelte.js';
/**
 * Kitchen Display (KDS) board, built on F1's shared building blocks.
 *
 *  - `GET /restaurants/my/kds/orders` (restaurant module) is the kitchen source of truth: items, notes,
 *    prep time, handover PIN, rider position, order_type, requires_rider, auto_cancel_at, scheduled_at,
 *    is_upcoming, awaiting_payment, confirmed_at, preparing_at, ready_at, and prep_started_at.
 *  - Every mutation (accept / reject / cook / ready / collected / dispatch) goes through F1's `OrderActions`
 *    with an optimistic ticket that forwards changes to the KDS list.
 *  - Polling uses F1's `Poller` with hidden background refresh so tablet chimes continue sounding.
 */
import { toast } from 'svelte-sonner';
import { api } from '$lib/api';
import { Poller } from './poller.svelte';
import { sound } from './sound.svelte';
import { errorText, tr, toNum } from './format';
import {
	MerchantOrderStore,
	OrderActions,
	normalizeOrderStatus,
	normalizeOrderType,
	type MerchantOrder,
	type MerchantOrderItem
} from './orders.svelte';

interface RawKdsItem {
	name?: string;
	item_name?: string;
	quantity?: number;
	notes?: string;
	special_instructions?: string;
	image_url?: string;
	/** the KDS endpoint returns the add-ons as ONE comma separated string */
	addons?: string | Array<{ addon_name?: string; name?: string }>;
}

interface RawKdsOrder {
	order_id: string;
	order_number: string;
	status: string;
	prep_time_min?: number;
	elapsed_sec?: number;
	handover_pin?: string;
	delivery_notes?: string;
	driver_id?: string | null;
	grand_total?: number;
	payment_method?: string;
	payment_status?: string;
	created_at: string;
	order_type?: string;
	requires_rider?: boolean;
	auto_cancel_at?: string | null;
	scheduled_at?: string | null;
	is_upcoming?: boolean;
	awaiting_payment?: boolean;
	confirmed_at?: string | null;
	preparing_at?: string | null;
	ready_at?: string | null;
	prep_started_at?: string | null;
	items?: RawKdsItem[];
	merchant_lat?: number;
	merchant_lng?: number;
	rider_lat?: number;
	rider_lng?: number;
	rider_location_updated_at?: string;
}

/** A KDS ticket is a complete `MerchantOrder` plus the kitchen-only prep time and timing fields. */
export interface KdsTicket extends MerchantOrder {
	/** minutes the kitchen promised (never 0) */
	prep_time_min: number;
	scheduled_at?: string | null;
	is_upcoming?: boolean;
	awaiting_payment?: boolean;
	confirmed_at?: string | null;
	preparing_at?: string | null;
	ready_at?: string | null;
	prep_started_at?: string | null;
}

function mapItems(raw: RawKdsItem[] | undefined): MerchantOrderItem[] {
	return (raw ?? []).map((it, i) => {
		let addons: MerchantOrderItem['addons'];
		if (typeof it.addons === 'string' && it.addons.trim()) {
			addons = it.addons.split(',').map((s) => ({ addon_name: s.trim() })).filter((a) => a.addon_name);
		} else if (Array.isArray(it.addons)) {
			addons = it.addons;
		}
		return {
			id: `${i}`,
			item_name: it.item_name || it.name || t('item'),
			quantity: toNum(it.quantity, 1),
			unit_price: 0,
			total_price: 0,
			notes: it.notes || it.special_instructions || undefined,
			addons,
			image_url: it.image_url
		};
	});
}

function buildTicket(r: RawKdsOrder, s: MerchantOrder | undefined): KdsTicket {
	const raw = String(r.status ?? '').toLowerCase();
	const prep = toNum(r.prep_time_min) > 0 ? toNum(r.prep_time_min) : 20;
	const orderType = normalizeOrderType(r.order_type || s?.order_type || 'delivery');
	const requiresRider =
		typeof r.requires_rider === 'boolean'
			? r.requires_rider
			: typeof s?.requires_rider === 'boolean'
				? s.requires_rider
				: orderType === 'delivery' || orderType === 'scheduled';
	const autoCancelAt =
		r.auto_cancel_at !== undefined ? r.auto_cancel_at : (s?.auto_cancel_at ?? null);
	const prepStartedAt =
		r.prep_started_at || r.preparing_at || r.confirmed_at || null;

	return {
		...(s ?? {}),
		id: String(r.order_id),
		order_number: String(r.order_number ?? ''),
		status: normalizeOrderStatus(raw),
		raw_status: raw,
		order_type: orderType,
		requires_rider: requiresRider,
		auto_cancel_at: autoCancelAt,
		scheduled_at: r.scheduled_at ?? null,
		is_upcoming: Boolean(r.is_upcoming),
		awaiting_payment: Boolean(r.awaiting_payment),
		confirmed_at: r.confirmed_at ?? null,
		preparing_at: r.preparing_at ?? null,
		ready_at: r.ready_at ?? null,
		prep_started_at: prepStartedAt,
		driver_id: r.driver_id || s?.driver_id || undefined,
		items_total: s?.items_total ?? 0,
		delivery_fee: s?.delivery_fee ?? 0,
		platform_fee: s?.platform_fee ?? 0,
		discount_amount: s?.discount_amount ?? 0,
		tip_amount: s?.tip_amount ?? 0,
		grand_total: toNum(r.grand_total),
		payment_method: r.payment_method || s?.payment_method || 'cod',
		payment_status: r.payment_status || s?.payment_status || 'pending',
		handover_pin: r.handover_pin || s?.handover_pin || '',
		delivery_address: s?.delivery_address ?? '',
		delivery_notes: r.delivery_notes || s?.delivery_notes || undefined,
		prep_time_minutes: prep,
		prep_time_min: prep,
		created_at: r.created_at || s?.created_at || '',
		items: mapItems(r.items),
		merchant_lat: r.merchant_lat,
		merchant_lng: r.merchant_lng,
		rider_lat: r.rider_lat,
		rider_lng: r.rider_lng,
		rider_location_updated_at: r.rider_location_updated_at
	};
}

/**
 * `OrderActions` talks to a `MerchantOrderStore` (optimistic patch + refresh after a mutation). This subclass
 * forwards both to the KDS board so a tap is reflected immediately and the KDS list is re-fetched.
 */
class KdsOrderStore extends MerchantOrderStore {
	onRefresh?: () => void;
	onPatch?: (id: string, patch: Partial<MerchantOrder>) => void;

	override refresh(manual = false) {
		this.onRefresh?.();
		return super.refresh(manual);
	}
	override patch(id: string, patch: Partial<MerchantOrder>) {
		super.patch(id, patch);
		this.onPatch?.(id, patch);
	}
}

export class KdsBoard {
	raw = $state<RawKdsOrder[]>([]);
	poller: Poller<RawKdsOrder[]>;
	/** KDS alerts come from its own list, so the order store stays silent */
	store = new KdsOrderStore({ intervalMs: 10000, onNewOrders: () => {} });
	actions: OrderActions;
	/** orderId currently getting its prep time changed */
	prepBusy = $state<string | null>(null);

	private byId = $derived(new Map(this.store.orders.map((o) => [o.id, o])));
	tickets = $derived(this.raw.map((r) => buildTicket(r, this.byId.get(String(r.order_id)))));

	private known = new Set<string>();
	private initial = false;
	private wsListener: ((e: Event) => void) | null = null;

	constructor() {
		this.store.onRefresh = () => void this.poller.refresh(false);
		this.store.onPatch = (id, patch) => {
			if (!patch.raw_status) return;
			this.raw = this.raw.map((r) => (String(r.order_id) === id ? { ...r, status: patch.raw_status as string } : r));
		};
		this.actions = new OrderActions(this.store);
		this.poller = new Poller<RawKdsOrder[]>({
			intervalMs: 30000,
			pauseWhenHidden: false,
			hiddenIntervalMs: 30000,
			fetcher: async () => {
				const res = await api.get<RawKdsOrder[]>('/restaurants/my/kds/orders');
				return Array.isArray(res.data) ? res.data : [];
			},
			onData: (list) => this.apply(list),
			toMessage: (e) => errorText(e, t('could_not_refresh_kitchen_tickets'))
		});
	}

	private apply(list: RawKdsOrder[]) {
		const fresh = list
			.filter(
				(o) =>
					!o.is_upcoming &&
					!o.awaiting_payment &&
					['pending', 'confirmed'].includes(String(o.status).toLowerCase())
			)
			.map((o) => String(o.order_id));
		if (this.initial && fresh.some((id) => !this.known.has(id))) {
			sound.chime();
			toast.info(t('new_kitchen_ticket_arrived'));
		}
		this.known = new Set(fresh);
		this.initial = true;
		this.raw = list;
	}

	async start() {
		this.poller.start();
		if (typeof window !== 'undefined' && !this.wsListener) {
			this.wsListener = (e: Event) => {
				const raw = (e as CustomEvent<string>).detail;
				if (!raw) return;
				try {
					const msg = JSON.parse(raw);
					const ev = String(msg?.type || msg?.event || '').toLowerCase();
					if (
						ev === 'order_created' ||
						ev === 'order_updated' ||
						ev === 'new_order' ||
						ev === 'order_status_updated' ||
						ev === 'order_update'
					) {
						void this.poller.refresh(false);
						void this.store.refresh(false);
					}
				} catch {
					// ignore non-JSON frames
				}
			};
			window.addEventListener('kazi:ws:message', this.wsListener);
		}
	}

	stop() {
		this.poller.stop();
		this.store.stop();
		if (typeof window !== 'undefined' && this.wsListener) {
			window.removeEventListener('kazi:ws:message', this.wsListener);
			this.wsListener = null;
		}
	}

	refresh() {
		return this.poller.refresh(true);
	}

	/** +/- minutes on the promised prep time (kitchen endpoint). */
	async adjustPrep(ticket: KdsTicket, delta: number): Promise<void> {
		const next = Math.max(5, Math.min(120, ticket.prep_time_min + delta));
		if (next === ticket.prep_time_min || this.prepBusy) return;
		this.prepBusy = ticket.id;
		try {
			await api.put(`/restaurants/my/kds/orders/${ticket.id}/prep-time`, { prep_time_min: next });
			this.raw = this.raw.map((r) => (String(r.order_id) === ticket.id ? { ...r, prep_time_min: next } : r));
			toast.success(`Prep time set to ${next} min`);
		} catch (e) {
			toast.error(errorText(e, t('could_not_update_prep_time')));
		} finally {
			this.prepBusy = null;
		}
	}
}
