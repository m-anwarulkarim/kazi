<script lang="ts">
	import { CheckCircle2, Phone, Clock, Store, Info } from 'lucide-svelte';
	import { riderState, riderStateLabel, waitingMinutes, waitLevel, WAIT_CLASS, formatWaiting } from '../_lib/helpers';
	import type { DispatchItem, EntityType } from '../_lib/types';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { clock } from '../_lib/clock.svelte';

	let isBn = $derived(i18n.isBangla);

	let { kind, item, showWaiting = true, compact = false }: { kind: EntityType; item: DispatchItem; showWaiting?: boolean; compact?: boolean } = $props();

	let state = $derived(riderState(kind, item));
	let waitMin = $derived(state === 'awaiting_rider' && showWaiting ? waitingMinutes(item.created_at, clock.now) : null);
</script>

<div class="inline-flex items-center gap-1.5 flex-wrap">
	{#if state === 'assigned'}
		<div class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-lg bg-emerald-50 dark:bg-emerald-950/50 border border-emerald-200 dark:border-emerald-800 text-[11px] font-bold text-emerald-800 dark:text-emerald-300">
			<CheckCircle2 class="w-3 h-3 text-emerald-600 dark:text-emerald-400 shrink-0" />
			<span class="truncate {compact ? 'max-w-[100px]' : 'max-w-[180px]'}">{item.driver_name || (isBn ? 'নির্ধারিত' : 'Assigned')}</span>
			{#if item.driver_vehicle_number}<span class="text-[9px] font-mono opacity-75">({item.driver_vehicle_number})</span>{/if}
			{#if item.driver_phone}
				<a href="tel:{item.driver_phone}" class="p-0.5 rounded hover:bg-emerald-200/60 dark:hover:bg-emerald-900" aria-label={isBn ? `${item.driver_name || 'রাইডার'}-কে কল করুন` : `Call ${item.driver_name || 'rider'}`}>
					<Phone class="w-3 h-3" />
				</a>
			{/if}
		</div>
	{:else if state === 'not_needed'}
		<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg text-[10px] font-bold bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300">
			<Info class="w-3 h-3" />{riderStateLabel(state, kind, item)}
		</span>
	{:else if state === 'awaiting_merchant'}
		<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg text-[10px] font-bold bg-sky-50 text-sky-700 border border-sky-200 dark:bg-sky-950/60 dark:text-sky-300 dark:border-sky-800">
			<Store class="w-3 h-3" />{riderStateLabel(state, kind, item)}
		</span>
	{:else if state === 'awaiting_rider'}
		<span class="inline-flex items-center px-2 py-0.5 rounded-lg text-[10px] font-bold bg-rose-50 text-rose-600 border border-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800">
			{riderStateLabel(state, kind, item)}
		</span>
		{#if waitMin !== null}
			<span class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md text-[10px] font-bold {WAIT_CLASS[waitLevel(waitMin)]}">
				<Clock class="w-3 h-3" />{formatWaiting(waitMin)}
			</span>
		{/if}
	{:else}
		<span class="text-[10px] text-slate-400">—</span>
	{/if}
</div>
