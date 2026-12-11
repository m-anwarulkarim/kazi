<script lang="ts">
	import { dispatchAccess } from '../_lib/access.svelte';
	import LeafletMap from '$lib/components/map/leaflet-map.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Radio, Phone, Star, Navigation, ShieldCheck, Bike, Utensils, MapPin, Loader2, ShieldQuestion, Weight, CornerDownLeft, Clock } from 'lucide-svelte';
	import {
		FLEET_TYPE_META,
		RIDER_STATUS_META,
		formatEtaFreeLabel,
		isRiderReturningHome,
		normalizeFleetType,
		resolveRiderLiveStatus
	} from '$lib/components/map/rider-status';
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
	<Card class="lg:col-span-2 rounded-2xl border-border bg-card overflow-hidden">
		<CardContent class="p-4 space-y-3">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div class="flex items-center gap-2">
					<Navigation class="w-4 h-4 text-primary" />
					<h2 class="text-sm font-black text-foreground">{t('live_fleet_dispatch_map')}</h2>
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
				<label class="inline-flex items-center gap-2 font-bold text-foreground cursor-pointer">
					<input type="checkbox" bind:checked={hideOffline} class="rounded" />
					{t('hide_offline_riders')}
					{#if offlineHidden > 0}
						<span class="font-normal text-muted-foreground">({`${offlineHidden} hidden`})</span>
					{/if}
				</label>
				<ul class="flex flex-wrap items-center gap-x-3 gap-y-1 text-muted-foreground" aria-label={t('map_legend')}>
					<li class="inline-flex items-center gap-1"><span class="w-2.5 h-2.5 rounded-full {RIDER_STATUS_META.free.dotClass}"></span>Free / Online</li>
					<li class="inline-flex items-center gap-1"><span class="w-2.5 h-2.5 rounded-full {RIDER_STATUS_META.engaged.dotClass}"></span>Engaged / Busy</li>
					<li class="inline-flex items-center gap-1"><span class="w-2.5 h-2.5 rounded-full {RIDER_STATUS_META.offline.dotClass}"></span>Offline</li>
					<li class="inline-flex items-center gap-1"><span class="w-2.5 h-2.5 rounded-full bg-indigo-500 ring-2 ring-indigo-300"></span>{t('awaiting_rider')}</li>
				</ul>
			</div>

			<LeafletMap markers={visibleMarkers as any} height="h-[420px]" zoom={12} fitBounds={true} live={true} />
		</CardContent>
	</Card>

	<!-- Rider Fleet Status List -->
	<Card class="lg:col-span-1 rounded-2xl border-border bg-card">
		<CardContent class="p-4 flex flex-col h-full">
			<div class="flex items-center justify-between gap-2 pb-2.5 border-b border-border">
				<h2 class="text-sm font-black text-foreground flex items-center gap-1.5">
					<Radio class="w-4 h-4 text-emerald-500" />
					{t('rider_fleet_status')}
				</h2>
				<span class="text-[11px] font-mono font-bold text-muted-foreground">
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
							? 'bg-primary text-white'
							: 'bg-muted text-muted-foreground hover:bg-accent'}"
					>
						{tab.l}
					</button>
				{/each}
			</div>

			<div class="space-y-2 overflow-y-auto max-h-[296px] pr-1">
				{#if filteredFleetDrivers.length === 0}
					<div class="py-10 text-center text-xs text-muted-foreground">
						{t('no_riders_found')}
					</div>
				{:else}
					{#each filteredFleetDrivers as d (d.id)}
						{@const liveStatus = resolveRiderLiveStatus(d)}
						{@const statusMeta = RIDER_STATUS_META[liveStatus]}
						{@const fleetMeta = FLEET_TYPE_META[normalizeFleetType(d.fleet_type)]}
						{@const returningHome = isRiderReturningHome(d)}
						{@const etaFree = formatEtaFreeLabel(d.eta_free_at)}
						{@const age = driverLocationAgeSec(d)}
						{@const stale = isLocationStale(age)}
						<div class="p-2.5 rounded-xl border border-border bg-muted/40 space-y-1.5">
							<div class="flex items-start justify-between gap-2">
								<div class="min-w-0">
									<div class="flex items-center gap-1.5 flex-wrap">
										<span
											class="w-2.5 h-2.5 rounded-full shrink-0 {statusMeta.dotClass}"
											aria-hidden="true"
										></span>
										{#if dispatchAccess.admin}
											<a
												href="/admin/riders/{d.id}"
												class="text-xs font-black text-foreground hover:text-primary hover:underline truncate transition-colors"
											>
												{d.full_name}
											</a>
										{:else}
											<span class="text-xs font-black text-foreground truncate">{d.full_name}</span>
										{/if}
										{#if d.is_verified}
											<ShieldCheck class="w-3.5 h-3.5 text-emerald-600 shrink-0" aria-label={t('verified')} />
										{/if}
										<span class="px-1.5 py-0.5 rounded-md border text-[9px] font-bold {fleetMeta.badgeClass}">
											{fleetMeta.shortLabel}
										</span>
									</div>
									<p class="text-[11px] text-muted-foreground truncate mt-0.5">
										{d.vehicle_type}{d.vehicle_number ? ` · ${d.vehicle_number}` : ''}
										{#if typeof d.max_weight_kg === 'number' && d.max_weight_kg > 0}
											· <span class="inline-flex items-center gap-0.5 font-semibold"><Weight class="w-2.5 h-2.5 inline" />{d.max_weight_kg}kg</span>
										{/if}
										· <Star class="w-3 h-3 inline text-amber-500 -mt-0.5" />
										{Number(d.rating_avg || 5).toFixed(1)}
										<span class="text-[10px] opacity-75">({formatDigits(d.total_deliveries || 0)})</span>
									</p>
								</div>

								{#if d.phone}
									<a
										href="tel:{d.phone}"
										class="shrink-0 inline-flex items-center gap-1 px-2 py-1.5 rounded-lg bg-emerald-50 text-emerald-700 hover:bg-emerald-100 dark:bg-emerald-950/70 dark:text-emerald-300 dark:hover:bg-emerald-900/70 text-[10px] font-bold border border-emerald-200/80 dark:border-emerald-800"
										aria-label={t('ui_call_2', { p0: d.full_name })}
									>
										<Phone class="w-3 h-3" /> {t('call')}
									</a>
								{/if}
							</div>

							<div class="flex items-center gap-1.5 flex-wrap text-[10px] font-bold">
								<span class="px-2 py-0.5 rounded-md border {statusMeta.badgeClass}">
									{statusMeta.shortLabel}
								</span>
								{#if returningHome}
									<span class="inline-flex items-center gap-0.5 px-2 py-0.5 rounded-md border bg-indigo-50 text-indigo-700 border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 dark:border-indigo-800">
										<CornerDownLeft class="w-2.5 h-2.5" />
										Returning Home
									</span>
								{/if}
								{#if etaFree && liveStatus === 'engaged'}
									<span class="inline-flex items-center gap-0.5 px-2 py-0.5 rounded-md border bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 dark:border-emerald-800">
										<Clock class="w-2.5 h-2.5" />
										{etaFree}
									</span>
								{/if}
								<span class="px-2 py-0.5 rounded-md bg-card border border-border text-foreground">
									{`Orders ${d.active_orders ?? 0} · Rides ${d.active_rides ?? 0} · Parcels ${d.active_parcels ?? 0}`}
								</span>
								<span class="px-2 py-0.5 rounded-md font-semibold border {d.available_capacity === 0 ? 'bg-red-50 text-red-700 border-red-200 dark:bg-red-950/60 dark:text-red-300' : (d.active_total ?? 0) === 0 ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300' : 'bg-red-50 text-red-700 border-red-200 dark:bg-red-950/60 dark:text-red-300'}">
									{`Cap ${d.active_total ?? 0}/${d.max_capacity ?? 3}`}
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
									<span class="px-2 py-0.5 rounded-md bg-muted text-muted-foreground border border-border">
										{t('no_location')}
									</span>
								{/if}
								{#if dispatchAccess.admin}
								<button
									type="button"
									onclick={() => onopenzoneaccess?.(d.id, d.full_name)}
									title={t('ui_manage_this_rider_s_zone_access')}
									class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md border bg-violet-50 text-violet-700 border-violet-200 dark:bg-violet-950/60 dark:text-violet-300 dark:border-violet-800 hover:bg-violet-100 dark:hover:bg-violet-900/60 cursor-pointer"
								>
									<ShieldQuestion class="w-3 h-3" />
									{t('ui_zone_access')}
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
