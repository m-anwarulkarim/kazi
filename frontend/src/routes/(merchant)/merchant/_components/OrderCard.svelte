<script lang="ts">
	/**
	 * Order card used by the dashboard (and reusable by the KDS): order type chip, status, waiting timer,
	 * auto-cancel countdown (pending orders), rider state, handover PIN, KOT print and every action.
	 * Props: `order` (MerchantOrder), `actions` (OrderActions - render <OrderDialogs> once on the page).
	 */
	import { onMount } from 'svelte';
	import { Clock, Bike, KeyRound, Printer, MapPin, Timer, Store, ShoppingBag } from 'lucide-svelte';
	import { formatNumber } from '$lib/i18n/index.svelte.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { printContent } from '$lib/utils/print';
	import { generateKOT } from '$lib/components/print/kot-template';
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
		waiting >= 15 ? 'text-rose-600 bg-rose-50 border-rose-200' : waiting >= 8 ? 'text-amber-700 bg-amber-50 border-amber-200' : 'text-slate-600 bg-slate-50 border-slate-200'
	);

	function printKot() {
		printContent(generateKOT(order, i18n.locale), `KOT #${order.order_number}`);
	}
</script>

<article
	class="rounded-2xl border bg-white shadow-xs hover:shadow-md transition-all flex flex-col {isNew
		? 'border-amber-300 ring-2 ring-amber-100'
		: order.status === 'READY_FOR_PICKUP'
			? 'border-emerald-200'
			: 'border-purple-200'}"
	aria-label={tr(`Order ${order.order_number}`, `অর্ডার ${order.order_number}`)}
