<script lang="ts">
	import { onMount } from 'svelte';
	import { api, formatApiError } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { MapPin, Plus, Trash2, Loader2, Star, Circle } from 'lucide-svelte';
	import type { PreferredArea } from '../_lib/types';

	let areas = $state<PreferredArea[]>([]);
	let loading = $state(true);
	let creating = $state(false);
	let deletingId = $state<string | null>(null);
	let showForm = $state(false);

	let formLabel = $state('');
	let formLat = $state('');
	let formLng = $state('');
	let formRadius = $state('3');
	let formPriority = $state('1');

	const bn = $derived(i18n.isBangla);
	const MAX_AREAS = 10;
	const canAdd = $derived(areas.length < MAX_AREAS);

	async function loadAreas() {
		try {
			loading = true;
			const res = await api.get<PreferredArea[]>('/logistics/drivers/preferred-areas');
			if (res.success && Array.isArray(res.data)) {
				areas = res.data;
			}
		} catch (err) {
			console.error('Failed to load preferred areas:', err);
		} finally {
			loading = false;
		}
	}

	async function createArea() {
		const lat = parseFloat(formLat);
		const lng = parseFloat(formLng);
		const radius = parseFloat(formRadius);
		const priority = parseInt(formPriority, 10);

		if (!lat || !lng || lat < 20 || lat > 27 || lng < 87 || lng > 93) {
			toast.error('Enter valid lat/lng within Bangladesh');
			return;
		}
		if (radius <= 0 || radius > 20) {
			toast.error('Radius must be between 0.1 and 20 km');
			return;
		}

		creating = true;
		try {
			const res = await api.post('/logistics/drivers/preferred-areas', {
				label: formLabel.trim() || undefined,
				center_lat: lat,
				center_lng: lng,
				radius_km: radius,
				priority: priority > 0 ? priority : 1
			});
			if (res.success) {
				toast.success('Preferred area added');
				formLabel = '';
				formLat = '';
				formLng = '';
				formRadius = '3';
				formPriority = '1';
				showForm = false;
				await loadAreas();
			} else {
				toast.error(res.message || res.error || 'Failed');
			}
		} catch (err: unknown) {
			toast.error(formatApiError(err, 'Failed to add area'));
		} finally {
			creating = false;
		}
	}

	async function deleteArea(id: string) {
		deletingId = id;
		try {
			const res = await api.delete(`/logistics/drivers/preferred-areas/${id}`);
			if (res.success) {
				toast.success('Area removed');
				areas = areas.filter((a) => a.id !== id);
			} else {
				toast.error(res.message || res.error || 'Failed');
			}
		} catch (err: unknown) {
			toast.error(formatApiError(err, 'Failed to delete'));
		} finally {
			deletingId = null;
		}
	}

	function useCurrentLocation() {
		if (!navigator.geolocation) {
			toast.error('GPS not available');
			return;
		}
		navigator.geolocation.getCurrentPosition(
			(pos) => {
				formLat = pos.coords.latitude.toFixed(6);
				formLng = pos.coords.longitude.toFixed(6);
				toast.success('Current location set');
			},
			() => {
				toast.error('Failed to get location');
			},
			{ enableHighAccuracy: true }
		);
	}

	onMount(loadAreas);
</script>

