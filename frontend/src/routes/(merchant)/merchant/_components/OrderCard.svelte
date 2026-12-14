<script lang="ts">
	/**
	 * Order card used by the dashboard (and reusable by the KDS): order type chip, status, waiting timer,
	 * auto-cancel countdown (pending orders), rider state, handover PIN, KOT print and every action.
	 * Props: `order` (MerchantOrder), `actions` (OrderActions - render <OrderDialogs> once on the page).
	 */
	import { onMount } from 'svelte';
	import { Clock, Bike, KeyRound, Printer, MapPin, Timer, Store, ShoppingBag } from 'lucide-svelte';
	import { formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { printContent } from '$lib/utils/print';
	import { generateKOT } from '$lib/components/print/kot-template';
	import { merchantStore } from '../_lib/merchant.svelte';
	import { pickVerticalText } from '$lib/config/merchant-vertical-config';
	import { getRiderEta } from '$lib/utils/rider-eta';
	import { clock } from '../_lib/clock.svelte';
	import {
		formatDhakaTime,
		formatMmSs,
		formatMoney,
		secondsUntil,
		tr,
		waitingMinutes
	} from '../_lib/format';
	import { hasRider, type MerchantOrder, type OrderActions } from '../_lib/orders.svelte';
	import OrderTypeChip from './OrderTypeChip.svelte';
	import StatusBadge from './StatusBadge.svelte';
	import OrderActionButtons from './OrderActionButtons.svelte';

	let { order, actions }: { order: MerchantOrder; actions: OrderActions } = $props();

	onMount(() => clock.retain());

	const isNew = $derived(order.status === 'PLACED');
	const waiting = $derived(waitingMinutes(order.created_at, clock.now));
	const cancelIn = $derived(isNew ? secondsUntil(order.auto_cancel_at, clock.now) : null);
	const rider = $derived(hasRider(order));
	const eta = $derived(
		rider ? getRiderEta(order.rider_lat, order.rider_lng, order.merchant_lat, order.merchant_lng, order.rider_location_updated_at) : null
	);
	const showPin = $derived(
		order.requires_rider && Boolean(order.handover_pin) && (order.status === 'PREPARING' || order.status === 'READY_FOR_PICKUP')
	);
	const waitCls = $derived(
		waiting >= 15 ? 'text-rose-600 bg-rose-50 border-rose-200' : waiting >= 8 ? 'text-amber-700 bg-amber-50 border-amber-200' : 'text-muted-foreground bg-muted border-border'
	);

	const printLabel = $derived(
		pickVerticalText(merchantStore.verticalConfig.orderLabels.printTicketLabel, i18n.isBangla)
	);
	const printPrefix = $derived(merchantStore.verticalConfig.orderLabels.printTicketPrefix);

	function printKot() {
		printContent(generateKOT(order, i18n.isBangla ? 'bn' : 'en'), `${printPrefix} #${order.order_number}`);
	}
</script>

<article
	class="rounded-2xl border bg-background shadow-xs hover:shadow-md transition-all flex flex-col {isNew
		? 'border-amber-300 ring-2 ring-amber-100'
		: order.status === 'READY_FOR_PICKUP'
			? 'border-emerald-200'
			: 'border-purple-200'}"
	aria-label={`Order ${order.order_number}`}
