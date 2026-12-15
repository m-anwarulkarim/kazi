<script module lang="ts">
	export type {
		RiderWorkingZone,
		RiderZonesUpdateResult,
		ZoneOptionItem
	} from './rider-inspector-types';
</script>

<script lang="ts">
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Loader2, MapPin, Minus, Plus, Search, Star, X } from 'lucide-svelte';
	import type {
		RiderWorkingZone,
		RiderZonesUpdateResult,
		ZoneOptionItem
	} from './rider-inspector-types';

	let {
		driverId,
		workingZones = [],
		allZones = [],
		maxConcurrentOrders = 3,
		onUpdated,
		onFocusZone
	}: {
		driverId: string;
		workingZones: RiderWorkingZone[];
		allZones: ZoneOptionItem[];
		maxConcurrentOrders?: number;
		onUpdated?: (res: RiderZonesUpdateResult) => void | Promise<void>;
		onFocusZone?: (zoneId: string) => void;
	} = $props();

	let localZones = $state<RiderWorkingZone[]>([]);
	let capacityText = $state('3');
	let saving = $state(false);
	let popoverOpen = $state(false);
	let searchQuery = $state('');

	function clampCap(n: number): number {
		return Number.isFinite(n) ? Math.max(1, Math.min(15, Math.round(n))) : 3;
	}

	$effect(() => {
		void driverId;
		localZones = workingZones.map((z) => ({ ...z }));
		capacityText = String(clampCap(maxConcurrentOrders ?? 3));
	});

	const assignedIds = $derived(new Set(localZones.map((z) => z.id)));
	const availableZones = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return allZones.filter((z) => {
			if (assignedIds.has(z.id)) return false;
			return !q || `${z.name} ${z.city_name || ''}`.toLowerCase().includes(q);
		});
	});

	async function persist(nextZones: RiderWorkingZone[], nextCap: number, msg: string) {
		const prevZones = localZones.map((z) => ({ ...z }));
		const prevCap = capacityText;
		const bounded = clampCap(nextCap);
		const normalized = nextZones.map((z) => ({ ...z }));
		if (normalized.length > 0 && !normalized.some((z) => z.is_primary)) normalized[0].is_primary = true;
		const primary = normalized.find((z) => z.is_primary) ?? normalized[0] ?? null;

		localZones = normalized;
		capacityText = String(bounded);
		saving = true;
		try {
			const res = await api.put<RiderZonesUpdateResult>(`/admin/fleet/drivers/${driverId}/zones`, {
				zone_ids: normalized.map((z) => z.id),
				...(primary ? { primary_zone_id: primary.id } : {}),
				max_concurrent_orders: bounded
			});
			if (res.success && res.data) {
				if (Array.isArray(res.data.working_zones)) localZones = res.data.working_zones;
				if (typeof res.data.max_concurrent_orders === 'number') capacityText = String(clampCap(res.data.max_concurrent_orders));
				toast.success(msg);
				await onUpdated?.(res.data);
			} else {
				localZones = prevZones;
				capacityText = prevCap;
				toast.error(res.error || res.message || 'Failed to update rider zones');
			}
		} catch {
			localZones = prevZones;
			capacityText = prevCap;
			toast.error('Failed to update rider zones');
		} finally {
			saving = false;
		}
	}

	function handleAddZone(z: ZoneOptionItem) {
		popoverOpen = false;
		searchQuery = '';
		const next = [...localZones, { id: z.id, name: z.name, city: z.city_name, is_primary: localZones.length === 0 }];
		void persist(next, Number(capacityText) || 3, `Added ${z.name} to working zones`);
	}

	function handleRemoveZone(zoneId: string) {
		const removed = localZones.find((z) => z.id === zoneId);
		const remaining = localZones.filter((z) => z.id !== zoneId);
		if (remaining.length > 0 && !remaining.some((z) => z.is_primary)) remaining[0] = { ...remaining[0], is_primary: true };
		void persist(remaining, Number(capacityText) || 3, `Removed ${removed?.name || 'zone'}`);
	}

	function handleSetPrimary(zoneId: string) {
		const target = localZones.find((z) => z.id === zoneId);
		const next = localZones.map((z) => ({ ...z, is_primary: z.id === zoneId }));
		void persist(next, Number(capacityText) || 3, `Set ${target?.name || 'zone'} as primary`);
	}

	function handleCapacityDelta(delta: number) {
		const cur = clampCap(Number(capacityText) || 3);
		const next = clampCap(cur + delta);
		if (next !== cur) void persist(localZones, next, `Bag capacity set to ${next} concurrent orders`);
	}

	function handleCapacityCommit() {
		const parsed = clampCap(Number(capacityText.replace(/[^\d]/g, '')) || 3);
		capacityText = String(parsed);
		if (parsed !== clampCap(maxConcurrentOrders ?? 3)) {
			void persist(localZones, parsed, `Bag capacity set to ${parsed} concurrent orders`);
		}
	}
