<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { managedMerchant } from '$lib/stores/managed-merchant.svelte';
	import { badgeCounts } from '$lib/stores/badge-counts.svelte';
	import { merchantStore } from '../../../routes/(merchant)/merchant/_lib/merchant.svelte';
	import { toast } from 'svelte-sonner';
	import {
		ShieldCheck,
		Store,
		ChevronDown,
		Search,
		ArrowLeft,
		Check,
		Loader2,
		Globe2
	} from 'lucide-svelte';

	interface ManageableStore {
		id: string;
		business_name: string;
		slug?: string;
		business_type?: string;
		country_code?: string;
		logo_url?: string;
		status: string;
	}

	let open = $state(false);
	let loadingList = $state(false);
	let switching = $state(false);
	let query = $state('');
	let stores = $state<ManageableStore[]>([]);
	let listLoaded = $state(false);

	const activeId = $derived(managedMerchant.active?.id || merchantStore.profile?.id || '');
	const activeName = $derived(
		merchantStore.profile?.name ||
			managedMerchant.active?.name ||
			(merchantStore.loading ? 'Loading store…' : 'Select a Store')
	);
	const activeCountry = $derived(
		merchantStore.profile?.country_code || managedMerchant.active?.countryCode || ''
	);
	const activeVertical = $derived(
		merchantStore.profile?.business_type || managedMerchant.active?.businessType || ''
	);

	const filtered = $derived.by(() => {
		const q = query.trim().toLowerCase();
		if (!q) return stores;
		return stores.filter(
			(s) =>
				s.business_name.toLowerCase().includes(q) ||
				(s.business_type || '').toLowerCase().includes(q) ||
				(s.country_code || '').toLowerCase().includes(q)
		);
	});

	async function fetchManageableStores(): Promise<ManageableStore[]> {
		if (loadingList) return stores;
		loadingList = true;
		try {
			const res = await api.get<ManageableStore[]>('/restaurants/my/stores');
			if (res.success && Array.isArray(res.data)) {
				stores = res.data;
				listLoaded = true;
			}
		} catch {
			// non-blocking
		} finally {
			loadingList = false;
		}
		return stores;
	}

	async function selectStore(st: ManageableStore) {
		if (switching) return;
		open = false;
		query = '';
		if (st.id === activeId && merchantStore.profile?.id === st.id) return;

		switching = true;
		try {
			managedMerchant.setStore({
				id: st.id,
				name: st.business_name,
				businessType: st.business_type,
				countryCode: st.country_code,
				logoUrl: st.logo_url
			});
			if (typeof window !== 'undefined') {
				const url = new URL(window.location.href);
				url.searchParams.set('manage_merchant_id', st.id);
				window.history.replaceState(window.history.state, '', url.toString());
			}
			const profile = await merchantStore.load(true);
			void badgeCounts.fetch();
			if (profile) {
				toast.success(`Switched to ${profile.name}`);
			} else {
				toast.error(`Could not load ${st.business_name}`);
			}
		} finally {
			switching = false;
		}
	}

	async function toggleDropdown() {
		open = !open;
		if (open && !listLoaded) {
			await fetchManageableStores();
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && open) open = false;
	}

	onMount(async () => {
		if (!auth.canManageMerchantPanel) return;
		const list = await fetchManageableStores();
		// If Admin landed on /merchant with no store selected and no personal owned store loaded,
		// auto-pick the first active manageable store so the panel is immediately usable.
		if (!managedMerchant.active?.id && !merchantStore.profile && list.length > 0) {
			const first = list.find((s) => s.status === 'active') || list[0];
			if (first) {
				await selectStore(first);
			}
		}
	});
</script>

<svelte:window onkeydown={handleKeydown} />

