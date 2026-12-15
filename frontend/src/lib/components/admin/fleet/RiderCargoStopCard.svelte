<script lang="ts">
	import { formatMinorPrice } from '$lib/i18n/index.svelte.js';
	import { sanitizeTel, type InspectorActiveJob } from './rider-inspector-types';
	import {
		ArrowDown,
		ArrowUp,
		Box,
		Car,
		ChevronDown,
		ChevronUp,
		MapPin,
		Package,
		Pill,
		ShoppingBag,
		ShoppingBasket,
		Store,
		Utensils
	} from 'lucide-svelte';

	let {
		job,
		index,
		totalStops,
		reordering = false,
		onMove
	}: {
		job: InspectorActiveJob;
		index: number;
		totalStops: number;
		reordering?: boolean;
		onMove: (index: number, direction: -1 | 1) => void;
	} = $props();

	let collapsed = $state(false);

	const vMeta = $derived.by(() => {
		const raw = (job.vertical || job.job_type || job.kind || 'delivery').toLowerCase();
		if (raw.includes('food') || raw === 'restaurant') {
			return { label: 'Food', icon: Utensils, cls: 'bg-orange-100 text-orange-700 dark:bg-orange-950/70 dark:text-orange-300' };
		}
		if (raw.includes('grocery') || raw.includes('mart')) {
			return { label: 'Grocery', icon: ShoppingBasket, cls: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-950/70 dark:text-emerald-300' };
		}
		if (raw.includes('pharm')) {
			return { label: 'Pharmacy', icon: Pill, cls: 'bg-rose-100 text-rose-700 dark:bg-rose-950/70 dark:text-rose-300' };
		}
		if (raw.includes('retail') || raw.includes('shop')) {
			return { label: 'Retail', icon: ShoppingBag, cls: 'bg-violet-100 text-violet-700 dark:bg-violet-950/70 dark:text-violet-300' };
		}
		if (raw.includes('parcel') || raw.includes('courier')) {
			return { label: 'Parcel', icon: Package, cls: 'bg-amber-100 text-amber-700 dark:bg-amber-950/70 dark:text-amber-300' };
		}
		if (raw.includes('ride')) {
			return { label: 'Ride', icon: Car, cls: 'bg-sky-100 text-sky-700 dark:bg-sky-950/70 dark:text-sky-300' };
		}
		return { label: raw.replace(/_/g, ' '), icon: Box, cls: 'bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300' };
	});

	const items = $derived(job.items ?? []);
	const isCod = $derived(['cash', 'cod'].includes((job.payment_method || '').toLowerCase()));
	const isPaid = $derived((job.payment_status || '').toLowerCase() === 'paid');
</script>

<div class="rounded-xl border border-slate-200/90 bg-white p-3 shadow-2xs dark:border-slate-800 dark:bg-slate-800/40">
	<div class="flex items-center justify-between gap-1.5">
		<div class="flex min-w-0 items-center gap-1.5">
			<span class="flex h-5 shrink-0 items-center justify-center rounded-md bg-slate-900 px-1.5 font-mono text-[10px] font-extrabold text-white dark:bg-indigo-600">
				#{index + 1}
			</span>
			<span class="inline-flex shrink-0 items-center gap-1 rounded-md px-1.5 py-0.5 text-[10px] font-bold {vMeta.cls}">
				<vMeta.icon class="h-2.5 w-2.5" />
				{vMeta.label}
			</span>
			<a href={job.href} class="truncate font-mono text-xs font-bold text-indigo-600 hover:underline dark:text-indigo-400">
				{job.order_number || job.ref}
			</a>
		</div>

		<div class="flex shrink-0 items-center gap-1">
			<span class="rounded-md bg-slate-100 px-1.5 py-0.5 text-[9.5px] font-bold uppercase text-slate-600 dark:bg-slate-800 dark:text-slate-300">
				{(job.status || '').replace(/_/g, ' ')}
			</span>
			{#if totalStops > 1 && job.kind === 'order'}
				<button
					type="button"
					disabled={index === 0 || reordering}
					onclick={() => onMove(index, -1)}
					title="Move stop earlier"
					class="flex h-5 w-5 items-center justify-center rounded border border-slate-200 text-slate-500 hover:bg-slate-100 disabled:opacity-30 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-700 cursor-pointer"
				>
					<ArrowUp class="h-3 w-3" />
				</button>
				<button
					type="button"
					disabled={index === totalStops - 1 || reordering}
					onclick={() => onMove(index, 1)}
					title="Move stop later"
					class="flex h-5 w-5 items-center justify-center rounded border border-slate-200 text-slate-500 hover:bg-slate-100 disabled:opacity-30 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-700 cursor-pointer"
				>
					<ArrowDown class="h-3 w-3" />
				</button>
			{/if}
		</div>
	</div>

	<div class="mt-2 space-y-1.5 text-[11px]">
		<div class="flex items-start gap-1.5 text-slate-700 dark:text-slate-200">
			<Store class="mt-0.5 h-3.5 w-3.5 shrink-0 text-blue-500" />
			<div class="min-w-0 flex-1">
				<p class="truncate font-semibold">{job.merchant_name || job.pickup_label}</p>
				{#if job.pickup_address}
					<p class="truncate text-[10px] text-slate-400">{job.pickup_address}</p>
				{/if}
			</div>
		</div>
		<div class="flex items-start gap-1.5 text-slate-700 dark:text-slate-200">
			<MapPin class="mt-0.5 h-3.5 w-3.5 shrink-0 text-rose-500" />
			<div class="min-w-0 flex-1">
				<div class="flex items-center justify-between gap-1.5">
					<p class="truncate font-semibold">{job.customer_name || job.dropoff_label}</p>
					{#if job.customer_phone}
						<a href={`tel:${sanitizeTel(job.customer_phone)}`} class="shrink-0 font-mono text-[10px] font-semibold text-emerald-600 hover:underline dark:text-emerald-400">
							{job.customer_phone}
						</a>
					{/if}
				</div>
				{#if job.dropoff_address || (job.customer_name && job.dropoff_label && job.dropoff_label !== job.customer_name)}
					<p class="truncate text-[10px] text-slate-400">{job.dropoff_address || job.dropoff_label}</p>
				{/if}
			</div>
		</div>
	</div>

	<div class="mt-2.5 border-t border-slate-100 pt-2 dark:border-slate-700/70">
		<div class="flex items-center justify-between gap-2">
			<button
				type="button"
				onclick={() => (collapsed = !collapsed)}
				class="inline-flex items-center gap-1 text-[10.5px] font-bold text-slate-600 hover:text-slate-900 dark:text-slate-300 dark:hover:text-white cursor-pointer"
			>
				<span>Cargo Bag ({job.item_count ?? items.length} items)</span>
				{#if items.length > 0}
					{#if collapsed}<ChevronDown class="h-3 w-3" />{:else}<ChevronUp class="h-3 w-3" />{/if}
				{/if}
			</button>

			<div class="flex items-center gap-1.5">
				{#if typeof job.total_amount === 'number' && job.total_amount > 0}
					<span class="font-mono text-[11px] font-extrabold text-slate-900 dark:text-white">
						{formatMinorPrice(job.total_amount, job.currency)}
					</span>
				{/if}
				{#if isCod || isPaid}
					<span class="rounded px-1.5 py-0.5 text-[9.5px] font-extrabold uppercase {isPaid
						? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-950/70 dark:text-emerald-300'
						: 'bg-amber-100 text-amber-800 dark:bg-amber-950/70 dark:text-amber-300'}">
						{isPaid ? 'Paid' : 'COD'}
					</span>
				{/if}
			</div>
		</div>

		{#if items.length > 0 && !collapsed}
			<ul class="mt-1.5 space-y-1 rounded-lg bg-slate-50 px-2.5 py-1.5 text-[11px] dark:bg-slate-900/70">
				{#each items as item, i (i)}
					<li class="truncate text-slate-700 dark:text-slate-200">
						<strong class="font-mono text-indigo-600 dark:text-indigo-400">{item.quantity}×</strong>
						{item.name}
						{#if item.variant_or_unit}
							<span class="text-slate-400">({item.variant_or_unit})</span>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</div>
</div>
