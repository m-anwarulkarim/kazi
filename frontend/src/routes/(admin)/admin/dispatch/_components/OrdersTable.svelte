<script lang="ts">
	import { Phone, MapPin, Clock, ChevronUp, ChevronDown, Archive } from 'lucide-svelte';
	import StatusBadge from './StatusBadge.svelte';
	import RiderStateChip from './RiderStateChip.svelte';
	import RiderControl from './RiderControl.svelte';
	import StatusActions from './StatusActions.svelte';
	import CodesReveal from './CodesReveal.svelte';
	import { formatBDT, isAwaitingRider, isSlaDelayed, timeAgo } from '../_lib/helpers';
	import type { DispatchActions } from '../_lib/actions.svelte';
	import type { DispatchDriver, DispatchOrder } from '../_lib/types';
	import { i18n } from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);

	let {
		expandedRowId = $bindable(),
		drivers,
		items,
		actions,
		selectedDriverMap = $bindable()
	}: {
		expandedRowId: string | null;
		drivers: DispatchDriver[];
		items: DispatchOrder[];
		actions: DispatchActions;
		selectedDriverMap: Record<string, string>;
	} = $props();
</script>

<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs overflow-x-auto">
	<table class="w-full text-left border-collapse text-xs">
		<caption class="sr-only">{isBn ? 'ফুড অর্ডার ডিসপ্যাচ তালিকা' : 'Food order dispatch list'}</caption>
		<thead class="bg-slate-50 dark:bg-slate-800/60 border-b border-slate-200/80 dark:border-slate-800 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
			<tr>
				<th scope="col" class="py-3 px-3.5 whitespace-nowrap">{isBn ? 'অর্ডার নং ও সময়' : 'Order ID & Time'}</th>
				<th scope="col" class="py-3 px-3 whitespace-nowrap">{isBn ? 'স্টোর ও ড্রপঅফ' : 'Store & Dropoff'}</th>
				<th scope="col" class="py-3 px-3 whitespace-nowrap">{isBn ? 'বিল ও কোড' : 'Bill & Codes'}</th>
				<th scope="col" class="py-3 px-3 text-center whitespace-nowrap">{isBn ? 'স্ট্যাটাস' : 'Status'}</th>
				<th scope="col" class="py-3 px-3 whitespace-nowrap">{isBn ? 'রাইডার' : 'Rider'}</th>
				<th scope="col" class="py-3 px-3.5 text-right whitespace-nowrap">{isBn ? 'অ্যাকশন' : 'Actions'}</th>
			</tr>
		</thead>
		<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
			{#each items as o (o.id)}
				{@const delayed = isSlaDelayed(o.created_at, isAwaitingRider('order', o))}
				{@const isExpanded = expandedRowId === o.id}
				<tr class="hover:bg-slate-50/80 dark:hover:bg-slate-800/40 transition-colors {delayed ? 'bg-rose-50/30 dark:bg-rose-950/20' : ''}">
					<td class="py-3 px-3.5 align-top">
						<div class="flex items-center gap-1.5 flex-wrap">
							<a href="/admin/orders/{o.id}" class="font-mono text-xs font-black text-[#5B4DFF] dark:text-indigo-400 hover:underline">#{o.order_number}</a>
							{#if delayed}<span class="w-2 h-2 rounded-full bg-rose-500 animate-pulse" role="img" aria-label={isBn ? 'বিলম্বিত' : 'Delayed'} title={isBn ? 'বিলম্বিত' : 'Delayed'}></span>{/if}
						</div>
						<div class="text-[10px] text-slate-400 dark:text-slate-500 mt-0.5 flex items-center gap-1"><Clock class="w-3 h-3" /><span>{timeAgo(o.created_at)}</span></div>
					</td>

					<td class="py-3 px-3 align-top max-w-[260px]">
						<div class="font-bold text-slate-900 dark:text-white truncate" title={o.merchant_name}>{o.merchant_name}</div>
						<div class="text-[11px] text-slate-500 dark:text-slate-400 truncate flex items-center gap-1 mt-0.5" title={o.delivery_address}>
							<MapPin class="w-3 h-3 text-slate-400 shrink-0" /><span class="truncate">{o.delivery_address}</span>
						</div>
						<div class="text-[10px] text-slate-600 dark:text-slate-400 mt-0.5 flex items-center gap-1">
							<span class="font-medium text-slate-800 dark:text-slate-200">{o.customer_name}</span>
							{#if o.customer_phone}
								<a href="tel:{o.customer_phone}" class="text-[#5B4DFF] dark:text-indigo-400 hover:underline font-mono inline-flex items-center gap-0.5" aria-label={isBn ? `${o.customer_name}-কে কল করুন` : `Call ${o.customer_name}`}>
									<Phone class="w-2.5 h-2.5" />{o.customer_phone}
								</a>
							{/if}
						</div>
					</td>

					<td class="py-3 px-3 align-top">
						<div class="font-black font-mono text-slate-900 dark:text-white whitespace-nowrap">{formatBDT(o.total_amount)}</div>
						<div class="mt-1"><CodesReveal entityType="order" entityId={o.id} hasCodes={o.has_codes} compact /></div>
					</td>

					<td class="py-3 px-3 align-top text-center whitespace-nowrap"><StatusBadge status={o.status} /></td>

					<td class="py-3 px-3 align-top">
						<div class="space-y-1.5">
							<RiderStateChip kind="order" item={o} compact />
							<RiderControl kind="order" item={o} {drivers} {actions} bind:selectedDriverId={selectedDriverMap[o.id]} compact />
						</div>
					</td>

					<td class="py-3 px-3.5 align-top">
						<div class="flex items-start justify-end gap-1.5">
							<StatusActions kind="order" item={o} {actions} compact />
							<button
								type="button"
								onclick={() => actions.requestArchive('order', o)}
								class="p-1 rounded-lg text-slate-400 hover:text-amber-600 dark:hover:text-amber-400 hover:bg-amber-50 dark:hover:bg-amber-950/40 transition-colors cursor-pointer"
								aria-label={isBn ? 'আর্কাইভ করুন' : 'Archive'}
								title={isBn ? 'আর্কাইভ করুন' : 'Archive'}
							>
								<Archive class="w-4 h-4" />
							</button>
							<button
								type="button"
								onclick={() => (expandedRowId = isExpanded ? null : o.id)}
								class="p-1 rounded-lg text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors cursor-pointer"
								aria-expanded={isExpanded}
								aria-label={isExpanded ? (isBn ? 'বিস্তারিত বন্ধ করুন' : 'Hide details') : isBn ? 'বিস্তারিত দেখুন' : 'Show details'}
								title={isExpanded ? (isBn ? 'সংক্ষেপ করুন' : 'Hide details') : isBn ? 'বিস্তারিত দেখুন' : 'Show details'}
							>
								{#if isExpanded}<ChevronUp class="w-4 h-4" />{:else}<ChevronDown class="w-4 h-4" />{/if}
							</button>
						</div>
					</td>
				</tr>

				{#if isExpanded}
					<tr class="bg-slate-50/50 dark:bg-slate-800/30">
						<td colspan="6" class="p-3.5 border-t border-slate-100 dark:border-slate-800">
							<div class="grid grid-cols-1 md:grid-cols-3 gap-3 text-xs">
								<div class="space-y-1">
									<div class="font-bold text-slate-700 dark:text-slate-300">{isBn ? 'পিকআপ ও ডেলিভারি বিস্তারিত:' : 'Delivery details:'}</div>
									<div class="text-slate-500 dark:text-slate-400">
										<div><b>{isBn ? 'দোকান:' : 'Store:'}</b> {o.merchant_name}</div>
										<div><b>{isBn ? 'ঠিকানা:' : 'Address:'}</b> {o.delivery_address}</div>
										<div><b>{isBn ? 'গ্রাহক:' : 'Customer:'}</b> {o.customer_name} ({o.customer_phone || 'N/A'})</div>
									</div>
								</div>
								<div class="space-y-1">
									<div class="font-bold text-slate-700 dark:text-slate-300">{isBn ? 'নিরাপত্তা ও কোড:' : 'Security & verification:'}</div>
									{#if o.has_codes}
										<CodesReveal entityType="order" entityId={o.id} hasCodes={o.has_codes} />
									{:else}
										<span class="text-slate-400">{isBn ? 'কোনো কোড নেই' : 'No codes'}</span>
									{/if}
								</div>
								<div class="space-y-1 text-right">
									<a href="/admin/orders/{o.id}" class="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl bg-slate-900 text-white dark:bg-white dark:text-slate-900 font-bold text-xs hover:opacity-90 transition-opacity">
										<span>{isBn ? 'সম্পূর্ণ অর্ডার পেজ দেখুন' : 'View full order'}</span><span aria-hidden="true">→</span>
									</a>
								</div>
							</div>
						</td>
					</tr>
				{/if}
			{/each}
		</tbody>
	</table>
</div>
