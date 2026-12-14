<script lang="ts">
	import {
		Bike,
		Crosshair,
		ExternalLink,
		MapPin,
		PackagePlus,
		Search,
		X
	} from 'lucide-svelte';

	export interface QuickDrawerRider {
		id: string;
		name: string;
		phone?: string;
		vehicle_type?: string;
		is_online?: boolean;
		status?: string;
		zone_id?: string | null;
		zone_name?: string;
		lat?: number | null;
		lng?: number | null;
		assigned_lat?: number | null;
		assigned_lng?: number | null;
		assigned_label?: string;
		active_order_count?: number;
		max_capacity?: number;
		order_id?: string | null;
		order_number?: string;
	}

	let {
		open = false,
		riders = [],
		placingRiderId = null,
		selectedRiderId = null,
		onClose,
		onFocusRider,
		onStartPlaceOnMap,
		onOpenChainOrder
	}: {
		open: boolean;
		riders: QuickDrawerRider[];
		placingRiderId?: string | null;
		selectedRiderId?: string | null;
		onClose: () => void;
		onFocusRider: (rider: QuickDrawerRider) => void;
		onStartPlaceOnMap: (rider: QuickDrawerRider) => void;
		onOpenChainOrder: (rider: QuickDrawerRider) => void;
	} = $props();

	let query = $state('');
	let filterTab = $state<'all' | 'in_zone' | 'out_unpinned' | 'busy'>('all');

	function hasValidCoords(r: QuickDrawerRider): boolean {
		return (
			typeof r.lat === 'number' &&
			typeof r.lng === 'number' &&
			Number.isFinite(r.lat) &&
			Number.isFinite(r.lng) &&
			(r.lat !== 0 || r.lng !== 0)
		);
	}

	function isRiderBusy(r: QuickDrawerRider): boolean {
		return Boolean(r.order_id) || (r.active_order_count ?? 0) > 0 || r.status === 'busy';
	}

	const counts = $derived.by(() => {
		let inZone = 0;
		let outUnpinned = 0;
		let busy = 0;
		for (const r of riders) {
			if (r.zone_id) inZone++;
			else outUnpinned++;
			if (isRiderBusy(r)) busy++;
		}
		return { all: riders.length, inZone, outUnpinned, busy };
	});

	const filteredRiders = $derived.by(() => {
		const q = query.trim().toLowerCase();
		return riders.filter((r) => {
			if (filterTab === 'in_zone' && !r.zone_id) return false;
			if (filterTab === 'out_unpinned' && r.zone_id) return false;
			if (filterTab === 'busy' && !isRiderBusy(r)) return false;
			if (!q) return true;
			return `${r.name} ${r.phone || ''} ${r.zone_name || ''} ${r.vehicle_type || ''} ${r.assigned_label || ''}`
				.toLowerCase()
				.includes(q);
		});
	});
</script>

