<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Compass, Navigation, MapPin, ShieldAlert, Bike, ExternalLink } from 'lucide-svelte';

	interface AssignedZone {
		id: string;
		name: string;
		city_name: string;
		lat: number;
		lng: number;
		avg_radius_km: number;
	}

	interface ReturnPoint {
		id: string;
		name: string;
		name_bn?: string;
		lat: number;
		lng: number;
		capacity: number;
		is_assigned: boolean;
	}

	interface ExcludedArea {
		id: string;
		postcode: string;
		address_label: string;
		reason: string;
	}

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let assignedZone = $state<AssignedZone | null>(null);
	let assignedRP = $state<ReturnPoint | null>(null);
	let zoneReturnPoints = $state<ReturnPoint[]>([]);
	let excludedAreas = $state<ExcludedArea[]>([]);

	function navUrl(lat: number, lng: number) {
		return `https://www.google.com/maps/dir/?api=1&destination=${lat},${lng}&travelmode=driving`;
	}

	onMount(async () => {
		try {
			const res = await api.get<any>('/logistics/drivers/me/zone-overview');
			if (res.success && res.data) {
				assignedZone = res.data.assigned_zone || null;
				assignedRP = res.data.assigned_return_point || null;
				zoneReturnPoints = Array.isArray(res.data.zone_return_points) ? res.data.zone_return_points : [];
				excludedAreas = Array.isArray(res.data.excluded_areas) ? res.data.excluded_areas : [];
			}
		} catch {
			// Non-blocking — rider may not have an admin-assigned zone yet
		} finally {
			loading = false;
		}
	});
</script>

{#if !loading && (assignedZone || assignedRP || excludedAreas.length > 0)}
	<div class="rounded-2xl border border-primary/30 bg-card shadow-sm p-4 space-y-3.5">
		<!-- Header: Admin-Assigned Zone -->
		<div class="flex items-center justify-between gap-3 flex-wrap">
			<div class="flex items-center gap-2.5 min-w-0">
				<div class="w-9 h-9 rounded-xl bg-primary/15 text-primary flex items-center justify-center shrink-0">
					<Compass class="w-5 h-5" />
				</div>
				<div class="min-w-0">
					<p class="text-[11px] font-bold uppercase tracking-wider text-primary">
						{isBn ? 'আপনার নির্ধারিত ডেলিভারি জোন' : 'Your Assigned Delivery Zone'}
					</p>
					<h2 class="text-sm sm:text-base font-extrabold text-foreground truncate">
						{assignedZone ? `${assignedZone.name} · ${assignedZone.city_name}` : isBn ? 'অ্যাক্টিভ জোন' : 'Active Zone'}
					</h2>
				</div>
			</div>

			{#if assignedZone?.avg_radius_km}
				<Badge class="bg-primary/10 text-primary border-primary/25 text-[11px]">
					{assignedZone.avg_radius_km} km
				</Badge>
			{/if}
		</div>

		<!-- Assigned Return Point Hero Box -->
		{#if assignedRP}
			<div class="rounded-xl border border-amber-500/35 bg-amber-500/8 p-3.5 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
				<div class="space-y-0.5 min-w-0">
					<div class="flex items-center gap-1.5">
						<Bike class="w-4 h-4 text-amber-500 shrink-0" />
						<span class="text-[11px] font-bold uppercase tracking-wide text-amber-600 dark:text-amber-400">
							{isBn ? 'আপনার রিটার্ন পয়েন্ট (ডেলিভারি শেষে ফিরবেন)' : 'Assigned Return Point (Return After Delivery)'}
						</span>
					</div>
					<p class="text-sm font-extrabold text-foreground truncate">
						{isBn && assignedRP.name_bn ? assignedRP.name_bn : assignedRP.name}
					</p>
					<p class="text-[11px] text-muted-foreground font-mono">
						{assignedRP.lat.toFixed(5)}, {assignedRP.lng.toFixed(5)}
					</p>
				</div>

				<a
					href={navUrl(assignedRP.lat, assignedRP.lng)}
					target="_blank"
					rel="noopener noreferrer"
					class="shrink-0"
				>
					<Button
						size="sm"
						class="w-full sm:w-auto bg-primary hover:bg-primary/90 text-primary-foreground rounded-xl text-xs font-bold h-9 px-3.5 cursor-pointer flex items-center gap-1.5"
					>
						<Navigation class="w-3.5 h-3.5" />
						<span>{isBn ? 'রিটার্ন পয়েন্টে যান' : 'Navigate to Return Point'}</span>
						<ExternalLink class="w-3 h-3 opacity-80" />
					</Button>
				</a>
			</div>
		{:else if zoneReturnPoints.length > 0}
			<div class="space-y-1.5">
				<p class="text-xs font-bold text-muted-foreground">
					{isBn ? 'এই জোনের রিটার্ন পয়েন্টসমূহ:' : 'Return Points in Your Zone:'}
				</p>
				<div class="flex flex-wrap gap-2">
					{#each zoneReturnPoints as rp (rp.id)}
						<a
							href={navUrl(rp.lat, rp.lng)}
							target="_blank"
							rel="noopener noreferrer"
							class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl border border-border bg-background hover:border-primary/40 text-xs font-semibold text-foreground transition-colors"
						>
							<MapPin class="w-3.5 h-3.5 text-amber-500" />
							<span>{isBn && rp.name_bn ? rp.name_bn : rp.name}</span>
							<ExternalLink class="w-3 h-3 text-muted-foreground" />
						</a>
					{/each}
				</div>
			</div>
		{/if}

		<!-- Excluded / Restricted Areas Warning -->
		{#if excludedAreas.length > 0}
			<div class="rounded-xl border border-rose-500/30 bg-rose-500/8 p-3 space-y-1.5">
				<div class="flex items-center gap-1.5 text-xs font-bold text-rose-600 dark:text-rose-400">
					<ShieldAlert class="w-4 h-4 shrink-0" />
					<span>
						{isBn
							? `এই জোনে নিষিদ্ধ / এড়িয়ে চলার এলাকা (${excludedAreas.length}টি)`
							: `Restricted / Excluded Areas in This Zone (${excludedAreas.length})`}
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
{/if}
