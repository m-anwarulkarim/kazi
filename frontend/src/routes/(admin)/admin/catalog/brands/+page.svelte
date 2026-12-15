<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { toast } from 'svelte-sonner';
	import {
		Tag,
		Plus,
		Pencil,
		Trash2,
		Loader2,
		Globe,
		MapPin,
		Package,
		Store,
		Layers,
		CheckCircle2,
		Clock,
		PauseCircle,
		Ban
	} from 'lucide-svelte';
	import * as Select from '$lib/components/ui/select/index.js';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';

	type BrandStatus = 'pending' | 'active' | 'inactive' | 'suspended';
	type ScopeFilter = 'all' | 'global' | 'local';

	interface BrandRow {
		id: string;
		name: string;
		slug: string;
		logo_url?: string | null;
		is_global?: boolean;
		country_id?: string | null;
		country_code?: string | null;
		country_name?: string | null;
		status?: BrandStatus;
		is_active: boolean;
		product_count: number;
		master_product_count?: number;
		store_count?: number;
		created_at: string;
	}

	const SCOPE_PILLS: { id: ScopeFilter; label: string }[] = [
		{ id: 'all', label: 'All Scopes' },
		{ id: 'global', label: 'Global (All Countries)' },
		{ id: 'local', label: 'Local Country' }
	];

	const STATUS_TABS: { id: 'all' | BrandStatus; label: string }[] = [
		{ id: 'all', label: 'All' },
		{ id: 'pending', label: 'Pending' },
		{ id: 'active', label: 'Active' },
		{ id: 'inactive', label: 'Inactive' },
		{ id: 'suspended', label: 'Suspended' }
	];

	let loading = $state(true);
	let brands = $state<BrandRow[]>([]);
	let searchQuery = $state('');
	let scopeFilter = $state<ScopeFilter>('all');
	let countryFilter = $state('all');
	let statusFilter = $state<'all' | BrandStatus>('all');
	let updatingStatusId = $state<string | null>(null);
	let deletingId = $state<string | null>(null);
	let confirmDeleteTarget = $state<BrandRow | null>(null);
	let failedLogos = $state<Record<string, boolean>>({});

	let availableCountries = $derived(country.countries.filter((c) => c.id && c.id.length > 0));
	let selectedCountryLabel = $derived.by(() => {
		if (countryFilter === 'all') return 'All Countries';
		const found = availableCountries.find((c) => c.id === countryFilter);
		return found ? `${found.name} (${found.code})` : 'All Countries';
	});

	function getBrandStatus(b: BrandRow): BrandStatus {
		if (b.status) return b.status;
		return b.is_active ? 'active' : 'inactive';
	}

	const filteredBrands = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return brands.filter((b) => {
			const st = getBrandStatus(b);
			if (statusFilter !== 'all' && st !== statusFilter) return false;

			const isGlobalBrand = b.is_global !== false && !b.country_id;
			if (scopeFilter === 'global' && !isGlobalBrand) return false;
			if (scopeFilter === 'local' && isGlobalBrand) return false;
			if (countryFilter !== 'all' && !isGlobalBrand && b.country_id !== countryFilter) return false;
			if (scopeFilter === 'local' && countryFilter !== 'all' && b.country_id !== countryFilter) return false;

			if (q && !b.name.toLowerCase().includes(q) && !b.slug.toLowerCase().includes(q)) {
				return false;
			}
			return true;
		});
	});

	const statusCounts = $derived.by(() => {
		const counts = { all: brands.length, pending: 0, active: 0, inactive: 0, suspended: 0 };
		for (const b of brands) {
			const st = getBrandStatus(b);
			counts[st] = (counts[st] || 0) + 1;
		}
		return counts;
	});

	const totalLinkedProducts = $derived(
		brands.reduce((acc, b) => acc + (b.product_count || 0) + (b.master_product_count || 0), 0)
	);
	const totalLinkedStores = $derived(brands.reduce((acc, b) => acc + (b.store_count || 0), 0));

	async function loadBrands() {
		loading = true;
		try {
			const res = await api.get<BrandRow[]>('/admin/catalog/brands?status=all');
			if (res.success && Array.isArray(res.data)) {
				brands = res.data;
			}
		} catch {
			toast.error('Failed to load brands');
		} finally {
			loading = false;
		}
	}

	async function setBrandStatus(brand: BrandRow, nextStatus: BrandStatus) {
		updatingStatusId = brand.id;
		try {
			const res = await api.patch<BrandRow>(`/admin/catalog/brands/${brand.id}/status`, {
				status: nextStatus
			});
			if (res.success) {
				brands = brands.map((b) =>
					b.id === brand.id
						? {
								...b,
								...(res.data || {}),
								status: nextStatus,
								is_active: nextStatus === 'active'
							}
						: b
				);
				toast.success(`${brand.name} marked as ${nextStatus}`);
			} else {
				toast.error(res.message || 'Could not update brand status');
			}
		} catch {
			toast.error('Could not update brand status');
		} finally {
			updatingStatusId = null;
		}
	}

	async function executeDelete() {
		const target = confirmDeleteTarget;
		if (!target) return;
		deletingId = target.id;
		try {
			const res = await api.delete(`/admin/catalog/brands/${target.id}`);
			if (res.success) {
				brands = brands.filter((b) => b.id !== target.id);
				toast.success(`Deleted "${target.name}"`);
				confirmDeleteTarget = null;
			} else {
				toast.error(res.message || 'Failed to delete brand');
			}
		} catch {
			toast.error('Failed to delete brand');
		} finally {
			deletingId = null;
		}
	}

	onMount(() => {
		void country.init();
		void loadBrands();
	});
