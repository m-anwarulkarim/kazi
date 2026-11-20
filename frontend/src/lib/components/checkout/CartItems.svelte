<script lang="ts">
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { t, formatPrice, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { ShoppingBag, Trash2, Plus, Minus, Tag, Truck } from 'lucide-svelte';
	import { money, pickLocale, type CheckoutState, type Quote } from './checkout-state.svelte';

	let { co, quote }: { co: CheckoutState; quote: Quote | null } = $props();

	let couponInput = $state('');
	let validatingCoupon = $state(false);

	const itemErrors = $derived(
		new Map((quote?.item_errors ?? []).map((e) => [e.product_id, e.reason ?? '']))
	);

	const freeRemaining = $derived(quote?.free_delivery_remaining ?? null);
	const freeProgress = $derived(
		quote && freeRemaining && freeRemaining > 0
			? Math.min(100, Math.round((quote.subtotal / (quote.subtotal + freeRemaining)) * 100))
			: 100
	);

	async function applyCoupon() {
		const code = couponInput.trim().toUpperCase();
		if (!code) {
			toast.error(t('co_coupon_enter'));
			return;
		}
		validatingCoupon = true;
		try {
			const res = await api.post<{ code: string; is_valid?: boolean }>('/orders/coupons/validate', {
				code,
				order_amount: cart.itemsTotal
			});
			if (res.success && res.data) {
				// The discount itself comes from the server quote.
				cart.applyCoupon(res.data.code || code, 0);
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

	$effect(() => {
		if (quote?.coupon_error && cart.couponCode) {
			toast.error(pickLocale(quote.coupon_error));
			cart.removeCoupon();
		}
	});
</script>

<div class="space-y-6">
	<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900 overflow-hidden">
		<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800 flex flex-row items-center justify-between">
			<CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
				<ShoppingBag class="w-4 h-4 text-[#00EB79]" />
				<span>{t('ordered_items')}</span>
			</CardTitle>
			<Badge variant="outline" class="border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400 text-xs font-bold">
				{t('items_count', { count: cart.totalCount })}
			</Badge>
		</CardHeader>

		{#if freeRemaining !== null}
			<div class="px-6 pt-4">
				<div class="flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-300">
					<Truck class="w-4 h-4 text-[#00EB79]" />
					<span>
						{freeRemaining > 0
							? t('co_free_delivery_progress', { amount: money(freeRemaining) })
							: t('co_free_delivery_unlocked')}
					</span>
				</div>
				<div class="mt-2 h-1.5 rounded-full bg-slate-100 dark:bg-slate-800 overflow-hidden">
					<div class="h-full bg-[#00EB79] transition-all" style="width: {freeProgress}%"></div>
				</div>
			</div>
		{/if}

		<div class="divide-y divide-slate-100 dark:divide-slate-800 p-6 space-y-4">
			{#each cart.items as item (item.id)}
				{@const addonTotal = item.addons.reduce((a, b) => a + b.price, 0)}
				{@const itemSubtotal = (item.price + addonTotal) * item.quantity}
				{@const err = itemErrors.get(item.menuItemId)}
				<div class="flex items-start justify-between gap-4 pt-4 first:pt-0">
					<div class="flex-1 min-w-0">
						<div class="font-bold text-slate-900 dark:text-white text-sm">{item.name}</div>
						<div class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
							{t('unit_price')}: {formatPrice(item.price)}
						</div>
						{#if item.addons.length > 0}
							<div class="text-[11px] mt-1 flex flex-wrap gap-1">
								{#each item.addons as ad}
									<span class="bg-emerald-50 dark:bg-emerald-950/30 text-emerald-700 dark:text-emerald-400 px-2 py-0.5 rounded-md font-semibold">
										+ {ad.name} ({formatPrice(ad.price)})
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

					<div class="flex items-center gap-3 sm:gap-4">
						<div class="flex items-center gap-1.5 bg-slate-100 dark:bg-slate-800 p-1 rounded-xl">
							<button
								type="button"
								aria-label="-"
								onclick={() => cart.updateQuantity(item.id, -1)}
								class="w-7 h-7 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700 shadow-2xs"
							>
								<Minus class="w-3 h-3" />
							</button>
							<span class="w-5 text-center text-xs font-bold text-slate-900 dark:text-white">{formatNumber(item.quantity)}</span>
							<button
								type="button"
								aria-label="+"
								onclick={() => cart.updateQuantity(item.id, 1)}
								class="w-7 h-7 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700 shadow-2xs"
							>
								<Plus class="w-3 h-3" />
							</button>
						</div>
						<div class="text-right min-w-[60px] font-black text-slate-900 dark:text-white text-sm">
							{formatPrice(itemSubtotal)}
						</div>
						<button
							type="button"
							aria-label={t('remove')}
							onclick={() => cart.removeItem(item.id)}
							class="text-slate-400 dark:text-slate-500 hover:text-rose-600 transition-colors"
						>
							<Trash2 class="w-4 h-4" />
						</button>
					</div>
				</div>
			{/each}
		</div>
	</Card>

	<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900">
		<CardContent class="p-6 space-y-3">
			<div class="flex items-center gap-2 text-xs font-bold text-slate-800 dark:text-slate-200">
				<Tag class="w-4 h-4 text-[#00EB79]" />
				<span>{t('promo_coupon')}</span>
			</div>
			{#if cart.couponCode}
				<div class="p-3 rounded-xl bg-emerald-50 dark:bg-emerald-950/40 border border-emerald-200 dark:border-emerald-800 flex items-center justify-between text-xs text-emerald-700 dark:text-emerald-400 font-bold">
					<span>
						{cart.couponCode}
						{#if quote && quote.discount > 0}: - {money(quote.discount)}{/if}
					</span>
					<button
						type="button"
						onclick={() => cart.removeCoupon()}
						class="text-rose-600 dark:text-rose-400 hover:underline text-[11px]"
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
						class="h-10 px-4 rounded-xl text-xs font-bold border-slate-200 dark:border-slate-700 hover:border-[#00EB79] hover:text-[#00EB79]"
						disabled={validatingCoupon}
					>
						{t('apply')}
					</Button>
				</form>
			{/if}
		</CardContent>
	</Card>

	<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900">
		<CardContent class="p-6 space-y-4">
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
