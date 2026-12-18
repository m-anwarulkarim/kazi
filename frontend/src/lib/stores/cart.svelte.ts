import { pixel } from '$lib/utils/pixel';
import { api, ApiError } from '$lib/api';
import { isFoodVertical } from '$lib/utils/food-vertical';
import { toast } from 'svelte-sonner';
import {
	evaluateProductTierDiscount,
	type EvaluatedTierDiscount,
	type ProductDiscountMode,
	type ProductDiscountTier
} from '$lib/utils/product-tiers';

export interface CartAddon {
	id: string;
	name: string;
	price: number;
	quantity?: number;
}

/**
 * One selected unified modifier group (the new `modifier_groups` shape from the item modal),
 * kept alongside the flattened `addons` list so legacy price math (which sums `addons`) keeps
 * working unchanged while order submission can also send the richer, structured selection the
 * backend's quote/order APIs validate against.
 */
export interface CartItemModifier {
	group_id: string;
	group_name: string;
	option_ids: string[];
	options: { id: string; name: string; price: number }[];
}

export interface CartItem {
	id: string; // hash of menuItemId + addons
	menuItemId: string;
	name: string;
	price: number;
	quantity: number;
	addons: CartAddon[];
	/** Structured selections from the unified modifier modal, when the item used it. */
	modifiers?: CartItemModifier[];
	restaurantId?: string;
	restaurantName?: string;
	image?: string;
	currency?: string;
	requires_prescription?: boolean;
	unit?: string;
	discount_mode?: ProductDiscountMode;
	discount_tiers?: ProductDiscountTier[];
	discount_starts_at?: string | null;
	discount_ends_at?: string | null;
}

export interface StoreBasket {
	restaurantId: string;
	restaurantName: string;
	currency?: string;
	isFood?: boolean;
	items: CartItem[];
}

export interface PendingFoodConflict {
	existingRestaurantId: string;
	existingRestaurantName: string;
	nextRestaurantId: string;
	nextRestaurantName: string;
	commit: () => void;
}

export interface SourcingCartItem {
	candidate_key: string;
	title: string;
	brand?: string;
	image_url?: string;
	in_stock: boolean;
	badge: string;
	eta_label: string;
	item_price_minor?: number;
	delivery_charge_minor?: number;
	origin_country?: string;
	delivery_method?: string;
	total_price_minor: number;
	currency: string;
	advance_pct: number;
	advance_mode?: 'full_payment' | 'advance' | 'admin_quote';
	requires_admin_quote?: boolean;
	gap_sharing_applied?: boolean;
	gap_discount_minor?: number;
	advance_required_minor: number;
	balance_on_delivery_minor: number;
	quantity: number;
}

export type OrderMode = 'delivery' | 'pickup' | 'dine_in' | 'curbside';
export type CheckoutMode = 'food' | 'shopping';

export class CartStore {
	restaurantId = $state<string | null>(null);
	restaurantName = $state<string>('');
	items = $state<CartItem[]>([]);
	baskets = $state<Record<string, StoreBasket>>({});
	sourcingItems = $state<SourcingCartItem[]>([]);
	checkoutMode = $state<CheckoutMode>('shopping');
	pendingFoodConflict = $state<PendingFoodConflict | null>(null);
	/**
	 * Server-quoted fees only -- no hardcoded flat fee. Both start at 0 and are populated by
	 * `POST /orders/quote` (see checkout-state.svelte.ts); a cart that hasn't been quoted yet
	 * shows 0 rather than a guessed BD-flavored flat rate that would be wrong for every other
	 * country's actual pricing.
	 */
	deliveryFee = $state<number>(0);
	platformFee = $state<number>(0);
	discountAmount = $state<number>(0);
	couponCode = $state<string>('');

	/** The country/zone the cart's items belong to -- set from the first item added. */
	countryId = $state<string | null>(null);
	countryCode = $state<string | null>(null);
	zoneId = $state<string | null>(null);

