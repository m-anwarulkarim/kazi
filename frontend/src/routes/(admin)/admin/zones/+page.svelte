<script lang="ts">
	import { onMount } from 'svelte';
	import { i18n, formatNumber, t } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { getMapDefaults } from '$lib/utils/formatters';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { ZoneStudioStore } from './_lib/zones-store.svelte';
	import ZoneSidebar from './_components/ZoneSidebar.svelte';
	import ZoneMapCanvas from './_components/ZoneMapCanvas.svelte';
	import ZoneInspector from './_components/ZoneInspector.svelte';
	import RiderQuickDrawer from '$lib/components/admin/fleet/RiderQuickDrawer.svelte';
	import RiderOrderChainPopover from '$lib/components/admin/fleet/RiderOrderChainPopover.svelte';
	import RiderInspectorDrawer from '$lib/components/admin/fleet/RiderInspectorDrawer.svelte';
	import {
		MapPin,
		Plus,
		RefreshCw,
		PanelLeft,
		AlertTriangle,
		Loader2,
		Bike,
		Radio
	} from 'lucide-svelte';

	const store = new ZoneStudioStore();
	let isBn = $derived(i18n.locale === 'bn');

	let mobileListOpen = $state(false);
	let isFullscreen = $state(false);
	let deleteConfirmOpen = $state(false);

	let activeCount = $derived(store.zones.filter((z) => z.is_active).length);

	function handleKeydown(e: KeyboardEvent) {
		const target = e.target as HTMLElement | null;
		if (target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA')) return;
		if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'z' && !e.shiftKey) {
			if (store.canUndo) {
				e.preventDefault();
				store.undo();
			}
		} else if ((e.ctrlKey || e.metaKey) && (e.key.toLowerCase() === 'y' || (e.key.toLowerCase() === 'z' && e.shiftKey))) {
			if (store.canRedo) {
				e.preventDefault();
				store.redo();
			}
		} else if (e.key === 'Escape') {
			if (store.placingDriver) {
				store.cancelPlaceDriverOnMap();
				return;
			}
			if (store.chainingRiderId) {
				store.cancelChainOnMap();
				return;
			}
			store.activeTool = 'select';
		}
	}

	async function confirmDelete() {
		if (!store.selectedZone) return;
		const ok = await store.deleteZone(store.selectedZone, isBn);
		if (ok) deleteConfirmOpen = false;
	}

	let lastCountryKey = '';

	$effect(() => {
		const key = `${country.current?.id ?? ''}:${country.code ?? ''}`;
		if (!lastCountryKey) {
			lastCountryKey = key;
			return;
		}
		if (key !== lastCountryKey) {
			lastCountryKey = key;
			store.closeInspector();
			store.cityFilter = 'all';
			void store.loadAll();
			void store.loadLiveRiders();
			void store.loadStores();
			const center = getMapDefaults(country.current);
			store.focusTarget = {
				lat: center.lat,
				lng: center.lng,
				zoom: center.zoom,
				ts: Date.now()
			};
		}
	});

	onMount(() => {
		void store.loadAll();
		void store.loadLiveRiders();
		void store.loadStores();
		const poll = setInterval(() => {
			if (store.showLiveRiders) void store.loadLiveRiders();
		}, 10000);
		window.addEventListener('keydown', handleKeydown);
		return () => {
			clearInterval(poll);
			window.removeEventListener('keydown', handleKeydown);
		};
	});
</script>

<div
	class="flex flex-col overflow-hidden rounded-2xl border border-slate-200/80 bg-white shadow-xs dark:border-slate-800 dark:bg-slate-900 {isFullscreen
		? 'fixed inset-0 z-50 rounded-none border-0'
		: 'h-[calc(100vh-7.5rem)] min-h-[560px]'}"
