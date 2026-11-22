<script lang="ts">
	import { Phone, Clock, ChevronUp, ChevronDown, Archive } from 'lucide-svelte';
	import StatusBadge from './StatusBadge.svelte';
	import RiderStateChip from './RiderStateChip.svelte';
	import RiderControl from './RiderControl.svelte';
	import StatusActions from './StatusActions.svelte';
	import CodesReveal from './CodesReveal.svelte';
	import { PARCEL_CATEGORIES } from '../_lib/types';
	import { formatBDT, formatDigits, isAwaitingRider, isSlaDelayed, timeAgo } from '../_lib/helpers';
	import type { DispatchActions } from '../_lib/actions.svelte';
	import type { DispatchDriver, DispatchParcel } from '../_lib/types';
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
		items: DispatchParcel[];
		actions: DispatchActions;
		selectedDriverMap: Record<string, string>;
	} = $props();

	const category = (p: DispatchParcel) =>
		(isBn ? PARCEL_CATEGORIES[p.parcel_category ?? '']?.bn : PARCEL_CATEGORIES[p.parcel_category ?? '']?.en) || p.parcel_category || (isBn ? 'পার্সেল' : 'Parcel');
</script>

<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs overflow-x-auto">
	<table class="w-full text-left border-collapse text-xs">
		<caption class="sr-only">{isBn ? 'পার্সেল ডিসপ্যাচ তালিকা' : 'Parcel dispatch list'}</caption>
		<thead class="bg-slate-50 dark:bg-slate-800/60 border-b border-slate-200/80 dark:border-slate-800 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
			<tr>
				<th scope="col" class="py-3 px-3.5 whitespace-nowrap">{isBn ? 'ট্র্যাকিং কোড ও ক্যাটাগরি' : 'Tracking & Category'}</th>
				<th scope="col" class="py-3 px-3 whitespace-nowrap">{isBn ? 'প্রেরক ও পিকআপ' : 'Sender & Pickup'}</th>
				<th scope="col" class="py-3 px-3 whitespace-nowrap">{isBn ? 'প্রাপক ও ড্রপঅফ' : 'Receiver & Dropoff'}</th>
				<th scope="col" class="py-3 px-3 whitespace-nowrap">{isBn ? 'ফি, সিওডি ও কোড' : 'Fee, COD & Codes'}</th>
				<th scope="col" class="py-3 px-3 text-center whitespace-nowrap">{isBn ? 'স্ট্যাটাস' : 'Status'}</th>
				<th scope="col" class="py-3 px-3 whitespace-nowrap">{isBn ? 'রাইডার' : 'Rider'}</th>
				<th scope="col" class="py-3 px-3.5 text-right whitespace-nowrap">{isBn ? 'অ্যাকশন' : 'Actions'}</th>
			</tr>
		</thead>
		<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
			{#each items as p (p.id)}
				{@const delayed = isSlaDelayed(p.created_at, isAwaitingRider('parcel', p))}
				{@const isExpanded = expandedRowId === p.id}
				<tr class="hover:bg-slate-50/80 dark:hover:bg-slate-800/40 transition-colors {delayed ? 'bg-rose-50/30 dark:bg-rose-950/20' : ''}">
					<td class="py-3 px-3.5 align-top">
						<div class="flex items-center gap-1.5 flex-wrap">
							<a href="/parcel/track/{p.id}" class="font-mono text-xs font-black text-[#5B4DFF] dark:text-indigo-400 hover:underline">#{p.tracking_code}</a>
							{#if p.is_fragile}
								<span class="text-[9px] font-black bg-rose-50 dark:bg-rose-950/60 text-rose-700 dark:text-rose-300 border border-rose-200 dark:border-rose-800 px-1.5 rounded">{isBn ? 'ভঙ্গুর' : 'Fragile'}</span>
							{/if}
							{#if delayed}<span class="w-2 h-2 rounded-full bg-rose-500 animate-pulse" role="img" aria-label={isBn ? 'বিলম্বিত' : 'Delayed'} title={isBn ? 'বিলম্বিত' : 'Delayed'}></span>{/if}
						</div>
						<div class="text-[10px] text-slate-500 dark:text-slate-400 mt-0.5">{category(p)} · {isBn ? `${formatDigits(p.weight_kg ?? 1)} কেজি` : `${p.weight_kg ?? 1} kg`}</div>
						<div class="text-[10px] text-slate-400 dark:text-slate-500 mt-0.5 flex items-center gap-1"><Clock class="w-3 h-3" /><span>{timeAgo(p.created_at)}</span></div>
					</td>

					<td class="py-3 px-3 align-top max-w-[200px]">
						<div class="font-bold text-slate-900 dark:text-white truncate">{p.sender_name}</div>
						{#if p.sender_phone}
							<a href="tel:{p.sender_phone}" class="text-[10px] font-mono text-[#5B4DFF] dark:text-indigo-400 hover:underline inline-flex items-center gap-0.5" aria-label={isBn ? `প্রেরক ${p.sender_name}-কে কল করুন` : `Call sender ${p.sender_name}`}>
								<Phone class="w-2.5 h-2.5" />{p.sender_phone}
							</a>
						{/if}
						<div class="text-[10px] text-slate-500 dark:text-slate-400 truncate mt-0.5" title={p.pickup_address}>{p.pickup_address}</div>
					</td>

					<td class="py-3 px-3 align-top max-w-[200px]">
						<div class="font-bold text-slate-900 dark:text-white truncate">{p.receiver_name}</div>
						{#if p.receiver_phone}
							<a href="tel:{p.receiver_phone}" class="text-[10px] font-mono text-[#5B4DFF] dark:text-indigo-400 hover:underline inline-flex items-center gap-0.5" aria-label={isBn ? `প্রাপক ${p.receiver_name}-কে কল করুন` : `Call receiver ${p.receiver_name}`}>
								<Phone class="w-2.5 h-2.5" />{p.receiver_phone}
							</a>
						{/if}
						<div class="text-[10px] text-slate-500 dark:text-slate-400 truncate mt-0.5" title={p.dropoff_address}>{p.dropoff_address}</div>
					</td>

					<td class="py-3 px-3 align-top">
						<div class="font-black font-mono text-emerald-700 dark:text-emerald-400 whitespace-nowrap">{formatBDT(p.delivery_fee)}</div>
						{#if Number(p.cod_amount) > 0}
							<div class="mt-1"><span class="text-[9px] font-mono bg-amber-50 dark:bg-amber-950/60 text-amber-800 dark:text-amber-300 px-1.5 py-0.5 rounded font-bold">COD: {formatBDT(p.cod_amount)}</span></div>
						{/if}
						<div class="mt-1"><CodesReveal entityType="parcel" entityId={p.id} hasCodes={p.has_codes} compact /></div>
					</td>

					<td class="py-3 px-3 align-top text-center whitespace-nowrap"><StatusBadge status={p.status} /></td>

					<td class="py-3 px-3 align-top">
						<div class="space-y-1.5">
							<RiderStateChip kind="parcel" item={p} compact />
							<RiderControl kind="parcel" item={p} {drivers} {actions} bind:selectedDriverId={selectedDriverMap[p.id]} compact />
						</div>
					</td>

					<td class="py-3 px-3.5 align-top">
						<div class="flex items-start justify-end gap-1.5">
							<StatusActions kind="parcel" item={p} {actions} compact />
							<button
								type="button"
								onclick={() => actions.requestArchive('parcel', p)}
								class="p-1 rounded-lg text-slate-400 hover:text-amber-600 dark:hover:text-amber-400 hover:bg-amber-50 dark:hover:bg-amber-950/40 transition-colors cursor-pointer"
								aria-label={isBn ? 'আর্কাইভ করুন' : 'Archive'}
								title={isBn ? 'আর্কাইভ করুন' : 'Archive'}
							>
								<Archive class="w-4 h-4" />
							</button>
							<button
								type="button"
								onclick={() => (expandedRowId = isExpanded ? null : p.id)}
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
									<div class="font-bold text-slate-700 dark:text-slate-300">{isBn ? 'পার্সেল বিবরণ:' : 'Parcel details:'}</div>
									<div class="text-slate-500 dark:text-slate-400">
										<div><b>{isBn ? 'ক্যাটাগরি:' : 'Category:'}</b> {category(p)}</div>
										<div><b>{isBn ? 'ওজন:' : 'Weight:'}</b> {isBn ? `${formatDigits(p.weight_kg ?? 1)} কেজি` : `${p.weight_kg ?? 1} kg`}</div>
										{#if p.notes}<div><b>{isBn ? 'নোট:' : 'Notes:'}</b> {p.notes}</div>{/if}
									</div>
								</div>
								<div class="space-y-1">
									<div class="font-bold text-slate-700 dark:text-slate-300">{isBn ? 'যোগাযোগ ও নিরাপত্তা:' : 'Contacts & security:'}</div>
									<div class="text-slate-500 dark:text-slate-400 space-y-1">
										<div><b>{isBn ? 'প্রেরক:' : 'Sender:'}</b> {p.sender_name} ({p.sender_phone || 'N/A'})</div>
										<div><b>{isBn ? 'প্রাপক:' : 'Receiver:'}</b> {p.receiver_name} ({p.receiver_phone || 'N/A'})</div>
										{#if p.has_codes}<CodesReveal entityType="parcel" entityId={p.id} hasCodes={p.has_codes} />{/if}
									</div>
								</div>
								<div class="space-y-1 text-right">
									<a href="/parcel/track/{p.id}" class="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl bg-slate-900 text-white dark:bg-white dark:text-slate-900 font-bold text-xs hover:opacity-90 transition-opacity">
										<span>{isBn ? 'লাইভ ট্র্যাকিং পেজ' : 'Live tracking page'}</span><span aria-hidden="true">→</span>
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
