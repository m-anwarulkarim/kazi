<script module lang="ts">
	export type {
		InspectorActiveJob,
		InspectorCargoItem,
		InspectorRiderData,
		PendingMapJob,
		RiderPlannedWaypoint,
		RiderWorkingZone,
		ZoneOptionItem
	} from './rider-inspector-types';
</script>

<script lang="ts">
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { callStore } from '$lib/stores/call.svelte';
	import { toast } from 'svelte-sonner';
	import RiderMultiZonePicker from './RiderMultiZonePicker.svelte';
	import RiderCargoStopCard from './RiderCargoStopCard.svelte';
	import {
		sanitizeTel,
		type InspectorRiderData,
		type RiderPlannedWaypoint,
		type RiderWorkingZone,
		type ZoneOptionItem
	} from './rider-inspector-types';
	import {
		Bike,
		Car,
		Crosshair,
		ExternalLink,
		Loader2,
		LocateFixed,
		MapPin,
		Package,
		PackagePlus,
		Phone,
		PhoneCall,
		Play,
		Route,
		X
	} from 'lucide-svelte';

	let {
		open = false,
		rider = null,
		allZones = [],
		placingRiderId = null,
		chainingRiderId = null,
		onClose,
		onChainOrder,
		onToggleChainOnMap,
		onPlayRoute,
		onPlaceOnMap,
		onCenterRider,
		onCenterPoint,
		onFocusZone,
		onUpdated,
		onRefresh
	}: {
		open: boolean;
		rider: InspectorRiderData | null;
		allZones: ZoneOptionItem[];
		placingRiderId?: string | null;
		chainingRiderId?: string | null;
		onClose: () => void;
		onChainOrder: (rider: InspectorRiderData) => void;
		onToggleChainOnMap?: (rider: InspectorRiderData) => void;
		onPlayRoute?: (rider: InspectorRiderData) => void;
		onPlaceOnMap: (rider: InspectorRiderData) => void;
		onCenterRider: (rider: InspectorRiderData) => void;
		onCenterPoint?: (lat: number, lng: number) => void;
		onFocusZone?: (zoneId: string) => void;
		onUpdated?: () => void | Promise<void>;
		onRefresh?: () => void | Promise<void>;
	} = $props();

	let reorderingId = $state<string | null>(null);
	let removingWaypointId = $state<string | null>(null);

	const sortedJobs = $derived.by(() =>
		[...(rider?.active_jobs ?? [])].sort((a, b) => (a.route_sequence ?? 0) - (b.route_sequence ?? 0))
	);
	const sortedWaypoints = $derived.by<RiderPlannedWaypoint[]>(() =>
		[...(rider?.planned_waypoints ?? [])]
			.filter((w) => (w.status || 'pending') !== 'completed')
			.sort((a, b) => (a.sequence_order ?? 0) - (b.sequence_order ?? 0))
	);
	const maxCap = $derived(rider?.max_concurrent_orders ?? rider?.max_capacity ?? 3);

	const effectiveWorkingZones = $derived.by<RiderWorkingZone[]>(() => {
		if (!rider) return [];
		if (Array.isArray(rider.working_zones) && rider.working_zones.length > 0) return rider.working_zones;
		if (rider.zone_id) {
			const match = allZones.find((z) => z.id === rider.zone_id);
			return [{ id: rider.zone_id, name: rider.zone_name || match?.name || 'Primary Zone', city: match?.city_name, is_primary: true }];
		}
		return [];
	});

	const riderStatusBadge = $derived.by(() => {
		if (!rider) return { label: 'Offline', cls: 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300' };
		const st = (rider.status || '').toLowerCase();
		if (sortedJobs.length > 0 || st === 'busy') {
			return { label: 'Busy', cls: 'bg-rose-100 text-rose-700 dark:bg-rose-950/70 dark:text-rose-300' };
		}
		if (rider.is_online || st === 'online') {
			return { label: 'Online', cls: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-950/70 dark:text-emerald-300' };
		}
		return { label: 'Offline', cls: 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300' };
	});

	const hasCoords = $derived(
		typeof rider?.lat === 'number' &&
			typeof rider?.lng === 'number' &&
			Number.isFinite(rider.lat) &&
			Number.isFinite(rider.lng) &&
			(rider.lat !== 0 || rider.lng !== 0)
	);

	function handleVoipCall() {
		if (!rider) return;
		callStore.startCall({
			caller_name: auth.user?.full_name || 'KAZI Control Tower',
			caller_phone: auth.user?.phone || '',
			caller_role: 'admin',
			target_type: 'rider',
			target_driver_id: rider.id,
			target_user_id: rider.user_id,
			target_name: rider.name,
			topic: `Dispatch Call — ${rider.name}`
		});
	}

	async function moveStop(index: number, direction: -1 | 1) {
		const targetIndex = index + direction;
		if (targetIndex < 0 || targetIndex >= sortedJobs.length) return;
		const current = sortedJobs[index];
		const neighbor = sortedJobs[targetIndex];
		if (current.kind !== 'order') return;

		reorderingId = current.id;
		const seqA = targetIndex + 1;
		const seqB = index + 1;
		try {
			const calls: Promise<any>[] = [api.put(`/admin/dispatch/orders/${current.id}/sequence`, { route_sequence: seqA })];
			if (neighbor && neighbor.kind === 'order') {
				calls.push(api.put(`/admin/dispatch/orders/${neighbor.id}/sequence`, { route_sequence: seqB }));
			}
			const results = await Promise.all(calls);
			if (results.every((r) => r?.success)) {
				toast.success(`Moved ${current.order_number || current.ref} to Stop #${seqA}`);
				await (onRefresh?.() ?? onUpdated?.());
			} else {
				toast.error('Failed to reorder stop sequence');
			}
		} catch {
			toast.error('Failed to reorder stop sequence');
		} finally {
			reorderingId = null;
		}
	}

	async function removeWaypoint(wp: RiderPlannedWaypoint) {
		if (!rider || removingWaypointId) return;
		removingWaypointId = wp.id;
		try {
			const res = await api.delete(`/admin/fleet/drivers/${rider.id}/waypoints/${wp.id}`);
			if (res.success) {
				toast.success(`Removed Go-To pin "${wp.label}"`);
				await (onRefresh?.() ?? onUpdated?.());
			} else {
				toast.error(res.error || res.message || 'Failed to remove waypoint');
			}
		} catch {
			toast.error('Failed to remove waypoint');
		} finally {
			removingWaypointId = null;
		}
	}
</script>

{#if open && rider}
	{@const safeTel = sanitizeTel(rider.phone)}
	{@const isCar = (rider.vehicle_type || '').toLowerCase().includes('car')}
	{@const isPlacing = placingRiderId === rider.id}
	{@const isChainingOnMap = chainingRiderId === rider.id}

	<aside
		aria-label="Rider Inspector Drawer"
		class="pointer-events-auto fixed top-16 right-4 bottom-4 z-[1300] flex w-[calc(100vw-2rem)] max-w-[390px] flex-col overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-2xl dark:border-slate-800 dark:bg-slate-900"
	>
		<div class="shrink-0 border-b border-slate-200/80 bg-slate-50/70 px-4 py-3 dark:border-slate-800 dark:bg-slate-900/90">
			<div class="flex items-start justify-between gap-2">
				<div class="flex min-w-0 items-center gap-2.5">
					<span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-indigo-100 text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300">
						{#if isCar}<Car class="h-4 w-4" />{:else}<Bike class="h-4 w-4" />{/if}
					</span>
					<div class="min-w-0">
						<div class="flex items-center gap-1.5">
							<h2 class="truncate text-sm font-extrabold text-slate-900 dark:text-white">{rider.name}</h2>
							<span class="shrink-0 rounded-full px-1.5 py-0.5 text-[10px] font-bold {riderStatusBadge.cls}">
								{riderStatusBadge.label}
							</span>
						</div>
						<div class="mt-0.5 flex flex-wrap items-center gap-1.5 text-[10.5px] text-slate-500 dark:text-slate-400">
							<span class="rounded bg-slate-200/80 px-1.5 py-0.2 font-mono font-bold text-slate-800 dark:bg-slate-800 dark:text-slate-200">
								{sortedJobs.length} / {maxCap} active
							</span>
							<span class="truncate">{rider.assigned_label || (hasCoords ? 'Live GPS' : 'Unpinned')}</span>
						</div>
					</div>
				</div>
				<button type="button" onclick={onClose} aria-label="Close rider inspector" class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg text-slate-400 hover:bg-slate-200/70 hover:text-slate-700 dark:hover:bg-slate-800 cursor-pointer">
					<X class="h-4 w-4" />
				</button>
			</div>

			<div class="mt-2.5 flex flex-wrap items-center gap-1.5">
				<button type="button" onclick={handleVoipCall} disabled={callStore.callState !== 'idle'} class="inline-flex h-7 items-center gap-1 rounded-lg bg-emerald-600 px-2.5 text-[11px] font-bold text-white hover:bg-emerald-700 disabled:opacity-50 cursor-pointer">
					<PhoneCall class="h-3 w-3" />VoIP Call
				</button>
				{#if safeTel}
					<a href={`tel:${safeTel}`} class="inline-flex h-7 items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 text-[11px] font-bold text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200">
						<Phone class="h-3 w-3" />Dial
					</a>
				{/if}
				<a href={`/admin/riders/${encodeURIComponent(rider.id)}`} class="ml-auto inline-flex h-7 items-center gap-1 rounded-lg px-2 text-[11px] font-bold text-indigo-600 hover:bg-indigo-50 dark:text-indigo-400 dark:hover:bg-indigo-950/60">
					Profile →<ExternalLink class="h-3 w-3" />
				</a>
			</div>

			<div class="mt-2.5 grid grid-cols-2 gap-1.5 border-t border-slate-200/70 pt-2.5 dark:border-slate-800">
				<button type="button" onclick={() => rider && onChainOrder(rider)} class="inline-flex h-8 items-center justify-center gap-1 rounded-xl bg-indigo-600 px-2 text-[11px] font-bold text-white hover:bg-indigo-700 cursor-pointer">
					<PackagePlus class="h-3.5 w-3.5 shrink-0" />
					<span class="truncate">{sortedJobs.length > 0 ? '+ Chain Order' : '+ Assign Order'}</span>
				</button>
				{#if onToggleChainOnMap}
					<button
						type="button"
						onclick={() => rider && onToggleChainOnMap(rider)}
						class="inline-flex h-8 items-center justify-center gap-1 rounded-xl border px-2 text-[11px] font-bold transition cursor-pointer {isChainingOnMap
							? 'border-purple-600 bg-gradient-to-r from-purple-600 to-emerald-600 text-white shadow-sm'
							: 'border-purple-200 bg-purple-50/70 text-purple-700 hover:border-purple-400 hover:bg-purple-100 dark:border-purple-800 dark:bg-purple-950/50 dark:text-purple-300'}"
					>
						<Route class="h-3.5 w-3.5 shrink-0" />
						<span class="truncate">{isChainingOnMap ? 'Chaining...' : 'Chain on Map'}</span>
					</button>
				{/if}
				<button type="button" onclick={() => rider && onPlaceOnMap(rider)} class="inline-flex h-8 items-center justify-center gap-1 rounded-xl border px-2 text-[11px] font-bold transition cursor-pointer {isPlacing
					? 'border-emerald-600 bg-emerald-600 text-white'
					: 'border-slate-200 bg-white text-slate-700 hover:border-emerald-400 hover:text-emerald-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200'}">
					<Crosshair class="h-3.5 w-3.5 shrink-0" />
					<span class="truncate">{isPlacing ? 'Click Map' : 'Place Pin'}</span>
				</button>
				<button type="button" onclick={() => rider && onCenterRider(rider)} class="inline-flex h-8 items-center justify-center gap-1 rounded-xl border border-slate-200 bg-white px-2 text-[11px] font-bold text-slate-700 hover:border-indigo-400 hover:text-indigo-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 cursor-pointer">
					<LocateFixed class="h-3.5 w-3.5 shrink-0" /><span>Center</span>
				</button>
			</div>
		</div>

		<div class="flex-1 space-y-4 overflow-y-auto p-4">
			<section class="rounded-xl border border-slate-200/80 bg-white p-3 dark:border-slate-800 dark:bg-slate-900/60">
				<RiderMultiZonePicker
					driverId={rider.id}
					workingZones={effectiveWorkingZones}
					{allZones}
					maxConcurrentOrders={maxCap}
					{onFocusZone}
					onUpdated={async () => {
						await onUpdated?.();
					}}
				/>
			</section>

			<section class="space-y-2.5">
				<div class="flex items-center justify-between gap-2">
					<h3 class="text-[11px] font-bold tracking-wide text-slate-500 uppercase dark:text-slate-400">
						Live Cargo &amp; Stop Timeline ({sortedJobs.length + sortedWaypoints.length})
					</h3>
					<div class="flex items-center gap-1.5">
						{#if reorderingId}<Loader2 class="h-3.5 w-3.5 animate-spin text-indigo-500" />{/if}
						{#if onPlayRoute && (sortedJobs.length > 0 || sortedWaypoints.length > 0)}
							<button
								type="button"
								onclick={() => rider && onPlayRoute(rider)}
								class="inline-flex h-6 items-center gap-1 rounded-lg bg-emerald-600 px-2 text-[10.5px] font-bold text-white shadow-xs transition hover:bg-emerald-700 cursor-pointer"
								title="Animate moving bike along real roads through every stop"
							>
								<Play class="h-2.5 w-2.5 fill-current" />
								<span>Play Route</span>
							</button>
						{/if}
					</div>
				</div>

				{#if sortedJobs.length === 0 && sortedWaypoints.length === 0}
					<div class="rounded-xl border border-dashed border-slate-200 bg-slate-50/50 px-4 py-6 text-center dark:border-slate-800 dark:bg-slate-900/40">
						<Package class="mx-auto mb-2 h-6 w-6 text-slate-300 dark:text-slate-600" />
						<p class="text-xs font-semibold text-slate-600 dark:text-slate-300">No active orders or Go-To pins yet</p>
						<p class="mt-0.5 text-[11px] text-slate-400">Assign an active order or drop a Go-To stop anywhere on the map.</p>
						<div class="mt-3 flex flex-wrap items-center justify-center gap-2">
							<button type="button" onclick={() => rider && onChainOrder(rider)} class="inline-flex h-8 items-center gap-1.5 rounded-xl bg-emerald-600 px-3 text-xs font-bold text-white hover:bg-emerald-700 cursor-pointer">
								<PackagePlus class="h-3.5 w-3.5" />+ Assign First Order
							</button>
							{#if onToggleChainOnMap}
								<button type="button" onclick={() => rider && onToggleChainOnMap(rider)} class="inline-flex h-8 items-center gap-1.5 rounded-xl border border-amber-300 bg-amber-50 px-3 text-xs font-bold text-amber-800 hover:bg-amber-100 dark:border-amber-700 dark:bg-amber-950/60 dark:text-amber-300 cursor-pointer">
									<MapPin class="h-3.5 w-3.5" />Drop Go-To Pin on Map
								</button>
							{/if}
						</div>
					</div>
				{:else}
					<div class="space-y-2.5">
						{#each sortedJobs as job, idx (job.id)}
							<RiderCargoStopCard
								{job}
								index={idx}
								totalStops={sortedJobs.length}
								reordering={reorderingId !== null}
								onMove={moveStop}
							/>
						{/each}

						{#each sortedWaypoints as wp, wIdx (wp.id)}
							<div class="flex items-start justify-between gap-2 rounded-xl border border-amber-200/90 bg-amber-50/60 p-2.5 transition hover:border-amber-400 dark:border-amber-800/70 dark:bg-amber-950/30">
								<button
									type="button"
									onclick={() => onCenterPoint?.(wp.lat, wp.lng)}
									class="flex min-w-0 flex-1 items-start gap-2.5 text-left cursor-pointer"
									title="Click to center map on this Go-To pin"
								>
									<span class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-amber-500 text-[10px] font-black text-white shadow-2xs">
										W{wIdx + 1}
									</span>
									<div class="min-w-0">
										<div class="flex flex-wrap items-center gap-1.5">
											<span class="rounded-md bg-indigo-100 px-1.5 py-0.5 text-[9.5px] font-extrabold uppercase text-indigo-700 dark:bg-indigo-950/80 dark:text-indigo-300">
												Go-To Pin
											</span>
											<span class="truncate text-xs font-bold text-slate-900 dark:text-white">{wp.label}</span>
										</div>
										{#if wp.note}
											<p class="mt-0.5 line-clamp-2 text-[11px] text-slate-600 dark:text-slate-300">{wp.note}</p>
										{/if}
										<p class="mt-0.5 font-mono text-[10px] text-slate-400">
											{wp.lat.toFixed(4)}, {wp.lng.toFixed(4)}
										</p>
									</div>
								</button>
								<button
									type="button"
									disabled={removingWaypointId === wp.id}
									onclick={() => removeWaypoint(wp)}
									aria-label="Remove Go-To pin"
									class="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg text-slate-400 hover:bg-rose-100 hover:text-rose-600 disabled:opacity-50 dark:hover:bg-rose-950/60 dark:hover:text-rose-400 cursor-pointer"
								>
									{#if removingWaypointId === wp.id}
										<Loader2 class="h-3 w-3 animate-spin" />
									{:else}
										<X class="h-3.5 w-3.5" />
									{/if}
								</button>
							</div>
						{/each}
					</div>
				{/if}
			</section>
		</div>
	</aside>
{/if}
