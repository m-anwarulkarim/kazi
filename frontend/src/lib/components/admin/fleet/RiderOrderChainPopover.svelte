<script lang="ts">
	import { api } from '$lib/api';
	import { formatMinorPrice } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import {
		Bike,
		Loader2,
		MapPin,
		PackagePlus,
		RefreshCw,
		Route,
		Search,
		Store,
		X
	} from 'lucide-svelte';

	export interface ChainableRiderTarget {
		id: string;
		name: string;
		status?: string;
		is_online?: boolean;
		lat?: number | null;
		lng?: number | null;
		zone_name?: string;
		activeCount?: number;
		maxCapacity?: number;
	}

	export interface UnassignedOrderCandidate {
		id: string;
		kind?: 'order' | 'ride';
		order_number: string;
		status: string;
		merchant_name: string;
		customer_name: string;
		delivery_address: string;
		pickup_lat?: number | null;
		pickup_lng?: number | null;
		dropoff_lat?: number | null;
		dropoff_lng?: number | null;
		total_amount: number;
		currency: string;
		created_at: string;
	}

	let {
		open = false,
		rider = null,
		onClose,
		onAssigned
	}: {
		open: boolean;
		rider: ChainableRiderTarget | null;
		onClose: () => void;
		onAssigned?: (riderId: string, orderId: string, chained: boolean) => void | Promise<void>;
	} = $props();

	let loading = $state(false);
	let orders = $state<UnassignedOrderCandidate[]>([]);
	let searchQuery = $state('');
	let assigningOrderId = $state<string | null>(null);
	let lastLoadedForId = '';

	function haversineKm(lat1: number, lng1: number, lat2: number, lng2: number): number {
		const R = 6371;
		const dLat = ((lat2 - lat1) * Math.PI) / 180;
		const dLng = ((lng2 - lng1) * Math.PI) / 180;
		const a =
			Math.sin(dLat / 2) * Math.sin(dLat / 2) +
			Math.cos((lat1 * Math.PI) / 180) *
				Math.cos((lat2 * Math.PI) / 180) *
				Math.sin(dLng / 2) *
				Math.sin(dLng / 2);
		return R * 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
	}

	async function fetchUnassignedOrders() {
		loading = true;
		try {
			const res = await api.get<UnassignedOrderCandidate[]>('/admin/fleet/unassigned-orders');
			if (res.success && Array.isArray(res.data)) {
				orders = res.data;
			} else {
				orders = [];
			}
		} catch {
			toast.error('Failed to load unassigned orders');
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		if (open && rider?.id) {
			if (lastLoadedForId !== rider.id) {
				lastLoadedForId = rider.id;
				searchQuery = '';
			}
			void fetchUnassignedOrders();
		} else if (!open) {
			lastLoadedForId = '';
		}
	});

	const sortedOrders = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		const rLat =
			typeof rider?.lat === 'number' && Number.isFinite(rider.lat) && rider.lat !== 0
				? rider.lat
				: null;
		const rLng =
			typeof rider?.lng === 'number' && Number.isFinite(rider.lng) && rider.lng !== 0
				? rider.lng
				: null;

		return orders
			.filter((o) => {
				if (!q) return true;
				return `${o.order_number} ${o.merchant_name} ${o.customer_name} ${o.delivery_address}`
					.toLowerCase()
					.includes(q);
			})
			.map((o) => {
				const pLat =
					typeof o.pickup_lat === 'number' && Number.isFinite(o.pickup_lat) && o.pickup_lat !== 0
						? o.pickup_lat
						: typeof o.dropoff_lat === 'number' && Number.isFinite(o.dropoff_lat) && o.dropoff_lat !== 0
							? o.dropoff_lat
							: null;
				const pLng =
					typeof o.pickup_lng === 'number' && Number.isFinite(o.pickup_lng) && o.pickup_lng !== 0
						? o.pickup_lng
						: typeof o.dropoff_lng === 'number' && Number.isFinite(o.dropoff_lng) && o.dropoff_lng !== 0
							? o.dropoff_lng
							: null;
				const distKm =
					rLat !== null && rLng !== null && pLat !== null && pLng !== null
						? haversineKm(rLat, rLng, pLat, pLng)
						: null;
				return { order: o, distKm };
			})
			.sort((a, b) => (a.distKm ?? 99999) - (b.distKm ?? 99999));
	});

	async function handleAssign(order: UnassignedOrderCandidate) {
		if (!rider) return;
		assigningOrderId = order.id;
		try {
			const res = await api.post<{ chained?: boolean; route_sequence?: number }>(
				'/admin/dispatch/assign',
				{
					entity_type: order.kind === 'ride' ? 'ride' : 'order',
					entity_id: order.id,
					driver_id: rider.id,
					force_offline: true
				}
			);
			if (res.success) {
				const activeNow = rider.activeCount ?? 0;
				const wasChained = Boolean(res.data?.chained) || activeNow > 0;
				const seq = res.data?.route_sequence || activeNow + 1;
				toast.success(
					wasChained
						? `Chained ${order.order_number} onto ${rider.name}'s route (Stop #${seq})`
						: `Assigned ${order.order_number} to ${rider.name}`
				);
				orders = orders.filter((o) => o.id !== order.id);
				await onAssigned?.(rider.id, order.id, wasChained);
				if (orders.length === 0) {
					onClose();
				}
			} else {
				toast.error(res.error || res.message || 'Failed to assign order');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to assign order');
		} finally {
			assigningOrderId = null;
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (open && e.key === 'Escape') {
			e.stopPropagation();
			onClose();
		}
	}
</script>

<svelte:window onkeydown={handleKeydown} />

{#if open && rider}
	{@const activeCount = rider.activeCount ?? 0}
	{@const maxCap = rider.maxCapacity ?? 3}
	{@const isChaining = activeCount > 0}
	<div
		class="fixed inset-0 z-[1200] flex items-center justify-center bg-slate-950/55 p-3 backdrop-blur-[2px]"
		role="dialog"
		aria-modal="true"
		aria-labelledby="chain-order-modal-title"
	>
		<button
			type="button"
			aria-label="Close order assignment dialog"
			class="fixed inset-0 cursor-default"
			onclick={onClose}
		></button>

		<div class="relative z-10 flex max-h-[85vh] w-full max-w-lg flex-col overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-2xl dark:border-slate-800 dark:bg-slate-900">
			<!-- Header -->
			<div class="flex items-start justify-between gap-3 border-b border-slate-100 bg-slate-50/80 px-4 py-3.5 dark:border-slate-800 dark:bg-slate-900/90">
				<div class="flex items-center gap-2.5 min-w-0">
					<span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl {isChaining ? 'bg-indigo-600 text-white' : 'bg-emerald-600 text-white'} shadow-xs">
						{#if isChaining}
							<Route class="h-4 w-4" />
						{:else}
							<PackagePlus class="h-4 w-4" />
						{/if}
					</span>
					<div class="min-w-0">
						<h3 id="chain-order-modal-title" class="truncate text-sm font-bold text-slate-900 dark:text-white">
							{isChaining ? `Chain Stop onto ${rider.name}` : `Assign Order to ${rider.name}`}
						</h3>
						<div class="mt-0.5 flex flex-wrap items-center gap-1.5 text-[11px] text-slate-500 dark:text-slate-400">
							<span class="inline-flex items-center gap-1 font-semibold {isChaining ? 'text-indigo-600 dark:text-indigo-400' : 'text-emerald-600 dark:text-emerald-400'}">
								<Bike class="h-3 w-3" />
								{activeCount}/{maxCap} active stops
							</span>
							{#if rider.zone_name}
								<span>· Zone: {rider.zone_name}</span>
							{:else}
								<span class="text-amber-600 dark:text-amber-400">· Out-of-Zone / Anywhere</span>
							{/if}
						</div>
					</div>
				</div>

				<div class="flex items-center gap-1">
					<button
						type="button"
						onclick={() => fetchUnassignedOrders()}
						disabled={loading}
						title="Refresh pending orders"
						class="flex h-8 w-8 items-center justify-center rounded-lg border border-slate-200 bg-white text-slate-600 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300 dark:hover:bg-slate-700 cursor-pointer"
					>
						<RefreshCw class="h-3.5 w-3.5 {loading ? 'animate-spin' : ''}" />
					</button>
					<button
						type="button"
						onclick={onClose}
						aria-label="Close"
						class="flex h-8 w-8 items-center justify-center rounded-lg text-slate-500 hover:bg-slate-200/70 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-white cursor-pointer"
					>
						<X class="h-4 w-4" />
					</button>
				</div>
			</div>

			<!-- Search Input -->
			<div class="border-b border-slate-100 px-4 py-2.5 dark:border-slate-800">
				<div class="relative">
					<Search class="pointer-events-none absolute top-1/2 left-3 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
					<input
						type="text"
						bind:value={searchQuery}
						placeholder="Search order #, store, customer, or address..."
						class="h-9 w-full rounded-xl border border-slate-200 bg-slate-50 pr-3 pl-8 text-xs text-slate-900 placeholder:text-slate-400 focus:border-indigo-500 focus:bg-white focus:outline-none dark:border-slate-700 dark:bg-slate-800/80 dark:text-white dark:focus:border-indigo-400"
					/>
				</div>
			</div>

			<!-- Orders List -->
			<div class="min-h-[180px] flex-1 overflow-y-auto p-3 space-y-2">
				{#if loading}
					<div class="flex flex-col items-center justify-center py-10 text-xs text-slate-500 dark:text-slate-400">
						<Loader2 class="mb-2 h-5 w-5 animate-spin text-indigo-600" />
						<span>Finding unassigned orders near {rider.name}...</span>
					</div>
				{:else if sortedOrders.length === 0}
					<div class="flex flex-col items-center justify-center rounded-xl border border-dashed border-slate-200 py-10 px-4 text-center dark:border-slate-800">
						<PackagePlus class="mb-2 h-6 w-6 text-slate-400" />
						<p class="text-xs font-bold text-slate-700 dark:text-slate-200">
							{orders.length === 0 ? 'No unassigned delivery orders right now' : 'No matching orders found'}
						</p>
						<p class="mt-0.5 text-[11px] text-slate-500 dark:text-slate-400">
							{orders.length === 0
								? 'All active delivery orders already have a rider assigned.'
								: 'Try clearing the search filter above.'}
						</p>
					</div>
				{:else}
					{#each sortedOrders as { order, distKm } (order.id)}
						{@const busyThis = assigningOrderId === order.id}
						<div class="flex items-center justify-between gap-3 rounded-xl border border-slate-200/90 bg-white p-3 transition hover:border-indigo-400/80 hover:shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:hover:border-indigo-500/50">
							<div class="min-w-0 flex-1">
								<div class="flex flex-wrap items-center gap-1.5">
									<span class="font-mono text-xs font-extrabold text-slate-900 dark:text-white">
										#{order.order_number}
									</span>
									<span class="rounded-md bg-amber-100 px-1.5 py-0.5 text-[10px] font-bold uppercase text-amber-800 dark:bg-amber-950/70 dark:text-amber-300">
										{order.status.replace(/_/g, ' ')}
									</span>
									<span class="text-xs font-bold text-emerald-700 dark:text-emerald-400">
										{formatMinorPrice(order.total_amount, order.currency)}
									</span>
									{#if distKm !== null}
										<span class="rounded-full bg-indigo-50 px-2 py-0.5 text-[10px] font-bold text-indigo-700 dark:bg-indigo-950/70 dark:text-indigo-300">
											~{distKm < 10 ? distKm.toFixed(1) : Math.round(distKm)} km away
										</span>
									{/if}
								</div>

								<div class="mt-1 flex items-center gap-1.5 truncate text-[11px] font-semibold text-slate-700 dark:text-slate-300">
									<Store class="h-3 w-3 shrink-0 text-indigo-500" />
									<span class="truncate">{order.merchant_name}</span>
								</div>

								<div class="mt-0.5 flex items-center gap-1.5 truncate text-[11px] text-slate-500 dark:text-slate-400">
									<MapPin class="h-3 w-3 shrink-0 text-rose-500" />
									<span class="truncate">{order.delivery_address || order.customer_name}</span>
								</div>
							</div>

							<button
								type="button"
								disabled={assigningOrderId !== null}
								onclick={() => handleAssign(order)}
								class="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-xl px-3 text-xs font-bold text-white shadow-xs transition disabled:opacity-50 cursor-pointer {isChaining
									? 'bg-indigo-600 hover:bg-indigo-700'
									: 'bg-emerald-600 hover:bg-emerald-700'}"
							>
								{#if busyThis}
									<Loader2 class="h-3.5 w-3.5 animate-spin" />
									<span>Assigning...</span>
								{:else}
									<PackagePlus class="h-3.5 w-3.5" />
									<span>{isChaining ? `Chain +1` : 'Assign'}</span>
								{/if}
							</button>
						</div>
					{/each}
				{/if}
			</div>

			<!-- Footer hint -->
			<div class="flex items-center justify-between border-t border-slate-100 bg-slate-50/70 px-4 py-2 text-[11px] text-slate-500 dark:border-slate-800 dark:bg-slate-900/80 dark:text-slate-400">
				<span>Sorted nearest-first to rider's pin · Auto-draws animated multi-stop route</span>
				<button
					type="button"
					onclick={onClose}
					class="font-bold text-slate-700 hover:underline dark:text-slate-300 cursor-pointer"
				>
					Done
				</button>
			</div>
		</div>
	</div>
{/if}
