<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { toast } from 'svelte-sonner';
	import {
		Tag,
		Plus,
		Pencil,
		Trash2,
		Loader2,
		Globe,
		Package,
		CheckCircle2,
		Clock,
		PauseCircle,
		Ban
	} from 'lucide-svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';

	type BrandStatus = 'pending' | 'active' | 'inactive' | 'suspended';

	interface BrandRow {
		id: string;
		name: string;
		slug: string;
		logo_url?: string | null;
		vertical_slug: string;
		vertical_slugs?: string[];
		status?: BrandStatus;
		is_active: boolean;
		product_count: number;
		created_at: string;
	}

	const VERTICAL_PILLS = [
		{ id: 'all', label: 'All Verticals' },
		{ id: 'global', label: 'Global' },
		{ id: 'food', label: 'Food & Dining' },
		{ id: 'grocery_mart', label: 'Grocery & Mart' },
		{ id: 'pharmacy', label: 'Pharmacy' },
		{ id: 'retail', label: 'Retail' },
		{ id: 'fashion', label: 'Fashion' },
		{ id: 'electronics', label: 'Electronics' },
		{ id: 'beauty_cosmetics', label: 'Beauty' },
		{ id: 'hardware_tools', label: 'Hardware' },
		{ id: 'flowers_gifts', label: 'Flowers & Gifts' },
		{ id: 'pet_supplies', label: 'Pet Supplies' },
		{ id: 'books_stationery', label: 'Books' }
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
	let verticalFilter = $state('all');
	let statusFilter = $state<'all' | BrandStatus>('all');
	let updatingStatusId = $state<string | null>(null);
	let deletingId = $state<string | null>(null);
	let confirmDeleteTarget = $state<BrandRow | null>(null);

	function getBrandStatus(b: BrandRow): BrandStatus {
		if (b.status) return b.status;
		return b.is_active ? 'active' : 'inactive';
	}

	function getBrandVerticals(b: BrandRow): string[] {
		if (Array.isArray(b.vertical_slugs) && b.vertical_slugs.length > 0) {
			return b.vertical_slugs;
		}
		if (b.vertical_slug && b.vertical_slug.trim() !== '') {
			return [b.vertical_slug.trim().toLowerCase()];
		}
		return ['all'];
	}

	function formatVertical(slug?: string): string {
		const s = (slug || '').trim().toLowerCase();
		if (!s || s === 'all') return 'Global';
		const match = VERTICAL_PILLS.find((p) => p.id === s);
		if (match) return match.label;
		return s.replaceAll('_', ' ').replace(/\b\w/g, (c) => c.toUpperCase());
	}

	const filteredBrands = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return brands.filter((b) => {
			const st = getBrandStatus(b);
			if (statusFilter !== 'all' && st !== statusFilter) return false;

			const verts = getBrandVerticals(b);
			const isGlobal = verts.includes('all') || verts.length === 0;
			if (verticalFilter === 'global' && !isGlobal) return false;
			if (verticalFilter !== 'all' && verticalFilter !== 'global') {
				if (!isGlobal && !verts.includes(verticalFilter)) return false;
			}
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

	const totalLinkedProducts = $derived(brands.reduce((acc, b) => acc + (b.product_count || 0), 0));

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
				Manage global and multi-vertical product brands, approvals, and catalog visibility.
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
			<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">Pending Approval</p>
			<p class="mt-1 text-2xl font-black text-amber-600">{statusCounts.pending}</p>
		</div>
		<div class="rounded-2xl border border-slate-200/80 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
			<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">Linked Products</p>
			<p class="mt-1 text-2xl font-black text-[#5B4DFF]">{totalLinkedProducts}</p>
		</div>
	</div>

	<!-- Status Filter Tabs + Search & Vertical Filter Bar -->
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

		<SearchToolbar
			bind:value={searchQuery}
			placeholder="Search brands by name or slug..."
		/>
		<div class="flex items-center gap-1.5 overflow-x-auto pb-1 scrollbar-none">
			{#each VERTICAL_PILLS as pill (pill.id)}
				<button
					type="button"
					onclick={() => (verticalFilter = pill.id)}
					class="rounded-full px-3 py-1 text-xs font-bold whitespace-nowrap transition-all cursor-pointer {verticalFilter === pill.id
						? 'bg-[#5B4DFF] text-white shadow-2xs'
						: 'bg-slate-100 text-slate-600 hover:bg-slate-200/80 dark:bg-slate-800 dark:text-slate-300'}"
				>
					{pill.label}
				</button>
			{/each}
		</div>
	</div>

	<!-- Brands Table -->
	<div class="overflow-hidden rounded-2xl border border-slate-200/90 bg-white shadow-2xs dark:border-slate-800 dark:bg-slate-900">
		<div class="overflow-x-auto">
			<table class="w-full text-left text-xs">
				<thead class="border-b border-slate-200/80 bg-slate-50/80 text-[11px] font-bold uppercase tracking-wider text-slate-500 dark:border-slate-800 dark:bg-slate-800/60">
					<tr>
						<th class="py-3.5 pl-4 pr-3">Brand</th>
						<th class="px-3 py-3.5">Verticals</th>
						<th class="px-3 py-3.5 text-center">Products</th>
						<th class="px-3 py-3.5 text-center">Status</th>
						<th class="py-3.5 pl-3 pr-4 text-right">Actions</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-slate-100 dark:divide-slate-800/80">
					{#if loading}
						<tr>
							<td colspan="5" class="py-16 text-center text-slate-400">
								<Loader2 class="mx-auto mb-2 h-6 w-6 animate-spin text-[#5B4DFF]" />
								Loading brands...
							</td>
						</tr>
					{:else if filteredBrands.length === 0}
						<tr>
							<td colspan="5" class="py-16 text-center text-slate-400">
								<Tag class="mx-auto mb-2 h-6 w-6 opacity-50" />
								<p class="font-semibold text-slate-600 dark:text-slate-300">No brands found</p>
								<p class="mt-0.5 text-[11px]">Try clearing your filters or create a new brand.</p>
							</td>
						</tr>
					{:else}
						{#each filteredBrands as brand (brand.id)}
							{@const st = getBrandStatus(brand)}
							{@const verts = getBrandVerticals(brand)}
							<tr class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors">
								<td class="py-3 pl-4 pr-3">
									<div class="flex items-center gap-3">
										<div class="flex h-9 w-9 items-center justify-center overflow-hidden rounded-xl border border-slate-200 bg-slate-50 text-[#5B4DFF] dark:border-slate-700 dark:bg-slate-800 shrink-0">
											{#if brand.logo_url}
												<img
													src={mediaUrl(brand.logo_url)}
													alt={brand.name}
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
									<div class="flex flex-wrap items-center gap-1 max-w-[240px]">
										{#if verts.includes('all')}
											<span class="inline-flex items-center gap-1 rounded-full border border-indigo-200 bg-indigo-50 px-2.5 py-0.5 text-[11px] font-semibold text-indigo-700 dark:border-indigo-500/30 dark:bg-indigo-500/15 dark:text-indigo-300">
												<Globe class="h-3 w-3" />
												All Verticals
											</span>
										{:else}
											{#each verts as v (v)}
												<span class="inline-flex items-center rounded-full border border-slate-200 bg-slate-50 px-2 py-0.5 text-[10px] font-semibold text-slate-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300">
													{formatVertical(v)}
												</span>
											{/each}
										{/if}
									</div>
								</td>
								<td class="px-3 py-3 text-center">
									<span class="inline-flex items-center gap-1 rounded-lg bg-slate-100 px-2 py-0.5 font-mono text-[11px] font-bold text-slate-700 dark:bg-slate-800 dark:text-slate-200">
										<Package class="h-3 w-3 text-slate-400" />
										{brand.product_count ?? 0}
									</span>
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
											{#if st !== 'suspended'}
												<button
													type="button"
													disabled={updatingStatusId === brand.id}
													onclick={() => setBrandStatus(brand, 'suspended')}
													class="inline-flex h-8 items-center gap-1 rounded-xl border border-rose-200 bg-rose-50 px-2.5 text-[11px] font-bold text-rose-700 hover:bg-rose-100 transition-colors cursor-pointer disabled:opacity-50"
												>
													Suspend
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
