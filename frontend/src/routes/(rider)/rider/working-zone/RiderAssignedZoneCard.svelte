<script lang="ts">
	import { i18n, formatNumber, t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import {
		Compass,
		Navigation,
		MapPin,
		ShieldAlert,
		Bike,
		ExternalLink,
		Store,
		Route
	} from 'lucide-svelte';

	export interface AssignedZone {
		id: string;
		name: string;
		city_name: string;
		lat: number;
		lng: number;
		avg_radius_km: number;
		boundary_geojson?: string;
	}

	export interface ReturnPoint {
		id: string;
		name: string;
		name_bn?: string;
		lat: number;
		lng: number;
		capacity: number;
		is_assigned: boolean;
	}

	export interface ExcludedArea {
		id: string;
		postcode: string;
		address_label: string;
		reason: string;
	}

	export interface ZoneRoad {
		id: string;
		road_name: string;
		road_name_bn?: string;
		highway_type?: string;
	}

	export interface ZoneStats {
		stores_count: number;
		online_riders_count: number;
		return_points_count: number;
	}

	let {
		loading = false,
		assignedZone = null,
		assignedRP = null,
		zoneReturnPoints = [],
		excludedAreas = [],
		zoneRoads = [],
		zoneStats = null,
		onFocusPoint
	}: {
		loading?: boolean;
		assignedZone?: AssignedZone | null;
		assignedRP?: ReturnPoint | null;
		zoneReturnPoints?: ReturnPoint[];
		excludedAreas?: ExcludedArea[];
		zoneRoads?: ZoneRoad[];
		zoneStats?: ZoneStats | null;
		onFocusPoint?: (lat: number, lng: number) => void;
	} = $props();

	let isBn = $derived(i18n.isBangla);

	function navUrl(lat: number, lng: number) {
		return `https://www.google.com/maps/dir/?api=1&destination=${lat},${lng}&travelmode=driving`;
	}
</script>

{#if !loading && (assignedZone || assignedRP || excludedAreas.length > 0)}
	<div class="rounded-2xl border border-border bg-card shadow-sm overflow-hidden">
		<!-- Header Strip -->
		<div class="p-4 border-b border-border/70 bg-gradient-to-r from-emerald-500/8 via-transparent to-indigo-500/8 flex items-center justify-between gap-3 flex-wrap">
			<div class="flex items-center gap-3 min-w-0">
				<div class="w-10 h-10 rounded-xl bg-emerald-500/15 text-emerald-600 dark:text-[#00EB79] flex items-center justify-center shrink-0">
					<Compass class="w-5 h-5" />
				</div>
				<div class="min-w-0">
					<p class="text-[11px] font-bold uppercase tracking-wider text-emerald-600 dark:text-[#00EB79]">
						{t('ui_your_assigned_delivery_zone')}
					</p>
					<h2 class="text-sm sm:text-base font-extrabold text-foreground truncate">
						{assignedZone ? `${assignedZone.name} · ${assignedZone.city_name}` : t('ui_active_zone')}
					</h2>
				</div>
			</div>

			<div class="flex items-center gap-1.5 flex-wrap">
				{#if assignedZone?.avg_radius_km}
					<Badge variant="outline" class="bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 border-emerald-500/25 text-[11px] font-bold">
						{assignedZone.avg_radius_km} km
					</Badge>
				{/if}
				{#if zoneStats}
					<Badge variant="outline" class="bg-background text-foreground border-border text-[11px] font-semibold gap-1">
						<Store class="w-3 h-3 text-indigo-500" />
						{formatNumber(zoneStats.stores_count)}
					</Badge>
					<Badge variant="outline" class="bg-background text-foreground border-border text-[11px] font-semibold gap-1">
						<Bike class="w-3 h-3 text-emerald-500" />
						{formatNumber(zoneStats.online_riders_count)}
					</Badge>
				{/if}
			</div>
		</div>

		<div class="p-4 space-y-3.5">
			<!-- Assigned Return Point Hero Box -->
			{#if assignedRP}
				<div class="rounded-xl border border-amber-500/35 bg-amber-500/8 p-3.5 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
					<div class="space-y-0.5 min-w-0">
						<div class="flex items-center gap-1.5">
							<Bike class="w-4 h-4 text-amber-500 shrink-0" />
							<span class="text-[11px] font-bold uppercase tracking-wide text-amber-600 dark:text-amber-400">
								{t('ui_assigned_return_point_return_after_deliver')}
							</span>
						</div>
						<p class="text-sm font-extrabold text-foreground truncate">
							{isBn && assignedRP.name_bn ? assignedRP.name_bn : assignedRP.name}
						</p>
						<p class="text-[11px] text-muted-foreground font-mono">
							{assignedRP.lat.toFixed(5)}, {assignedRP.lng.toFixed(5)}
						</p>
					</div>

					<div class="flex items-center gap-2 shrink-0">
						{#if onFocusPoint}
							<Button
								size="sm"
								variant="outline"
								onclick={() => assignedRP && onFocusPoint?.(assignedRP.lat, assignedRP.lng)}
								class="rounded-xl text-xs font-bold h-9 px-3 cursor-pointer"
							>
								<MapPin class="w-3.5 h-3.5 mr-1" />
								{isBn ? 'ম্যাপে দেখুন' : 'Show'}
							</Button>
						{/if}
						<a
							href={navUrl(assignedRP.lat, assignedRP.lng)}
							target="_blank"
							rel="noopener noreferrer"
						>
							<Button
								size="sm"
								class="bg-emerald-600 hover:bg-emerald-700 text-white rounded-xl text-xs font-bold h-9 px-3.5 cursor-pointer flex items-center gap-1.5"
							>
								<Navigation class="w-3.5 h-3.5" />
								<span>{t('ui_navigate_to_return_point')}</span>
								<ExternalLink class="w-3 h-3 opacity-80" />
							</Button>
						</a>
					</div>
				</div>
			{:else if zoneReturnPoints.length > 0}
				<div class="space-y-2">
					<p class="text-xs font-bold text-muted-foreground flex items-center gap-1.5">
						<MapPin class="w-3.5 h-3.5 text-amber-500" />
						{t('ui_return_points_in_your_zone')} ({formatNumber(zoneReturnPoints.length)})
					</p>
					<div class="flex flex-wrap gap-2">
						{#each zoneReturnPoints as rp (rp.id)}
							<a
								href={navUrl(rp.lat, rp.lng)}
								target="_blank"
								rel="noopener noreferrer"
								class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl border border-border bg-muted/40 hover:border-emerald-500/50 text-xs font-semibold text-foreground transition-colors"
							>
								<MapPin class="w-3.5 h-3.5 text-amber-500" />
								<span>{isBn && rp.name_bn ? rp.name_bn : rp.name}</span>
								<ExternalLink class="w-3 h-3 text-muted-foreground" />
							</a>
						{/each}
					</div>
				</div>
			{/if}

			<!-- Indexed Roads / Key Areas inside this Zone -->
			{#if zoneRoads.length > 0}
				<div class="space-y-2">
					<p class="text-xs font-bold text-muted-foreground flex items-center gap-1.5">
						<Route class="w-3.5 h-3.5 text-emerald-500" />
						{isBn ? 'আপনার জোনের প্রধান সড়ক ও এলাকা' : 'Key Roads & Areas in Your Zone'} ({formatNumber(zoneRoads.length)})
					</p>
					<div class="flex flex-wrap gap-1.5">
						{#each zoneRoads.slice(0, 14) as rd (rd.id)}
							<span class="inline-flex items-center px-2.5 py-1 rounded-lg bg-muted/60 border border-border/70 text-[11px] font-medium text-foreground">
								{isBn && rd.road_name_bn ? rd.road_name_bn : rd.road_name}
							</span>
						{/each}
						{#if zoneRoads.length > 14}
							<span class="inline-flex items-center px-2.5 py-1 rounded-lg bg-muted text-[11px] font-bold text-muted-foreground">
								+{formatNumber(zoneRoads.length - 14)}
							</span>
						{/if}
					</div>
				</div>
			{/if}

			<!-- Excluded / Restricted Areas Warning -->
			{#if excludedAreas.length > 0}
				<div class="rounded-xl border border-rose-500/30 bg-rose-500/8 p-3 space-y-1.5">
					<div class="flex items-center gap-1.5 text-xs font-bold text-rose-600 dark:text-rose-400">
						<ShieldAlert class="w-4 h-4 shrink-0" />
						<span>
							{t('ui_restricted_excluded_areas_in_this_zone', { p0: excludedAreas.length })}
						</span>
					</div>
					<div class="flex flex-wrap gap-1.5">
						{#each excludedAreas as ex (ex.id)}
							<span
								class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-rose-500/15 text-rose-600 dark:text-rose-300 text-[11px] font-semibold"
								title={ex.reason || ex.address_label}
							>
								{ex.postcode}{ex.reason ? ` — ${ex.reason}` : ''}
							</span>
						{/each}
					</div>
				</div>
			{/if}
		</div>
	</div>
{/if}
