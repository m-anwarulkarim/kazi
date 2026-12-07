<script lang="ts">
	import { dispatchAccess } from '../_lib/access.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Phone, MapPin, Clock, AlertTriangle } from 'lucide-svelte';
	import StatusBadge from './StatusBadge.svelte';
	import RiderStateChip from './RiderStateChip.svelte';
	import RiderControl from './RiderControl.svelte';
	import StatusActions from './StatusActions.svelte';
	import CodesReveal from './CodesReveal.svelte';
	import { PARCEL_CATEGORIES } from '../_lib/types';
	import { formatBDT, formatMoney, formatDigits, isAwaitingRider, isSlaDelayed, timeAgo } from '../_lib/helpers';
	import type { DispatchActions } from '../_lib/actions.svelte';
	import type { DispatchDriver, DispatchItem, DispatchOrder, DispatchParcel, DispatchRide, EntityType } from '../_lib/types';
	import { i18n, t} from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);

	let {
		kind,
		items,
		drivers,
		actions,
		selectedDriverMap = $bindable()
	}: {
		kind: EntityType;
		items: DispatchItem[];
		drivers: DispatchDriver[];
		actions: DispatchActions;
		selectedDriverMap: Record<string, string>;
	} = $props();

	const asOrder = (i: DispatchItem) => i as DispatchOrder;
	const asRide = (i: DispatchItem) => i as DispatchRide;
	const asParcel = (i: DispatchItem) => i as DispatchParcel;
	const km = (m?: number) => (Number(m) > 0 ? (Number(m) / 1000).toFixed(1) : '');
</script>