	// Dine-in QR & Curbside pickup metadata
	orderMode = $state<OrderMode>('delivery');
	tableNumber = $state<string>('');
	curbsideVehicle = $state<string>('');

	constructor() {
		if (typeof window !== 'undefined') {
			const saved = localStorage.getItem('kazi_cart');
			if (saved) {
				try {
					const data = JSON.parse(saved);
					this.restaurantId = data.restaurantId ?? null;
					this.restaurantName = data.restaurantName ?? '';
					this.items = data.items || [];
					this.baskets = data.baskets || {};
					this.sourcingItems = Array.isArray(data.sourcingItems) ? data.sourcingItems : [];
					// Migrate legacy single-shop cart cleanly into baskets map
					if (Object.keys(this.baskets).length === 0 && this.restaurantId && this.items.length > 0) {
						this.baskets = {
							[this.restaurantId]: {
								restaurantId: this.restaurantId,
								restaurantName: this.restaurantName,
								items: this.items
							}
						};
					}
					this.deliveryFee = data.deliveryFee ?? 0;
					this.platformFee = data.platformFee ?? 0;
					this.countryId = data.countryId ?? null;
					this.countryCode = data.countryCode ?? null;
					this.zoneId = data.zoneId ?? null;
					this.discountAmount = data.discountAmount ?? 0;
					this.couponCode = data.couponCode || '';
					this.orderMode = data.orderMode || 'delivery';
					this.tableNumber = data.tableNumber || '';
					this.curbsideVehicle = data.curbsideVehicle || '';
				} catch (e) {
					console.error('Failed to parse saved cart', e);
				}
			}
		}
	}

	private syncLegacyFromBaskets() {
		const keys = Object.keys(this.baskets);
		if (keys.length === 0) {
			this.restaurantId = null;
			this.restaurantName = '';
			this.items = [];
			this.discountAmount = 0;
			this.couponCode = '';
			return;
		}
		const first = this.baskets[keys[0]];
		this.restaurantId = first.restaurantId;
		this.restaurantName = keys.length === 1 ? first.restaurantName : `${first.restaurantName} + ${keys.length - 1} more`;
		this.items = keys.flatMap((k) => this.baskets[k].items);
	}

	private persist() {
		if (typeof window !== 'undefined') {
			localStorage.setItem(
				'kazi_cart',
				JSON.stringify({
					restaurantId: this.restaurantId,
					restaurantName: this.restaurantName,
					items: this.items,
					baskets: this.baskets,
					sourcingItems: this.sourcingItems,
					deliveryFee: this.deliveryFee,
					platformFee: this.platformFee,
					countryId: this.countryId,
					countryCode: this.countryCode,
					zoneId: this.zoneId,
					discountAmount: this.discountAmount,
					couponCode: this.couponCode,
					orderMode: this.orderMode,
					tableNumber: this.tableNumber,
					curbsideVehicle: this.curbsideVehicle
				})
			);
		}
	}

	get basketsList(): StoreBasket[] {
		return Object.values(this.baskets);
	}

	/** Single active cooked-food restaurant basket, if any (strictly max 1 restaurant). */
	get foodBasket(): StoreBasket | null {
		return this.basketsList.find((b) => b.isFood === true && b.items.length > 0) ?? null;
	}

	/** Non-food store baskets (Grocery, Pharmacy, Retail, Electronics, etc.). */
	get shoppingBaskets(): StoreBasket[] {
		return this.basketsList.filter((b) => !b.isFood && b.items.length > 0);
	}

	get foodItemCount(): number {
		return (this.foodBasket?.items ?? []).reduce((sum, i) => sum + i.quantity, 0);
	}

	get shoppingItemCount(): number {
		return (
			this.shoppingBaskets.reduce((sum, b) => sum + b.items.reduce((s, i) => s + i.quantity, 0), 0) +
			this.sourcingCount
		);
	}