>
	<!-- Slim Studio Top Bar -->
	<div class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-slate-200/80 bg-white px-3.5 py-2.5 dark:border-slate-800 dark:bg-slate-900">
		<div class="flex items-center gap-2.5">
			<button
				type="button"
				onclick={() => (mobileListOpen = !mobileListOpen)}
				class="flex h-8 w-8 items-center justify-center rounded-lg border border-slate-200 text-slate-600 hover:bg-slate-50 lg:hidden dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
				aria-label={t('ui_toggle_zones_list')}
			>
				<PanelLeft class="h-4 w-4" />
			</button>
			<span class="flex h-8 w-8 items-center justify-center rounded-xl bg-emerald-100 text-emerald-600 dark:bg-emerald-950/70 dark:text-emerald-400">
				<MapPin class="h-4 w-4" />
			</span>
			<div>
				<div class="flex items-center gap-1.5">
					<h1 class="text-sm font-bold leading-tight text-slate-900 sm:text-base dark:text-white">
						{t('ui_visual_zone_studio')}
					</h1>
					{#if country.code}
						<span class="rounded-md bg-emerald-50 px-1.5 py-0.5 text-[10px] font-bold uppercase tracking-wide text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-400">
							{country.code}
						</span>
					{/if}
				</div>
				<p class="hidden text-[11px] text-slate-500 sm:block dark:text-slate-400">
					{t('ui_zones_active_draw_reshape_boundaries_visua', { p0: store.zones.length, p1: activeCount })}
				</p>
			</div>
		</div>

		<div class="flex flex-wrap items-center gap-1.5">
			<a
				href="/admin/fleet/live-map"
				class="hidden h-8 items-center gap-1.5 rounded-lg border border-slate-200 bg-slate-50/80 px-2.5 text-xs font-semibold text-slate-700 transition hover:border-indigo-300 hover:bg-indigo-50 hover:text-indigo-700 md:inline-flex dark:border-slate-700 dark:bg-slate-800/80 dark:text-slate-200 dark:hover:border-indigo-700"
				title="Switch to Live Fleet Map & Table"
			>
				<MapPin class="h-3.5 w-3.5 text-[#5B4DFF]" />
				<span>Live Fleet Map</span>
			</a>
			<a
				href="/admin/dispatch"
				class="hidden h-8 items-center gap-1.5 rounded-lg border border-slate-200 bg-slate-50/80 px-2.5 text-xs font-semibold text-slate-700 transition hover:border-indigo-300 hover:bg-indigo-50 hover:text-indigo-700 md:inline-flex dark:border-slate-700 dark:bg-slate-800/80 dark:text-slate-200 dark:hover:border-indigo-700"
				title="Open Dispatch Control Center"
			>
				<Radio class="h-3.5 w-3.5 text-emerald-600" />
				<span>Dispatch Center</span>
			</a>
			<Button
				variant={store.ridersDrawerOpen ? 'default' : 'outline'}
				size="sm"
				class="h-8 px-2.5 text-xs font-bold {store.ridersDrawerOpen
					? 'bg-indigo-600 text-white hover:bg-indigo-700'
					: 'border-indigo-200 text-indigo-700 hover:bg-indigo-50 dark:border-indigo-800 dark:text-indigo-300 dark:hover:bg-indigo-950/50'}"
				onclick={() => {
					store.ridersDrawerOpen = !store.ridersDrawerOpen;
					if (store.ridersDrawerOpen) {
						store.inspectorOpen = false;
						store.showLiveRiders = true;
						void store.loadLiveRiders();
					}
				}}
			>
				<Bike class="mr-1.5 h-3.5 w-3.5" />
				<span>Riders ({formatNumber(store.liveRiders.length)})</span>
			</Button>
			<Button
				variant="outline"
				size="sm"
				class="h-8 px-2.5 text-xs"
				onclick={() => {
					void store.loadAll();
					void store.loadLiveRiders();
					void store.loadStores();
				}}
				disabled={store.loading}
			>
				<RefreshCw class="h-3.5 w-3.5 sm:mr-1.5 {store.loading ? 'animate-spin' : ''}" />
				<span class="hidden sm:inline">{t('refresh')}</span>
			</Button>
			<Button
				size="sm"
				class="h-8 bg-emerald-600 px-3 text-xs text-white hover:bg-emerald-700"
				onclick={() => store.startNewZone('polygon')}
			>
				<Plus class="mr-1 h-3.5 w-3.5" />
				{t('ui_draw_new_zone')}
			</Button>
		</div>
	</div>

	<!-- Responsive 3-Pane Studio Workspace -->
	<div class="relative flex min-h-0 flex-1 overflow-hidden">
		<!-- Left Sidebar (Desktop docked, Mobile slide-over) -->
		<aside class="hidden w-[272px] shrink-0 lg:block xl:w-[290px]">
			<ZoneSidebar {store} />
		</aside>

		{#if mobileListOpen}
			<div class="fixed inset-0 z-40 flex lg:hidden">
				<div class="w-[285px] max-w-[82vw] shadow-2xl">
					<ZoneSidebar {store} onSelectMobileClose={() => (mobileListOpen = false)} />
				</div>
				<button
					type="button"
					aria-label="Close overlay"
					class="flex-1 bg-slate-950/40 backdrop-blur-[1px]"
					onclick={() => (mobileListOpen = false)}
				></button>
			</div>
		{/if}

		<!-- Center: Full-Canvas Google-Maps-Like Map -->
		<main class="relative min-w-0 flex-1">
			<ZoneMapCanvas
				{store}
				{isFullscreen}
				onToggleFullscreen={() => (isFullscreen = !isFullscreen)}
			/>
		</main>

		<!-- Right Contextual Inspector or 1-Click All Riders Quick Drawer -->
		{#if store.ridersDrawerOpen}
			<div class="hidden w-[330px] shrink-0 xl:block">
				<RiderQuickDrawer
					open={true}
					riders={store.liveRiders}
					placingRiderId={store.placingDriver?.id ?? null}
					selectedRiderId={store.selectedRiderId}
					onClose={() => (store.ridersDrawerOpen = false)}
					onFocusRider={(r) => {
						store.focusRiderOnMap(r);
						store.openRiderInspector(r.id, false);
					}}
					onStartPlaceOnMap={(r) =>
						store.startPlaceDriverOnMap({ id: r.id, name: r.name, zone_name: r.zone_name })}
					onOpenChainOrder={(r) => store.openChainOrderForRider(r.id)}
				/>
			</div>

			<div class="fixed inset-y-0 right-0 z-40 flex w-full max-w-[350px] shadow-2xl xl:hidden">
				<div class="h-full w-full">
					<RiderQuickDrawer
						open={true}
						riders={store.liveRiders}
						placingRiderId={store.placingDriver?.id ?? null}
						selectedRiderId={store.selectedRiderId}
						onClose={() => (store.ridersDrawerOpen = false)}
						onFocusRider={(r) => {
							store.focusRiderOnMap(r);
							store.openRiderInspector(r.id, false);
							store.ridersDrawerOpen = false;
						}}
						onStartPlaceOnMap={(r) => {
							store.startPlaceDriverOnMap({ id: r.id, name: r.name, zone_name: r.zone_name });
							store.ridersDrawerOpen = false;
						}}
						onOpenChainOrder={(r) => store.openChainOrderForRider(r.id)}
					/>
				</div>
			</div>
		{:else if store.inspectorOpen}
			<aside class="hidden w-[330px] shrink-0 xl:block">
				<ZoneInspector {store} onRequestDelete={() => (deleteConfirmOpen = true)} />
			</aside>

			<div class="fixed inset-y-0 right-0 z-40 flex w-full max-w-[350px] shadow-2xl xl:hidden">
				<div class="h-full w-full">
					<ZoneInspector {store} onRequestDelete={() => (deleteConfirmOpen = true)} />
				</div>
			</div>
		{/if}
	</div>
</div>

<RiderInspectorDrawer
	open={store.inspectedRider !== null}
	rider={store.inspectedRider}
	allZones={store.zones.map((z) => ({ id: z.id, name: z.name, city_name: z.city_name }))}
	placingRiderId={store.placingDriver?.id ?? null}
	chainingRiderId={store.chainingRiderId}
	onClose={() => store.closeRiderInspector()}
	onChainOrder={(r) => store.openChainOrderForRider(r.id)}
	onToggleChainOnMap={(r) => store.toggleChainOnMap(r.id)}
	onPlayRoute={(r) => store.triggerPlayRoute(r.id)}
	onPlaceOnMap={(r) => store.startPlaceDriverOnMap({ id: r.id, name: r.name, zone_name: r.zone_name })}
	onCenterRider={(r) => store.focusRiderOnMap(r)}
	onCenterPoint={(lat, lng) => {
		store.focusTarget = { lat, lng, zoom: 16, ts: Date.now() };
	}}
	onFocusZone={(zoneId) => store.focusZoneById(zoneId)}
	onRefresh={async () => {
		await Promise.allSettled([store.loadLiveRiders(), store.loadAll(true)]);
	}}
	onUpdated={async () => {
		await Promise.allSettled([store.loadLiveRiders(), store.loadAll(true)]);
	}}
/>

<RiderOrderChainPopover
	open={store.chainOrderRider !== null}
	rider={store.chainOrderRider}
	onClose={() => (store.chainOrderRider = null)}
	onAssigned={async (riderId) => {
		store.showLiveRiders = true;
		store.showActiveRoutes = true;
		store.selectedRiderId = riderId;
		await store.loadLiveRiders();
		store.triggerPlayRoute(riderId);
		if (store.chainOrderRider?.id === riderId) {
			store.openChainOrderForRider(riderId);
		}
	}}
/>

<!-- Delete Zone Confirmation Dialog -->
<Dialog.Root bind:open={deleteConfirmOpen}>
	<Dialog.Content class="max-w-sm">
		<Dialog.Header>
			<Dialog.Title class="flex items-center gap-2 text-rose-600 dark:text-rose-400">
				<AlertTriangle class="h-5 w-5" />
				{t('ui_delete_zone')}
			</Dialog.Title>
		</Dialog.Header>
		<p class="text-sm text-slate-600 dark:text-slate-300">
			{#if isBn}
				Are you sure you want to permanently delete <strong>{store.selectedZone?.name}</strong>?
			{:else}
				Are you sure you want to permanently delete <strong>{store.selectedZone?.name}</strong>?
			{/if}
		</p>
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (deleteConfirmOpen = false)}>
				{t('p4_cancel')}
			</Button>
			<Button variant="destructive" disabled={store.deleting} onclick={confirmDelete}>
				{#if store.deleting}
					<Loader2 class="mr-1.5 h-4 w-4 animate-spin" />
				{/if}
				{store.deleting ? (t('ui_deleting')) : t('admin_delete')}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