{#if auth.canManageMerchantPanel}
	<div
		class="sticky top-0 z-40 w-full border-b border-indigo-200/80 dark:border-indigo-500/30 bg-gradient-to-r from-indigo-600 via-[#5B4DFF] to-violet-600 text-white shadow-sm"
		role="region"
		aria-label="Admin Store Management Bar"
	>
		<div class="px-3 sm:px-5 h-11 flex items-center justify-between gap-2 text-xs">
			<!-- Left: Admin Mode Badge + Current Store -->
			<div class="flex items-center gap-2 min-w-0">
				<span
					class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-white/15 border border-white/25 text-[10px] font-black uppercase tracking-wider shrink-0"
				>
					<ShieldCheck class="w-3.5 h-3.5 text-amber-300" />
					<span class="hidden sm:inline">Admin Mode</span>
				</span>

				<div class="flex items-center gap-1.5 min-w-0">
					<span class="hidden md:inline text-white/75 font-medium shrink-0">Managing Store:</span>
					<span class="font-extrabold truncate max-w-[160px] sm:max-w-[260px]" title={activeName}>
						{activeName}
					</span>
					{#if activeCountry}
						<span
							class="hidden sm:inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-white/15 text-[10px] font-bold uppercase shrink-0"
						>
							<Globe2 class="w-2.5 h-2.5" />
							{activeCountry}
						</span>
					{/if}
					{#if activeVertical}
						<span
							class="hidden lg:inline-flex px-1.5 py-0.5 rounded-md bg-black/20 text-[10px] font-semibold capitalize shrink-0"
						>
							{activeVertical.replaceAll('_', ' ')}
						</span>
					{/if}
				</div>
			</div>

			<!-- Right: Switch Store Dropdown + Back to Admin -->
			<div class="flex items-center gap-1.5 sm:gap-2 shrink-0">
				<div class="relative">
					<button
						type="button"
						onclick={() => void toggleDropdown()}
						disabled={switching}
						aria-expanded={open}
						aria-haspopup="listbox"
						class="inline-flex items-center gap-1.5 h-7 px-2.5 rounded-lg bg-white/15 hover:bg-white/25 border border-white/25 text-white text-[11px] font-bold transition-colors cursor-pointer disabled:opacity-60"
					>
						{#if switching}
							<Loader2 class="w-3.5 h-3.5 animate-spin" />
						{:else}
							<Store class="w-3.5 h-3.5" />
						{/if}
						<span>Switch Store</span>
						<ChevronDown class="w-3.5 h-3.5 transition-transform {open ? 'rotate-180' : ''}" />
					</button>

					{#if open}
						<button
							type="button"
							aria-label="Close store switcher"
							onclick={() => (open = false)}
							class="fixed inset-0 z-40 cursor-default"
						></button>
						<div
							role="listbox"
							class="absolute right-0 mt-2 w-72 sm:w-80 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 shadow-2xl z-50 overflow-hidden text-slate-800 dark:text-slate-100"
						>
							<div class="p-2.5 border-b border-slate-100 dark:border-slate-800">
								<div class="relative">
									<Search class="w-3.5 h-3.5 text-slate-400 absolute left-2.5 top-1/2 -translate-y-1/2" />
									<input
										type="text"
										bind:value={query}
										placeholder="Search store name, vertical, country..."
										class="w-full h-8 pl-8 pr-3 rounded-xl bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-700 text-xs text-slate-900 dark:text-white placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
									/>
								</div>
							</div>

							<div class="max-h-72 overflow-y-auto p-1.5 space-y-0.5">
								{#if loadingList && stores.length === 0}
									<div class="py-6 text-center text-xs text-slate-400 flex items-center justify-center gap-2">
										<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
										<span>Loading stores...</span>
									</div>
								{:else if filtered.length === 0}
									<p class="py-6 text-center text-xs text-slate-400">No matching stores found</p>
								{:else}
									{#each filtered as st (st.id)}
										{@const isSelected = st.id === activeId}
										<button
											type="button"
											role="option"
											aria-selected={isSelected}
											onclick={() => void selectStore(st)}
											class="w-full flex items-center justify-between gap-2 px-2.5 py-2 rounded-xl text-left transition-colors cursor-pointer {isSelected
												? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:text-violet-300'
												: 'hover:bg-slate-100 dark:hover:bg-slate-800'}"
										>
											<div class="min-w-0 flex-1">
												<p class="text-xs font-bold truncate">{st.business_name}</p>
												<p class="text-[10px] text-slate-400 truncate capitalize">
													{(st.business_type || 'store').replaceAll('_', ' ')}
													{#if st.country_code}· {st.country_code.toUpperCase()}{/if}
													{#if st.status && st.status !== 'active'}· {st.status}{/if}
												</p>
											</div>
											{#if isSelected}
												<Check class="w-4 h-4 shrink-0 text-[#5B4DFF] dark:text-violet-400" />
											{/if}
										</button>
									{/each}
								{/if}
							</div>
						</div>
					{/if}
				</div>

				<button
					type="button"
					onclick={() => void managedMerchant.exitToAdmin('/admin/stores')}
					class="inline-flex items-center gap-1 h-7 px-2.5 rounded-lg bg-white text-[#5B4DFF] hover:bg-indigo-50 text-[11px] font-extrabold shadow-xs transition-colors cursor-pointer"
				>
					<ArrowLeft class="w-3.5 h-3.5" />
					<span class="hidden sm:inline">Back to Admin</span>
					<span class="sm:hidden">Admin</span>
				</button>
			</div>
		</div>
	</div>
{/if}