</script>

<div class="space-y-3">
	<div>
		<div class="mb-1.5 flex items-center justify-between gap-2">
			<span class="text-[11px] font-bold tracking-wide text-slate-500 uppercase dark:text-slate-400">
				Working Zones ({localZones.length})
			</span>
			{#if saving}
				<span class="inline-flex items-center gap-1 text-[10.5px] font-semibold text-indigo-600 dark:text-indigo-400">
					<Loader2 class="h-3 w-3 animate-spin" />Saving...
				</span>
			{/if}
		</div>

		{#if localZones.length === 0}
			<div class="rounded-xl border border-dashed border-slate-200 px-3 py-2 text-xs text-slate-500 dark:border-slate-700 dark:text-slate-400">
				No working zones assigned yet.
			</div>
		{:else}
			<div class="flex flex-wrap gap-1.5">
				{#each localZones as z (z.id)}
					<div class="inline-flex items-center gap-1 rounded-lg border px-2 py-1 text-[11px] {z.is_primary
						? 'border-emerald-300 bg-emerald-50/90 text-emerald-900 dark:border-emerald-700/80 dark:bg-emerald-950/60 dark:text-emerald-200'
						: 'border-slate-200 bg-slate-50 text-slate-700 dark:border-slate-700 dark:bg-slate-800/80 dark:text-slate-200'}">
						<button type="button" onclick={() => onFocusZone?.(z.id)} class="inline-flex items-center gap-1 font-semibold hover:underline cursor-pointer" title={z.city ? `${z.name} (${z.city})` : z.name}>
							<MapPin class="h-3 w-3 shrink-0 opacity-75" /><span>{z.name}</span>
						</button>
						{#if z.is_primary}
							<span class="inline-flex items-center gap-0.5 rounded bg-emerald-600 px-1 py-0.5 text-[9px] font-bold text-white">
								<Star class="h-2.5 w-2.5 fill-current" />Primary
							</span>
						{:else}
							<button type="button" disabled={saving} onclick={() => handleSetPrimary(z.id)} class="rounded bg-white/80 px-1 py-0.5 text-[9.5px] font-bold text-indigo-600 hover:bg-indigo-50 disabled:opacity-50 dark:bg-slate-900/70 dark:text-indigo-400 cursor-pointer">
								Set Primary
							</button>
						{/if}
						<button type="button" disabled={saving} onclick={() => handleRemoveZone(z.id)} aria-label={`Remove ${z.name}`} class="ml-0.5 rounded p-0.5 text-slate-400 hover:bg-rose-100 hover:text-rose-600 disabled:opacity-50 dark:hover:bg-rose-950/60 cursor-pointer">
							<X class="h-3 w-3" />
						</button>
					</div>
				{/each}
			</div>
		{/if}

		<!-- Searchable Multi-Zone Add Popover (Zero native <select>) -->
		<div class="relative mt-2">
			<button
				type="button"
				disabled={saving}
				onclick={() => (popoverOpen = !popoverOpen)}
				class="inline-flex h-8 w-full items-center justify-between rounded-xl border border-slate-200 bg-slate-50/80 px-2.5 text-xs font-semibold text-slate-700 hover:border-indigo-400 hover:bg-white disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800/70 dark:text-slate-200 cursor-pointer"
			>
				<span class="inline-flex items-center gap-1.5">
					<Plus class="h-3.5 w-3.5 text-indigo-600 dark:text-indigo-400" />Add Working Zone
				</span>
				<span class="text-[10px] font-medium text-slate-400">{availableZones.length} available</span>
			</button>

			{#if popoverOpen}
				<div class="absolute right-0 left-0 z-20 mt-1.5 overflow-hidden rounded-xl border border-slate-200 bg-white shadow-xl dark:border-slate-700 dark:bg-slate-900">
					<div class="border-b border-slate-100 p-2 dark:border-slate-800">
						<div class="relative">
							<Search class="pointer-events-none absolute top-1/2 left-2.5 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
							<input
								type="text"
								bind:value={searchQuery}
								placeholder="Search city or zone..."
								onkeydown={(e) => e.key === 'Escape' && (popoverOpen = false)}
								class="h-7 w-full rounded-lg border border-slate-200 bg-slate-50 pr-2 pl-7 text-xs text-slate-900 placeholder:text-slate-400 focus:border-indigo-500 focus:bg-white focus:outline-none dark:border-slate-700 dark:bg-slate-800 dark:text-white"
							/>
						</div>
					</div>
					<div class="max-h-44 overflow-y-auto p-1">
						{#if availableZones.length === 0}
							<div class="px-3 py-4 text-center text-[11px] text-slate-400">No matching zones to add</div>
						{:else}
							{#each availableZones as z (z.id)}
								<button type="button" onclick={() => handleAddZone(z)} class="flex w-full items-center justify-between gap-2 rounded-lg px-2.5 py-1.5 text-left text-xs text-slate-700 hover:bg-indigo-50 hover:text-indigo-700 dark:text-slate-200 dark:hover:bg-indigo-950/60 cursor-pointer">
									<div class="min-w-0">
										<p class="truncate font-semibold">{z.name}</p>
										{#if z.city_name}<p class="truncate text-[10px] text-slate-400">{z.city_name}</p>{/if}
									</div>
								</button>
							{/each}
						{/if}
					</div>
				</div>
			{/if}
		</div>
	</div>

	<div class="flex items-center justify-between gap-2 rounded-xl border border-slate-200/90 bg-slate-50/70 px-3 py-2 dark:border-slate-800 dark:bg-slate-800/50">
		<div class="min-w-0">
			<p class="text-xs font-bold text-slate-800 dark:text-slate-100">Max Concurrent Orders</p>
			<p class="text-[10px] text-slate-500 dark:text-slate-400">Bag capacity (1–15 stops)</p>
		</div>
		<div class="flex items-center gap-1">
			<button type="button" disabled={saving || (Number(capacityText) || 3) <= 1} onclick={() => handleCapacityDelta(-1)} aria-label="Decrease bag capacity" class="flex h-7 w-7 items-center justify-center rounded-lg border border-slate-200 bg-white text-slate-700 hover:bg-slate-100 disabled:opacity-40 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 cursor-pointer">
				<Minus class="h-3.5 w-3.5" />
			</button>
			<input type="text" inputmode="numeric" bind:value={capacityText} disabled={saving} onblur={handleCapacityCommit} onkeydown={(e) => e.key === 'Enter' && handleCapacityCommit()} aria-label="Max concurrent orders" class="h-7 w-11 rounded-lg border border-slate-200 bg-white text-center font-mono text-xs font-bold text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white" />
			<button type="button" disabled={saving || (Number(capacityText) || 3) >= 15} onclick={() => handleCapacityDelta(1)} aria-label="Increase bag capacity" class="flex h-7 w-7 items-center justify-center rounded-lg border border-slate-200 bg-white text-slate-700 hover:bg-slate-100 disabled:opacity-40 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 cursor-pointer">
				<Plus class="h-3.5 w-3.5" />
			</button>
		</div>
	</div>
</div>
