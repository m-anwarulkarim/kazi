<script lang="ts">
	/**
	 * Order history & management. Uses the SAME store, actions, dialogs and building blocks as the dashboard
	 * (../_lib, ../_components); this page only adds search, status tabs, the table/rows layout and receipts.
	 */
	import { onMount } from 'svelte';
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu/index.js';
	import {
		Package,
		Clock,
		Bike,
		RotateCw,
		ChevronDown,
		ChevronUp,
		Banknote,
		MapPin,
		CalendarDays,
		TrendingUp,
		ShoppingBag,
		Printer,
		Receipt,
		FileText,
		Search,
		X,
		WifiOff,
		Store,
		MoreVertical
	} from 'lucide-svelte';
	import { getRiderEta } from '$lib/utils/rider-eta';
	import { printContent } from '$lib/utils/print';
	import { generateKOT } from '$lib/components/print/kot-template';
	import { generateReceipt } from '$lib/components/print/receipt-template';
	import { MerchantOrderStore, OrderActions, hasRider, type MerchantOrder, type OrderStatus } from '../_lib/orders.svelte';
	import { merchantStore } from '../_lib/merchant.svelte';
	import { sound } from '../_lib/sound.svelte';
	import { formatDhakaDateTime, formatMoney, tr } from '../_lib/format';
	import OrderDialogs from '../_components/OrderDialogs.svelte';
	import OrderActionButtons from '../_components/OrderActionButtons.svelte';
	import StatusBadge from '../_components/StatusBadge.svelte';
	import OrderTypeChip from '../_components/OrderTypeChip.svelte';
	import LiveIndicator from '../_components/LiveIndicator.svelte';

	type TabKey = 'all' | 'pending' | 'confirmed' | 'preparing' | 'ready' | 'on_the_way' | 'delivered' | 'cancelled';

	const HISTORY_LIMIT = 200;
	const store = new MerchantOrderStore({ limit: HISTORY_LIMIT, intervalMs: 15000 });
	const actions = new OrderActions(store);
	const poller = store.poller;

	let activeTab = $state<TabKey>('pending');
	let searchQuery = $state('');
	let expandedOrderId = $state<string | null>(null);

	const TABS = $derived<{ key: TabKey; label: string; statuses?: OrderStatus[] }[]>([
		{ key: 'pending', label: t('new_3'), statuses: ['PLACED'] },
		{ key: 'confirmed', label: t('accepted'), statuses: ['ACCEPTED_BY_RESTAURANT'] },
		{ key: 'preparing', label: t('status_preparing'), statuses: ['PREPARING'] },
		{ key: 'ready', label: t('ready'), statuses: ['READY_FOR_PICKUP'] },
		{ key: 'on_the_way', label: t('on_the_way_3'), statuses: ['PICKED_UP', 'ON_THE_WAY'] },
		{ key: 'delivered', label: t('mads_status_completed'), statuses: ['DELIVERED'] },
		{ key: 'cancelled', label: t('status_cancelled'), statuses: ['CANCELLED', 'REFUNDED'] },
		{ key: 'all', label: t('all_orders') }
	]);

	function tabCount(statuses?: OrderStatus[]): number {
		return statuses ? store.orders.filter((o) => statuses.includes(o.status)).length : store.orders.length;
	}

	const filtered = $derived.by(() => {
		const tab = TABS.find((t) => t.key === activeTab);
		let list = store.orders;
		if (tab?.statuses) list = list.filter((o) => tab.statuses!.includes(o.status));
		const q = searchQuery.trim().toLowerCase();
		if (q) {
			list = list.filter(
				(o) =>
					o.order_number.toLowerCase().includes(q) ||
					o.delivery_address.toLowerCase().includes(q) ||
					o.items.some((it) => it.item_name.toLowerCase().includes(q))
			);
		}
		return list;
	});

	function toggleExpand(id: string) {
		expandedOrderId = expandedOrderId === id ? null : id;
	}
	const summary = (o: MerchantOrder) => o.items.map((it) => `${it.quantity}x ${it.item_name}`).join(', ');

	function printKot(o: MerchantOrder) {
		printContent(generateKOT(o, i18n.isBangla ? 'bn' : 'en'), `${merchantStore.verticalConfig.orderLabels.printTicketPrefix} #${o.order_number}`);
	}
	function printReceipt(o: MerchantOrder) {
		const m = merchantStore.profile;
		printContent(
			generateReceipt({ ...o, amountsInTaka: true }, m ? { name: m.name, phone: m.phone, address: m.address } : undefined, i18n.isBangla ? 'bn' : 'en'),
			`Receipt #${o.order_number}`
		);
	}

	onMount(() => {
		const releaseSound = sound.retain();
		let disposed = false;
		void (async () => {
			const p = await merchantStore.ready();
			if (disposed || !p) return;
			store.start(p.id);
		})();
		return () => {
			disposed = true;
			store.stop();
			releaseSound();
		};
	});
