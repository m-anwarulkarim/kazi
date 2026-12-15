<script lang="ts">
	import { i18n, formatNumber, t } from '$lib/i18n/index.svelte.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import type { ZoneStudioStore } from '../_lib/zones-store.svelte';
	import { ZONE_TYPES, type StatusFilter, type ZoneRow } from '../_lib/types';
	import { Search, Store, Bike, MapPin, Plus, Loader2, X, ArrowDownToLine } from 'lucide-svelte';

	let {
		store,
		onSelectMobileClose
	}: {
		store: ZoneStudioStore;
		onSelectMobileClose?: () => void;
	} = $props();

	let isBn = $derived(i18n.locale === 'bn');
	let sidebarTab = $state<'zones' | 'riders'>('zones');
	let addingCity = $state(false);
	let newCityName = $state('');

	let filteredRiders = $derived.by(() => {
		const q = store.searchQuery.trim().toLowerCase();
		return store.liveRiders.filter((r) => {
			if (!q) return true;
			const zoneNames = (r.working_zones ?? []).map((z) => z.name).join(' ');
			return `${r.name} ${r.phone || ''} ${r.zone_name || ''} ${zoneNames} ${r.vehicle_type || ''}`
				.toLowerCase()
				.includes(q);
		});
	});

	async function handleAddCity(e: Event) {
		e.preventDefault();
		if (!newCityName.trim() || store.creatingCity) return;
		const created = await store.createCity(newCityName);
		if (created) {
			newCityName = '';
			addingCity = false;
		}
	}

	function getTypeInfo(type: string) {
		return ZONE_TYPES.find((t) => t.value === type) ?? ZONE_TYPES[0];
	}

	function handlePick(z: ZoneRow) {
		store.selectZone(z, true);
		onSelectMobileClose?.();
	}

	function handleZoneDragOver(e: DragEvent, z: ZoneRow) {
		if (!store.draggingDriver || store.draggingDriver.fromZoneId === z.id) return;
		e.preventDefault();
		if (e.dataTransfer) e.dataTransfer.dropEffect = 'move';
		if (store.dropTargetZoneId !== z.id) {
			store.dropTargetZoneId = z.id;
		}
	}

	function handleZoneDragLeave(e: DragEvent, z: ZoneRow) {
		const related = e.relatedTarget as Node | null;
		if (related && (e.currentTarget as HTMLElement).contains(related)) return;
		if (store.dropTargetZoneId === z.id) {
			store.dropTargetZoneId = null;
		}
	}

	function handleZoneDrop(e: DragEvent, z: ZoneRow) {
		e.preventDefault();
		const dragging = store.draggingDriver;
		if (!dragging || dragging.fromZoneId === z.id) {
			store.endDragDriver();
			return;
		}
		void store.reassignDriverToZone(dragging.driver, z.id, isBn);
	}
</script>

