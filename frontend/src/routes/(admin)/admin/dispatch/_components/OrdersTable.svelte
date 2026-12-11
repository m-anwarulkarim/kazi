<script lang="ts">
	import { dispatchAccess } from '../_lib/access.svelte';
	import { Phone, MapPin, Clock, ChevronUp, ChevronDown, Archive } from 'lucide-svelte';
	import StatusBadge from './StatusBadge.svelte';
	import RiderStateChip from './RiderStateChip.svelte';
	import RiderControl from './RiderControl.svelte';
	import StatusActions from './StatusActions.svelte';
	import CodesReveal from './CodesReveal.svelte';
	import { formatMoney, isAwaitingRider, isSlaDelayed, timeAgo } from '../_lib/helpers';
	import type { DispatchActions } from '../_lib/actions.svelte';
	import type { DispatchDriver, DispatchOrder } from '../_lib/types';
	import { i18n, t} from '$lib/i18n/index.svelte.js';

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

<div class="rounded-2xl border border-border bg-card shadow-xs overflow-x-auto">
	<table class="w-full text-left border-collapse text-xs">
		<caption class="sr-only">{t('food_order_dispatch_list')}</caption>
		<thead class="bg-muted/60 border-b border-border text-[11px] font-bold text-muted-foreground uppercase tracking-wider">
			<tr>
				<th scope="col" class="py-3 px-3.5 whitespace-nowrap">{t('order_id_time')}</th>
				<th scope="col" class="py-3 px-3 whitespace-nowrap">{t('store_dropoff')}</th>
				<th scope="col" class="py-3 px-3 whitespace-nowrap">{t('bill_codes')}</th>
				<th scope="col" class="py-3 px-3 text-center whitespace-nowrap">{t('admin_col_status')}</th>
				<th scope="col" class="py-3 px-3 whitespace-nowrap">{t('ord_rider_assigned_label')}</th>
				<th scope="col" class="py-3 px-3.5 text-right whitespace-nowrap">{t('actions')}</th>
			</tr>
		</thead>
		<tbody class="divide-y divide-border">
			{#each items as o (o.id)}
				{@const delayed = isSlaDelayed(o.created_at, isAwaitingRider('order', o))}
				{@const isExpanded = expandedRowId === o.id}
				<tr class="hover:bg-muted/40 transition-colors {delayed ? 'bg-rose-50/30 dark:bg-rose-950/20' : ''}">
					<td class="py-3 px-3.5 align-top">
						<div class="flex items-center gap-1.5 flex-wrap">
							<a href={dispatchAccess.admin ? `/admin/orders/${o.id}` : undefined} class="font-mono text-xs font-black text-primary dark:text-indigo-400 hover:underline">#{o.order_number}</a>
							{#if delayed}<span class="w-2 h-2 rounded-full bg-rose-500 animate-pulse" role="img" aria-label={t('delayed')} title={t('delayed')}></span>{/if}
						</div>
						<div class="text-[10px] text-muted-foreground mt-0.5 flex items-center gap-1"><Clock class="w-3 h-3" /><span>{timeAgo(o.created_at)}</span></div>
					</td>

					<td class="py-3 px-3 align-top max-w-[260px]">
						{#if dispatchAccess.admin && o.merchant_id}
							<a
								href="/admin/stores/{o.merchant_id}"
								class="block font-bold text-foreground hover:text-primary hover:underline truncate transition-colors"
								title={o.merchant_name}
							>
								{o.merchant_name}
							</a>
						{:else}
							<div class="font-bold text-foreground truncate" title={o.merchant_name}>{o.merchant_name}</div>
						{/if}
						<div class="text-[11px] text-muted-foreground truncate flex items-center gap-1 mt-0.5" title={o.delivery_address}>
							<MapPin class="w-3 h-3 text-muted-foreground shrink-0" /><span class="truncate">{o.delivery_address}</span>
						</div>
						<div class="text-[10px] text-muted-foreground mt-0.5 flex items-center gap-1">
							<span class="font-medium text-foreground">{o.customer_name}</span>
							{#if o.customer_phone}
								<a href="tel:{o.customer_phone}" class="text-primary dark:text-indigo-400 hover:underline font-mono inline-flex items-center gap-0.5" aria-label={t('ui_call_3', { p0: o.customer_name })}>
									<Phone class="w-2.5 h-2.5" />{o.customer_phone}
								</a>
							{/if}
						</div>
					</td>

					<td class="py-3 px-3 align-top">
						<div class="font-black font-mono text-foreground whitespace-nowrap">{formatMoney(o.total_amount, o.currency)}</div>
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
							{#if dispatchAccess.admin}
							<button
								type="button"
								onclick={() => actions.requestArchive('order', o)}
								class="p-1 rounded-lg text-muted-foreground hover:text-amber-600 dark:hover:text-amber-400 hover:bg-amber-50 dark:hover:bg-amber-950/40 transition-colors cursor-pointer"
								aria-label={t('archive')}
								title={t('archive')}
							>
								<Archive class="w-4 h-4" />
							</button>
							{/if}
							<button
								type="button"
								onclick={() => (expandedRowId = isExpanded ? null : o.id)}
								class="p-1 rounded-lg text-muted-foreground hover:text-foreground hover:bg-accent transition-colors cursor-pointer"
								aria-expanded={isExpanded}
								aria-label={isExpanded ? (t('hide_details')) : t('show_details')}
								title={isExpanded ? (t('hide_details')) : t('show_details')}
							>
								{#if isExpanded}<ChevronUp class="w-4 h-4" />{:else}<ChevronDown class="w-4 h-4" />{/if}
							</button>
						</div>
					</td>
				</tr>

				{#if isExpanded}
					<tr class="bg-muted/30">
						<td colspan="6" class="p-3.5 border-t border-border">
							<div class="grid grid-cols-1 md:grid-cols-3 gap-3 text-xs">
								<div class="space-y-1">
									<div class="font-bold text-foreground">{t('delivery_details')}</div>
									<div class="text-muted-foreground">
										<div><b>{t('store_34')}</b> {o.merchant_name}</div>
										<div><b>{t('address')}</b> {o.delivery_address}</div>
										<div><b>{t('customer')}</b> {o.customer_name} ({o.customer_phone || 'N/A'})</div>
									</div>
								</div>
								<div class="space-y-1">
									<div class="font-bold text-foreground">{t('security_verification')}</div>
									{#if o.has_codes}
										<CodesReveal entityType="order" entityId={o.id} hasCodes={o.has_codes} />
									{:else}
										<span class="text-muted-foreground">{t('no_codes')}</span>
									{/if}
								</div>
								<div class="space-y-1 text-right">
									<a href={dispatchAccess.admin ? `/admin/orders/${o.id}` : undefined} class="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl bg-foreground text-background font-bold text-xs hover:opacity-90 transition-opacity">
										<span>{t('view_full_order')}</span><span aria-hidden="true">→</span>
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
