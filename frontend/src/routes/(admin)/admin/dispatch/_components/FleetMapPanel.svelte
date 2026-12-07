<script lang="ts">
	import { dispatchAccess } from '../_lib/access.svelte';
	import LeafletMap from '$lib/components/map/leaflet-map.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Radio, Phone, Star, Navigation, ShieldCheck, Bike, Utensils, MapPin, Loader2, ShieldQuestion } from 'lucide-svelte';
	import { formatDigits, toValidCoord } from '../_lib/helpers';
	import { driverStatusText } from '../_lib/booking';
	const driverStatusLabel = (s?: string) => driverStatusText(s, i18n.isBangla);
	import { driverLocationAgeSec, formatLocationAge, isLocationStale } from '../_lib/map-markers';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import type { DispatchActions } from '../_lib/actions.svelte';

	let isBn = $derived(i18n.isBangla);

	let {
		fleetStatusFilter = $bindable(),
		actions,
		drivers,
		filteredFleetDrivers,
		mapCounts,
		mapMarkers,
		hideOffline = $bindable(),
		onopenzoneaccess
	}: {
		fleetStatusFilter: any;
		actions: DispatchActions;
		drivers: any;
		filteredFleetDrivers: any;
		mapCounts: any;
		mapMarkers: any;
		hideOffline?: boolean;
		onopenzoneaccess?: (driverId: string, driverName: string) => void;
	} = $props();

	let isHideOffline = $derived(hideOffline ?? true);

	// Offline rider markers carry ids prefixed with "driver-off-" (see buildMapMarkers).
	let visibleMarkers = $derived(
		isHideOffline ? (mapMarkers as { id: string }[]).filter((m) => !m.id.startsWith('driver-off-')) : (mapMarkers as { id: string }[])
	);
	let ridersShown = $derived((visibleMarkers as { id: string }[]).filter((m) => m.id.startsWith('driver-')).length);
	let offlineHidden = $derived(
		isHideOffline ? (mapMarkers as { id: string }[]).filter((m) => m.id.startsWith('driver-off-')).length : 0
	);
</script>