<div class="flex h-full flex-col border-r border-slate-200/80 bg-white dark:border-slate-800 dark:bg-slate-900">
	<!-- Compact Filter Header -->
	<div class="space-y-2 border-b border-slate-100 p-3 dark:border-slate-800">
		<div class="flex items-center justify-between gap-2">
			<div class="grid grid-cols-2 gap-1 rounded-lg bg-slate-100 p-0.5 dark:bg-slate-800/80">
				<button
					type="button"
					onclick={() => (sidebarTab = 'zones')}
					class="rounded-md px-2 py-1 text-[11px] font-bold transition cursor-pointer {sidebarTab === 'zones'
						? 'bg-white text-slate-900 shadow-xs dark:bg-slate-700 dark:text-white'
						: 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'}"
				>
					Zones ({store.filteredZones.length})
				</button>
				<button
					type="button"
					onclick={() => {
						sidebarTab = 'riders';
						store.showLiveRiders = true;
					}}
					class="rounded-md px-2 py-1 text-[11px] font-bold transition cursor-pointer {sidebarTab === 'riders'
						? 'bg-white text-indigo-700 shadow-xs dark:bg-slate-700 dark:text-indigo-300'
						: 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'}"
				>
					Riders ({store.liveRiders.length})
				</button>
			</div>
			<div class="flex items-center gap-1">
				<button
					type="button"
					onclick={() => {
						store.startNewZone('polygon');
						onSelectMobileClose?.();
					}}
					class="inline-flex items-center gap-1 rounded-lg bg-emerald-600 px-2.5 py-1 text-xs font-semibold text-white transition hover:bg-emerald-700"
				>
					<Plus class="h-3.5 w-3.5" />
					{t('new_3')}
				</button>
				{#if onSelectMobileClose}
					<button
						type="button"
						onclick={onSelectMobileClose}
						class="flex h-7 w-7 items-center justify-center rounded-lg text-slate-400 hover:bg-slate-100 lg:hidden dark:hover:bg-slate-800"
						aria-label="Close list"
					>
						<X class="h-4 w-4" />
					</button>
				{/if}
			</div>
		</div>

		<div class="relative">
			<Search class="pointer-events-none absolute top-1/2 left-2.5 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
			<input
				type="text"
				bind:value={store.searchQuery}
				placeholder={sidebarTab === 'riders' ? 'Search riders, phone, zones...' : t('ui_filter_zones')}
				class="w-full rounded-lg border border-slate-200 bg-slate-50 py-1.5 pr-2.5 pl-8 text-xs text-slate-900 placeholder:text-slate-400 focus:border-emerald-500 focus:bg-white focus:outline-none dark:border-slate-700 dark:bg-slate-800/70 dark:text-white dark:focus:bg-slate-900"
			/>
		</div>

		{#if sidebarTab === 'zones'}
		<div class="space-y-1.5">
			<div class="flex items-center gap-1.5">
				<Select.Root
					type="single"
					value={store.cityFilter}
					onValueChange={(v) => store.focusCity(v)}
				>
					<Select.Trigger class="h-8 flex-1 rounded-lg bg-white text-xs dark:border-slate-700 dark:bg-slate-800/70">
						{#if store.cityFilter === 'all'}
							{t('ui_all_cities')}
						{:else}
							{store.cities.find((c) => c.id === store.cityFilter)?.name ?? store.cityFilter}
						{/if}
					</Select.Trigger>
					<Select.Content class="max-h-72 overflow-y-auto">
						<Select.Item value="all" label={t('ui_all_cities')}>
							{t('ui_all_cities')}
						</Select.Item>
						{#each store.cities as c}
							<Select.Item value={c.id} label={c.name}>{c.name}</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
				<button
					type="button"
					onclick={() => (addingCity = !addingCity)}
					title="Add new city"
					class="inline-flex h-8 shrink-0 items-center justify-center gap-1 rounded-lg border border-slate-200 bg-white px-2 text-[11px] font-semibold text-slate-600 transition hover:border-emerald-500 hover:text-emerald-600 dark:border-slate-700 dark:bg-slate-800/70 dark:text-slate-300 dark:hover:border-emerald-500 dark:hover:text-emerald-400"
				>
					<Plus class="h-3.5 w-3.5" />
					<span class="hidden sm:inline">City</span>
				</button>
			</div>

			{#if addingCity}
				<form onsubmit={handleAddCity} class="flex items-center gap-1.5 rounded-lg border border-emerald-200 bg-emerald-50/70 p-1.5 dark:border-emerald-500/30 dark:bg-emerald-950/30">
					<input
						type="text"
						bind:value={newCityName}
						placeholder="City / Borough name..."
						class="h-7 min-w-0 flex-1 rounded-md border border-slate-200 bg-white px-2 text-xs text-slate-900 placeholder:text-slate-400 focus:border-emerald-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
					/>
					<button
						type="submit"
						disabled={store.creatingCity || !newCityName.trim()}
						class="inline-flex h-7 items-center gap-1 rounded-md bg-emerald-600 px-2.5 text-[11px] font-semibold text-white transition hover:bg-emerald-700 disabled:opacity-50"
					>
						{#if store.creatingCity}
							<Loader2 class="h-3 w-3 animate-spin" />
						{:else}
							Add
						{/if}
					</button>
					<button
						type="button"
						onclick={() => {
							addingCity = false;
							newCityName = '';
						}}
						class="flex h-7 w-7 items-center justify-center rounded-md text-slate-400 hover:bg-slate-200/70 hover:text-slate-700 dark:hover:bg-slate-800"
						aria-label="Cancel add city"
					>
						<X class="h-3.5 w-3.5" />
					</button>
				</form>
			{/if}
		</div>

		<div class="grid grid-cols-3 gap-1 rounded-lg bg-slate-100 p-0.5 dark:bg-slate-800/80">
			{#each [
				{ k: 'all', label: 'All' },
				{ k: 'active', label: 'Active' },
				{ k: 'inactive', label: 'Paused' }
			] as st}
				<button
					type="button"
					onclick={() => (store.statusFilter = st.k as StatusFilter)}
					class="rounded-md py-1 text-[11px] font-semibold transition {store.statusFilter === st.k
						? 'bg-white text-slate-900 shadow-xs dark:bg-slate-700 dark:text-white'
						: 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'}"
				>
					{st.label}
				</button>
			{/each}
		</div>
		{/if}
	</div>

	<!-- Scrollable Compact Zone or Rider Cards -->
	<div class="flex-1 space-y-1.5 overflow-y-auto p-2.5">
		{#if sidebarTab === 'riders'}
			{#if filteredRiders.length === 0}
				<div class="rounded-xl border border-dashed border-slate-200 p-6 text-center dark:border-slate-800">
					<Bike class="mx-auto mb-2 h-6 w-6 text-slate-300 dark:text-slate-600" />
					<p class="text-xs font-medium text-slate-500 dark:text-slate-400">No matching riders</p>
				</div>
			{:else}
				{#each filteredRiders as r (r.id)}
					{@const activeCount = store.driverActiveJobs[r.id]?.length ?? r.active_order_count ?? 0}
					{@const maxCap = r.max_concurrent_orders ?? r.max_capacity ?? 3}
					{@const isBusy = activeCount > 0 || r.status === 'busy'}
					{@const isSelected = store.inspectedRiderId === r.id}
					<button
						type="button"
						onclick={() => {
							store.openRiderInspector(r.id, true);
							onSelectMobileClose?.();
						}}
						class="w-full rounded-xl border p-2.5 text-left transition cursor-pointer {isSelected
							? 'border-indigo-500 bg-indigo-50/70 shadow-xs dark:border-indigo-500/80 dark:bg-indigo-950/40'
							: 'border-slate-200/70 bg-white hover:border-slate-300 hover:bg-slate-50/70 dark:border-slate-800 dark:bg-slate-900 dark:hover:border-slate-700'}"
					>
						<div class="flex items-center justify-between gap-2">
							<div class="flex min-w-0 items-center gap-1.5">
								<span class="h-2 w-2 shrink-0 rounded-full {isBusy ? 'bg-rose-500' : r.is_online ? 'bg-emerald-500' : 'bg-slate-400'}"></span>
								<p class="truncate text-xs font-bold text-slate-900 dark:text-white">{r.name}</p>
							</div>
							<span class="shrink-0 rounded-md bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] font-bold text-slate-700 dark:bg-slate-800 dark:text-slate-300">
								{activeCount}/{maxCap}
							</span>
						</div>
						<p class="mt-0.5 truncate text-[10.5px] text-slate-500 dark:text-slate-400">
							{r.zone_name || 'Unassigned'}{#if (r.working_zones?.length ?? 0) > 1} · +{r.working_zones!.length - 1} zones{/if}
						</p>
					</button>
				{/each}
			{/if}
		{:else}
		{#if store.draggingDriver}
			<div class="sticky top-0 z-10 mb-1 flex items-center gap-2 rounded-xl border border-emerald-400 bg-emerald-600 px-2.5 py-2 text-[11px] font-bold text-white shadow-md">
				<ArrowDownToLine class="h-3.5 w-3.5 shrink-0 animate-bounce" />
				<span class="truncate">
					{`Drop "${store.draggingDriver.driver.name}" onto any zone`}
				</span>
			</div>
		{/if}

		{#if store.loading}
			<div class="flex items-center justify-center py-12 text-slate-400">
				<Loader2 class="h-5 w-5 animate-spin" />
			</div>
		{:else if store.filteredZones.length === 0}
			<div class="rounded-xl border border-dashed border-slate-200 p-6 text-center dark:border-slate-800">
				<MapPin class="mx-auto mb-2 h-6 w-6 text-slate-300 dark:text-slate-600" />
				<p class="text-xs font-medium text-slate-500 dark:text-slate-400">
					{t('ui_no_matching_zones')}
				</p>
			</div>
		{:else}
			{#each store.filteredZones as z (z.id)}
				{@const meta = getTypeInfo(z.type)}
				{@const selected = store.selectedZoneId === z.id}
				{@const isValidDrop = Boolean(store.draggingDriver && store.draggingDriver.fromZoneId !== z.id)}
				{@const isDropHover = store.dropTargetZoneId === z.id}
				<div
					role="button"
					tabindex="0"
					onclick={() => handlePick(z)}
					onkeydown={(e) => e.key === 'Enter' && handlePick(z)}
					ondragover={(e) => handleZoneDragOver(e, z)}
					ondragenter={(e) => handleZoneDragOver(e, z)}
					ondragleave={(e) => handleZoneDragLeave(e, z)}
					ondrop={(e) => handleZoneDrop(e, z)}
					class="group cursor-pointer rounded-xl border p-2.5 transition-all {isDropHover
						? 'scale-[1.01] border-emerald-500 bg-emerald-50 shadow-md ring-2 ring-emerald-500/60 dark:border-emerald-400 dark:bg-emerald-950/60'
						: isValidDrop
							? 'border-dashed border-emerald-400/70 bg-emerald-50/20 hover:border-emerald-500 dark:border-emerald-500/40 dark:bg-emerald-950/15'
							: selected
								? 'border-emerald-500 bg-emerald-50/60 shadow-xs dark:border-emerald-500/80 dark:bg-emerald-950/30'
								: 'border-slate-200/70 bg-white hover:border-slate-300 hover:bg-slate-50/70 dark:border-slate-800 dark:bg-slate-900 dark:hover:border-slate-700 dark:hover:bg-slate-800/50'}"
				>
					<div class="flex items-start justify-between gap-2">
						<div class="min-w-0 flex-1">
							<div class="flex items-center gap-1.5">
								<span
									class="h-2 w-2 shrink-0 rounded-full"
									style="background-color: {z.is_active ? meta.color : '#94a3b8'}"
								></span>
								<p class="truncate text-xs font-bold text-slate-900 dark:text-white">{z.name}</p>
							</div>
							<p class="mt-0.5 truncate text-[11px] text-slate-500 dark:text-slate-400">
								{z.city_name} • {meta.en}
							</p>
						</div>
						{#if isDropHover}
							<span class="inline-flex items-center gap-1 rounded-full bg-emerald-600 px-2 py-0.5 text-[10px] font-bold text-white shrink-0">
								<ArrowDownToLine class="h-3 w-3" />
								{'Drop here'}
							</span>
						{:else}
							<div
								role="presentation"
								onclick={(e) => e.stopPropagation()}
								onkeydown={(e) => e.stopPropagation()}
							>
								<Switch
									checked={z.is_active}
									disabled={store.togglingId === z.id}
									onCheckedChange={() => store.toggleZoneActive(z, isBn)}
									class="scale-75"
								/>
							</div>
						{/if}
					</div>

					<div class="mt-2 flex items-center gap-2 text-[11px] text-slate-500 dark:text-slate-400">
						<span class="inline-flex items-center gap-1">
							<Store class="h-3 w-3" />{formatNumber(z.store_count ?? 0)}
						</span>
						<button
							type="button"
							title={'Open Riders tab to drag & reassign'}
							onclick={(e) => {
								e.stopPropagation();
								store.selectZone(z, true);
								store.inspectorTab = 'drivers';
								onSelectMobileClose?.();
							}}
							class="inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 transition-colors cursor-pointer {(z.driver_count ?? 0) > 0
								? 'bg-emerald-50 font-bold text-emerald-700 hover:bg-emerald-100 dark:bg-emerald-950/60 dark:text-emerald-300 dark:hover:bg-emerald-900/60'
								: 'hover:bg-slate-100 dark:hover:bg-slate-800'} {isDropHover ? 'bg-emerald-600! text-white!' : ''}"
						>
							<Bike class="h-3 w-3" />{formatNumber(z.driver_count ?? 0)}{isDropHover ? ' +1' : ''}
						</button>
						<span class="inline-flex items-center gap-1">
							<MapPin class="h-3 w-3" />{formatNumber(z.return_point_count ?? 0)}
						</span>
					</div>
				</div>
			{/each}
		{/if}
		{/if}
	</div>
</div>