</script>

<div class="space-y-6 pb-16">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="flex items-center gap-2 text-xl font-extrabold text-slate-900 dark:text-white">
				<Tag class="h-5 w-5 text-[#5B4DFF]" />
				Brands
			</h1>
			<p class="mt-0.5 text-xs text-slate-500">
				Open across all store verticals — manage Global & Local Country brands, logos, and bulk product/store links.
			</p>
		</div>
		<a
			href="/admin/catalog/brands/new"
			class="inline-flex h-10 items-center gap-1.5 rounded-xl bg-[#5B4DFF] px-4 text-xs font-bold text-white shadow-sm hover:bg-[#4838F5] transition-colors"
		>
			<Plus class="h-4 w-4" />
			New Brand
		</a>
	</div>

	<!-- KPI Row -->
	<div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
		<div class="rounded-2xl border border-slate-200/80 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
			<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">Total Brands</p>
			<p class="mt-1 text-2xl font-black text-slate-900 dark:text-white">{brands.length}</p>
		</div>
		<div class="rounded-2xl border border-slate-200/80 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
			<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">Active Brands</p>
			<p class="mt-1 text-2xl font-black text-emerald-600">{statusCounts.active}</p>
		</div>
		<div class="rounded-2xl border border-slate-200/80 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
			<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">Linked Products</p>
			<p class="mt-1 text-2xl font-black text-[#5B4DFF]">{totalLinkedProducts}</p>
		</div>
		<div class="rounded-2xl border border-slate-200/80 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
			<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">Linked Stores</p>
			<p class="mt-1 text-2xl font-black text-sky-600">{totalLinkedStores}</p>
		</div>
	</div>

	<!-- Status Filter Tabs + Search & Scope/Country Bar -->
	<div class="space-y-3 rounded-2xl border border-slate-200/80 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
		<div class="flex flex-wrap items-center gap-1.5 border-b border-slate-100 pb-3 dark:border-slate-800">
			{#each STATUS_TABS as tab (tab.id)}
				{@const count = statusCounts[tab.id] ?? 0}
				<button
					type="button"
					onclick={() => (statusFilter = tab.id)}
					class="inline-flex items-center gap-1.5 rounded-xl px-3 py-1.5 text-xs font-bold transition-all cursor-pointer {statusFilter === tab.id
						? 'bg-slate-900 text-white dark:bg-white dark:text-slate-900'
						: 'bg-slate-100 text-slate-600 hover:bg-slate-200/80 dark:bg-slate-800 dark:text-slate-300'}"
				>
					<span>{tab.label}</span>
					<span
						class="rounded-full px-1.5 py-0.5 text-[10px] font-bold {statusFilter === tab.id
							? 'bg-white/20 text-white dark:bg-slate-900/15 dark:text-slate-900'
							: 'bg-white text-slate-600 dark:bg-slate-700 dark:text-slate-200'}"
					>
						{count}
					</span>
				</button>
			{/each}
		</div>

		<SearchToolbar bind:value={searchQuery} placeholder="Search brands by name or slug..." />

		<div class="flex flex-wrap items-center justify-between gap-2">
			<div class="flex items-center gap-1.5 overflow-x-auto pb-0.5 scrollbar-none">
				{#each SCOPE_PILLS as pill (pill.id)}
					<button
						type="button"
						onclick={() => (scopeFilter = pill.id)}
						class="rounded-full px-3 py-1 text-xs font-bold whitespace-nowrap transition-all cursor-pointer {scopeFilter === pill.id
							? 'bg-[#5B4DFF] text-white shadow-2xs'
							: 'bg-slate-100 text-slate-600 hover:bg-slate-200/80 dark:bg-slate-800 dark:text-slate-300'}"
					>
						{pill.label}
					</button>
				{/each}
			</div>

			{#if availableCountries.length > 0}
				<div class="w-48">
					<Select.Root
						type="single"
						value={countryFilter}
						onValueChange={(v) => (countryFilter = v || 'all')}
					>
						<Select.Trigger class="h-8 w-full rounded-xl text-xs">
							{selectedCountryLabel}
						</Select.Trigger>
						<Select.Content>
							<Select.Item value="all" label="All Countries">All Countries</Select.Item>
							{#each availableCountries as c (c.id)}
								<Select.Item value={c.id} label="{c.name} ({c.code})">
									{c.name} ({c.code})
								</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				</div>
			{/if}
		</div>
	</div>

	<!-- Brands Table -->
	<div class="overflow-hidden rounded-2xl border border-slate-200/90 bg-white shadow-2xs dark:border-slate-800 dark:bg-slate-900">
		<div class="overflow-x-auto">
			<table class="w-full text-left text-xs">
				<thead class="border-b border-slate-200/80 bg-slate-50/80 text-[11px] font-bold uppercase tracking-wider text-slate-500 dark:border-slate-800 dark:bg-slate-800/60">
					<tr>
						<th class="py-3.5 pl-4 pr-3">Brand</th>
						<th class="px-3 py-3.5">Scope</th>
						<th class="px-3 py-3.5 text-center">Linked Products</th>
						<th class="px-3 py-3.5 text-center">Linked Stores</th>
						<th class="px-3 py-3.5 text-center">Status</th>
						<th class="py-3.5 pl-3 pr-4 text-right">Actions</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-slate-100 dark:divide-slate-800/80">
					{#if loading}
						<tr>
							<td colspan="6" class="py-16 text-center text-slate-400">
								<Loader2 class="mx-auto mb-2 h-6 w-6 animate-spin text-[#5B4DFF]" />
								Loading brands...
							</td>
						</tr>
					{:else if filteredBrands.length === 0}
						<tr>
							<td colspan="6" class="py-16 text-center text-slate-400">
								<Tag class="mx-auto mb-2 h-6 w-6 opacity-50" />
								<p class="font-semibold text-slate-600 dark:text-slate-300">No brands found</p>
								<p class="mt-0.5 text-[11px]">Try clearing your filters or create a new brand.</p>
							</td>
						</tr>
					{:else}
						{#each filteredBrands as brand (brand.id)}
							{@const st = getBrandStatus(brand)}
							{@const isGlobalBrand = brand.is_global !== false && !brand.country_id}
							{@const totalProd = (brand.product_count ?? 0) + (brand.master_product_count ?? 0)}
							<tr class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors">
								<td class="py-3 pl-4 pr-3">
									<div class="flex items-center gap-3">
										<div class="flex h-10 w-10 items-center justify-center overflow-hidden rounded-xl border border-slate-200 bg-slate-50 text-[#5B4DFF] dark:border-slate-700 dark:bg-slate-800 shrink-0">
											{#if brand.logo_url && !failedLogos[brand.id]}
												<img
													src={mediaUrl(brand.logo_url)}
													alt={brand.name}
													onerror={() => (failedLogos = { ...failedLogos, [brand.id]: true })}
													class="h-full w-full object-contain p-1"
												/>
											{:else}
												<Tag class="h-4 w-4" />
											{/if}
										</div>
										<div class="min-w-0">
											<p class="font-bold text-slate-900 dark:text-white truncate">{brand.name}</p>
											<p class="font-mono text-[10px] text-slate-400 truncate">{brand.slug}</p>
										</div>
									</div>
								</td>
								<td class="px-3 py-3">
									{#if isGlobalBrand}
										<span class="inline-flex items-center gap-1 rounded-full border border-indigo-200 bg-indigo-50 px-2.5 py-0.5 text-[11px] font-semibold text-indigo-700 dark:border-indigo-500/30 dark:bg-indigo-500/15 dark:text-indigo-300">
											<Globe class="h-3 w-3" />
											Global
										</span>
									{:else}
										<span class="inline-flex items-center gap-1 rounded-full border border-sky-200 bg-sky-50 px-2.5 py-0.5 text-[11px] font-semibold text-sky-700 dark:border-sky-500/30 dark:bg-sky-500/15 dark:text-sky-300">
											<MapPin class="h-3 w-3" />
											{brand.country_name || brand.country_code || 'Local'}
										</span>
									{/if}
								</td>
								<td class="px-3 py-3 text-center">
									<a
										href="/admin/catalog/brands/{brand.id}/assign"
										class="inline-flex items-center gap-1 rounded-lg bg-slate-100 px-2.5 py-1 font-mono text-[11px] font-bold text-slate-700 hover:bg-[#5B4DFF]/10 hover:text-[#5B4DFF] dark:bg-slate-800 dark:text-slate-200 transition-colors"
										title="Assign products to {brand.name}"
									>
										<Package class="h-3 w-3 text-slate-400" />
										{totalProd}
									</a>
								</td>
								<td class="px-3 py-3 text-center">
									<a
										href="/admin/catalog/brands/{brand.id}/assign?tab=stores"
										class="inline-flex items-center gap-1 rounded-lg bg-slate-100 px-2.5 py-1 font-mono text-[11px] font-bold text-slate-700 hover:bg-sky-500/10 hover:text-sky-600 dark:bg-slate-800 dark:text-slate-200 transition-colors"
										title="Assign stores to {brand.name}"
									>
										<Store class="h-3 w-3 text-slate-400" />
										{brand.store_count ?? 0}
									</a>
								</td>
								<td class="px-3 py-3 text-center">
									{#if st === 'active'}
										<span class="inline-flex items-center gap-1 rounded-full border border-emerald-200 bg-emerald-50 px-2.5 py-1 text-[11px] font-bold text-emerald-700 dark:border-emerald-500/30 dark:bg-emerald-500/15 dark:text-emerald-300">
											<CheckCircle2 class="h-3 w-3" />
											Active
										</span>
									{:else if st === 'pending'}
										<span class="inline-flex items-center gap-1 rounded-full border border-amber-200 bg-amber-50 px-2.5 py-1 text-[11px] font-bold text-amber-800 dark:border-amber-500/30 dark:bg-amber-500/15 dark:text-amber-300">
											<Clock class="h-3 w-3" />
											Pending
										</span>
									{:else if st === 'suspended'}
										<span class="inline-flex items-center gap-1 rounded-full border border-rose-200 bg-rose-50 px-2.5 py-1 text-[11px] font-bold text-rose-700 dark:border-rose-500/30 dark:bg-rose-500/15 dark:text-rose-300">
											<Ban class="h-3 w-3" />
											Suspended
										</span>
									{:else}
										<span class="inline-flex items-center gap-1 rounded-full border border-slate-200 bg-slate-100 px-2.5 py-1 text-[11px] font-bold text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300">
											<PauseCircle class="h-3 w-3" />
											Inactive
										</span>
									{/if}
								</td>
								<td class="py-3 pl-3 pr-4 text-right">
									<div class="inline-flex flex-wrap items-center justify-end gap-1.5">
										{#if confirmDeleteTarget?.id === brand.id}
											<button
												type="button"
												disabled={deletingId === brand.id}
												onclick={executeDelete}
												class="inline-flex h-8 items-center gap-1 rounded-xl bg-rose-600 px-2.5 text-xs font-bold text-white hover:bg-rose-700 cursor-pointer"
											>
												{#if deletingId === brand.id}<Loader2 class="h-3 w-3 animate-spin" />{/if}
												Confirm Delete
											</button>
											<button
												type="button"
												onclick={() => (confirmDeleteTarget = null)}
												class="inline-flex h-8 items-center rounded-xl border border-slate-200 bg-white px-2.5 text-xs font-semibold text-slate-600 hover:bg-slate-50 cursor-pointer"
											>
												Cancel
											</button>
										{:else}
											<a
												href="/admin/catalog/brands/{brand.id}/assign"
												class="inline-flex h-8 items-center gap-1 rounded-xl border border-indigo-200 bg-indigo-50 px-2.5 text-[11px] font-bold text-indigo-700 hover:bg-indigo-100 dark:border-indigo-500/30 dark:bg-indigo-500/15 dark:text-indigo-300 transition-colors"
											>
												<Layers class="h-3.5 w-3.5" />
												Assign
											</a>
											{#if st !== 'active'}
												<button
													type="button"
													disabled={updatingStatusId === brand.id}
													onclick={() => setBrandStatus(brand, 'active')}
													class="inline-flex h-8 items-center gap-1 rounded-xl border border-emerald-200 bg-emerald-50 px-2.5 text-[11px] font-bold text-emerald-700 hover:bg-emerald-100 transition-colors cursor-pointer disabled:opacity-50"
												>
													{#if updatingStatusId === brand.id}<Loader2 class="h-3 w-3 animate-spin" />{/if}
													Activate
												</button>
											{:else}
												<button
													type="button"
													disabled={updatingStatusId === brand.id}
													onclick={() => setBrandStatus(brand, 'inactive')}
													class="inline-flex h-8 items-center gap-1 rounded-xl border border-slate-200 bg-slate-50 px-2.5 text-[11px] font-bold text-slate-700 hover:bg-slate-100 transition-colors cursor-pointer disabled:opacity-50"
												>
													{#if updatingStatusId === brand.id}<Loader2 class="h-3 w-3 animate-spin" />{/if}
													Deactivate
												</button>
											{/if}
											<a
												href="/admin/catalog/brands/{brand.id}/edit"
												class="inline-flex h-8 items-center gap-1 rounded-xl border border-slate-200 bg-white px-2.5 text-xs font-semibold text-slate-700 hover:border-[#5B4DFF] hover:text-[#5B4DFF] dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
											>
												<Pencil class="h-3.5 w-3.5" />
												Edit
											</a>
											<button
												type="button"
												disabled={deletingId === brand.id}
												onclick={() => (confirmDeleteTarget = brand)}
												class="inline-flex h-8 w-8 items-center justify-center rounded-xl border border-slate-200 bg-white text-slate-500 hover:border-rose-300 hover:text-rose-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-400 cursor-pointer"
												aria-label="Delete brand"
											>
												<Trash2 class="h-3.5 w-3.5" />
											</button>
										{/if}
									</div>
								</td>
							</tr>
						{/each}
					{/if}
				</tbody>
			</table>
		</div>
	</div>
</div>