	get effectiveCheckoutMode(): CheckoutMode {
		const hasFood = Boolean(this.foodBasket);
		const hasShop = this.shoppingBaskets.length > 0 || this.sourcingItems.length > 0;
		if (this.checkoutMode === 'food' && hasFood) return 'food';
		if (this.checkoutMode === 'shopping' && hasShop) return 'shopping';
		if (hasFood && !hasShop) return 'food';
		return 'shopping';
	}

	get activeBaskets(): StoreBasket[] {
		if (this.effectiveCheckoutMode === 'food') {
			return this.foodBasket ? [this.foodBasket] : [];
		}
		return this.shoppingBaskets;
	}

	get activeItems(): CartItem[] {
		return this.activeBaskets.flatMap((b) => b.items);
	}

	get activeRestaurantId(): string | null {
		return this.activeBaskets[0]?.restaurantId ?? null;
	}

	get activeItemsTotal(): number {
		const localTotal = this.activeItems.reduce((sum, item) => {
			return sum + this.getItemTierEval(item).effectiveLineMinor / 100;
		}, 0);
		return this.effectiveCheckoutMode === 'food' ? localTotal : localTotal + this.sourcingTotal;
	}

	get isActiveMultiMerchant(): boolean {
		return this.effectiveCheckoutMode !== 'food' && this.activeBaskets.length > 1;
	}

	private hydratingLegacy = false;

	/**
	 * Resolves `isFood` for any pre-000239 cached localStorage basket where `b.isFood === undefined`.
	 * Prevents legacy restaurant baskets from slipping into `shoppingBaskets` and mixing with non-food stores.
	 */
	async hydrateLegacyFoodFlags(): Promise<void> {
		if (typeof window === 'undefined' || this.hydratingLegacy) return;
		const unknown = this.basketsList.filter((b) => typeof b.isFood !== 'boolean' && b.restaurantId);
		if (unknown.length === 0) return;
		this.hydratingLegacy = true;
		try {
			await Promise.all(
				unknown.map(async (b) => {
					try {
						const res = await api.get<{ business_type?: string; vertical_slug?: string; service_slug?: string }>(
							`/restaurants/${encodeURIComponent(b.restaurantId)}`
						);
						const m = res.data;
						if (m && this.baskets[b.restaurantId]) {
							this.baskets[b.restaurantId].isFood = isFoodVertical(
								m.business_type || m.vertical_slug,
								m.service_slug
							);
						}
					} catch {
						// Leave untouched if offline; backend MultiMerchantCheckout still enforces hard guard.
					}
				})
			);
			// If legacy hydration revealed >1 food restaurant in cache, keep only the first to uphold 1-restaurant max.
			const foodBaskets = this.basketsList.filter((b) => b.isFood === true && b.items.length > 0);
			if (foodBaskets.length > 1) {
				for (const extra of foodBaskets.slice(1)) {
					delete this.baskets[extra.restaurantId];
				}
				this.syncLegacyFromBaskets();
			}
			this.persist();
		} finally {
			this.hydratingLegacy = false;
		}
	}

	setCheckoutMode(mode: CheckoutMode) {
		this.checkoutMode = mode;
	}

	cancelFoodConflict() {
		this.pendingFoodConflict = null;
	}

	confirmReplaceFoodBasket() {
		const pending = this.pendingFoodConflict;
		if (!pending) return;
		delete this.baskets[pending.existingRestaurantId];
		this.pendingFoodConflict = null;
		pending.commit();
	}

	get currency(): string | undefined {
		const first = this.basketsList[0];
		return first?.currency || this.items[0]?.currency || this.sourcingItems[0]?.currency;
	}

	get sourcingCount(): number {
		return this.sourcingItems.reduce((sum, s) => sum + (s.quantity || 1), 0);
	}

	get sourcingTotal(): number {
		return this.sourcingItems.reduce((sum, s) => sum + ((s.total_price_minor || 0) * (s.quantity || 1)) / 100, 0);
	}

	get isMultiMerchant(): boolean {
		return Object.keys(this.baskets).length > 1;
	}

