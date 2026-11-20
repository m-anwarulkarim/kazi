<script lang="ts">
	/**
	 * One kitchen ticket for the KDS (grid + kanban). Big type and touch targets for tablets in a noisy
	 * kitchen. Actions come from the shared `OrderActionButtons` (+ `OrderDialogs` hosted by the page),
	 * so pickup / dine-in tickets get "Mark as collected" and never a rider button.
	 */
	import { onMount } from 'svelte';
	import { AlertTriangle, Bike, Clock, Flame, KeyRound, Minus, Plus, Printer, Store, Timer } from 'lucide-svelte';
	import { formatNumber, i18n } from '$lib/i18n/index.svelte.js';
	import { printContent } from '$lib/utils/print';
	import { generateKOT } from '$lib/components/print/kot-template';
	import { getRiderEta } from '$lib/utils/rider-eta';
	import { clock } from '../_lib/clock.svelte';
	import { formatMmSs, formatMoney, secondsUntil, tr, waitingMinutes } from '../_lib/format';
	import { hasRider, type OrderActions } from '../_lib/orders.svelte';
	import type { KdsTicket } from '../_lib/kds.svelte';
	import OrderTypeChip from './OrderTypeChip.svelte';
	import StatusBadge from './StatusBadge.svelte';
	import OrderActionButtons from './OrderActionButtons.svelte';

	let {
		ticket,
		actions,
		prepBusy = false,
		onprep
	}: {
		ticket: KdsTicket;
		actions: OrderActions;
		prepBusy?: boolean;
		onprep: (delta: number) => void;
	} = $props();

	onMount(() => clock.retain());

	const s = $derived(ticket.status);
	const open = $derived(s === 'PLACED' || s === 'ACCEPTED_BY_RESTAURANT' || s === 'PREPARING');
	const waiting = $derived(waitingMinutes(ticket.created_at, clock.now));
	const overdue = $derived(open && waiting > ticket.prep_time_min);
	const cancelIn = $derived(s === 'PLACED' ? secondsUntil(ticket.auto_cancel_at, clock.now) : null);
	const rider = $derived(hasRider(ticket));
	const done = $derived(s === 'DELIVERED' || s === 'CANCELLED' || s === 'REFUNDED');
	const eta = $derived(
		rider && !done
			? getRiderEta(ticket.rider_lat, ticket.rider_lng, ticket.merchant_lat, ticket.merchant_lng, ticket.rider_location_updated_at)
			: null
	);
	const showPin = $derived(
		ticket.requires_rider && Boolean(ticket.handover_pin) && (s === 'PREPARING' || s === 'READY_FOR_PICKUP' || s === 'PICKED_UP')
	);
	const n = $derived(ticket.order_number);

	function printKot() {
		printContent(generateKOT(ticket, i18n.locale), `KOT #${n}`);
	}
</script>

<article
	class="rounded-3xl bg-white border shadow-sm overflow-hidden {overdue
		? 'border-rose-300 ring-2 ring-rose-200/70'
		: s === 'PLACED'
			? 'border-amber-300 ring-2 ring-amber-100'
			: 'border-slate-200'}"
	aria-label={tr(`Kitchen ticket ${n}`, `কিচেন টিকিট ${n}`)}
