<script lang="ts">
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { t, i18n, formatPrice, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { ShoppingBag, Trash2, Plus, Minus, Tag, Truck, Sparkles, Store, UtensilsCrossed, Car, Ticket, ChevronRight, ShieldCheck, Clock } from 'lucide-svelte';
	import { money, pickLocale, type CheckoutState, type Quote } from './checkout-state.svelte';
	import VoucherDrawer, { type DrawerVoucher } from './VoucherDrawer.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { formatVoucherBadge } from '$lib/utils/voucher-format';
	import { formatTierRewardLabel } from '$lib/utils/product-tiers';

	interface EligibleCoupon {
		id: string;
		code: string;
		title: string;
		title_bn?: string | null;
		type: string;
		savings_bdt: number;
	}

	let { co, quote }: { co: CheckoutState; quote: Quote | null } = $props();

	let isBn = $derived(i18n.isBangla);
	let couponInput = $state('');
	let validatingCoupon = $state(false);
	let findingBest = $state(false);
	let bestSavings = $state(0);
	let eligibleCoupons = $state<EligibleCoupon[]>([]);
	let walletVouchers = $state<DrawerVoucher[]>([]);
	let loadingVouchers = $state(false);
	let voucherDrawerOpen = $state(false);

	const subtotalMinor = $derived(
		quote?.subtotal != null ? quote.subtotal : Math.round((cart.activeItemsTotal || 0) * 100)
	);
	const deliveryFeeMinor = $derived(
		quote?.delivery_fee != null ? quote.delivery_fee : Math.round((cart.deliveryFee || 0) * 100)
	);
	const readyVoucherCount = $derived(
		walletVouchers.filter(
			(v) => v.is_vertical_eligible && (!v.min_order_amount || subtotalMinor >= v.min_order_amount)
		).length
	);
	const nextUnlockVoucher = $derived.by(() => {
		const locked = walletVouchers
			.filter((v) => v.is_vertical_eligible && !!v.min_order_amount && subtotalMinor < v.min_order_amount)
			.sort((a, b) => (a.min_order_amount || 0) - (b.min_order_amount || 0));
		return locked[0] ?? null;
	});

	async function loadWalletVouchers() {
		loadingVouchers = true;
		try {
			const mids = cart.activeBaskets.map((b) => b.restaurantId).filter(Boolean).join(',');
			const qs = mids ? `?merchant_ids=${encodeURIComponent(mids)}` : '';
			const res = await api.get<{ vouchers: DrawerVoucher[] }>(`/offers/wallet/eligible${qs}`);
			walletVouchers = res.data?.vouchers ?? [];
		} catch {
			walletVouchers = [];
		} finally {
			loadingVouchers = false;
		}
	}

	$effect(() => {
		void country.code;
		void cart.activeBaskets.length;
		loadWalletVouchers();
	});

	const itemErrors = $derived(
		new Map(
			(quote?.item_errors ?? []).map((e) => [
				e.product_id,
				(e as { message?: string; reason?: string }).message || e.reason || ''
			])
		)
	);

	const freeRemaining = $derived(quote?.free_delivery_remaining ?? null);
	const freeProgress = $derived(
		quote && freeRemaining && freeRemaining > 0
			? Math.min(100, Math.round((quote.subtotal / (quote.subtotal + freeRemaining)) * 100))
			: 100
	);

	async function applyCoupon(overrideCode?: string) {
		const code = (overrideCode ?? couponInput).trim().toUpperCase();
		if (!code) {
			toast.error(t('co_coupon_enter'));
			return;
		}
		validatingCoupon = true;
		try {
			const res = await api.post<{ code: string; discount_amount?: number; is_valid?: boolean }>('/orders/coupons/validate', {
				code,
				order_amount: cart.activeItemsTotal
			});
			if (res.success && res.data) {
				const found = eligibleCoupons.find((c) => c.code.toUpperCase() === code);
				cart.applyCoupon(res.data.code || code, found?.savings_bdt || Number(res.data.discount_amount || 0));
				couponInput = '';
				toast.success(t('co_coupon_ok', { code: res.data.code || code }));
			} else {
				toast.error(res.error ? pickLocale(res.error) : t('co_coupon_bad'));
			}
		} catch (e) {
			toast.error(e instanceof Error && e.message.includes('|') ? pickLocale(e.message) : t('co_coupon_bad'));
		} finally {
			validatingCoupon = false;
		}
	}

	async function findBestCoupon() {
		findingBest = true;
		try {
			const res = await api.post<{
				best_coupon: EligibleCoupon | null;
				savings_bdt: number;
				eligible_coupons: EligibleCoupon[];
			}>('/orders/coupons/best', {
				subtotal: cart.activeItemsTotal,
				delivery_fee: cart.deliveryFee,
				merchant_ids: cart.activeBaskets.map((b) => b.restaurantId)
			});
			if (res.success && res.data) {
				eligibleCoupons = res.data.eligible_coupons || [];
				bestSavings = Number(res.data.savings_bdt || 0);
				if (res.data.best_coupon) {
					cart.applyCoupon(res.data.best_coupon.code, res.data.best_coupon.savings_bdt);
					toast.success(
						`Applied best coupon "${res.data.best_coupon.code}" (saves ${formatPrice(res.data.best_coupon.savings_bdt, quote?.currency || country.current.currency)})!`
					);
				} else {
					toast.info(t('ui_no_eligible_coupons_found_for_this_cart_to'));
				}
			}
		} catch {
			toast.error(t('ui_failed_to_scan_best_coupons'));
		} finally {
			findingBest = false;
		}
	}

	$effect(() => {
		if (!cart.isMultiMerchant && quote?.coupon_error && cart.couponCode) {
			toast.error(pickLocale(quote.coupon_error));
			cart.removeCoupon();
		}
	});
</script>

<div class="space-y-6">
	<!-- Order Mode Banner for Dine-In QR / Curbside -->
	{#if cart.orderMode === 'dine_in' || cart.orderMode === 'curbside'}
		<Card class="rounded-3xl border-emerald-200 dark:border-emerald-900 bg-emerald-50/70 dark:bg-emerald-950/20">
			<CardContent class="p-4 sm:p-5 flex flex-wrap items-center justify-between gap-3">
				<div class="flex items-center gap-3">
					<div class="w-10 h-10 rounded-xl bg-[#00EB79] text-[#04110D] flex items-center justify-center shrink-0">
						{#if cart.orderMode === 'dine_in'}<UtensilsCrossed class="w-5 h-5" />{:else}<Car class="w-5 h-5" />{/if}
					</div>
					<div>
						<p class="text-xs sm:text-sm font-extrabold text-slate-900 dark:text-white">
							{cart.orderMode === 'dine_in'
								? (`Dine-In QR Table Order (${cart.tableNumber || 'Table'})`)
								: ('Curbside Express Pickup (Zero Delivery Fee)')}
						</p>
						<p class="text-[11px] text-slate-600 dark:text-slate-400">
							{cart.orderMode === 'dine_in'
								? (t('ui_dishes_served_straight_to_your_table'))
								: (t('ui_delivered_directly_to_your_vehicle_outside'))}
						</p>
					</div>
				</div>
				<Button
					variant="outline"
					size="sm"
					onclick={() => cart.setServiceMode('delivery', '', '')}
					class="rounded-xl text-xs font-bold cursor-pointer"
				>
					{t('ui_switch_to_delivery')}
				</Button>
			</CardContent>
			{#if cart.orderMode === 'curbside'}
				<div class="px-5 pb-4">
					<Input
						value={cart.curbsideVehicle}
						oninput={(e) => (cart.curbsideVehicle = (e.currentTarget as HTMLInputElement).value)}
						placeholder={getCountryPlaceholders(country.code, country.current).vehicleExample}
						class="h-10 rounded-xl text-xs bg-white dark:bg-slate-900"
					/>
				</div>
			{/if}
		</Card>
	{/if}

	<!-- Multi-Merchant Grouped Cart Cards -->
	{#each cart.activeBaskets as basket (basket.restaurantId)}
		<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900 overflow-hidden">
			<CardHeader class="p-5 sm:p-6 border-b border-slate-100 dark:border-slate-800 flex flex-row items-center justify-between gap-2">
				<CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
					{#if cart.isMultiMerchant}
						<Store class="w-4 h-4 text-[#00EB79]" />
						<span>{basket.restaurantName}</span>
					{:else}
						<ShoppingBag class="w-4 h-4 text-[#00EB79]" />
						<span>{t('ordered_items')}</span>
					{/if}
				</CardTitle>
				<div class="flex items-center gap-2">
					<Badge variant="outline" class="border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400 text-xs font-bold">
						{basket.items.reduce((a, b) => a + b.quantity, 0)} {t('ui_items')}
					</Badge>
					{#if cart.isMultiMerchant}
						<button
							type="button"
							onclick={() => cart.removeStoreBasket(basket.restaurantId)}
							class="text-[11px] font-bold text-rose-600 hover:underline cursor-pointer"
						>
							{t('ui_remove_shop')}
						</button>
					{/if}
				</div>
			</CardHeader>

			{#if !cart.isMultiMerchant && freeRemaining !== null && cart.orderMode === 'delivery'}
				<div class="px-6 pt-4">
					<div class="flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-300">
						<Truck class="w-4 h-4 text-[#00EB79]" />
						<span>
							{freeRemaining > 0
								? t('co_free_delivery_progress', { amount: money(freeRemaining, quote?.currency) })
								: t('co_free_delivery_unlocked')}
						</span>
					</div>
					<div class="mt-2 h-1.5 rounded-full bg-slate-100 dark:bg-slate-800 overflow-hidden">
						<div class="h-full bg-[#00EB79] transition-all" style="width: {freeProgress}%"></div>
					</div>
				</div>
			{/if}

			<div class="divide-y divide-slate-100 dark:divide-slate-800 p-5 sm:p-6 space-y-4">
				{#each basket.items as item (item.id)}
					{@const addonIds = new Set((item.addons || []).map((a) => a.id))}
					{@const addonTotal = (item.addons || []).reduce((a, b) => a + (Number(b.price) || 0) * (b.quantity ?? 1), 0)}
					{@const modTotal = (item.modifiers || []).reduce(
						(ms, g) =>
							ms +
							(g.options || []).reduce(
								(os, o) => os + (addonIds.has(o.id) ? 0 : Number(o.price) || 0),
								0
							),
						0
					)}
					{@const modOptionIds = new Set((item.modifiers || []).flatMap((m) => (m.options || []).map((o) => o.id)))}
					{@const extraAddons = (item.addons || []).filter((ad) => !modOptionIds.has(ad.id))}
					{@const itemCurr = quote?.currency || item.currency || country.current.currency}
					{@const tierEval = cart.getItemTierEval(item)}
					{@const itemSubtotal = tierEval.effectiveLineMinor / 100}
					{@const itemBaseSubtotal = tierEval.baseLineMinor / 100}
					{@const itemUnitMinor = Math.round(cart.getItemUnitWithExtras(item) * 100)}
					{@const qtyToUnlockNext =
						tierEval.nextTier && item.discount_mode === 'tiered_quantity'
							? Math.max(1, tierEval.deltaToNext)
							: tierEval.nextTier && itemUnitMinor > 0
								? Math.max(1, Math.ceil(tierEval.deltaToNext / itemUnitMinor))
								: 1}
					{@const fmtItemMajor = (major: number) => formatPrice(major, itemCurr)}
					{@const err = !cart.isMultiMerchant ? itemErrors.get(item.menuItemId) : undefined}
					<div class="flex items-start justify-between gap-3 sm:gap-4 pt-4 first:pt-0">
						{#if item.image}
							<img src={item.image} alt={item.name} class="w-12 h-12 sm:w-14 sm:h-14 rounded-xl object-cover shrink-0 bg-slate-100 dark:bg-slate-800" loading="lazy" />
						{/if}
						<div class="flex-1 min-w-0">
							<div class="font-bold text-slate-900 dark:text-white text-sm">{item.name}</div>
							<div class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
								{t('unit_price')}: {formatPrice(item.price, quote?.currency || item.currency || country.current.currency)}
							</div>
							{#if item.modifiers && item.modifiers.length > 0}
								<div class="mt-1.5 space-y-1">
									{#each item.modifiers as mod}
										{#if mod.options && mod.options.length > 0}
											<div class="text-[11px] flex items-center flex-wrap gap-1">
												<span class="font-bold text-slate-600 dark:text-slate-300">{mod.group_name}:</span>
												{#each mod.options as opt}
													<span class="bg-emerald-50 dark:bg-emerald-950/30 text-emerald-700 dark:text-emerald-400 px-2 py-0.5 rounded-md font-semibold">
														{opt.name}{#if opt.price > 0} (+{formatPrice(opt.price, quote?.currency || item.currency || country.current.currency)}){/if}
													</span>
												{/each}
											</div>
										{/if}
									{/each}
								</div>
							{/if}
							{#if extraAddons.length > 0}
								<div class="text-[11px] mt-1 flex flex-wrap gap-1">
									{#each extraAddons as ad}
										<span class="bg-emerald-50 dark:bg-emerald-950/30 text-emerald-700 dark:text-emerald-400 px-2 py-0.5 rounded-md font-semibold">
											+ {ad.name}{#if (ad.quantity ?? 1) > 1} ×{ad.quantity}{/if}{#if ad.price > 0} ({formatPrice(ad.price, quote?.currency || item.currency || country.current.currency)}){/if}
										</span>
									{/each}
								</div>
							{/if}
							{#if tierEval.discountMinor > 0}
								<div class="mt-1.5 inline-flex items-center gap-1 rounded-lg bg-emerald-50 dark:bg-emerald-950/30 border border-emerald-200/70 dark:border-emerald-800/60 px-2 py-0.5 text-[11px] font-bold text-emerald-700 dark:text-emerald-300">
									<Sparkles class="w-3 h-3 shrink-0" />
									<span>Unlocked tier savings (-{formatPrice(tierEval.discountMinor / 100, itemCurr)})</span>
								</div>
							{/if}
							{#if tierEval.nextTier}
								<div class="mt-1.5 flex flex-wrap items-center gap-1.5 rounded-lg bg-indigo-50/80 dark:bg-indigo-950/30 border border-indigo-200/70 dark:border-indigo-800/60 px-2.5 py-1 text-[11px] font-semibold text-indigo-700 dark:text-indigo-300">
									<Tag class="w-3 h-3 shrink-0" />
									<span>
										{#if item.discount_mode === 'tiered_quantity'}
											Add {tierEval.deltaToNext} more {item.unit || 'pcs'} to unlock {formatTierRewardLabel(tierEval.nextTier, fmtItemMajor, item.unit || 'ea')}
										{:else}
											Add {formatPrice(tierEval.deltaToNext / 100, itemCurr)} more to unlock {formatTierRewardLabel(tierEval.nextTier, fmtItemMajor, item.unit || 'ea')}
										{/if}
									</span>
									<button
										type="button"
										onclick={() => cart.updateQuantity(item.id, qtyToUnlockNext)}
										class="ml-auto rounded-md bg-indigo-600 hover:bg-indigo-700 text-white px-2 py-0.5 text-[10px] font-bold cursor-pointer transition-colors"
									>
										+{qtyToUnlockNext}
									</button>
								</div>
							{/if}
							{#if err !== undefined}
								<div class="text-[11px] font-bold text-rose-600 mt-1">
									{err ? pickLocale(err) : t('co_item_unavailable')}
								</div>
							{/if}
						</div>

						<div class="flex items-center gap-2 sm:gap-4">
							<div class="flex items-center gap-1.5 bg-slate-100 dark:bg-slate-800 p-1 rounded-xl">
								<button
									type="button"
									aria-label="-"
									onclick={() => cart.updateQuantity(item.id, -1)}
									class="w-7 h-7 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700 shadow-2xs cursor-pointer"
								>
									<Minus class="w-3 h-3" />
								</button>
								<span class="w-5 text-center text-xs font-bold text-slate-900 dark:text-white">{formatNumber(item.quantity)}</span>
								<button
									type="button"
									aria-label="+"
									onclick={() => cart.updateQuantity(item.id, 1)}
									class="w-7 h-7 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700 shadow-2xs cursor-pointer"
								>
									<Plus class="w-3 h-3" />
								</button>
							</div>
							<div class="text-right min-w-[56px] font-black text-slate-900 dark:text-white text-sm">
								{#if tierEval.discountMinor > 0}
									<div class="text-[10px] font-semibold text-slate-400 line-through">
										{formatPrice(itemBaseSubtotal, itemCurr)}
									</div>
								{/if}
								{formatPrice(itemSubtotal, itemCurr)}
							</div>
							<button
								type="button"
								aria-label={t('remove')}
								onclick={() => cart.removeItem(item.id)}
								class="text-slate-400 dark:text-slate-500 hover:text-rose-600 transition-colors cursor-pointer"
							>
								<Trash2 class="w-4 h-4" />
							</button>
						</div>
					</div>
				{/each}
			</div>
		</Card>
	{/each}

	<!-- Promo Coupon + 1-Tap Voucher Drawer -->
	<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900">
		<CardContent class="p-5 sm:p-6 space-y-3">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div class="flex items-center gap-2 text-xs font-bold text-slate-800 dark:text-slate-200">
					<Tag class="w-4 h-4 text-[#00EB79]" />
					<span>{t('promo_coupon')}</span>
				</div>
				<div class="flex items-center gap-1.5">
					<Button
						type="button"
						variant="outline"
						size="sm"
						onclick={() => (voucherDrawerOpen = true)}
						class="h-8 px-3 rounded-xl text-[11px] font-bold border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 gap-1 cursor-pointer"
					>
						<Ticket class="w-3.5 h-3.5 text-emerald-600 dark:text-[#00EB79]" />
						{t('ui_vouchers_available', { p0: String(readyVoucherCount) })}
						<ChevronRight class="w-3 h-3" />
					</Button>
					<Button
						type="button"
						variant="outline"
						size="sm"
						disabled={findingBest}
						onclick={findBestCoupon}
						class="h-8 px-3 rounded-xl text-[11px] font-bold border-emerald-200 dark:border-emerald-800 text-emerald-700 dark:text-emerald-300 bg-emerald-50/70 dark:bg-emerald-950/40 gap-1 cursor-pointer"
					>
						<Sparkles class="w-3.5 h-3.5 text-[#00EB79]" />
						{findingBest ? (t('ui_scanning')) : (t('ui_find_best_coupon'))}
					</Button>
				</div>
			</div>

			{#if cart.couponCode}
				<div class="p-3 rounded-xl bg-emerald-50 dark:bg-emerald-950/40 border border-emerald-200 dark:border-emerald-800 flex items-center justify-between text-xs text-emerald-700 dark:text-emerald-400 font-bold">
					<span>
						{cart.couponCode}
						{#if !cart.isMultiMerchant && quote && quote.discount > 0}
							: - {money(quote.discount, quote.currency)}
						{:else if cart.discountAmount > 0}
							: - {formatPrice(cart.discountAmount, quote?.currency || country.current.currency)}
						{/if}
					</span>
					<button
						type="button"
						onclick={() => cart.removeCoupon()}
						class="text-rose-600 dark:text-rose-400 hover:underline text-[11px] cursor-pointer"
					>
						{t('remove')}
					</button>
				</div>
			{:else}
				<button
					type="button"
					onclick={() => (voucherDrawerOpen = true)}
					class="w-full flex items-center justify-between gap-3 px-3.5 py-2.5 rounded-2xl border border-dashed border-emerald-300 dark:border-emerald-700/60 bg-emerald-50/40 dark:bg-emerald-950/20 hover:bg-emerald-50/80 dark:hover:bg-emerald-950/35 transition-colors cursor-pointer text-left"
				>
					<div class="flex items-center gap-2.5 min-w-0">
						<Ticket class="w-4 h-4 text-emerald-600 dark:text-[#00EB79] shrink-0" />
						<div class="min-w-0">
							<p class="text-xs font-bold text-slate-800 dark:text-white truncate">
								{#if readyVoucherCount > 0}
									{t('ui_vouchers_available', { p0: String(readyVoucherCount) })} — Tap to apply
								{:else if nextUnlockVoucher}
									{t('ui_add_more_to_unlock', {
										p0: formatCurrency(
											Math.max(0, (nextUnlockVoucher.min_order_amount || 0) - subtotalMinor),
											country.current,
											{ isMinorUnits: true }
										)
									})} ({formatVoucherBadge(nextUnlockVoucher)})
								{:else}
									Select a voucher or enter a promo code
								{/if}
							</p>
						</div>
					</div>
					<ChevronRight class="w-4 h-4 text-emerald-600 dark:text-[#00EB79] shrink-0" />
				</button>
			{/if}

			{#if eligibleCoupons.length > 0}
				<div class="flex flex-wrap gap-2 pt-1">
					{#each eligibleCoupons as ec (ec.code)}
						<button
							type="button"
							onclick={() => applyCoupon(ec.code)}
							class="text-[11px] font-bold px-2.5 py-1 rounded-lg border transition-colors cursor-pointer {cart.couponCode === ec.code
								? 'bg-[#00EB79] text-[#04110D] border-[#00EB79]'
								: 'bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 hover:border-[#00EB79]'}"
						>
							{ec.code} (-{formatPrice(ec.savings_bdt, quote?.currency || country.current.currency)})
						</button>
					{/each}
				</div>
			{/if}
		</CardContent>
	</Card>

	<VoucherDrawer
		bind:open={voucherDrawerOpen}
		vouchers={walletVouchers}
		loading={loadingVouchers}
		{subtotalMinor}
		{deliveryFeeMinor}
		appliedCode={cart.couponCode}
		validating={validatingCoupon}
		onApply={(code) => applyCoupon(code)}
		onRemove={() => cart.removeCoupon()}
	/>

	<!-- Verified Sourcing (Concierge) Group when sourcingItems exist -->
	{#if cart.sourcingItems.length > 0}
		<Card class="rounded-3xl border-emerald-300/70 dark:border-emerald-800/60 shadow-xs bg-white dark:bg-slate-900 overflow-hidden">
			<CardHeader class="pb-3 bg-emerald-50/70 dark:bg-emerald-950/30 border-b border-emerald-100 dark:border-emerald-900/50">
				<div class="flex flex-wrap items-center justify-between gap-2">
					<CardTitle class="text-sm font-black flex items-center gap-2 text-emerald-900 dark:text-emerald-200">
						<ShieldCheck class="w-4 h-4 text-emerald-600 dark:text-[#00EB79]" />
						<span>Verified Sourcing</span>
						<Badge class="bg-emerald-600 text-white text-[10px] font-bold">{cart.sourcingCount}</Badge>
					</CardTitle>
					<a href="/sourcing/checkout">
						<Button size="sm" class="bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] font-black text-xs rounded-xl h-8 px-3">
							Checkout Verified Sourcing →
						</Button>
					</a>
				</div>
			</CardHeader>
			<CardContent class="p-4 sm:p-5 divide-y divide-slate-100 dark:divide-slate-800">
				{#each cart.sourcingItems as sItem (sItem.candidate_key)}
					<div class="py-3 first:pt-0 last:pb-0 flex items-center justify-between gap-3">
						<div class="flex items-center gap-3 min-w-0">
							{#if sItem.image_url}
								<img src={sItem.image_url} alt={sItem.title} class="w-12 h-12 rounded-xl object-cover border border-slate-200 dark:border-slate-700 shrink-0" />
							{:else}
								<div class="w-12 h-12 rounded-xl bg-slate-100 dark:bg-slate-800 flex items-center justify-center shrink-0">
									<ShoppingBag class="w-5 h-5 text-slate-400" />
								</div>
							{/if}
							<div class="min-w-0">
								<p class="text-xs font-bold text-slate-900 dark:text-white truncate">{sItem.title}</p>
								<div class="flex items-center gap-2 mt-0.5 text-[11px] text-slate-500">
									<span class="font-mono font-bold text-slate-700 dark:text-slate-300">
										{formatCurrency(((sItem.total_price_minor || 0) * (sItem.quantity || 1)) / 100, country.current)}
									</span>
									<span class="inline-flex items-center gap-0.5 text-[10px]">
										<Clock class="w-2.5 h-2.5" /> {sItem.eta_label}
									</span>
								</div>
							</div>
						</div>
						<div class="flex items-center gap-1.5 shrink-0">
							<div class="inline-flex items-center gap-1 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 p-0.5">
								<button
									type="button"
									onclick={() => cart.updateSourcingQuantity(sItem.candidate_key, sItem.quantity - 1)}
									class="w-6 h-6 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-200 cursor-pointer"
									aria-label="Decrease quantity"
								>
									<Minus class="w-3 h-3" />
								</button>
								<span class="w-5 text-center text-xs font-black font-mono">{sItem.quantity}</span>
								<button
									type="button"
									onclick={() => cart.updateSourcingQuantity(sItem.candidate_key, sItem.quantity + 1)}
									class="w-6 h-6 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-200 cursor-pointer"
									aria-label="Increase quantity"
								>
									<Plus class="w-3 h-3" />
								</button>
							</div>
							<button
								type="button"
								onclick={() => cart.removeSourcingItem(sItem.candidate_key)}
								class="p-1.5 text-slate-400 hover:text-rose-600 cursor-pointer"
								aria-label="Remove item"
							>
								<Trash2 class="w-3.5 h-3.5" />
							</button>
						</div>
					</div>
				{/each}
			</CardContent>
		</Card>
	{/if}

	<!-- Restaurant Note & Cutlery -->
	<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900">
		<CardContent class="p-5 sm:p-6 space-y-4">
			<div>
				<label for="co-rest-note" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">
					{t('co_restaurant_note')}
				</label>
				<Input
					id="co-rest-note"
					bind:value={co.restaurantNote}
					maxlength={200}
					placeholder={t('co_restaurant_note_ph')}
					class="h-11 rounded-xl bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-xs"
				/>
			</div>
			<label class="flex items-start gap-3 cursor-pointer select-none">
				<input type="checkbox" bind:checked={co.noCutlery} class="mt-0.5 w-4 h-4 accent-[#00EB79]" />
				<span>
					<span class="block text-xs font-bold text-slate-800 dark:text-slate-200">{t('co_no_cutlery')}</span>
					<span class="block text-[11px] text-slate-500 dark:text-slate-400">{t('co_no_cutlery_desc')}</span>
				</span>
			</label>
		</CardContent>
	</Card>
</div>