	getItemUnitWithExtras(item: CartItem): number {
		const addonIds = new Set((item.addons || []).map((a) => a.id));
		const addonTotal = (item.addons || []).reduce((a, b) => a + (Number(b.price) || 0) * (b.quantity ?? 1), 0);
		const modTotal = (item.modifiers || []).reduce(
			(ms, g) =>
				ms +
				(g.options || []).reduce(
					(os, o) => os + (addonIds.has(o.id) ? 0 : Number(o.price) || 0),
					0
				),
			0
		);
		return (Number(item.price) || 0) + addonTotal + modTotal;
	}

	getItemTierEval(item: CartItem): EvaluatedTierDiscount {
		const unitMinor = Math.round(this.getItemUnitWithExtras(item) * 100);
		return evaluateProductTierDiscount(
			{
				discount_mode: item.discount_mode,
				discount_tiers: item.discount_tiers,
				discount_starts_at: item.discount_starts_at,
				discount_ends_at: item.discount_ends_at
			},
			unitMinor,
			item.quantity
		);
	}

	get itemTierSavings(): number {
		return this.items.reduce((sum, item) => sum + this.getItemTierEval(item).discountMinor / 100, 0);
	}

	get itemsTotal(): number {
		const localTotal = this.items.reduce((sum, item) => {
			return sum + this.getItemTierEval(item).effectiveLineMinor / 100;
		}, 0);
		return localTotal + this.sourcingTotal;
	}

	get grandTotal(): number {
		const del = this.orderMode === 'delivery' ? this.deliveryFee * Math.max(1, this.basketsList.length) : 0;
		const total = this.itemsTotal + del + this.platformFee - this.discountAmount;
		return total > 0 ? total : 0;
	}

	get totalCount(): number {
		return this.items.reduce((sum, item) => sum + item.quantity, 0) + this.sourcingCount;
	}

	addSourcingItem(item: Omit<SourcingCartItem, 'quantity'>, quantity: number = 1) {
		const existing = this.sourcingItems.find((s) => s.candidate_key === item.candidate_key);
		if (existing) {
			existing.quantity = Math.min(20, existing.quantity + quantity);
		} else {
			this.sourcingItems = [...this.sourcingItems, { ...item, quantity: Math.max(1, Math.min(20, quantity)) }];
		}
		this.persist();
	}

	updateSourcingQuantity(candidateKey: string, quantity: number) {
		if (quantity <= 0) {
			this.removeSourcingItem(candidateKey);
			return;
		}
		const target = this.sourcingItems.find((s) => s.candidate_key === candidateKey);
		if (target) {
			target.quantity = Math.min(20, quantity);
			this.persist();
		}
	}

	removeSourcingItem(candidateKey: string) {
		this.sourcingItems = this.sourcingItems.filter((s) => s.candidate_key !== candidateKey);
		this.persist();
	}

	clearSourcing() {
		this.sourcingItems = [];
		this.persist();
	}

	/**
	 * True when the cart already holds items from a different country than the one the customer
	 * is about to add from. Call this BEFORE `addItem` so the caller can confirm with the
	 * customer first -- the cart never silently mixes two countries' items (different currency,
	 * tax rules, and delivery zone), and it never auto-clears without that confirmation.
	 */
	isCrossCountryAddition(countryId: string | null | undefined): boolean {
		if (!countryId || !this.countryId || this.items.length === 0) return false;
		return this.countryId !== countryId;
	}

	/** Empties the cart and adopts a new country/zone context -- call after the customer confirms. */
	clearForNewCountry(countryId: string, countryCode: string, zoneId: string | null) {
		this.baskets = {};
		this.syncLegacyFromBaskets();
		this.countryId = countryId;
		this.countryCode = countryCode;
		this.zoneId = zoneId;
		this.deliveryFee = 0;
		this.platformFee = 0;
		this.discountAmount = 0;
		this.couponCode = '';
		this.persist();
	}