>
	<div class="p-4 border-b border-slate-100 bg-slate-50/60 space-y-2.5">
		<div class="flex items-start justify-between gap-2">
			<div class="flex items-center gap-1.5 flex-wrap">
				<span class="font-mono text-sm font-black text-slate-900">#{order.order_number}</span>
				<StatusBadge status={order.status} />
				<OrderTypeChip type={order.order_type} />
			</div>
			<button
				type="button"
				onclick={printKot}
				class="w-10 h-10 shrink-0 rounded-xl border border-slate-200/80 bg-white hover:bg-amber-50 hover:border-amber-200 text-slate-500 hover:text-amber-700 transition-colors cursor-pointer flex items-center justify-center"
				aria-label={tr(`Print kitchen ticket for order ${order.order_number}`, `অর্ডার ${order.order_number} এর কেওটি প্রিন্ট করুন`)}
				title={tr('Print KOT', 'কেওটি প্রিন্ট করুন')}
			>
				<Printer class="w-4 h-4" />
			</button>
		</div>

		<div class="flex items-center gap-1.5 flex-wrap text-[11px]">
			<span class="inline-flex items-center gap-1 font-mono text-slate-500">
				<Clock class="w-3 h-3" aria-hidden="true" />{formatDhakaTime(order.created_at)}
			</span>
			<span class="inline-flex items-center gap-1 font-bold px-2 py-0.5 rounded-full border {waitCls}" title={tr('Time since the order was placed', 'অর্ডার দেওয়ার পর কত সময় হয়েছে')}>
				<Timer class="w-3 h-3" aria-hidden="true" />
				{tr(`Waiting ${waiting} min`, `${formatNumber(waiting)} মিনিট অপেক্ষা`)}
			</span>
			{#if cancelIn !== null}
				<span
					class="inline-flex items-center gap-1 font-bold px-2 py-0.5 rounded-full border {cancelIn <= 180
						? 'text-rose-700 bg-rose-50 border-rose-200 animate-pulse'
						: 'text-amber-700 bg-amber-50 border-amber-200'}"
					role="timer"
				>
					{cancelIn > 0
						? tr(`Auto-cancels in ${formatMmSs(cancelIn)}`, `${formatMmSs(cancelIn)} পরে স্বয়ংক্রিয় বাতিল`)
						: tr('Auto-cancelling…', 'স্বয়ংক্রিয় বাতিল হচ্ছে…')}
				</span>
			{/if}
		</div>

		<div class="flex items-center justify-between text-xs gap-2">
			<span class="font-mono font-black text-slate-900">
				{formatMoney(order.grand_total)}
				<span class="text-[10px] font-semibold text-slate-400 uppercase ml-1">({order.payment_method})</span>
			</span>
			{#if !order.requires_rider}
				<span class="text-[10px] font-bold text-orange-700 bg-orange-50 border border-orange-200 px-2 py-0.5 rounded-full inline-flex items-center gap-1">
					<Store class="w-3 h-3" aria-hidden="true" />
					{order.order_type === 'dine_in' ? tr('Served at table', 'টেবিলে পরিবেশন') : tr('Customer collects', 'গ্রাহক নিজে নেবেন')}
				</span>
			{:else if rider}
				<span class="text-[10px] font-bold text-emerald-700 bg-emerald-50 border border-emerald-200 px-2 py-0.5 rounded-full inline-flex items-center gap-1">
					<Bike class="w-3 h-3" aria-hidden="true" />
					{tr('Rider assigned', 'রাইডার নির্ধারিত')}
				</span>
			{:else}
				<span class="text-[10px] font-bold text-slate-600 bg-slate-100 border border-slate-200 px-2 py-0.5 rounded-full inline-flex items-center gap-1">
					<Bike class="w-3 h-3" aria-hidden="true" />
					{tr('No rider yet', 'এখনো রাইডার নেই')}
				</span>
			{/if}
		</div>

		{#if eta}
			<div class="text-[11px] font-semibold text-slate-600 flex items-center gap-1 {eta.stale ? 'opacity-60' : ''}">
				<MapPin class="w-3 h-3" aria-hidden="true" />
				{tr('Rider', 'রাইডার')} {eta.distanceText} · ~{eta.minutesText}
				{#if eta.stale}<span class="text-amber-600">({tr('old location', 'পুরনো লোকেশন')})</span>{/if}
			</div>
		{/if}

		{#if showPin}
			<div class="p-2.5 rounded-xl bg-amber-50 border border-amber-200 flex items-center justify-between">
				<div class="flex items-center gap-2">
					<KeyRound class="w-4 h-4 text-amber-600" aria-hidden="true" />
					<span class="text-xs font-bold text-amber-900">{tr('Handover PIN', 'হ্যান্ডওভার পিন')}:</span>
				</div>
				<span class="text-base font-black font-mono tracking-wider text-amber-700 bg-white px-2.5 py-0.5 rounded-lg border border-amber-300">
					{formatNumber(order.handover_pin)}
				</span>
			</div>
		{/if}
	</div>

	<div class="p-4 flex-1 space-y-2">
		<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider block">{tr('Items', 'আইটেম')}</span>
		{#each order.items as itm (itm.id ?? itm.item_name)}
			<div class="p-2.5 rounded-xl bg-slate-50 border border-slate-100">
				<div class="flex items-center justify-between gap-2">
					<div class="flex items-center gap-2.5 min-w-0">
						{#if itm.image_url}
							<img
								src={itm.image_url}
								alt={itm.item_name}
								class="w-10 h-10 rounded-lg object-cover border border-slate-200/80 shrink-0 bg-white"
							/>
						{:else}
							<div class="w-10 h-10 rounded-lg bg-slate-100 border border-slate-200/60 flex items-center justify-center text-slate-400 shrink-0">
								<ShoppingBag class="w-4 h-4 text-slate-400" />
							</div>
						{/if}
						<div class="min-w-0">
							<div class="flex items-center gap-1.5">
								<span class="min-w-6 h-6 px-1 rounded-md bg-[#5B4DFF]/10 text-[#5B4DFF] font-mono text-[11px] font-black flex items-center justify-center shrink-0">
									{formatNumber(itm.quantity)}×
								</span>
								<span class="text-xs font-bold text-slate-800 truncate">{itm.item_name}</span>
							</div>
							{#if itm.addons && itm.addons.length > 0}
								<p class="text-[10px] text-slate-500 truncate mt-0.5">+ {itm.addons.map((a) => a.addon_name || a.name).filter(Boolean).join(', ')}</p>
							{/if}
							{#if itm.notes}
								<p class="text-[11px] text-amber-700 italic truncate mt-0.5">"{itm.notes}"</p>
							{/if}
						</div>
					</div>
					<span class="text-xs font-mono font-bold text-slate-600 shrink-0">{formatMoney(itm.total_price)}</span>
				</div>
			</div>
		{/each}
		{#if order.delivery_notes}
			<div class="p-2.5 rounded-xl bg-amber-50/60 border border-amber-100 text-[11px] text-amber-800">
				<span class="font-bold">{tr('Customer note', 'গ্রাহকের নোট')}:</span> "{order.delivery_notes}"
			</div>
		{/if}
	</div>

	<div class="p-4 border-t border-slate-100 bg-slate-50/40">
		<OrderActionButtons {order} {actions} size="lg" />
	</div>
</article>
