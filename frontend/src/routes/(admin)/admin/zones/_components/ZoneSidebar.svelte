<script lang="ts">
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import type { ZoneStudioStore } from '../_lib/zones-store.svelte';
	import { ZONE_TYPES, type StatusFilter, type ZoneRow } from '../_lib/types';
	import { Search, Store, Bike, MapPin, Plus, Loader2, X } from 'lucide-svelte';

	let {
		store,
		onSelectMobileClose
	}: {
		store: ZoneStudioStore;
		onSelectMobileClose?: () => void;
	} = $props();

	let isBn = $derived(i18n.locale === 'bn');

	function getTypeInfo(type: string) {
		return ZONE_TYPES.find((t) => t.value === type) ?? ZONE_TYPES[0];
	}

	function handlePick(z: ZoneRow) {
		store.selectZone(z, true);
		onSelectMobileClose?.();
	}
</script>

<div class="flex h-full flex-col border-r border-slate-200/80 bg-white dark:border-slate-800 dark:bg-slate-900">
	<!-- Compact Filter Header -->
	<div class="space-y-2 border-b border-slate-100 p-3 dark:border-slate-800">
		<div class="flex items-center justify-between gap-2">
			<span class="text-xs font-bold tracking-wide text-slate-500 uppercase dark:text-slate-400">
				{isBn ? `জোনসমূহ (${formatNumber(store.filteredZones.length)})` : `Zones (${store.filteredZones.length})`}
			</span>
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
					{isBn ? 'নতুন' : 'New'}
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
				placeholder={isBn ? 'জোন বা শহর খুঁজুন...' : 'Filter zones...'}
				class="w-full rounded-lg border border-slate-200 bg-slate-50 py-1.5 pr-2.5 pl-8 text-xs text-slate-900 placeholder:text-slate-400 focus:border-emerald-500 focus:bg-white focus:outline-none dark:border-slate-700 dark:bg-slate-800/70 dark:text-white dark:focus:bg-slate-900"
			/>
		</div>

		<div class="flex items-center gap-1.5">
			<Select.Root type="single" bind:value={store.cityFilter}>
				<Select.Trigger class="h-8 flex-1 rounded-lg bg-white text-xs dark:border-slate-700 dark:bg-slate-800/70">
					{#if store.cityFilter === 'all'}
						{isBn ? 'সব শহর' : 'All Cities'}
					{:else}
						{store.cities.find((c) => c.id === store.cityFilter)?.name ?? store.cityFilter}
					{/if}
				</Select.Trigger>
				<Select.Content>
					<Select.Item value="all" label={isBn ? 'সব শহর' : 'All Cities'}>
						{isBn ? 'সব শহর' : 'All Cities'}
					</Select.Item>
					{#each store.cities as c}
						<Select.Item value={c.id} label={c.name}>{c.name}</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>
		</div>

		<div class="grid grid-cols-3 gap-1 rounded-lg bg-slate-100 p-0.5 dark:bg-slate-800/80">
			{#each [
				{ k: 'all', en: 'All', bn: 'সব' },
				{ k: 'active', en: 'Active', bn: 'সক্রিয়' },
				{ k: 'inactive', en: 'Paused', bn: 'বন্ধ' }
			] as st}
				<button
					type="button"
					onclick={() => (store.statusFilter = st.k as StatusFilter)}
					class="rounded-md py-1 text-[11px] font-semibold transition {store.statusFilter === st.k
						? 'bg-white text-slate-900 shadow-xs dark:bg-slate-700 dark:text-white'
						: 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'}"
				>
					{isBn ? st.bn : st.en}
				</button>
			{/each}
		</div>
	</div>

	<!-- Scrollable Compact Zone Cards -->
	<div class="flex-1 space-y-1.5 overflow-y-auto p-2.5">
		{#if store.loading}
			<div class="flex items-center justify-center py-12 text-slate-400">
				<Loader2 class="h-5 w-5 animate-spin" />
			</div>
		{:else if store.filteredZones.length === 0}
			<div class="rounded-xl border border-dashed border-slate-200 p-6 text-center dark:border-slate-800">
				<MapPin class="mx-auto mb-2 h-6 w-6 text-slate-300 dark:text-slate-600" />
				<p class="text-xs font-medium text-slate-500 dark:text-slate-400">
					{isBn ? 'কোনো জোন পাওয়া যায়নি' : 'No matching zones'}
				</p>
			</div>
		{:else}
			{#each store.filteredZones as z (z.id)}
				{@const meta = getTypeInfo(z.type)}
				{@const selected = store.selectedZoneId === z.id}
				<div
					role="button"
					tabindex="0"
					onclick={() => handlePick(z)}
					onkeydown={(e) => e.key === 'Enter' && handlePick(z)}
					class="group cursor-pointer rounded-xl border p-2.5 transition-all {selected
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
								{z.city_name} • {isBn ? meta.bn : meta.en}
							</p>
						</div>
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
					</div>

					<div class="mt-2 flex items-center gap-3 text-[11px] text-slate-500 dark:text-slate-400">
						<span class="inline-flex items-center gap-1">
							<Store class="h-3 w-3" />{formatNumber(z.store_count ?? 0)}
						</span>
						<span class="inline-flex items-center gap-1">
							<Bike class="h-3 w-3" />{formatNumber(z.driver_count ?? 0)}
						</span>
						<span class="inline-flex items-center gap-1">
							<MapPin class="h-3 w-3" />{formatNumber(z.return_point_count ?? 0)}
						</span>
					</div>
				</div>
			{/each}
		{/if}
	</div>
</div>