>
	<div class="p-4 sm:p-5 space-y-3.5">
		<div class="flex items-start justify-between gap-2">
			<div class="flex items-center gap-2 flex-wrap min-w-0">
				<span class="font-mono font-black text-xl text-slate-900">#{n}</span>
				<StatusBadge status={s} />
				<OrderTypeChip type={ticket.order_type} />
			</div>
			<button
				type="button"
				onclick={printKot}
				class="w-11 h-11 shrink-0 rounded-xl border border-slate-200 text-slate-500 hover:bg-amber-50 hover:border-amber-300 hover:text-amber-700 flex items-center justify-center cursor-pointer"
				aria-label={tr(`Print kitchen ticket for order ${n}`, `অর্ডার ${n} এর কেওটি প্রিন্ট করুন`)}
				title={tr('Print KOT', 'কেওটি প্রিন্ট করুন')}
			>
				<Printer class="w-5 h-5" />
			</button>
		</div>

		<div class="flex items-center gap-2 flex-wrap text-xs">
			<span
				class="inline-flex items-center gap-1.5 font-black px-2.5 py-1 rounded-full border {overdue
					? 'bg-rose-50 text-rose-700 border-rose-200'
					: waiting >= 8
						? 'bg-amber-50 text-amber-700 border-amber-200'
						: 'bg-slate-50 text-slate-700 border-slate-200'}"
				title={overdue ? tr('Promised prep time exceeded', 'প্রতিশ্রুত সময় পেরিয়ে গেছে') : tr('Time since the order was placed', 'অর্ডার দেওয়ার পর কত সময় হয়েছে')}
			>
				{#if overdue}<AlertTriangle class="w-3.5 h-3.5 animate-pulse" aria-hidden="true" />{:else}<Clock class="w-3.5 h-3.5" aria-hidden="true" />{/if}
				{tr(`Waiting ${waiting} min`, `${formatNumber(waiting)} মিনিট অপেক্ষা`)}
			</span>
			{#if cancelIn !== null}
				<span
					role="timer"
					class="inline-flex items-center gap-1.5 font-black px-2.5 py-1 rounded-full border {cancelIn <= 180
						? 'bg-rose-50 text-rose-700 border-rose-200 animate-pulse'
						: 'bg-amber-50 text-amber-700 border-amber-200'}"
				>
					<Timer class="w-3.5 h-3.5" aria-hidden="true" />
					{cancelIn > 0
						? tr(`Auto-cancels in ${formatMmSs(cancelIn)}`, `${formatMmSs(cancelIn)} পরে স্বয়ংক্রিয় বাতিল`)
						: tr('Auto-cancelling…', 'স্বয়ংক্রিয় বাতিল হচ্ছে…')}
				</span>
			{/if}
			{#if ticket.grand_total > 0}
				<span class="font-mono font-black text-slate-900 ml-auto">
					{formatMoney(ticket.grand_total)}
					<span class="text-[10px] font-semibold text-slate-400 uppercase">({ticket.payment_method})</span>
				</span>
			{/if}
		</div>

		{#if !ticket.requires_rider}
			<div class="text-xs font-bold text-orange-700 bg-orange-50 border border-orange-200 px-3 py-2 rounded-xl flex items-center gap-1.5">
				<Store class="w-4 h-4" aria-hidden="true" />
				{ticket.order_type === 'dine_in' ? tr('Serve at the table — no rider', 'টেবিলে পরিবেশন — রাইডার লাগবে না') : tr('Customer collects — no rider', 'গ্রাহক নিজে নেবেন — রাইডার লাগবে না')}
			</div>
		{:else if rider && !done}
			<div class="text-xs font-bold text-emerald-700 bg-emerald-50 border border-emerald-200 px-3 py-2 rounded-xl flex items-center gap-1.5">
				<Bike class="w-4 h-4" aria-hidden="true" />
				{tr('Rider assigned', 'রাইডার নির্ধারিত')}
				{#if eta}
					<span class="font-semibold">· {eta.distanceText} · ~{eta.minutesText}{#if eta.stale} ({tr('old location', 'পুরনো লোকেশন')}){/if}</span>
				{/if}
			</div>
		{:else if s === 'READY_FOR_PICKUP'}
			<div class="text-xs font-bold text-amber-700 bg-amber-50 border border-amber-200 px-3 py-2 rounded-xl flex items-center gap-1.5">
				<AlertTriangle class="w-4 h-4" aria-hidden="true" />
				{tr('No rider yet', 'এখনো রাইডার নেই')}
			</div>
		{/if}

		{#if showPin}
			<div class="p-3 rounded-2xl bg-amber-50 border-2 border-amber-300 flex items-center justify-between gap-2">
				<span class="flex items-center gap-2 text-xs font-black text-amber-900">
					<KeyRound class="w-4 h-4" aria-hidden="true" />{tr('Handover PIN', 'হ্যান্ডওভার পিন')}
				</span>
				<span class="font-mono text-xl font-black tracking-widest text-amber-950 bg-white px-3 py-1 rounded-xl border border-amber-300">
					{formatNumber(ticket.handover_pin)}
				</span>
			</div>
		{/if}

		<ul class="space-y-2.5 border-y border-slate-100 py-3">
			{#each ticket.items as item (item.id)}
				<li>
					<div class="flex items-start gap-2 text-sm font-bold text-slate-900">
						<span class="font-mono font-black px-2 py-0.5 rounded-lg bg-[#5B4DFF]/10 text-[#5B4DFF] shrink-0">{formatNumber(item.quantity)}×</span>
						<span>{item.item_name}</span>
					</div>
					{#if item.addons && item.addons.length > 0}
						<p class="text-xs text-slate-500 pl-10 mt-0.5">+ {item.addons.map((a) => a.addon_name || a.name).filter(Boolean).join(', ')}</p>
					{/if}
					{#if item.notes}
						<p class="text-xs font-bold text-amber-800 italic pl-10 mt-0.5">"{item.notes}"</p>
					{/if}
				</li>
			{:else}
				<li class="text-xs text-slate-400">{tr('No items listed', 'কোনো আইটেম নেই')}</li>
			{/each}
		</ul>

		{#if ticket.delivery_notes}
			<div class="p-3 rounded-xl bg-slate-50 border border-slate-200 text-xs text-slate-700">
				<span class="font-bold text-slate-900">{tr('Customer note', 'গ্রাহকের নোট')}:</span> "{ticket.delivery_notes}"
			</div>
		{/if}

		{#if open}
			<div class="flex items-center justify-between gap-2" role="group" aria-label={tr('Prep time', 'প্রস্তুতির সময়')}>
				<span class="text-xs font-bold text-slate-600 flex items-center gap-1.5">
					<Flame class="w-4 h-4 text-amber-500" aria-hidden="true" />
					{tr(`Prep time: ${ticket.prep_time_min} min`, `প্রস্তুতির সময়: ${formatNumber(ticket.prep_time_min)} মি.`)}
				</span>
				<div class="flex items-center gap-2">
					<button
						type="button"
						onclick={() => onprep(-5)}
						disabled={prepBusy || ticket.prep_time_min <= 5}
						class="w-12 h-12 rounded-xl bg-slate-100 hover:bg-slate-200 text-slate-700 flex items-center justify-center cursor-pointer disabled:opacity-50"
						aria-label={tr(`Reduce prep time of order ${n} by 5 minutes`, `অর্ডার ${n} এর প্রস্তুতির সময় ৫ মিনিট কমান`)}
					>
						<Minus class="w-5 h-5" />
					</button>
					<button
						type="button"
						onclick={() => onprep(5)}
						disabled={prepBusy || ticket.prep_time_min >= 120}
						class="w-12 h-12 rounded-xl bg-slate-100 hover:bg-slate-200 text-slate-700 flex items-center justify-center cursor-pointer disabled:opacity-50"
						aria-label={tr(`Add 5 minutes to prep time of order ${n}`, `অর্ডার ${n} এর প্রস্তুতির সময় ৫ মিনিট বাড়ান`)}
					>
						<Plus class="w-5 h-5" />
					</button>
				</div>
			</div>
		{/if}

		{#if s === 'PICKED_UP' || s === 'ON_THE_WAY'}
			<div class="p-3 rounded-2xl bg-cyan-50 border border-cyan-200 text-center text-xs font-bold text-cyan-800 flex items-center justify-center gap-1.5">
				<Bike class="w-4 h-4" aria-hidden="true" />{tr('Rider is on the way to the customer', 'রাইডার খাবার নিয়ে গ্রাহকের কাছে যাচ্ছে')}
			</div>
		{:else if s === 'DELIVERED'}
			<div class="p-3 rounded-2xl bg-emerald-50 text-center text-xs font-bold text-emerald-700">
				{ticket.requires_rider ? tr('Delivered', 'ডেলিভারি সম্পন্ন') : tr('Completed', 'সম্পন্ন')}
			</div>
		{:else if s === 'CANCELLED' || s === 'REFUNDED'}
			<div class="p-3 rounded-2xl bg-rose-50 text-center text-xs font-bold text-rose-700">
				{s === 'CANCELLED' ? tr('Cancelled', 'বাতিল') : tr('Refunded', 'রিফান্ড')}
			</div>
		{:else}
			<OrderActionButtons order={ticket} {actions} size="lg" />
			{#if s === 'READY_FOR_PICKUP' && ticket.requires_rider && rider}
				<p class="text-[11px] text-slate-500 text-center">{tr('Waiting for the rider to pick this up.', 'রাইডার এসে নেওয়ার অপেক্ষায়।')}</p>
			{/if}
		{/if}
	</div>
</article>