	setServiceMode(mode: OrderMode, table = '', vehicle = '') {
		this.orderMode = mode;
		if (table) this.tableNumber = table;
		if (vehicle) this.curbsideVehicle = vehicle;
		this.persist();
	}

	addItem(
		restId: string,
		restName: string,
		item: {
			id: string;
			name: string;
			price: number;
			image?: string;
			currency?: string;
			unit?: string;
			discount_mode?: ProductDiscountMode;
			discount_tiers?: ProductDiscountTier[];
			discount_starts_at?: string | null;
			discount_ends_at?: string | null;
		},
		quantity: number = 1,
		addons: CartAddon[] = [],
		modifiers: CartItemModifier[] = [],
		countryId?: string | null,
		countryCode?: string | null,
		zoneId?: string | null,
		isFood?: boolean,
		onConfirmed?: () => void
	): boolean {
		const foodFlag = Boolean(isFood);
		// Single-Restaurant Food Cart Guard: never silently mix two restaurants in the food basket.
		if (foodFlag && this.foodBasket && this.foodBasket.restaurantId !== restId) {
			this.pendingFoodConflict = {
				existingRestaurantId: this.foodBasket.restaurantId,
				existingRestaurantName: this.foodBasket.restaurantName,
				nextRestaurantId: restId,
				nextRestaurantName: restName,
				commit: () => {
					this.addItem(restId, restName, item, quantity, addons, modifiers, countryId, countryCode, zoneId, true);
					onConfirmed?.();
				}
			};
			return false;
		}
		if (!this.baskets[restId]) {
			this.baskets[restId] = {
				restaurantId: restId,
				restaurantName: restName,
				...(item.currency ? { currency: item.currency } : {}),
				isFood: foodFlag,
				items: []
			};
		} else {
			if (item.currency && !this.baskets[restId].currency) {
				this.baskets[restId].currency = item.currency;
			}
			if (foodFlag) {
				this.baskets[restId].isFood = true;
			}
		}
		// Stamp the cart with whichever country/zone this item belongs to the first time it goes
		// from empty to non-empty. Cross-country mixing itself is prevented upstream by
		// `isCrossCountryAddition`, which the caller checks (and resolves via `clearForNewCountry`)
		// before ever reaching this point.
		if (this.items.length === 0 && (countryId || countryCode)) {
			this.countryId = countryId ?? this.countryId;
			this.countryCode = countryCode ?? this.countryCode;
			this.zoneId = zoneId ?? this.zoneId;
		}

		const addonKey = addons
			.map((a) => `${a.id}x${a.quantity ?? 1}`)
			.sort()
			.join('-');
		const modifierKey = modifiers
			.map((m) => `${m.group_id}:${[...m.option_ids].sort().join(',')}`)
			.sort()
			.join('|');
		const cartItemId = `${restId}::${item.id}_${addonKey}_${modifierKey}`;

		const basket = this.baskets[restId];
		const existing = basket.items.find((i) => i.id === cartItemId);
		if (existing) {
			existing.quantity += quantity;
			if (item.discount_mode !== undefined) existing.discount_mode = item.discount_mode;
			if (item.discount_tiers !== undefined) existing.discount_tiers = item.discount_tiers;
			if (item.discount_starts_at !== undefined) existing.discount_starts_at = item.discount_starts_at;
			if (item.discount_ends_at !== undefined) existing.discount_ends_at = item.discount_ends_at;
			if (item.unit) existing.unit = item.unit;
		} else {
			basket.items.push({
				id: cartItemId,
				menuItemId: item.id,
				name: item.name,
				price: item.price,
				quantity,
				addons,
				...(modifiers.length > 0 ? { modifiers } : {}),
				restaurantId: restId,
				restaurantName: restName,
				...(item.image ? { image: item.image } : {}),
				...(item.currency ? { currency: item.currency } : {}),
				...(item.unit ? { unit: item.unit } : {}),
				...(item.discount_mode ? { discount_mode: item.discount_mode } : {}),
				...(item.discount_tiers?.length ? { discount_tiers: item.discount_tiers } : {}),
				...(item.discount_starts_at ? { discount_starts_at: item.discount_starts_at } : {}),
				...(item.discount_ends_at ? { discount_ends_at: item.discount_ends_at } : {})
			});
		}

		this.syncLegacyFromBaskets();
		this.persist();
		pixel.trackAddToCart({
			id: item.id,
			name: item.name,
			price: item.price,
			quantity,
			restaurantName: restName
		});
		return true;
	}