</script>

{#snippet riderCell(ord: MerchantOrder)}
	{#if !ord.requires_rider}
		<span class="inline-flex items-center gap-1 text-[10px] font-bold text-orange-700"><Store class="w-3 h-3" aria-hidden="true" />{t('customer_collects')}</span>
	{:else if hasRider(ord)}
		{@const eta = getRiderEta(ord.rider_lat, ord.rider_lng, ord.merchant_lat, ord.merchant_lng, ord.rider_location_updated_at)}
		<span class="inline-flex items-center gap-1 text-[10px] font-bold text-emerald-700"><Bike class="w-3 h-3" aria-hidden="true" />{t('assigned')}</span>
		{#if eta}
			<div class="mt-1 text-[10px] font-semibold text-muted-foreground flex items-center gap-1 {eta.stale ? 'opacity-60' : ''}">
				<MapPin class="w-3 h-3" aria-hidden="true" />{eta.distanceText} · ~{eta.minutesText}
				{#if eta.stale}<span class="text-amber-600">({t('old_location')})</span>{/if}
			</div>
		{/if}
	{:else if ord.status === 'DELIVERED' || ord.status === 'CANCELLED' || ord.status === 'REFUNDED'}
		<span class="text-muted-foreground text-[11px]">—</span>
	{:else}
		<span class="text-[10px] font-bold text-muted-foreground">{t('no_rider_yet')}</span>
	{/if}
{/snippet}

<div class="space-y-6 max-w-6xl">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-border/80">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-foreground tracking-tight flex items-center gap-2.5">
				<div class="w-10 h-10 rounded-xl bg-primary/10 text-primary flex items-center justify-center"><Package class="w-5 h-5" /></div>
				<span>{t('order_history_management')}</span>
			</h1>
		</div>
		<div class="flex items-center gap-2 flex-wrap">
			<LiveIndicator
				failed={poller.failed}
				hidden={poller.hidden}
				paused={poller.paused}
				lastUpdated={poller.lastUpdated}
				errorMessage={poller.errorMessage}
				onretry={() => store.refresh(true)}
			/>
			<Button
				variant="outline"
				class="rounded-xl border-border/80 text-foreground hover:bg-muted h-10 gap-1.5 cursor-pointer"
				onclick={() => store.refresh(true)}
				disabled={poller.refreshing}
				aria-label={t('refresh_orders')}
			>
				<RotateCw class="w-3.5 h-3.5 {poller.refreshing ? 'animate-spin text-primary' : ''}" />
				<span class="text-xs">{t('common.refresh')}</span>
			</Button>
		</div>
	</div>

	<!-- Search + Tabs -->
	<div class="flex flex-col sm:flex-row sm:items-center gap-3">
		<div class="relative flex-1 sm:max-w-xs">
			<Search class="w-4 h-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
			<input
				type="text"
				bind:value={searchQuery}
				aria-label={t('search_orders')}
				placeholder={t('search_order_address_or_item')}
				class="w-full pl-9 pr-10 h-10 text-xs bg-background border border-border/80 rounded-xl focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
			/>
			{#if searchQuery}
				<button
					type="button"
					onclick={() => (searchQuery = '')}
					aria-label={t('clear_search')}
					class="absolute right-1 top-1/2 -translate-y-1/2 w-8 h-8 flex items-center justify-center text-muted-foreground hover:text-muted-foreground cursor-pointer"
				>
					<X class="w-3.5 h-3.5" />
				</button>
			{/if}
		</div>

		<div class="flex items-center gap-1.5 p-1 bg-muted/90 rounded-2xl border border-border/60 overflow-x-auto text-xs font-semibold flex-1" role="tablist" aria-label={t('order_status')}>
			{#each TABS as tab (tab.key)}
				<button
					type="button"
					role="tab"
					aria-selected={activeTab === tab.key}
					onclick={() => (activeTab = tab.key)}
					class="px-3 min-h-9 rounded-xl transition-all whitespace-nowrap cursor-pointer flex items-center gap-1.5 {activeTab === tab.key ? 'bg-background text-foreground font-bold shadow-2xs' : 'text-muted-foreground hover:text-foreground'}"
				>
					<span>{tab.label}</span>
					<span class="text-[10px] font-mono px-1.5 rounded-md {activeTab === tab.key ? 'bg-primary/10 text-primary' : 'bg-muted/70 text-muted-foreground'}">
						{formatNumber(tabCount(tab.statuses))}
					</span>
				</button>
			{/each}
		</div>
	</div>

	<!-- Orders -->
	{#if poller.loading && !poller.hasLoadedOnce}
		<div class="py-24 text-center bg-background rounded-2xl border border-border/80" role="status">
			<div class="w-10 h-10 border-4 border-primary border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-muted-foreground">{t('loading_orders_4')}</p>
		</div>
	{:else if !poller.hasLoadedOnce && poller.failed}
		<div class="p-12 rounded-2xl border border-rose-200 bg-rose-50 text-center space-y-3" role="alert">
			<WifiOff class="w-9 h-9 text-rose-400 mx-auto" />
			<p class="text-sm font-bold text-rose-700">{t('could_not_load_orders')}</p>
			<p class="text-xs text-rose-600">{poller.errorMessage}</p>
			<Button class="h-11 rounded-xl cursor-pointer" onclick={() => store.refresh(true)}>{t('try_again')}</Button>
		</div>
	{:else if filtered.length === 0}
		<div class="p-16 rounded-2xl border border-border/80 bg-background text-center space-y-3 shadow-xs">
			<Package class="w-12 h-12 text-muted-foreground mx-auto" />
			<p class="text-base font-bold text-foreground">
				{searchQuery ? t('no_orders_match_your_search') : t('no_orders_in_this_tab')}
			</p>
		</div>
	{:else}
		<div class="rounded-2xl border border-border/80 bg-background shadow-xs overflow-hidden">
			<div class="px-4 py-3 bg-muted/60 border-b border-border flex items-center justify-between text-xs text-muted-foreground">
				<span>{`Showing ${filtered.length} orders`}</span>
				<span class="text-[11px] text-muted-foreground">{t('use_the_arrow_to_see_items_print')}</span>
			</div>

			<!-- Desktop table (wide screens) -->
			<div class="hidden 2xl:block overflow-x-auto">
				<table class="w-full text-left border-collapse text-xs">
					<thead class="bg-muted/90 border-b border-border/70 text-[11px] font-bold text-muted-foreground uppercase tracking-wider">
						<tr>
							<th scope="col" class="py-3 px-3 whitespace-nowrap">{t('order_time')}</th>
							<th scope="col" class="py-3 px-2.5 whitespace-nowrap">{t('address_104')}</th>
							<th scope="col" class="py-3 px-2.5 whitespace-nowrap">{t('items')}</th>
							<th scope="col" class="py-3 px-2.5 whitespace-nowrap">{t('total_payment')}</th>
							<th scope="col" class="py-3 px-2.5 whitespace-nowrap">{t('comm_col_status')}</th>
							<th scope="col" class="py-3 px-2.5 whitespace-nowrap">{t('ord_rider_assigned_label')}</th>
							<th scope="col" class="py-3 px-3 text-right whitespace-nowrap">{t('actions')}</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-border">
						{#each filtered as ord (ord.id)}
							{@const isExpanded = expandedOrderId === ord.id}
							<tr class="hover:bg-muted/80 transition-colors">
								<td class="py-3 px-3.5 whitespace-nowrap">
									<div class="flex items-center gap-1.5 font-mono font-black text-foreground">
										<button
											type="button"
											onclick={() => toggleExpand(ord.id)}
											aria-expanded={isExpanded}
											aria-label={`Toggle details of order ${ord.order_number}`}
											class="w-8 h-8 flex items-center justify-center rounded-lg text-muted-foreground hover:text-foreground hover:bg-muted cursor-pointer"
										>
											{#if isExpanded}<ChevronUp class="w-3.5 h-3.5 text-primary" />{:else}<ChevronDown class="w-3.5 h-3.5" />{/if}
										</button>
										<span>#{ord.order_number}</span>
									</div>
									<div class="text-[11px] text-muted-foreground font-mono mt-0.5 flex items-center gap-1 pl-9">
										<CalendarDays class="w-3 h-3" aria-hidden="true" /><span>{formatDhakaDateTime(ord.created_at)}</span>
									</div>
									<div class="pl-9 mt-1"><OrderTypeChip type={ord.order_type} /></div>
								</td>
								<td class="py-3 px-3 min-w-[160px] max-w-[220px]">
									{#if ord.order_type === 'pickup' || ord.order_type === 'dine_in'}
										<span class="text-muted-foreground text-[11px]">{ord.order_type === 'dine_in' ? t('otype_dine_in') : t('pickup_at_store')}</span>
									{:else if ord.delivery_address}
										<div class="text-foreground truncate flex items-center gap-1" title={ord.delivery_address}>
											<MapPin class="w-3 h-3 text-emerald-500 shrink-0" aria-hidden="true" /><span class="truncate">{ord.delivery_address}</span>
										</div>
									{:else}
										<span class="text-muted-foreground text-[11px]">—</span>
									{/if}
									{#if ord.delivery_notes}<div class="text-[10px] text-amber-700 truncate italic mt-0.5">"{ord.delivery_notes}"</div>{/if}
								</td>
								<td class="py-3 px-3 min-w-[170px] max-w-[240px]">
									<div class="flex items-center gap-2">
										{#if ord.items[0]?.image_url}
											<img
												src={ord.items[0].image_url}
												alt={ord.items[0].item_name}
												class="w-8 h-8 rounded-lg object-cover border border-border/80 shrink-0 bg-background"
											/>
										{:else}
											<div class="w-8 h-8 rounded-lg bg-muted border border-border/60 flex items-center justify-center text-muted-foreground shrink-0">
												<ShoppingBag class="w-3.5 h-3.5 text-muted-foreground" />
											</div>
										{/if}
										<div class="min-w-0">
											<div class="text-foreground font-medium truncate" title={summary(ord)}>
												{summary(ord) || t('order_items_23')}
											</div>
											<div class="text-[10px] text-muted-foreground mt-0.5">{`${ord.items.length} items`}</div>
										</div>
									</div>
								</td>
								<td class="py-3 px-3 whitespace-nowrap font-mono">
									<div class="font-black text-foreground text-sm">{formatMoney(ord.grand_total)}</div>
									<div class="text-[10px] flex items-center gap-1 mt-0.5">
										<span class="uppercase font-semibold text-muted-foreground">{ord.payment_method}</span><span>•</span>
										<span class="font-bold uppercase {ord.payment_status === 'paid' ? 'text-emerald-600' : 'text-amber-600'}">{ord.payment_status}</span>
									</div>
								</td>
								<td class="py-3 px-3 whitespace-nowrap">
									<StatusBadge status={ord.status} />
									{#if ord.requires_rider && ord.handover_pin && (ord.status === 'PREPARING' || ord.status === 'READY_FOR_PICKUP')}
										<div class="text-[10px] font-mono font-bold text-amber-700 mt-0.5">PIN: {formatNumber(ord.handover_pin)}</div>
									{/if}
								</td>
								<td class="py-3 px-3 whitespace-nowrap">{@render riderCell(ord)}</td>
								<td class="py-3 px-3.5 text-right whitespace-nowrap">
									<div class="flex items-center justify-end gap-1.5">
										<OrderActionButtons order={ord} actions={actions} size="sm" />
										<DropdownMenu.Root>
											<DropdownMenu.Trigger
												class="w-9 h-9 flex items-center justify-center rounded-lg border border-border hover:bg-muted text-muted-foreground cursor-pointer shrink-0"
												aria-label={`More actions for order ${ord.order_number}`}
											>
												<MoreVertical class="w-3.5 h-3.5" />
											</DropdownMenu.Trigger>
											<DropdownMenu.Content align="end" class="w-48">
												<DropdownMenu.Item onSelect={() => printKot(ord)}>
													<Printer class="w-3.5 h-3.5" /> {t('ord_detail_btn_kot')}
												</DropdownMenu.Item>
												<DropdownMenu.Item onSelect={() => printReceipt(ord)}>
													<Receipt class="w-3.5 h-3.5" /> {t('print_receipt')}
												</DropdownMenu.Item>
												<DropdownMenu.Item onSelect={() => window.open(`/orders/${ord.id}/invoice`, '_blank', 'noopener,noreferrer')}>
													<FileText class="w-3.5 h-3.5" /> {t('view_invoice')}
												</DropdownMenu.Item>
											</DropdownMenu.Content>
										</DropdownMenu.Root>
									</div>
								</td>
							</tr>

							{#if isExpanded}
								<tr class="bg-muted/70 border-b border-border">
									<td colspan={7} class="p-4">
										{@render details(ord)}
									</td>
								</tr>
							{/if}
						{/each}
					</tbody>
				</table>
			</div>

			<!-- Responsive card rows (mobile, tablet, and standard laptops so actions never clip) -->
			<div class="2xl:hidden divide-y divide-border">
				{#each filtered as ord (ord.id)}
					{@const isExpanded = expandedOrderId === ord.id}
					<div class="p-3.5 space-y-2">
						<div class="flex items-center justify-between gap-2">
							<div class="flex items-center gap-1.5 flex-wrap">
								<span class="font-mono text-xs font-black text-foreground">#{ord.order_number}</span>
								<StatusBadge status={ord.status} />
								<OrderTypeChip type={ord.order_type} />
							</div>
							<div class="font-mono font-black text-foreground text-sm">{formatMoney(ord.grand_total)}</div>
						</div>
						<div class="text-xs space-y-0.5">
							<p class="truncate font-medium text-foreground flex items-center gap-1.5"><ShoppingBag class="w-3 h-3 text-primary shrink-0" aria-hidden="true" /><span class="truncate">{summary(ord) || t('order_items_23')}</span></p>
							{#if ord.requires_rider && ord.delivery_address}
								<p class="truncate text-[11px] text-muted-foreground flex items-center gap-1.5"><MapPin class="w-3 h-3 text-emerald-500 shrink-0" aria-hidden="true" /><span class="truncate">{ord.delivery_address}</span></p>
							{/if}
							<div class="text-[11px] text-muted-foreground">{@render riderCell(ord)}</div>
						</div>
						<div class="flex items-center justify-between pt-1 gap-2 flex-wrap">
							<div class="flex items-center gap-1.5">
								<button type="button" onclick={() => printKot(ord)} class="w-10 h-10 flex items-center justify-center rounded-lg border border-border text-muted-foreground hover:bg-muted cursor-pointer" aria-label={`Print kitchen ticket ${ord.order_number}`}><Printer class="w-4 h-4" /></button>
								<button type="button" onclick={() => printReceipt(ord)} class="w-10 h-10 flex items-center justify-center rounded-lg border border-border text-muted-foreground hover:bg-muted cursor-pointer" aria-label={`Print receipt ${ord.order_number}`}><Receipt class="w-4 h-4" /></button>
								<a href={`/orders/${ord.id}/invoice`} target="_blank" rel="noopener noreferrer" class="w-10 h-10 flex items-center justify-center rounded-lg border border-border text-muted-foreground hover:bg-muted hover:text-emerald-600 cursor-pointer" aria-label={`View invoice ${ord.order_number}`} title={t('view_invoice')}><FileText class="w-4 h-4" /></a>
								<button type="button" onclick={() => toggleExpand(ord.id)} aria-expanded={isExpanded} class="px-3 min-h-10 text-[11px] font-bold text-muted-foreground hover:text-foreground cursor-pointer">
									{isExpanded ? t('less') : t('details')}
								</button>
							</div>
							<OrderActionButtons order={ord} actions={actions} size="sm" />
						</div>
						{#if isExpanded}
							<div class="pt-3 border-t border-border">{@render details(ord)}</div>
						{/if}
					</div>
				{/each}
			</div>
		</div>
	{/if}
</div>

{#snippet details(ord: MerchantOrder)}
	<div class="rounded-xl bg-background p-4 border border-border/80 space-y-4">
		<div>
			<span class="text-[10px] font-bold text-muted-foreground uppercase tracking-wider block mb-2">{t('ordered_items_notes')}</span>
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
				{#each ord.items as itm (itm.id ?? itm.item_name)}
					<div class="flex items-center justify-between p-2.5 rounded-xl bg-muted/80 border border-border text-xs">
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
									<span class="min-w-5 h-5 px-1 rounded-md bg-primary/10 text-primary font-mono text-xs font-black flex items-center justify-center shrink-0">{formatNumber(itm.quantity)}x</span>
									<span class="font-bold text-foreground truncate">{itm.item_name}</span>
								</div>
								{#if itm.addons && itm.addons.length > 0}
									<div class="text-[11px] text-muted-foreground truncate">+ {itm.addons.map((a) => a.addon_name || a.name).filter(Boolean).join(', ')}</div>
								{/if}
								{#if itm.notes}<div class="text-[11px] text-amber-700 italic truncate">"{itm.notes}"</div>{/if}
							</div>
						</div>
						<span class="font-mono font-bold text-foreground shrink-0">{formatMoney(itm.total_price)}</span>
					</div>
				{/each}
			</div>
		</div>

		<div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-2 border-t border-border">
			<div class="p-3 rounded-xl bg-muted border border-border text-xs space-y-1">
				<div class="flex items-center gap-1.5 text-muted-foreground font-bold mb-1">
					<MapPin class="w-3.5 h-3.5 text-emerald-500" aria-hidden="true" /><span>{t('delivery_address_customer_note')}</span>
				</div>
				<div class="text-foreground font-medium">{ord.requires_rider ? ord.delivery_address || '—' : t('no_delivery_customer_comes_to_the_store')}</div>
				{#if ord.delivery_notes}<div class="text-[11px] text-amber-700 mt-1 italic">{t('customer_note')} {ord.delivery_notes}</div>{/if}
				{#if ord.cancel_reason}<div class="text-[11px] text-rose-700 mt-1">{t('cancel_reason')} {ord.cancel_reason}</div>{/if}
			</div>
			<div class="p-3 rounded-xl bg-muted border border-border text-xs space-y-1.5">
				<div class="flex items-center gap-1.5 text-muted-foreground font-bold"><Banknote class="w-3.5 h-3.5 text-primary" aria-hidden="true" /><span>{t('payment_breakdown')}</span></div>
				<div class="flex justify-between text-muted-foreground"><span>{t('subtotal')}</span><span class="font-mono">{formatMoney(ord.items_total)}</span></div>
				{#if ord.delivery_fee > 0}<div class="flex justify-between text-muted-foreground"><span>{t('delivery_fee_7')}</span><span class="font-mono">{formatMoney(ord.delivery_fee)}</span></div>{/if}
				{#if ord.discount_amount > 0}<div class="flex justify-between text-emerald-600"><span>{t('discount')}</span><span class="font-mono">-{formatMoney(ord.discount_amount)}</span></div>{/if}
				<div class="flex justify-between text-foreground font-bold border-t border-border/70 pt-1"><span>{t('ord_detail_col_total')}</span><span class="font-mono">{formatMoney(ord.grand_total)}</span></div>
				{#if ord.requires_rider && ord.handover_pin}
					<div class="flex justify-between text-amber-800 font-bold pt-1"><span>{t('rider_handover_pin')}</span><span class="font-mono tracking-wider">{formatNumber(ord.handover_pin)}</span></div>
				{/if}
			</div>
		</div>
	</div>
{/snippet}

<OrderDialogs {actions} />
