<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Loader2, AlertTriangle, WifiOff, RefreshCw, Zap } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import type { DispatchItem, StatusFilter, VerticalTab } from './_lib/types';
	import { formatDigits, matchesParcelSearch, matchesOrderSearch, matchesRideSearch, matchesStatusFilter } from './_lib/helpers';
	import { buildMapMarkers } from './_lib/map-markers';
	import { clock } from './_lib/clock.svelte';
	import { OverviewStore } from './_lib/overview.svelte';
	import { BULK_LIMIT, DispatchActions } from './_lib/actions.svelte';	import DispatchHeader from './_components/DispatchHeader.svelte';
	import KpiCards from './_components/KpiCards.svelte';
	import FleetMapPanel from './_components/FleetMapPanel.svelte';
	import ToolbarTabs from './_components/ToolbarTabs.svelte';
	import EmptyState from './_components/EmptyState.svelte';
	import OrdersTable from './_components/OrdersTable.svelte';
	import RidesTable from './_components/RidesTable.svelte';
	import ParcelsTable from './_components/ParcelsTable.svelte';
	import JobCards from './_components/JobCards.svelte';
	import CancelConfirmModal from './_components/CancelConfirmModal.svelte';
	import ArchiveConfirmModal from './_components/ArchiveConfirmModal.svelte';
	import ConfirmDialog from './_components/ConfirmDialog.svelte';
	import BookModal from './_components/BookModal.svelte';
	import DelayPanel from './_components/DelayPanel.svelte';
	import { dispatchAccess, dispatchBase } from './_lib/access.svelte';
	import AreaFilter from './_components/AreaFilter.svelte';
	import { parseAreaValue } from './_lib/area';
	import { dispatchAlerts } from './_lib/alerts.svelte';
	import { findDelays, type Delay } from './_lib/delays';
	import { entityRef } from './_lib/helpers';
	import RiderZoneModal from './_components/RiderZoneModal.svelte';

	let isBn = $derived(i18n.isBangla);

	let showMapPanel = $state(true);
	let fleetStatusFilter = $state<'all' | 'online' | 'busy' | 'offline'>('all');
	let activeTab = $state<VerticalTab>('orders');
	let statusFilter = $state<StatusFilter>('all');
	let searchQuery = $state('');
	let area = $state('');
	let viewMode = $state<'table' | 'cards'>('table');
	let expandedRowId = $state<string | null>(null);
	let isNarrow = $state(false);

	// Explicit rider choice per entity (never pre-selected); pruned to the entities that still exist.
	let selectedDriverMap = $state<Record<string, string>>({});

	let showBookModal = $state(false);
	let bookMode = $state<'ride' | 'parcel'>('ride');

	let showZoneModal = $state(false);
	let zoneModalDriverId = $state('');
	let zoneModalDriverName = $state('');
	function openZoneAccess(driverId: string, driverName: string) {
		zoneModalDriverId = driverId;
		zoneModalDriverName = driverName;
		showZoneModal = true;
	}

	const store = new OverviewStore({
		errorFallback: () => (t('failed_to_load_dispatch_data')),
		onChange: pruneSelections
	});
	const actions = new DispatchActions(() => store.load(false));

	function pruneSelections() {
		const alive = new Map<string, DispatchItem>();
		for (const item of [...store.orders, ...store.rides, ...store.parcels]) alive.set(item.id, item);
		for (const id of Object.keys(selectedDriverMap)) {
			const item = alive.get(id);
			// drop entries for vanished entities, or when the chosen rider is already the assigned one
			if (!item || !selectedDriverMap[id] || selectedDriverMap[id] === item.driver_id) delete selectedDriverMap[id];
		}
		if (expandedRowId && !alive.has(expandedRowId)) expandedRowId = null;
	}

	let effectiveView = $derived(isNarrow ? 'cards' : viewMode);

	let offlineDriverCount = $derived(
		typeof store.stats.offline_drivers === 'number' && store.stats.offline_drivers >= 0
			? store.stats.offline_drivers
			: Math.max(0, store.stats.total_drivers - store.stats.online_drivers - store.stats.busy_drivers)
	);

	let filteredFleetDrivers = $derived.by(() => {
		if (fleetStatusFilter === 'all') return store.drivers;
		return store.drivers.filter((d) => {
			const st = (d.status || '').toLowerCase();
			if (fleetStatusFilter === 'offline') return st !== 'online' && st !== 'busy';
			return st === fleetStatusFilter;
		});
	});

	let mapMarkers = $derived.by<MapMarker[]>(() => buildMapMarkers(store.drivers, store.orders, store.rides, store.parcels));

	let mapCounts = $derived.by(() => {
		let ridersOnMap = 0;
		let pickupsOnMap = 0;
		let dropoffsOnMap = 0;
		for (const m of mapMarkers) {
			if (m.kind === 'rider') ridersOnMap++;
			else if (m.kind === 'restaurant') pickupsOnMap++;
			else if (m.kind === 'customer') dropoffsOnMap++;
		}
		return { ridersOnMap, pickupsOnMap, dropoffsOnMap };
	});

	let query = $derived(searchQuery.trim().toLowerCase());

	/** In the unassigned view the longest-waiting job goes first. */
	function ordered<T extends DispatchItem>(list: T[]): T[] {
		if (statusFilter !== 'unassigned') return list;
		const ts = (i: T) => Date.parse(i.created_at ?? '') || 0;
		return [...list].sort((a, b) => ts(a) - ts(b));
	}

	let filteredOrders = $derived(ordered(store.orders.filter((o) => matchesStatusFilter('order', o, statusFilter) && matchesOrderSearch(o, query))));
	let filteredRides = $derived(ordered(store.rides.filter((r) => matchesStatusFilter('ride', r, statusFilter) && matchesRideSearch(r, query))));
	let filteredParcels = $derived(ordered(store.parcels.filter((p) => matchesStatusFilter('parcel', p, statusFilter) && matchesParcelSearch(p, query))));

	let crossMatches = $derived({
		orders: query ? store.orders.filter((o) => matchesOrderSearch(o, query)).length : store.orders.length,
		rides: query ? store.rides.filter((r) => matchesRideSearch(r, query)).length : store.rides.length,
		parcels: query ? store.parcels.filter((p) => matchesParcelSearch(p, query)).length : store.parcels.length
	});

	let activeTabStatusCounts = $derived.by<Record<StatusFilter, number>>(() => {
		const counts: Record<StatusFilter, number> = { all: 0, unassigned: 0, active: 0, done: 0, cancelled: 0 };
		const kind = activeTab === 'orders' ? 'order' : activeTab === 'rides' ? 'ride' : 'parcel';
		const list: DispatchItem[] = activeTab === 'orders' ? store.orders : activeTab === 'rides' ? store.rides : store.parcels;
		const match = activeTab === 'orders' ? matchesOrderSearch : activeTab === 'rides' ? matchesRideSearch : matchesParcelSearch;
		for (const item of list) {
			// the search helpers are typed per entity; the list is homogeneous so the cast is safe
			if (!(match as (i: DispatchItem, q: string) => boolean)(item, query)) continue;
			counts.all++;
			for (const f of ['unassigned', 'active', 'done', 'cancelled'] as const) {
				if (matchesStatusFilter(kind, item, f)) counts[f]++;
			}
		}
		return counts;
	});

	let truncatedLists = $derived.by(() => {
		const truncated = store.meta.truncated;
		const out: string[] = [];
		if (truncated?.orders) out.push(t('orders_count_badge'));
		if (truncated?.rides) out.push(t('rides_31'));
		if (truncated?.parcels) out.push(t('parcels'));
		return out;
	});

	// ---- search the database (debounced) ----
	$effect(() => {
		const term = searchQuery.trim();
		const handle = setTimeout(() => store.setSearch(term), term ? 400 : 0);
		return () => clearTimeout(handle);
	});

	$effect(() => store.setArea(area));

	// ---- delays: computed from the whole board only, so a search never hides or re-announces them ----
	let delays = $state<Delay[]>([]);
	let alertArea = '';
	$effect(() => {
		if (!store.hasLoadedOnce || store.loadedSearch) return;
		const found = findDelays(store, store.drivers, dispatchAlerts.thresholds, clock.now);
		delays = found;
		if (store.loadedArea !== alertArea) {
			alertArea = store.loadedArea;
			dispatchAlerts.reprime();
		}
		untrack(() =>
			dispatchAlerts.announce(found, (fresh) => ({
				title: isBn ? `ডিসপ্যাচ: ${formatDigits(fresh.length)}টি নতুন দেরি` : `Dispatch: ${fresh.length} new delay(s)`,
				body: fresh
					.slice(0, 3)
					.map((d) => entityRef(d.kind, d.item))
					.join(', ')
			}))
		);
	});

	const openDelayed = (delay: Delay) => void goto(`${dispatchBase()}/${delay.kind}/${delay.item.id}`);

	/** jobs on this tab still waiting for a rider, longest waiting first */
	let waiting = $derived.by(() => {
		const kind = activeTab === 'orders' ? ('order' as const) : activeTab === 'rides' ? ('ride' as const) : ('parcel' as const);
		const list: DispatchItem[] = activeTab === 'orders' ? filteredOrders : activeTab === 'rides' ? filteredRides : filteredParcels;
		const ts = (i: DispatchItem) => Date.parse(i.created_at ?? '') || 0;
		return { kind, items: list.filter((i) => matchesStatusFilter(kind, i, 'unassigned')).sort((a, b) => ts(a) - ts(b)) };
	});

	function openBooking(mode: 'ride' | 'parcel') {
		bookMode = mode;
		showBookModal = true;
	}

	function onBooked(kind: string) {
		activeTab = kind === 'parcel' ? 'parcels' : 'rides';
		statusFilter = 'all';
		void store.load(true);
	}

	// ---- keyboard shortcuts ----
	function handleWindowKeydown(e: KeyboardEvent) {
		if (e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey) return;
		const el = e.target as HTMLElement | null;
		if (el && (el.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(el.tagName))) return;
		// anything inside an open dialog (rider picker, codes, confirm…) owns the keyboard
		if (el?.closest?.('[role="dialog"]')) return;
		if (showBookModal || actions.confirm || actions.cancelRequest || actions.archiveRequest) return;
		switch (e.key) {
			case '/':
				e.preventDefault();
				document.getElementById('dispatch-search')?.focus();
				break;
			case 'r':
			case 'R':
				void store.load(true);
				break;
			case '1':
				activeTab = 'orders';
				break;
			case '2':
				activeTab = 'rides';
				break;
			case '3':
				activeTab = 'parcels';
				break;
			case 'b':
			case 'B':
				if (dispatchAccess.write) openBooking('ride');
				break;
			case 'p':
			case 'P':
				if (dispatchAccess.write) openBooking('parcel');
				break;
		}
	}

	// ---- deep link: ?tab=&q=&status=&area= (read on external URL change, written back when the user changes them) ----
	let lastUrlKey = '';
	const urlKey = (tab: string | null, q: string, status: string | null, where: string) => `${tab ?? 'orders'}|${q.trim()}|${status ?? 'all'}|${where}`;
	const STATUS_VALUES: StatusFilter[] = ['all', 'unassigned', 'active', 'done', 'cancelled'];

	$effect(() => {
		const sp = page.url.searchParams;
		const tab = sp.get('tab');
		const q = sp.get('q') ?? '';
		const status = STATUS_VALUES.find((v) => v === sp.get('status')) ?? null;
		const where = parseAreaValue(sp.get('area'));
		const key = urlKey(tab, q, status, where);
		if (key === lastUrlKey) return; // our own write, or nothing new
		lastUrlKey = key;
		untrack(() => {
			if (tab === 'rides' || tab === 'parcels' || tab === 'orders') activeTab = tab;
			if (q.trim() !== searchQuery.trim()) {
				searchQuery = q.trim();
				if (q.trim()) statusFilter = 'all';
			}
			if (status) statusFilter = status;
			area = where;
		});
	});

	$effect(() => {
		const key = urlKey(activeTab, searchQuery, statusFilter, area);
		const handle = setTimeout(() => {
			if (key === lastUrlKey) return;
			lastUrlKey = key;
			const sp = new URLSearchParams(untrack(() => page.url.search));
			if (activeTab === 'orders') sp.delete('tab');
			else sp.set('tab', activeTab);
			if (searchQuery.trim()) sp.set('q', searchQuery.trim());
			else sp.delete('q');
			if (statusFilter === 'all') sp.delete('status');
			else sp.set('status', statusFilter);
			if (area) sp.set('area', area);
			else sp.delete('area');
			const qs = sp.toString();
			void goto(`${page.url.pathname}${qs ? `?${qs}` : ''}`, { replace: true, reset: false });
		}, 350);
		return () => clearTimeout(handle);
	});

	onMount(() => {
		const mq = window.matchMedia('(min-width: 1024px)');
		const sync = () => (isNarrow = !mq.matches);
		sync();
		mq.addEventListener('change', sync);
		dispatchAlerts.restore();
		store.start();
		const clockTimer = setInterval(() => (clock.now = Date.now()), 30000);
		return () => {
			mq.removeEventListener('change', sync);
			clearInterval(clockTimer);
			store.stop();
		};
	});
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<svelte:head>
	<title>{t('admin_dispatch_control_center_kazi_admin')}</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-6">
	<DispatchHeader
		refreshing={store.refreshing}
		autoRefresh={store.autoRefresh}
		bind:showMapPanel
		failed={store.failed}
		hidden={store.hidden}
		lastUpdated={store.lastUpdated}
		errorMessage={store.errorMessage}
		onbook={openBooking}
		onrefresh={() => store.load(true)}
		onautorefresh={(on) => store.setAutoRefresh(on)}
	/>

	<KpiCards
		bind:showMapPanel
		bind:fleetStatusFilter
		bind:activeTab
		bind:statusFilter
		bind:searchQuery
		stats={store.stats}
		orders={store.orders}
		rides={store.rides}
		parcels={store.parcels}
		{offlineDriverCount}
	/>

	<AreaFilter bind:value={area} />

	{#if showMapPanel}
		<FleetMapPanel bind:fleetStatusFilter {actions} drivers={store.drivers} {filteredFleetDrivers} {mapCounts} {mapMarkers} onopenzoneaccess={openZoneAccess} />
	{/if}

	{#if store.hasLoadedOnce}
		<DelayPanel {delays} onopen={openDelayed} />
	{/if}

	<ToolbarTabs bind:activeTab bind:statusFilter bind:searchQuery bind:viewMode {crossMatches} {activeTabStatusCounts} />

	{#if truncatedLists.length > 0}
		<div class="flex items-start gap-2 p-3 rounded-2xl bg-amber-50 dark:bg-amber-950/40 border border-amber-200 dark:border-amber-800 text-xs text-amber-800 dark:text-amber-200" role="alert">
			<AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" />
			<span>
				{#if store.loadedSearch}
					{isBn ? 'অনেক ফলাফল পাওয়া গেছে, শুধু সর্বশেষগুলো দেখানো হচ্ছে। আরও নির্দিষ্ট করে খুঁজুন।' : 'Many matches: only the newest are shown. Type more to narrow them down.'}
				{:else}
					{isBn
						? `${truncatedLists.join(', ')} তালিকা সীমা ছাড়িয়েছে, শুধু সর্বশেষগুলো দেখানো হচ্ছে। পুরোনো কাজ পেতে সার্চ করুন; দেরির তালিকায়ও পুরোনোগুলো বাদ পড়তে পারে।`
						: `The ${truncatedLists.join(', ')} list exceeds the display limit and only the newest are shown. Search to find older jobs; the delay list can miss them too.`}
				{/if}
			</span>
		</div>
	{/if}

	<!-- Operations lists -->
	{#if store.loading && !store.hasLoadedOnce}
		<div class="py-16 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800" role="status">
			<Loader2 class="w-8 h-8 animate-spin text-[#5B4DFF] mx-auto" />
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-2">{t('loading_dispatch_board')}</p>
		</div>
	{:else if !store.hasLoadedOnce && store.failed}
		<div class="py-14 px-4 text-center bg-white dark:bg-slate-900 rounded-3xl border border-rose-200 dark:border-rose-900 space-y-3" role="alert">
			<WifiOff class="w-8 h-8 text-rose-500 mx-auto" />
			<p class="text-sm font-bold text-slate-800 dark:text-slate-200">{store.errorMessage}</p>
			<Button onclick={() => store.load(true)} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer">
				<RefreshCw class="w-3.5 h-3.5 mr-1.5" />{t('try_again')}
			</Button>
		</div>
	{:else}
		{@const kind = activeTab === 'orders' ? 'order' : activeTab === 'rides' ? 'ride' : 'parcel'}
		{@const shown = activeTab === 'orders' ? filteredOrders : activeTab === 'rides' ? filteredRides : filteredParcels}
		<div class="-mt-2 flex flex-wrap items-center justify-between gap-2">
			<div class="text-[11px] text-slate-500 dark:text-slate-400" aria-live="polite">
				{isBn ? `${formatDigits(shown.length)}টি দেখানো হচ্ছে` : `Showing ${shown.length}`}
				{#if statusFilter === 'unassigned' && shown.length > 1}<span> · {t('longest_waiting_first')}</span>{/if}
			</div>
			{#if waiting.items.length > 1 && dispatchAccess.write}
				<Button size="sm" variant="outline" disabled={actions.bulkRunning} onclick={() => actions.autoAssignMany(waiting.kind, waiting.items)}>
					{#if actions.bulkRunning}<Loader2 class="animate-spin" />{:else}<Zap />{/if}
					{isBn
						? `অটো-অ্যাসাইন (${formatDigits(Math.min(waiting.items.length, BULK_LIMIT))})`
						: `Auto-assign waiting (${Math.min(waiting.items.length, BULK_LIMIT)})`}
				</Button>
			{/if}
		</div>
		{#if shown.length === 0}
			<EmptyState kind={activeTab} bind:activeTab bind:statusFilter bind:searchQuery {crossMatches} />
		{:else if effectiveView === 'cards'}
			<JobCards {kind} items={shown} drivers={store.drivers} {actions} bind:selectedDriverMap />
		{:else if activeTab === 'orders'}
			<OrdersTable bind:expandedRowId drivers={store.drivers} items={filteredOrders} {actions} bind:selectedDriverMap />
		{:else if activeTab === 'rides'}
			<RidesTable bind:expandedRowId drivers={store.drivers} items={filteredRides} {actions} bind:selectedDriverMap />
		{:else}
			<ParcelsTable bind:expandedRowId drivers={store.drivers} items={filteredParcels} {actions} bind:selectedDriverMap />
		{/if}
	{/if}
</div>

<!-- Risky-action confirmations (offline rider, in-progress unassign, unconfirmed order) -->
<ConfirmDialog
	open={actions.confirm !== null}
	title={actions.confirm?.title ?? ''}
	tone={actions.confirm?.tone ?? 'warn'}
	confirmLabel={actions.confirm?.confirmLabel ?? ''}
	onconfirm={() => actions.answerConfirm(true)}
	oncancel={() => actions.answerConfirm(false)}
>
	<p>{actions.confirm?.message}</p>
</ConfirmDialog>

<CancelConfirmModal bind:request={actions.cancelRequest} submitting={actions.cancelSubmitting} onconfirm={() => actions.confirmCancel()} onclose={() => actions.closeCancel()} />
<ArchiveConfirmModal bind:request={actions.archiveRequest} submitting={actions.archiveSubmitting} onconfirm={() => actions.confirmArchive()} onclose={() => actions.closeArchive()} />

<!-- Manual phone booking (self-contained: forms, estimate, submit, success dialog) -->
<BookModal bind:open={showBookModal} bind:mode={bookMode} drivers={store.drivers} onbooked={onBooked} />

<!-- Rider zone assignment + override management (opened from the Rider Fleet Status list) -->
<RiderZoneModal bind:open={showZoneModal} driverId={zoneModalDriverId} driverName={zoneModalDriverName} onclose={() => (showZoneModal = false)} />
