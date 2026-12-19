<script lang="ts">
	import { t, i18n } from '$lib/i18n/index.svelte.js';
	/**
	 * All lifecycle buttons for ONE order, driven by `orderFlags(order)` and the shared `OrderActions`.
	 * Used by `OrderCard` (size "lg": big touch targets) and the orders table/rows (size "sm").
	 * Accept/Reject open dialogs hosted by `OrderDialogs` - render that component once on the page.
	 */
	import { Button } from '$lib/components/ui/button/index.js';
	import { CookingPot, CheckCircle2, XCircle, Bike, PackageCheck, Sparkles, Phone, Pill, Store } from 'lucide-svelte';
	import { hasRider, orderFlags, type MerchantOrder, type OrderActions } from '../_lib/orders.svelte';
	import { merchantStore } from '../_lib/merchant.svelte';
	import { pickVerticalText } from '$lib/config/merchant-vertical-config';
	import { tr } from '../_lib/format';
	import { auth } from '$lib/stores/auth.svelte';
	import { callStore } from '$lib/stores/call.svelte';
	import OrderLiveChatDrawer from '$lib/components/orders/OrderLiveChatDrawer.svelte';

	let {
		order,
		actions,
		size = 'lg'
	}: { order: MerchantOrder; actions: OrderActions; size?: 'xl' | 'lg' | 'sm' } = $props();

	const f = $derived(orderFlags(order));
	const busy = $derived(actions.isBusy(order.id));
	const dispatching = $derived(actions.busy[order.id] === 'dispatch');
	const h = $derived(size === 'xl' ? 'h-14 text-sm' : size === 'lg' ? 'h-11 text-xs' : 'h-9 text-xs');
	const iconSize = $derived(size === 'xl' ? 'w-5 h-5' : 'w-4 h-4');
	const grow = $derived(size === 'xl' || size === 'lg' ? 'flex-1' : '');
	const n = $derived(order.order_number);
	const isBn = $derived(i18n.isBangla);
	const vc = $derived(merchantStore.verticalConfig);
	const ActionIcon = $derived(
		vc.orderLabels.actionIconKey === 'cooking-pot'
			? CookingPot
			: vc.orderLabels.actionIconKey === 'pill'
				? Pill
				: vc.orderLabels.actionIconKey === 'store'
					? Store
					: PackageCheck
	);
	const startActionLabel = $derived(pickVerticalText(vc.orderLabels.startAction, isBn));

	const counterSub = $derived(
		(order.substitutions || []).find((s: any) => s.status === 'customer_countered')
	);
</script>

