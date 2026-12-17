<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { managedRider } from '$lib/stores/managed-rider.svelte';
	import { toast } from 'svelte-sonner';
	import {
		ShieldCheck,
		Bike,
		ChevronDown,
		Search,
		ArrowLeft,
		Check,
		Loader2,
		Globe2
	} from 'lucide-svelte';

	interface ManageableRider {
		id: string;
		user_id: string;
		full_name: string;
		phone?: string;
		vehicle_type?: string;
		status: string;
		country_code?: string;
	}

	let {
		onSwitched
	}: {
		onSwitched?: () => void | Promise<void>;
	} = $props();

	let open = $state(false);
	let loadingList = $state(false);
	let switching = $state(false);
	let query = $state('');
	let riders = $state<ManageableRider[]>([]);
	let listLoaded = $state(false);

	const activeId = $derived(managedRider.active?.id || '');
	const activeName = $derived(
		managedRider.active?.name || (loadingList ? 'Loading rider…' : 'Select a Rider')
	);
	const activeCountry = $derived(managedRider.active?.countryCode || '');
	const activeVehicle = $derived(managedRider.active?.vehicleType || '');

	const filtered = $derived.by(() => {
		const q = query.trim().toLowerCase();
		if (!q) return riders;
		return riders.filter(
			(r) =>
				r.full_name.toLowerCase().includes(q) ||
				(r.phone || '').toLowerCase().includes(q) ||
				(r.vehicle_type || '').toLowerCase().includes(q) ||
				(r.country_code || '').toLowerCase().includes(q)
		);
	});

	async function fetchManageableRiders(): Promise<ManageableRider[]> {
		if (loadingList) return riders;
		loadingList = true;
		try {
			const res = await api.get<ManageableRider[]>('/drivers/manageable');
			if (res.success && Array.isArray(res.data)) {
				riders = res.data;
				listLoaded = true;
			}
		} catch {
			// non-blocking
		} finally {
			loadingList = false;
		}
		return riders;
	}

	async function selectRider(rd: ManageableRider) {
		if (switching) return;
		open = false;
		query = '';
		if (rd.id === activeId && managedRider.active?.name === rd.full_name) return;

		switching = true;
		try {
			managedRider.setRider({
				id: rd.id,
				name: rd.full_name,
				phone: rd.phone,
				vehicleType: rd.vehicle_type,
				countryCode: rd.country_code,
				status: rd.status
			});
			if (typeof window !== 'undefined') {
				const url = new URL(window.location.href);
				url.searchParams.set('manage_rider_id', rd.id);
				window.history.replaceState(window.history.state, '', url.toString());
			}
			await onSwitched?.();
			toast.success(`Switched to Rider: ${rd.full_name}`);
		} finally {
			switching = false;
		}
	}

	async function toggleDropdown() {
		open = !open;
		if (open && !listLoaded) {
			await fetchManageableRiders();
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && open) open = false;
	}

	onMount(async () => {
		if (!auth.canManageRiderPanel) return;
		const list = await fetchManageableRiders();
		if (managedRider.active?.id) {
			const matched = list.find((r) => r.id === managedRider.active?.id || r.user_id === managedRider.active?.id);
			if (matched) {
				managedRider.updateProfileMeta({
					id: managedRider.active.id,
					name: matched.full_name,
					phone: matched.phone,
					vehicleType: matched.vehicle_type,
					countryCode: matched.country_code,
					status: matched.status
				});
			}
			return;
		}
		if (list.length > 0) {
			const first = list.find((r) => r.status === 'online' || r.status === 'busy') || list[0];
			if (first) await selectRider(first);
		}
	});
</script>

<svelte:window onkeydown={handleKeydown} />