{#if open}
	<aside
		aria-label="All Fleet Riders"
		class="flex h-full w-full flex-col border-l border-slate-200/90 bg-white dark:border-slate-800 dark:bg-slate-900"
	>
		<!-- Drawer Header -->
		<div class="flex items-center justify-between gap-2 border-b border-slate-100 px-3.5 py-2.5 dark:border-slate-800">
			<div class="flex items-center gap-2 min-w-0">
				<span class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-emerald-100 text-emerald-700 dark:bg-emerald-950/70 dark:text-emerald-400">
					<Bike class="h-4 w-4" />
				</span>
				<div class="min-w-0">
					<h2 class="truncate text-xs font-extrabold uppercase tracking-wide text-slate-900 dark:text-white">
						Fleet Riders ({riders.length})
					</h2>
					<p class="truncate text-[10.5px] text-slate-500 dark:text-slate-400">
						2-click place anywhere · 1-click chain orders
					</p>
				</div>
			</div>
			<button
				type="button"
				onclick={onClose}
				aria-label="Close riders drawer"
				class="flex h-7 w-7 items-center justify-center rounded-lg text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-800 dark:hover:text-slate-200 cursor-pointer"
			>
				<X class="h-4 w-4" />
			</button>
		</div>

		<!-- Search & Quick Filter Pills -->
		<div class="space-y-2 border-b border-slate-100 px-3 py-2.5 dark:border-slate-800">
			<div class="relative">
				<Search class="pointer-events-none absolute top-1/2 left-2.5 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
				<input
					type="text"
					bind:value={query}
					placeholder="Search rider, phone, or zone..."
					class="h-8 w-full rounded-xl border border-slate-200 bg-slate-50 pr-2.5 pl-8 text-xs text-slate-900 placeholder:text-slate-400 focus:border-emerald-500 focus:bg-white focus:outline-none dark:border-slate-700 dark:bg-slate-800 dark:text-white"
				/>
			</div>

			<div class="flex flex-wrap items-center gap-1">
				{#each [
					{ id: 'all', label: `All (${counts.all})` },
					{ id: 'in_zone', label: `In-Zone (${counts.inZone})` },
					{ id: 'out_unpinned', label: `Out / Unpinned (${counts.outUnpinned})` },
					{ id: 'busy', label: `Busy (${counts.busy})` }
				] as tab (tab.id)}
					<button
						type="button"
						onclick={() => (filterTab = tab.id as typeof filterTab)}
						class="rounded-lg px-2 py-1 text-[10.5px] font-bold transition cursor-pointer {filterTab === tab.id
							? 'bg-emerald-600 text-white shadow-2xs'
							: 'bg-slate-100 text-slate-600 hover:bg-slate-200/70 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-slate-700'}"
					>
						{tab.label}
					</button>
				{/each}
			</div>
		</div>

		<!-- Rider Cards -->
		<div class="flex-1 overflow-y-auto p-2.5 space-y-2">
			{#if filteredRiders.length === 0}
				<div class="rounded-xl border border-dashed border-slate-200 px-3 py-8 text-center text-xs text-slate-500 dark:border-slate-800 dark:text-slate-400">
					No riders match this filter.
				</div>
			{:else}
				{#each filteredRiders as r (r.id)}
					{@const busy = isRiderBusy(r)}
					{@const online = Boolean(r.is_online)}
					{@const hasCoords = hasValidCoords(r)}
					{@const activeLoad = r.active_order_count ?? (r.order_id ? 1 : 0)}
					{@const maxCap = r.max_capacity ?? 3}
					{@const isPlacing = placingRiderId === r.id}
					{@const isSelected = selectedRiderId === r.id}

					<div
						class="rounded-xl border p-2.5 transition {isPlacing
							? 'border-emerald-500 bg-emerald-50/70 ring-2 ring-emerald-500/30 dark:bg-emerald-950/40'
							: isSelected
								? 'border-indigo-400 bg-indigo-50/40 dark:border-indigo-500/70 dark:bg-indigo-950/30'
								: 'border-slate-200/85 bg-white hover:border-slate-300 dark:border-slate-800 dark:bg-slate-900/70'}"
					>
						<!-- Top row: click to focus on map if has coords -->
						<div class="flex items-start justify-between gap-2">
							<button
								type="button"
								onclick={() => onFocusRider(r)}
								class="flex min-w-0 flex-1 items-start gap-2 text-left cursor-pointer group"
								title={hasCoords ? 'Click to focus rider on map' : 'No map pin yet — click Place on Map below'}
							>
								<span
									class="mt-1 h-2.5 w-2.5 shrink-0 rounded-full {busy
										? 'bg-rose-500 ring-2 ring-rose-500/30'
										: online
											? 'bg-emerald-500 ring-2 ring-emerald-500/30'
											: 'bg-slate-400'}"
								></span>
								<div class="min-w-0 flex-1">
									<div class="flex items-center gap-1.5">
										<span class="truncate text-xs font-bold text-slate-900 group-hover:text-emerald-600 dark:text-white dark:group-hover:text-emerald-400">
											{r.name}
										</span>
										<span class="shrink-0 rounded-md bg-slate-100 px-1.5 py-0.5 font-mono text-[9.5px] font-bold text-slate-700 dark:bg-slate-800 dark:text-slate-300">
											{activeLoad}/{maxCap}
										</span>
									</div>
									<p class="truncate text-[10.5px] text-slate-500 dark:text-slate-400">
										{r.phone || 'No phone'}{r.vehicle_type ? ` · ${r.vehicle_type}` : ''}
									</p>
								</div>
							</button>

							<a
								href="/admin/riders/{r.id}"
								title="Open rider profile"
								class="flex h-6 w-6 shrink-0 items-center justify-center rounded-md text-slate-400 hover:bg-slate-100 hover:text-[#5B4DFF] dark:hover:bg-slate-800"
							>
								<ExternalLink class="h-3 w-3" />
							</a>
						</div>

						<!-- Zone / Coordinate Status Pill -->
						<div class="mt-1.5 flex flex-wrap items-center gap-1">
							{#if r.zone_name}
								<span class="inline-flex items-center gap-1 rounded-md bg-emerald-50 px-1.5 py-0.5 text-[10px] font-bold text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300">
									<MapPin class="h-2.5 w-2.5" />
									{r.zone_name}
								</span>
							{:else if hasCoords}
								<span class="inline-flex items-center gap-1 rounded-md bg-amber-50 px-1.5 py-0.5 text-[10px] font-bold text-amber-700 dark:bg-amber-950/60 dark:text-amber-300">
									<MapPin class="h-2.5 w-2.5" />
									Out-of-Zone ({r.lat?.toFixed(3)}, {r.lng?.toFixed(3)})
								</span>
							{:else}
								<span class="inline-flex items-center gap-1 rounded-md bg-rose-50 px-1.5 py-0.5 text-[10px] font-bold text-rose-700 dark:bg-rose-950/60 dark:text-rose-300">
									Unpinned — No Coords
								</span>
							{/if}

							{#if r.order_number}
								<span class="rounded-md bg-rose-100/80 px-1.5 py-0.5 text-[10px] font-bold text-rose-700 dark:bg-rose-950/70 dark:text-rose-300">
									#{r.order_number}
								</span>
							{/if}
						</div>

						<!-- 2-Click Place & 1-Click Chain Buttons -->
						<div class="mt-2 grid grid-cols-2 gap-1.5 border-t border-slate-100 pt-2 dark:border-slate-800/80">
							<button
								type="button"
								onclick={() => onStartPlaceOnMap(r)}
								class="inline-flex h-7 items-center justify-center gap-1 rounded-lg border px-2 text-[10.5px] font-bold transition cursor-pointer {isPlacing
									? 'border-emerald-600 bg-emerald-600 text-white'
									: 'border-slate-200 bg-slate-50 text-slate-700 hover:border-emerald-400 hover:bg-emerald-50 hover:text-emerald-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:border-emerald-500'}"
							>
								<Crosshair class="h-3 w-3 shrink-0" />
								<span class="truncate">{isPlacing ? 'Click Map...' : 'Place on Map'}</span>
							</button>

							<button
								type="button"
								onclick={() => onOpenChainOrder(r)}
								class="inline-flex h-7 items-center justify-center gap-1 rounded-lg px-2 text-[10.5px] font-bold text-white transition cursor-pointer {activeLoad > 0
									? 'bg-indigo-600 hover:bg-indigo-700'
									: 'bg-emerald-600 hover:bg-emerald-700'}"
							>
								<PackagePlus class="h-3 w-3 shrink-0" />
								<span class="truncate">{activeLoad > 0 ? '+ Chain Order' : '+ Assign Order'}</span>
							</button>
						</div>
					</div>
				{/each}
			{/if}
		</div>
	</aside>
{/if}