>
	<div class="p-4 border-b border-border bg-muted/60 space-y-2.5">
		<div class="flex items-start justify-between gap-2">
			<div class="flex items-center gap-1.5 flex-wrap">
				<span class="font-mono text-sm font-black text-foreground">#{order.order_number}</span>
				<StatusBadge status={order.status} />
				<OrderTypeChip type={order.order_type} />
			</div>
			<button
				type="button"
				onclick={printKot}
				class="w-10 h-10 shrink-0 rounded-xl border border-border/80 bg-background hover:bg-amber-50 hover:border-amber-200 text-muted-foreground hover:text-amber-700 transition-colors cursor-pointer flex items-center justify-center"
				aria-label={`${printLabel} #${order.order_number}`}
				title={printLabel}
			>
				<Printer class="w-4 h-4" />
			</button>
		</div>

		<div class="flex items-center gap-1.5 flex-wrap text-[11px]">
			<span class="inline-flex items-center gap-1 font-mono text-muted-foreground">
				<Clock class="w-3 h-3" aria-hidden="true" />{formatDhakaTime(order.created_at)}
			</span>
			<span class="inline-flex items-center gap-1 font-bold px-2 py-0.5 rounded-full border {waitCls}" title={t('time_since_the_order_was_placed')}>
				<Timer class="w-3 h-3" aria-hidden="true" />
				{`Waiting ${waiting} min`}
			</span>
			{#if cancelIn !== null}
				<span
					class="inline-flex items-center gap-1 font-bold px-2 py-0.5 rounded-full border {cancelIn <= 180
						? 'text-rose-700 bg-rose-50 border-rose-200 animate-pulse'
						: 'text-amber-700 bg-amber-50 border-amber-200'}"
					role="timer"
				>
					{cancelIn > 0
						? `Auto-cancels in ${formatMmSs(cancelIn)}`
						: t('autocancelling')}
				</span>
			{/if}
		</div>

		<div class="flex items-center justify-between text-xs gap-2">
			<span class="font-mono font-black text-foreground">
				{formatMoney(order.grand_total)}
				<span class="text-[10px] font-semibold text-muted-foreground uppercase ml-1">({order.payment_method})</span>
			</span>
			{#if !order.requires_rider}
				<span class="text-[10px] font-bold text-orange-700 bg-orange-50 border border-orange-200 px-2 py-0.5 rounded-full inline-flex items-center gap-1">
					<Store class="w-3 h-3" aria-hidden="true" />
					{order.order_type === 'dine_in' ? t('served_at_table') : t('customer_collects')}
				</span>
			{:else if rider}
				<span class="text-[10px] font-bold text-emerald-700 bg-emerald-50 border border-emerald-200 px-2 py-0.5 rounded-full inline-flex items-center gap-1">
					<Bike class="w-3 h-3" aria-hidden="true" />
					{t('rider_assigned_27')}
				</span>
			{:else}
				<span class="text-[10px] font-bold text-muted-foreground bg-muted border border-border px-2 py-0.5 rounded-full inline-flex items-center gap-1">
					<Bike class="w-3 h-3" aria-hidden="true" />
					{t('no_rider_yet')}
				</span>
			{/if}
		</div>

		{#if eta}
			<div class="text-[11px] font-semibold text-muted-foreground flex items-center gap-1 {eta.stale ? 'opacity-60' : ''}">
				<MapPin class="w-3 h-3" aria-hidden="true" />
				{t('ord_rider_assigned_label')} {eta.distanceText} · ~{eta.minutesText}
				{#if eta.stale}<span class="text-amber-600">({t('old_location')})</span>{/if}
			</div>
		{/if}

		{#if showPin}
			<div class="p-2.5 rounded-xl bg-amber-50 border border-amber-200 flex items-center justify-between">
				<div class="flex items-center gap-2">
					<KeyRound class="w-4 h-4 text-amber-600" aria-hidden="true" />
					<span class="text-xs font-bold text-amber-900">{t('handover_pin')}:</span>
				</div>
				<span class="text-base font-black font-mono tracking-wider text-amber-700 bg-background px-2.5 py-0.5 rounded-lg border border-amber-300">
					{formatNumber(order.handover_pin)}
				</span>
			</div>
		{/if}
	</div>

	<div class="p-4 flex-1 space-y-2">
		<span class="text-[10px] font-bold text-muted-foreground uppercase tracking-wider block">{t('items')}</span>
		{#each order.items as itm (itm.id ?? itm.item_name)}
			<div class="p-2.5 rounded-xl bg-muted border border-border">
				<div class="flex items-center justify-between gap-2">
					<div class="flex items-center gap-2.5 min-w-0">
						{#if itm.image_url}
							<img
								src={itm.image_url}
								alt={itm.item_name}
								class="w-10 h-10 rounded-lg object-cover border border-border/80 shrink-0 bg-background"
							/>
						{:else}
							<div class="w-10 h-10 rounded-lg bg-muted border border-border/60 flex items-center justify-center text-muted-foreground shrink-0">
								<ShoppingBag class="w-4 h-4 text-muted-foreground" />
							</div>
						{/if}
						<div class="min-w-0">
							<div class="flex items-center gap-1.5">
								<span class="min-w-6 h-6 px-1 rounded-md bg-primary/10 text-primary font-mono text-[11px] font-black flex items-center justify-center shrink-0">
									{formatNumber(itm.quantity)}×
								</span>
								<span class="text-xs font-bold text-foreground truncate">{itm.item_name}</span>
							</div>
							{#if itm.addons && itm.addons.length > 0}
								<p class="text-[10px] text-muted-foreground truncate mt-0.5">+ {itm.addons.map((a) => a.addon_name || a.name).filter(Boolean).join(', ')}</p>
							{/if}
							{#if itm.notes}
								<p class="text-[11px] text-amber-700 italic truncate mt-0.5">"{itm.notes}"</p>
							{/if}
						</div>
					</div>
					<span class="text-xs font-mono font-bold text-muted-foreground shrink-0">{formatMoney(itm.total_price)}</span>
				</div>
			</div>
		{/each}
		{#if order.delivery_notes}
			<div class="p-2.5 rounded-xl bg-amber-50/60 border border-amber-100 text-[11px] text-amber-800">
				<span class="font-bold">{t('customer_note_28')}:</span> "{order.delivery_notes}"
			</div>
		{/if}
	</div>

	<div class="p-4 border-t border-border bg-muted/40">
		<OrderActionButtons {order} {actions} size="lg" />
	</div>
</article>