<div class="flex flex-col gap-2 {size === 'sm' ? 'items-end' : ''}">
	{#if counterSub}
		<Button
			class="{grow} {h} bg-indigo-600 hover:bg-indigo-700 text-white font-black rounded-xl gap-1.5 px-4 cursor-pointer shadow-sm shadow-indigo-500/20"
			disabled={busy}
			onclick={() => actions.confirmCounter(order, counterSub.id)}
		>
			<CheckCircle2 class={iconSize} />
			{`Accept Customer Choice: ${counterSub.customer_selected_name || 'Item'}`}
		</Button>
	{/if}

	<div class="flex items-center gap-2 {size === 'lg' ? 'w-full' : ''}">
		{#if f.canAccept}
			<Button
				class="{grow} {h} bg-amber-500 hover:bg-amber-600 text-foreground font-black rounded-xl gap-1.5 px-4 cursor-pointer"
				disabled={busy}
				aria-label={`Accept order ${n}`}
				onclick={() => actions.askAccept(order)}
			>
				<ActionIcon class={iconSize} />
				{t('accept_job')}
			</Button>

			<Button
				variant="outline"
				class="{h} rounded-xl border-purple-300 dark:border-purple-800 text-purple-700 dark:text-purple-300 hover:bg-purple-50 dark:hover:bg-purple-950/40 font-extrabold gap-1.5 px-3 cursor-pointer shrink-0"
				disabled={busy}
				title={t('offer_substitute_deal_if_item_is_out_of_stock')}
				onclick={() => actions.askSubstitute(order)}
			>
				<Sparkles class="{iconSize} text-purple-600" />
				<span class="hidden sm:inline">{t('offer_deal')}</span>
			</Button>
		{:else if f.isNegotiating && !counterSub}
			<div class="flex-1 flex items-center justify-between gap-2 p-2 px-3 rounded-xl bg-purple-50 dark:bg-purple-950/30 border border-purple-200 dark:border-purple-800 text-purple-700 dark:text-purple-300 text-xs font-bold">
				<div class="flex items-center gap-1.5 min-w-0">
					<span class="w-2 h-2 rounded-full bg-purple-600 animate-ping shrink-0"></span>
					<span class="truncate">{t('waiting_for_customer_deal_response')}</span>
				</div>
				<Button
					variant="ghost"
					size="sm"
					class="h-7 text-[11px] px-2 text-purple-600 hover:bg-purple-100 dark:hover:bg-purple-900/40 rounded-lg shrink-0 font-bold"
					onclick={() => actions.askSubstitute(order)}
				>
					{t('new_deal')}
				</Button>
			</div>
		{:else if f.canStartCooking}
			<Button
				class="{grow} {h} bg-purple-600 hover:bg-purple-700 text-white font-black rounded-xl gap-1.5 px-4 cursor-pointer"
				disabled={busy}
				aria-label={`${startActionLabel} order ${n}`}
				onclick={() => actions.startCooking(order)}
			>
				<ActionIcon class={iconSize} />
				{busy ? t('please_wait_1') : startActionLabel}
			</Button>
		{:else if f.canMarkReady}
			<Button
				class="{grow} {h} bg-emerald-600 hover:bg-emerald-700 text-white font-black rounded-xl gap-1.5 px-4 cursor-pointer"
				disabled={busy}
				aria-label={`Mark order ${n} ready`}
				onclick={() => actions.markReady(order)}
			>
				<CheckCircle2 class={iconSize} />
				{busy ? t('please_wait_1') : t('mark_ready')}
			</Button>
		{:else if f.canMarkCollected}
			<Button
				class="{grow} {h} bg-emerald-600 hover:bg-emerald-700 text-white font-black rounded-xl gap-1.5 px-4 cursor-pointer"
				disabled={busy}
				aria-label={`Mark order ${n} collected`}
				onclick={() => actions.markCollected(order)}
			>
				<PackageCheck class={iconSize} />
				{busy
					? t('please_wait_1')
					: order.order_type === 'dine_in'
						? t('mark_as_served')
						: t('mark_as_collected')}
			</Button>
		{/if}

		{#if f.canReject}
			<Button
				variant="outline"
				class="{h} w-11 shrink-0 rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 px-0 cursor-pointer"
				disabled={busy}
				aria-label={`Reject order ${n}`}
				title={t('reject_order')}
				onclick={() => actions.askReject(order)}
			>
				<XCircle class={iconSize} />
			</Button>
		{/if}
	</div>

	{#if f.showDispatch}
		<Button
			variant="outline"
			class="{size === 'lg' || size === 'xl' ? 'w-full' : ''} {h} rounded-xl border-primary/30 text-primary hover:bg-primary/5 font-bold gap-1.5 cursor-pointer"
			disabled={busy || f.dispatchDisabled}
			aria-label={`Book delivery partner for order ${n}`}
			onclick={() => actions.dispatchRider(order)}
		>
			<Bike class={iconSize} />
			{dispatching ? t('finding_rider') : t('call_nearby_rider')}
		</Button>
		{#if f.dispatchDisabled}
			<p class="text-[11px] text-muted-foreground">{t('accept_the_order_first_to_call_a_rider')}</p>
		{/if}
	{/if}

	<!-- Merchant Live Communication Strip (Governed by Admin Call Policy) -->
	{#if !['DELIVERED', 'CANCELLED', 'REFUNDED'].includes(order.status)}
		<div class="flex items-center gap-1.5 flex-wrap pt-0.5">
			<OrderLiveChatDrawer orderId={order.id} orderNumber={order.order_number} roleHint="merchant" />

			{#if callStore.policy.master_enabled && callStore.merchantPolicy.merchant_can_call_customer}
				<button
					type="button"
					onclick={() =>
						callStore.startCall({
							caller_name: merchantStore.profile?.name || auth.user?.full_name || 'Store',
							caller_phone: merchantStore.profile?.phone || auth.user?.phone || '',
							caller_role: 'merchant',
							target_type: 'customer',
							target_user_id: order.customer_id,
							order_id: order.id,
							order_ref: order.order_number,
							topic: `Order #${order.order_number} · Store Call`
						})}
					disabled={callStore.callState !== 'idle'}
					class="inline-flex h-9 items-center gap-1 rounded-xl border border-emerald-200 bg-emerald-50 hover:bg-emerald-100 text-emerald-800 px-3 text-xs font-bold cursor-pointer disabled:opacity-50 transition-colors"
				>
					<Phone class="w-3.5 h-3.5 text-emerald-600" />
					<span>{'Call Customer'}</span>
				</button>
			{/if}

			{#if hasRider(order) && callStore.policy.master_enabled && callStore.merchantPolicy.merchant_can_call_rider}
				<button
					type="button"
					onclick={() =>
						callStore.startCall({
							caller_name: merchantStore.profile?.name || auth.user?.full_name || 'Store',
							caller_phone: merchantStore.profile?.phone || auth.user?.phone || '',
							caller_role: 'merchant',
							target_type: 'rider',
							target_driver_id: order.driver_id || order.rider_id,
							order_id: order.id,
							order_ref: order.order_number,
							topic: `Order #${order.order_number} · Store Pickup Call`
						})}
					disabled={callStore.callState !== 'idle'}
					class="inline-flex h-9 items-center gap-1 rounded-xl border border-violet-200 bg-violet-50 hover:bg-violet-100 text-violet-800 px-3 text-xs font-bold cursor-pointer disabled:opacity-50 transition-colors"
				>
					<Bike class="w-3.5 h-3.5 text-violet-600" />
					<span>{'Call Rider'}</span>
				</button>
			{/if}
		</div>
	{/if}
</div>