<div class="space-y-5 max-w-3xl">
	<!-- Header -->
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-lg font-black text-foreground tracking-tight">
				{'Preferred Work Areas'}
			</h1>
			<p class="text-xs text-muted-foreground mt-0.5">
				{'Set areas where you prefer to work'}
			</p>
		</div>
		{#if canAdd}
			<button
				type="button"
				onclick={() => (showForm = !showForm)}
				class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-primary hover:bg-[#4A3DE6] text-white text-xs font-bold transition-colors"
			>
				<Plus class="w-3.5 h-3.5" />
				{'Add Area'}
			</button>
		{/if}
	</div>

	<!-- Add Form -->
	{#if showForm}
		<div class="p-5 rounded-2xl bg-background border border-border shadow-sm space-y-4">
			<div class="flex items-center justify-between">
				<h2 class="text-sm font-bold text-foreground">{'New Area'}</h2>
				<button
					type="button"
					onclick={useCurrentLocation}
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-emerald-50 hover:bg-emerald-100 text-emerald-700 text-xs font-bold transition-colors"
				>
					<MapPin class="w-3.5 h-3.5" />
					{'Use GPS'}
				</button>
			</div>

			<div>
				<label for="pa-label" class="block text-xs font-semibold text-muted-foreground mb-1">
					{'Label (optional)'}
				</label>
				<input
					id="pa-label"
					type="text"
					bind:value={formLabel}
					placeholder={'e.g. Near home'}
					class="w-full px-3 py-2 rounded-xl border border-border text-sm focus:outline-none focus:ring-2 focus:ring-primary/30 focus:border-primary"
				/>
			</div>

			<div class="grid grid-cols-2 gap-3">
				<div>
					<label for="pa-lat" class="block text-xs font-semibold text-muted-foreground mb-1">
						{'Latitude'}
					</label>
					<input
						id="pa-lat"
						type="number"
						step="0.000001"
						bind:value={formLat}
						placeholder="23.7808"
						class="w-full px-3 py-2 rounded-xl border border-border text-sm focus:outline-none focus:ring-2 focus:ring-primary/30 focus:border-primary"
					/>
				</div>
				<div>
					<label for="pa-lng" class="block text-xs font-semibold text-muted-foreground mb-1">
						{'Longitude'}
					</label>
					<input
						id="pa-lng"
						type="number"
						step="0.000001"
						bind:value={formLng}
						placeholder="90.4000"
						class="w-full px-3 py-2 rounded-xl border border-border text-sm focus:outline-none focus:ring-2 focus:ring-primary/30 focus:border-primary"
					/>
				</div>
			</div>

			<!-- Radius field hidden per business decision — zone-only dispatch active.
			     To re-enable, uncomment the radius input below. -->
			<div class="grid grid-cols-1 gap-3">
				<!-- <div>
					<label for="pa-radius" class="block text-xs font-semibold text-muted-foreground mb-1">
						{'Radius (km)'}
					</label>
					<input
						id="pa-radius"
						type="number"
						step="0.5"
						min="0.5"
						max="20"
						bind:value={formRadius}
						class="w-full px-3 py-2 rounded-xl border border-border text-sm focus:outline-none focus:ring-2 focus:ring-primary/30 focus:border-primary"
					/>
				</div> -->
				<div>
					<label for="pa-priority" class="block text-xs font-semibold text-muted-foreground mb-1">
						{'Priority (1 = highest)'}
					</label>
					<input
						id="pa-priority"
						type="number"
						min="1"
						max="10"
						bind:value={formPriority}
						class="w-full px-3 py-2 rounded-xl border border-border text-sm focus:outline-none focus:ring-2 focus:ring-primary/30 focus:border-primary"
					/>
				</div>
			</div>

			<div class="flex items-center gap-2 pt-1">
				<button
					type="button"
					onclick={createArea}
					disabled={creating}
					class="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-xl bg-primary hover:bg-[#4A3DE6] disabled:opacity-50 text-white text-xs font-bold transition-colors"
				>
					{#if creating}<Loader2 class="w-3.5 h-3.5 animate-spin" />{/if}
					{'Save'}
				</button>
				<button
					type="button"
					onclick={() => (showForm = false)}
					class="px-4 py-2.5 rounded-xl bg-muted hover:bg-slate-200 text-foreground text-xs font-bold transition-colors"
				>
					{'Cancel'}
				</button>
			</div>
		</div>
	{/if}

	<!-- Area List -->
	{#if loading}
		<div class="flex items-center justify-center py-16">
			<Loader2 class="w-6 h-6 text-primary animate-spin" />
		</div>
	{:else if areas.length === 0}
		<div class="flex flex-col items-center justify-center py-16 text-center">
			<div class="w-14 h-14 rounded-2xl bg-muted flex items-center justify-center mb-3">
				<MapPin class="w-6 h-6 text-muted-foreground" />
			</div>
			<p class="text-sm font-bold text-foreground">{'No preferred areas yet'}</p>
			<p class="text-xs text-muted-foreground mt-1 max-w-xs">
				{'Add your preferred work areas to get dispatch priority'}
			</p>
		</div>
	{:else}
		<div class="space-y-2.5">
			{#each areas as area (area.id)}
				<div class="flex items-center gap-3 p-4 rounded-2xl bg-background border border-border shadow-xs hover:border-border transition-colors">
					<div class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0
						{area.priority === 1 ? 'bg-amber-50 text-amber-600' : 'bg-muted text-muted-foreground'}">
						{#if area.priority === 1}
							<Star class="w-[18px] h-[18px]" />
						{:else}
							<Circle class="w-[18px] h-[18px]" />
						{/if}
					</div>

					<div class="flex-1 min-w-0">
						<p class="text-sm font-bold text-foreground truncate">
							{area.label || ('Area')}
						</p>
						<p class="text-[11px] text-muted-foreground mt-0.5">
							{area.center_lat.toFixed(4)}, {area.center_lng.toFixed(4)}
							· {'Priority'}: {area.priority}
						</p>
					</div>

					<button
						type="button"
						onclick={() => deleteArea(area.id)}
						disabled={deletingId === area.id}
						class="p-2 rounded-lg hover:bg-rose-50 text-muted-foreground hover:text-rose-500 transition-colors disabled:opacity-50"
					>
						{#if deletingId === area.id}
							<Loader2 class="w-4 h-4 animate-spin" />
						{:else}
							<Trash2 class="w-4 h-4" />
						{/if}
					</button>
				</div>
			{/each}
		</div>

		<p class="text-[11px] text-muted-foreground text-center">
			{areas.length}/{MAX_AREAS} {'areas used'}
		</p>
	{/if}
</div>