<ul class="space-y-3" aria-label={t('dispatch_list')}>
	{#each items as item (item.id)}
		{@const delayed = isSlaDelayed(item.created_at, isAwaitingRider(kind, item))}
		<li>
			<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 dark:bg-slate-900 shadow-xs {delayed ? 'border-rose-300 dark:border-rose-800/80' : ''}">
				<CardContent class="p-4 flex flex-col gap-3">
					<!-- Header: reference, status, money, time -->
					<div class="flex items-center gap-2 flex-wrap">
						{#if kind === 'order'}
							<a href={dispatchAccess.admin ? `/admin/orders/${item.id}` : undefined} class="font-mono text-sm font-black text-[#5B4DFF] dark:text-indigo-400 hover:underline">#{asOrder(item).order_number}</a>
						{:else if kind === 'ride'}
							<span class="font-mono text-sm font-black text-slate-900 dark:text-white">#{item.id.slice(0, 8)}</span>
							<Badge class="bg-indigo-50 text-indigo-700 border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 dark:border-indigo-800 text-[10px] uppercase font-black">{asRide(item).vehicle_type}</Badge>
						{:else}
							<a href="/parcel/track/{item.id}" class="font-mono text-sm font-black text-[#5B4DFF] dark:text-indigo-400 hover:underline">#{asParcel(item).tracking_code}</a>
						{/if}
						<StatusBadge status={item.status} />
						<span class="text-xs font-black font-mono text-emerald-700 dark:text-emerald-400">
							{#if kind === 'order'}{formatMoney(asOrder(item).total_amount, asOrder(item).currency)}{:else if kind === 'ride'}{formatBDT(asRide(item).total_fare)}{:else}{t('fee_32')}: {formatBDT(asParcel(item).delivery_fee)}{/if}
						</span>
						{#if kind === 'ride' && km(asRide(item).distance_meters)}
							<span class="text-[10px] font-mono bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 px-2 py-0.5 rounded-md font-bold">{formatDigits(km(asRide(item).distance_meters))} {t('km')}</span>
						{/if}
						{#if kind === 'parcel'}
							{@const p = asParcel(item)}
							{#if Number(p.cod_amount) > 0}
								<span class="text-[10px] font-mono bg-amber-50 dark:bg-amber-950/60 text-amber-800 dark:text-amber-300 px-2 py-0.5 rounded-md font-bold">COD: {formatBDT(p.cod_amount)}</span>
							{/if}
							{#if p.parcel_category || p.weight_kg}
								<span class="text-[10px] bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 px-2 py-0.5 rounded-md font-bold">
									{(isBn ? PARCEL_CATEGORIES[p.parcel_category ?? '']?.bn : PARCEL_CATEGORIES[p.parcel_category ?? '']?.en) || p.parcel_category || (t('parcel'))} · {isBn ? `${formatDigits(p.weight_kg ?? 1)} কেজি` : `${p.weight_kg ?? 1} kg`}
								</span>
							{/if}
							{#if p.is_fragile}
								<span class="text-[10px] font-black bg-rose-50 dark:bg-rose-950/60 text-rose-700 dark:text-rose-300 border border-rose-200 dark:border-rose-800 px-2 py-0.5 rounded-md">{t('fragile')}</span>
							{/if}
						{/if}
						{#if item.created_at}
							<span class="text-[10px] text-slate-500 dark:text-slate-400 inline-flex items-center gap-1"><Clock class="w-3 h-3" /> {timeAgo(item.created_at)}</span>
						{/if}
						{#if delayed}
							<span class="text-[10px] font-black px-2 py-0.5 rounded-md bg-rose-100 text-rose-700 dark:bg-rose-950 dark:text-rose-300 border border-rose-300 dark:border-rose-800 inline-flex items-center gap-1 animate-pulse">
								<AlertTriangle class="w-3 h-3" /> {t('delayed')}
							</span>
						{/if}
					</div>

					<!-- Parties and addresses -->
					<div class="space-y-1.5 min-w-0">
						{#if kind === 'order'}
							{@const o = asOrder(item)}
							<p class="text-xs text-slate-700 dark:text-slate-300 flex items-center gap-1.5 flex-wrap">
								<b class="text-slate-900 dark:text-white">{o.merchant_name}</b><span aria-hidden="true">→</span><b class="text-slate-900 dark:text-white">{o.customer_name}</b>
								{#if o.customer_phone}
									<a href="tel:{o.customer_phone}" class="inline-flex items-center gap-1 text-[11px] font-mono font-bold text-[#5B4DFF] dark:text-indigo-400 hover:underline" aria-label={isBn ? `${o.customer_name}-কে কল করুন` : `Call ${o.customer_name}`}>
										<Phone class="w-3 h-3" /> {o.customer_phone}
									</a>
								{/if}
							</p>
							<p class="text-[11px] text-slate-500 dark:text-slate-400 flex items-start gap-1"><MapPin class="w-3 h-3 text-slate-400 shrink-0 mt-0.5" /> {o.delivery_address}</p>
						{:else if kind === 'ride'}
							{@const r = asRide(item)}
							<p class="text-xs text-slate-700 dark:text-slate-300 flex items-center gap-1.5 flex-wrap">
								<span>{t('passenger')}: <b class="text-slate-900 dark:text-white">{r.passenger_name}</b></span>
								{#if r.passenger_phone}
									<a href="tel:{r.passenger_phone}" class="inline-flex items-center gap-1 text-[11px] font-mono font-bold text-[#5B4DFF] dark:text-indigo-400 hover:underline" aria-label={isBn ? `${r.passenger_name}-কে কল করুন` : `Call ${r.passenger_name}`}>
										<Phone class="w-3 h-3" /> {r.passenger_phone}
									</a>
								{/if}
							</p>
							<p class="text-[11px] text-slate-500 dark:text-slate-400 flex items-start gap-1"><MapPin class="w-3 h-3 text-slate-400 shrink-0 mt-0.5" /> {r.pickup_address} → {r.dropoff_address}</p>
						{:else}
							{@const p = asParcel(item)}
							<p class="text-xs text-slate-700 dark:text-slate-300 flex items-center gap-1.5 flex-wrap">
								<b class="text-slate-900 dark:text-white">{p.sender_name}</b>
								{#if p.sender_phone}
									<a href="tel:{p.sender_phone}" class="inline-flex items-center gap-0.5 text-[11px] font-mono font-bold text-[#5B4DFF] dark:text-indigo-400 hover:underline" aria-label={isBn ? `প্রেরক ${p.sender_name}-কে কল করুন` : `Call sender ${p.sender_name}`}><Phone class="w-3 h-3" /> {p.sender_phone}</a>
								{/if}
								<span aria-hidden="true">→</span>
								<b class="text-slate-900 dark:text-white">{p.receiver_name}</b>
								{#if p.receiver_phone}
									<a href="tel:{p.receiver_phone}" class="inline-flex items-center gap-0.5 text-[11px] font-mono font-bold text-[#5B4DFF] dark:text-indigo-400 hover:underline" aria-label={isBn ? `প্রাপক ${p.receiver_name}-কে কল করুন` : `Call receiver ${p.receiver_name}`}><Phone class="w-3 h-3" /> {p.receiver_phone}</a>
								{/if}
							</p>
							<p class="text-[11px] text-slate-500 dark:text-slate-400 flex items-start gap-1"><MapPin class="w-3 h-3 text-slate-400 shrink-0 mt-0.5" /> {p.pickup_address} → {p.dropoff_address}</p>
							{#if p.notes}<p class="text-[11px] text-slate-500 dark:text-slate-400">{t('note_33')}: {p.notes}</p>{/if}
						{/if}
					</div>

					<!-- Rider state + controls -->
					<div class="flex flex-col gap-2 pt-2 border-t border-slate-100 dark:border-slate-800">
						<div class="flex items-center gap-2 flex-wrap">
							<RiderStateChip {kind} {item} />
							<CodesReveal entityType={kind} entityId={item.id} hasCodes={item.has_codes} />
						</div>
						<RiderControl {kind} {item} {drivers} {actions} bind:selectedDriverId={selectedDriverMap[item.id]} />
						<StatusActions {kind} {item} {actions} />
					</div>
				</CardContent>
			</Card>
		</li>
	{/each}
</ul>