	updateQuantity(cartItemId: string, delta: number) {
		for (const key of Object.keys(this.baskets)) {
			const basket = this.baskets[key];
			const idx = basket.items.findIndex((i) => i.id === cartItemId);
			if (idx > -1) {
				basket.items[idx].quantity += delta;
				if (basket.items[idx].quantity <= 0) {
					basket.items.splice(idx, 1);
				}
				if (basket.items.length === 0) {
					delete this.baskets[key];
				}
				break;
			}
		}
		this.syncLegacyFromBaskets();
		this.persist();
	}

	removeItem(cartItemId: string) {
		for (const key of Object.keys(this.baskets)) {
			const basket = this.baskets[key];
			basket.items = basket.items.filter((i) => i.id !== cartItemId);
			if (basket.items.length === 0) {
				delete this.baskets[key];
			}
		}
		this.syncLegacyFromBaskets();
		this.persist();
	}

	removeStoreBasket(restId: string) {
		delete this.baskets[restId];
		this.syncLegacyFromBaskets();
		this.persist();
	}

	applyCoupon(code: string, discount: number) {
		this.couponCode = code;
		this.discountAmount = discount;
		this.persist();
	}

	/**
	 * Entry point for "Use" on a coupon pill in <PromoClaimStrip /> or the /offers hub. Persists
	 * the code onto the cart either way; if the cart already has items it validates the coupon
	 * immediately against the current itemsTotal so the discount shows right away, otherwise it
	 * just saves the code as pending -- the checkout quote already sends `couponCode` with every
	 * request, so it is picked up automatically the moment items get added.
	 */
	async applyCouponCode(code: string, meta?: { merchantId?: string }): Promise<void> {
		const normalized = code.trim().toUpperCase();
		if (!normalized) return;

		if (this.items.length === 0) {
			this.couponCode = normalized;
			this.persist();
			toast.info(`Coupon ${normalized} saved — it will apply automatically at checkout`);
			return;
		}

		try {
			const res = await api.post<{ discount_amount: number; final_amount: number }>(
				'/promotions/coupons/validate',
				{
					code: normalized,
					order_amount: Math.round(this.itemsTotal),
					...(meta?.merchantId ? { merchant_id: meta.merchantId } : {})
				}
			);
			this.couponCode = normalized;
			this.discountAmount = res.data?.discount_amount ?? 0;
			this.persist();
			toast.success(`Coupon ${normalized} applied!`);
		} catch (e) {
			const msg = e instanceof ApiError ? e.message : 'Could not apply this coupon';
			toast.error(msg);
		}
	}

	removeCoupon() {
		this.couponCode = '';
		this.discountAmount = 0;
		this.persist();
	}

	clearActiveMode() {
		if (this.effectiveCheckoutMode === 'food') {
			const fb = this.foodBasket;
			if (fb) delete this.baskets[fb.restaurantId];
		} else {
			for (const b of this.shoppingBaskets) {
				delete this.baskets[b.restaurantId];
			}
			this.sourcingItems = [];
		}
		this.discountAmount = 0;
		this.couponCode = '';
		this.syncLegacyFromBaskets();
		this.persist();
	}

	clear() {
		this.restaurantId = null;
		this.restaurantName = '';
		this.items = [];
		this.baskets = {};
		this.sourcingItems = [];
		this.discountAmount = 0;
		this.couponCode = '';
		this.orderMode = 'delivery';
		this.tableNumber = '';
		this.curbsideVehicle = '';
		this.persist();
	}
}

export const cart = new CartStore();