<div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
	<!-- Live Dispatch Map -->
	<Card class="lg:col-span-2 rounded-2xl border-slate-200/80 dark:border-slate-800 dark:bg-slate-900 overflow-hidden">
		<CardContent class="p-4 space-y-3">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div class="flex items-center gap-2">
					<Navigation class="w-4 h-4 text-[#5B4DFF]" />
					<h2 class="text-sm font-black text-slate-900 dark:text-white">{t('live_fleet_dispatch_map')}</h2>
				</div>
				<div class="flex items-center gap-2 text-[11px] font-bold flex-wrap">
					<span class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-emerald-50 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300 border border-emerald-200/60 dark:border-emerald-800/60">
						<Bike class="w-3.5 h-3.5 shrink-0" />
						<span>{t('riders')} ({formatDigits(ridersShown)})</span>
					</span>
					<span class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-indigo-50 text-indigo-700 dark:bg-indigo-950/60 dark:text-indigo-300 border border-indigo-200/60 dark:border-indigo-800/60">
						<Utensils class="w-3.5 h-3.5 shrink-0" />
						<span>{t('pickups')} ({formatDigits(mapCounts?.pickupsOnMap ?? 0)})</span>
					</span>
					<span class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-teal-50 text-teal-700 dark:bg-teal-950/60 dark:text-teal-300 border border-teal-200/60 dark:border-teal-800/60">
						<MapPin class="w-3.5 h-3.5 shrink-0" />
						<span>{t('dropoffs')} ({formatDigits(mapCounts?.dropoffsOnMap ?? 0)})</span>
					</span>
				</div>
			</div>

			<div class="flex flex-wrap items-center justify-between gap-2 text-[11px]">
				<label class="inline-flex items-center gap-2 font-bold text-slate-700 dark:text-slate-300 cursor-pointer">
					<input type="checkbox" bind:checked={hideOffline} class="rounded" />
					{t('hide_offline_riders')}
					{#if offlineHidden > 0}
						<span class="font-normal text-slate-500 dark:text-slate-400">({isBn ? `${formatDigits(offlineHidden)} জন লুকানো` : `${offlineHidden} hidden`})</span>
					{/if}
				</label>
				<ul class="flex flex-wrap items-center gap-x-3 gap-y-1 text-slate-600 dark:text-slate-400" aria-label={t('map_legend')}>
					<li class="inline-flex items-center gap-1"><span class="w-2.5 h-2.5 rounded-full bg-emerald-500"></span>{t('online')}</li>
					<li class="inline-flex items-center gap-1"><span class="w-2.5 h-2.5 rounded-full bg-amber-500"></span>{t('admin_call_busy')}</li>
					<li class="inline-flex items-center gap-1"><span class="w-2.5 h-2.5 rounded-full bg-slate-400"></span>{t('offline')}</li>
					<li class="inline-flex items-center gap-1"><span class="w-2.5 h-2.5 rounded-full bg-emerald-500/40 ring-1 ring-emerald-500/60"></span>{t('faded_location_older_than_5_min')}</li>
					<li class="inline-flex items-center gap-1"><span class="w-2.5 h-2.5 rounded-full bg-red-500"></span>{t('awaiting_rider')}</li>
				</ul>
			</div>

			<LeafletMap markers={visibleMarkers as any} height="h-[340px]" zoom={12} fitBounds={true} />
		</CardContent>
	</Card>

	<!-- Rider Fleet Status List -->
	<Card class="lg:col-span-1 rounded-2xl border-slate-200/80 dark:border-slate-800 dark:bg-slate-900">
		<CardContent class="p-4 flex flex-col h-full">
			<div class="flex items-center justify-between gap-2 pb-2.5 border-b border-slate-100 dark:border-slate-800">
				<h2 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-1.5">
					<Radio class="w-4 h-4 text-emerald-500" />
					{t('rider_fleet_status')}
				</h2>
				<span class="text-[11px] font-mono font-bold text-slate-500 dark:text-slate-400">
					{filteredFleetDrivers.length}/{drivers.length}
				</span>
			</div>

			<div class="flex items-center gap-1.5 py-2 flex-wrap" role="group" aria-label={t('status_filter')}>
				{#each [
					{ k: 'all', l: t('ref_tab_all') },
					{ k: 'online', l: t('online') },
					{ k: 'busy', l: t('admin_call_busy') },
					{ k: 'offline', l: t('offline') }
				] as tab (tab.k)}
					<button
						type="button"
						aria-pressed={fleetStatusFilter === tab.k}
						onclick={() => (fleetStatusFilter = tab.k as 'all' | 'online' | 'busy' | 'offline')}
						class="px-2.5 py-1.5 rounded-lg text-[10px] font-bold cursor-pointer transition-colors {fleetStatusFilter === tab.k
							? 'bg-[#5B4DFF] text-white'
							: 'bg-slate-100 text-slate-600 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-slate-700'}"
					>
						{tab.l}
					</button>
				{/each}
			</div>

			<div class="space-y-2 overflow-y-auto max-h-[296px] pr-1">
				{#if filteredFleetDrivers.length === 0}
					<div class="py-10 text-center text-xs text-slate-500 dark:text-slate-400">
						{t('no_riders_found')}
					</div>
				{:else}
					{#each filteredFleetDrivers as d (d.id)}
						{@const st = (d.status || '').toLowerCase()}
						{@const age = driverLocationAgeSec(d)}
						{@const stale = isLocationStale(age)}
						<div class="p-2.5 rounded-xl border border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 space-y-1.5">
							<div class="flex items-start justify-between gap-2">
								<div class="min-w-0">
									<div class="flex items-center gap-1.5">
										<span
											class="w-2.5 h-2.5 rounded-full shrink-0 {st === 'online' ? 'bg-emerald-500' : st === 'busy' ? 'bg-amber-500' : 'bg-slate-400'}"
											aria-hidden="true"
										></span>
										<span class="text-xs font-black text-slate-900 dark:text-white truncate">{d.full_name}</span>
										{#if d.is_verified}
											<ShieldCheck class="w-3.5 h-3.5 text-emerald-500 shrink-0" aria-label={t('verified')} />
										{/if}
									</div>
									<p class="text-[11px] text-slate-500 dark:text-slate-400 truncate mt-0.5">
										{d.vehicle_type}{d.vehicle_number ? ` · ${d.vehicle_number}` : ''} ·
										<Star class="w-3 h-3 inline text-amber-500 -mt-0.5" />
										{Number(d.rating_avg || 5).toFixed(1)}
										<span class="text-[10px] opacity-75">({formatDigits(d.total_deliveries || 0)})</span>
									</p>
								</div>

								{#if d.phone}
									<a
										href="tel:{d.phone}"
										class="shrink-0 inline-flex items-center gap-1 px-2 py-1.5 rounded-lg bg-emerald-50 text-emerald-700 hover:bg-emerald-100 dark:bg-emerald-950/70 dark:text-emerald-300 dark:hover:bg-emerald-900/70 text-[10px] font-bold border border-emerald-200/80 dark:border-emerald-800"
										aria-label={isBn ? `${d.full_name} কে কল করুন` : `Call ${d.full_name}`}
									>
										<Phone class="w-3 h-3" /> {t('call')}
									</a>
								{/if}
							</div>

							<div class="flex items-center gap-1.5 flex-wrap text-[10px] font-bold">
								<span
									class="px-2 py-0.5 rounded-md border {st === 'online'
										? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 dark:border-emerald-800'
										: st === 'busy'
											? 'bg-amber-50 text-amber-800 border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 dark:border-amber-800'
											: 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'}"
								>
									{driverStatusLabel(d.status)}
								</span>
								<span class="px-2 py-0.5 rounded-md bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300">
									{isBn
										? `অর্ডার ${formatDigits(d.active_orders ?? 0)} · রাইড ${formatDigits(d.active_rides ?? 0)} · পার্সেল ${formatDigits(d.active_parcels ?? 0)}`
										: `Orders ${d.active_orders ?? 0} · Rides ${d.active_rides ?? 0} · Parcels ${d.active_parcels ?? 0}`}
								</span>
								<span class="px-2 py-0.5 rounded-md font-semibold border {d.available_capacity === 0 ? 'bg-purple-50 text-purple-700 border-purple-200 dark:bg-purple-950/60 dark:text-purple-300' : (d.active_total ?? 0) === 0 ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300' : 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/60 dark:text-amber-300'}">
									{isBn
										? `ক্যাপাসিটি ${formatDigits(d.active_total ?? 0)}/${formatDigits(d.max_capacity ?? 3)}`
										: `Cap ${d.active_total ?? 0}/${d.max_capacity ?? 3}`}
								</span>
								{#if toValidCoord(d.lat, d.lng)}
									<span
										class="px-2 py-0.5 rounded-md border {stale
											? 'bg-amber-50 text-amber-800 border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 dark:border-amber-800'
											: 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 dark:border-emerald-800'}"
									>
										GPS · {formatLocationAge(age)}
									</span>
								{:else}
									<span class="px-2 py-0.5 rounded-md bg-slate-100 text-slate-500 border border-slate-200 dark:bg-slate-800 dark:text-slate-400 dark:border-slate-700">
										{t('no_location')}
									</span>
								{/if}
								{#if dispatchAccess.admin}
								<button
									type="button"
									onclick={() => onopenzoneaccess?.(d.id, d.full_name)}
									title={isBn ? 'জোন ও অ্যাক্সেস পরিচালনা করুন' : "Manage this rider's zone & access"}
									class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md border bg-violet-50 text-violet-700 border-violet-200 dark:bg-violet-950/60 dark:text-violet-300 dark:border-violet-800 hover:bg-violet-100 dark:hover:bg-violet-900/60 cursor-pointer"
								>
									<ShieldQuestion class="w-3 h-3" />
									{isBn ? 'জোন ও অ্যাক্সেস' : 'Zone & Access'}
								</button>
								{/if}
								{#if d.location_mode === 'working_zone' && dispatchAccess.admin}
									<button
										type="button"
										disabled={actions.busy[d.id] === 'location-mode'}
										onclick={() => actions.forceRiderLocationMode(d.id, 'live_gps', d.full_name)}
										title={t('this_rider_is_matched_by_their_saved_working_zone')}
										class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md border bg-indigo-50 text-indigo-700 border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 dark:border-indigo-800 hover:bg-indigo-100 dark:hover:bg-indigo-900/60 disabled:opacity-60 cursor-pointer"
									>
										{#if actions.busy[d.id] === 'location-mode'}
											<Loader2 class="w-3 h-3 animate-spin" />
										{:else}
											<MapPin class="w-3 h-3" />
										{/if}
										{isBn ? 'Zone' : 'Zone'}
									</button>
								{/if}
							</div>
						</div>
					{/each}
				{/if}
			</div>
		</CardContent>
	</Card>
</div>