{#if auth.canManageRiderPanel}
	<div
		class="sticky top-0 z-40 w-full border-b border-emerald-200/80 dark:border-emerald-500/30 bg-gradient-to-r from-emerald-600 via-teal-600 to-indigo-600 text-white shadow-sm"
		role="region"
		aria-label="Admin Rider Management Bar"
	>
		<div class="px-3 sm:px-5 h-11 flex items-center justify-between gap-2 text-xs">
			<div class="flex items-center gap-2 min-w-0">
				<span
					class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-white/15 border border-white/25 text-[10px] font-black uppercase tracking-wider shrink-0"
				>
					<ShieldCheck class="w-3.5 h-3.5 text-amber-300" />
					<span class="hidden sm:inline">Admin Mode</span>
				</span>

				<div class="flex items-center gap-1.5 min-w-0">
					<span class="hidden md:inline text-white/75 font-medium shrink-0">Managing Rider:</span>
					<span class="font-extrabold truncate max-w-[160px] sm:max-w-[260px]" title={activeName}>
						{activeName}
					</span>
					{#if activeCountry}
						<span class="hidden sm:inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-white/15 text-[10px] font-bold uppercase shrink-0">
							<Globe2 class="w-2.5 h-2.5" />
							{activeCountry}
						</span>
					{/if}
					{#if activeVehicle}
						<span class="hidden lg:inline-flex px-1.5 py-0.5 rounded-md bg-black/20 text-[10px] font-semibold capitalize shrink-0">
							{activeVehicle.replaceAll('_', ' ')}
						</span>
					{/if}
				</div>
			</div>

			<div class="flex items-center gap-1.5 sm:gap-2 shrink-0 relative">
				<button
					type="button"
					onclick={toggleDropdown}
					disabled={switching}
					class="inline-flex items-center gap-1.5 h-7 px-2.5 rounded-lg bg-white/15 hover:bg-white/25 border border-white/25 text-white font-bold text-xs transition-colors cursor-pointer disabled:opacity-60"
				>
					{#if switching}
						<Loader2 class="w-3.5 h-3.5 animate-spin" />
					{:else}
						<Bike class="w-3.5 h-3.5" />
					{/if}
					<span class="hidden sm:inline">Switch Rider</span>
					<ChevronDown class="w-3.5 h-3.5 opacity-80" />
				</button>

				<button
					type="button"
					onclick={() => managedRider.exitToAdmin('/admin/riders')}
					class="inline-flex items-center gap-1 h-7 px-2.5 rounded-lg bg-white text-emerald-800 hover:bg-emerald-50 font-bold text-xs shadow-xs transition-colors cursor-pointer"
				>
					<ArrowLeft class="w-3.5 h-3.5" />
					<span class="hidden sm:inline">Back to Admin</span>
				</button>

				{#if open}
					<div
						class="fixed inset-0 z-40"
						onclick={() => (open = false)}
						aria-hidden="true"
					></div>
					<div
						class="absolute right-0 top-9 z-50 w-80 max-w-[92vw] rounded-2xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 shadow-2xl overflow-hidden"
					>
						<div class="p-2.5 border-b border-slate-100 dark:border-slate-800">
							<div class="relative">
								<Search class="w-3.5 h-3.5 text-slate-400 absolute left-2.5 top-1/2 -translate-y-1/2" />
								<input
									type="text"
									bind:value={query}
									placeholder="Search rider name, phone, country..."
									class="w-full h-8 pl-8 pr-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs focus:outline-none focus:ring-2 focus:ring-emerald-500/40"
								/>
							</div>
						</div>
						<div class="max-h-72 overflow-y-auto p-1.5 space-y-0.5">
							{#if loadingList && riders.length === 0}
								<div class="py-6 text-center text-xs text-slate-400">Loading riders…</div>
							{:else if filtered.length === 0}
								<div class="py-6 text-center text-xs text-slate-400">No matching riders</div>
							{:else}
								{#each filtered as rd (rd.id)}
									{@const isSel = rd.id === activeId}
									<button
										type="button"
										onclick={() => selectRider(rd)}
										class="w-full flex items-center justify-between gap-2 px-2.5 py-2 rounded-xl text-left text-xs transition-colors cursor-pointer {isSel
											? 'bg-emerald-50 dark:bg-emerald-950/60 text-emerald-800 dark:text-emerald-200 font-bold'
											: 'hover:bg-slate-50 dark:hover:bg-slate-800'}"
									>
										<div class="min-w-0">
											<div class="flex items-center gap-1.5">
												<span class="h-2 w-2 rounded-full shrink-0 {rd.status === 'online' || rd.status === 'busy' ? 'bg-emerald-500' : 'bg-slate-300'}"></span>
												<span class="truncate font-bold">{rd.full_name}</span>
											</div>
											<p class="text-[10px] text-slate-500 dark:text-slate-400 truncate">
												{rd.phone || 'No phone'}{rd.vehicle_type ? ` · ${rd.vehicle_type}` : ''}{rd.country_code ? ` · ${rd.country_code}` : ''}
											</p>
										</div>
										{#if isSel}
											<Check class="w-3.5 h-3.5 text-emerald-600 shrink-0" />
										{/if}
									</button>
								{/each}
							{/if}
						</div>
					</div>
				{/if}
			</div>
		</div>
	</div>
{/if}
