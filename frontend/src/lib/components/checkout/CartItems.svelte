<script lang="ts">
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { t, i18n, formatPrice, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { ShoppingBag, Trash2, Plus, Minus, Tag, Truck, Sparkles, Store, UtensilsCrossed, Car } from 'lucide-svelte';
	import { money, pickLocale, type CheckoutState, type Quote } from './checkout-state.svelte';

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

	const itemErrors = $derived(
		new Map((quote?.item_errors ?? []).map((e) => [e.product_id, e.reason ?? '']))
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
				order_amount: cart.itemsTotal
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
				subtotal: cart.itemsTotal,
				delivery_fee: cart.deliveryFee,
				merchant_ids: cart.basketsList.map((b) => b.restaurantId)
			});
			if (res.success && res.data) {
				eligibleCoupons = res.data.eligible_coupons || [];
				bestSavings = Number(res.data.savings_bdt || 0);
				if (res.data.best_coupon) {
					cart.applyCoupon(res.data.best_coupon.code, res.data.best_coupon.savings_bdt);
					toast.success(
						isBn
							? `সেরা কুপন "${res.data.best_coupon.code}" অ্যাপ্লাই হয়েছে (সাশ্রয় ${formatPrice(res.data.best_coupon.savings_bdt, quote?.currency || country.current.currency)})!`
							: `Applied best coupon "${res.data.best_coupon.code}" (saves ${formatPrice(res.data.best_coupon.savings_bdt, quote?.currency || country.current.currency)})!`
					);
				} else {
					toast.info(isBn ? 'এই মুহূর্তে কোনো প্রযোজ্য কুপন নেই' : 'No eligible coupons found for this cart total');
				}
			}
		} catch {
			toast.error(isBn ? 'সেরা কুপন খোঁজা যায়নি' : 'Failed to scan best coupons');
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
								? (isBn ? `ডাইন-ইন QR টেবিল অর্ডার (${cart.tableNumber || 'Table'})` : `Dine-In QR Table Order (${cart.tableNumber || 'Table'})`)
								: (isBn ? `কার্বসাইড এক্সপ্রেস পিকআপ (${formatPrice(0, quote?.currency || country.current.currency)} ডেলিভারি ফি)` : 'Curbside Express Pickup (Zero Delivery Fee)')}
						</p>
						<p class="text-[11px] text-slate-600 dark:text-slate-400">
							{cart.orderMode === 'dine_in'
								? (isBn ? 'খাবার সরাসরি আপনার টেবিলে পৌঁছে যাবে' : 'Dishes served straight to your table')
								: (isBn ? 'গাড়ি/বাইকের তথ্য লিখলে পার্কিংয়ে খাবার দেওয়া হবে' : 'Delivered directly to your vehicle outside')}
						</p>
					</div>
				</div>
				<Button
					variant="outline"
					size="sm"
					onclick={() => cart.setServiceMode('delivery', '', '')}
					class="rounded-xl text-xs font-bold cursor-pointer"
				>
					{isBn ? 'হোম ডেলিভারিতে ফিরুন' : 'Switch to Delivery'}
				</Button>
			</CardContent>
			{#if cart.orderMode === 'curbside'}
				<div class="px-5 pb-4">
					<Input
						value={cart.curbsideVehicle}
						oninput={(e) => (cart.curbsideVehicle = (e.currentTarget as HTMLInputElement).value)}
						placeholder={isBn ? 'গাড়ির মডেল/রঙ/নম্বর (যেমন: White Corolla - 12-3456)' : 'Vehicle model / color / plate (e.g. White Sedan DHA-12)'}
						class="h-10 rounded-xl text-xs bg-white dark:bg-slate-900"
					/>
				</div>
			{/if}
		</Card>
	{/if}

	<!-- Multi-Merchant Grouped Cart Cards -->
	{#each cart.basketsList as basket (basket.restaurantId)}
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
						{basket.items.reduce((a, b) => a + b.quantity, 0)} {isBn ? 'টি আইটেম' : 'items'}
					</Badge>
					{#if cart.isMultiMerchant}
						<button
							type="button"
							onclick={() => cart.removeStoreBasket(basket.restaurantId)}
							class="text-[11px] font-bold text-rose-600 hover:underline cursor-pointer"
						>
							{isBn ? 'শপ সরান' : 'Remove shop'}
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
					{@const addonTotal = item.addons.reduce((a, b) => a + b.price, 0)}
					{@const itemSubtotal = (item.price + addonTotal) * item.quantity}
					{@const err = !cart.isMultiMerchant ? itemErrors.get(item.menuItemId) : undefined}
					<div class="flex items-start justify-between gap-3 sm:gap-4 pt-4 first:pt-0">
						{#if item.image}
							<img src={item.image} alt={item.name} class="w-12 h-12 sm:w-14 sm:h-14 rounded-xl object-cover shrink-0 bg-slate-100 dark:bg-slate-800" loading="lazy" />
						{/if}
						<div class="flex-1 min-w-0">
							<div class="font-bold text-slate-900 dark:text-white text-sm">{item.name}</div>
							<div class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
								{t('unit_price')}: {formatPrice(item.price, quote?.currency)}
							</div>
							{#if item.addons.length > 0}
								<div class="text-[11px] mt-1 flex flex-wrap gap-1">
									{#each item.addons as ad}
										<span class="bg-emerald-50 dark:bg-emerald-950/30 text-emerald-700 dark:text-emerald-400 px-2 py-0.5 rounded-md font-semibold">
											+ {ad.name} ({formatPrice(ad.price, quote?.currency)})
										</span>
									{/each}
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
								{formatPrice(itemSubtotal, quote?.currency)}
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

	<!-- Promo Coupon + Auto Best-Coupon Finder -->
	<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900">
		<CardContent class="p-5 sm:p-6 space-y-3">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div class="flex items-center gap-2 text-xs font-bold text-slate-800 dark:text-slate-200">
					<Tag class="w-4 h-4 text-[#00EB79]" />
					<span>{t('promo_coupon')}</span>
				</div>
				<Button
					type="button"
					variant="outline"
					size="sm"
					disabled={findingBest}
					onclick={findBestCoupon}
					class="h-8 px-3 rounded-xl text-[11px] font-bold border-emerald-200 dark:border-emerald-800 text-emerald-700 dark:text-emerald-300 bg-emerald-50/70 dark:bg-emerald-950/40 gap-1 cursor-pointer"
				>
					<Sparkles class="w-3.5 h-3.5 text-[#00EB79]" />
					{findingBest ? (isBn ? 'খোঁজা হচ্ছে...' : 'Scanning...') : (isBn ? 'সেরা কুপন খুঁজুন' : 'Find Best Coupon')}
				</Button>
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
				<form
					class="flex items-center gap-2"
					onsubmit={(e) => {
						e.preventDefault();
						applyCoupon();
					}}
				>
					<Input
						bind:value={couponInput}
						placeholder="KAZI50"
						class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 font-mono text-xs uppercase text-slate-900 dark:text-white"
					/>
					<Button
						type="submit"
						variant="outline"
						class="h-10 px-4 rounded-xl text-xs font-bold border-slate-200 dark:border-slate-700 hover:border-[#00EB79] hover:text-[#00EB79] cursor-pointer"
						disabled={validatingCoupon}
					>
						{t('apply')}
					</Button>
				</form>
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
