<script lang="ts">
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Phone, Clock, ChevronUp, ChevronDown, Archive } from 'lucide-svelte';
	import StatusBadge from './StatusBadge.svelte';
	import RiderStateChip from './RiderStateChip.svelte';
	import RiderControl from './RiderControl.svelte';
	import StatusActions from './StatusActions.svelte';
	import CodesReveal from './CodesReveal.svelte';
	import { formatBDT, formatDigits, isAwaitingRider, isSlaDelayed, timeAgo } from '../_lib/helpers';
	import type { DispatchActions } from '../_lib/actions.svelte';
	import type { DispatchDriver, DispatchRide } from '../_lib/types';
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
		items: DispatchRide[];
		actions: DispatchActions;
		selectedDriverMap: Record<string, string>;
	} = $props();

	const km = (m?: number) => (Number(m) > 0 ? (Number(m) / 1000).toFixed(1) : '');
</script>

<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs overflow-x-auto">
	<table class="w-full text-left border-collapse text-xs">
		<caption class="sr-only">{isBn ? 'প্যাসেঞ্জার রাইড ডিসপ্যাচ তালিকা' : 'Passenger ride dispatch list'}</caption>
		<thead class="bg-slate-50 dark:bg-slate-800/60 border-b border-slate-200/80 dark:border-slate-800 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
			<tr>
				<th scope="col" class="py-3 px-3.5 whitespace-nowrap">{isBn ? 'ট্রিপ আইডি ও ক্লাস' : 'Trip ID & Class'}</th>
				<th scope="col" class="py-3 px-3 whitespace-nowrap">{isBn ? 'প্যাসেঞ্জার' : 'Passenger'}</th>
				<th scope="col" class="py-3 px-3 whitespace-nowrap">{isBn ? 'রুট ও দূরত্ব' : 'Route & Distance'}</th>
				<th scope="col" class="py-3 px-3 whitespace-nowrap">{isBn ? 'ভাড়া ও কোড' : 'Fare & Code'}</th>
				<th scope="col" class="py-3 px-3 text-center whitespace-nowrap">{isBn ? 'স্ট্যাটাস' : 'Status'}</th>
				<th scope="col" class="py-3 px-3 whitespace-nowrap">{isBn ? 'ড্রাইভার' : 'Driver'}</th>
				<th scope="col" class="py-3 px-3.5 text-right whitespace-nowrap">{isBn ? 'অ্যাকশন' : 'Actions'}</th>
			</tr>
		</thead>
		<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
			{#each items as r (r.id)}
				{@const delayed = isSlaDelayed(r.created_at, isAwaitingRider('ride', r))}
				{@const isExpanded = expandedRowId === r.id}
				<tr class="hover:bg-slate-50/80 dark:hover:bg-slate-800/40 transition-colors {delayed ? 'bg-rose-50/30 dark:bg-rose-950/20' : ''}">
					<td class="py-3 px-3.5 align-top">
						<div class="flex items-center gap-1.5 flex-wrap">
							<span class="font-mono text-xs font-black text-slate-900 dark:text-white">#{r.id.slice(0, 8)}</span>
							<Badge class="bg-indigo-50 text-indigo-700 border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 text-[9px] uppercase font-bold">{r.vehicle_type}</Badge>
							{#if delayed}<span class="w-2 h-2 rounded-full bg-rose-500 animate-pulse" role="img" aria-label={isBn ? 'বিলম্বিত' : 'Delayed'} title={isBn ? 'বিলম্বিত' : 'Delayed'}></span>{/if}
						</div>
						<div class="text-[10px] text-slate-400 dark:text-slate-500 mt-0.5 flex items-center gap-1"><Clock class="w-3 h-3" /><span>{timeAgo(r.created_at)}</span></div>
					</td>

					<td class="py-3 px-3 align-top whitespace-nowrap">
						<div class="font-bold text-slate-900 dark:text-white">{r.passenger_name}</div>
						{#if r.passenger_phone}
							<a href="tel:{r.passenger_phone}" class="text-[11px] font-mono font-bold text-[#5B4DFF] dark:text-indigo-400 hover:underline inline-flex items-center gap-1 mt-0.5" aria-label={isBn ? `${r.passenger_name}-কে কল করুন` : `Call ${r.passenger_name}`}>
								<Phone class="w-2.5 h-2.5" />{r.passenger_phone}
							</a>
						{/if}
					</td>

					<td class="py-3 px-3 align-top max-w-[240px]">
						<div class="text-[11px] text-slate-700 dark:text-slate-300 truncate" title={`${r.pickup_address} → ${r.dropoff_address}`}>
							<span class="font-semibold">{r.pickup_address}</span><span class="text-slate-400 mx-1">→</span><span class="text-slate-500 dark:text-slate-400">{r.dropoff_address}</span>
						</div>
						{#if km(r.distance_meters)}
							<div class="text-[10px] text-slate-400 dark:text-slate-500 font-mono mt-0.5">{isBn ? `${formatDigits(km(r.distance_meters))} কিমি` : `${km(r.distance_meters)} km`}</div>
						{/if}
					</td>

					<td class="py-3 px-3 align-top">
						<div class="font-black font-mono text-emerald-700 dark:text-emerald-400 whitespace-nowrap">{formatBDT(r.total_fare)}</div>
						<div class="mt-1"><CodesReveal entityType="ride" entityId={r.id} hasCodes={r.has_codes} compact /></div>
					</td>

					<td class="py-3 px-3 align-top text-center whitespace-nowrap"><StatusBadge status={r.status} /></td>

					<td class="py-3 px-3 align-top">
						<div class="space-y-1.5">
							<RiderStateChip kind="ride" item={r} compact />
							<RiderControl kind="ride" item={r} {drivers} {actions} bind:selectedDriverId={selectedDriverMap[r.id]} compact />
						</div>
					</td>

					<td class="py-3 px-3.5 align-top">
						<div class="flex items-start justify-end gap-1.5">
							<StatusActions kind="ride" item={r} {actions} compact />
							<button
								type="button"
								onclick={() => actions.requestArchive('ride', r)}
								class="p-1 rounded-lg text-slate-400 hover:text-amber-600 dark:hover:text-amber-400 hover:bg-amber-50 dark:hover:bg-amber-950/40 transition-colors cursor-pointer"
								aria-label={isBn ? 'আর্কাইভ করুন' : 'Archive'}
								title={isBn ? 'আর্কাইভ করুন' : 'Archive'}
							>
								<Archive class="w-4 h-4" />
							</button>
							<button
								type="button"
								onclick={() => (expandedRowId = isExpanded ? null : r.id)}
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
						<td colspan="7" class="p-3.5 border-t border-slate-100 dark:border-slate-800">
							<div class="grid grid-cols-1 md:grid-cols-3 gap-3 text-xs">
								<div class="space-y-1">
									<div class="font-bold text-slate-700 dark:text-slate-300">{isBn ? 'যাত্রার বিবরণ:' : 'Trip details:'}</div>
									<div class="text-slate-500 dark:text-slate-400">
										<div><b>{isBn ? 'পিকআপ:' : 'Pickup:'}</b> {r.pickup_address}</div>
										<div><b>{isBn ? 'গন্তব্য:' : 'Dropoff:'}</b> {r.dropoff_address}</div>
										<div><b>{isBn ? 'যানবাহনের শ্রেণি:' : 'Ride class:'}</b> {r.vehicle_type}</div>
									</div>
								</div>
								<div class="space-y-1">
									<div class="font-bold text-slate-700 dark:text-slate-300">{isBn ? 'প্যাসেঞ্জার ও কোড:' : 'Passenger & security:'}</div>
									<div class="text-slate-500 dark:text-slate-400 space-y-1">
										<div><b>{isBn ? 'প্যাসেঞ্জার:' : 'Passenger:'}</b> {r.passenger_name} ({r.passenger_phone || 'N/A'})</div>
										{#if r.has_codes}<CodesReveal entityType="ride" entityId={r.id} hasCodes={r.has_codes} />{/if}
									</div>
								</div>
								<div class="space-y-1">
									<div class="font-bold text-slate-700 dark:text-slate-300">{isBn ? 'ড্রাইভার ইনফো:' : 'Driver info:'}</div>
									<div class="text-slate-500 dark:text-slate-400">
										{#if r.driver_id}
											<div><b>{isBn ? 'নাম:' : 'Name:'}</b> {r.driver_name}</div>
											{#if r.driver_vehicle_number}<div><b>{isBn ? 'যানবাহন নং:' : 'Vehicle #:'}</b> {r.driver_vehicle_number}</div>{/if}
											{#if r.driver_phone}<div><b>{isBn ? 'ফোন:' : 'Phone:'}</b> {r.driver_phone}</div>{/if}
										{:else}
											<div class="text-amber-600 dark:text-amber-400">{isBn ? 'এখনো কোনো ড্রাইভার নির্ধারণ করা হয়নি।' : 'No driver assigned yet.'}</div>
										{/if}
									</div>
								</div>
							</div>
						</td>
					</tr>
				{/if}
			{/each}
		</tbody>
	</table>
</div>
